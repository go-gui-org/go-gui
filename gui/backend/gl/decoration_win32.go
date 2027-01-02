//go:build windows && !js

package gl

import (
	"unsafe"

	"github.com/go-gui-org/go-gui/gui"
	"golang.org/x/sys/windows"
)

var (
	pMonitorFromWindow = user32.NewProc("MonitorFromWindow")
	pGetMonitorInfoW   = user32.NewProc("GetMonitorInfoW")

	pEnumDisplayMonitors = user32.NewProc("EnumDisplayMonitors")
	shcore               = windows.NewLazySystemDLL("shcore.dll")
	pGetDpiForMonitor    = shcore.NewProc("GetDpiForMonitor")

	pDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")

	pGetSystemMetricsForDpi = user32.NewProc("GetSystemMetricsForDpi")
)

const (
	// Window styles for a frameless window. WS_POPUP drops the caption;
	// WS_THICKFRAME is kept anyway because it is what gives the window
	// OS resize, Aero snap and the drop shadow. The caption strip it
	// would otherwise reserve is removed in WM_NCCALCSIZE.
	wsPopup       = 0x80000000
	wsThickFrame  = 0x00040000
	wsMinimizeBox = 0x00020000
	wsMaximizeBox = 0x00010000

	wmNcCalcSize    = 0x0083
	wmNcHitTest     = 0x0084
	wmNcActivate    = 0x0086
	wmGetMinMaxInfo = 0x0024
	wmSysCommand    = 0x0112

	scSize = 0xF000
	scMove = 0xF010

	htCaption  = 2
	htRight    = 11
	htTop      = 12
	htTopLeft  = 13
	htTopRight = 14

	// GetSystemMetrics indexes for the sizing frame. SM_CYFRAME is the
	// frame height, and SM_CXPADDEDBORDER the extra border that
	// Windows 10 and 11 add to it.
	smCyFrame        = 33
	smCxPaddedBorder = 92

	// hitBandPx is the height of the top resize band of a hidden-title-bar
	// window, in logical pixels.
	hitBandPx = 4

	// WMSZ_* resize directions for SC_SIZE.
	wmszLeft        = 1
	wmszRight       = 2
	wmszTop         = 3
	wmszTopLeft     = 4
	wmszTopRight    = 5
	wmszBottom      = 6
	wmszBottomLeft  = 7
	wmszBottomRight = 8

	monitorDefaultToNearest = 0x0002

	// DWMWA_USE_IMMERSIVE_DARK_MODE. Windows 10 before 20H1 (1809 to
	// 1909) knows the attribute as 19.
	dwmwaUseImmersiveDarkMode    = 20
	dwmwaUseImmersiveDarkModeOld = 19

	// SetWindowPos flags for a frame repaint that leaves position, size,
	// stacking and focus alone.
	swpNoSize            = 0x0001
	swpNoMove            = 0x0002
	swpFrameChanged      = 0x0020
	titlebarRepaintFlags = swpNoMove | swpNoSize | swpNoZOrder |
		swpNoActivate | swpFrameChanged
)

// monitorInfo mirrors MONITORINFO.
type monitorInfo struct {
	cbSize    uint32
	rcMonitor rectW
	rcWork    rectW
	dwFlags   uint32
}

// pointL mirrors POINT.
type pointL struct {
	x, y int32
}

// minMaxInfo mirrors MINMAXINFO.
type minMaxInfo struct {
	ptReserved     pointL
	ptMaxSize      pointL
	ptMaxPosition  pointL
	ptMinTrackSize pointL
	ptMaxTrackSize pointL
}

// windowStyleFor picks the CreateWindowEx style for a config. Split out
// of New so the mapping is unit testable without a window.
func windowStyleFor(cfg gui.WindowCfg) uintptr {
	style := uintptr(wsClipSiblings | wsClipChildren)
	switch {
	case cfg.Decorations == gui.DecorationNone && cfg.FixedSize:
		// No resize border either: only the popup shell remains.
		style |= wsPopup
	case cfg.Decorations == gui.DecorationNone:
		style |= wsPopup | wsThickFrame | wsMinimizeBox | wsMaximizeBox
	case cfg.FixedSize:
		style |= wsFixed
	default:
		// DecorationHiddenTitlebar keeps the standard frame: snap, the
		// Alt+Space menu and the animations need it. WM_NCCALCSIZE
		// removes the caption (hiddenTitlebarClientRect).
		style |= wsOverlappedWindow
	}
	return style
}

// wmszFor maps a WindowEdge to the WMSZ_* direction SC_SIZE expects.
func wmszFor(edge gui.WindowEdge) uintptr {
	switch edge {
	case gui.EdgeTopLeft:
		return wmszTopLeft
	case gui.EdgeTop:
		return wmszTop
	case gui.EdgeTopRight:
		return wmszTopRight
	case gui.EdgeRight:
		return wmszRight
	case gui.EdgeBottomRight:
		return wmszBottomRight
	case gui.EdgeBottom:
		return wmszBottom
	case gui.EdgeBottomLeft:
		return wmszBottomLeft
	case gui.EdgeLeft:
		return wmszLeft
	}
	return 0
}

// win32MaxExtent caps a client side, matching the cap SizeLimits.Scaled
// puts on a limit.
const win32MaxExtent = 32767

// clientExtent converts a logical client side to physical pixels for the
// initial window size. It must do the same math as SizeLimits.Scaled: a
// float32 product, truncated, kept in [1, win32MaxExtent]. With a scale
// that is not exact in binary, such as GOGUI_DEVICE_SCALE=1.3, a float64
// product truncates 10 to 12 while the float32 one gives 13. Under
// FixedSize the floor would then sit 1px above the created size, and the
// window would grow by that pixel when it opens (#984). The clamp is done
// in float, because the int32 conversion is undefined out of range.
func clientExtent(logical int, scale float32) int32 {
	v := float32(logical) * scale
	if !(v >= 1) {
		return 1
	}
	if v > win32MaxExtent {
		return win32MaxExtent
	}
	return int32(v)
}

// trackSizeFor converts logical content-size limits into the outer
// frame track sizes WM_GETMINMAXINFO reports. Windows sizes a window by
// its whole frame, but WindowCfg speaks in client area, so the same
// AdjustWindowRectExForDpi expansion New applies to Width/Height is
// applied here — otherwise a MinWidth would mean a smaller client area
// on Windows than on the other platforms.
//
// dpi is the monitor DPI and sizes the frame, which Windows draws at the
// real DPI. scale converts the client bounds and is the effective scale
// (GOGUI_DEVICE_SCALE when set), so a limit means the same client area
// as the content laid out at that scale (#984).
//
// Returns zeroed points for the axes with no limit; the caller leaves
// those fields of MINMAXINFO alone so Windows keeps its defaults. Split
// out of the message handler so the conversion is unit testable without
// a window, and so the handler itself stays allocation-free.
func trackSizeFor(limits gui.SizeLimits, style uintptr, dpi uint32, scale float32) (minTrack, maxTrack pointL) {
	if limits.None() {
		// Nothing to measure, and no reason to pay for the syscall on
		// the ordinary window that sets no bounds at all.
		return minTrack, maxTrack
	}
	// The frame overhead is the same for both bounds, so it is measured
	// once against an empty client rect rather than per bound. A frameless
	// window (WS_POPUP) has none: WM_NCCALCSIZE gives it no non-client
	// area, so its client area is the whole window, while
	// AdjustWindowRectExForDpi still counts the resize border of
	// WS_THICKFRAME. With that border added, a MinWidth of 200 stopped
	// the client at 214 at 100 % (measured).
	var frameW, frameH int32
	if style&wsPopup == 0 {
		var rc rectW
		pAdjustRectDpi.Call(uintptr(unsafe.Pointer(&rc)), style, 0, 0, uintptr(dpi))
		frameW = rc.right - rc.left
		frameH = rc.bottom - rc.top
	}

	// SizeLimits.Scaled owns the logical -> physical conversion for
	// every backend, so a MinWidth resolves to the same client size
	// here as it does on X11.
	phys := limits.Scaled(scale)
	if phys.MinW > 0 {
		minTrack.x = int32(phys.MinW) + frameW
	}
	if phys.MinH > 0 {
		minTrack.y = int32(phys.MinH) + frameH
	}
	if phys.MaxW > 0 {
		maxTrack.x = int32(phys.MaxW) + frameW
	}
	if phys.MaxH > 0 {
		maxTrack.y = int32(phys.MaxH) + frameH
	}
	return minTrack, maxTrack
}

// applySizeLimits answers WM_GETMINMAXINFO with the configured track
// sizes. Each axis is written only when it is constrained, so an unset
// axis keeps the default Windows already put in the struct.
func (b *Backend) applySizeLimits(lparam uintptr) bool {
	if lparam == 0 {
		return false
	}
	minT, maxT := b.plat.minTrack, b.plat.maxTrack
	if minT == (pointL{}) && maxT == (pointL{}) {
		return false
	}
	mmi := (*minMaxInfo)(ptrFromLParam(lparam))
	if minT.x > 0 {
		mmi.ptMinTrackSize.x = minT.x
	}
	if minT.y > 0 {
		mmi.ptMinTrackSize.y = minT.y
	}
	// ptMaxTrackSize caps the maximize button as well as the drag,
	// which matches what setContentMaxSize: does on macOS.
	if maxT.x > 0 {
		mmi.ptMaxTrackSize.x = maxT.x
	}
	if maxT.y > 0 {
		mmi.ptMaxTrackSize.y = maxT.y
	}
	return true
}

// outerSize turns the client rect that AdjustWindowRectExForDpi grew into the
// window size. A hidden-title-bar window has no caption or top border, since
// WM_NCCALCSIZE takes them away, so it is that much shorter and its client area
// keeps the size the app asked for. topFrame is what was dropped.
func outerSize(cfg gui.WindowCfg, rc rectW) (w, h, topFrame int32) {
	w = rc.right - rc.left
	h = rc.bottom - rc.top
	if cfg.Decorations == gui.DecorationHiddenTitlebar {
		topFrame = -rc.top
		h -= topFrame
	}
	return w, h, topFrame
}

// dropTopFrame takes the caption and top border out of a track size, for a
// window that has none. An unset axis (0) stays unset.
func dropTopFrame(p pointL, topFrame int32) pointL {
	if p.y > 0 {
		p.y = max(p.y-topFrame, 1)
	}
	return p
}

// registerAndFit registers a new window and fits a frameless one's frame.
// The order matters: the fit's frame change must reach routeMessage, so the
// window is registered first. It must also run before either renderer reads
// the client size.
func registerAndFit(hwnd uintptr, b *Backend) {
	registerWindow(hwnd, b)
	if b.plat.frameless {
		fitFramelessFrame(hwnd)
	}
	if b.plat.hiddenTitlebar {
		// The first WM_NCCALCSIZE came inside CreateWindowExW, before the
		// window was registered, so it still has its caption. A frame
		// change asks again, and routeMessage answers it.
		pSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, titlebarRepaintFlags)
	}
}

// fitFramelessFrame makes a frameless window's client area the whole
// window, at the client size it was created with. A frameless window answers
// WM_NCCALCSIZE with no non-client area, but the first one comes inside
// CreateWindowExW, before the window is registered, and DefWindowProc gives a
// WS_THICKFRAME window its resize border there (a 320x200 client in a 334x214
// window at 100 %, measured). Left like that, the window starts in a state
// that the next frame change (a maximize, a minimize) replaces. A report on
// Windows 11 26H2 showed the content cropped until then (#1424). On a layered
// window, UpdateLayeredWindow's bitmap also covers the whole window, so the
// two sizes must be equal. The frame change sends WM_NCCALCSIZE again, and
// routeMessage answers it before Run.
//
// The size change skips WM_WINDOWPOSCHANGING: through it, DefWindowProc
// holds a WS_THICKFRAME window to its minimum track size, 14x14 at 100 %,
// so an 8x80 client would become 14x80 (measured). Creating the window at
// the client size does not avoid that: CreateWindowExW applies the same
// minimum (measured). The size limits (trackSizeFor) are only answered
// once Run has started, so they did not apply here before either.
//
// The fit is best-effort and its result is not checked: if SetWindowPos
// fails, the window keeps the size it was created with and still works.
func fitFramelessFrame(hwnd uintptr) {
	cw, ch := clientSize(hwnd)
	if cw <= 0 || ch <= 0 {
		// GetClientRect failed, or there is no client area. Setting the
		// window to that size would collapse it.
		return
	}
	pSetWindowPos.Call(hwnd, 0, 0, 0, uintptr(cw), uintptr(ch),
		swpNoMove|swpNoZOrder|swpNoActivate|swpFrameChanged|swpNoSendChanging)
}

// clampMaximizeToWorkArea answers WM_GETMINMAXINFO for a frameless
// window. Zeroing the non-client area in WM_NCCALCSIZE also removes the
// inset Windows normally applies when maximizing, so without this the
// window overhangs every screen edge by the resize border and covers
// the taskbar.
func (b *Backend) clampMaximizeToWorkArea(lparam uintptr) (uintptr, bool) {
	if lparam == 0 || b.plat.hwnd == 0 {
		return 0, false
	}
	mi, ok := windowMonitorInfo(b.plat.hwnd)
	if !ok {
		return 0, false
	}
	mmi := (*minMaxInfo)(ptrFromLParam(lparam))
	// Both rects are in virtual-screen coordinates, but ptMaxPosition
	// is relative to the monitor.
	mmi.ptMaxPosition = pointL{
		x: mi.rcWork.left - mi.rcMonitor.left,
		y: mi.rcWork.top - mi.rcMonitor.top,
	}
	mmi.ptMaxSize = pointL{
		x: mi.rcWork.right - mi.rcWork.left,
		y: mi.rcWork.bottom - mi.rcWork.top,
	}
	return 0, true
}

// ptrFromLParam reinterprets an lparam as the pointer Windows put
// there. A direct unsafe.Pointer(lparam) conversion is what go vet
// warns about, since a uintptr is not a reference the GC tracks — but
// this address belongs to the OS message, not to the Go heap, so
// nothing here can move underneath it.
func ptrFromLParam(l uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&l))
}

// StartWindowDrag hands the pointer to the system move loop, which
// keeps Aero snap working. ReleaseCapture first: the mouse-down that
// got us here left the window holding capture, and SC_MOVE needs it.
func (n *nativePlatform) StartWindowDrag() {
	if n.b == nil || n.b.plat.hwnd == 0 {
		return
	}
	pReleaseCapture.Call()
	pSendMessageW.Call(n.b.plat.hwnd, wmSysCommand, scMove|htCaption, 0)
}

// StartWindowResize hands the pointer to the system resize loop for one
// edge or corner.
func (n *nativePlatform) StartWindowResize(edge gui.WindowEdge) {
	if n.b == nil || n.b.plat.hwnd == 0 {
		return
	}
	dir := wmszFor(edge)
	if dir == 0 {
		return
	}
	pReleaseCapture.Call()
	pSendMessageW.Call(n.b.plat.hwnd, wmSysCommand, scSize|dir, 0)
}

// TitlebarDark switches the caption DWM draws for this window between
// its dark and light variants. Windows draws every window's caption
// light until the app opts in, whatever the system setting; windows
// created with a dark WindowCfg.BgColor (linear luminance < 0.18)
// pre-set dark mode before the first frame, and all other windows stay
// light until TitlebarDark is called.
func (n *nativePlatform) TitlebarDark(dark bool) {
	if n.b == nil || n.b.plat.hwnd == 0 || n.b.plat.titlebarDark == dark {
		return
	}
	if !setImmersiveDarkMode(n.b.plat.hwnd, dark) {
		return
	}
	n.b.plat.titlebarDark = dark
	// Windows 11 repaints the caption at once. Windows 10 keeps the old
	// one until the frame repaints for another reason, such as a focus
	// change or a resize; a frame change repaints it now. It sends no
	// WM_SIZE, so no frame runs inside the caller's.
	pSetWindowPos.Call(n.b.plat.hwnd, 0, 0, 0, 0, 0, titlebarRepaintFlags)
}

// setImmersiveDarkMode sets DWMWA_USE_IMMERSIVE_DARK_MODE, trying the
// attribute's pre-20H1 number when Windows rejects the current one. It
// reports false when Windows knows neither (Windows 10 before 1809).
func setImmersiveDarkMode(hwnd uintptr, dark bool) bool {
	if pDwmSetWindowAttribute.Find() != nil {
		return false
	}
	return dwmSetBool(hwnd, dwmwaUseImmersiveDarkMode, dark) ||
		dwmSetBool(hwnd, dwmwaUseImmersiveDarkModeOld, dark)
}

// dwmSetBool sets a BOOL window attribute and reports whether DWM took
// it. A var so tests can stand in for a Windows build that rejects an
// attribute.
var dwmSetBool = func(hwnd, attr uintptr, v bool) bool {
	var b int32
	if v {
		b = 1
	}
	hr, _, _ := pDwmSetWindowAttribute.Call(hwnd, attr,
		uintptr(unsafe.Pointer(&b)), unsafe.Sizeof(b))
	return hr == 0
}

// hiddenTitlebarClientRect builds the client rect of a hidden-title-bar
// window from two rects of WM_NCCALCSIZE. proposed is the window rect as
// Windows offered it. def is the client rect DefWindowProc computed from it:
// right for the sides and the bottom, but it has the caption (and the top
// resize border) cut off the top. The client area takes the sides and the
// bottom from def and the top from proposed, so the content starts at the
// top of the window. A maximized window extends past the monitor by the
// frame thickness on every side, so its top is moved down by frame. The
// sides and bottom need no such step: def already handles them.
func hiddenTitlebarClientRect(proposed, def rectW, maximized bool, frame int32) rectW {
	r := def
	r.top = proposed.top
	if maximized {
		r.top += frame
	}
	return r
}

// frameThickness is the height of the sizing frame at a DPI, in pixels.
func frameThickness(dpi uint32) int32 {
	if pGetSystemMetricsForDpi.Find() != nil {
		return 0
	}
	f, _, _ := pGetSystemMetricsForDpi.Call(smCyFrame, uintptr(dpi))
	p, _, _ := pGetSystemMetricsForDpi.Call(smCxPaddedBorder, uintptr(dpi))
	return int32(f) + int32(p)
}

// hiddenTitlebarHitTest turns the answer of DefWindowProc into the one
// a hidden-title-bar window needs. Without a caption, the top of the window
// is client area, so the top resize border is gone. The first band rows of
// the window become HTTOP, and the side borders that reach into it become
// the matching corners. A maximized window cannot be resized, so it keeps
// the default. y is the pointer row, top is the window's top row, both in
// screen pixels.
func hiddenTitlebarHitTest(def uintptr, y, top, band int32, maximized bool) uintptr {
	if maximized || y < top || y >= top+band {
		return def
	}
	switch def {
	case htClient:
		return htTop
	case htLeft:
		return htTopLeft
	case htRight:
		return htTopRight
	}
	return def
}

// calcSizeHiddenTitlebar answers WM_NCCALCSIZE for a hidden-title-bar
// window. It lets DefWindowProc size the sides and bottom, then gives the
// top back to the client area. Only a full calculation (wparam set) has the
// params struct in lparam.
func (b *Backend) calcSizeHiddenTitlebar(wparam, lparam uintptr) (uintptr, bool) {
	if wparam == 0 || lparam == 0 || b.plat.hwnd == 0 {
		return 0, false
	}
	// NCCALCSIZE_PARAMS starts with RECT rgrc[3]. rgrc[0] is the proposed
	// window rect on the way in and the client rect on the way out.
	rc := (*rectW)(ptrFromLParam(lparam))
	proposed := *rc
	pDefWindowProcW.Call(b.plat.hwnd, wmNcCalcSize, wparam, lparam)
	maximized := !b.plat.fullscreen && isZoomed(b.plat.hwnd)
	var frame int32
	if maximized {
		frame = frameThickness(dpiForWindow(b.plat.hwnd))
	}
	*rc = hiddenTitlebarClientRect(proposed, *rc, maximized, frame)
	return 0, true
}

// ncCalcSize answers WM_NCCALCSIZE. A frameless window has no non-client
// area; a hidden-title-bar one has none at the top. Any other window falls
// through to DefWindowProc.
func (b *Backend) ncCalcSize(wparam, lparam uintptr) (uintptr, bool) {
	if b.plat.frameless && wparam != 0 {
		return 0, true
	}
	if b.plat.hiddenTitlebar {
		return b.calcSizeHiddenTitlebar(wparam, lparam)
	}
	return 0, false
}

// ncActivate answers WM_NCACTIVATE for a frameless window (#1742).
// WS_THICKFRAME is still in the style, so DefWindowProc paints a sizing frame
// on each activation change. WM_NCCALCSIZE made that area client area, so the
// frame covers content until the next present. With lParam -1, DefWindowProc
// does its activation work and does not repaint the non-client area. Any other
// window falls through to DefWindowProc: a hidden-title-bar one has a real
// side and bottom frame that must follow activation.
func (b *Backend) ncActivate(wparam uintptr) (uintptr, bool) {
	if b.plat.hwnd == 0 || !b.plat.frameless {
		return 0, false
	}
	res, _, _ := pDefWindowProcW.Call(b.plat.hwnd, wmNcActivate, wparam, ^uintptr(0))
	return res, true
}

// hitTestHiddenTitlebar answers WM_NCHITTEST for a hidden-title-bar window.
// Any other window falls through to DefWindowProc.
func (b *Backend) hitTestHiddenTitlebar(lparam uintptr) (uintptr, bool) {
	hwnd := b.plat.hwnd
	if hwnd == 0 || !b.plat.hiddenTitlebar {
		return 0, false
	}
	def, _, _ := pDefWindowProcW.Call(hwnd, wmNcHitTest, 0, lparam)
	var wr rectW
	if ok, _, _ := pGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&wr))); ok == 0 {
		return def, true
	}
	// Fullscreen and fixed-size windows keep the default: the content
	// covers the screen in the first case, and a window that cannot be
	// resized has no band to advertise.
	if b.plat.fullscreen || b.plat.fixedSize {
		return def, true
	}
	band := int32(hitBandPx) * int32(dpiForWindow(hwnd)) / 96
	maximized := isZoomed(hwnd)
	return hiddenTitlebarHitTest(def, hiWordS(lparam), wr.top, band, maximized), true
}

// TitlebarArea reports the strip a DecorationHiddenTitlebar window leaves
// for the app's header. Windows has no native metric for it —
// WM_NCCALCSIZE took the caption away — so it reports none, and
// Window.TitlebarArea fills in the gui default. Windows cannot keep its
// caption buttons either, so the app draws them with gui.WindowControls.
func (n *nativePlatform) TitlebarArea() gui.TitlebarArea {
	return gui.TitlebarArea{}
}
