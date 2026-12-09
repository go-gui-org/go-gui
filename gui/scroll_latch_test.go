package gui

import (
	"testing"
	"time"
)

// latchOffsets returns the inner and outer vertical offsets of the nested
// window from scroll_nested_test.go.
func latchOffsets(t *testing.T, w *Window) (inner, outer float32) {
	t.Helper()
	var err error
	if _, inner, err = w.TestScrollOffset(innerID); err != nil {
		t.Fatalf("TestScrollOffset(inner) = %v", err)
	}
	if _, outer, err = w.TestScrollOffset("outer"); err != nil {
		t.Fatalf("TestScrollOffset(outer) = %v", err)
	}
	return inner, outer
}

// scrollInnerToEnd scrolls the inner list with steps closer together than
// the latch gap, until one step no longer moves it. The latch is then held
// by the inner list with its offset at the end.
func scrollInnerToEnd(t *testing.T, w *Window) {
	t.Helper()
	for range 100 {
		before, _ := latchOffsets(t, w)
		w.TestStep(10 * time.Millisecond)
		wheelOver(t, w, innerID, 0, -20)
		if after, _ := latchOffsets(t, w); after == before {
			return
		}
	}
	t.Fatal("inner list never reached its end")
}

// A stream that keeps going after the inner list hits its end stays with
// the inner list: the outer container must not move.
func TestWheelLatchHoldsStreamAtEnd(t *testing.T) {
	w := newNestedScrollWindow(t)
	scrollInnerToEnd(t, w)
	_, outerBefore := latchOffsets(t, w)
	for range 5 {
		w.TestStep(10 * time.Millisecond)
		wheelOver(t, w, innerID, 0, -20)
	}
	if _, outer := latchOffsets(t, w); outer != outerBefore {
		t.Fatalf("outer offset %v -> %v mid-stream, want unchanged",
			outerBefore, outer)
	}
}

// A new gesture, after a pause, that starts at the end chains to the outer
// container.
func TestWheelLatchNewGestureChains(t *testing.T) {
	w := newNestedScrollWindow(t)
	scrollInnerToEnd(t, w)
	_, outerBefore := latchOffsets(t, w)
	w.TestStep(wheelLatchGap + 50*time.Millisecond)
	wheelOver(t, w, innerID, 0, -20)
	if _, outer := latchOffsets(t, w); outer >= outerBefore {
		t.Fatalf("outer offset %v -> %v after a pause, want it to scroll",
			outerBefore, outer)
	}
}

// The latch belongs to a container. When that container leaves the tree,
// the next event walks the tree again. The tree changes through a state
// flag read by one view function, so SetView (which also clears the latch)
// is not what this test exercises.
func TestWheelLatchDropsWhenContainerLeavesTree(t *testing.T) {
	w := newNestedScrollWindow(t)
	scrollInnerToEnd(t, w)
	if w.viewState.wheelLatch.id != innerID {
		t.Fatalf("latch = %q, want %q", w.viewState.wheelLatch.id, innerID)
	}
	// Remove the inner list from the live layout, with no SetView: the
	// latch ID now names nothing.
	outer, ok := findScrollLayout(w, "outer")
	if !ok {
		t.Fatal("outer column missing")
	}
	outer.Children = outer.Children[1:]
	if _, ok := findScrollLayout(w, innerID); ok {
		t.Fatal("inner list still in the tree")
	}
	if sc := w.wheelLatchTarget(); sc != nil {
		t.Fatal("latch still live after its container left the tree")
	}
	if w.viewState.wheelLatch.id != "" {
		t.Fatal("latch not cleared")
	}
}

// A latched container that becomes disabled loses the stream.
func TestWheelLatchDropsWhenContainerDisabled(t *testing.T) {
	w := newNestedScrollWindow(t)
	scrollInnerToEnd(t, w)
	sc, ok := findScrollLayout(w, innerID)
	if !ok {
		t.Fatal("inner list missing")
	}
	if w.viewState.wheelLatch.id != innerID {
		t.Fatalf("latch = %q, want %q", w.viewState.wheelLatch.id, innerID)
	}
	sc.Shape.Disabled = true
	if got := w.wheelLatchTarget(); got != nil {
		t.Fatal("latch still live for a disabled container")
	}
}

// Ctrl plus wheel is not a scroll: it ends the latch and is left for the
// handler under the pointer.
func TestWheelLatchIgnoresCtrlWheel(t *testing.T) {
	w := newNestedScrollWindow(t)
	scrollInnerToEnd(t, w)
	for _, m := range []Modifier{ModCtrl, ModAlt, ModSuper} {
		// A modifier event ends the latch, so take it again each round.
		held, _ := findScrollLayout(w, innerID)
		w.wheelLatchSet(held, held)
		e := &Event{Type: EventMouseScroll, ScrollY: -20, Modifiers: m}
		sc, _ := findScrollLayout(w, innerID)
		e.MouseX, e.MouseY = sc.Shape.X+5, sc.Shape.Y+5
		if w.wheelLatchHandle(&w.layout, e) || e.IsHandled {
			t.Fatalf("latch took a wheel event with modifier %v", m)
		}
		if w.viewState.wheelLatch.id != "" {
			t.Fatalf("latch not cleared by modifier %v", m)
		}
	}
}

// Discrete wheel path (scrollSmoothBy) latches the same way: the stream
// keeps the inner list, so the outer container does not move.
func TestWheelLatchDiscretePath(t *testing.T) {
	w := newNestedScrollWindow(t)
	ly, err := w.testTarget(innerID)
	if err != nil {
		t.Fatal(err)
	}
	x, y, err := testHitPoint(ly, innerID)
	if err != nil {
		t.Fatal(err)
	}
	send := func() {
		e := &Event{
			Type: EventMouseScroll, MouseX: x, MouseY: y,
			ScrollY: -20, ScrollPrecise: false,
		}
		w.EventFn(e)
		w.TestStep(10 * time.Millisecond)
	}
	// 100 clicks, 10 ms apart: one stream, far more than the inner list
	// can absorb.
	for range 100 {
		send()
	}
	if _, outer, err := w.TestScrollOffset("outer"); err != nil || outer != 0 {
		t.Fatalf("outer offset = %v (err %v), want 0 inside one stream",
			outer, err)
	}
}

// A Float scrollable consumes the wheel at its end, even for a new gesture:
// a popup must not move the page below it.
func TestWheelFloatScrollableContains(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	rows := func(n int) []View {
		out := make([]View, 0, n)
		for range n {
			out = append(out, Column(ContainerCfg{Sizing: FillFixed, Height: 20}))
		}
		return out
	}
	w.TestRender(func(_ *Window) View {
		return Column(ContainerCfg{
			ID:         "page",
			Scrollable: true,
			Sizing:     FixedFixed,
			Width:      300,
			Height:     200,
			Content: append([]View{
				Column(ContainerCfg{
					ID:          "popup",
					Scrollable:  true,
					Float:       true,
					FloatAnchor: FloatTopLeft,
					FloatTieOff: FloatTopLeft,
					Sizing:      FixedFixed,
					Width:       100,
					Height:      60,
					Content:     rows(10),
				}),
			}, rows(40)...),
		})
	})
	for range 30 {
		// A pause past the gap makes each event a new gesture, so the
		// latch has expired and only the popup's own containment holds.
		w.TestStep(wheelLatchGap + 50*time.Millisecond)
		wheelOver(t, w, "page:popup", 0, -20)
	}
	if _, page, err := w.TestScrollOffset("page"); err != nil || page != 0 {
		t.Fatalf("page offset = %v (err %v), want 0 under a popup", page, err)
	}
}

// Ctrl plus wheel over a Float scrollable is a zoom, not a scroll: the popup
// must not swallow it.
func TestWheelFloatScrollableLeavesCtrlWheel(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(_ *Window) View {
		rows := make([]View, 0, 10)
		for range 10 {
			rows = append(rows, Column(ContainerCfg{Sizing: FillFixed, Height: 20}))
		}
		return Column(ContainerCfg{
			ID: "page", Sizing: FixedFixed, Width: 300, Height: 200,
			Content: []View{Column(ContainerCfg{
				ID: "popup", Scrollable: true, Float: true,
				FloatAnchor: FloatTopLeft, FloatTieOff: FloatTopLeft,
				Sizing: FixedFixed, Width: 100, Height: 60, Content: rows,
			})},
		})
	})
	ly, err := w.testTarget("page:popup")
	if err != nil {
		t.Fatal(err)
	}
	x, y, err := testHitPoint(ly, "page:popup")
	if err != nil {
		t.Fatal(err)
	}
	e := &Event{
		Type: EventMouseScroll, MouseX: x, MouseY: y, ScrollY: -20,
		ScrollPrecise: true, Modifiers: ModCtrl,
	}
	w.EventFn(e)
	if e.IsHandled {
		t.Fatal("Ctrl+wheel over a floating scrollable was swallowed")
	}
}

// A Float card that holds a scroll list contains the wheel at the end of the
// list, though the card does not scroll itself.
func TestWheelFloatCardContainsNestedList(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(_ *Window) View {
		rows := make([]View, 0, 10)
		for range 10 {
			rows = append(rows, Column(ContainerCfg{Sizing: FillFixed, Height: 20}))
		}
		pageRows := make([]View, 0, 41)
		pageRows = append(pageRows, Column(ContainerCfg{
			ID: "card", Float: true, FloatAnchor: FloatTopLeft,
			FloatTieOff: FloatTopLeft, Sizing: FixedFixed,
			Width: 100, Height: 60,
			Content: []View{Column(ContainerCfg{
				ID: "list", Scrollable: true, Sizing: FixedFixed,
				Width: 100, Height: 60, Content: rows,
			})},
		}))
		for range 40 {
			pageRows = append(pageRows, Column(ContainerCfg{Sizing: FillFixed, Height: 20}))
		}
		return Column(ContainerCfg{
			ID: "page", Scrollable: true, Sizing: FixedFixed,
			Width: 300, Height: 200, Content: pageRows,
		})
	})
	for range 30 {
		w.TestStep(wheelLatchGap + 50*time.Millisecond)
		wheelOver(t, w, "page:card:list", 0, -20)
	}
	if _, page, err := w.TestScrollOffset("page"); err != nil || page != 0 {
		t.Fatalf("page offset = %v (err %v), want 0 under a Float card", page, err)
	}
}

// A zoomable shape with its own OnMouseScroll that slides under the pointer
// mid-stream ends the latch, so the handler sees the wheel.
func TestWheelLatchStepsAsideForOnMouseScroll(t *testing.T) {
	w := newNestedScrollWindow(t)
	scrollInnerToEnd(t, w)
	sc, _ := findScrollLayout(w, innerID)
	// Give a row under the pointer an OnMouseScroll.
	row := &sc.Children[len(sc.Children)-1]
	if row.Shape.events == nil {
		row.Shape.events = &eventHandlers{}
	}
	row.Shape.events.OnMouseScroll = func(EventCtx) {}
	e := &Event{
		Type: EventMouseScroll, ScrollY: -20, ScrollPrecise: true,
		MouseX: row.Shape.X + 2, MouseY: row.Shape.Y + 2,
	}
	if over, _ := latchPointerOver(&w.layout, e, innerID, 0); over {
		t.Fatal("latch held over a shape with its own OnMouseScroll")
	}
}

// A wall clock that steps back must not keep a latch alive.
func TestWheelLatchExpiresWhenClockStepsBack(t *testing.T) {
	w := newNestedScrollWindow(t)
	scrollInnerToEnd(t, w)
	w.viewState.wheelLatch.at += int64(time.Hour)
	if w.wheelLatchTarget() != nil {
		t.Fatal("latch live with a timestamp in the future")
	}
}

// wheelOver sends one precise wheel event at the centre of the shape id and
// returns it. It does not end the latch.
func wheelOver(t *testing.T, w *Window, id string, dx, dy float32) *Event {
	t.Helper()
	ly, err := w.testTarget(id)
	if err != nil {
		t.Fatal(err)
	}
	x, y, err := testHitPoint(ly, id)
	if err != nil {
		t.Fatal(err)
	}
	e := &Event{
		Type: EventMouseScroll, MouseX: x, MouseY: y,
		ScrollX: dx, ScrollY: dy, ScrollPrecise: true,
	}
	w.EventFn(e)
	w.settle()
	return e
}

// A pointer that leaves the latched container ends the latch: the shape now
// under it gets the wheel through the normal walk.
func TestWheelLatchDropsWhenPointerLeavesContainer(t *testing.T) {
	w := newNestedScrollWindow(t)
	scrollInnerToEnd(t, w)
	// The filler below the inner list is part of "outer" but not of
	// "outer:inner". Its centre is outside the latched container.
	outer, _ := findScrollLayout(w, "outer")
	inner, _ := findScrollLayout(w, innerID)
	e := &Event{
		Type: EventMouseScroll, ScrollY: -20, ScrollPrecise: true,
		MouseX: inner.Shape.X + 5,
		MouseY: inner.Shape.Y + inner.Shape.Height + 5,
	}
	if e.MouseY >= outer.Shape.Y+outer.Shape.Height {
		t.Fatal("test geometry: point left the outer container")
	}
	w.TestStep(10 * time.Millisecond)
	if w.wheelLatchHandle(&w.layout, e) {
		t.Fatal("latch took an event over another shape")
	}
	if w.viewState.wheelLatch.id != "" {
		t.Fatal("latch not cleared when the pointer left its container")
	}
}

// A Float shape that covers the latched container takes the wheel from it.
func TestWheelLatchDropsWhenPopupCoversContainer(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	rows := func(n int) []View {
		out := make([]View, 0, n)
		for range n {
			out = append(out, Column(ContainerCfg{Sizing: FillFixed, Height: 20}))
		}
		return out
	}
	w.TestRender(func(_ *Window) View {
		return Column(ContainerCfg{
			ID: "page", Sizing: FixedFixed, Width: 300, Height: 200,
			Content: []View{
				Column(ContainerCfg{
					ID: "list", Scrollable: true, Sizing: FixedFixed,
					Width: 200, Height: 100, Content: rows(20),
				}),
				Column(ContainerCfg{
					ID: "popup", Float: true, FloatAnchor: FloatTopLeft,
					FloatTieOff: FloatTopLeft, Sizing: FixedFixed,
					Width: 200, Height: 100, Content: rows(2),
				}),
			},
		})
	})
	// Latch the list directly; the popup sits on top of it.
	list, ok := findScrollLayout(w, "page:list")
	if !ok {
		t.Fatal("list missing")
	}
	w.wheelLatchSet(list, list)
	e := &Event{
		Type: EventMouseScroll, ScrollY: -20, ScrollPrecise: true,
		MouseX: list.Shape.X + 5, MouseY: list.Shape.Y + 5,
	}
	if w.wheelLatchHandle(&w.layout, e) {
		t.Fatal("latch kept the wheel under a covering popup")
	}
}

// SetView and a pointer leaving the window both end the latch.
func TestWheelLatchClearedBySetViewAndMouseLeave(t *testing.T) {
	w := newNestedScrollWindow(t)
	scrollInnerToEnd(t, w)
	w.EventFn(&Event{Type: EventMouseLeave})
	if w.viewState.wheelLatch.id != "" {
		t.Fatal("latch survived the pointer leaving the window")
	}
	scrollInnerToEnd(t, w)
	if w.viewState.wheelLatch.id == "" {
		t.Fatal("no latch to clear")
	}
	w.SetView(func(*Window) View { return Column(ContainerCfg{}) })
	if w.viewState.wheelLatch.id != "" {
		t.Fatal("latch survived SetView")
	}
}

// TestScroll starts a new gesture on each call: a latch left by a stream
// does not take its event.
func TestWheelLatchTestScrollStartsNewGesture(t *testing.T) {
	w := newNestedScrollWindow(t)
	scrollInnerToEnd(t, w)
	_, outerBefore := latchOffsets(t, w)
	// Inside the gap: a latched stream would hold the event at the inner
	// list's end. TestScroll must chain it.
	if err := w.TestScroll(innerID, 0, -20); err != nil {
		t.Fatalf("TestScroll = %v", err)
	}
	if _, outer := latchOffsets(t, w); outer >= outerBefore {
		t.Fatalf("outer %v -> %v: TestScroll shared the latch's stream",
			outerBefore, outer)
	}
}

// A wheel over a scroll-linked shape latches the link's target and keeps the
// stream at the target's end.
func TestWheelLatchScrollLinkedShape(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			ID: "page", Sizing: FillFill, Padding: PaddingNone,
			Content: []View{
				Column(ContainerCfg{
					ID: "band", Sizing: FillFixed, Height: 30, Clip: true,
					ScrollLinkX: "page:body", Padding: PaddingNone,
					SizeBorder: NoBorder,
				}),
				Column(ContainerCfg{
					ID: "body", Scrollable: true, ScrollMode: ScrollHorizontalOnly,
					Sizing: FixedFixed, Width: 200, Height: 60,
					Padding: PaddingNone, SizeBorder: NoBorder,
					Content: []View{
						Rectangle(RectangleCfg{Width: 900, Height: 20, Sizing: FixedFixed}),
					},
				}),
			},
		})
	})
	for range 100 {
		w.TestStep(10 * time.Millisecond)
		wheelOver(t, w, "page:band", -20, 0)
	}
	l := w.viewState.wheelLatch
	if l.id != "page:body" || l.hitID != "page:band" {
		t.Fatalf("latch = %+v, want body latched from band", l)
	}
	// At the end, the stream still belongs to the target.
	w.TestStep(10 * time.Millisecond)
	e := wheelOver(t, w, "page:band", -20, 0)
	if !e.IsHandled || w.viewState.wheelLatch.id != "page:body" {
		t.Fatal("stream left the linked target at its end")
	}
}

// A scroll-linked shape with no ID cannot be found again by the pointer
// test, so it takes no latch instead of one that clears on every event.
func TestWheelLatchNoLatchForIDLessLinkedShape(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			ID: "page", Sizing: FillFill, Padding: PaddingNone,
			Content: []View{
				Column(ContainerCfg{
					Sizing: FillFixed, Height: 30, Clip: true,
					ScrollLinkX: "page:body", Padding: PaddingNone,
					SizeBorder: NoBorder,
				}),
				Column(ContainerCfg{
					ID: "body", Scrollable: true, ScrollMode: ScrollHorizontalOnly,
					Sizing: FixedFixed, Width: 200, Height: 60,
					Padding: PaddingNone, SizeBorder: NoBorder,
					Content: []View{
						Rectangle(RectangleCfg{Width: 900, Height: 20, Sizing: FixedFixed}),
					},
				}),
			},
		})
	})
	body, ok := findScrollLayout(w, "page:body")
	if !ok {
		t.Fatal("body missing")
	}
	w.wheelLatchSet(body, &Layout{Shape: &Shape{}})
	if w.viewState.wheelLatch.id != "" {
		t.Fatal("latch taken for a hit shape with no ID")
	}
}

// A focused OnMouseScroll that consumes a Ctrl wheel must not leave a latch
// behind: the next plain wheel would be swallowed at the list's end.
func TestWheelLatchEndedByCtrlWheelAFocusedHandlerConsumes(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(_ *Window) View {
		rows := make([]View, 0, 20)
		for range 20 {
			rows = append(rows, Column(ContainerCfg{Sizing: FillFixed, Height: 20}))
		}
		return Column(ContainerCfg{
			ID: "page", Sizing: FixedFixed, Width: 300, Height: 300,
			Content: []View{
				Column(ContainerCfg{
					ID: "zoom", Focusable: true, Sizing: FixedFixed,
					Width: 50, Height: 20,
					OnMouseScroll: func(ctx EventCtx) { ctx.Consume() },
				}),
				Column(ContainerCfg{
					ID: "list", Scrollable: true, Sizing: FixedFixed,
					Width: 200, Height: 100, Content: rows,
				}),
			},
		})
	})
	w.SetFocus("page:zoom")
	w.TestRender(nil)
	list, ok := findScrollLayout(w, "page:list")
	if !ok {
		t.Fatal("list missing")
	}
	w.wheelLatchSet(list, list)
	e := &Event{
		Type: EventMouseScroll, ScrollY: -20, ScrollPrecise: true,
		Modifiers: ModCtrl,
		MouseX:    list.Shape.X + 5, MouseY: list.Shape.Y + 5,
	}
	w.EventFn(e)
	if w.viewState.wheelLatch.id != "" {
		t.Fatal("latch survived a Ctrl wheel taken by the focused handler")
	}
}

// A pointer that leaves the latched container and comes back inside the gap
// starts a new gesture, even with no wheel event in between.
func TestWheelLatchEndedByPointerMoveOutAndBack(t *testing.T) {
	w := newNestedScrollWindow(t)
	scrollInnerToEnd(t, w)
	inner, _ := findScrollLayout(w, innerID)
	move := func(x, y float32) {
		w.TestStep(5 * time.Millisecond)
		w.EventFn(&Event{Type: EventMouseMove, MouseX: x, MouseY: y})
	}
	inX, inY := inner.Shape.X+5, inner.Shape.Y+5
	move(inX+1, inY+1)
	if w.viewState.wheelLatch.id != innerID {
		t.Fatal("a move inside the container ended the latch")
	}
	move(inner.Shape.X+5, inner.Shape.Y+inner.Shape.Height+5)
	if w.viewState.wheelLatch.id != "" {
		t.Fatal("latch survived the pointer leaving the container")
	}
}

// A linked header that now follows another container ends the latch taken on
// the old one.
func TestWheelLatchEndedWhenScrollLinkRetargets(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	target := "page:a"
	body := func(id string) View {
		return Column(ContainerCfg{
			ID: id, Scrollable: true, ScrollMode: ScrollHorizontalOnly,
			Sizing: FixedFixed, Width: 200, Height: 40,
			Padding: PaddingNone, SizeBorder: NoBorder,
			Content: []View{
				Rectangle(RectangleCfg{Width: 900, Height: 20, Sizing: FixedFixed}),
			},
		})
	}
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			ID: "page", Sizing: FillFill, Padding: PaddingNone,
			Content: []View{
				Column(ContainerCfg{
					ID: "band", Sizing: FillFixed, Height: 30, Clip: true,
					ScrollLinkX: target, Padding: PaddingNone,
					SizeBorder: NoBorder,
				}),
				body("a"), body("b"),
			},
		})
	})
	for range 5 {
		w.TestStep(10 * time.Millisecond)
		wheelOver(t, w, "page:band", -20, 0)
	}
	if w.viewState.wheelLatch.id != "page:a" {
		t.Fatalf("latch = %+v, want page:a", w.viewState.wheelLatch)
	}
	target = "page:b"
	w.TestRender(nil)
	// TestRender(nil) keeps the view function, which reads the new target.
	if w.viewState.wheelLatch.id != "page:a" {
		t.Fatal("rebuild cleared the latch; test does not exercise the link check")
	}
	e := wheelOver(t, w, "page:band", -20, 0)
	_ = e
	if w.viewState.wheelLatch.id == "page:a" {
		t.Fatal("latch kept scrolling the old link target")
	}
}

// An OnScroll callback that calls SetView clears the latch; the wheel event
// that fired it must not take the latch back.
func TestWheelLatchStaysClearWhenOnScrollCallsSetView(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	var view func(*Window) View
	view = func(_ *Window) View {
		rows := make([]View, 0, 20)
		for range 20 {
			rows = append(rows, Column(ContainerCfg{Sizing: FillFixed, Height: 20}))
		}
		return Column(ContainerCfg{
			ID: "page", Sizing: FixedFixed, Width: 300, Height: 300,
			Content: []View{Column(ContainerCfg{
				ID: "list", Scrollable: true, Sizing: FixedFixed,
				Width: 200, Height: 100, Content: rows,
				OnScroll: func(ctx EventCtx) { ctx.Window.SetView(view) },
			})},
		})
	}
	w.TestRender(view)
	wheelOver(t, w, "page:list", 0, -20)
	if w.viewState.wheelLatch.id != "" {
		t.Fatalf("latch %+v restored after SetView in OnScroll",
			w.viewState.wheelLatch)
	}
}
