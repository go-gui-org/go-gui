package gui

// drag_scroll.go — drag-to-scroll for Scrollable containers
// (issue #783). A container with ContainerCfg.DragScroll pans its
// content when the pointer drags it, the same gesture touch users
// already have through the gesture pan fallback.
//
// A press is claimed in the press walk before children dispatch, so
// a pan can suppress the press-point click: past the drag threshold
// the pointer owns a scroll, while a tap replays the press through
// normal dispatch for the child untouched. Touch takes the same
// path — its synthesized mouse events run the same walk — and the
// gesture pan fallback skips DragScroll containers, so one finger
// never scrolls twice.

// dragPanState tracks one in-progress drag-to-scroll press. Zero
// value is idle. One slot is enough: a pan starts only from a left
// press, which holds one press target, and a second finger cancels
// the single-touch gesture before it could start another.
type dragPanState struct {
	scrollID string
	// start is where the press landed; last is the previous move.
	// Deltas come from last, not from the event's MouseDX/DY:
	// touch-synthesized moves carry no per-event delta.
	startX, startY float32
	lastX, lastY   float32
	modifiers      Modifier
	// clickCount and pressSeq are the press's Event fields. The replay is
	// built from the release, which carries neither.
	clickCount int
	pressSeq   uint64
	active     bool
	panned     bool
	// rawStartX/Y is the press in window coordinates, for the replay
	// from the root. startX/Y is in the frame the press reached the
	// container in, as the locked moves are.
	rawStartX, rawStartY float32
	// ownV and ownH report the axes the container moves itself: its
	// scroll mode allows the axis and its content overflows there. A
	// touch pan leaves those axes to it (dragPanOuterDeltas).
	ownV, ownH bool
}

// dragPanOuterDeltas trims a touch pan's deltas for a scrollable around
// an active DragScroll pan. The DragScroll moves through its mouse lock,
// so the scrollable around it moves only on an axis the DragScroll does
// not own: one finger never moves two containers on one axis. A
// sideways swipe on a carousel does not drift the page with the
// finger's wobble because the pan locks to its axis first
// (panScrollDeltas); a free pan moves the page on the other axis
// (#1118).
func dragPanOuterDeltas(w *Window, dx, dy float32) (float32, float32) {
	st := &w.viewState.dragPan
	if st.ownV {
		dy = 0
	}
	if st.ownH {
		dx = 0
	}
	return dx, dy
}

// dragPanIntercept claims a left press on a DragScroll scrollable
// before children dispatch. Reports whether it claimed the press.
// A claim takes the mouse lock and marks the event handled, so the
// subtree walk and the ancestors both stand down; a tap replays the
// press on release, a pan suppresses it.
//
// The claim passes through when a nested DragScroll scrollable or a
// scrollbar part sits under the pointer: the inner container owns
// its presses, and a thumb or gutter owns its own.
func dragPanIntercept(layout *Layout, e *Event, w *Window) bool {
	s := layout.Shape
	if s == nil || e == nil || w == nil {
		return false
	}
	if e.dragPanReplay || e.MouseButton != MouseLeft {
		return false
	}
	if !s.DragScroll || !s.Scrollable || s.Disabled {
		return false
	}
	if w.mouseIsLocked() {
		return false
	}
	if !s.PointInShape(e.MouseX, e.MouseY) {
		return false
	}
	if dragPanOnScrollbar(layout, e.MouseX, e.MouseY) {
		return false
	}
	// Nested check covers descendants only: the container itself
	// always contains the point this far, so asking it would
	// claim every press for the outer container and starve the
	// inner one.
	for i := range layout.Children {
		if dragPanNestedClaim(&layout.Children[i], e.MouseX, e.MouseY, 0) {
			return false
		}
	}
	id := s.idKey()
	if id == "" {
		return false
	}
	w.viewState.dragPan = dragPanState{
		scrollID:  id,
		startX:    e.MouseX,
		startY:    e.MouseY,
		lastX:     e.MouseX,
		lastY:     e.MouseY,
		rawStartX: e.MouseX,
		rawStartY: e.MouseY,
		modifiers: e.Modifiers,
		// Stamped before the press walk reached this container.
		clickCount: e.ClickCount,
		pressSeq:   e.PressSeq,
		active:     true,
		ownV:       s.ScrollMode != ScrollHorizontalOnly && scrollMaxOffsetY(layout) < 0,
		ownH:       s.ScrollMode != ScrollVerticalOnly && scrollMaxOffsetX(layout) < 0,
	}
	// Inside a view transform the press reached here mapped, and the
	// replay needs where it was in the window.
	if len(w.viewState.xfPress) > 0 {
		w.viewState.dragPan.rawStartX = w.viewState.pressRawX
		w.viewState.dragPan.rawStartY = w.viewState.pressRawY
	}
	w.MouseLock(MouseLockCfg{
		MouseMove: dragPanOnMouseMove,
		MouseUp:   dragPanOnMouseUp,
		Cancel:    dragPanOnCancel,
	})
	e.IsHandled = true
	return true
}

// dragPanNestedClaim reports whether a nested DragScroll scrollable
// under the point owns this press instead. Scrollbar subtrees hold
// no DragScroll container, so they need no exclusion here. Depth is
// capped like every other dispatch walk.
func dragPanNestedClaim(layout *Layout, x, y float32, depth int) bool {
	if overMaxDepth(depth) {
		return false
	}
	s := layout.Shape
	if s == nil {
		return false
	}
	// A nested view transform moves the shape and its children.
	x, y = xfCoordsInverse(s, x, y)
	if s.DragScroll && s.Scrollable && !s.Disabled &&
		s.PointInShape(x, y) {
		return true
	}
	// The children of a quarter turned shape are in its unrotated frame.
	x, y = rotateCoordsInverse(s, x, y)
	for i := range layout.Children {
		if dragPanNestedClaim(&layout.Children[i], x, y, depth+1) {
			return true
		}
	}
	return false
}

// dragPanOnScrollbar reports whether a scrollbar part of this
// container sits under the point. Scrollbars are appended children
// of the scrollable; their shapes carry a scrollbar orientation,
// and everything nested under one (track, gutter, thumb) belongs
// to the scrollbar drag, never to the content pan.
func dragPanOnScrollbar(layout *Layout, x, y float32) bool {
	for i := range layout.Children {
		if dragPanScrollbarAt(&layout.Children[i], x, y, 0) {
			return true
		}
	}
	return false
}

func dragPanScrollbarAt(layout *Layout, x, y float32, depth int) bool {
	if overMaxDepth(depth) {
		return false
	}
	s := layout.Shape
	if s == nil {
		return false
	}
	x, y = xfCoordsInverse(s, x, y)
	if !s.PointInShape(x, y) {
		return false
	}
	if s.scrollbarOrientation != ScrollbarNone {
		// A bar with nothing to scroll takes no press, so the pan may
		// claim it (scrollbarIdle).
		return !scrollbarIdle(layout)
	}
	x, y = rotateCoordsInverse(s, x, y)
	for i := range layout.Children {
		if dragPanScrollbarAt(&layout.Children[i], x, y, depth+1) {
			return true
		}
	}
	return false
}

// dragPanOnMouseMove pans the claimed scrollable toward the
// pointer. Runs under the mouse lock with window-absolute
// coordinates. Pre-threshold moves only watch the distance; the
// first move past it transfers the press from the tap target to
// the drag and shows the grabbing cursor.
func dragPanOnMouseMove(ctx EventCtx) {
	w := ctx.Window
	e := ctx.Event
	if w == nil || e == nil {
		return
	}
	st := w.viewState.dragPan
	if !st.active {
		return
	}
	// A poisoned coordinate moves nothing and teaches the press
	// nothing: keep the last good position so the next valid move
	// deltas from there instead of from NaN.
	if !f32IsFinite(e.MouseX) || !f32IsFinite(e.MouseY) {
		return
	}
	dx := e.MouseX - st.lastX
	dy := e.MouseY - st.lastY
	st.lastX = e.MouseX
	st.lastY = e.MouseY
	if !st.panned {
		if f32Abs(e.MouseX-st.startX) < dragReorderThreshold &&
			f32Abs(e.MouseY-st.startY) < dragReorderThreshold {
			w.viewState.dragPan = st
			return
		}
		st.panned = true
		// The press belongs to the drag now: a release must not
		// read as held on the tap target.
		w.viewState.pressTargetID = ""
		w.setMouseCursor(CursorGrabbing)
		// The press put off its blur decision (blurUnclaimedPress).
		// A pan is not a press on a widget, so it blurs like a press
		// on empty space.
		w.blurUnlessPressInFocused(dialogRoute(w), &Event{
			MouseX: st.startX, MouseY: st.startY, MouseButton: MouseLeft,
		})
	}
	ly, ok := findScrollLayout(w, st.scrollID)
	if !ok || ly.Shape == nil {
		// The container left the tree mid-drag. Keep the lock so
		// the release still unwinds through dragPanOnMouseUp.
		w.viewState.dragPan = st
		return
	}
	// Physical deltas: the content follows the pointer, so no scroll
	// multiplier — a 1:1 drag, not a wheel. An RTL container's offset
	// runs against the screen (scrollMirrorsX), so dx is mirrored there,
	// as the touch pan does in scrollHorizontalPixels; without it an RTL
	// row panned the wrong way (#1345).
	if dx != 0 && f32IsFinite(dx) &&
		ly.Shape.ScrollMode != ScrollVerticalOnly {
		if scrollMirrorsX(ly.Shape) {
			dx = -dx
		}
		w.ScrollHorizontalBy(st.scrollID, dx)
	}
	if dy != 0 && f32IsFinite(dy) &&
		ly.Shape.ScrollMode != ScrollHorizontalOnly {
		w.ScrollVerticalBy(st.scrollID, dy)
	}
	w.viewState.dragPan = st
	w.InvalidateLayout()
}

// dragPanOnMouseUp ends the press. A pan keeps its offset and
// stays silent; a tap replays the press through normal dispatch
// so the child clicks exactly as a plain press would, then runs
// the real release for its OnMouseUp handlers.
func dragPanOnMouseUp(ctx EventCtx) {
	w := ctx.Window
	e := ctx.Event
	if w == nil {
		return
	}
	// Only the left release gets here: the pan's lock belongs to the
	// left press, and the window drops other releases (#1099).
	st := w.viewState.dragPan
	// Read before the unlock clears it: the release came mapped.
	framed := w.viewState.mouseLockXfOn
	w.viewState.dragPan = dragPanState{}
	// Left alone: a right button still down stays held (#1098).
	w.releaseMouseButton(MouseLeft)
	w.MouseUnlock()
	if !st.active || e == nil {
		w.InvalidateLayout()
		return
	}
	if st.panned {
		w.InvalidateLayout()
		return
	}
	// The view changed under the press (an OnScroll SetView, for
	// example): the tap target is gone, so unwind silently rather
	// than replaying a press into a new tree.
	if _, ok := findScrollLayout(w, st.scrollID); !ok {
		w.InvalidateLayout()
		return
	}
	down := *e
	down.Type = EventMouseDown
	// The replay goes from the root, which maps the pointer through
	// every view transform again, so it takes window positions: the
	// press's, and the release's from before the lock mapped it.
	down.MouseX = st.rawStartX
	down.MouseY = st.rawStartY
	down.MouseButton = MouseLeft
	down.Modifiers = st.modifiers
	// Not restamped: that would count one press twice.
	down.ClickCount = st.clickCount
	down.PressSeq = st.pressSeq
	down.FrameCount = w.frameCount
	down.IsHandled = false
	down.dragPanReplay = true
	root := dialogRoute(w)
	// The original press put off its blur and keyboard decisions
	// while the pan claim was open. Make them now, on the replayed
	// press, where the widget under the tap has answered: a keypad
	// key keeps focus, empty space blurs (issue #770). A lock taken in
	// the replay belongs to left, not to another button still down,
	// so the release below reaches it (#1099).
	endPress := w.beginPressDispatch(MouseLeft)
	w.pressWalk(root, &down)
	endPress()
	if framed {
		e.MouseX, e.MouseY = w.viewState.lockRawX, w.viewState.lockRawY
	}
	mouseUpHandler(root, e, w)
	w.InvalidateLayout()
}

// dragPanOnCancel unwinds a press the platform revoked. The offset
// stays where the pan left it and no click fires: a cancellation
// is neither a tap nor a committed drop.
func dragPanOnCancel(w *Window) {
	if w == nil {
		return
	}
	w.viewState.dragPan = dragPanState{}
	w.InvalidateLayout()
}

// wrapDragScrollHover chains the grab affordance ahead of the
// caller's own hover handler. The grab shows only while content
// overflows: a container that fits has nothing to drag. Called
// from container() for DragScroll containers only, so containers
// that never pan pay no closure.
func wrapDragScrollHover(cfg *ContainerCfg) {
	user := cfg.OnHover
	leaf := cfg.ID
	cfg.OnHover = func(ctx EventCtx) {
		if id := ctx.EffID(leaf); id != "" &&
			dragScrollOverflows(ctx.Window, id) {
			ctx.Window.setMouseCursor(CursorGrab)
		}
		if user != nil {
			user(ctx)
		}
	}
}

// dragScrollOverflows reports whether the scrollable hides content
// on either axis. Missing IDs answer false: hover can outrun the
// frame that stamps them.
func dragScrollOverflows(w *Window, id string) bool {
	if w == nil {
		return false
	}
	if ly, ok := findScrollLayout(w, id); ok && ly.Shape != nil {
		return scrollMaxOffsetX(ly) < 0 || scrollMaxOffsetY(ly) < 0
	}
	return false
}
