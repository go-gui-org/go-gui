//go:build linux && !js && !android

package gl

import (
	"errors"
	"fmt"
	"log"
	"runtime"
	"sync/atomic"
	"syscall"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/randr"
	"github.com/jezek/xgb/xproto"

	gogl "github.com/go-gui-org/go-gui/gui/backend/internal/glbind"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/ibus"
)

// Selected X11 event mask for top-level windows.
const x11EventMask = xproto.EventMaskKeyPress | xproto.EventMaskKeyRelease |
	xproto.EventMaskButtonPress | xproto.EventMaskButtonRelease |
	xproto.EventMaskPointerMotion | xproto.EventMaskExposure |
	xproto.EventMaskStructureNotify | xproto.EventMaskFocusChange |
	xproto.EventMaskLeaveWindow | xproto.EventMaskPropertyChange

// X11 cursor-font glyph indices (from cursorfont.h). Each shape is two
// consecutive glyphs: the image and its mask.
const (
	xcLeftPtr           = 68
	xcXterm             = 152
	xcCrosshair         = 34
	xcHand1             = 58
	xcHand2             = 60
	xcSbHDoubleArrow    = 108
	xcSbVDoubleArrow    = 116
	xcFleur             = 52
	xcBottomRightCorner = 14
	xcBottomLeftCorner  = 12
	xcXCursor           = 0
)

// New creates an OpenGL 3.3 backend backed by a native X11 window and an
// EGL context. Pure Go via xgb + purego — no cgo.
// exportaudit:keep — lowercase new shadows the Go builtin
func New(w *gui.Window) (*Backend, error) {
	// On a Wayland session, the Wayland backend is tried first (#919).
	if b, ok := tryWayland(w); ok {
		return b, nil
	}
	return newX11(w)
}

// initGLResources sets up GL state, shader pipelines, buffers, and
// the glyph text system, then wires the platform-neutral injected
// interfaces onto the window: prepareGLResources, then attachGLWindow. The
// X11 and Wayland GL paths call it. b.physW, b.physH, and b.dpiScale must
// be set before calling. The GL context must already be current.
func (b *Backend) initGLResources(w *gui.Window) error {
	if err := b.prepareGLResources(); err != nil {
		return err
	}
	b.attachGLWindow(w)
	return nil
}

// newX11 is New without the Wayland branch. The X11 RunApp loop calls it
// directly: once it runs, Wayland was already declined, and a Wayland
// window must never reach the X11 event pump.
func newX11(w *gui.Window) (*Backend, error) {
	b, pick, err := newX11Pick(w, nil)
	var sie *softInitError
	if err == nil || !pick.auto || !errors.As(err, &sie) {
		return b, err
	}
	// Auto-pick chose soft and soft failed to start. After an EGL failure
	// neither renderer can run: report the GPU cause first, so the error
	// still matches ErrNoGPUContext. After a GL_RENDERER choice GL works,
	// only slowly, and drew here before auto-pick existed.
	if pick.eglErr != nil {
		return nil, fmt.Errorf("%w (CPU renderer fallback: %w)",
			newGPUContextErrorNoSoft("init EGL display", pick.eglErr), sie.err)
	}
	if softInitOnce.CompareAndSwap(false, true) {
		log.Printf("gl: CPU renderer failed to start (%v); using GL", sie.err)
	}
	b, _, err = newX11Pick(w, &rendererChoice{})
	return b, err
}

// softInitOnce keeps the GL fallback notice to one line per process. It and the
// other notice flags of this package are claimed before the log call, not held
// across it as sync.Once does: the app's log writer can open a window, which
// reaches the same notice and would block.
var softInitOnce atomic.Bool

// softTransparentOnce keeps the GL-to-soft transparency fallback notice
// to one line per process.
var softTransparentOnce atomic.Bool

// noteTransparentSoft logs the GL-to-soft transparency fallback once, when
// fellBack is true. The test of fellBack is here to keep newX11Pick under the
// complexity limit.
func noteTransparentSoft(fellBack bool) {
	if fellBack && softTransparentOnce.CompareAndSwap(false, true) {
		log.Print("gl: no GL config has a depth-32 visual for a transparent " +
			"window; drawing with the CPU renderer (GOGUI_RENDERER=gl keeps GL; " +
			"custom shaders are not drawn)")
	}
}

// newX11Pick opens the window. A nil forced asks pickRenderer, which probes
// on this locked thread after the X connect; the pick used is returned. A
// non-nil forced is used as is.
func newX11Pick(w *gui.Window, forced *rendererChoice) (*Backend, rendererChoice, error) {
	var pick rendererChoice
	runtime.LockOSThread()
	// Every error return below releases the lock again, so a caller whose
	// goroutine then exits does not take its OS thread down with it (#827,
	// see releaseThread). On success the lock passes to the Backend and
	// Destroy releases it.
	handedOff := false
	defer func() {
		if !handedOff {
			runtime.UnlockOSThread()
		}
	}()

	conn, err := xgb.NewConn()
	if err != nil {
		return nil, pick, fmt.Errorf("gl: x11 connect: %w", err)
	}
	setup := xproto.Setup(conn)
	screen := setup.DefaultScreen(conn)

	// The CPU renderer (#1265) opens no EGL display at all: the frame is
	// drawn on the CPU and uploaded with MIT-SHM or PutImage, so the window
	// needs only an X visual soft can write into. GOGUI_RENDERER=soft asks for it; with
	// the variable unset, pickRenderer's probe chooses it on a software
	// rasterizer or when EGL fails. The probe runs here, after the thread
	// lock above, because its context is current on this thread.
	if forced != nil {
		pick = *forced
	} else {
		pick = pickRenderer()
	}
	cfg := w.Config
	// The soft visual is checked before EGL is touched, so an auto-pick that
	// finds no visual soft can write into can still fall back to GL.
	var softVis xproto.Visualid
	var softDepth byte
	var softARGB bool
	// transparentSoft: GL was chosen, and soft takes over for transparency.
	var transparentSoft bool
	soft := pick.soft
	if soft {
		var ok bool
		softVis, softDepth, softARGB, ok = pickSoftVisual(screen.AllowedDepths,
			screen.RootVisual, cfg.Transparent)
		ok = ok && softImageFormatOK(setup.PixmapFormats, setup.ImageByteOrder, softDepth)
		if !ok {
			useGL, verr := softVisualRejected(pick)
			if !useGL {
				conn.Close()
				return nil, pick, verr
			}
			soft = false
		}
	}
	var dpy uintptr
	var cands []eglConfigVisual
	if !soft {
		dpy, cands, err = eglInitDisplayNFunc()
		if err != nil {
			conn.Close()
			return nil, pick, newGPUContextError("init EGL display", err)
		}
		// Some EGL drivers have no config with an ARGB visual, although the X
		// screen has one. transparentSoftFallback says when the CPU renderer
		// takes over, so that the window does not open opaque.
		if cfg.Transparent {
			if vis, d, ok := transparentSoftFallback(pick, cands, screen.AllowedDepths,
				setup.PixmapFormats, setup.ImageByteOrder, screen.RootVisual,
				hasCompositor(conn, conn.DefaultScreen)); ok {
				// Not eglTerminate: an open window can hold this display.
				eglReleaseRejected(dpy)
				dpy, cands = 0, nil
				soft = true
				// pick.auto stays set, so newX11 goes back to GL if soft
				// fails to start.
				pick.soft = true
				softVis, softDepth, softARGB = vis, d, true
				transparentSoft = true
			}
		}
	}

	title := cfg.Title
	if title == "" {
		title = "go-gui"
	}
	width := int32(cfg.Width)
	if width <= 0 {
		width = 640
	}
	height := int32(cfg.Height)
	if height <= 0 {
		height = 480
	}

	haveRandr := randr.Init(conn) == nil
	xwayland := detectXWayland(conn, screen.Root, haveRandr)
	// The window is created at 0,0, so its initial monitor is whichever
	// CRTC covers the origin.
	scale, crtc, scaleFromXft := dpiScaleForWindow(conn, screen.Root, haveRandr, xwayland, 0, 0)
	physW := x11Extent(width, scale)
	physH := x11Extent(height, scale)

	// A transparent window needs an ARGB (depth-32) visual, which the
	// driver does not offer first, so the config is chosen against this
	// screen's visual list rather than taken from EGL's own ordering.
	var config uintptr
	var visualID uint32
	var depth byte
	var gotARGB bool
	if soft {
		visualID, depth, gotARGB = uint32(softVis), softDepth, softARGB
	} else {
		chosen, d, ok := pickVisual(cands,
			visualDepths(screen.AllowedDepths), cfg.Transparent)
		config, visualID, depth, gotARGB = chosen.config, chosen.visualID, d, ok
		if depth == 0 {
			depth = screen.RootDepth
		}
	}
	if cfg.Transparent {
		warnTransparency(w, gotARGB, hasCompositor(conn, conn.DefaultScreen))
	}

	cmID, err := conn.NewId()
	if err != nil {
		conn.Close()
		return nil, pick, fmt.Errorf("gl: x11 new id: %w", err)
	}
	xproto.CreateColormap(conn, xproto.ColormapAllocNone,
		xproto.Colormap(cmID), screen.Root, xproto.Visualid(visualID))

	wid, err := conn.NewId()
	if err != nil {
		conn.Close()
		return nil, pick, fmt.Errorf("gl: x11 new id: %w", err)
	}
	win := xproto.Window(wid)
	xproto.CreateWindow(conn, depth, win, screen.Root,
		0, 0, uint16(physW), uint16(physH), 0,
		xproto.WindowClassInputOutput, xproto.Visualid(visualID),
		xproto.CwBorderPixel|xproto.CwEventMask|xproto.CwColormap,
		[]uint32{0, x11EventMask, cmID})

	b := &Backend{}
	b.plat.softMode = soft
	b.plat.conn = conn
	b.plat.window = win
	b.plat.hiddenTitlebar = cfg.Decorations == gui.DecorationHiddenTitlebar
	b.plat.noFrame = wantsNoFrame(cfg.Decorations)
	b.plat.eglDpy = dpy
	// The hold starts where the backend takes the display, because every
	// error return from here on goes through b.plat.destroy, which
	// releases it. The NewId exits above close only the X connection and
	// never terminated the display, so they need no release (#1284).
	if dpy != 0 {
		eglDisplayAcquire(dpy)
	}
	b.plat.eglConfig = config
	b.plat.scale = scale
	b.plat.scaleFromXft = scaleFromXft
	b.plat.physW = physW
	b.plat.physH = physH
	b.plat.root = screen.Root
	b.plat.haveRandr = haveRandr
	b.plat.xwayland = xwayland
	b.plat.curCrtc = crtc

	// Title atoms first: setWindowTitle needs them to write the UTF-8
	// properties.
	b.plat.atomUTF8 = internAtom(conn, "UTF8_STRING")
	b.plat.atomNetWMName = internAtom(conn, "_NET_WM_NAME")
	b.plat.internStateAtoms()
	b.plat.watchScreens()
	setWindowTitle(conn, win, &b.plat, title)
	// Hints are in physical pixels, matching the CreateWindow call.
	b.plat.limits = gui.WindowSizeLimits(cfg)
	setSizeHints(conn, win, b.plat.limits.Scaled(scale))
	setWindowIcon(conn, win, cfg)
	setWindowDecorations(conn, win, cfg.Decorations)
	if cfg.WMClass != "" {
		setWMClass(conn, win, cfg.WMClass)
	}
	setWindowPID(conn, win)
	b.plat.wmDelete = setupCloseProtocol(conn, win)
	b.plat.wakeAtom = internAtom(conn, "_GOGUI_WAKE")
	b.plat.atomClipboard = internAtom(conn, "CLIPBOARD")
	b.plat.atomTargets = internAtom(conn, "TARGETS")
	b.plat.atomClipProp = internAtom(conn, "_GOGUI_CLIPBOARD")
	op, detectable := useXKBExtension(conn)
	b.plat.xkbOpcode, b.plat.repeatSendsRelease = op, !detectable
	b.plat.minKeycode = setup.MinKeycode
	b.plat.keymap = loadKeymap(conn, setup)
	b.plat.loadKeyboardInfo(conn)

	loadCursors(&b.plat)
	// EGL below wraps an unmapped window as well as a mapped one.
	mapAtStart(w, conn, win)

	// Replay a SetWindowOpacity made before the native platform was
	// attached (in OnInit, or before backend.Run). After MapWindow, so
	// the compositor sees the property on a window it already tracks.
	if o := w.WindowOpacity(); o < 1 {
		applyWindowOpacity(w, &b.plat, o)
	}

	// Flush all pending X requests and wait for the server to realize
	// the window before EGL (on its own X connection) wraps it.
	conn.Sync()

	if !soft {
		surface, context, cerr := eglCreateSurfaceContextFunc(dpy, config, uintptr(wid))
		if cerr != nil {
			b.plat.destroy()
			return nil, pick, newGPUContextError("create EGL surface/context", cerr)
		}
		b.plat.eglSurface = surface
		b.plat.eglContext = context
		// The context is current on this surface, which is what
		// eglSwapInterval applies to.
		applyVSync(cfg.VSyncOff, func(n int32) bool {
			return eglSwapInterval(dpy, n) != 0
		}, w.DebugWindowVSync, "eglSwapInterval")

		if gerr := gogl.InitWithProcAddrFunc(eglProc); gerr != nil {
			b.plat.destroy()
			return nil, pick, fmt.Errorf("gl: glbind init: %w", gerr)
		}
	}

	wakeConn, err := xgb.NewConn()
	if err != nil {
		b.plat.destroy()
		return nil, pick, fmt.Errorf("gl: x11 wake connect: %w", err)
	}
	b.plat.wakeConn = wakeConn

	// Needs wakeConn and wakeAtom: the client calls wake from a D-Bus
	// goroutine to bring the event loop round to drainIME.
	b.plat.ime = ibus.New("go-gui", b.plat.wake)

	b.dpiScale = scale
	b.physW = physW
	b.physH = physH
	b.initCaches(cfg)

	if soft {
		if serr := b.initSoftX11(w, depth, crtc); serr != nil {
			b.Destroy()
			return nil, pick, &softInitError{err: serr}
		}
	} else if gerr := b.initGLResources(w); gerr != nil {
		b.Destroy()
		return nil, pick, fmt.Errorf("gl: initGLResources: %w", gerr)
	}

	// Only now: before this, soft could still fail and newX11 go back to GL.
	noteTransparentSoft(transparentSoft)

	w.SetTitleFn(func(t string) {
		setWindowTitle(conn, win, &b.plat, t)
		b.a11ySetTitle(t)
	})
	w.SetClipboardFn(func(s string) { setClipboard(&b.plat, s) })
	w.SetClipboardGetFn(func() string { return getClipboard(&b.plat) })
	w.SetPrimaryFn(func(s string) { setPrimary(&b.plat, s) })
	w.SetPrimaryGetFn(func() string { return getPrimary(&b.plat) })

	// Set only here, after the last error return: the initGLResources
	// failure path calls Destroy, which must not release the lock that
	// the deferred unlock above is about to release.
	b.plat.lockedTid = syscall.Gettid()
	handedOff = true
	return b, pick, nil
}

// SetWindowOpacity fades the whole window through the window manager's
// _NET_WM_WINDOW_OPACITY property. Independent of WindowCfg.Transparent
// on X11: one is a visual, the other a hint.
func (n *nativePlatform) SetWindowOpacity(opacity float32) {
	applyWindowOpacity(n.b.plat.w, &n.b.plat, opacity)
}

// --- helpers ---

// x11MaxExtent is the largest window side x11Extent returns. CreateWindow
// takes a CARD16, but window coordinates are INT16, so a side past 32767
// cannot be placed or drawn anyway.
const x11MaxExtent = 32767

// x11Extent converts a logical window side to physical pixels for
// CreateWindow. A large Width at a high scale (9000 at
// GOGUI_DEVICE_SCALE=8) would wrap in the uint16 conversion to a small
// or zero size, so the result is clamped to [1, x11MaxExtent] (#984).
// The clamp is done in float, before the int32 conversion, because that
// conversion is undefined for values out of range. NaN fails the first
// test and gives 1.
func x11Extent(logical int32, scale float32) int32 {
	v := float32(logical) * scale
	if !(v >= 1) {
		return 1
	}
	if v > x11MaxExtent {
		return x11MaxExtent
	}
	return int32(v)
}

func internAtom(conn *xgb.Conn, name string) xproto.Atom {
	reply, err := xproto.InternAtom(conn, false, uint16(len(name)), name).Reply()
	if err != nil || reply == nil {
		return 0
	}
	return reply.Atom
}

// setWindowTitle publishes title as the window's name. Go strings are UTF-8,
// but WM_NAME typed STRING is ICCCM Latin-1: a window manager decodes it byte
// by byte, so "✳" (E2 9C B3) shows as "â", a C1 control box, and "³". Two
// properties fix that:
//
//   - _NET_WM_NAME typed UTF8_STRING, the EWMH title every modern WM and
//     taskbar prefers over WM_NAME.
//   - WM_NAME typed UTF8_STRING rather than STRING, for older WMs and tools
//     (xprop, xdotool) that only read WM_NAME. The type tag tells a reader the
//     encoding, which is what Xutf8SetWMProperties does in Xlib.
//
// If either atom failed to intern (0), the fallback is the old Latin-1 write,
// which is still correct for pure-ASCII titles.
func setWindowTitle(conn *xgb.Conn, win xproto.Window, p *platformState, title string) {
	b := []byte(title)
	n := uint32(len(b))
	if p.atomUTF8 == 0 {
		xproto.ChangeProperty(conn, xproto.PropModeReplace, win,
			xproto.AtomWmName, xproto.AtomString, 8, n, b)
		return
	}
	xproto.ChangeProperty(conn, xproto.PropModeReplace, win,
		xproto.AtomWmName, p.atomUTF8, 8, n, b)
	if p.atomNetWMName != 0 {
		xproto.ChangeProperty(conn, xproto.PropModeReplace, win,
			p.atomNetWMName, p.atomUTF8, 8, n, b)
	}
}

// XSizeHints flag bits (Xutil.h). Only the two size bounds are used;
// the rest of the structure is left zeroed.
const (
	sizeHintPMinSize = 1 << 4
	sizeHintPMaxSize = 1 << 5
)

// sizeHintWords is the length of XSizeHints in 32-bit words. The
// property is written whole even though only a few words are set,
// because window managers read it by fixed offset.
const sizeHintWords = 18

// maxSizeHintExtent is the largest extent an X drawable coordinate can
// carry, since they are 16-bit signed. Stands in for "no maximum".
const maxSizeHintExtent = 1<<15 - 1

// setSizeHints writes WM_NORMAL_HINTS so the window manager enforces
// the resize bounds. X11 has no resizable style bit — this property is
// the only way to constrain a drag, which is also why it is what makes
// WindowCfg.FixedSize work here (WindowSizeLimits reports a fixed
// window as min == max).
//
// Sizes must be physical pixels, since that is the unit CreateWindow
// was given; the caller scales before calling. A window with nothing
// constrained writes no property at all, leaving the WM's defaults.
func setSizeHints(conn *xgb.Conn, win xproto.Window, limits gui.SizeLimits) {
	if limits.None() {
		return
	}
	writeSizeHints(conn, win, limits)
}

// writeSizeHints is setSizeHints for a window that may hold a property
// to replace, so empty limits are written too.
func writeSizeHints(conn *xgb.Conn, win xproto.Window, limits gui.SizeLimits) {
	words := sizeHintWordsFor(limits)

	buf := make([]byte, 0, sizeHintWords*4)
	for _, wd := range words {
		buf = append(buf,
			byte(wd), byte(wd>>8), byte(wd>>16), byte(wd>>24))
	}
	xproto.ChangeProperty(conn, xproto.PropModeReplace, win,
		xproto.AtomWmNormalHints, xproto.AtomWmSizeHints, 32,
		sizeHintWords, buf)
}

// sizeHintWordsFor lays the limits out in the XSizeHints word order.
// Split from setSizeHints so the flag bits and the word offsets -- the
// part a window manager reads positionally, and the easiest thing here
// to get wrong -- are testable without an X server.
func sizeHintWordsFor(limits gui.SizeLimits) [sizeHintWords]uint32 {
	var words [sizeHintWords]uint32
	// A flag covers both axes at once, so a one-axis limit still has to
	// say something about the other. For a minimum, zero already means
	// "no floor", so an unset axis is written as it stands.
	if limits.MinW > 0 || limits.MinH > 0 {
		words[0] |= sizeHintPMinSize
		words[5] = uint32(limits.MinW)
		words[6] = uint32(limits.MinH)
	}
	// A maximum has no such luck: zero there would read as "0 pixels"
	// and pin the window shut, so an unset axis needs maxHintOr.
	if limits.MaxW > 0 || limits.MaxH > 0 {
		words[0] |= sizeHintPMaxSize
		words[7] = maxHintOr(limits.MaxW)
		words[8] = maxHintOr(limits.MaxH)
	}
	return words
}

// maxHintOr substitutes a practically unbounded extent for an unset
// axis. X11 has no "no maximum" sentinel, and a zero would pin the
// window shut, so an unconstrained axis gets the largest size the
// 16-bit X drawable coordinate space can express. A set value is
// already inside that range: gui.WindowSizeLimits caps every bound at
// the same ceiling.
func maxHintOr(v int) uint32 {
	if v <= 0 {
		return maxSizeHintExtent
	}
	return uint32(v)
}

// setupCloseProtocol registers WM_DELETE_WINDOW so the window manager's
// close button delivers a ClientMessage instead of killing the client.
func setupCloseProtocol(conn *xgb.Conn, win xproto.Window) xproto.Atom {
	protocols := internAtom(conn, "WM_PROTOCOLS")
	del := internAtom(conn, "WM_DELETE_WINDOW")
	if protocols == 0 || del == 0 {
		return del
	}
	buf := []byte{
		byte(del), byte(del >> 8), byte(del >> 16), byte(del >> 24),
	}
	xproto.ChangeProperty(conn, xproto.PropModeReplace, win,
		protocols, xproto.AtomAtom, 32, 1, buf)
	return del
}

func loadKeymap(conn *xgb.Conn, setup *xproto.SetupInfo) *xproto.GetKeyboardMappingReply {
	count := byte(setup.MaxKeycode - setup.MinKeycode + 1)
	km, err := xproto.GetKeyboardMapping(conn, setup.MinKeycode, count).Reply()
	if err != nil {
		return nil
	}
	return km
}

func loadCursors(p *platformState) {
	fid, err := p.conn.NewId()
	if err != nil {
		return
	}
	font := xproto.Font(fid)
	xproto.OpenFont(p.conn, font, uint16(len("cursor")), "cursor")

	// The core cursor font ignores the Xcursor size and never scales
	// for HiDPI (issue #453), so every shape prefers the desktop's
	// Xcursor theme, uploaded via the RENDER extension. The font glyph
	// is the per-shape fallback when no themed cursor is available (no
	// theme, no RENDER, parse error) — never a hard error.
	loadGlyph := func(glyph uint16) xproto.Cursor {
		cid, cerr := p.conn.NewId()
		if cerr != nil {
			return 0
		}
		c := xproto.Cursor(cid)
		xproto.CreateGlyphCursor(p.conn, c, font, font,
			glyph, glyph+1,
			0, 0, 0, 0xffff, 0xffff, 0xffff)
		return c
	}

	// Theme and size are resolved once: each step reads X root-window
	// properties. The resolved size is already in device pixels — the
	// compositor/settings daemon publishes the scaled value to X
	// clients (mutter multiplies cursor-size by the scale factor for
	// XSETTINGS and XCURSOR_SIZE), and libXcursor applies no scale of
	// its own. Multiplying by p.scale here doubled the cursor on a
	// 200% desktop (issue #453 follow-up).
	theme := xcursorThemeName(p.conn, p.root)
	size := xcursorThemeSize(p.conn, p.root)
	load := func(names []string, glyph uint16) xproto.Cursor {
		if c := xcursorThemeCursor(p, theme, size, names); c != 0 {
			return c
		}
		return loadGlyph(glyph)
	}
	p.cursors[gui.CursorDefault] = load(leftPtrCursorNames, xcLeftPtr)
	p.cursors[gui.CursorArrow] = load(leftPtrCursorNames, xcLeftPtr)
	p.cursors[gui.CursorIBeam] = load(xtermCursorNames, xcXterm)
	p.cursors[gui.CursorCrosshair] = load(crosshairCursorNames, xcCrosshair)
	p.cursors[gui.CursorPointingHand] = load(handCursorNames, xcHand2)
	p.cursors[gui.CursorResizeEW] = load(hResizeCursorNames, xcSbHDoubleArrow)
	p.cursors[gui.CursorResizeNS] = load(vResizeCursorNames, xcSbVDoubleArrow)
	p.cursors[gui.CursorResizeNWSE] = load(nwseCursorNames, xcBottomRightCorner)
	p.cursors[gui.CursorResizeNESW] = load(neswCursorNames, xcBottomLeftCorner)
	p.cursors[gui.CursorResizeAll] = load(moveCursorNames, xcFleur)
	p.cursors[gui.CursorNotAllowed] = load(notAllowedCursorNames, xcXCursor)
	// Grabbing falls back to the closed-hand glyph: the core font
	// has no fist, and hand2 already serves the pointing hand.
	// Themes resolve "grab"/"grabbing" properly first.
	p.cursors[gui.CursorGrab] = load(grabCursorNames, xcHand1)
	p.cursors[gui.CursorGrabbing] = load(grabbingCursorNames, xcHand2)
	// X protocol ordering runs the glyph-cursor creations queued above
	// before this closes the font.
	xproto.CloseFont(p.conn, font)
}

// mapAtStart maps a new window, unless the app hid it before the
// backend started (issue #1270). Such a window stays unmapped and
// Window.Show maps it later.
func mapAtStart(w *gui.Window, conn *xgb.Conn, win xproto.Window) {
	if !w.IsVisible() {
		return
	}
	xproto.MapWindow(conn, win)
}
