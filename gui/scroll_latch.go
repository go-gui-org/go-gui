package gui

import (
	"slices"
	"time"
)

// wheelLatchGap is the longest pause inside one wheel stream. A longer pause
// starts a new gesture. It matches wheelStreamGapMs in the web backend.
const wheelLatchGap = 150 * time.Millisecond

// wheelLatch is the scroll container that took the wheel stream now in
// progress. Browsers and AppKit call this scroll latching: the container
// that moves on the first event of a gesture keeps the whole gesture, even
// at its end. Without it, a flick or a momentum tail that reaches the end
// of an inner list carries on into the outer container (#1447).
// The zero value means no latch.
type wheelLatch struct {
	id string // effective ID of the latched container
	// hitID is the effective ID of the shape the pointer was over when the
	// latch was taken. It differs from id for a scroll-linked shape, such as
	// a frozen header, that passes the wheel to the container it follows.
	// Never empty while a latch is live.
	hitID string
	at    int64 // UnixNano of the last event the latch took
}

// wheelLatchSet latches sc for the stream now in progress. hit is the shape
// under the pointer, which is sc itself unless sc is a scroll link's target.
//
// A latch needs an ID for each of them: the pointer test finds the shape
// under the pointer by ID. A scroll-linked shape with no ID cannot be found
// again, so it takes no latch and its stream keeps the old per-event walk.
func (w *Window) wheelLatchSet(sc, hit *Layout) {
	id, hitID := sc.Shape.idKey(), hit.Shape.idKey()
	if id == "" || hitID == "" {
		w.wheelLatchClear()
		return
	}
	w.viewState.wheelLatch = wheelLatch{
		id:    id,
		hitID: hitID,
		at:    w.clockNow().UnixNano(),
	}
}

// wheelLatchClear drops the latch. A new gesture then walks the tree.
func (w *Window) wheelLatchClear() {
	w.viewState.wheelLatch = wheelLatch{}
	w.viewState.wheelLatchGen++
}

// wheelLatchTarget returns the latched container when the stream is still
// live, or nil. A latch that has expired, or whose container left the tree
// or was disabled, is dropped.
func (w *Window) wheelLatchTarget() *Layout {
	l := w.viewState.wheelLatch
	if l.id == "" {
		return nil
	}
	// A negative age means the wall clock stepped back. Treat it as expired:
	// otherwise the latch would stay live, and renew itself, for the whole
	// step.
	if age := w.clockNow().UnixNano() - l.at; age < 0 || age > int64(wheelLatchGap) {
		w.wheelLatchClear()
		return nil
	}
	sc, ok := findScrollLayout(w, l.id)
	if !ok || sc.Shape.Disabled {
		w.wheelLatchClear()
		return nil
	}
	return sc
}

// wheelLatchHandle sends e to the latched container. It returns true when
// the latch took the event. The event is then handled whether or not the
// container moved, so a stream that reached the end stays there. root is
// the layout the wheel walk starts from.
func (w *Window) wheelLatchHandle(root *Layout, e *Event) bool {
	sc := w.wheelLatchTarget()
	if sc == nil {
		return false
	}
	// Only a plain or Shift wheel scrolls. Ctrl, Alt or Cmd plus wheel is
	// a zoom or another app gesture: it must reach the OnMouseScroll under
	// the pointer, so it ends the latch instead of being swallowed.
	if m := e.Modifiers & modKeyboard; m != ModNone && m != ModShift {
		w.wheelLatchClear()
		return false
	}
	// A pointer that left the latched container, or sits under a popup that
	// covers it, is over something else now. That shape may have its own
	// OnMouseScroll, so walk the tree again.
	if over, _ := latchPointerOver(root, e, w.viewState.wheelLatch.hitID, 0); !over {
		w.wheelLatchClear()
		return false
	}
	if !w.wheelLatchLinkHolds(sc) {
		w.wheelLatchClear()
		return false
	}
	scrollWheelApply(w, sc, e)
	e.IsHandled = true
	// Each event of the stream renews the latch.
	w.viewState.wheelLatch.at = w.clockNow().UnixNano()
	return true
}

// wheelLatchLinkHolds reports whether the shape the latch was taken over
// still passes the wheel to sc. A scroll-linked header that now follows
// another container (ScrollLinkX changed in a rebuild) must not keep scrolling
// the old one.
func (w *Window) wheelLatchLinkHolds(sc *Layout) bool {
	l := w.viewState.wheelLatch
	if l.hitID == l.id {
		return true
	}
	hit, ok := w.layout.findByID(l.hitID)
	return ok && hit.Shape != nil && scrollWheelTarget(hit, w) == sc
}

// wheelLatchMoved ends the latch when a pointer move takes the pointer out
// of the latched container, so a pointer that leaves and returns inside the
// gap starts a new gesture. root is the layout the move is dispatched from.
func (w *Window) wheelLatchMoved(root *Layout, e *Event) {
	if w.viewState.wheelLatch.id == "" || w.wheelLatchTarget() == nil {
		return
	}
	if over, _ := latchPointerOver(root, e, w.viewState.wheelLatch.hitID, 0); !over {
		w.wheelLatchClear()
	}
}

// latchPointerOver reports whether the pointer is over the shape with
// effective ID id and nothing above it. It maps the pointer into each
// shape's frame exactly as the wheel walk does (view transforms, quarter
// turns), and tries children topmost first. covered is true when a Float
// shape that is not id holds the pointer first: the walk stops there.
func latchPointerOver(layout *Layout, e *Event, id string, depth int) (over, covered bool) {
	if overMaxDepth(depth) || layout.Shape == nil {
		return false, false
	}
	if px, py, ok := xfMouseFrame(layout, e); ok {
		defer restoreMouse(e, px, py)
	}
	if pointerMissesSubtree(layout.Shape, e.MouseX, e.MouseY) {
		return false, false
	}
	ox, oy := rotateMouseInverse(layout.Shape, e)
	for i := range slices.Backward(layout.Children) {
		if !isChildEnabled(&layout.Children[i]) {
			continue
		}
		over, covered = latchPointerOver(&layout.Children[i], e, id, depth+1)
		if over || covered {
			e.MouseX, e.MouseY = ox, oy
			return over, covered
		}
	}
	e.MouseX, e.MouseY = ox, oy
	in := layout.Shape.PointInShape(e.MouseX, e.MouseY)
	hasWheel := layout.Shape.hasEvents() && layout.Shape.events.OnMouseScroll != nil
	if layout.Shape.idKey() == id {
		// A latched container with its own OnMouseScroll is offered the
		// event by the wheel walk first, so the latch steps aside.
		return in && !hasWheel, false
	}
	// A Float shape covers what is below it. A shape with its own
	// OnMouseScroll (a zoomable canvas) must see the wheel the walk would
	// have offered it, so it ends the latch too.
	return false, in && (layout.Shape.Float || hasWheel)
}

// wheelScrolls reports whether e is a plain or Shift wheel, the only
// modifiers that scroll. Ctrl, Alt or Cmd plus wheel is a zoom or another
// app gesture and must travel on to the handlers below.
func wheelScrolls(e *Event) bool {
	m := e.Modifiers & modKeyboard
	return m == ModNone || m == ModShift
}

// scrollWheelApply moves sc by the wheel or trackpad delta in e. Returns true
// if an offset moved or an ease started.
func scrollWheelApply(w *Window, sc *Layout, e *Event) bool {
	switch e.Modifiers & modKeyboard {
	case ModShift:
		// macOS and browsers turn Shift+wheel into ScrollX; Win32,
		// X11 and Wayland (wl_pointer v5+) leave a wheel's delta in
		// ScrollY. Take ScrollY only for a discrete wheel: a precise
		// (trackpad) swipe carries its own axis, and taking its
		// ScrollY would turn Shift plus a vertical swipe into a
		// sideways scroll. A compositor older than wl_pointer v5
		// sends no wheel clicks, so its wheel arrives precise and
		// Shift+wheel stays vertical-only there.
		axis, dx := scrollAxisX, e.ScrollX
		if dx == 0 && !e.ScrollPrecise {
			dx = e.ScrollY
		}
		// A vertical-only container has no sideways axis, so a
		// discrete wheel keeps its vertical meaning there, whichever
		// field the platform put the delta in. Without this, holding
		// Shift to extend a list selection would stop the wheel from
		// scrolling the list. AppKit moves the wheel's ScrollY into
		// ScrollX unchanged, so the sign still means up or down.
		if !e.ScrollPrecise && sc.Shape.ScrollMode == ScrollVerticalOnly {
			axis = scrollAxisY
		}
		return scrollAxisBy(w, sc, axis, dx, e.ScrollPrecise)
	case ModNone:
		// Move every axis the delta names. A trackpad reports a
		// sideways or diagonal swipe as ScrollX with no modifier
		// (issue #585). Win32 WM_MOUSEHWHEEL (a touchpad's sideways
		// swipe or a tilt wheel) and X11 buttons 6/7 arrive as
		// discrete ScrollX with no modifier (#990). Each helper
		// refuses an axis its ScrollMode excludes and returns false
		// at a boundary, so a vertical-only list ignores the X
		// part. Both calls run even when the first moves: neither
		// short-circuits.
		movedX := scrollAxisBy(w, sc, scrollAxisX, e.ScrollX, e.ScrollPrecise)
		movedY := scrollAxisBy(w, sc, scrollAxisY, e.ScrollY, e.ScrollPrecise)
		return movedX || movedY
	}
	return false
}
