package gui

import "time"

// The rule for Event.ClickCount on a backend that reports no count of its
// own. 500 ms is the Windows default. A touch uses gestureDoubleTapRadius in
// place of clickRunRadius, as a finger lands less exactly than a pointer.
const (
	clickRunInterval         = 500 * time.Millisecond
	clickRunRadius   float32 = 4
)

// clickRun is the last pointer press of the window: what the next one is
// compared with. A zero count means no press yet.
type clickRun struct {
	at     time.Time
	seq    uint64 // Event.PressSeq of this press
	x, y   float32
	count  int
	button MouseButton
}

// stampClickCount sets e.ClickCount and e.PressSeq for a pointer press and
// records the press.
// Call it once per press that reaches dispatch, with window coordinates, before
// any handler or view transform sees e. A nonzero count from the backend is
// kept, and the run continues from it. It does not allocate.
func (w *Window) stampClickCount(e *Event) {
	now := w.clockNow()
	run := &w.viewState.clickRun
	if e.ClickCount <= 0 {
		e.ClickCount = 1
		radius := clickRunRadius
		if e.fromTouch {
			radius = gestureDoubleTapRadius
		}
		// The distance test is written as "near enough", not "too far": a
		// NaN or infinite position then fails it and starts a new run.
		dx, dy := e.MouseX-run.x, e.MouseY-run.y
		if run.count > 0 && run.button == e.MouseButton &&
			now.Sub(run.at) <= clickRunInterval &&
			dx*dx+dy*dy <= radius*radius {
			e.ClickCount = run.count + 1
		}
	}
	// Always the window's own number, so a caller's reused Event gets a new one.
	e.PressSeq = run.seq + 1
	*run = clickRun{
		seq: e.PressSeq,
		at:  now, x: e.MouseX, y: e.MouseY,
		count: e.ClickCount, button: e.MouseButton,
	}
}

// doubleClickAfter reports whether e is the second half of a double-click
// whose first half was the press numbered last: ClickCount says the two were
// quick and close, and PressSeq says no other press came between. The caller
// keeps last per target, 0 when there is none, and compares the target itself.
func doubleClickAfter(e *Event, last uint64) bool {
	return e != nil && last != 0 && e.ClickCount >= 2 && e.PressSeq == last+1
}
