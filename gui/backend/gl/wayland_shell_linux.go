//go:build linux && !js && !android && (amd64 || arm64)

package gl

import (
	"encoding/binary"
	"errors"
	"log"
	"os"
	"sync"

	"github.com/jezek/xgb"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/decor"
	"github.com/go-gui-org/go-gui/gui/backend/internal/wl"
)

// The window's role and frame on Wayland (#919 phase 6).
//
// A Wayland client draws its own window frame unless the compositor offers
// to (xdg-decoration). So a toplevel gets one of three set-ups:
//
//  1. xdg-decoration offered (KDE, wlroots): a plain xdg_toplevel, and the
//     compositor draws the frame. DecorationNone asks for client-side
//     decorations instead, which here means none.
//  2. No xdg-decoration (GNOME, weston) and libdecor installed: libdecor
//     makes the xdg_toplevel and draws a frame around the surface with its
//     plugin (GTK on GNOME). Configure events then come through libdecor.
//     libdecor with no plugin installed falls back to drawing nothing, and
//     says so only on stderr; a warning names the missing package once.
//  3. Neither: the first window fails with errWaylandNoFrame, so New and
//     RunApp fall back to X11, where XWayland draws the frame (#1121). With
//     GOGUI_WAYLAND=1, with no X server answering on DISPLAY, or for a later
//     window, it gets a plain xdg_toplevel with no frame instead, and a
//     warning says so once. DecorationNone takes the frameless path on
//     purpose, with no warning.
//
// Move and resize work in all three; with no frame only an app that calls
// StartWindowDrag (a custom title bar) can be moved.

// wlNoFrameOnce warns once that windows have no frame.
var wlNoFrameOnce sync.Once

// errWaylandNoFrame is makeToplevel's answer when a window would get no
// frame and X11 can give it one. The caller falls back to X11.
var errWaylandNoFrame = errors.New("wayland: the compositor draws no window frames and " +
	"libdecor or its plugin is missing (install libdecor-0-plugin-1-gtk for a frame on " +
	"Wayland; GOGUI_WAYLAND=1 keeps Wayland with no frame)")

// wlNoFrameFallback reports whether a window that would get no frame falls
// back to X11. Only the first window can: once a window is open on Wayland,
// the app stays there. GOGUI_WAYLAND=1 (forced) keeps Wayland, and with no
// DISPLAY there is no X server to fall back to.
func wlNoFrameFallback(first, forced bool, display string) bool {
	return first && !forced && display != ""
}

// x11Reachable reports whether an X server answers on DISPLAY. A set DISPLAY
// can be stale (inherited by a session with no XWayland); falling back then
// would fail in newX11, and the app would not start at all, where a window
// with no frame still works. It connects once, only for a window that would
// otherwise get no frame. A variable so tests can stand in for the X server.
var x11Reachable = func() bool {
	conn, err := xgb.NewConn()
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// wlWantsFrame reports whether a window gets a frame at all: the exact
// complement of X11's wantsNoFrame, so one partition of WindowDecoration
// feeds both backends and a new value cannot make them disagree. A hidden
// title bar takes the frameless path of DecorationNone: libdecor cannot
// draw the content under its title bar, so the app draws the controls
// (gui.WindowControls). Compositors that offer server-side frames are asked
// for client-side ones, so every compositor looks the same.
func wlWantsFrame(d gui.WindowDecoration) bool {
	return !wantsNoFrame(d)
}

// makeToplevel gives ww.surface its xdg_toplevel role, a frame by the rules
// above, its title, app id and size limits, and makes the first commit,
// which asks for the first configure.
func (ww *wlWindow) makeToplevel(cfg gui.WindowCfg) error {
	d := ww.d
	frame := wlWantsFrame(cfg.Decorations)
	if frame && !d.decoMgr.Valid() {
		// HasPlugin reads the loaded libdecor's path, so libdecor first.
		ctx := d.libdecor()
		plugin := ctx != nil && decor.HasPlugin()
		if !plugin && wlNoFrameFallback(len(d.wins) == 0, waylandForced(), os.Getenv("DISPLAY")) &&
			x11Reachable() {
			return errWaylandNoFrame
		}
		if ctx != nil {
			// Still go through libdecor with no plugin: its fallback
			// handles configure like a plain toplevel, and a wrong guess
			// about the plugin directory then costs only the warning.
			if !plugin {
				wlNoFrameOnce.Do(func() {
					log.Printf("gl: wayland: the compositor draws no window frames and libdecor " +
						"has no decoration plugin; windows have no frame " +
						"(install libdecor-0-plugin-1-gtk, or the cairo plugin)")
				})
			}
			return ww.makeDecorFrame(ctx, cfg)
		}
		wlNoFrameOnce.Do(func() {
			log.Printf("gl: wayland: the compositor draws no window frames and libdecor " +
				"is not installed; windows have no frame (install libdecor-0-0 and a plugin)")
		})
	}

	ww.xdgSurface = d.wmBase.GetXdgSurface(ww.surface)
	ww.xdgSurface.SetHandlers(wl.XdgSurfaceHandlers{Configure: ww.applyConfigure})
	ww.toplevel = ww.xdgSurface.GetToplevel()
	ww.toplevel.SetHandlers(wl.XdgToplevelHandlers{
		Configure: ww.toplevelConfigure,
		Close:     func() { gui.DispatchCloseRequest(ww.b.plat.w) },
	})
	if d.decoMgr.Valid() {
		// Made before the first commit, as the protocol requires.
		ww.deco = d.decoMgr.GetToplevelDecoration(ww.toplevel)
		mode := uint32(wl.ZxdgToplevelDecorationV1ModeServerSide)
		if !frame {
			mode = wl.ZxdgToplevelDecorationV1ModeClientSide
		}
		ww.deco.SetMode(mode)
	}
	ww.setRoleTitle(wlTitle(cfg.Title))
	if cfg.WMClass != "" {
		ww.toplevel.SetAppId(cfg.WMClass)
	}
	// Limits are in logical pixels, the unit xdg_toplevel uses. A zero
	// axis means "no limit" in both requests.
	limits := gui.WindowSizeLimits(cfg)
	ww.place.maxW, ww.place.maxH = int32(limits.MaxW), int32(limits.MaxH)
	if limits.MinW > 0 || limits.MinH > 0 {
		ww.toplevel.SetMinSize(int32(limits.MinW), int32(limits.MinH))
	}
	if limits.MaxW > 0 || limits.MaxH > 0 {
		ww.toplevel.SetMaxSize(int32(limits.MaxW), int32(limits.MaxH))
	}
	ww.surface.Commit()
	return nil
}

// toplevelConfigure handles xdg_toplevel.configure: record the size and
// states it carries. They apply with the xdg_surface.configure that closes
// the sequence (applyConfigure).
func (ww *wlWindow) toplevelConfigure(width, height int32, states []byte) {
	ww.pendW, ww.pendH = width, height
	ww.pendActive = statesHave(states, wl.XdgToplevelStateActivated)
	// suspended is xdg_toplevel v6. A compositor before v6 never sends it,
	// so there the window always counts as shown, as before (issue #953).
	ww.pendSuspended = statesHave(states, wl.XdgToplevelStateSuspended)
	ww.place.pendMaximized = statesHave(states, wl.XdgToplevelStateMaximized)
	ww.place.pendFullscreen = statesHave(states, wl.XdgToplevelStateFullscreen)
}

// statesHave reports whether an xdg_toplevel states array, a packed list
// of native-endian uint32 values, contains state.
func statesHave(states []byte, state uint32) bool {
	for i := 0; i+4 <= len(states); i += 4 {
		if binary.LittleEndian.Uint32(states[i:]) == state {
			return true
		}
	}
	return false
}

// makeDecorFrame is makeToplevel through libdecor.
func (ww *wlWindow) makeDecorFrame(ctx *decor.Context, cfg gui.WindowCfg) error {
	f, err := ctx.Decorate(ww.surface.Ptr(), wlFrameEvents{ww})
	if err != nil {
		return err
	}
	ww.frame = f
	f.SetTitle(wlTitle(cfg.Title))
	if cfg.WMClass != "" {
		f.SetAppID(cfg.WMClass)
	}
	// Content sizes: the frame is added around them.
	limits := gui.WindowSizeLimits(cfg)
	ww.place.maxW, ww.place.maxH = int32(limits.MaxW), int32(limits.MaxH)
	if limits.MinW > 0 || limits.MinH > 0 {
		f.SetMinContentSize(int32(limits.MinW), int32(limits.MinH))
	}
	if limits.MaxW > 0 || limits.MaxH > 0 {
		f.SetMaxContentSize(int32(limits.MaxW), int32(limits.MaxH))
	}
	f.Map()
	return nil
}

// wlTitle is the title a window starts with.
func wlTitle(t string) string {
	if t == "" {
		return "go-gui"
	}
	return t
}

// setRoleTitle sends a title to whichever object carries it.
func (ww *wlWindow) setRoleTitle(t string) {
	if ww.frame != nil {
		ww.frame.SetTitle(t)
		return
	}
	ww.toplevel.SetTitle(t)
}

// destroyRole frees the toplevel role, children before parents.
func (ww *wlWindow) destroyRole() {
	if ww.frame != nil {
		// libdecor owns the xdg objects; this frees them.
		ww.frame.Unref()
		ww.frame = nil
	}
	if ww.deco.Valid() {
		ww.deco.Destroy()
	}
	if ww.toplevel.Valid() {
		ww.toplevel.Destroy()
	}
	if ww.xdgSurface.Valid() {
		ww.xdgSurface.Destroy()
	}
}

// wlFrameEvents takes a libdecor frame's events for ww.
type wlFrameEvents struct{ ww *wlWindow }

// Configure is the libdecor form of xdg_toplevel.configure followed by
// xdg_surface.configure: commit the size (which acknowledges it), then
// apply it as applyConfigure does.
func (e wlFrameEvents) Configure(c decor.Configuration) {
	ww := e.ww
	w, h, _ := c.ContentSize() // 0 when the client picks
	if st, ok := c.WindowState(); ok {
		ww.decorStates(st)
	}
	ww.liftCeiling(ww.place.pendFullscreen)
	w, h = ww.configuredSize(w, h)
	ww.commitFrame(w, h, &c)
	ww.applyPending(w, h)
}

// commitFrame commits the libdecor frame at w×h. Dirty first: a commit
// request libdecor made during the frame commit then waits for the frame
// at the new size (wlFrameEvents.Commit).
func (ww *wlWindow) commitFrame(w, h int32, c *decor.Configuration) {
	ww.dirty = true
	ww.frame.Commit(w, h, c)
}

// decorStates records a libdecor window state (decor.State* bits) as the
// pending focus and visibility, the libdecor form of toplevelConfigure's
// states array. libdecor before 0.2, or a compositor before xdg_toplevel
// v6, never sets StateSuspended: the window stays shown (issue #953).
func (ww *wlWindow) decorStates(st uint32) {
	ww.pendActive = st&decor.StateActive != 0
	ww.pendSuspended = st&decor.StateSuspended != 0
	ww.place.pendMaximized = st&decor.StateMaximized != 0
	ww.place.pendFullscreen = st&decor.StateFullscreen != 0
}

func (e wlFrameEvents) Close() { gui.DispatchCloseRequest(e.ww.b.plat.w) }

// Commit: libdecor redrew the frame on its own, for a pointer or touch
// event, a new title or an output change. The frame lives in
// synchronized subsurfaces, which show only with a commit of the
// window's surface. The content did not change, so the surface is
// committed with the buffer it has; a rendered frame would cost a full
// redraw for the same result. Before the first frame there is no buffer
// to show, and the first frame commits. While a rendered frame is
// pending (dirty), that frame commits: a resize or scale change staged
// on the surface (viewport, buffer scale, opaque region) must apply with
// the buffer at the new size, not the old one. libdecor does not ask
// while it handles go-gui's own Frame.Commit (Configure, Repaint), and
// both mark the window dirty first, so a request there would wait too.
func (e wlFrameEvents) Commit() {
	ww := e.ww
	bare := ww.b.plat.presented && !ww.dirty
	if frameCommitFunc != nil {
		frameCommitFunc(bare)
	}
	if !bare {
		ww.dirty = true
		return
	}
	ww.surface.Commit()
}

// frameCommitFunc sees each answer to libdecor's commit request: bare is
// true when the surface was committed with the buffer it has. A test
// observer; nil in production.
var frameCommitFunc func(bare bool)

// titlebarDark is TitlebarDark on Wayland (#1192). Any goroutine: GTK
// runs on the loop's thread, so another goroutine's call is posted there.
func (ww *wlWindow) titlebarDark(dark bool) {
	d := ww.d
	if !wlOnMainThread(ww.b) {
		// The display, not the window: it may be gone by the time
		// this runs. While a window is being made, its thread is not
		// recorded yet, so a call from SetNativePlatform comes here
		// too, and runs before the window's first frame.
		d.post(func() { d.setTitlebarDark(dark) })
		return
	}
	d.setTitlebarDark(dark)
}

// setTitlebarDark switches libdecor's frames between light and dark. The
// GTK plugin holds the variant in a process-wide setting, so the change
// applies to every window's frame, not only the caller's, and each frame
// is repainted to show it. The surface commit of the window's next frame
// shows the repaint. A frame drawn by the compositor (xdg-decoration),
// by libdecor's cairo plugin, or no frame at all: nothing changes. Main
// thread.
func (d *wlDisplay) setTitlebarDark(dark bool) {
	if d.decor == nil || !d.decor.SetDarkVariant(dark) {
		return
	}
	for _, b := range d.wins {
		if ww := b.plat.wl; ww.frame != nil {
			ww.dirty = true // before Repaint, as in Configure
			ww.frame.Repaint()
		}
	}
}

// libdecor returns the display's libdecor instance, made on first use, or
// nil when libdecor is missing or failed. It is tried once.
func (d *wlDisplay) libdecor() *decor.Context {
	if d.decorTried {
		return d.decor
	}
	d.decorTried = true
	decor.ErrorFunc = func(code int, msg string) {
		log.Printf("gl: wayland: libdecor error %d: %s", code, msg)
	}
	ctx, err := decor.New(d.conn.Display.Ptr())
	if err != nil {
		return nil
	}
	d.decor = ctx
	return ctx
}

// wlResizeEdges maps gui.WindowEdge, which follows the _NET_WM_MOVERESIZE
// order, to xdg_toplevel resize edges, which are bit flags.
var wlResizeEdges = [...]uint32{
	gui.EdgeTopLeft:     wl.XdgToplevelResizeEdgeTopLeft,
	gui.EdgeTop:         wl.XdgToplevelResizeEdgeTop,
	gui.EdgeTopRight:    wl.XdgToplevelResizeEdgeTopRight,
	gui.EdgeRight:       wl.XdgToplevelResizeEdgeRight,
	gui.EdgeBottomRight: wl.XdgToplevelResizeEdgeBottomRight,
	gui.EdgeBottom:      wl.XdgToplevelResizeEdgeBottom,
	gui.EdgeBottomLeft:  wl.XdgToplevelResizeEdgeBottomLeft,
	gui.EdgeLeft:        wl.XdgToplevelResizeEdgeLeft,
}

// wlDecorEdges is the same map for libdecor, which numbers edges its own
// way.
var wlDecorEdges = [...]uint32{
	gui.EdgeTopLeft:     decor.EdgeTopLeft,
	gui.EdgeTop:         decor.EdgeTop,
	gui.EdgeTopRight:    decor.EdgeTopRight,
	gui.EdgeRight:       decor.EdgeRight,
	gui.EdgeBottomRight: decor.EdgeBottomRight,
	gui.EdgeBottom:      decor.EdgeBottom,
	gui.EdgeBottomLeft:  decor.EdgeBottomLeft,
	gui.EdgeLeft:        decor.EdgeLeft,
}

// moveResize starts a compositor move (direction netMoveResizeMove) or a
// resize from one edge (a gui.WindowEdge). It needs a button held on this
// window: the compositor checks the serial against the press it sent, and
// ignores a request with a stale one.
func (ww *wlWindow) moveResize(direction uint32) {
	s := ww.d.seat
	if s == nil || s.ptrFocus != ww.b || s.buttons == 0 {
		return
	}
	switch {
	case direction == netMoveResizeMove && ww.frame != nil:
		ww.frame.Move(s.seat.Ptr(), s.pressSerial)
	case direction == netMoveResizeMove:
		ww.toplevel.Move(s.seat, s.pressSerial)
	case int(direction) >= len(wlResizeEdges):
	case ww.frame != nil:
		ww.frame.Resize(s.seat.Ptr(), s.pressSerial, wlDecorEdges[direction])
	default:
		ww.toplevel.Resize(s.seat, s.pressSerial, wlResizeEdges[direction])
	}
}
