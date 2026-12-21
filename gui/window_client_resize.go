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
	if !w.TitlebarArea().ClientResize {
		return false
	}
	edge, ok := clientResizeEdge(e.MouseX, e.MouseY,
		float32(w.windowWidth), float32(w.windowHeight))
	if !ok {
		return false
	}
	if e.Type == EventMouseMove {
		w.setMouseCursor(clientResizeCursor(edge))
		w.markLayoutRefresh(refreshInput)
		w.wakeMain()
	} else {
		w.StartWindowResize(edge)
	}
	e.IsHandled = true
	return true
}
