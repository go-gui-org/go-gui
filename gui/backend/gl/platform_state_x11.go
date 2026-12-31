//go:build linux && !js && !android

package gl

import (
	"image"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/randr"
	"github.com/jezek/xgb/xproto"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/atspi"
	"github.com/go-gui-org/go-gui/gui/backend/ibus"
)

// platformState holds the X11 windowing + EGL state for the GL backend.
type platformState struct {
	// wl is non-nil for a window on the native Wayland backend
	// (wayland_linux.go). The X11 fields then stay zero.
	wl *wlWindow

	// a11y is the window's AT-SPI bridge, once A11yInit made it, and focused
	// is whether the window has the keyboard. The focus and title hooks give
	// the bridge both (a11y_linux.go). The pointer is atomic because a title
	// can be set from another goroutine.
	a11y    atomic.Pointer[atspi.Bridge]
	focused bool

	// hiddenTitlebar records DecorationHiddenTitlebar, on X11 and Wayland.
	hiddenTitlebar bool
	// noFrame records that the window asked for no window manager frame
	// (wantsNoFrame), so it has none to measure.
	noFrame bool

	conn     *xgb.Conn
	wakeConn *xgb.Conn
	window   xproto.Window

	// wakeMu serializes wake against destroy's teardown of wakeConn. A
	// detached input-method reader can still be in wake when the window
	// closes; without this, wake could send on a connection destroy is
	// closing. Uncontended outside teardown, so the per-redraw cost is
	// one mutex pair, not a server round trip.
	wakeMu sync.Mutex

	eglDpy     uintptr
	eglConfig  uintptr
	eglSurface uintptr
	eglContext uintptr
	// presented: swap ran, so the window's surface has a buffer.
	presented bool

	// softMode: the CPU renderer was chosen (#1265), by GOGUI_RENDERER=soft
	// or by pickRenderer's probe with the variable unset, so this
	// window has no EGL display, surface or context and no GL function
	// table. Set before anything can fail, so Destroy knows not to touch GL.
	// soft is the present state, nil until initSoftX11 succeeds.
	softMode bool
	soft     *softPresent

	// lockedTid is the OS thread New locked its goroutine to, handed to
	// Destroy so it can release that lock (#827). Zero once released, or
	// when New failed and released it itself.
	lockedTid int

	cursors   [13]xproto.Cursor
	curCursor xproto.Cursor

	wmDelete xproto.Atom
	wakeAtom xproto.Atom
	// atomOpacity caches _NET_WM_WINDOW_OPACITY. An atom is fixed for
	// the life of a connection, and a fade animation would otherwise
	// pay a blocking InternAtom round trip every frame. Zero means
	// not interned yet.
	atomOpacity xproto.Atom
	keymap      *xproto.GetKeyboardMappingReply
	minKeycode  xproto.Keycode
	// xkbOpcode is the XKB extension's major opcode once the backend uses
	// it, else 0; xkbMap is the server's XKB key symbols, nil when the
	// extension or its GetMap reply is unavailable (xkbmap_x11.go).
	xkbOpcode byte
	xkbMap    *xkbKeySyms
	// numLockMask and level3Mask are the state bits of the modifiers
	// that hold Num_Lock and ISO_Level3_Shift; latinGroups tells which of
	// the keyboard's groups types Latin letters (keys_x11.go).
	numLockMask, level3Mask uint16
	latinGroups             [xkbMaxGroups]bool
	// pressed holds what each held key reported on its press, by X11
	// keycode, so its release repeats it (#1188).
	pressed [256]pressedKey
	// keysDown marks the keycodes pressed and not yet released: a press of
	// one is an autorepeat. repeating and lastPress* keep that answer for the
	// key an input method forwards back.
	keysDown        [256]bool
	repeating       [256]bool
	lastPressSym    uint32
	lastPressRepeat bool
	// repeatSendsRelease is set when the server refused detectable autorepeat.
	// A key release is then kept in heldRelease (holding) until the next event
	// shows whether it is half of a repeat (holdRelease).
	repeatSendsRelease bool
	holding            bool
	heldRelease        xproto.KeyReleaseEvent
	// releaseDeadline is when heldRelease stops waiting for its press.
	releaseDeadline time.Time

	// Selections. X11 has two independent text buffers: CLIPBOARD (explicit
	// copy/paste) and PRIMARY (filled by selecting text, pasted with the
	// middle button). Both are served by the same ownership machinery, so
	// each keeps its own cached text and owner flag while sharing the atoms
	// and the read connection below.
	atomClipboard xproto.Atom
	atomUTF8      xproto.Atom
	atomTargets   xproto.Atom
	atomClipProp  xproto.Atom
	// atomNetWMName is _NET_WM_NAME, the EWMH title property. Cached
	// because a child program can retitle the window several times a
	// second (terminal spinners), and interning is a server round trip.
	atomNetWMName xproto.Atom
	clipboardText string
	ownsClipboard bool
	primaryText   string
	ownsPrimary   bool
	clipReadConn  *xgb.Conn     // dedicated connection for reads
	clipReadWin   xproto.Window // requestor window on clipReadConn

	// Per-monitor DPI (RandR). root anchors monitor queries; curCrtc is
	// the CRTC the window currently sits on; lastRootXY caches the last
	// root-relative position so ConfigureNotify only rescans on a move.
	// xwayland is true when the server is Xwayland: the compositor then
	// owns the scale, so per-monitor RandR DPI is not used (#918).
	root        xproto.Window
	haveRandr   bool
	xwayland    bool
	curCrtc     randr.Crtc
	lastRootX   int16
	lastRootY   int16
	haveLastPos bool

	// Last mouse-press position in root coordinates, kept for
	// _NET_WM_MOVERESIZE: the window manager needs the press that
	// started the gesture, which the Go-side event no longer carries.
	pressRootX  int16
	pressRootY  int16
	pressButton byte
	havePress   bool

	physW, physH int32
	scale        float32
	// scaleAt is the root point scale was read at: 0,0 for a new window, then
	// the origin maybeRescaleDPI used. lastRootX/Y can differ, because other
	// callers refresh them without a rescale.
	scaleAt image.Point
	// ownerRects are the monitors of the last Screens read, and owner is the
	// index in them of the one that got scale, or -1. Before the first read,
	// the zero values (index 0 of an empty list) match no lookup, so a move
	// reports a change.
	ownerRects []image.Rectangle
	owner      int
	// scaleFromXft is set when scale came from Xft.dpi, not from RandR.
	scaleFromXft bool

	// limits holds the configured resize bounds in logical pixels, kept
	// so a DPI change can rewrite WM_NORMAL_HINTS at the new scale
	// without re-reading the window config.
	limits gui.SizeLimits

	// stateAtoms are the _NET_WM_STATE atoms. fullscreen is the state
	// the max-size hint was last written for, and maximized and
	// stateHidden what _NET_WM_STATE last said. unmapped is true between
	// UnmapNotify and MapNotify.
	stateAtoms x11StateAtoms
	// screenAtoms: root properties behind EventScreensChanged.
	screenAtoms x11ScreenAtoms
	fullscreen  bool
	maximized   bool
	stateHidden bool
	unmapped    bool

	// Input method. On X11, ime is nil only when the input method refused
	// the context; when none is reachable yet it is a lost client that
	// redials in the background (#1570), and key presses keep going
	// straight through the keysym path until one succeeds. imeBuf
	// is reused by drainIME to keep the handoff allocation-free.
	// imeRect caches the last caret rect reported to IBus in root
	// pixels, so the per-frame re-report from the render path costs
	// a comparison instead of a D-Bus call. imeLocal is the same rect as
	// gui reported it, in logical window coordinates: a window move sends
	// it again against the new origin (imeResendRect).
	ime         *ibus.Client
	imeBuf      []ibus.Event
	imeEvts     []gui.Event
	imeRect     [4]int32
	imeLocal    [4]int32
	imeHaveRect bool

	// Dead-key / Multi_key composition for the raw keysym path (see
	// compose_x11.go). Only consulted after the input method declines
	// a key press.
	compose compose

	w   *gui.Window
	evt gui.Event // reused per event to avoid per-event allocation
}

func (p *platformState) makeCurrent() {
	eglMakeCurrent(p.eglDpy, p.eglSurface, p.eglSurface, p.eglContext)
}

func (p *platformState) swap() {
	if eglSwapBuffers(p.eglDpy, p.eglSurface) != 0 {
		p.presented = true
	}
}

func (p *platformState) drawableSize() (int32, int32) { return p.physW, p.physH }

// perMonitorDPI reports whether the scale follows the RandR DPI of the
// monitor the window is on. That needs RandR, and is off under Xwayland,
// where the compositor scales the buffer (#918).
func (p *platformState) perMonitorDPI() bool { return p.haveRandr && !p.xwayland }

func (p *platformState) dpiScale() float32 {
	if p.scale <= 0 {
		return 1
	}
	return p.scale
}

func (p *platformState) setCursor(mc gui.MouseCursor) {
	if int(mc) >= len(p.cursors) {
		return
	}
	c := p.cursors[mc]
	if c == 0 {
		c = p.cursors[gui.CursorDefault]
	}
	if c == p.curCursor {
		return
	}
	p.curCursor = c
	xproto.ChangeWindowAttributes(p.conn, p.window,
		xproto.CwCursor, []uint32{uint32(c)})
}

// wake sends a no-op ClientMessage to our own window from a second
// connection so the event-pump goroutine unblocks from WaitForEvent.
//
// Deliberately unchecked. Every redraw request calls this (see
// (*gui.Window).InvalidateLayout), and the overwhelming majority already run
// on the frame thread where the loop is not parked and the wake is
// redundant — so it must not cost a server round trip. It does not:
// xgb's NewRequest hands the buffer to the sendRequests goroutine and
// blocks until writeBuffer has put it on the wire, so the message is
// flushed by the time this returns. Check() would only add a wait for an
// error reply, and the error was never actionable here anyway.
//
// Nothing drains errors from wakeConn, so its cookie buffer still forces
// an occasional round trip once it fills (xgb amortizes this at one per
// cookieBuffer requests, ~1000) — bounded, and not per call.
func (p *platformState) wake() {
	p.wakeMu.Lock()
	defer p.wakeMu.Unlock()
	if p.wakeConn == nil {
		return
	}
	ev := xproto.ClientMessageEvent{
		Format: 32,
		Window: p.window,
		Type:   p.wakeAtom,
		Data:   xproto.ClientMessageDataUnionData32New([]uint32{0, 0, 0, 0, 0}),
	}
	xproto.SendEvent(p.wakeConn, false, p.window, 0, string(ev.Bytes()))
}

// releaseThread undoes New's runtime.LockOSThread, once.
//
// Leaving the lock held is harmless for an app, whose main goroutine is
// locked from init and never exits. It is not harmless for a goroutine that
// returns after Destroy, as every test does: the Go runtime then terminates
// that goroutine's OS thread. On linux/arm64 under CGO_ENABLED=0 thread exit
// runs through purego's fakecgo threadentry_trampoline. Before purego v0.11.0
// that trampoline corrupted the frame pointer it returned to glibc with, and
// the process segfaulted (#827). The bump to v0.11.1 fixes the crash. This
// unlock still matters: without it, every Destroyed backend costs its caller
// an OS thread.
//
// The unlock applies only on the thread New locked. A locked goroutine owns
// its thread, so a matching tid means Destroy runs on New's goroutine. A
// Destroy called from any other goroutine must not unlock, because that
// would release a lock that goroutine took for its own reasons. In that case
// the lock is left held, exactly as before this fix.
func (p *platformState) releaseThread() {
	if p.lockedTid == 0 || p.lockedTid != syscall.Gettid() {
		return
	}
	p.lockedTid = 0
	runtime.UnlockOSThread()
}

func (p *platformState) destroy() {
	if p.wl != nil {
		p.destroyWayland()
		return
	}
	if p.ime != nil {
		p.ime.Close()
		p.ime = nil
	}
	if p.conn != nil {
		for _, c := range p.cursors {
			if c != 0 {
				xproto.FreeCursor(p.conn, c)
			}
		}
	}
	if p.eglDpy != 0 {
		eglMakeCurrent(p.eglDpy, 0, 0, 0)
		if p.eglContext != 0 {
			eglDestroyContext(p.eglDpy, p.eglContext)
			p.eglContext = 0
		}
		if p.eglSurface != 0 {
			eglDestroySurface(p.eglDpy, p.eglSurface)
			p.eglSurface = 0
		}
		// Only this window's context and surface are gone so far. The
		// display is shared by every open window (#1284), so it is
		// terminated by the last one to close.
		if eglDisplayRelease(p.eglDpy) {
			eglTerminate(p.eglDpy)
		}
		p.eglDpy = 0
	}
	if p.conn != nil && p.window != 0 {
		xproto.DestroyWindow(p.conn, p.window)
		p.window = 0
	}
	if p.wakeConn != nil {
		p.wakeMu.Lock()
		if p.wakeConn != nil {
			p.wakeConn.Close()
			p.wakeConn = nil
		}
		p.wakeMu.Unlock()
	}
	if p.clipReadConn != nil {
		p.clipReadConn.Close()
		p.clipReadConn = nil
	}
	if p.conn != nil {
		p.conn.Close()
		p.conn = nil
	}
}

// xEventSource is the one method of *xgb.Conn the event pump needs;
// tests substitute a scripted source.
type xEventSource interface {
	WaitForEvent() (xgb.Event, xgb.Error)
}

// pumpXEvents reads X events on a dedicated goroutine and forwards them
// on ch. It closes ch when the connection ends so the main loop exits.
//
// src is captured once by the caller, on the main goroutine, and never
// re-read from platformState: destroy() sets p.conn to nil after closing
// it, and a pump that re-read the field each iteration raced that write
// and dereferenced nil on shutdown (issue #701). The captured *xgb.Conn
// stays valid after Close — WaitForEvent then reports (nil, nil), which
// ends the loop below.
func pumpXEvents(src xEventSource, ch chan<- xgb.Event) {
	for {
		ev, err := src.WaitForEvent()
		if ev == nil && err == nil {
			close(ch) // connection closed
			return
		}
		// A lone X error (ev == nil, err != nil) is dropped; the
		// connection is still live.
		if ev != nil {
			ch <- ev
		}
	}
}
