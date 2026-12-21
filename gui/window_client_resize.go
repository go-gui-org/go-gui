package gui

// clientResizeBand is the width, in logical pixels, of the strip along
// the window edge that resizes the window when TitlebarArea.ClientResize
// is true.
const clientResizeBand float32 = 6

// clientResizeEdge finds the edge or corner under the pointer. x and y are
// window coordinates, w and h the window size, all in logical pixels. It
// reports false inside the window, away from the band, and outside it.
// A corner is where two bands meet.
func clientResizeEdge(x, y, w, h float32) (WindowEdge, bool) {
	if x < 0 || y < 0 || x >= w || y >= h {
		return 0, false
	}
	left, right := x < clientResizeBand, x >= w-clientResizeBand
	top, bottom := y < clientResizeBand, y >= h-clientResizeBand
	switch {
	case top && left:
		return EdgeTopLeft, true
	case top && right:
		return EdgeTopRight, true
	case bottom && left:
		return EdgeBottomLeft, true
	case bottom && right:
		return EdgeBottomRight, true
	case left:
		return EdgeLeft, true
	case right:
		return EdgeRight, true
	case top:
		return EdgeTop, true
	case bottom:
		return EdgeBottom, true
	}
	return 0, false
}

// clientResizeCursor is the resize cursor that matches an edge.
func clientResizeCursor(edge WindowEdge) MouseCursor {
	switch edge {
	case EdgeLeft, EdgeRight:
		return CursorResizeEW
	case EdgeTop, EdgeBottom:
		return CursorResizeNS
	case EdgeTopLeft, EdgeBottomRight:
		return CursorResizeNWSE
	}
	return CursorResizeNESW
}

// clientResizeHook resizes the window from its edges when the OS frame that
// would do it is gone (X11 and Wayland with a hidden title bar). It runs
// before dispatch, so a press in the band never reaches the app's views.
// It reports whether it took the event.
func (w *Window) clientResizeHook(e *Event) bool {
	if e.Type != EventMouseDown && e.Type != EventMouseMove {
		return false
	}
	if e.Type == EventMouseDown && e.MouseButton != MouseLeft {
		return false
	}
	// Maximized and fixed-size windows cannot be resized. TitlebarArea
	// is zero in fullscreen. The cheap checks come first: this runs on
	// every pointer event.
	if w.Config.Decorations != DecorationHiddenTitlebar ||
		w.Config.FixedSize || w.IsMaximized() {
		return false
	}
	// A locked drag (scrollbar thumb, slider, text selection) owns every
	// pointer event of its gesture: a move into the band keeps feeding
	// the drag, and a second button's press there is the lock's to drop
	// (#1099), never a resize to start.
	if w.mouseIsLocked() {
		return false
	}
	// A modal dialog absorbs every press outside itself, and the band is
	// content it covers: the press reaches the dialog layer, not a
	// resize of the frozen window behind it.
	if w.dialogCfg.visible {
		return false
	}
	// The geometry test comes before the platform ask: both predicates
	// are pure, and almost every move misses the band, so the cheap
	// compares keep TitlebarArea — an interface call, and a measurement
	// on macOS — off the per-event path entirely.
	edge, ok := clientResizeEdge(e.MouseX, e.MouseY,
		float32(w.windowWidth), float32(w.windowHeight))
	if !ok {
		return false
	}
	if !w.TitlebarArea().ClientResize {
		return false
	}
	if e.Type == EventMouseMove {
		// The same pointer bookkeeping a dispatched move does, so the
		// next frame resolves hover against the band, not against the
		// widget the pointer just left: the move is consumed, but the
		// pointer did move.
		w.viewState.mousePosX = e.MouseX
		w.viewState.mousePosY = e.MouseY
		w.pointerAt(e.MouseX, e.MouseY)
		// The cursor is event-driven, not re-derived by a frame pass:
		// a move along the band wakes a frame only when the edge under
		// the pointer changed the shape. At up to a thousand moves a
		// second, an unchanged-cursor wake would be the only work the
		// full generation pass does (#973 is the same rule).
		cursor := clientResizeCursor(edge)
		if w.viewState.mouseCursor != cursor {
			w.setMouseCursor(cursor)
			w.markLayoutRefresh(refreshInput)
			w.wakeMain()
		}
	} else {
		w.StartWindowResize(edge)
	}
	e.IsHandled = true
	return true
}
