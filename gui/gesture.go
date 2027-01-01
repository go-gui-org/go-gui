package gui

import (
	"math"
	"time"
)

// Gesture recognition thresholds. Timing values are time.Duration;
// compare them against monotonic nanos via int64().
const (
	gestureTapTimeout   = 300 * time.Millisecond
	gestureDoubleTapGap = 300 * time.Millisecond
	gestureLongPressDur = 500 * time.Millisecond
	// gestureSwipeStale bounds how long after the last pan move a
	// lift still counts as a swipe. Past it the finger was held
	// still, so the EMA velocity is stale and the lift ends the
	// pan instead of flinging.
	gestureSwipeStale              = 100 * time.Millisecond
	gesturePanDist         float32 = 10
	gesturePinchDist       float32 = 5
	gestureRotateAngle     float32 = 0.087 // ~5 degrees
	gestureSwipeVelocity   float32 = 500   // px/s
	gestureDoubleTapRadius float32 = 30
	gestureVelocitySmooth  float32 = 0.2 // EMA factor
	// touchPressCrossRatio is how many times farther a pan must run across
	// a scrollable's axis than along it to go to the widget under the
	// finger instead of scrolling (touch_press.go), and to lock to one
	// axis (panAxisLock).
	touchPressCrossRatio float32 = 2

	gestureLongPressAnimID = "__gesture_long_press__"
)

// gestureState is per-window gesture recognizer state.
// Stored directly on ViewState. Zero value = idle.
type gestureState struct {

	// Clock injection for tests (nil = time.Now).
	nowFn      func() int64
	touches    [8]trackedTouch
	numTouches int
	// overflowTouches counts distinct touches dropped while the
	// tracked set was full, so their later release still balances
	// the count instead of wedging numTouches above zero.
	overflowTouches int

	// Timing (monotonic nanos).
	beganTime   int64
	lastTapTime int64
	prevTime    int64

	// Flags.
	singleTouchID uint64
	lastTapX      float32
	lastTapY      float32

	// Pan/swipe.
	startX, startY float32
	prevX, prevY   float32
	velocityX      float32
	velocityY      float32
	// panScrollIDV and panScrollIDH are the containers the pan last
	// scrolled on each axis; the lift flings each on its axis
	// (scroll_momentum.go).
	panScrollIDV string
	panScrollIDH string
	// panScrollTV and panScrollTH are when the pan last moved them, so
	// the lift flings only a container still under the moving finger.
	panScrollTV, panScrollTH int64
	// panAxis is the axes the pan scrolls, locked at recognition
	// (panAxisLock).
	panAxis panAxis
	// panSamples holds the single finger's recent positions, newest
	// at panSampleN-1, for the fling's release velocity
	// (panReleaseVelocity).
	panSamples [panSampleCap]panSample
	panSampleN int

	// Long-press arm-time snapshots (avoid closure allocation).
	longPressSX, longPressSY float32

	// Pinch.
	initialSpan float32
	prevSpan    float32
	scale       float32

	// Rotate.
	initialAngle float32
	prevAngle    float32
	rotation     float32

	// Phase tracking.
	gestureType GestureType

	mouseEmitted bool
	// pressHeld is a touch press held back until the finger shows
	// a tap or a scroll; pressScan what the paths under it hold: the
	// axes the scrollable can scroll, the scrollbar it landed on
	// (touch_press.go).
	pressHeld bool
	pressScan touchPressScan
	// foreignLock reports the mouse was already locked when this touch
	// pressed: the lock is another drag's, so an abort of this touch
	// must not cancel it (touchMouseAbort), and the finger's moves
	// after a long press do not drive it (longPressDragMove).
	foreignLock bool
	// foreignLeftLock reports that earlier lock was already the left button's,
	// the one a finger presses with. A lock that became the left button's only
	// during this press was taken by this finger, even over an earlier lock.
	foreignLeftLock bool
	// longPressTaken reports an OnGesture handler consumed the long
	// press: it keeps the finger, and a move past the pan distance
	// does not end it (longPressYield).
	longPressTaken bool
	// pressing is set while this touch's press is dispatched, and swallowed
	// once that press closed a modal: the finger belongs to the modal that is
	// gone, and nothing else hears from it until every finger lifts
	// (dropDismissPress).
	pressing   bool
	swallowed  bool
	recognized bool
	// pinchBegan mirrors rotateBegan: pinch and rotate are
	// independent sub-states of one multi-touch, tracked
	// separately so both get their Began and Ended.
	pinchBegan  bool
	rotateBegan bool
}

type trackedTouch struct {
	id   uint64
	x, y float32
}

func (gs *gestureState) now() int64 {
	if gs.nowFn != nil {
		return gs.nowFn()
	}
	return time.Now().UnixNano()
}

func (gs *gestureState) reset() {
	nowFn := gs.nowFn
	lastTapTime := gs.lastTapTime
	lastTapX := gs.lastTapX
	lastTapY := gs.lastTapY
	*gs = gestureState{
		nowFn:       nowFn,
		lastTapTime: lastTapTime,
		lastTapX:    lastTapX,
		lastTapY:    lastTapY,
	}
}

// handleTouch processes raw touch events, runs the gesture state
// machine, synthesizes mouse events for backward compatibility,
// and dispatches recognized gestures.
func (w *Window) handleTouch(layout *Layout, e *Event) {
	if e == nil || layout == nil {
		return
	}
	if e.NumTouches < 0 {
		e.NumTouches = 0
	} else if e.NumTouches > len(e.Touches) {
		e.NumTouches = len(e.Touches)
	}
	gs := &w.viewState.gesture

	if gs.swallowed {
		handleTouchSwallowed(gs, layout, e, w)
	} else {
		dispatchTouch(gs, layout, e, w)
	}
	// The last finger lifted: there is no pointer any more, so nothing
	// may stay hovered (sticky hover on touch screens).
	if (e.Type == EventTouchesEnded || e.Type == EventTouchesCancelled) &&
		gs.numTouches == 0 && gs.overflowTouches == 0 {
		w.pointerLifted()
	}
}

func dispatchTouch(gs *gestureState, layout *Layout, e *Event, w *Window) {
	switch e.Type {
	case EventTouchesBegan:
		// A touch hides the focus ring (#1720). Here and not only in
		// pressWalk: a touch that becomes a scroll never presses.
		w.viewState.pointerInput = true
		handleTouchBegan(gs, layout, e, w)
	case EventTouchesMoved:
		handleTouchMoved(gs, layout, e, w)
	case EventTouchesEnded:
		handleTouchEnded(gs, layout, e, w)
	case EventTouchesCancelled:
		handleTouchCancelled(gs, layout, e, w)
	}
}

func handleTouchBegan(
	gs *gestureState, layout *Layout, e *Event, w *Window,
) {
	// Add new touches to tracked set.
	for i := range e.NumTouches {
		if !e.Touches[i].Changed {
			continue
		}
		addTrackedTouch(gs, e.Touches[i])
	}

	if gs.numTouches == 1 {
		// First finger down. It catches content still gliding from
		// the last fling.
		w.scratch.flungIDs = scrollMomentumStop(w, w.scratch.flungIDs[:0])
		t := gs.touches[0]
		gs.panSampleReset(gs.now(), t.x, t.y)
		gs.beganTime = gs.now()
		gs.prevTime = gs.beganTime
		gs.startX = t.x
		gs.startY = t.y
		gs.prevX = t.x
		gs.prevY = t.y
		gs.singleTouchID = t.id
		gs.velocityX = 0
		gs.velocityY = 0
		gs.recognized = false
		gs.gestureType = GestureNone

		// Arm long-press timer.
		armLongPress(gs, layout, w)

		// Synthesize mouse down, or hold it back in a scrollable.
		touchPressDown(gs, layout, w, t.x, t.y, w.scratch.flungIDs)
	} else {
		// Second+ finger: cancel single-touch gesture.
		cancelLongPress(w)
		gs.touchPressDrop()
		if gs.mouseEmitted {
			t := gs.touches[0]
			touchMouseAbort(gs, layout, w, t.x, t.y)
			gs.mouseEmitted = false
		}
		gs.recognized = true

		if gs.numTouches >= 2 {
			// Initialize pinch/rotate from first two touches.
			gs.initialSpan = touchSpan(gs)
			gs.prevSpan = gs.initialSpan
			// Fuzzed coords near max float32 overflow the
			// span to Inf; reseed to 0 so the move path
			// re-baselines instead of emitting from Inf.
			if !f32IsFinite(gs.initialSpan) {
				gs.initialSpan = 0
				gs.prevSpan = 0
			}
			gs.scale = 1
			gs.initialAngle = touchAngle(gs)
			gs.prevAngle = gs.initialAngle
			gs.rotation = 0
		}
	}
}

func handleTouchMoved(
	gs *gestureState, layout *Layout, e *Event, w *Window,
) {
	// Update tracked positions.
	for i := range e.NumTouches {
		if !e.Touches[i].Changed {
			continue
		}
		updateTrackedTouch(gs, e.Touches[i])
	}

	if gs.numTouches == 1 {
		t := gs.touches[0]
		gs.panSampleAdd(gs.now(), t.x, t.y)
		longPressYield(gs, layout, w, t.x, t.y)
		if !gs.recognized {
			dx := t.x - gs.startX
			dy := t.y - gs.startY
			dist := dx*dx + dy*dy
			if dist > gesturePanDist*gesturePanDist {
				startTouchPan(gs, layout, w, t, dx, dy)
				return
			} else if w.idleMoveAt(w.viewState.mousePosX,
				w.viewState.mousePosY, t.x, t.y, false) {
				// Below threshold, and nothing reacts to the move
				// (window_idle_move.go): record the finger only.
				w.skipIdleMove(t.x, t.y, false)
			} else {
				// Below threshold: synthesize mouse move.
				synthMouse(EventMouseMove, t.x, t.y, MouseLeft,
					layout, w)
			}
		}
		if gs.recognized && gs.gestureType == GesturePan {
			gdx := t.x - gs.prevX
			gdy := t.y - gs.prevY
			now := gs.now()
			dt := float32(now-gs.prevTime) / 1e9
			if dt < 0.001 {
				dt = 0.001
			} else if dt > 0.1 {
				dt = 0.1
			}
			gs.velocityX = gestureVelocitySmooth*gdx/dt +
				(1-gestureVelocitySmooth)*gs.velocityX
			gs.velocityY = gestureVelocitySmooth*gdy/dt +
				(1-gestureVelocitySmooth)*gs.velocityY
			// A huge-but-finite jump (fuzzed coords) overflows
			// the EMA to Inf; reset instead of emitting NaN/Inf
			// velocity on the pan event.
			if !f32IsFinite(gs.velocityX) || !f32IsFinite(gs.velocityY) {
				gs.velocityX = 0
				gs.velocityY = 0
			}
			gs.prevTime = now
			gs.prevX = t.x
			gs.prevY = t.y
			emitGestureWithDelta(gs, GesturePan, GesturePhaseChanged,
				t.x, t.y, gdx, gdy, layout, w)
			synthMouse(EventMouseMove, t.x, t.y, MouseLeft,
				layout, w)
		}
		longPressDragMove(gs, layout, w, t.x, t.y)
		return
	}

	// Multi-touch: pinch and rotate.
	if gs.numTouches >= 2 {
		cx, cy := touchCentroid(gs)
		span := touchSpan(gs)
		angle := touchAngle(gs)

		// Fingers that land co-located leave no span to
		// measure against; reseed the baseline instead of
		// dividing by zero below. The span must be finite:
		// reseeding from an overflowed span would poison the
		// baseline to Inf and collapse the next scale to 0.
		if gs.initialSpan <= 0 && span > 0 && f32IsFinite(span) {
			gs.initialSpan = span
			gs.prevSpan = span
		}
		// A span overflowed to Inf (fuzzed coords near max
		// float32) cannot measure a pinch; skip pinch but
		// still try rotate below, so scale never emits Inf.
		if f32IsFinite(span) {
			spanDelta := span - gs.initialSpan
			if spanDelta > gesturePinchDist || spanDelta < -gesturePinchDist {
				if gs.prevSpan > 0 {
					gs.scale *= span / gs.prevSpan
				}
				gs.prevSpan = span
				phase := GesturePhaseChanged
				if !gs.pinchBegan {
					gs.pinchBegan = true
					gs.gestureType = GesturePinch
					phase = gesturePhaseBegan
					if gs.initialSpan > 0 {
						gs.scale = span / gs.initialSpan
					} else {
						gs.scale = 1
					}
				}
				// Either update above can overflow to Inf on
				// fuzzed coords; emit 1 instead of non-finite.
				if !f32IsFinite(gs.scale) {
					gs.scale = 1
				}
				emitPinch(gs, phase, cx, cy, layout, w)
			}
		}

		angleDelta := normalizeAngle(angle - gs.initialAngle)
		if angleDelta > gestureRotateAngle ||
			angleDelta < -gestureRotateAngle {
			delta := normalizeAngle(angle - gs.prevAngle)
			gs.rotation += delta
			gs.prevAngle = angle
			if !gs.rotateBegan {
				gs.rotateBegan = true
				if gs.gestureType != GesturePinch {
					gs.gestureType = GestureRotate
				}
				emitRotate(gs, gesturePhaseBegan, cx, cy,
					layout, w)
			} else {
				emitRotate(gs, GesturePhaseChanged, cx, cy,
					layout, w)
			}
		}
	}
}

// startTouchPan turns the single touch t, dx and dy from where it pressed,
// into a pan and sends the pan's Began.
func startTouchPan(
	gs *gestureState, layout *Layout, w *Window, t trackedTouch, dx, dy float32,
) {
	cancelLongPress(w)
	gs.recognized = true
	gs.gestureType = GesturePan
	gs.prevTime = gs.now()
	// The pan starts where the finger crossed the threshold, not at the
	// press: its first step drops the threshold distance, so a slow drag
	// does not jump the content by it (#1117), as on Android and as
	// DragScroll already did. A fuzzed travel that overflows starts at the
	// press.
	d := float32(math.Sqrt(float64(dx*dx + dy*dy)))
	gs.prevX = gs.startX + dx/d*gesturePanDist
	gs.prevY = gs.startY + dy/d*gesturePanDist
	if !f32IsFinite(gs.prevX) || !f32IsFinite(gs.prevY) {
		gs.prevX = gs.startX
		gs.prevY = gs.startY
	}
	gs.panAxis = panAxisLock(dx, dy)
	w.wheelLatchClear()
	touchPressOnPan(gs, layout, w, dx, dy)
	// The press just sent closed a modal: the pan goes nowhere.
	if gs.swallowed {
		return
	}
	emitGesture(gs, GesturePan, gesturePhaseBegan, t.x, t.y, layout, w)
}

func handleTouchEnded(
	gs *gestureState, layout *Layout, e *Event, w *Window,
) {
	// Fold the event's own positions in first, so the release
	// point below is where the fingers lifted, not where the
	// last move left them.
	for i := range e.NumTouches {
		if !e.Touches[i].Changed {
			continue
		}
		updateTrackedTouch(gs, e.Touches[i])
	}
	// Compute centroid before removing touches so end events
	// have accurate coordinates.
	cx, cy := gs.startX, gs.startY
	if gs.numTouches > 0 {
		cx, cy = touchCentroid(gs)
	}

	// Remove ended touches.
	for i := range e.NumTouches {
		if !e.Touches[i].Changed {
			continue
		}
		removeTrackedTouch(gs, e.Touches[i].Identifier)
	}

	if gs.numTouches == 0 && gs.overflowTouches == 0 {
		endAllTouches(gs, layout, w, cx, cy)
		return
	}

	transitionAfterLift(gs, layout, w)
}

// endAllTouches closes every in-flight gesture once the last
// finger lifts: pan (or a swipe when the velocity is fresh),
// each multi-touch sub-state, a long press, or a tap.
func endAllTouches(
	gs *gestureState, layout *Layout, w *Window,
	cx, cy float32,
) {
	cancelLongPress(w)

	if gs.recognized && gs.gestureType == GesturePan {
		now := gs.now()
		vel := float32(math.Sqrt(float64(
			gs.velocityX*gs.velocityX +
				gs.velocityY*gs.velocityY)))
		// A finger held still before the lift has a stale velocity:
		// neither a swipe nor a fling.
		fresh := now-gs.prevTime < int64(gestureSwipeStale)
		startPanMomentum(gs, w, fresh)
		if vel > gestureSwipeVelocity && fresh {
			emitGestureSwipe(gs, layout, w)
		} else {
			emitGesture(gs, GesturePan, gesturePhaseEnded,
				gs.prevX, gs.prevY, layout, w)
		}
	}
	if gs.pinchBegan || gs.gestureType == GesturePinch {
		emitPinch(gs, gesturePhaseEnded, cx, cy,
			layout, w)
	}
	if gs.rotateBegan || gs.gestureType == GestureRotate {
		emitRotate(gs, gesturePhaseEnded, cx, cy,
			layout, w)
	}
	if gs.recognized &&
		gs.gestureType == GestureLongPress {
		emitGesture(gs, GestureLongPress, gesturePhaseEnded,
			gs.startX, gs.startY, layout, w)
	} else if !gs.recognized {
		if gs.pressHeld && gs.pressScan.caught {
			// A tap that caught a fling only stops it, as on iOS and
			// Android: the row under the finger is not picked. Only the
			// gliding container's own taps: a fling in another list does
			// not swallow a tap here. A press already sent at touch-down
			// (outside any scrollable) cannot be taken back, so that tap
			// stays a tap.
			gs.touchPressDrop()
		} else {
			// A tap: the press held back goes out now, ahead of it.
			touchPressSend(gs, layout, w)
			// No tap from a press that closed a modal. The mouse half is
			// still released below.
			if !gs.swallowed {
				endMaybeTap(gs, layout, w)
			}
		}
	}

	// Synthesize mouse up for compat, at the release
	// point — after a drag the press point is stale.
	if gs.mouseEmitted {
		synthMouse(EventMouseUp, cx, cy,
			MouseLeft, layout, w)
	}
	gs.reset()
}

// endMaybeTap emits a tap (or the second half of a double tap)
// for a press that never became another gesture.
func endMaybeTap(gs *gestureState, layout *Layout, w *Window) {
	now := gs.now()
	dur := now - gs.beganTime
	if dur >= int64(gestureTapTimeout) {
		return
	}
	dx := gs.startX - gs.lastTapX
	dy := gs.startY - gs.lastTapY
	gap := now - gs.lastTapTime
	if gs.lastTapTime > 0 &&
		gap < int64(gestureDoubleTapGap) &&
		dx*dx+dy*dy <
			gestureDoubleTapRadius*gestureDoubleTapRadius {
		emitGesture(gs, GestureDoubleTap,
			gesturePhaseEnded,
			gs.startX, gs.startY, layout, w)
		gs.lastTapTime = 0
		return
	}
	emitGesture(gs, GestureTap,
		gesturePhaseEnded,
		gs.startX, gs.startY, layout, w)
	gs.lastTapTime = now
	gs.lastTapX = gs.startX
	gs.lastTapY = gs.startY
}

// transitionAfterLift runs when fingers remain down after a
// release: a pinch or rotate hands over to pan, and a leftover
// finger that never was the single touch reseeds as a fresh
// press at its own position.
func transitionAfterLift(
	gs *gestureState, layout *Layout, w *Window,
) {
	// 2→1 finger transition: end pinch/rotate, start pan.
	if gs.pinchBegan || gs.rotateBegan ||
		gs.gestureType == GesturePinch ||
		gs.gestureType == GestureRotate {
		tcx, tcy := touchCentroid(gs)
		if gs.pinchBegan || gs.gestureType == GesturePinch {
			emitPinch(gs, gesturePhaseEnded, tcx, tcy,
				layout, w)
		}
		if gs.rotateBegan || gs.gestureType == GestureRotate {
			emitRotate(gs, gesturePhaseEnded, tcx, tcy,
				layout, w)
		}
		// Transition to single-touch pan. It owns no scroll
		// container until it moves one.
		t := gs.touches[0]
		gs.clearPanScroll()
		gs.panSampleReset(gs.now(), t.x, t.y)
		gs.gestureType = GesturePan
		// No recognition step to lock an axis: the pan scrolls both.
		gs.panAxis = panAxisFree
		gs.pinchBegan = false
		gs.rotateBegan = false
		gs.prevX = t.x
		gs.prevY = t.y
		gs.startX = t.x
		gs.startY = t.y
		gs.velocityX = 0
		gs.velocityY = 0
		gs.singleTouchID = t.id
		emitGesture(gs, GesturePan, gesturePhaseBegan,
			t.x, t.y, layout, w)
		return
	}

	reseedRemainingFinger(gs, layout, w)
}

// reseedRemainingFinger treats the leftover finger as a fresh
// press when the original single touch lifted out from under
// it, ending any in-flight single-touch gesture first.
func reseedRemainingFinger(
	gs *gestureState, layout *Layout, w *Window,
) {
	if gs.numTouches != 1 ||
		gs.touches[0].id == gs.singleTouchID {
		return
	}
	t := gs.touches[0]
	if gs.recognized && gs.gestureType == GesturePan {
		emitGesture(gs, GesturePan, gesturePhaseEnded,
			gs.prevX, gs.prevY, layout, w)
	} else if gs.recognized &&
		gs.gestureType == GestureLongPress {
		emitGesture(gs, GestureLongPress,
			gesturePhaseEnded,
			gs.startX, gs.startY, layout, w)
	}
	gs.beganTime = gs.now()
	gs.prevTime = gs.beganTime
	gs.startX = t.x
	gs.startY = t.y
	gs.prevX = t.x
	gs.prevY = t.y
	gs.singleTouchID = t.id
	gs.velocityX = 0
	gs.velocityY = 0
	// The lifted finger's scroll container is not this one's to fling.
	gs.clearPanScroll()
	gs.panSampleReset(gs.beganTime, t.x, t.y)
	gs.recognized = false
	gs.gestureType = GestureNone
	// The earlier press already released its mouse half;
	// this finger is physically down, so press anew for
	// click compat and re-arm the long-press timer.
	armLongPress(gs, layout, w)
	// Nothing was caught: this finger did not land on a fling.
	touchPressDown(gs, layout, w, t.x, t.y, nil)
}

func handleTouchCancelled(
	gs *gestureState, layout *Layout, e *Event, w *Window,
) {
	cancelLongPress(w)
	cx, cy := gs.startX, gs.startY
	if gs.numTouches > 0 {
		cx, cy = touchCentroid(gs)
	}
	if gs.recognized {
		cancelled := false
		if gs.pinchBegan || gs.gestureType == GesturePinch {
			emitPinch(gs, gesturePhaseCancelled, cx, cy,
				layout, w)
			cancelled = true
		}
		if gs.rotateBegan || gs.gestureType == GestureRotate {
			emitRotate(gs, gesturePhaseCancelled, cx, cy,
				layout, w)
			cancelled = true
		}
		if !cancelled && gs.gestureType != GestureNone {
			emitGesture(gs, gs.gestureType,
				gesturePhaseCancelled,
				cx, cy, layout, w)
		}
	}
	if gs.mouseEmitted {
		touchMouseAbort(gs, layout, w, cx, cy)
	}
	gs.reset()
}

// touchMouseAbort ends the mouse half of a touch that did not lift: a
// cancelled touch, or one a second finger took over. A drag holding
// the mouse lock is cancelled, not released: a release commits it (a
// reorder or a dock drop) though the finger never let go. Without a
// lock the press is released, as a lift would. So is a lock that was
// held before this touch pressed: it is another drag's, and this touch
// did not start it.
func touchMouseAbort(gs *gestureState, layout *Layout, w *Window, x, y float32) {
	if touchOwnsLock(gs, w) {
		w.MouseCancel()
		return
	}
	synthMouse(EventMouseUp, x, y, MouseLeft, layout, w)
}

// --- Long press ---

// touchOwnsLock reports that the mouse is locked and the lock is this touch's
// drag: no lock was there when the finger went down, or the press replaced it
// with one of its own.
func touchOwnsLock(gs *gestureState, w *Window) bool {
	if !gs.foreignLock {
		return w.mouseIsLocked()
	}
	return !gs.foreignLeftLock && w.lockOwnedBy(mouseButtonBit(MouseLeft))
}

// longPressDragMove sends a finger's move after a long press as a
// mouse move, when this touch's press took the mouse. The long press
// sends the press a scrollable held back (touch_press.go); a
// reorderable row arming its drag takes the mouse, and without the
// finger's moves the drag never moves. A press that went out at
// touch-down (a row on a list that cannot scroll, a text selection)
// may have taken it too: a finger held, then dragged, drives that drag
// as well, as on iOS. A lock held before the finger landed is another
// drag's and gets no moves.
func longPressDragMove(gs *gestureState, layout *Layout, w *Window, x, y float32) {
	if gs.recognized && gs.gestureType == GestureLongPress &&
		touchOwnsLock(gs, w) {
		synthMouse(EventMouseMove, x, y, MouseLeft, layout, w)
	}
}

func armLongPress(gs *gestureState, _ *Layout, w *Window) {
	gs.longPressSX = gs.startX
	gs.longPressSY = gs.startY
	w.AnimationAdd(&Animate{
		AnimID:   gestureLongPressAnimID,
		Delay:    gestureLongPressDur,
		Repeat:   false,
		Callback: gestureLongPressFired,
	})
}

// gestureLongPressFired is a package-level callback that reads
// snapshotted longPressSX/longPressSY instead of capturing via
// a per-invocation closure (avoids heap allocation on every touch).
func gestureLongPressFired(_ *Animate, w *Window) {
	gst := &w.viewState.gesture
	if gst.numTouches != 1 || gst.recognized {
		return
	}
	t := gst.touches[0]
	dx := t.x - gst.longPressSX
	dy := t.y - gst.longPressSY
	if dx*dx+dy*dy > gesturePanDist*gesturePanDist {
		return
	}
	// The press held back comes first, as a press at touch-down did.
	touchPressSend(gst, dialogRoute(w), w)
	// The press closed a modal: the app under it gets no long press.
	if gst.swallowed {
		return
	}
	gst.recognized = true
	gst.gestureType = GestureLongPress
	emitGesture(gst, GestureLongPress, gesturePhaseBegan,
		gst.longPressSX, gst.longPressSY, dialogRoute(w), w)
	gst.longPressTaken = w.scratch.gestureEvent.IsHandled
}

// longPressYield ends a long press that holds nothing once the finger
// moves past the pan distance, so the move starts a pan (#1117). A
// finger that rested before it dragged otherwise scrolled nothing until
// the lift. A long press an OnGesture handler consumed keeps the finger,
// and so does one while the mouse is locked: a lock this touch's press
// took is a drag the finger drives (longPressDragMove), and one held
// before the finger landed is another drag's, which a pan must not
// release. The long press is cancelled, not ended: it did not complete.
// Its press, sent when it fired, is released where the finger is now,
// not where it pressed: the finger left that widget to scroll, and a
// release on it would read as a lift there. The second-finger takeover
// and the touch cancel release at the current point too.
func longPressYield(gs *gestureState, layout *Layout, w *Window, x, y float32) {
	if !gs.recognized || gs.gestureType != GestureLongPress ||
		gs.longPressTaken || w.mouseIsLocked() {
		return
	}
	dx := x - gs.startX
	dy := y - gs.startY
	if dx*dx+dy*dy <= gesturePanDist*gesturePanDist {
		return
	}
	emitGesture(gs, GestureLongPress, gesturePhaseCancelled,
		gs.startX, gs.startY, layout, w)
	if gs.mouseEmitted {
		touchMouseAbort(gs, layout, w, x, y)
		gs.mouseEmitted = false
	}
	gs.recognized = false
	gs.gestureType = GestureNone
}

func cancelLongPress(w *Window) {
	w.AnimationRemove(gestureLongPressAnimID)
}

// --- Gesture event construction and dispatch ---
//
// Construction, dispatch, dialog routing and mouse synthesis live
// in gesture_dispatch.go, split out to hold the large-files gate
// (see tools/largefiles).

// Touch tracking (the tracked-touch set, span, angle) lives in
// gesture_touch.go, split out to hold the large-files gate
// (see tools/largefiles).
