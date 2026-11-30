package gui

import "time"

// view_button_hold.go — hold-to-action button (ButtonCfg.HoldDuration).
// Press and hold: the fill sweeps left to right, and the caller's OnClick
// fires when it reaches the right edge. Release early and the fill drains
// back.
//
// The state is one struct per window (viewState.hold), not a map: a
// pointer or Space key holds one button at a time. Every handler is a
// plain func that reads the shape's shapeButtonColors, so a button
// allocates nothing per frame. A press costs one tween (fill) and, on an
// early release, one more (drain).

const (
	// holdAnimID names the one tween a window runs for a hold. A drain
	// replaces the fill under the same ID, and a new press replaces a
	// drain, so there is never more than one.
	holdAnimID = "gui:hold-button"

	// holdDrainDuration is how long an abandoned fill takes to empty.
	holdDrainDuration = 150 * time.Millisecond
)

// holdState is the hold in progress. The zero value (id "") is no hold.
type holdState struct {
	// id is the effective ID of the button being held.
	id string
	// action is the caller's OnClick, called on completion.
	action func(EventCtx)
	// sound is the click cue, played on completion.
	sound SoundCue
	// gen is the holdSeq value of the tween that owns this state now.
	gen uint32
	// progress is the fill, 0 to 1.
	progress float32
	// draining is true once the hold was abandoned: the fill empties
	// and nothing fires.
	draining bool
	// byKey marks a Space hold. A mouse hold also owns the mouse lock.
	byKey bool
	// releaseQueued is set once holdPaint has queued a release for a lost
	// focus, so the amend passes before the queue runs queue only one.
	releaseQueued bool
	// x, y, w, h are the button's rect at the press, in the frame the
	// mouse lock reports: the drag-off check compares against it.
	x, y, w, h float32

	// stops and grad back the fill gradient. They live here so painting
	// a frame reuses them instead of allocating (see holdPaint).
	stops [4]GradientStop
	grad  GradientDef
}

// holdsButton reports whether the button with this effective ID is the
// one being held, filling or draining.
func (w *Window) holdsButton(id string) bool {
	h := &w.viewState.hold
	return h.id != "" && h.id == id
}

// buttonHoldPress is the container OnClick of a hold button. OnClick runs
// on the press, so this is where the hold starts.
func buttonHoldPress(ctx EventCtx) {
	e := ctx.Event
	bc := ctx.Layout.Shape.bc
	if e == nil || bc == nil || bc.holdAction == nil {
		return
	}
	// An assistive technology's press cannot be held. It is deliberate
	// by nature, so it fires at once, with its own cue.
	if e.a11yPress {
		playSoundCue(bc.holdSound, ctx.Window)
		bc.holdAction(ctx)
		ctx.Consume()
		return
	}
	if e.MouseButton != MouseLeft {
		return
	}
	if !holdBegin(ctx, false) {
		return
	}
	ctx.Window.MouseLock(MouseLockCfg{
		MouseMove: holdMouseMove,
		MouseUp:   holdMouseUp,
		Cancel:    holdCancel,
	})
	ctx.Consume()
}

// buttonHoldKeyDown starts a Space hold. Enter and every other key pass
// through unclaimed. A repeat of a held Space is claimed and ignored, so
// it cannot restart the fill.
func buttonHoldKeyDown(ctx EventCtx) {
	e := ctx.Event
	if e == nil || e.KeyCode != KeySpace ||
		e.Modifiers&(ModCtrl|ModAlt|ModSuper) != 0 {
		return
	}
	ctx.Consume()
	if e.KeyRepeat {
		return
	}
	holdBegin(ctx, true)
}

// buttonHoldKeyUp releases a Space hold.
func buttonHoldKeyUp(ctx EventCtx) {
	e := ctx.Event
	if e == nil || e.KeyCode != KeySpace {
		return
	}
	h := &ctx.Window.viewState.hold
	if h.byKey && h.id == ctx.Layout.Shape.idKey() {
		holdRelease(ctx.Window)
		ctx.Consume()
	}
}

// holdBegin starts the fill for the button in ctx. It reports false when
// another hold is still filling. A drain in progress is replaced.
func holdBegin(ctx EventCtx, byKey bool) bool {
	w := ctx.Window
	s := ctx.Layout.Shape
	bc := s.bc
	h := &w.viewState.hold
	if bc == nil || bc.holdDuration <= 0 || (h.id != "" && !h.draining) {
		return false
	}
	w.viewState.holdSeq++
	gen := w.viewState.holdSeq
	*h = holdState{
		gen:    gen,
		id:     s.idKey(),
		action: bc.holdAction,
		sound:  bc.holdSound,
		byKey:  byKey,
		x:      s.X,
		y:      s.Y,
		w:      s.Width,
		h:      s.Height,
	}
	w.AnimationAdd(&TweenAnimation{
		AnimID:   holdAnimID,
		Duration: bc.holdDuration,
		Easing:   EaseLinear,
		From:     0,
		To:       1,
		OnValue:  holdOnValue(gen),
		OnDone:   holdFillDone(gen),
	})
	w.InvalidateLayout()
	return true
}

// The tween callbacks are bound to the hold that started them by gen. A
// callback can wait in the command queue for a frame, and the user may
// release and press again in that time; a stale one must not touch the new
// hold. The closures cost two allocations per press or release,
// never per frame.

// holdOnValue is the tween's per-frame step: the fill, or the drain.
func holdOnValue(gen uint32) func(float32, *Window) {
	return func(v float32, w *Window) {
		h := &w.viewState.hold
		if h.id != "" && h.gen == gen {
			h.progress = v
		}
	}
}

// holdFillDone runs when the fill reaches the right edge. It ends the
// hold, then calls the caller's OnClick. The button is looked up again
// by ID: it may have left the tree, or gone disabled, while it was held,
// and an action must not fire for a button the user can no longer see.
// It runs from the command queue, outside the frame lock, so the action
// may call any window API.
func holdFillDone(gen uint32) func(*Window) {
	return func(w *Window) { holdComplete(w, gen) }
}

func holdComplete(w *Window, gen uint32) {
	h := &w.viewState.hold
	if h.id == "" || h.draining || h.gen != gen {
		return
	}
	id, sound, byKey := h.id, h.sound, h.byKey
	// A Space hold needs the focus it started with. Focus may have moved
	// since the last frame, before the amend pass could queue the release.
	focusLost := byKey && !w.IsFocus(id)
	*h = holdState{}
	if !byKey {
		// The button is still down; the mouse goes back to normal
		// dispatch, and the release that follows clicks nothing.
		w.MouseUnlock()
	}
	w.InvalidateLayout()
	ly, ok := w.layout.findByID(id)
	if focusLost || !ok || ly.Shape == nil || ly.Shape.Disabled {
		return
	}
	// The action is the one the button carries now, not the one it had at
	// the press: a rebuild may have swapped OnClick, or made the button
	// Loading, which drops the hold wiring.
	bc := ly.Shape.bc
	if bc == nil || bc.holdDuration <= 0 || bc.holdAction == nil {
		return
	}
	action := bc.holdAction
	playSoundCue(sound, w)
	// A synthetic press, so a handler that reads ctx.Event (a
	// CommandButton's does) sees what a click would give it.
	action(EventCtx{ly, &Event{Type: EventMouseDown, MouseButton: MouseLeft}, w})
}

// holdRelease abandons the hold: the fill empties over holdDrainDuration
// and nothing fires. It is the path for a release, a drag off the
// button, a lost mouse capture and a lost focus alike, and is safe to
// call with no hold or one already draining.
func holdRelease(w *Window) {
	h := &w.viewState.hold
	if h.id == "" {
		return
	}
	h.releaseQueued = false
	// A drain already running has let go of the mouse. The lock may be
	// another widget's by now, so only the first release drops it.
	if h.draining {
		return
	}
	if !h.byKey {
		w.MouseUnlock()
	}
	h.draining = true
	w.viewState.holdSeq++
	gen := w.viewState.holdSeq
	h.gen = gen
	w.AnimationAdd(&TweenAnimation{
		AnimID:   holdAnimID,
		Duration: holdDrainDuration,
		Easing:   EaseOutCubic,
		From:     h.progress,
		To:       0,
		OnValue:  holdOnValue(gen),
		OnDone:   holdDrainDone(gen),
	})
	w.InvalidateLayout()
}

// holdDrainDone clears a hold whose fill finished emptying.
func holdDrainDone(gen uint32) func(*Window) {
	return func(w *Window) {
		h := &w.viewState.hold
		if h.draining && h.gen == gen {
			*h = holdState{}
			w.InvalidateLayout()
		}
	}
}

// holdMouseMove cancels the hold when the pointer leaves the button.
// Lock coordinates are window-absolute (shape-local only in OnClick), so
// the compare is against the rect captured at the press.
func holdMouseMove(ctx EventCtx) {
	h := &ctx.Window.viewState.hold
	e := ctx.Event
	if h.id == "" || e == nil {
		return
	}
	if e.MouseX < h.x || e.MouseX >= h.x+h.w ||
		e.MouseY < h.y || e.MouseY >= h.y+h.h {
		holdRelease(ctx.Window)
	}
}

// holdMouseUp is the release of the press that started the hold.
func holdMouseUp(ctx EventCtx) {
	holdRelease(ctx.Window)
	// Also when no hold is left (it completed): drop the lock either way.
	ctx.Window.MouseUnlock()
}

// holdReleaseKey abandons a Space hold, for the window losing focus,
// which ends a held Space press without a key up. A mouse hold is left
// alone; MouseCancel ends it.
func holdReleaseKey(w *Window) {
	if w.viewState.hold.byKey {
		holdRelease(w)
	}
}

// holdCancel is the mouse capture lost: no release will come.
func holdCancel(w *Window) {
	holdRelease(w)
}

// holdPaint draws the fill into the held button's shape: a gradient with
// a hard edge at the progress, the fill color to its left and the
// button's pressed color to its right. The fill is the pressed color
// moved one more lightness step, so it follows caller colors and every
// theme. The stops and gradient live in holdState, so a frame paints
// with no allocation. Runs from the button's amend pass, after the
// state color was picked into Shape.Color.
func holdPaint(ctx EventCtx) {
	w := ctx.Window
	s := ctx.Layout.Shape
	h := &w.viewState.hold
	// A hold ends when its button stops being a hold button (it turned
	// Loading, so its key-up handler is gone), and a Space hold ends when
	// the button loses focus. The amend pass runs under the frame lock,
	// so the release is queued, not called.
	if !h.draining && !h.releaseQueued &&
		(s.bc.holdDuration <= 0 ||
			(h.byKey && !w.IsFocus(s.idKey()))) {
		h.releaseQueued = true
		// Bound to this hold: the queue may run after the hold ended and a
		// new one began, and that one must not be drained. One allocation,
		// on focus loss only.
		gen := h.gen
		w.QueueCommand(func(w *Window) {
			if w.viewState.hold.gen == gen {
				holdRelease(w)
			}
		})
	}
	if h.progress <= 0 {
		return
	}
	p := f32Min(h.progress, 1)
	base := s.Color
	fill := accentShift(base, -oklchRampDelta)
	h.stops = [4]GradientStop{
		{Color: fill, Pos: 0},
		{Color: fill, Pos: p},
		{Color: base, Pos: p},
		{Color: base, Pos: 1},
	}
	h.grad = GradientDef{Stops: h.stops[:], Direction: GradientToRight}
	if s.fx == nil {
		s.fx = w.allocEffects(shapeEffects{Gradient: &h.grad})
		return
	}
	s.fx.Gradient = &h.grad
}
