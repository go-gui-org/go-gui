package gui

import (
	"testing"
	"time"
)

// Tests for ButtonCfg.HoldDuration: press and hold fills the
// button, OnClick fires once at the end, and every early exit drains the
// fill without firing.

const testHoldDuration = 300 * time.Millisecond

// holdTestWindow renders one hold button "b" and switches the window to
// the manual clock, so the tween runs on TestStep time.
func holdTestWindow(t *testing.T, cfg ButtonCfg) (*Window, *int) {
	t.Helper()
	clicks := 0
	cfg.OnClick = func(ctx EventCtx) { clicks++; ctx.Consume() }
	if cfg.HoldDuration == 0 {
		cfg.HoldDuration = testHoldDuration
	}
	w := renderLoadingButton(t, cfg)
	w.TestStep(0)
	return w, &clicks
}

// holdMouse sends a left-button event aimed at the button's center.
func holdMouse(t *testing.T, w *Window, typ EventType) {
	t.Helper()
	x, y, ok := shapeHitPoint(mustLayout(t, w, "b"))
	if !ok {
		t.Fatal("button has no hit point")
	}
	w.EventFn(&Event{Type: typ, MouseButton: MouseLeft, MouseX: x, MouseY: y})
	w.settle()
}

func TestButtonHoldFiresOnceAtFullDuration(t *testing.T) {
	w, clicks := holdTestWindow(t, ButtonCfg{})
	holdMouse(t, w, EventMouseDown)
	if *clicks != 0 {
		t.Fatalf("OnClick fired on the press: %d", *clicks)
	}
	if !w.mouseIsLocked() {
		t.Fatal("hold took no mouse lock")
	}
	stepFor(w, 9) // about half
	if *clicks != 0 {
		t.Fatalf("OnClick fired half way: %d", *clicks)
	}
	if p := w.viewState.hold.progress; p < 0.4 || p > 0.6 {
		t.Fatalf("progress half way = %v, want about 0.5", p)
	}
	stepFor(w, 11)
	if *clicks != 1 {
		t.Fatalf("OnClick fired %d times at full duration, want 1", *clicks)
	}
	if w.viewState.hold.id != "" {
		t.Fatal("hold state not cleared after completion")
	}
	if w.mouseIsLocked() {
		t.Fatal("mouse still locked after completion")
	}
	// The release after completion clicks nothing more.
	holdMouse(t, w, EventMouseUp)
	stepFor(w, 20)
	if *clicks != 1 {
		t.Fatalf("OnClick fired %d times in total, want 1", *clicks)
	}
}

func TestButtonHoldEarlyReleaseDrains(t *testing.T) {
	w, clicks := holdTestWindow(t, ButtonCfg{})
	holdMouse(t, w, EventMouseDown)
	stepFor(w, 9)
	holdMouse(t, w, EventMouseUp)
	if !w.viewState.hold.draining {
		t.Fatal("early release did not start the drain")
	}
	if w.mouseIsLocked() {
		t.Fatal("mouse still locked after release")
	}
	// Drain is 150 ms: 8 steps are not enough to be done, 10 are.
	stepFor(w, 3)
	if p := w.viewState.hold.progress; p <= 0 || p >= 0.5 {
		t.Fatalf("progress mid-drain = %v, want in (0, 0.5)", p)
	}
	stepFor(w, 10)
	if w.viewState.hold.id != "" {
		t.Fatal("hold state not cleared after the drain")
	}
	stepFor(w, 30)
	if *clicks != 0 {
		t.Fatalf("OnClick fired %d times after an early release", *clicks)
	}
}

func TestButtonHoldDragOffCancels(t *testing.T) {
	w, clicks := holdTestWindow(t, ButtonCfg{})
	holdMouse(t, w, EventMouseDown)
	stepFor(w, 5)
	w.EventFn(&Event{Type: EventMouseMove, MouseX: 5000, MouseY: 5000})
	w.settle()
	if !w.viewState.hold.draining {
		t.Fatal("moving off the button did not start the drain")
	}
	stepFor(w, 60)
	if *clicks != 0 {
		t.Fatalf("OnClick fired %d times after a drag off", *clicks)
	}
	if w.viewState.hold.id != "" {
		t.Fatal("hold state left after the drain")
	}
}

func TestButtonHoldMoveInsideKeepsFilling(t *testing.T) {
	w, clicks := holdTestWindow(t, ButtonCfg{})
	holdMouse(t, w, EventMouseDown)
	holdMouse(t, w, EventMouseMove)
	stepFor(w, 20)
	if *clicks != 1 {
		t.Fatalf("OnClick fired %d times, want 1", *clicks)
	}
}

func TestButtonHoldMouseCancelDrains(t *testing.T) {
	w, clicks := holdTestWindow(t, ButtonCfg{})
	holdMouse(t, w, EventMouseDown)
	stepFor(w, 5)
	w.MouseCancel()
	if !w.viewState.hold.draining {
		t.Fatal("MouseCancel did not start the drain")
	}
	if w.mouseIsLocked() {
		t.Fatal("mouse still locked after MouseCancel")
	}
	stepFor(w, 60)
	if *clicks != 0 {
		t.Fatalf("OnClick fired %d times after MouseCancel", *clicks)
	}
}

func TestButtonHoldSpaceFires(t *testing.T) {
	w, clicks := holdTestWindow(t, ButtonCfg{})
	if err := w.TestFocus("b"); err != nil {
		t.Fatal(err)
	}
	w.EventFn(&Event{Type: EventKeyDown, KeyCode: KeySpace})
	w.settle()
	if w.viewState.hold.id == "" || !w.viewState.hold.byKey {
		t.Fatal("Space down did not start a key hold")
	}
	// A key repeat must not restart the fill.
	stepFor(w, 9)
	before := w.viewState.hold.progress
	w.EventFn(&Event{Type: EventKeyDown, KeyCode: KeySpace, KeyRepeat: true})
	w.settle()
	if w.viewState.hold.progress < before {
		t.Fatal("a Space repeat restarted the fill")
	}
	stepFor(w, 11)
	if *clicks != 1 {
		t.Fatalf("OnClick fired %d times for a Space hold, want 1", *clicks)
	}
	w.EventFn(&Event{Type: EventKeyUp, KeyCode: KeySpace})
	w.settle()
	stepFor(w, 20)
	if *clicks != 1 {
		t.Fatalf("OnClick fired %d times in total, want 1", *clicks)
	}
}

func TestButtonHoldSpaceEarlyReleaseDrains(t *testing.T) {
	w, clicks := holdTestWindow(t, ButtonCfg{})
	if err := w.TestFocus("b"); err != nil {
		t.Fatal(err)
	}
	w.EventFn(&Event{Type: EventKeyDown, KeyCode: KeySpace})
	w.settle()
	stepFor(w, 5)
	w.EventFn(&Event{Type: EventKeyUp, KeyCode: KeySpace})
	w.settle()
	if !w.viewState.hold.draining {
		t.Fatal("Space up did not start the drain")
	}
	stepFor(w, 60)
	if *clicks != 0 {
		t.Fatalf("OnClick fired %d times after an early Space up", *clicks)
	}
}

func TestButtonHoldSpaceFocusLossCancels(t *testing.T) {
	w, clicks := holdTestWindow(t, ButtonCfg{})
	if err := w.TestFocus("b"); err != nil {
		t.Fatal(err)
	}
	w.EventFn(&Event{Type: EventKeyDown, KeyCode: KeySpace})
	w.settle()
	stepFor(w, 3)
	w.ClearFocus()
	stepFor(w, 60)
	if *clicks != 0 {
		t.Fatalf("OnClick fired %d times after focus loss", *clicks)
	}
	if w.viewState.hold.id != "" {
		t.Fatal("hold state left after focus loss")
	}
}

func TestButtonHoldEnterDoesNothing(t *testing.T) {
	w, clicks := holdTestWindow(t, ButtonCfg{})
	if err := w.TestKey("b", KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	stepFor(w, 40)
	if *clicks != 0 || w.viewState.hold.id != "" {
		t.Fatalf("Enter acted: clicks = %d, hold = %q",
			*clicks, w.viewState.hold.id)
	}
}

func TestButtonHoldNeverStartsWhenLoadingOrDisabled(t *testing.T) {
	for name, cfg := range map[string]ButtonCfg{
		"loading":  {Loading: true},
		"disabled": {Disabled: true},
	} {
		t.Run(name, func(t *testing.T) {
			w, clicks := holdTestWindow(t, cfg)
			holdMouse(t, w, EventMouseDown)
			stepFor(w, 40)
			if *clicks != 0 || w.viewState.hold.id != "" {
				t.Fatalf("hold ran: clicks = %d, hold = %q",
					*clicks, w.viewState.hold.id)
			}
		})
	}
}

// A button with no HoldDuration is the plain button: the click fires on
// the press, before any step.
func TestButtonHoldZeroIsPlainButton(t *testing.T) {
	clicks := 0
	w := renderLoadingButton(t, ButtonCfg{
		OnClick: func(ctx EventCtx) { clicks++; ctx.Consume() },
	})
	if err := w.TestClick("b"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("plain button clicks = %d, want 1", clicks)
	}
	if w.viewState.hold.id != "" {
		t.Fatal("plain button started a hold")
	}
}

// An assistive technology cannot hold, so its press fires at once.
func TestButtonHoldA11yPressFiresAtOnce(t *testing.T) {
	w, clicks := holdTestWindow(t, ButtonCfg{})
	ly := mustLayout(t, w, "b")
	ly.Shape.events.OnClick(EventCtx{
		ly, &Event{Type: EventMouseDown, a11yPress: true}, w})
	if *clicks != 1 || w.viewState.hold.id != "" {
		t.Fatalf("a11y press: clicks = %d, hold = %q",
			*clicks, w.viewState.hold.id)
	}
}

// The fill reaches the shape as a hard-edged left-to-right gradient.
func TestButtonHoldPaintsFill(t *testing.T) {
	w, _ := holdTestWindow(t, ButtonCfg{})
	holdMouse(t, w, EventMouseDown)
	stepFor(w, 9)
	g := mustShape(t, w, "b").fx.Gradient
	if g == nil || len(g.Stops) != 4 || g.Direction != GradientToRight {
		t.Fatalf("fill gradient = %+v", g)
	}
	p := g.Stops[1].Pos
	if p < 0.4 || p > 0.6 || g.Stops[2].Pos != p {
		t.Fatalf("edge at %v / %v, want a hard edge near 0.5",
			p, g.Stops[2].Pos)
	}
	if g.Stops[0].Color == g.Stops[2].Color {
		t.Fatal("fill and base colors are equal: nothing shows")
	}
}

// A hold removed from the tree while held fires nothing.
func TestButtonHoldGoneButtonFiresNothing(t *testing.T) {
	w, clicks := holdTestWindow(t, ButtonCfg{})
	holdMouse(t, w, EventMouseDown)
	stepFor(w, 3)
	w.TestRender(func(*Window) View { return Column(ContainerCfg{}) })
	stepFor(w, 30)
	if *clicks != 0 {
		t.Fatalf("OnClick fired %d times for a removed button", *clicks)
	}
}

// Painting a frame of the fill allocates nothing: the stops and the
// gradient are reused.
func TestButtonHoldPaintAllocsNothing(t *testing.T) {
	w, _ := holdTestWindow(t, ButtonCfg{})
	holdMouse(t, w, EventMouseDown)
	stepFor(w, 5)
	ly := mustLayout(t, w, "b")
	ctx := EventCtx{ly, nil, w}
	holdPaint(ctx) // fx exists after the first paint
	if got := testing.AllocsPerRun(100, func() { holdPaint(ctx) }); got != 0 {
		t.Fatalf("holdPaint allocs = %v, want 0", got)
	}
}

// The debug walk finds nothing on a hold button, idle or mid-hold: no
// duplicate ID and no handler that acted without Consume.
func TestButtonHoldHasNoDebugFindings(t *testing.T) {
	w, _ := holdTestWindow(t, ButtonCfg{})
	if got := w.TestFindings(DebugAll); len(got) != 0 {
		t.Fatalf("idle findings: %v", got)
	}
	holdMouse(t, w, EventMouseDown)
	stepFor(w, 5)
	if got := w.TestFindings(DebugAll); len(got) != 0 {
		t.Fatalf("mid-hold findings: %v", got)
	}
	if got := w.TestUnconsumedEvents(); len(got) != 0 {
		t.Fatalf("unconsumed: %v", got)
	}
}

// A Space hold ends when the window loses focus or on Escape: the key up
// goes elsewhere or is never sent, and the action must not fire.
func TestButtonHoldSpaceWindowBlurAndEscapeCancel(t *testing.T) {
	for name, ev := range map[string]Event{
		"unfocused": {Type: EventUnfocused},
		"escape":    {Type: EventKeyDown, KeyCode: KeyEscape},
	} {
		t.Run(name, func(t *testing.T) {
			w, clicks := holdTestWindow(t, ButtonCfg{})
			if err := w.TestFocus("b"); err != nil {
				t.Fatal(err)
			}
			w.EventFn(&Event{Type: EventKeyDown, KeyCode: KeySpace})
			w.settle()
			stepFor(w, 3)
			e := ev
			w.EventFn(&e)
			w.settle()
			stepFor(w, 60)
			if *clicks != 0 {
				t.Fatalf("OnClick fired %d times after %s", *clicks, name)
			}
		})
	}
}

// A button that turns Loading during the hold fires nothing, and a
// rebuilt OnClick is the one that runs.
func TestButtonHoldUsesCurrentButton(t *testing.T) {
	w, clicks := holdTestWindow(t, ButtonCfg{})
	holdMouse(t, w, EventMouseDown)
	stepFor(w, 3)
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{Sizing: FillFill, Content: []View{
			Button(ButtonCfg{ID: "b", Label: "Submit", Loading: true,
				HoldDuration: testHoldDuration,
				OnClick:      func(EventCtx) { *clicks++ }}),
		}})
	})
	stepFor(w, 30)
	if *clicks != 0 {
		t.Fatalf("OnClick fired %d times for a Loading button", *clicks)
	}

	w2, clicks2 := holdTestWindow(t, ButtonCfg{})
	holdMouse(t, w2, EventMouseDown)
	stepFor(w2, 3)
	fresh := 0
	w2.TestRender(func(*Window) View {
		return Column(ContainerCfg{Sizing: FillFill, Content: []View{
			Button(ButtonCfg{ID: "b", Label: "Submit",
				HoldDuration: testHoldDuration,
				OnClick:      func(EventCtx) { fresh++ }}),
		}})
	})
	stepFor(w2, 30)
	if *clicks2 != 0 || fresh != 1 {
		t.Fatalf("old = %d, new = %d; want 0 and 1", *clicks2, fresh)
	}
}

// A fill-done callback that waited in the command queue must not fire the
// action once the user released and pressed again: it belongs to the old
// hold.
func TestButtonHoldStaleFillDoneIgnored(t *testing.T) {
	w, clicks := holdTestWindow(t, ButtonCfg{})
	holdMouse(t, w, EventMouseDown)
	stepFor(w, 3)
	stale := w.animations[holdAnimID].(*TweenAnimation).OnDone
	holdMouse(t, w, EventMouseUp) // drain starts
	holdMouse(t, w, EventMouseDown)
	stepFor(w, 2)
	stale(w)
	if *clicks != 0 || w.viewState.hold.id == "" {
		t.Fatalf("stale fill-done acted: clicks = %d, hold = %q",
			*clicks, w.viewState.hold.id)
	}
	stepFor(w, 20)
	if *clicks != 1 {
		t.Fatalf("the new hold fired %d times, want 1", *clicks)
	}
}

// Escape also cancels a mouse hold.
func TestButtonHoldEscapeCancelsMouseHold(t *testing.T) {
	w, clicks := holdTestWindow(t, ButtonCfg{})
	holdMouse(t, w, EventMouseDown)
	stepFor(w, 3)
	w.EventFn(&Event{Type: EventKeyDown, KeyCode: KeyEscape})
	w.settle()
	if !w.viewState.hold.draining || w.mouseIsLocked() {
		t.Fatal("Escape did not end the mouse hold")
	}
	stepFor(w, 60)
	if *clicks != 0 {
		t.Fatalf("OnClick fired %d times after Escape", *clicks)
	}
}

// A Space hold whose button lost focus fires nothing, even when the fill
// completes before the amend pass could queue the release.
func TestButtonHoldSpaceCompletionNeedsFocus(t *testing.T) {
	w, clicks := holdTestWindow(t, ButtonCfg{})
	if err := w.TestFocus("b"); err != nil {
		t.Fatal(err)
	}
	w.EventFn(&Event{Type: EventKeyDown, KeyCode: KeySpace})
	w.settle()
	stepFor(w, 3)
	done := w.animations[holdAnimID].(*TweenAnimation).OnDone
	w.ClearFocus()
	done(w) // the completion runs before any frame saw the focus loss
	if *clicks != 0 {
		t.Fatalf("OnClick fired %d times without focus", *clicks)
	}
}

// An anonymous hold button that is not focusable still gets an ID, so
// its hold can run and fire.
func TestButtonHoldAnonymousFocusDisabledFires(t *testing.T) {
	clicks := 0
	w := loadingWindow(t)
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill, Padding: NoPadding, SizeBorder: NoBorder,
			Content: []View{Button(ButtonCfg{
				Label: "Go", FocusDisabled: true,
				HoldDuration: testHoldDuration,
				OnClick:      func(EventCtx) { clicks++ },
			})},
		})
	})
	w.TestStep(0)
	var btn *Layout
	var find func(l *Layout)
	find = func(l *Layout) {
		if l.Shape != nil && l.Shape.bc != nil {
			btn = l
		}
		for i := range l.Children {
			find(&l.Children[i])
		}
	}
	find(&w.layout)
	if btn == nil || btn.Shape.idKey() == "" {
		t.Fatal("anonymous hold button has no ID")
	}
	x, y, _ := shapeHitPoint(btn)
	w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft,
		MouseX: x, MouseY: y})
	w.settle()
	stepFor(w, 20)
	if clicks != 1 {
		t.Fatalf("OnClick fired %d times, want 1", clicks)
	}
}

// A button that turns Loading during a Space hold ends the hold: its
// key-up handler is gone, so nothing else would.
func TestButtonHoldLoadingMidHoldEnds(t *testing.T) {
	w, clicks := holdTestWindow(t, ButtonCfg{})
	if err := w.TestFocus("b"); err != nil {
		t.Fatal(err)
	}
	w.EventFn(&Event{Type: EventKeyDown, KeyCode: KeySpace})
	w.settle()
	stepFor(w, 3)
	build := func(loading bool) func(*Window) View {
		return func(*Window) View {
			return Column(ContainerCfg{Sizing: FillFill, Content: []View{
				Button(ButtonCfg{ID: "b", Label: "Submit", Loading: loading,
					HoldDuration: testHoldDuration,
					OnClick:      func(EventCtx) { *clicks++ }}),
			}})
		}
	}
	w.TestRender(build(true))
	stepFor(w, 5)
	// Ended: draining, or already cleared. Never still filling.
	if h := w.viewState.hold; h.id != "" && !h.draining {
		t.Fatal("Loading did not end the hold")
	}
	w.TestRender(build(false))
	stepFor(w, 40)
	if *clicks != 0 {
		t.Fatalf("OnClick fired %d times after Loading ended", *clicks)
	}
}

// Escape during a drain must not drop a mouse lock another widget took
// after the release.
func TestButtonHoldEscapeDuringDrainKeepsOtherLock(t *testing.T) {
	w, _ := holdTestWindow(t, ButtonCfg{})
	holdMouse(t, w, EventMouseDown)
	stepFor(w, 3)
	holdMouse(t, w, EventMouseUp) // drain starts, lock released
	cancelled := false
	w.MouseLock(MouseLockCfg{
		MouseMove: func(EventCtx) {},
		Cancel:    func(*Window) { cancelled = true },
	})
	w.EventFn(&Event{Type: EventKeyDown, KeyCode: KeyEscape})
	w.settle()
	if !w.mouseIsLocked() || cancelled {
		t.Fatal("Escape during the drain dropped another widget's lock")
	}
}

// Two anonymous, non-focusable hold buttons keep their generated IDs when
// the first turns Loading: the second must not take over the first's ID.
func TestButtonHoldAnonymousIDsStayWhenLoadingToggles(t *testing.T) {
	ids := func(loading bool) []string {
		w := loadingWindow(t)
		w.TestRender(func(*Window) View {
			mk := func(l bool) View {
				return Button(ButtonCfg{
					Label: "Go", FocusDisabled: true, Loading: l,
					HoldDuration: testHoldDuration,
					OnClick:      func(EventCtx) {},
				})
			}
			return Column(ContainerCfg{Sizing: FillFill, Content: []View{
				mk(loading), mk(false),
			}})
		})
		var out []string
		var walk func(l *Layout)
		walk = func(l *Layout) {
			if l.Shape != nil && l.Shape.bc != nil {
				out = append(out, l.Shape.idKey())
			}
			for i := range l.Children {
				walk(&l.Children[i])
			}
		}
		walk(&w.layout)
		return out
	}
	idle, busy := ids(false), ids(true)
	if len(idle) != 2 || len(busy) != 2 || idle[0] == "" ||
		idle[0] != busy[0] || idle[1] != busy[1] {
		t.Fatalf("ids changed with Loading: idle %v, busy %v", idle, busy)
	}
}
