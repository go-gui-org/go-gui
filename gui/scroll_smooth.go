package gui

import (
	"math"
	"time"
)

// Discrete mouse-wheel scrolling eases toward a target offset instead
// of jumping instantly, and a touch fling glides on the same animation
// (scroll_momentum.go). Both are an exponential ease, not a spring: each
// tick moves the displayed offset a fraction of the remaining distance,
// set by a time constant (scrollEaseStep), so it decelerates naturally
// and takes the same time at any tick rate. A wheel ease settles in
// ~100 ms; a fling (tau 0.4 s) glides for about two seconds.
// Trackpad/precise scrolling already carries OS momentum and is NOT
// routed here (see scrollAxisBy).
const (
	scrollSmoothAnimationID = "___scroll_smooth___"
	// scrollSmoothFactor is the fraction of remaining distance moved
	// per 16 ms of time (~87% closed in ~112ms).
	scrollSmoothFactor = float32(0.25)
	// scrollSmoothSnap: within this many px of target, snap and stop.
	scrollSmoothSnap = float32(0.5)
)

// scrollAxis selects which scroll map an entry drives.
type scrollAxis uint8

const (
	scrollAxisY scrollAxis = iota
	scrollAxisX
)

// scrollSmoothEntry tracks one scrollable's eased offset. current is
// what layout reads (pushed to the scrollX/scrollY map each tick);
// target is where the wheel deltas want it.
type scrollSmoothEntry struct {
	id      string
	axis    scrollAxis
	target  float32
	current float32
	// tau is a fling's decay time constant in seconds (scroll_momentum.go);
	// 0 is the wheel ease. A fling aims at an unclamped target; the apply
	// pass stops it on the scroll edge, read fresh from the layout
	// (scrollFlingEdge), so the tick, which cannot read the layout, keeps
	// no bound that could go stale.
	tau float32
	// relative marks an ease armed by a distance (a wheel notch), not to
	// an offset: its target moves with the content (scrollSmoothShiftY).
	relative bool
	active   bool
	settled  bool // reached target this tick; retire next tick
	dirty    bool // current changed but not yet applied to the map
}

// scrollApply is a lock-free snapshot of an entry for the apply pass.
type scrollApply struct {
	id   string
	axis scrollAxis
	val  float32
}

// scrollSmoothAnimation is a per-window singleton Animation that eases
// every actively-scrolling container. Its entries are guarded by
// w.animMu: mutated by Update on the animation goroutine (which holds
// animMu) and by scrollSmoothBy/Cancel on the main goroutine.
// Displayed offsets are written only on the main goroutine, via a
// deferred commandApplyScrollSmooth, so the scrollX/scrollY maps stay
// single-goroutine.
//
// Two places step the entries (#1388). While frames run, FrameFn steps
// them at the start of each frame (stepScrollSmoothSync) by the real
// time since the last step, and the background tick yields. The tick
// phase then cannot beat against the display's vsync, and the first
// step of an ease shows on the frame after the wheel event, not one
// frame later. When no frame has run for scrollSyncStale (a hidden
// window, a stalled loop, a test that only flushes commands), the
// background tick steps them again.
type scrollSmoothAnimation struct {
	start time.Time
	// lastStep is when either path last stepped the entries. The sync
	// path measures its dt from it, so a background step and a sync step
	// never cover the same time twice. Zero until the first step.
	lastStep time.Time
	// lastSync is when FrameFn last visited a running animation. While
	// it is recent, the background tick yields (scrollSyncOwns).
	lastSync time.Time
	entries  []scrollSmoothEntry
	pending  []scrollApply // apply-pass scratch, main goroutine only
	stopped  bool
}

// Timing of the sync step (#1388).
const (
	// scrollSyncMinStep: a frame sooner than this after the last step
	// does not step. A step that small moves less than a pixel, and it
	// also stops a frame that runs right after a background step from
	// stepping the same time again.
	scrollSyncMinStep = time.Millisecond
	// scrollSyncMaxStep caps the dt of one sync step, so a frame after a
	// stall does not jump the ease most of the way at once.
	scrollSyncMaxStep = 50 * time.Millisecond
	// scrollSyncStale: when FrameFn has not visited for this long, the
	// background tick takes the stepping back.
	scrollSyncStale = 100 * time.Millisecond
)

// scrollSyncDT returns the dt in seconds for a sync step at now, with
// lastStep the time of the last step by either path. The first step of
// an ease (lastStep zero) takes the nominal animationCycle. ok is false
// when less than scrollSyncMinStep has passed: the frame does not step.
// A pure function, so the timing rules test with a fake clock.
func scrollSyncDT(lastStep, now time.Time) (dt float32, ok bool) {
	if lastStep.IsZero() {
		return float32(animationCycle.Seconds()), true
	}
	elapsed := now.Sub(lastStep)
	if elapsed < scrollSyncMinStep {
		return 0, false
	}
	return float32(min(elapsed, scrollSyncMaxStep).Seconds()), true
}

// scrollSyncOwns reports whether FrameFn owns the stepping at now: it
// visited less than scrollSyncStale ago (lastSync). The background tick
// then yields, so the two never both step the same frame.
func scrollSyncOwns(lastSync, now time.Time) bool {
	return !lastSync.IsZero() && now.Sub(lastSync) < scrollSyncStale
}

// ID implements Animation.
func (s *scrollSmoothAnimation) ID() string { return scrollSmoothAnimationID }

// RefreshKind implements Animation. Scroll offset repositions children
// during layout arrange, so a full layout rebuild is required.
func (s *scrollSmoothAnimation) RefreshKind() AnimationRefreshKind {
	return AnimationRefreshLayout
}

// IsStopped implements Animation.
func (s *scrollSmoothAnimation) IsStopped() bool { return s.stopped }

// SetStart implements Animation.
func (s *scrollSmoothAnimation) SetStart(t time.Time) { s.start = t }

// scrollSmoothTau is the wheel ease's time constant: moving
// scrollSmoothFactor of the distance per 16 ms is an exponential ease
// with tau = -16 ms / ln(1 - factor), about 55.6 ms.
var scrollSmoothTau = float32(
	-animationCycle.Seconds() / math.Log(1-float64(scrollSmoothFactor)))

// scrollEaseStep is the fraction of the remaining distance an
// exponential ease with time constant tau covers in a tick of dt
// seconds. The loop ticks at the display rate (#1018), so dt changes;
// the exponential keeps the ease the same in time: four 4 ms ticks move
// as far as one 16 ms tick. A dt that is not positive and finite takes
// the nominal 16 ms step.
func scrollEaseStep(dt, tau float32) float32 {
	if !f32IsFinite(dt) || dt <= 0 {
		dt = float32(animationCycle.Seconds())
	}
	return float32(1 - math.Exp(-float64(dt)/float64(tau)))
}

// Update implements Animation. Runs on the animation goroutine while
// w.animMu is held (see animationLoop). It does nothing while FrameFn
// steps the entries (scrollSyncOwns). The animation stays registered,
// so the tick takes over again if the frames stop. A hidden window
// draws no frames and its FrameFn does not step, so there the tick
// always steps.
func (s *scrollSmoothAnimation) Update(w *Window, dt float32, ac *AnimationCommands) bool {
	now := ac.clock()
	occluded := w != nil && w.occluded.Load()
	if !occluded && scrollSyncOwns(s.lastSync, now) {
		// No refresh is needed to keep the frames going: every backend
		// calls FrameFn again after a frame that rebuilt, and the sync
		// step marks a refresh while an entry still moves.
		return false
	}
	s.lastStep = now
	anyActive, anyDirty := s.advanceEntriesLocked(dt)
	if !anyActive {
		// All entries are inactive: drop them rather than retaining one
		// per scrollable ever touched for the window's lifetime. The
		// next ease rebuilds its entry from the displayed offset (see
		// scrollSmoothArm), so nothing is lost. Entries with a dirty
		// value the main thread has not applied yet are kept: the
		// apply pass is keyed on dirty, and a slow flush must still
		// apply the final value instead of ending fractionally short.
		if !anyDirty {
			s.entries = s.entries[:0]
		}
		s.stopped = true
		return false
	}
	ac.appendOnDone(commandApplyScrollSmooth)
	return true
}

// advanceEntriesLocked steps every active entry by dt seconds. It
// reports whether any entry is still active and whether any holds a
// value the apply pass has not written yet. Caller holds w.animMu.
func (s *scrollSmoothAnimation) advanceEntriesLocked(dt float32) (anyActive, anyDirty bool) {
	step := scrollEaseStep(dt, scrollSmoothTau)
	for i := range s.entries {
		e := &s.entries[i]
		if e.dirty {
			anyDirty = true
		}
		if !e.active {
			continue
		}
		if e.settled {
			// Final value was applied last tick; retire now.
			e.active = false
			continue
		}
		diff := e.target - e.current
		if !f32IsFinite(diff) {
			// Poisoned entry (NaN/Inf target or current): retire
			// instead of ticking forever without converging.
			e.active = false
			continue
		}
		if f32Abs(diff) < scrollSmoothSnap {
			e.current = e.target
			e.settled = true
		} else if e.tau > 0 {
			e.current += diff * scrollEaseStep(dt, e.tau)
		} else {
			e.current += diff * step
		}
		e.dirty = true
		anyActive = true
	}
	return anyActive, anyDirty
}

// anyActiveLocked reports whether any entry still eases. Caller holds
// w.animMu.
func (s *scrollSmoothAnimation) anyActiveLocked() bool {
	for i := range s.entries {
		if s.entries[i].active {
			return true
		}
	}
	return false
}

// restartLocked marks the animation running again after an arm. A
// stopped animation also forgets its step times: the first step of the
// new ease takes the nominal dt (scrollSyncDT), not the time since the
// last ease ended, and the background tick does not yield to a FrameFn
// visit from that ease. Caller holds w.animMu.
func (s *scrollSmoothAnimation) restartLocked() {
	if s.stopped {
		s.lastStep = time.Time{}
		s.lastSync = time.Time{}
	}
	s.stopped = false
}

// entryFor returns the entry for id+axis, creating an inactive
// one if absent. Caller must hold w.animMu.
func (s *scrollSmoothAnimation) entryFor(id string, axis scrollAxis) *scrollSmoothEntry {
	if e := s.findEntry(id, axis); e != nil {
		return e
	}
	s.entries = append(s.entries, scrollSmoothEntry{id: id, axis: axis})
	return &s.entries[len(s.entries)-1]
}

// findEntry returns the entry for id+axis, or nil. Caller must
// hold w.animMu.
func (s *scrollSmoothAnimation) findEntry(id string, axis scrollAxis) *scrollSmoothEntry {
	for i := range s.entries {
		if s.entries[i].id == id && s.entries[i].axis == axis {
			return &s.entries[i]
		}
	}
	return nil
}

// scrollSmoothBy accumulates a discrete-wheel delta into the eased
// target for layout's scrollable and (re)arms the smoother. Mirrors
// scrollVertical/Horizontal's clamp/ScrollMultiplier math but defers
// the displayed offset to the animation. Returns true if a repaint is
// warranted. Main goroutine only.
func scrollSmoothBy(w *Window, layout *Layout, axis scrollAxis, delta float32) bool {
	displayed, maxOffset, ok := scrollSmoothParams(w, layout, axis)
	if !ok {
		return false
	}
	// Post-generation read: this window's theme, not the frame cache.
	increment := delta * w.themeRef().ScrollMultiplier
	// Discrete-wheel path: mirror for an RTL container exactly as the instant
	// path does in scrollHorizontal (scrollMirrorsX).
	if axis == scrollAxisX && scrollMirrorsX(layout.Shape) {
		increment = -increment
	}
	return scrollSmoothArm(w, layout.Shape.idKey(), axis, displayed, maxOffset, increment, true)
}

// scrollSmoothTo arms the smoother toward an absolute offset
// (negative) for layout's scrollable, easing from the displayed
// offset with the same exponential lerp as discrete-wheel scrolling.
// Returns true if an ease was started. Main goroutine only.
func scrollSmoothTo(w *Window, layout *Layout, axis scrollAxis, offset float32) bool {
	displayed, maxOffset, ok := scrollSmoothParams(w, layout, axis)
	if !ok {
		return false
	}
	return scrollSmoothArm(w, layout.Shape.idKey(), axis, displayed, maxOffset, offset, false)
}

// scrollSmoothParams validates that layout can ease on axis and
// returns the displayed offset and scroll bound. Main goroutine only.
func scrollSmoothParams(w *Window, layout *Layout, axis scrollAxis) (displayed, maxOffset float32, ok bool) {
	id := layout.Shape.idKey()
	if !layout.Shape.Scrollable || id == "" {
		return 0, 0, false
	}
	if axis == scrollAxisY && layout.Shape.ScrollMode == ScrollHorizontalOnly {
		return 0, 0, false
	}
	if axis == scrollAxisX && layout.Shape.ScrollMode == ScrollVerticalOnly {
		return 0, 0, false
	}

	// Default 0: unscrolled position when no offset recorded yet.
	if axis == scrollAxisY {
		maxOffset = scrollMaxOffsetY(layout)
		displayed = w.scrollY().GetOr(id, 0)
	} else {
		maxOffset = scrollMaxOffsetX(layout)
		displayed = w.scrollX().GetOr(id, 0)
	}
	return displayed, maxOffset, true
}

// scrollSmoothArm updates the smoother entry for id+axis toward a new
// target and (re)arms the animation. When relative, amount is added
// to the current base (the in-flight target when active, else the
// displayed offset); otherwise amount is an absolute offset. The
// result clamps to [maxOffset, 0]. Returns false when the target is
// non-finite or already in effect. Main goroutine only.
func scrollSmoothArm(w *Window, id string, axis scrollAxis, displayed, maxOffset, amount float32, relative bool) bool {
	w.animMu.Lock()
	defer w.animMu.Unlock()
	if w.scrollSmooth == nil {
		w.scrollSmooth = &scrollSmoothAnimation{}
	}
	ss := w.scrollSmooth
	e := ss.entryFor(id, axis)

	base := displayed
	if e.active && e.tau == 0 {
		base = e.target
	} else if e.active {
		// A wheel or programmatic ease during a fling takes over from
		// where the fling is, not from the far point it aimed at.
		base = e.current
		displayed = e.current
	}
	target := amount
	if relative {
		target = base + amount
	}
	newTarget := f32Clamp(target, maxOffset, 0)
	if !f32IsFinite(newTarget) {
		// NaN delta, multiplier, or displayed offset would poison the
		// ease into a never-settling animation. Reject the event.
		return false
	}
	if newTarget == base {
		return false // already at/heading to this offset
	}
	// Only now does the entry become a wheel ease: a rejected request
	// must leave a fling a fling, or it would ease on toward the
	// fling's unclamped target with no edge stop (#1110).
	e.tau = 0
	e.relative = relative
	if !e.active {
		e.current = displayed
	}
	e.target = newTarget
	e.active = true
	e.settled = false
	ss.restartLocked()
	w.animationAddLocked(ss)
	return true
}

// scrollSmoothCancel deactivates any eased scroll for id+axis so
// a direct offset write (trackpad, keyboard, scrollbar drag,
// programmatic) is not overwritten by an in-flight ease. No-op if none
// active. Main goroutine only.
func scrollSmoothCancel(w *Window, id string, axis scrollAxis) {
	if axis == scrollAxisY {
		// The same later-intent rule covers a pending index-addressed
		// scroll: it re-applies for a few frames while its rows are
		// measured (layoutApplyVirtualScrolls), and would snap the
		// direct write back. scrollIndexRequest cancels before it
		// queues, so it never drops its own request. Outside animMu:
		// virtualScrolls is main-goroutine state.
		w.dropVirtualScroll(id)
	}
	scrollSmoothStop(w, id, axis)
}

// scrollSmoothStop deactivates the eased scroll for id+axis and leaves
// any pending index-addressed scroll alone: the part of
// scrollSmoothCancel for a caller that writes no offset itself.
// Main goroutine only.
func scrollSmoothStop(w *Window, id string, axis scrollAxis) {
	w.animMu.Lock()
	defer w.animMu.Unlock()
	if w.scrollSmooth == nil {
		return
	}
	if e := w.scrollSmooth.findEntry(id, axis); e != nil {
		e.active = false
		e.settled = false
		// Drop any unapplied eased value: the direct write that
		// triggered this cancel must not be overwritten by a stale
		// apply on the next flush.
		e.dirty = false
	}
}

// scrollSmoothPending is one snapshot of an eased scroll's offsets:
// where an active ease is heading, and a value a tick computed that the
// apply pass has not flushed yet. A fling's target is unclamped; the
// caller clamps it to the range.
type scrollSmoothPending struct {
	target, pending       float32
	hasTarget, hasPending bool
}

// scrollSmoothPeek returns the offsets the ease for id+axis can still
// leave applied, read under one lock so both come from the same tick,
// and false when there are none. A retired entry can still hold an
// unflushed final value. Main goroutine only.
func scrollSmoothPeek(w *Window, id string, axis scrollAxis) (scrollSmoothPending, bool) {
	w.animMu.Lock()
	defer w.animMu.Unlock()
	var r scrollSmoothPending
	if w.scrollSmooth == nil {
		return r, false
	}
	e := w.scrollSmooth.findEntry(id, axis)
	if e == nil {
		return r, false
	}
	if e.active {
		r.target, r.hasTarget = e.target, true
	}
	if e.dirty {
		r.pending, r.hasPending = e.current, true
	}
	return r, r.hasTarget || r.hasPending
}

// scrollSmoothDropPending discards the unflushed value pending for
// id+axis and sets the ease's position back to displayed, the offset
// layout shows, so an active ease goes on toward its target from there.
// A tick that ran since the caller's peek has replaced the value, and
// the call then does nothing. Main goroutine only.
func scrollSmoothDropPending(w *Window, id string, axis scrollAxis, pending, displayed float32) {
	w.animMu.Lock()
	defer w.animMu.Unlock()
	if w.scrollSmooth == nil {
		return
	}
	if e := w.scrollSmooth.findEntry(id, axis); e != nil && e.dirty && e.current == pending {
		e.dirty = false
		e.current = displayed
		// A settled entry retires on its next tick without moving
		// current again; it must tick back to its target first.
		e.settled = false
	}
}

// scrollSmoothShiftY moves any in-flight vertical ease for id by dy.
// Used by scroll anchoring and re-measuring when they rewrite the
// displayed offset mid-ease, so the animation continues from the
// corrected position instead of stomping the correction on its next
// tick. An ease to an offset keeps its target: that offset is a place. A
// wheel notch is a distance, so its target moves with the content, or the
// ease would travel the correction on screen as well. A fling moves its
// target too, so it glides on in the same direction instead of reversing;
// its bound is re-read on the next apply. Main goroutine only.
func scrollSmoothShiftY(w *Window, id string, dy float32) {
	w.animMu.Lock()
	defer w.animMu.Unlock()
	if w.scrollSmooth == nil {
		return
	}
	if e := w.scrollSmooth.findEntry(id, scrollAxisY); e != nil && e.active {
		e.current += dy
		switch {
		case e.tau > 0:
			e.target += dy
		case e.relative:
			e.target = min(e.target+dy, 0)
		}
		e.dirty = true
		if !f32IsFinite(e.current) {
			e.active = false
			e.dirty = false
		}
	}
}

// scrollSmoothReset drops all eased-scroll state. Called when the view
// tree is rebuilt (clearHotMaps), since scroll id keys may change.
func (w *Window) scrollSmoothReset() {
	w.animMu.Lock()
	defer w.animMu.Unlock()
	if w.scrollSmooth != nil {
		w.scrollSmooth.stopped = true
		w.scrollSmooth.entries = w.scrollSmooth.entries[:0]
	}
}

// commandApplyScrollSmooth writes each active entry's eased offset to
// the scroll map and fires OnScroll. Runs on the main goroutine
// (enqueued via AppendOnDone). Snapshots under animMu, then applies
// outside it so OnScroll callbacks may safely re-enter animMu.
func commandApplyScrollSmooth(w *Window) {
	ss := w.scrollSmooth
	if ss == nil {
		return
	}
	w.animMu.Lock()
	ss.collectPendingLocked(w)
	w.animMu.Unlock()
	ss.applyPending(w)
}

// stepScrollSmoothSync steps the running eases at the start of FrameFn,
// on the main goroutine, by the real time since the last step, and
// applies the result before the frame builds (#1388). The background
// tick steps on its own clock, whose phase beats against the display's
// vsync and shows as judder; its result also lands one frame late.
// While this runs every frame, the tick yields (scrollSyncOwns).
//
// It marks a layout refresh while an offset moved. It does not wake the
// main thread: it runs on it. Every backend calls FrameFn again after a
// frame that rebuilt (Metal, X11 and Win32 poll without a wait, Wayland
// waits for the frame callback, web, iOS and Android run on the display
// clock), so the next frame comes without a wake and steps again.
func (w *Window) stepScrollSmoothSync() {
	// A hidden window draws nothing; the background tick steps it.
	if w.occluded.Load() {
		return
	}
	w.animMu.Lock()
	ss := w.scrollSmooth
	if ss == nil || ss.stopped {
		w.animMu.Unlock()
		return
	}
	now := w.clockNow()
	// The visit claims the stepping even when it does not step: a frame
	// right after a background step skips (scrollSyncMinStep), and the
	// next frame then steps alone.
	ss.lastSync = now
	dt, ok := scrollSyncDT(ss.lastStep, now)
	if !ok {
		// A claim must still ask for the next frame while an ease runs.
		// The tick yields to the claim and wakes nothing, and a backend
		// that idles when FrameFn draws nothing (Metal waits with no
		// timeout) would hold the ease still until scrollSyncStale.
		keepGoing := ss.anyActiveLocked()
		w.animMu.Unlock()
		if keepGoing {
			w.markLayoutRefresh(refreshAnimation)
		}
		return
	}
	ss.lastStep = now
	anyActive, _ := ss.advanceEntriesLocked(dt)
	// The collect also reaps the entries once none is active, after it
	// took their final values, as the background path's apply does.
	ss.collectPendingLocked(w)
	if !anyActive {
		// The background tick removes the stopped animation.
		ss.stopped = true
	}
	w.animMu.Unlock()

	if ss.applyPending(w) {
		w.markLayoutRefresh(refreshAnimation)
	}
}

// collectPendingLocked stops each fling on the edge it reached and moves
// every unapplied value into s.pending. Caller holds w.animMu.
func (s *scrollSmoothAnimation) collectPendingLocked(w *Window) {
	s.pending = s.pending[:0]
	// Reap fully-quiesced entries below: the animation tick cannot
	// clear a final value the main thread has not applied yet (see
	// Update), so the apply pass releases them once applied.
	quiesced := true
	for i := range s.entries {
		e := &s.entries[i]
		if e.tau > 0 && (e.active || e.dirty) {
			scrollFlingEdge(w, e)
		}
		// Keyed on dirty, not active: a settled entry retires on
		// the tick after its final value is computed, and a slow
		// flush must still apply that value instead of ending the
		// ease fractionally short of its target.
		if e.dirty {
			e.dirty = false
			s.pending = append(s.pending, scrollApply{
				id: e.id, axis: e.axis, val: e.current,
			})
		}
		if e.active {
			quiesced = false
		}
	}
	if quiesced {
		s.entries = s.entries[:0]
	}
}

// applyPending writes the values collectPendingLocked took to the scroll
// maps and fires OnScroll. It reports whether it wrote any. Main
// goroutine only, outside w.animMu, so OnScroll may re-enter animMu.
func (s *scrollSmoothAnimation) applyPending(w *Window) bool {
	for _, p := range s.pending {
		if p.axis == scrollAxisY {
			w.scrollY().Set(p.id, p.val)
		} else {
			w.scrollX().Set(p.id, p.val)
		}
		if ly, ok := findScrollLayout(w, p.id); ok {
			fireOnScroll(ly, w)
		}
	}
	return len(s.pending) > 0
}
