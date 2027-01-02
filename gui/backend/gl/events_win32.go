//go:build windows && !js

package gl

import (
	"unicode/utf16"
	"unsafe"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/devscale"
	"github.com/go-gui-org/go-gui/gui/backend/internal/winkey"
)

// Win32 window messages (subset).
const (
	wmSize          = 0x0005
	wmSetFocus      = 0x0007
	wmKillFocus     = 0x0008
	wmPaint         = 0x000F
	wmClose         = 0x0010
	wmEraseBkgnd    = 0x0014
	wmSettingChange = 0x001A
	wmDisplayChange = 0x007E
	wmSetCursor     = 0x0020
	wmKeyDown       = 0x0100
	wmKeyUp         = 0x0101
	wmChar          = 0x0102
	wmSysKeyDown    = 0x0104
	wmSysKeyUp      = 0x0105
	wmMouseMove     = 0x0200
	wmLButtonDown   = 0x0201
	wmLButtonUp     = 0x0202
	wmRButtonDown   = 0x0204
	wmRButtonUp     = 0x0205
	wmMButtonDown   = 0x0207
	wmMButtonUp     = 0x0208
	wmMouseWheel    = 0x020A
	wmMouseHWheel   = 0x020E
	wmDPIChanged    = 0x02E0

	// SetWindowPos flags used when adopting the rect Windows suggests
	// for a new monitor: move and size only, leave stacking and focus.
	swpNoZOrder   = 0x0004
	swpNoActivate = 0x0010

	wmCaptureChanged = 0x0215

	// WM_MOUSELEAVE arrives once per TrackMouseEvent(TME_LEAVE) request,
	// when the pointer leaves the client area.
	wmMouseLeave = 0x02A3
	tmeLeave     = 0x00000002

	wmApp = 0x8000

	htClient      = 1
	htLeft        = 10
	sizeMinimized = 1
	wheelDelta    = 120
	keyRepeatBit  = 0x40000000 // lParam bit 30: previous key state

	// Wheel-speed settings. Windows exposes lines-per-notch (vertical) and
	// chars-per-notch (horizontal) as user preferences; the defaults match
	// a fresh Windows install.
	spiGetWheelScrollLines = 0x0068
	spiGetWheelScrollChars = 0x006C
	defaultScrollLines     = 3
	defaultScrollChars     = 3

	// wheelPageScroll is the SPI_GETWHEELSCROLLLINES sentinel for "scroll
	// one screen per notch" (WHEEL_PAGESCROLL == UINT_MAX).
	wheelPageScroll = 0xFFFFFFFF
	linesPerPage    = 25
)

func loWordS(v uintptr) int32 { return int32(int16(v & 0xFFFF)) }
func hiWordS(v uintptr) int32 { return int32(int16((v >> 16) & 0xFFFF)) }

// emit dispatches an event, reusing a single gui.Event stored on the
// platform state to avoid a heap allocation per message. EventFn does
// not retain the pointer beyond the call.
func (b *Backend) emit(e gui.Event) {
	b.plat.evt = e
	b.plat.w.EventFn(&b.plat.evt)
}

// emitKeyUps sends a key-up for each of the first n keys.
func (b *Backend) emitKeyUps(keys [4]gui.KeyCode, n int) {
	for _, k := range keys[:n] {
		b.emit(gui.Event{
			Type:      gui.EventKeyUp,
			KeyCode:   k,
			Modifiers: winkey.ModState(),
		})
	}
}

// releaseStaleKeys sends the key-ups Windows dropped: the first of two
// held Shift keys, and the Win key after Win+V (see winkey.HeldKeys). It
// runs after each message drain, so the key-up arrives with the next
// message of any kind.
func (b *Backend) releaseStaleKeys() {
	if b.plat.w == nil || !b.plat.held.Held() {
		return
	}
	b.emitKeyUps(b.plat.held.ReleaseStale())
}

// altGrCtrl reports whether this left Ctrl key message is the fake one
// Windows sends ahead of AltGr. The message after it is peeked, not
// removed. GLFW drops the same message.
func (b *Backend) altGrCtrl(wparam, lparam uintptr) bool {
	t, _, _ := pGetMessageTime.Call()
	next := &b.plat.peekMsg
	r, _, _ := pPeekMessageW.Call(
		uintptr(unsafe.Pointer(next)), 0, 0, 0, pmNoRemove)
	if r == 0 {
		return false
	}
	return winkey.IsAltGrCtrl(wparam, lparam, uint32(t),
		next.message, next.wParam, next.lParam, next.time)
}

// logicalXY converts physical client-pixel coordinates to logical
// points using the current DPI scale.
func (b *Backend) logicalXY(px, py int32) (float32, float32) {
	s := b.dpiScale
	if s <= 0 {
		s = 1
	}
	return float32(px) / s, float32(py) / s
}

// dpiChangedBounds reads the suggested window rect WM_DPICHANGED passes
// in lParam and returns it as SetWindowPos arguments. Screen coordinates
// are signed: a monitor left of or above the primary one yields negative
// positions, which the Win32 call takes as 32-bit ints.
func dpiChangedBounds(lparam uintptr) (x, y, cx, cy int32, ok bool) {
	if lparam == 0 {
		return 0, 0, 0, 0, false
	}
	rc := (*rectW)(ptrFromLParam(lparam))
	// Use 64-bit intermediate to avoid int32 overflow on degenerate
	// inputs, then bound the result to a plausible window size.
	w := int64(rc.right) - int64(rc.left)
	h := int64(rc.bottom) - int64(rc.top)
	if w <= 0 || h <= 0 || w > 16384 || h > 16384 {
		return 0, 0, 0, 0, false
	}
	return rc.left, rc.top, int32(w), int32(h), true
}

// routeMessage is wndProc's way into the backend. Once a run loop has set
// plat.w (attachWin32), every message goes to handleMessage. Before that,
// only two are answered, exactly as handleMessage answers them:
//
//   - WM_NCCALCSIZE: a frameless window keeps no non-client area, so the
//     client area is the whole window from the start (fitFramelessFrame), and
//     a hidden-title-bar window gives its top back to the client area
//     (calcSizeHiddenTitlebar).
//   - WM_NCACTIVATE: New shows and activates the window before Run, and that
//     activation must not paint a frame on a frameless window (ncActivate).
//
// Every other early message goes to DefWindowProc.
func (b *Backend) routeMessage(msg, wparam, lparam uintptr) (uintptr, bool) {
	if b.plat.w != nil {
		return b.handleMessage(msg, wparam, lparam)
	}
	switch msg {
	case wmNcCalcSize:
		return b.ncCalcSize(wparam, lparam)
	case wmNcActivate:
		return b.ncActivate(wparam)
	}
	return 0, false
}

// attachWin32 is how both run loops take the window: plat.w is set, so
// from here on wndProc routes every message to handleMessage. A WM_SIZE
// sent before that, by a resize between New and Run, went to
// DefWindowProc and left the client size and scale New read at the
// creation size. They are brought in line with the window here, before
// OnInit and the first frame, as that WM_SIZE would have done; without it
// a layered window, whose present needs the frame to be the window's
// size, would show nothing until the next resize. A minimized window is
// left alone: the WM_SIZE of its restore refreshes. GL makes its context
// current first, because handleResize sets the viewport of whichever
// context is current.
//
// Only the backend's state is corrected here. gui has no way to set the
// window's logical size without dispatching to the application: it changes
// only through an EventResized, which runs OnEvent, and that must not run
// before OnInit, or in RunApp before the window is registered and has its
// wake hook. So OnInit still reads the creation size, as it did before the
// reconcile, and the event is held back: the result says whether one is
// owed, and sendStartResize delivers it once the loop has set the window
// up.
func (b *Backend) attachWin32(w *gui.Window) (resized bool) {
	b.plat.w = w
	hwnd := b.plat.hwnd
	// Reconcile icon DPI independently of devscale/isIconic so a monitor
	// move between New and Run refreshes taskbar/titlebar icons even when
	// GOGUI_DEVICE_SCALE pins the logical scale or the window starts minimized.
	if dpi := dpiForWindow(hwnd); b.plat.iconDPI != 0 && dpi != b.plat.iconDPI {
		refreshWindowIconForDPI(hwnd, dpi, &b.plat)
	}
	cw, ch := clientSize(hwnd)
	if isIconic(hwnd) ||
		cw == b.physW && ch == b.physH && windowScale(hwnd) == b.dpiScale {
		return false
	}
	if !b.plat.softMode {
		b.plat.makeCurrent()
	}
	b.resizeWin32()
	return true
}

// sendStartResize delivers the EventResized attachWin32 held back, after
// OnInit and, in RunApp, the window's registration, and before the first
// frame. It reports the size current now, so a WM_SIZE handled during
// OnInit is not undone by an older size; when that WM_SIZE already told
// the window this size, or the reconcile changed only the scale, the
// logical size is right and no second event is sent.
func (b *Backend) sendStartResize(resized bool) {
	if !resized {
		return
	}
	lw, lh := b.logicalXY(b.physW, b.physH)
	if gw, gh := b.plat.w.WindowSize(); gw == int(lw) && gh == int(lh) {
		return
	}
	b.emit(gui.Event{
		Type:         gui.EventResized,
		WindowWidth:  int(lw),
		WindowHeight: int(lh),
	})
}

// handleMessage translates a window message to a gui.Event and
// dispatches it. Returns (result, true) when the message is fully
// handled, or (0, false) to defer to DefWindowProc.
//
//nolint:gocyclo // message dispatch switch
func (b *Backend) handleMessage(msg, wparam, lparam uintptr) (uintptr, bool) {
	w := b.plat.w
	switch msg {
	case wmMouseMove:
		// Windows sends no leave notice unless asked, and the request
		// is one-shot: re-arm on the first move after each leave.
		if !b.plat.trackingLeave {
			b.plat.trackingLeave = trackMouseLeave(b.plat.hwnd)
		}
		x, y := b.logicalXY(loWordS(lparam), hiWordS(lparam))
		dx, dy := b.mouseDelta(x, y)
		b.emit(gui.Event{
			Type:      gui.EventMouseMove,
			MouseX:    x,
			MouseY:    y,
			MouseDX:   dx,
			MouseDY:   dy,
			Modifiers: winkey.ModState() | winkey.MouseButtons(wparam),
		})
		return 0, true

	case wmLButtonDown:
		return b.mouseButton(gui.EventMouseDown, gui.MouseLeft, lparam, true)
	case wmLButtonUp:
		return b.mouseButton(gui.EventMouseUp, gui.MouseLeft, lparam, false)
	case wmRButtonDown:
		return b.mouseButton(gui.EventMouseDown, gui.MouseRight, lparam, true)
	case wmRButtonUp:
		return b.mouseButton(gui.EventMouseUp, gui.MouseRight, lparam, false)
	case wmMButtonDown:
		return b.mouseButton(gui.EventMouseDown, gui.MouseMiddle, lparam, true)
	case wmMButtonUp:
		return b.mouseButton(gui.EventMouseUp, gui.MouseMiddle, lparam, false)

	case wmMouseLeave:
		// The pointer left the client area, so nothing in it may stay
		// hovered (issue #587).
		b.plat.trackingLeave = false
		b.plat.cursorInClient = false
		b.emit(gui.Event{Type: gui.EventMouseLeave})
		return 0, true

	case wmCaptureChanged:
		// Win32 can revoke mouse capture without ever sending the
		// matching button-up: another process calls SetCapture, a
		// system modal or UAC prompt appears, Ctrl+Alt+Del or Win+L
		// fires, a debugger breaks in. The drag is over, but nothing
		// tells the gui layer, so a MouseLock would stay locked and
		// every later move would keep driving it with no button held.
		//
		// capturing is cleared *before* our own ReleaseCapture, whose
		// WM_CAPTURECHANGED reenters this wndproc synchronously — so
		// reaching here with it still set means the loss was involuntary.
		if b.plat.capturing {
			b.plat.capturing = false
			// No button-up will arrive for the buttons still down.
			b.plat.buttonsDown = 0
			w.MouseCancel()
		}
		return 0, true

	case wmMouseWheel:
		return b.mouseWheel(0, notchesToLines(hiWordS(wparam)), lparam)
	case wmMouseHWheel:
		return b.mouseWheel(hwheelScrollX(hiWordS(wparam)), 0, lparam)

	case wmKeyDown, wmSysKeyDown:
		// VK_PROCESSKEY means the input method consumed the keystroke:
		// TranslateMessage has already handed it to IMM, and the WM_IME_*
		// messages that follow carry its effect. Emitting it as well would
		// let a widget act on an Enter or an arrow the IME owns, which is
		// the suppression the X11 path gets from imeProcessKey.
		if wparam == vkProcessKey {
			return 0, true
		}
		key := winkey.MapKey(wparam, lparam)
		if key == gui.KeyLeftControl && b.altGrCtrl(wparam, lparam) {
			return 0, true
		}
		b.plat.held.Press(key)
		b.emit(gui.Event{
			Type:      gui.EventKeyDown,
			KeyCode:   key,
			Modifiers: winkey.ModState(),
			KeyRepeat: lparam&keyRepeatBit != 0,
		})
		return 0, true
	case wmKeyUp, wmSysKeyUp:
		if wparam == vkProcessKey {
			return 0, true
		}
		key := winkey.MapKey(wparam, lparam)
		if key == gui.KeyLeftControl && b.altGrCtrl(wparam, lparam) {
			return 0, true
		}
		b.emitKeyUps(b.plat.held.Release(key))
		return 0, true

	case wmChar:
		return b.charInput(wparam)

	case wmIMEStartComposition, wmIMEComposition, wmIMEEndComposition,
		wmIMESetContext, wmIMEChar:
		return b.imeMessage(msg, wparam, lparam)

	case wmSize:
		// Minimized: stop asking for animation frames until restore
		// (issue #943). True occlusion by other windows has no cheap
		// Win32 signal, so only minimize counts.
		if wparam == sizeMinimized {
			gui.DispatchWindowOccluded(w, true)
			return 0, true
		}
		// Restored or maximized. Before the FrameFn below, so that frame
		// is the full refresh the show asks for.
		gui.DispatchWindowOccluded(w, false)
		b.syncWindowState()
		// Refresh physical size + DPI, then derive the logical size
		// from the authoritative client rect rather than lParam's
		// 16-bit words (which sign-extend past 32767).
		b.resizeWin32()
		lw, lh := b.logicalXY(b.physW, b.physH)
		b.emit(gui.Event{
			Type:         gui.EventResized,
			WindowWidth:  int(lw),
			WindowHeight: int(lh),
		})
		// Repaint live during modal drag-resize.
		w.FrameFn()
		b.presentWin32(w)
		return 0, true

	case wmDPIChanged:
		refreshWindowIconForDPI(b.plat.hwnd, uint32(wparam&0xFFFF), &b.plat)
		// The process is per-monitor-v2 aware, so DefWindowProc does
		// not resize a top-level window when it crosses to a monitor
		// with another scale factor: the app must adopt the rect
		// Windows suggests, already scaled for the new monitor. That
		// SetWindowPos is what produces the WM_SIZE below, which
		// refreshes the client size and the DPI scale. Skipping this
		// message leaves text and geometry pinned to the DPI the
		// window was created at (issue #490).
		//
		// The scale in Screens can change with it. The check is queued, so it
		// reads the scale after the resize below.
		gui.DispatchScreensChanged(b.plat.w)
		//
		// GOGUI_DEVICE_SCALE pins the scale, so the window keeps its size.
		// The suggested rect is scaled by the real DPI ratio and would
		// change the logical size (#971).
		if _, pinned := devscale.Override(); pinned {
			return 0, true
		}
		if x, y, cx, cy, ok := dpiChangedBounds(lparam); ok {
			pSetWindowPos.Call(b.plat.hwnd, 0,
				uintptr(x), uintptr(y), uintptr(cx), uintptr(cy),
				swpNoZOrder|swpNoActivate)
		}
		return 0, true

	case wmPaint:
		b.paintWin32()
		return 0, true
	case wmEraseBkgnd:
		return 1, true // avoid background flicker; GL clears each frame

	case wmDisplayChange:
		// A soft window paces to the display's frequency, which this
		// changes. Unhandled, so DefWindowProc still sees it.
		b.displayChangedWin32()
		gui.DispatchScreensChanged(b.plat.w)
		return 0, false

	case wmSettingChange:
		// Theme flips arrive here ("ImmersiveColorSet"). Re-query
		// and fan out only on a real flip; other setting changes
		// keep the theme (issue #752). Unhandled on purpose, so
		// DefWindowProc still sees it.
		systemAppearanceChanged()
		// A moved or resized taskbar arrives here too (SPI_SETWORKAREA).
		// No filter: gui compares the list and drops the noise.
		gui.DispatchScreensChanged(b.plat.w)
		return 0, false

	case wmSetFocus:
		b.emit(gui.Event{Type: gui.EventFocused})
		return 0, true
	case wmKillFocus:
		// Key-ups for a held Shift or Win key go to the window that has
		// focus next.
		b.emitKeyUps(b.plat.held.ReleaseAll())
		b.emit(gui.Event{Type: gui.EventUnfocused})
		return 0, true

	case wmSetCursor:
		b.plat.cursorInClient = loWordS(lparam) == htClient
		if b.plat.cursorInClient {
			if b.plat.curCursor != 0 {
				pSetCursor.Call(b.plat.curCursor)
			}
			return 1, true
		}
		return 0, false

	case wmNcCalcSize:
		// Returning zero with wparam set keeps the proposed rect as the
		// client rect, so the client area covers the whole window and
		// no caption strip is drawn. The resize border stays usable
		// because WS_THICKFRAME is still in the style.
		return b.ncCalcSize(wparam, lparam)

	case wmNcActivate:
		return b.ncActivate(wparam)

	case wmNcHitTest:
		return b.hitTestHiddenTitlebar(lparam)

	case wmWindowOp:
		b.windowOp(wparam, lparam)
		return 0, true

	case wmGetMinMaxInfo:
		// A fullscreen window fills its monitor: neither concern below
		// applies to it.
		if b.plat.fullscreen {
			return 0, false
		}
		// Two independent concerns write different MINMAXINFO fields:
		// the frameless clamp fixes the maximize rect, the size limits
		// fix the track sizes. Both may apply to the same window, so
		// neither short-circuits the other.
		handled := false
		if b.plat.frameless {
			if _, ok := b.clampMaximizeToWorkArea(lparam); ok {
				handled = true
			}
		}
		if b.applySizeLimits(lparam) {
			handled = true
		}
		return 0, handled

	case wmGetObject:
		if b.plat.uia != nil {
			return b.plat.uia.getObject(wparam, lparam)
		}
		return 0, false

	case wmClose:
		gui.DispatchCloseRequest(w)
		return 0, true
	}
	return 0, false
}

func (b *Backend) mouseButton(t gui.EventType, btn gui.MouseButton,
	lparam uintptr, down bool) (uintptr, bool) {

	bit := uint8(1) << btn // btn is MouseLeft, MouseRight or MouseMiddle
	if down {
		if b.plat.buttonsDown == 0 {
			b.plat.capturing = true
			pSetCapture.Call(b.plat.hwnd)
		}
		b.plat.buttonsDown |= bit
	} else {
		b.plat.buttonsDown &^= bit
		if b.plat.buttonsDown == 0 && b.plat.capturing {
			// Clear first: ReleaseCapture sends WM_CAPTURECHANGED back
			// through this wndproc before it returns, and that handler
			// must read a deliberate release, not a revoked one.
			b.plat.capturing = false
			pReleaseCapture.Call()
		}
	}
	x, y := b.logicalXY(loWordS(lparam), hiWordS(lparam))
	b.emit(gui.Event{
		Type:        t,
		MouseX:      x,
		MouseY:      y,
		MouseButton: btn,
		Modifiers:   winkey.ModState(),
	})
	return 0, true
}

// notchesToLines converts a WM_MOUSEWHEEL delta into gui.Event's scroll
// unit: lines of text. Windows reports wheel travel in 1/120ths of a
// notch and leaves the lines-per-notch multiplier to the app, which must
// read it from SPI_GETWHEELSCROLLLINES (Control Panel → Mouse → Wheel;
// three by default). Skipping that step is what made one notch scroll a
// single line-equivalent instead of the three the user asked for.
func notchesToLines(delta int32) float32 {
	lines := wheelScrollLines()
	if lines == wheelPageScroll {
		// The user selected "one screen at a time". No viewport height is
		// available here, so approximate a page — consumers clamp to their
		// own bounds anyway.
		lines = linesPerPage
	}
	return float32(delta) / wheelDelta * float32(lines)
}

// notchesToChars is the horizontal counterpart, using the separate
// SPI_GETWHEELSCROLLCHARS setting. It has no page-scroll sentinel.
func notchesToChars(delta int32) float32 {
	return float32(delta) / wheelDelta * float32(wheelScrollChars())
}

// hwheelScrollX converts a WM_MOUSEHWHEEL delta to gui.Event.ScrollX.
// The two use opposite signs. Win32 sends a positive delta for a tilt or
// swipe to the right. In gui a positive ScrollX moves the view left: X11
// sends +x11ScrollLines for button 6 (left), and the web backend negates
// deltaX. So the delta is negated here, or every sideways gesture on
// Windows scrolls the wrong way.
func hwheelScrollX(delta int32) float32 { return notchesToChars(-delta) }

// wheelScrollLines reads SPI_GETWHEELSCROLLLINES, falling back to the
// Windows default when the call fails.
func wheelScrollLines() uint32 { return sysParamUint(spiGetWheelScrollLines, defaultScrollLines) }

// wheelScrollChars reads SPI_GETWHEELSCROLLCHARS, falling back to the
// Windows default when the call fails.
func wheelScrollChars() uint32 { return sysParamUint(spiGetWheelScrollChars, defaultScrollChars) }

// sysParamUint fetches a uint-valued SystemParametersInfo action. The
// settings are re-read per event rather than cached: they change while
// the app runs (Control Panel, or a WM_SETTINGCHANGE broadcast), and a
// wheel message is far too rare for the syscall to matter.
func sysParamUint(action uintptr, fallback uint32) uint32 {
	var v uint32
	r, _, _ := pSysParamsInfoW.Call(
		action, 0, uintptr(unsafe.Pointer(&v)), 0)
	if r == 0 || v == 0 {
		return fallback
	}
	return v
}

func (b *Backend) mouseWheel(sx, sy float32, lparam uintptr) (uintptr, bool) {
	// Wheel coordinates are screen-relative; convert to client.
	pt := pointW{x: loWordS(lparam), y: hiWordS(lparam)}
	pScreenToClient.Call(b.plat.hwnd, uintptr(unsafe.Pointer(&pt)))
	x, y := b.logicalXY(pt.x, pt.y)
	b.emit(gui.Event{
		Type:      gui.EventMouseScroll,
		ScrollX:   sx,
		ScrollY:   sy,
		MouseX:    x,
		MouseY:    y,
		Modifiers: winkey.ModState(),
	})
	return 0, true
}

// charInput handles WM_CHAR, reassembling UTF-16 surrogate pairs and
// filtering control characters (which arrive as key events instead).
func (b *Backend) charInput(wparam uintptr) (uintptr, bool) {
	c := uint16(wparam)
	if utf16.IsSurrogate(rune(c)) {
		if c >= 0xD800 && c <= 0xDBFF {
			b.plat.highSurr = c
			return 0, true
		}
		// Low surrogate: combine with the pending high surrogate.
		if b.plat.highSurr != 0 {
			r := utf16.DecodeRune(rune(b.plat.highSurr), rune(c))
			b.plat.highSurr = 0
			b.emitChar(r)
		}
		return 0, true
	}
	b.plat.highSurr = 0
	r := rune(c)
	if r < 0x20 || r == 0x7F {
		return 0, true // control chars come through as key events
	}
	b.emitChar(r)
	return 0, true
}

func (b *Backend) emitChar(r rune) {
	if r == 0xFFFD {
		return
	}
	b.emit(gui.Event{
		Type:      gui.EventChar,
		CharCode:  uint32(r),
		IMEText:   string(r),
		Modifiers: winkey.ModState(),
	})
}
