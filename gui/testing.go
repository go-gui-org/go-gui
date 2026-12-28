package gui

import (
	"errors"
	"fmt"
	"time"
)

// This file is the app-testing API (developer-ergonomics spec §4.6).
//
// Why it lives in package gui rather than a gui/guitest subpackage:
// driving a click means reaching Shape.events, which is unexported and
// should stay that way. A sibling package could only get there if the
// field were exported permanently, for the benefit of tests, on the
// single hottest struct in the library. §9 Q1 resolved this as
// "package gui".
//
// Why these drive Window.EventFn rather than calling the callback
// directly: the callback is the easy half. The interesting failures are
// in the other half — the widget never joined focus traversal, an
// overlay swallowed the click, the container clamped the scroll offset.
// Synthesizing an Event and pushing it through real dispatch exercises
// all of that; reaching into Shape.events would test only the part that
// was never broken.
//
// Targeting is by ID (§9 Q2). A coordinate-based TestClickAt is a
// separate future name, not an overload of these.

// Errors reported by the Test* methods. All are returned wrapped with
// the offending ID, so callers should match with errors.Is.
var (
	// ErrTestNoSuchID means no layout in the current tree carries the
	// requested ID. Usually one of: the view never rendered, the ID is
	// misspelled, or the widget is inside a collapsed/hidden branch that
	// the view function did not emit this frame.
	// exportaudit:keep — documented API (wiki Testing; errors.Is target)
	ErrTestNoSuchID = errors.New("gui: no widget with that ID")

	// ErrTestDisabled means the widget exists but is Disabled. Event
	// traversal skips disabled subtrees entirely (isChildEnabled), so
	// synthesizing the event would silently do nothing.
	// exportaudit:keep — documented API (wiki Testing; errors.Is target)
	ErrTestDisabled = errors.New("gui: widget is disabled")

	// ErrTestNotFocusable means the widget cannot hold focus, so a
	// keyboard event addressed to it can never be delivered. Requires
	// both Focusable and a non-empty ID (isFocusedTarget), and tab
	// order additionally requires !FocusSkip.
	// exportaudit:keep — documented API (wiki Testing; errors.Is target)
	ErrTestNotFocusable = errors.New("gui: widget is not focusable")

	// ErrTestNoHandler means the widget has no handler that could
	// respond to the synthesized event.
	// exportaudit:keep — documented API (wiki Testing; errors.Is target)
	ErrTestNoHandler = errors.New("gui: widget has no handler for that event")

	// ErrTestNotVisible means the widget has an empty clip rectangle, so
	// no coordinate hits it. A widget scrolled out of view, sized to
	// zero, or clipped away by an ancestor lands here.
	// exportaudit:keep — documented API (wiki Testing; errors.Is target)
	ErrTestNotVisible = errors.New("gui: widget has no visible area")

	// ErrTestUnhandled means the event was dispatched and reached the
	// end of traversal with nothing claiming it. The widget is present
	// and hittable, but something above it in z-order absorbed the
	// event, or no handler along the way called ctx.Consume().
	// exportaudit:keep — documented API (wiki Testing; errors.Is target)
	ErrTestUnhandled = errors.New("gui: event was not handled by any widget")

	// ErrTestNoScrollRoom means the widget is Scrollable but its
	// content fits inside it on the requested axis, so there is
	// nowhere to scroll. Separated from ErrTestUnhandled because the
	// two call for opposite fixes: this one says the fixture is wrong
	// (give the container more content, or less height), whereas
	// ErrTestUnhandled from a scroll says the container is real but
	// already pinned at its limit.
	// exportaudit:keep — documented API (wiki Testing; errors.Is target)
	ErrTestNoScrollRoom = errors.New("gui: scroll container has no room to scroll")
)

// TabDirection selects forward or backward traversal for TestTab.
type TabDirection int

const (
	// TabForward is plain Tab.
	TabForward TabDirection = iota
	// TabBackward is Shift-Tab.
	TabBackward
)

// Cleanuper is the part of testing.TB that NewTestWindow needs.
// *testing.T, *testing.B and *testing.F satisfy it. An interface rather
// than testing.TB keeps package testing out of the library's import
// graph.
type Cleanuper interface {
	Cleanup(func())
}

// testWindowSize is the default viewport for a test window. Arbitrary,
// but large enough that a FillFill root does not clip typical content
// down to nothing — a zero-size window would make every TestClick fail
// with ErrTestNotVisible for reasons that have nothing to do with the
// widget under test.
const testWindowSize = 800

// NewTestWindow builds a Window suitable for headless tests: no
// backend, no platform, no run loop.
//
// Differences from NewWindow, both of which exist because there is no
// backend to do the work:
//
//   - Width and Height default to testWindowSize when zero, so a
//     FillFill root has something to fill.
//   - cfg.OnInit is invoked before returning. The backend normally calls
//     it at window-open time, and an app that installs its view there
//     would otherwise render nothing.
//
// The injected interfaces (TextMeasurer, SvgParser, NativePlatform) stay
// nil, exactly as in the existing package tests. Layout therefore uses
// the no-measurer fallbacks: text extents are approximations, so assert
// on structure, state and focus, not on pixel widths.
//
// tb is the test (*testing.T, *testing.B or *testing.F). NewTestWindow
// registers w.WindowCleanup with it, so the window is torn down when the
// test ends (#840). In an app the backend calls WindowCleanup; a test has
// no backend. Without the cleanup, a window whose view started a
// repeating animation (a focused Input's blink cursor, a tooltip, drag
// auto-scroll) keeps its animation goroutine ticking at 60 Hz for the
// rest of the test binary, and that goroutine's mallocs show up in every
// later testing.AllocsPerRun gate. Taking tb makes the cleanup
// impossible to forget.
func NewTestWindow(tb Cleanuper, cfg WindowCfg) *Window {
	if cfg.Width == 0 {
		cfg.Width = testWindowSize
	}
	if cfg.Height == 0 {
		cfg.Height = testWindowSize
	}
	w := NewWindow(cfg)
	// LoadSettings and SaveSettings use an in-memory store, so a test
	// never reads or writes the real settings file (issue #848).
	w.settings.memory = true
	tb.Cleanup(w.WindowCleanup)
	if cfg.OnInit != nil {
		cfg.OnInit(w)
	}
	return w
}

// TestRender installs view as the window's view generator and runs one
// full frame: view function, layout arrange, renderer build. Like
// FrameFn, it runs a second layout pass when the first asked for one.
// It returns the composed root layout.
//
// Passing nil re-runs the frame with whatever generator is already
// installed — the usual way to observe the tree after a Test* action
// has changed state.
//
// The returned pointer is only valid until the next frame. Every Test*
// action below settles a frame when the event dirtied the window, which
// rebuilds the tree in place, so a *Layout captured before an action
// must not be read after it. Call TestRender(nil) again instead.
//
// When a Test* action returns, this has run, in order and repeated
// until the window is quiet: the commands handlers queued with
// [Window.QueueCommand], the frame rebuild, and the deferred callbacks
// that rebuild raised (a blur commit, for example). The repeat stops
// after 8 passes, so a command that queues itself again cannot hang a
// test. Animation time does not advance. Animation ticks come from a
// goroutine on the wall clock; a tick already queued when the action
// settles is applied, as in a real frame, but no Test* call waits for
// an animation to end. To move animation time, call [Window.TestStep]:
// it replaces the goroutine with a manual clock the test advances.
func (w *Window) TestRender(view func(*Window) View) *Layout {
	if view != nil {
		w.SetView(view)
	}
	w.markLayoutRefresh(refreshTest)
	w.Update()
	// FrameFn runs one more pass when the arrange pass asked for it (a
	// new hover target, a scrollbar hook part that changed size), so a
	// frame on screen shows the settled tree. Do the same, or a one-shot
	// capture shows the first pass.
	if w.layoutPending() {
		w.Update()
	}
	return &w.layout
}

// TestStep advances the window's clock by dt, ticks every animation
// once with that dt, and runs one frame (FrameFn). It reports whether
// the frame rebuilt, the value FrameFn returns to a backend.
//
// The first call switches the window to a manual clock and stops the
// animation goroutine. From then on, time in the window moves only
// when TestStep is called: tweens, springs, keyframes, Animate delays,
// the caret blink, tooltip delays, double-click timing, SVG
// animations, the recheck of an SVG file for edits and the
// accessibility sync throttle all read it. Ten minutes of a session
// therefore run in as much wall time as the frames cost, and the same
// inputs give the same frames. tools/soak drives a whole app this way
// (#1262).
//
// The switch is one-way. TestStep is for headless tests only: on a
// window a backend runs, it stops the animations from playing.
// TestStep(0) switches the clock without moving it. dt must not be
// negative; TestStep panics on a negative dt, as AnimationAdd does on
// an empty ID. Call it on the goroutine that drives the window, as for
// every other Test* method.
//
// The time-travel pin still wins in w.Now(): a scrubbed window shows
// its snapshot instant whatever the manual clock reads. Profiling
// timers keep wall time, because they measure real cost.
func (w *Window) TestStep(dt time.Duration) bool {
	if dt < 0 {
		panic("gui: TestStep requires a non-negative dt")
	}
	if !w.manualClock.Load() {
		w.startManualClock()
	}
	w.manualOffset.Add(int64(dt))
	w.animMu.Lock()
	idle := len(w.animations) == 0
	w.animMu.Unlock()
	if !idle {
		w.animationTick(&w.stepAC, &w.stepStopped, float32(dt.Seconds()))
	}
	return w.FrameFn()
}

// startManualClock is the first TestStep's switch to the manual clock.
// The base is written before the flag, so a reader that sees the flag
// also sees the base. An AnimationAdd on another goroutine can read the
// flag as false just before the Store and reach animationStartOnce
// after it, so the flag alone does not block a start. Using up the
// Once here closes that gap: Do waits for a start already inside it,
// and any later start runs nothing. stopAnimationLoop then stops a
// goroutine that did start. The tick scratch is built here, once, so a
// step allocates nothing.
func (w *Window) startManualClock() {
	w.manualBase = time.Now()
	w.manualClock.Store(true)
	w.animationStartOnce.Do(func() {})
	w.stopAnimationLoop()
	w.stepDeferred = make([]queuedCommand, 0, 8)
	w.stepStopped = make([]string, 0, 4)
	w.stepAC = newAnimationCommands(&w.stepDeferred)
	// Touch gestures keep their own injectable clock. Point it at the
	// window clock unless a test already set one.
	if w.viewState.gesture.nowFn == nil {
		w.viewState.gesture.nowFn = func() int64 {
			return w.clockNow().UnixNano()
		}
	}
}

// settle does the work FrameFn would do after the event just
// dispatched, until the window is quiet. With no backend running,
// nothing else would. Without it the caller observes pre-event
// geometry, and — more subtly — scroll offsets stay unclamped, because
// the clamp lives in layoutAdjustScrollOffsets during arrange, not in
// the scroll handler.
//
// Each pass runs the queued commands first, then rebuilds (#829). A
// handler that must not call SetFocus or SetView under the frame lock
// queues it with QueueCommand, and those are the flows a test most
// wants to check. A pass rebuilds with a full Update when:
//
//   - a command ran. SetFocus sets no refresh flag, so the flag alone
//     cannot tell that the frame is stale.
//   - the previous Update ran deferred callbacks (window_deferred.go).
//     They run after the renderers were built, so their changes are
//     absent from that frame. FrameFn re-runs on the same report.
//   - the layout flag is set.
//
// Otherwise a render-only flag gets a render-only pass, and no flag
// ends the loop. A command, view or callback that queues more work
// lands in the next pass. The loop is bounded, so a command that
// queues itself again cannot hang a test.
func (w *Window) settle() {
	stale := false // the previous pass's deferred-callback report
	for range maxSettlePasses {
		ran := w.flushCommands()
		switch {
		case ran || stale || w.layoutPending():
			if ran {
				w.markLayoutRefresh(refreshCommand)
			}
			if stale {
				w.markLayoutRefresh(refreshDeferred)
			}
			stale = w.Update()
		case w.renderPending():
			stale = w.updateRenderOnly()
		default:
			return
		}
	}
	// A chain that needs exactly maxSettlePasses passes ends quiet.
	// Warn only when work is still left, or the warning is false.
	if !stale && !w.refreshPending() &&
		w.pendingCommandCount() == 0 {
		return
	}
	w.debugWarn(debugCheckDeferredLoop, "settle",
		"window still dirty after %d settle passes; "+
			"a queued command or callback is re-queueing itself",
		maxSettlePasses)
}

// maxSettlePasses bounds settle. The legitimate chains are short: a
// command that moves focus, whose blur defers a callback, whose change
// needs one more rebuild. Pinned to the deferred-callback bound so the
// two loops cannot drift apart.
const maxSettlePasses = maxDeferredCallbackBatches

// testTarget resolves effectiveID to a layout and rejects the two
// states in which dispatching any event is meaningless.
func (w *Window) testTarget(effectiveID string) (*Layout, error) {
	ly, ok := w.layout.FindByID(effectiveID)
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrTestNoSuchID, effectiveID)
	}
	if ly.Shape == nil {
		return nil, fmt.Errorf("%w: %q", ErrTestNoSuchID, effectiveID)
	}
	if ly.Shape.Disabled {
		return nil, fmt.Errorf("%w: %q", ErrTestDisabled, effectiveID)
	}
	return ly, nil
}

// testHitPoint returns a coordinate guaranteed to hit ly, or an error
// when no such coordinate exists.
//
// The center of shapeClip, not of the shape: PointInShape tests the
// clip rectangle, so a widget partly scrolled out of its container has
// a shape center that misses and a clip center that does not.
//
// The center is in the widget's own frame. Under a view transform on the
// widget or an ancestor, it is drawn somewhere else, so it is mapped out
// to the window through those transforms (shapeHitPoint).
func testHitPoint(ly *Layout, effectiveID string) (x, y float32, err error) {
	x, y, ok := shapeHitPoint(ly)
	if !ok {
		return 0, 0, fmt.Errorf("%w: %q", ErrTestNotVisible, effectiveID)
	}
	return x, y, nil
}

// TestClick synthesizes a left-button press and release at the center of
// the widget's visible area, dispatched from the window root exactly as
// the backend would.
//
// Hit-testing, not the ID, decides who receives it. The ID only picks
// the coordinate. If a floating overlay covers the target, the overlay
// gets the click — which is the real behavior, and the reason this
// drives dispatch instead of calling the callback.
//
// Known gap: when the overlay consumes the click, this returns nil, not
// an error. Dispatch does not report which shape it delivered to, so
// "handled by the target" and "handled by something on top of the
// target" are indistinguishable from here. ErrTestUnhandled therefore
// catches only total non-delivery. Assert on the state the click was
// supposed to change; do not read a nil return as proof the target
// fired.
//
// OnClick and OnMouseDown fire on press (see mouseDownHandler), so the
// release is sent only for the benefit of OnMouseUp handlers and
// drag-end logic.
//
// Returns ErrTestNoHandler when the widget has neither an OnClick, an
// OnMouseDown nor focusability, since a click on such a widget cannot
// have any effect worth asserting on.
//
// effectiveID is the widget's effective ID: a leaf under an ID-bearing
// ancestor is addressed by its full path ("detail:nav"), not by the
// leaf its Cfg was written with. Read it back with [Window.ResolveID].
func (w *Window) TestClick(effectiveID string) error {
	ly, err := w.testTarget(effectiveID)
	if err != nil {
		return err
	}
	ev := ly.Shape.events
	hasClick := ly.Shape.hasEvents() &&
		(ev.OnClick != nil || ev.OnMouseDown != nil)
	if !hasClick && !ly.Shape.Focusable {
		return fmt.Errorf("%w: %q has no click handler and is not focusable",
			ErrTestNoHandler, effectiveID)
	}
	x, y, err := testHitPoint(ly, effectiveID)
	if err != nil {
		return err
	}
	down := Event{
		Type: EventMouseDown, MouseButton: MouseLeft,
		MouseX: x, MouseY: y,
	}
	w.EventFn(&down)
	// Re-resolve rather than reuse ly: the press may have changed state
	// (focus, popup dismissal), and settling rebuilds the tree, so the
	// release must be aimed at the post-press geometry.
	w.settle()
	up := Event{
		Type: EventMouseUp, MouseButton: MouseLeft,
		MouseX: x, MouseY: y,
	}
	w.EventFn(&up)
	w.settle()
	if !down.IsHandled {
		return fmt.Errorf("%w: click on %q", ErrTestUnhandled, effectiveID)
	}
	return nil
}

// testFocusable resolves effectiveID and rejects it unless it can actually hold
// focus. Decided by Shape.canTakeFocus, the same predicate dispatch
// and tab order use; a widget with Focusable set but no ID is the
// silent no-op the requiredid analyzer and the RequireID panic exist
// to prevent.
func (w *Window) testFocusable(effectiveID string) (*Layout, error) {
	ly, err := w.testTarget(effectiveID)
	if err != nil {
		return nil, err
	}
	if !ly.Shape.canTakeFocus() {
		return nil, fmt.Errorf("%w: %q", ErrTestNotFocusable, effectiveID)
	}
	return ly, nil
}

// TestFocus moves keyboard focus to the widget, as clicking it or
// tabbing to it would.
//
// It does not change which device was used last, so it does not decide
// whether the focus ring shows. A new window shows it; after [Window.TestClick]
// a non-text widget does not until a key.
//
// FocusSkip is not rejected: a skipped widget is out of tab order but
// can still be focused programmatically, which is what this does.
func (w *Window) TestFocus(effectiveID string) error {
	if _, err := w.testFocusable(effectiveID); err != nil {
		return err
	}
	w.SetFocus(effectiveID)
	w.settle()
	return nil
}

// TestKey focuses the widget and delivers one key press and release.
//
// Unlike TestClick this does not report ErrTestUnhandled. A focused
// widget legitimately ignores most keys, and keydownHandler also feeds
// global commands, tab traversal and container scrolling — "nothing
// consumed it" is normal, not a defect. Assert on the state change
// instead.
//
// effectiveID is the widget's effective ID: a leaf under an ID-bearing
// ancestor is addressed by its full path ("detail:nav"), not by the
// leaf its Cfg was written with. Read it back with [Window.ResolveID].
func (w *Window) TestKey(effectiveID string, key KeyCode, mods Modifier) error {
	if err := w.TestFocus(effectiveID); err != nil {
		return err
	}
	down := Event{Type: EventKeyDown, KeyCode: key, Modifiers: mods}
	w.EventFn(&down)
	w.settle()
	up := Event{Type: EventKeyUp, KeyCode: key, Modifiers: mods}
	w.EventFn(&up)
	w.settle()
	return nil
}

// TestType focuses the widget and delivers text one rune at a time as
// character events, the same granularity the backend produces.
//
// Character events, not key events: typing is EventChar, and an input
// that only handled EventKeyDown would wrongly appear to work if this
// sent key codes. Empty text focuses the widget and delivers nothing.
//
// effectiveID is the widget's effective ID: a leaf under an ID-bearing
// ancestor is addressed by its full path ("detail:nav"), not by the
// leaf its Cfg was written with. Read it back with [Window.ResolveID].
func (w *Window) TestType(effectiveID string, text string) error {
	if err := w.TestFocus(effectiveID); err != nil {
		return err
	}
	for _, r := range text {
		e := Event{Type: EventChar, CharCode: uint32(r)}
		w.EventFn(&e)
		w.settle()
	}
	return nil
}

// TestTab presses Tab (or Shift-Tab) and returns the ID that holds focus
// afterwards.
//
// Sent as a real key event rather than by calling NextFocusable, so a
// widget whose OnKeyDown swallows Tab is observed swallowing it: the
// returned ID is then unchanged, which is the bug the test is looking
// for.
//
// An empty returned ID means nothing is focused — typically no widget in
// the tree qualifies for tab order (Focusable, non-empty ID, !FocusSkip,
// !Disabled).
func (w *Window) TestTab(dir TabDirection) (focusedID string, err error) {
	mods := Modifier(0)
	if dir == TabBackward {
		mods = ModShift
	}
	e := Event{Type: EventKeyDown, KeyCode: KeyTab, Modifiers: mods}
	w.EventFn(&e)
	w.settle()
	return w.FocusID(), nil
}

// TestScroll synthesizes a scroll over the widget and applies it
// immediately. Positive dy scrolls up. The delta is multiplied by the
// theme's ScrollMultiplier, exactly as a real scroll is.
//
// Sent as a precise/trackpad scroll (ScrollPrecise true), not a discrete
// wheel, and that is not a detail a test can ignore: the discrete path
// does not move the offset at all. It arms an exponential ease
// (scrollSmoothBy) that lands over subsequent frames driven by the
// animation goroutine, which no headless test runs — and even if one
// did, clearHotMaps calls scrollSmoothReset on every view rebuild, so
// settling a frame would discard the in-flight ease. The precise path
// (scrollVertical/scrollHorizontal) writes the offset synchronously,
// which is the only behavior a test can assert on. A widget that
// branches on Event.ScrollPrecise will therefore see the trackpad
// branch here.
//
// The widget under the cursor is not guaranteed to receive it.
// mouseScrollHandler offers the event to the focused element's
// OnMouseScroll first and only then falls back to the shape under the
// cursor, so a focused scrollable elsewhere in the tree wins. Real
// behavior, faithfully reproduced; clear focus first if the test means
// to isolate the container.
//
// Returns ErrTestNoHandler when the widget is neither Scrollable nor
// has an OnMouseScroll, ErrTestNoScrollRoom when it is a scroll
// container whose content already fits, and ErrTestUnhandled when the
// event reached no one — including the case where it fell through to a
// scrollable already pinned at its limit.
//
// effectiveID is the widget's effective ID: a leaf under an ID-bearing
// ancestor is addressed by its full path ("detail:nav"), not by the
// leaf its Cfg was written with. Read it back with [Window.ResolveID].
func (w *Window) TestScroll(effectiveID string, dx, dy float32) error {
	ly, err := w.testTarget(effectiveID)
	if err != nil {
		return err
	}
	hasScroll := ly.Shape.hasEvents() && ly.Shape.events.OnMouseScroll != nil
	if !ly.Shape.Scrollable && !hasScroll {
		return fmt.Errorf("%w: %q is not Scrollable and has no OnMouseScroll",
			ErrTestNoHandler, effectiveID)
	}
	x, y, err := testHitPoint(ly, effectiveID)
	if err != nil {
		return err
	}
	// Each call is its own gesture. Two calls inside the latch gap, on wall
	// time, must not share a stream (scroll_latch.go).
	w.wheelLatchClear()
	e := Event{
		Type:          EventMouseScroll,
		ScrollPrecise: true, // instant path; see the doc comment
		MouseX:        x, MouseY: y, ScrollX: dx, ScrollY: dy,
	}
	w.EventFn(&e)
	w.settle()
	if !e.IsHandled {
		// Re-resolve: settle() rebuilt the tree, so the ly captured
		// above is stale (see TestRender's doc comment).
		if cur, rerr := w.testTarget(effectiveID); rerr == nil {
			if err = testScrollRoomErr(cur, effectiveID, dx, dy); err != nil {
				return err
			}
		}
		return fmt.Errorf("%w: scroll on %q", ErrTestUnhandled, effectiveID)
	}
	return nil
}

// testScrollRoomErr reports ErrTestNoScrollRoom when ly is a scroll
// container whose content fits on every axis the caller asked to
// scroll. Returns nil when there is room, leaving the caller to report
// the generic ErrTestUnhandled.
//
// Room is measured the same way layoutAdjustScrollOffsets clamps —
// viewport minus content — so this cannot disagree with the clamp that
// actually swallowed the scroll.
func testScrollRoomErr(ly *Layout, effectiveID string, dx, dy float32) error {
	if !ly.Shape.Scrollable {
		return nil
	}
	roomX := contentWidth(ly) - (ly.Shape.Width - ly.Shape.paddingWidth())
	roomY := contentHeight(ly) - (ly.Shape.Height - ly.Shape.paddingHeight())
	if dx != 0 && roomX > 0 {
		return nil
	}
	if dy != 0 && roomY > 0 {
		return nil
	}
	return fmt.Errorf(
		"%w: %q content is %.0fx%.0f inside a %.0fx%.0f viewport",
		ErrTestNoScrollRoom, effectiveID,
		contentWidth(ly), contentHeight(ly),
		ly.Shape.Width-ly.Shape.paddingWidth(),
		ly.Shape.Height-ly.Shape.paddingHeight(),
	)
}

// TestScrollOffset reads a scroll container's current offset.
//
// Values are the raw stored offsets, which are zero or negative: the
// offset is added to child positions, so scrolling down moves content up
// and y goes negative. layoutAdjustScrollOffsets clamps them during
// arrange, so what this returns is already bounded by content size.
//
// Returns ErrTestNoHandler when the widget is not Scrollable, since a
// non-scrollable widget has no offset rather than an offset of zero, and
// silently reporting 0 would make an over-scroll assertion pass for the
// wrong reason.
//
// effectiveID is the widget's effective ID: a leaf under an ID-bearing
// ancestor is addressed by its full path ("detail:nav"), not by the
// leaf its Cfg was written with. Read it back with [Window.ResolveID].
func (w *Window) TestScrollOffset(effectiveID string) (x, y float32, err error) {
	ly, err := w.testTarget(effectiveID)
	if err != nil {
		return 0, 0, err
	}
	if !ly.Shape.Scrollable {
		return 0, 0, fmt.Errorf("%w: %q is not Scrollable", ErrTestNoHandler, effectiveID)
	}
	// Read-only accessors: a query must not allocate the state maps as a
	// side effect of being asked about a container that never scrolled.
	if sx := w.scrollXRead(); sx != nil {
		x = sx.GetOr(effectiveID, 0)
	}
	if sy := w.scrollYRead(); sy != nil {
		y = sy.GetOr(effectiveID, 0)
	}
	return x, y, nil
}
