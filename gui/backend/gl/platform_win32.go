//go:build windows && !js

package gl

import (
	"fmt"
	"log"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"github.com/go-gui-org/go-gui/gui/backend/internal/devscale"
	"github.com/go-gui-org/go-gui/gui/backend/internal/hicon"
	"github.com/go-gui-org/go-gui/gui/backend/internal/winkey"
	"golang.org/x/sys/windows"

	"github.com/go-gui-org/go-gui/gui"
)

// --- Win32 API bindings ---

var (
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	user32   = windows.NewLazySystemDLL("user32.dll")

	pGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	pGlobalAlloc      = kernel32.NewProc("GlobalAlloc")
	pGlobalLock       = kernel32.NewProc("GlobalLock")
	pGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
	pRtlMoveMemory    = kernel32.NewProc("RtlMoveMemory")
	pLstrlenW         = kernel32.NewProc("lstrlenW")

	pRegisterClassExW    = user32.NewProc("RegisterClassExW")
	pCreateWindowExW     = user32.NewProc("CreateWindowExW")
	pDestroyWindow       = user32.NewProc("DestroyWindow")
	pDefWindowProcW      = user32.NewProc("DefWindowProcW")
	pShowWindow          = user32.NewProc("ShowWindow")
	pUpdateWindow        = user32.NewProc("UpdateWindow")
	pPeekMessageW        = user32.NewProc("PeekMessageW")
	pGetMessageTime      = user32.NewProc("GetMessageTime")
	pTranslateMessage    = user32.NewProc("TranslateMessage")
	pDispatchMessageW    = user32.NewProc("DispatchMessageW")
	pPostMessageW        = user32.NewProc("PostMessageW")
	pGetDC               = user32.NewProc("GetDC")
	pReleaseDC           = user32.NewProc("ReleaseDC")
	pMsgWaitForMulti     = user32.NewProc("MsgWaitForMultipleObjectsEx")
	pGetClientRect       = user32.NewProc("GetClientRect")
	pClientToScreen      = user32.NewProc("ClientToScreen")
	pSetWindowTextW      = user32.NewProc("SetWindowTextW")
	pSetWindowPos        = user32.NewProc("SetWindowPos")
	pScreenToClient      = user32.NewProc("ScreenToClient")
	pSetCapture          = user32.NewProc("SetCapture")
	pReleaseCapture      = user32.NewProc("ReleaseCapture")
	pTrackMouseEvent     = user32.NewProc("TrackMouseEvent")
	pValidateRect        = user32.NewProc("ValidateRect")
	pGetDpiForWindow     = user32.NewProc("GetDpiForWindow")
	pGetDpiForSystem     = user32.NewProc("GetDpiForSystem")
	pSetDpiAware         = user32.NewProc("SetProcessDpiAwarenessContext")
	pAdjustRectDpi       = user32.NewProc("AdjustWindowRectExForDpi")
	pOpenClipboard       = user32.NewProc("OpenClipboard")
	pCloseClipboard      = user32.NewProc("CloseClipboard")
	pEmptyClipboard      = user32.NewProc("EmptyClipboard")
	pGetClipboardData    = user32.NewProc("GetClipboardData")
	pSetClipboardData    = user32.NewProc("SetClipboardData")
	pSendMessageW        = user32.NewProc("SendMessageW")
	pSysParamsInfoW      = user32.NewProc("SystemParametersInfoW")
	pSetForegroundWindow = user32.NewProc("SetForegroundWindow")
)

const (
	csVRedraw = 0x0001
	csHRedraw = 0x0002
	csOwnDC   = 0x0020

	wsOverlappedWindow = 0x00CF0000
	wsFixed            = 0x00CA0000 // caption|sysmenu|minimizebox
	wsClipSiblings     = 0x04000000
	wsClipChildren     = 0x02000000

	swShow       = 5
	swRestore    = 9
	swHide       = 0
	pmNoRemove   = 0x0000
	pmRemove     = 0x0001
	cwUseDefault = 0x80000000

	wmSetIcon = 0x0080
	iconBig   = 1 // ICON_BIG: alt-tab
	iconSmall = 0 // ICON_SMALL: titlebar, taskbar

	qsAllInput         = 0x04FF
	mwmoInputAvailable = 0x0004

	// waitInfinite is INFINITE for MsgWaitForMultipleObjectsEx: block
	// until a message arrives. Real window messages and the wake
	// message (PostMessage wmApp) end the wait; nothing periodic does
	// (issue #405).
	waitInfinite = 0xFFFFFFFF

	gmemMoveable  = 0x0002
	cfUnicodeText = 13

	// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 == (HANDLE)-4.
	dpiPerMonitorV2 = ^uintptr(3)

	// maxClipboardChars bounds a clipboard read. Any process can place
	// arbitrarily large text on the clipboard; cap the allocation to
	// avoid an out-of-memory DoS (32 MiB of UTF-16).
	maxClipboardChars = 16 << 20
)

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type pointW struct{ x, y int32 }

// trackMouseEventW mirrors TRACKMOUSEEVENT.
type trackMouseEventW struct {
	cbSize      uint32
	dwFlags     uint32
	hwndTrack   uintptr
	dwHoverTime uint32
}

// trackMouseLeave asks Windows for one WM_MOUSELEAVE when the pointer
// leaves hwnd's client area. Reports whether the request was accepted.
func trackMouseLeave(hwnd uintptr) bool {
	tme := trackMouseEventW{dwFlags: tmeLeave, hwndTrack: hwnd}
	tme.cbSize = uint32(unsafe.Sizeof(tme))
	r, _, _ := pTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
	return r != 0
}

type rectW struct{ left, top, right, bottom int32 }

type msgW struct {
	hwnd     uintptr
	message  uint32
	wParam   uintptr
	lParam   uintptr
	time     uint32
	pt       pointW
	lPrivate uint32
}

// --- window registry (hwnd → Backend) ---

var (
	winMu  sync.Mutex
	winReg = map[uintptr]*Backend{}

	wndProcCallback = syscall.NewCallback(wndProc)
	classOnce       sync.Once
	className       = windows.StringToUTF16Ptr("GoGuiGLWindow")
)

func registerWindow(hwnd uintptr, b *Backend) {
	winMu.Lock()
	winReg[hwnd] = b
	winMu.Unlock()
}

func unregisterWindow(hwnd uintptr) {
	winMu.Lock()
	delete(winReg, hwnd)
	winMu.Unlock()
}

func lookupWindow(hwnd uintptr) *Backend {
	winMu.Lock()
	b := winReg[hwnd]
	winMu.Unlock()
	return b
}

// wndProc is the window procedure. It routes messages to the owning
// Backend, falling back to DefWindowProc for unhandled messages and
// for messages that arrive before the window is fully wired.
func wndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	if b := lookupWindow(hwnd); b != nil {
		if res, handled := b.routeMessage(msg, wparam, lparam); handled {
			return res
		}
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wparam, lparam)
	return r
}

// --- platformState (Win32 + WGL) ---

type platformState struct {
	hwnd  uintptr
	hdc   uintptr
	hglrc uintptr
	hIcon uintptr
	// softMode: GOGUI_RENDERER=soft chose the CPU renderer (#1310). The
	// window then has no pixel format, no hglrc and no kept hdc, and soft
	// draws and presents its frames.
	softMode bool
	soft     *softPresentWin32
	// frameless records DecorationNone: WM_NCCALCSIZE and
	// WM_GETMINMAXINFO only deviate from the default for such a window.
	frameless bool
	// hiddenTitlebar records DecorationHiddenTitlebar.
	hiddenTitlebar bool
	// fixedSize records cfg.FixedSize: such a window has no resize
	// border to advertise in the hidden-title-bar hit test.
	fixedSize bool
	// layered: a Transparent frameless soft window, WS_EX_LAYERED and
	// presented with UpdateLayeredWindow (softpresent_win32.go).
	layered bool
	// transparent records WindowCfg.Transparent, read by the opacity
	// guard. Kept here rather than reached through w, which is nil
	// until Run.
	transparent bool
	// titlebarDark is the caption variant last set by presetDarkTitlebar
	// or TitlebarDark. Windows starts every window light unless
	// presetDarkTitlebar opts in for a dark BgColor.
	titlebarDark bool
	// cloakedForFirstFrame is true while DWMWA_CLOAK keeps a newly shown
	// window hidden until its first frame is rendered and flushed.
	cloakedForFirstFrame bool
	// firstFrameFailCount counts consecutive failed CPU presents while
	// cloakedForFirstFrame is active so a permanently failing surface
	// still uncloaks after maxCloakPresentFailures attempts.
	firstFrameFailCount uint8
	// fullscreen is true from the moment SetWindowFullscreen(true) runs
	// until it is undone. savedStyle and savedPlacement hold what
	// leaving restores.
	fullscreen     bool
	savedStyle     uintptr
	savedPlacement windowPlacement
	// minTrack and maxTrack are the outer-frame resize bounds in
	// physical pixels, precomputed at create time so the
	// WM_GETMINMAXINFO handler does no conversion per message. A zero
	// component means that axis is unconstrained.
	minTrack  pointL
	maxTrack  pointL
	cursors   [13]uintptr
	curCursor uintptr
	// cursorInClient is set by WM_SETCURSOR and cleared on leave.
	// Frame updates must not replace the OS cursor over resize borders,
	// the title bar, or another window.
	cursorInClient bool
	w              *gui.Window
	evt            gui.Event // reused per message to avoid per-event allocation
	highSurr       uint16    // pending UTF-16 high surrogate for WM_CHAR
	held           winkey.HeldKeys
	peekMsg        msgW // altGrCtrl's peek target, reused: Proc.Call escapes it

	// capturing tracks whether this window holds mouse capture, so
	// WM_CAPTURECHANGED can tell our own ReleaseCapture from a
	// revocation. See the wmCaptureChanged case in events_win32.go.
	capturing bool
	// buttonsDown has one bit per mouse button held over this window.
	// Capture is taken on the first press and given up only when the
	// last button is released: a right release during a left drag must
	// keep capture, or the left release outside the window never
	// arrives and the press stays held in gui (#1098).
	buttonsDown uint8
	// trackingLeave is true while a TrackMouseEvent(TME_LEAVE) request
	// is pending. WM_MOUSELEAVE consumes it.
	trackingLeave bool

	// IME state. The two buffers are reused across composition messages
	// so a keystroke costs no allocation; imeRect caches the last caret
	// rect reported to IMM, which the render path re-reports every frame.
	imeBufW     []uint16
	imeAttr     []byte
	imeRect     rectW
	imeHaveRect bool

	// uia is the UI Automation provider, set by A11yInit; nil answers
	// WM_GETOBJECT with the default.
	uia *uiaProvider
}

func (p *platformState) wake() {
	pPostMessageW.Call(p.hwnd, wmApp, 0, 0)
}

// pumpMessages drains all pending window messages, dispatching each
// through wndProc (which delivers gui events synchronously).
func pumpMessages(msg *msgW) {
	for {
		r, _, _ := pPeekMessageW.Call(
			uintptr(unsafe.Pointer(msg)), 0, 0, 0, pmRemove)
		if r == 0 {
			return
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(msg)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(msg)))
	}
}

// waitMessage blocks until a message arrives or the timeout elapses.
// waitInfinite blocks indefinitely; the wake message ends the wait.
func waitMessage(ms uintptr) {
	pMsgWaitForMulti.Call(0, 0, ms, qsAllInput, mwmoInputAvailable)
}

// makeCurrent makes the window's context current. It does nothing when the
// context is current already: with an Intel driver, a clear right after a
// needless wglMakeCurrent could be lost, and the pixels kept the color of the
// clear before (#1675).
func (p *platformState) makeCurrent() {
	if !wglIsCurrent(p.hdc, p.hglrc) {
		makeCurrentFunc(p.hdc, p.hglrc)
	}
}

func (p *platformState) swap() { swapBuffers(p.hdc) }

func (p *platformState) drawableSize() (int32, int32) {
	return clientSize(p.hwnd)
}

func (p *platformState) dpiScale() float32 {
	return windowScale(p.hwnd)
}

// windowScale is the window's DPI as a scale, or GOGUI_DEVICE_SCALE when
// that is set (#971).
func windowScale(hwnd uintptr) float32 {
	return devscale.Apply(float32(dpiForWindow(hwnd)) / 96.0)
}

func (p *platformState) destroy() {
	if p.hglrc != 0 {
		wglMakeCurrent(0, 0)
		wglDeleteContext(p.hglrc)
		p.hglrc = 0
	}
	if p.hdc != 0 && p.hwnd != 0 {
		pReleaseDC.Call(p.hwnd, p.hdc)
		p.hdc = 0
	}
	if p.hwnd != 0 {
		unregisterWindow(p.hwnd)
		pDestroyWindow.Call(p.hwnd)
		p.hwnd = 0
	}
	if p.hIcon != 0 {
		hicon.Destroy(p.hIcon)
		p.hIcon = 0
	}
}

// --- helpers ---

func clientSize(hwnd uintptr) (int32, int32) {
	var r rectW
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return r.right - r.left, r.bottom - r.top
}

// maxWindowIconDim caps the window icon size. 512x512 icons are
// common (app artwork); anything beyond that is a mistake.
const maxWindowIconDim = 1024

// setWindowIcon installs cfg.IconPNG (or the go-gui default) as the
// window's big and small icons via WM_SETICON. The HICON is owned by
// p and released in destroy. A bad icon goes to warn, not to the log: a
// GL attempt that falls back decodes the icon too, and only the attempt
// that opens the window may report it (windowReports).
func setWindowIcon(hwnd uintptr, cfg gui.WindowCfg, p *platformState, warn func(error)) {
	icon := cfg.IconPNG
	if len(icon) == 0 {
		icon = gui.DefaultIconPNG
	}
	h, err := hicon.FromPNG(icon, maxWindowIconDim)
	if err != nil {
		warn(err)
		return
	}
	pSendMessageW.Call(hwnd, wmSetIcon, iconBig, h)
	pSendMessageW.Call(hwnd, wmSetIcon, iconSmall, h)
	p.hIcon = h
}

func dpiForWindow(hwnd uintptr) uint32 {
	r, _, _ := pGetDpiForWindow.Call(hwnd)
	if r == 0 {
		return 96
	}
	return uint32(r)
}

func dpiForSystem() uint32 {
	r, _, _ := pGetDpiForSystem.Call()
	if r == 0 {
		return 96
	}
	return uint32(r)
}

func registerClass(hInstance uintptr) {
	classOnce.Do(func() {
		wc := wndClassExW{
			style:         csHRedraw | csVRedraw | csOwnDC,
			lpfnWndProc:   wndProcCallback,
			hInstance:     hInstance,
			lpszClassName: className,
		}
		hArrow, _, _ := pLoadCursorW.Call(0, idcArrow)
		wc.hCursor = hArrow
		wc.cbSize = uint32(unsafe.Sizeof(wc))
		pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	})
}

// --- lifecycle ---

// New creates the backend of a native Win32 window: OpenGL 3.3 through a
// WGL context, or the CPU renderer presented with GDI (#1310). With
// GOGUI_RENDERER=soft it loads no opengl32.dll; unset, a first window whose
// GL context or binding fails reopens on the CPU renderer, and so does every
// later window (renderer_pick_win32.go).
// exportaudit:keep — lowercase new shadows the Go builtin
func New(w *gui.Window) (*Backend, error) {
	runtime.LockOSThread()
	return openWin32Backend(w, readRendererEnv())
}

// openWin32Window creates w's window, hidden, and registers it, then does
// the setup both renderers share. A soft window has its own class, without
// CS_OWNDC; a Transparent one is layered when frameless and opaque with a
// system frame. The setup's degradation reports go to rep, not to w.
func openWin32Window(w *gui.Window, soft bool, rep *windowReports) (*Backend, error) {
	pSetDpiAware.Call(dpiPerMonitorV2) // best-effort; ignore result
	hInst, _, _ := pGetModuleHandleW.Call(0)
	class := className
	if soft {
		class = registerSoftClass(hInst)
	} else {
		registerClass(hInst)
	}

	cfg := w.Config
	title := cfg.Title
	if title == "" {
		title = "go-gui"
	}
	width := cfg.Width
	if width <= 0 {
		width = 640
	}
	height := cfg.Height
	if height <= 0 {
		height = 480
	}

	style := windowStyleFor(cfg)

	// Size the window so its client area matches the requested size.
	dpi := dpiForSystem()
	// GOGUI_DEVICE_SCALE sizes the client area for the override, so the
	// window keeps its logical size (#971).
	scale := devscale.Apply(float32(dpi) / 96.0)
	rc := rectW{0, 0, clientExtent(width, scale), clientExtent(height, scale)}
	pAdjustRectDpi.Call(uintptr(unsafe.Pointer(&rc)), style, 0, 0, uintptr(dpi))
	winW, winH, topFrame := outerSize(cfg, rc)
	// Resize bounds share the initial size's style, DPI and scale.
	limits := gui.WindowSizeLimits(cfg)
	minTrack, maxTrack := trackSizeFor(limits, style, dpi, scale)
	minTrack, maxTrack = dropTopFrame(minTrack, topFrame), dropTopFrame(maxTrack, topFrame)

	exStyle := softExStyle(soft, cfg)
	hwnd, _, err := pCreateWindowExW.Call(
		exStyle,
		uintptr(unsafe.Pointer(class)),
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(title))),
		style,
		cwUseDefault, cwUseDefault,
		uintptr(winW), uintptr(winH),
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return nil, fmt.Errorf("gl: CreateWindowExW: %w", err)
	}

	b := &Backend{}
	b.plat.hwnd = hwnd
	b.plat.frameless = cfg.Decorations == gui.DecorationNone
	b.plat.hiddenTitlebar = cfg.Decorations == gui.DecorationHiddenTitlebar
	b.plat.fixedSize = cfg.FixedSize
	b.plat.layered = exStyle&wsExLayered != 0
	b.plat.transparent = cfg.Transparent
	b.plat.minTrack = minTrack
	b.plat.maxTrack = maxTrack
	b.presetDarkTitlebar(cfg.BgColor)
	registerAndFit(hwnd, b)
	switch {
	case !cfg.Transparent || b.plat.layered:
		// A layered window's alpha reaches DWM through UpdateLayeredWindow.
	case soft:
		reportSoftTransparency(rep.addTransparency)
	default:
		// Before the pixel format is set: DWM must already be off the
		// opaque composition path when the GL surface is bound to the
		// window, or the first frames composite opaque.
		enableWindowTransparencyFunc(rep.addTransparency, hwnd)
	}
	// Replay a SetWindowOpacity made before the native platform was
	// attached (in OnInit, or before backend.Run).
	if o := w.WindowOpacity(); o < 1 {
		applyWindowOpacityFunc(rep.addOpacity, hwnd,
			fadeRefusal(b.plat.transparent, soft, b.plat.layered), o)
	}
	// Detach the IME until a text widget takes focus and IMEStart
	// re-attaches it, matching the focus gating on macOS and X11. Without
	// this a composition can begin with nothing to render the preedit.
	imeAssociate(hwnd, 0)
	setWindowIcon(hwnd, cfg, &b.plat, rep.addIcon)
	return b, nil
}

// finishWin32Window is the last part of New for either renderer: cursors,
// the clipboard and title hooks, and the first show.
func finishWin32Window(w *gui.Window, b *Backend) {
	hwnd := b.plat.hwnd
	loadCursors(&b.plat)
	b.plat.curCursor = b.plat.cursors[gui.CursorDefault]

	w.SetClipboardFn(func(text string) { setClipboard(hwnd, text) })
	w.SetClipboardGetFn(func() string { return getClipboard(hwnd) })
	w.SetTitleFn(func(t string) {
		pSetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(t))))
	})

	if w.IsVisible() {
		b.cloakForFirstFrame()
	}
	showAtStart(w, hwnd)
}

// Destroy releases all backend resources.
func (b *Backend) Destroy() {
	if b.plat.softMode {
		b.destroySoftWin32()
	} else {
		b.destroyGLResources()
	}
	b.plat.destroy()
}

// SetWindowOpacity fades the whole window. Refused on a Transparent
// window; fadeRefusal says why for each kind.
func (n *nativePlatform) SetWindowOpacity(opacity float32) {
	// Transparent comes from plat, not from plat.w.Config: plat.w is
	// only filled once Run starts, and a nil there would read as "not
	// Transparent" and let the guard through on the one window it
	// exists to refuse.
	p := &n.b.plat
	applyWindowOpacity(p.w.DebugWindowOpacity, p.hwnd,
		fadeRefusal(p.transparent, p.softMode, p.layered), opacity)
}

// showAtStart shows a new window, unless the app hid it before the
// backend started (issue #1270). Such a window stays off the screen and
// Window.Show brings it up later.
func showAtStart(w *gui.Window, hwnd uintptr) {
	if !w.IsVisible() {
		return
	}
	pShowWindow.Call(hwnd, swShow)
	pUpdateWindow.Call(hwnd)
}

// ShowWindow unhides a hidden window, restoring it when minimized,
// and brings it to the foreground (issue #779). SW_RESTORE only for a
// minimized window: on a maximized one it would drop the maximize.
func (n *nativePlatform) ShowWindow() {
	if n.b == nil || n.b.plat.hwnd == 0 {
		return
	}
	cmd := uintptr(swShow)
	if isIconic(n.b.plat.hwnd) {
		cmd = swRestore
	}
	pShowWindow.Call(n.b.plat.hwnd, cmd)
	pSetForegroundWindow.Call(n.b.plat.hwnd)
}

// HideWindow removes the window from the screen without destroying
// it, so a tray menu can bring it back with ShowWindow.
func (n *nativePlatform) HideWindow() {
	if n.b == nil || n.b.plat.hwnd == 0 {
		return
	}
	pShowWindow.Call(n.b.plat.hwnd, swHide)
	n.b.uncloakFirstFrame()
}

// Run starts the event loop. Blocks until the window is closed.
func (b *Backend) Run(w *gui.Window) {
	defer w.WindowCleanup()
	resized := b.attachWin32(w)
	if w.Config.OnInit != nil {
		w.Config.OnInit(w)
	}
	w.SetWakeMainFn(b.plat.wake)
	b.sendStartResize(resized)

	var msg msgW
	for {
		pumpMessages(&msg)
		b.releaseStaleKeys()
		if w.CloseRequested() {
			break
		}
		rendered := b.stepWin32Frame(w)
		b.plat.setCursor(w.MouseCursorState())
		if !rendered {
			// Idle: block until a message arrives instead of polling
			// (issue #405).
			waitMessage(waitInfinite)
		}
	}
}

// Run initializes the backend, runs the event loop, and cleans up on
// exit. A GPU-context failure prints advice and exits non-zero; any
// other error panics. Call RunE for the error-returning variant.
func Run(w *gui.Window) {
	if err := RunE(w); err != nil {
		exitNoGPUOrPanic(err)
	}
}

// RunE initializes the backend, runs the event loop, and cleans up on
// exit. A startup failure is returned as a wrapped error, which is not
// printed, and nothing exits or panics. A normal close returns nil.
// exportaudit:keep — error-returning entry point for app mains (#1706)
func RunE(w *gui.Window) error {
	b, err := New(w)
	if err != nil {
		return fmt.Errorf("gl: %w", err)
	}
	defer b.Destroy()
	b.Run(w)
	return nil
}

// RunApp starts a multi-window event loop. A GPU-context failure
// prints advice and exits non-zero; any other error panics. Call
// RunAppE for the error-returning variant.
func RunApp(app *gui.App, initialWindows ...*gui.Window) {
	if err := RunAppE(app, initialWindows...); err != nil {
		exitNoGPUOrPanic(err)
	}
}

// RunAppE starts a multi-window event loop. Each window is created and
// registered with app. Blocks until the last window closes.
//
// A startup failure is returned as a wrapped error, which is not printed, and
// nothing exits or panics. When a later initial window fails, the windows
// already open are closed; their OnInit has run, so this is not a retry API.
// A normal close returns nil.
// exportaudit:keep — error-returning entry point for app mains (#1706)
//
//nolint:gocyclo // backend event loop
func RunAppE(app *gui.App, initialWindows ...*gui.Window) error {
	runtime.LockOSThread()

	backends := make(map[uintptr]*Backend) // hwnd → backend
	ids := make(map[uintptr]uint32)        // hwnd → app id
	var nextID uint32

	register := func(b *Backend, w *gui.Window) {
		nextID++
		ids[b.plat.hwnd] = nextID
		backends[b.plat.hwnd] = b
		app.Register(nextID, w)
	}

	open := func(w *gui.Window) error {
		b, err := New(w)
		if err != nil {
			return err
		}
		resized := b.attachWin32(w)
		register(b, w)
		w.SetWakeMainFn(b.plat.wake)
		// App-level wake: OpenWindow from another goroutine must unblock
		// the idle wait, which cannot observe the pending channel (issue #405).
		app.SetWakeMainFn(b.plat.wake)
		if w.Config.OnInit != nil {
			w.Config.OnInit(w)
		}
		b.sendStartResize(resized)
		return nil
	}

	// closeRest closes every window still open. A return to the caller, on a
	// failed start or after the main window closes, must leave none behind
	// (#1706).
	closeRest := func() {
		for hwnd, b := range backends {
			b.plat.w.WindowCleanup()
			b.Destroy()
			delete(backends, hwnd)
			app.Unregister(ids[hwnd])
		}
	}

	for _, w := range initialWindows {
		if err := open(w); err != nil {
			closeRest()
			return fmt.Errorf("gl: create window: %w", err)
		}
	}

	var msg msgW
	for {
		// Drain pending window opens.
	drain:
		for {
			select {
			case cfg := <-app.PendingOpen():
				if err := open(gui.NewWindow(cfg)); err != nil {
					log.Printf("gl: open window: %v", err)
				}
			default:
				break drain
			}
		}

		pumpMessages(&msg)
		for _, b := range backends {
			b.releaseStaleKeys()
		}

		// Close windows whose close was requested.
		for hwnd, b := range backends {
			w := b.plat.w
			if w == nil || !w.CloseRequested() {
				continue
			}
			w.WindowCleanup()
			b.Destroy()
			delete(backends, hwnd)
			if app.Unregister(ids[hwnd]) {
				closeRest()
				return nil // the app is done (ExitMode)
			}
			delete(ids, hwnd)
		}
		if len(backends) == 0 {
			return nil
		}

		// The app-level wake posts to a specific hwnd, and a
		// destroyed hwnd silently drops the message. Re-point it at
		// a surviving window so OpenWindow still wakes the idle wait
		// after a close (issue #405).
		for _, b := range backends {
			app.SetWakeMainFn(b.plat.wake)
			break
		}

		// Frame + render each window.
		rendered := false
		for _, b := range backends {
			w := b.plat.w
			if b.stepWin32Frame(w) {
				rendered = true
			}
			b.plat.setCursor(w.MouseCursorState())
		}

		if !rendered {
			// Idle: block until a message arrives instead of polling
			// (issue #405).
			waitMessage(waitInfinite)
		}
	}
}
