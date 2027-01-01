package gui

import "math"

// gesture_touch.go — the tracked-touch set behind gesture.go.
//
// The recognizer keeps at most len(Event.Touches) touches in a
// fixed array: no per-event allocation on the touch path. Order
// is stable across releases (see removeTrackedTouch), because
// span and angle read touches[0..1] by position.

// --- Touch tracking helpers ---

// touchPointFinite reports whether both coords are finite.
// Non-finite coords (corrupted backend, NaN fuzz) are dropped
// by add/update below: they would poison span, angle and
// velocity (NaN fails every threshold but still reaches
// synthMouse).
func touchPointFinite(tp TouchPoint) bool {
	return f32IsFinite(tp.PosX) && f32IsFinite(tp.PosY)
}

func addTrackedTouch(gs *gestureState, tp TouchPoint) {
	if !touchPointFinite(tp) {
		return
	}
	// Update existing touch if already tracked.
	for i := range gs.numTouches {
		if gs.touches[i].id == tp.Identifier {
			gs.touches[i].x = tp.PosX
			gs.touches[i].y = tp.PosY
			return
		}
	}
	if gs.numTouches >= len(gs.touches) {
		// No slot free (a release went missing): count the
		// drop so its later release still balances.
		gs.overflowTouches++
		return
	}
	gs.touches[gs.numTouches] = trackedTouch{
		id: tp.Identifier, x: tp.PosX, y: tp.PosY,
	}
	gs.numTouches++
}

func updateTrackedTouch(gs *gestureState, tp TouchPoint) {
	// Dropped like in addTrackedTouch, but removal stays
	// ID-based (see removeTrackedTouch) so a non-finite
	// release still un-tracks instead of wedging.
	if !touchPointFinite(tp) {
		return
	}
	for i := range gs.numTouches {
		if gs.touches[i].id == tp.Identifier {
			gs.touches[i].x = tp.PosX
			gs.touches[i].y = tp.PosY
			return
		}
	}
}

func removeTrackedTouch(gs *gestureState, id uint64) {
	for i := range gs.numTouches {
		if gs.touches[i].id == id {
			// Order-preserving: span and angle read
			// touches[0..1] by position, so a swap
			// would flip the rotate vector by pi.
			copy(gs.touches[i:gs.numTouches-1],
				gs.touches[i+1:gs.numTouches])
			gs.numTouches--
			gs.touches[gs.numTouches] = trackedTouch{}
			return
		}
	}
	if gs.overflowTouches > 0 {
		gs.overflowTouches--
	}
}

func touchCentroid(gs *gestureState) (float32, float32) {
	if gs.numTouches == 0 {
		return 0, 0
	}
	var sx, sy float32
	for i := range gs.numTouches {
		sx += gs.touches[i].x
		sy += gs.touches[i].y
	}
	n := float32(gs.numTouches)
	return sx / n, sy / n
}

func touchSpan(gs *gestureState) float32 {
	if gs.numTouches < 2 {
		return 0
	}
	dx := gs.touches[1].x - gs.touches[0].x
	dy := gs.touches[1].y - gs.touches[0].y
	return float32(math.Sqrt(float64(dx*dx + dy*dy)))
}

func touchAngle(gs *gestureState) float32 {
	if gs.numTouches < 2 {
		return 0
	}
	dx := gs.touches[1].x - gs.touches[0].x
	dy := gs.touches[1].y - gs.touches[0].y
	return float32(math.Atan2(float64(dy), float64(dx)))
}

// normalizeAngle wraps an angle to [-pi, pi].
func normalizeAngle(a float32) float32 {
	return float32(math.Remainder(float64(a), 2*math.Pi))
}

// --- Swallowed touches ---

// dropDismissPress keeps the press being dispatched with the modal it just
// closed. The app shape now under the pointer must not get the release, and
// when the press is a finger's, no tap, pan or long press from the rest of that
// touch either. It does nothing outside a press: a close from the keyboard, a
// timer or app code takes no press with it.
func (w *Window) dropDismissPress() {
	bit := w.viewState.pressDispatching
	if bit == 0 {
		return
	}
	w.viewState.droppedPresses |= bit
	if gs := &w.viewState.gesture; gs.pressing {
		cancelLongPress(w)
		gs.swallowed = true
	}
}

// handleTouchSwallowed keeps the fingers of a swallowed touch and dispatches no
// gesture. A drag that the closing press started still follows its finger. When
// the last finger is gone it releases the mouse half, so no button stays held.
func handleTouchSwallowed(gs *gestureState, layout *Layout, e *Event, w *Window) {
	// The press that closed the modal may have taken the mouse lock.
	dragging := !gs.foreignLeftLock && w.lockOwnedBy(mouseButtonBit(MouseLeft))
	// Where the pressing finger is, or last was.
	x, y := w.viewState.pointerX, w.viewState.pointerY
	if !dragging {
		x, y = gs.startX, gs.startY
	}
	moved := false
	for i := range e.NumTouches {
		tp := e.Touches[i]
		if !tp.Changed {
			continue
		}
		if e.Type == EventTouchesBegan {
			addTrackedTouch(gs, tp)
			// A second finger cancels a drag, as touchMouseAbort does for
			// any other.
			if dragging && gs.numTouches > 1 {
				w.MouseCancel()
				dragging = false
			}
			continue
		}
		// A move, and the position a finger lifted at.
		updateTrackedTouch(gs, tp)
		if tp.Identifier == gs.singleTouchID && touchPointFinite(tp) {
			x, y = tp.PosX, tp.PosY
			moved = e.Type == EventTouchesMoved
		}
		if e.Type == EventTouchesEnded {
			removeTrackedTouch(gs, tp.Identifier)
		}
	}
	if dragging && moved {
		synthMouse(EventMouseMove, x, y, MouseLeft, layout, w)
	}
	// A cancel ends the whole touch, as handleTouchCancelled treats it.
	if e.Type != EventTouchesCancelled &&
		(gs.numTouches != 0 || gs.overflowTouches != 0) {
		return
	}
	switch {
	case dragging && e.Type == EventTouchesCancelled:
		// A release would commit a drag the finger never let go of.
		w.MouseCancel()
	case gs.mouseEmitted:
		// Marked again here: a window that lost focus since the press forgot
		// its dropped presses (MouseCancel), and the lift still arrives.
		w.viewState.droppedPresses |= mouseButtonBit(MouseLeft)
		synthMouse(EventMouseUp, x, y, MouseLeft, layout, w)
	}
	gs.reset()
}
