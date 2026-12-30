package gui

// Tests for #1721: the default gap, custom card content and quick re-show.

import (
	"testing"
	"time"
)

// gapView is one 80×40 control with a tooltip, at pos inside a filling root.
func gapView(
	cfg WithTooltipCfg, h HorizontalAlign, v VerticalAlign, dir TextDirection,
) func(*Window) View {
	return func(w *Window) View {
		c := cfg
		c.ID = "tip"
		if c.Text == "" {
			c.Text = "hello"
		}
		c.Content = []View{Column(ContainerCfg{
			ID: "box", Sizing: FixedFixed, Width: 80, Height: 40,
			SizeBorder: NoBorder,
		})}
		return Column(ContainerCfg{
			Sizing: FillFill, Padding: PaddingNone, SizeBorder: NoBorder,
			HAlign: h, VAlign: v, TextDir: dir,
			Content: []View{WithTooltip(w, c)},
		})
	}
}

// openTip renders view with the tooltip "tip" open and returns the control's
// and the card's shapes.
func openTip(t *testing.T, view func(*Window) View) (box, card *Shape) {
	t.Helper()
	w := NewTestWindow(t, WindowCfg{Width: 600, Height: 400})
	t.Cleanup(w.WindowCleanup)
	w.viewState.tooltip.id = "tip"
	w.viewState.tooltip.popupID = ScopeID("tip", "popup")
	w.TestRender(view)
	return mustShape(t, w, "box"), mustShape(t, w, "tip:popup")
}

// tipSide is where the card is meant to sit, seen from the control.
type tipSide uint8

const (
	tipBelow tipSide = iota
	tipAbove
	tipRight
	tipLeft
	tipOver // centered on the control: the pair asks for an overlap
)

// sideGap is the free space between the control and a card on the given side.
// Negative means they overlap, or the card is on another side.
func sideGap(box, card *Shape, side tipSide) float32 {
	switch side {
	case tipAbove:
		return box.Y - (card.Y + card.Height)
	case tipRight:
		return card.X - (box.X + box.Width)
	case tipLeft:
		return box.X - (card.X + card.Width)
	default:
		return card.Y - (box.Y + box.Height)
	}
}

func TestWithTooltipDefaultGap(t *testing.T) {
	pair := func(a, tie FloatAttach) WithTooltipCfg {
		return WithTooltipCfg{Anchor: Some(a), TieOff: Some(tie)}
	}
	right := pair(FloatMiddleRight, FloatMiddleLeft)
	tests := []struct {
		name string
		cfg  WithTooltipCfg
		h    HorizontalAlign
		v    VerticalAlign
		dir  TextDirection
		side tipSide
	}{
		{"below", WithTooltipCfg{}, HAlignCenter, VAlignMiddle, TextDirLTR, tipBelow},
		{"above", pair(FloatTopCenter, FloatBottomCenter),
			HAlignCenter, VAlignMiddle, TextDirLTR, tipAbove},
		{"right", right, HAlignCenter, VAlignMiddle, TextDirLTR, tipRight},
		{"left", pair(FloatMiddleLeft, FloatMiddleRight),
			HAlignCenter, VAlignMiddle, TextDirLTR, tipLeft},
		{"flipped at the bottom edge", WithTooltipCfg{},
			HAlignCenter, VAlignBottom, TextDirLTR, tipAbove},
		{"mirrored in RTL", right, HAlignCenter, VAlignMiddle, TextDirRTL, tipLeft},
		// Two centers ask for an overlap, so no gap is added.
		{"overlap pair", pair(FloatMiddleCenter, FloatMiddleCenter),
			HAlignCenter, VAlignMiddle, TextDirLTR, tipOver},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			box, card := openTip(t, gapView(tc.cfg, tc.h, tc.v, tc.dir))
			if tc.side == tipOver {
				// Any added gap would move the card off center.
				dx := card.X + card.Width/2 - (box.X + box.Width/2)
				dy := card.Y + card.Height/2 - (box.Y + box.Height/2)
				if !f32AreClose(dx, 0) || !f32AreClose(dy, 0) {
					t.Fatalf("card center off by %v,%v, want 0,0", dx, dy)
				}
				return
			}
			if got := sideGap(box, card, tc.side); !f32AreClose(got, 4) {
				t.Fatalf("gap = %v, want 4 (box %v,%v card %v,%v)",
					got, box.X, box.Y, card.X, card.Y)
			}
		})
	}
}

func TestWithTooltipExplicitOffsets(t *testing.T) {
	tests := []struct {
		name   string
		off    Opt[float32]
		wantDY float32
	}{
		{"old position", SomeF(-3), -3},
		{"zero", SomeF(0), 0},
		{"wider", SomeF(12), 12},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			box, card := openTip(t, gapView(
				WithTooltipCfg{OffsetY: tc.off},
				HAlignCenter, VAlignMiddle, TextDirLTR))
			if got := card.Y - (box.Y + box.Height); !f32AreClose(got, tc.wantDY) {
				t.Fatalf("gap = %v, want %v", got, tc.wantDY)
			}
		})
	}
}

func TestTooltipDefaultOffsets(t *testing.T) {
	ly := generateViewLayout(Tooltip(TooltipCfg{ID: "t"}), &Window{})
	if ly.Shape.FloatOffsetX != 0 || ly.Shape.FloatOffsetY != 4 {
		t.Fatalf("offsets = %v,%v, want 0,4",
			ly.Shape.FloatOffsetX, ly.Shape.FloatOffsetY)
	}
}

func TestWithTooltipCard(t *testing.T) {
	calls := 0
	view := gapView(WithTooltipCfg{Card: func(*Window) []View {
		calls++
		return []View{Column(ContainerCfg{
			ID: "custom", Sizing: FixedFixed, Width: 30, Height: 30,
		})}
	}}, HAlignCenter, VAlignMiddle, TextDirLTR)

	w := NewTestWindow(t, WindowCfg{Width: 600, Height: 400})
	t.Cleanup(w.WindowCleanup)
	w.TestRender(view)
	if calls != 0 {
		t.Fatalf("Card called %d times while closed", calls)
	}

	w.viewState.tooltip.id = "tip"
	w.viewState.tooltip.popupID = ScopeID("tip", "popup")
	w.TestRender(nil)
	if calls == 0 {
		t.Fatal("Card not called while open")
	}
	popup, ok := w.layout.FindByID("tip:popup")
	if !ok {
		t.Fatal("no card")
	}
	if len(popup.Children) != 1 || popup.Children[0].Shape.Width != 30 {
		t.Fatal("card does not hold the Card views alone")
	}
	// Text stays the accessible description of the wrapper.
	box, _ := w.layout.FindByID("box")
	if got := box.Parent.Shape.a11Y; got == nil || got.Description != "hello" {
		t.Fatalf("accessible description = %+v, want hello", got)
	}
}

// tipRowView is three 60×40 controls in a row with 20 px between them. Their
// tooltips are keyed "a", "b" and "c"; "c" has a long delay of its own.
func tipRowView(w *Window) View {
	tip := func(id string, delay time.Duration) View {
		return WithTooltip(w, WithTooltipCfg{
			ID: id, Text: id, Delay: delay,
			Content: []View{Column(ContainerCfg{
				ID: "box-" + id, Sizing: FixedFixed, Width: 60, Height: 40,
				SizeBorder: NoBorder,
			})},
		})
	}
	return Row(ContainerCfg{
		Sizing: FillFill, Padding: PaddingNone, SizeBorder: NoBorder,
		Spacing: SpacingPx(20),
		Content: []View{tip("a", 0), tip("b", 0), tip("c", 5*time.Second)},
	})
}

// onTip moves the pointer to the middle of a control, and runs one frame.
func onTip(t *testing.T, w *Window, id string) {
	t.Helper()
	x, y := xfCenter(mustShape(t, w, "box-"+id))
	w.EventFn(&Event{Type: EventMouseMove, MouseX: x, MouseY: y})
	w.TestStep(0)
}

// offTips moves the pointer away from all controls.
func offTips(w *Window) {
	w.EventFn(&Event{Type: EventMouseMove, MouseX: 390, MouseY: 290})
	w.TestStep(0)
}

// wantCard checks that the card of id is in the layout.
func wantCard(t *testing.T, w *Window, id string) {
	t.Helper()
	if _, ok := w.layout.FindByID(ScopeID(id, "popup")); !ok {
		t.Fatalf("card %q not in the layout", id)
	}
}

// openRow returns a manual-clock row window with the card of "a" open.
func openRow(t *testing.T) *Window {
	t.Helper()
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	t.Cleanup(w.WindowCleanup)
	w.TestStep(0)
	w.TestRender(tipRowView)
	onTip(t, w, "a")
	stepFor(w, int(defaultTooltipStyle.Delay/stepFrame)+3)
	wantCard(t, w, "a")
	return w
}

func TestWithTooltipReshowDirect(t *testing.T) {
	w := openRow(t)
	onTip(t, w, "b")
	wantCard(t, w, "b")
}

func TestWithTooltipReshowAcrossSpace(t *testing.T) {
	w := openRow(t)
	offTips(w)
	stepFor(w, int(200*time.Millisecond/stepFrame))
	// "c" asks for 5 s; the re-show skips that too.
	onTip(t, w, "c")
	wantCard(t, w, "c")
}

func TestWithTooltipReshowExpires(t *testing.T) {
	w := openRow(t)
	offTips(w)
	stepFor(w, int(400*time.Millisecond/stepFrame))
	onTip(t, w, "b")
	if got := w.viewState.tooltip.id; got != "" {
		t.Fatalf("card %q open at once, want the full delay", got)
	}
}

// The delay of "a" can end in the same frame that the pointer is already on
// "b". The card of "a" was never drawn, so "b" waits its full delay.
func TestWithTooltipNoReshowFromLateTimer(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	t.Cleanup(w.WindowCleanup)
	w.TestStep(0)
	w.TestRender(tipRowView)
	onTip(t, w, "a")
	stepFor(w, int(defaultTooltipStyle.Delay/stepFrame)-1)
	if got := w.viewState.tooltip.id; got != "" {
		t.Fatalf("setup: card %q open before the delay", got)
	}
	x, y := xfCenter(mustShape(t, w, "box-b"))
	w.EventFn(&Event{Type: EventMouseMove, MouseX: x, MouseY: y})
	// One long frame: the timer of "a" is due before this layout.
	w.TestStep(3 * stepFrame)
	if got := w.viewState.tooltip.id; got != "" {
		t.Fatalf("card %q open at once, want the full delay", got)
	}
}

// The timer is armed once, with the delay seen at hover start. A longer delay
// in a later frame must not leave the card shut under a still pointer.
func TestWithTooltipDelayChangedDuringHover(t *testing.T) {
	delay := 200 * time.Millisecond
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	t.Cleanup(w.WindowCleanup)
	w.TestStep(0)
	w.TestRender(func(w *Window) View {
		return WithTooltip(w, WithTooltipCfg{
			ID: "a", Text: "a", Delay: delay,
			Content: []View{Column(ContainerCfg{
				ID: "box-a", Sizing: FixedFixed, Width: 60, Height: 40,
			})},
		})
	})
	onTip(t, w, "a")
	delay = 5 * time.Second
	w.InvalidateLayout()
	stepFor(w, int(200*time.Millisecond/stepFrame)+3)
	wantCard(t, w, "a")
}

// Hover alone does not count: the card of "a" never opened.
func TestWithTooltipNoReshowFromHover(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	t.Cleanup(w.WindowCleanup)
	w.TestStep(0)
	w.TestRender(tipRowView)
	onTip(t, w, "a")
	onTip(t, w, "b")
	if got := w.viewState.tooltip.id; got != "" {
		t.Fatalf("card %q open at once, want the full delay", got)
	}
}

// With neither ID nor Text, each wrapper keys its hover and its card on its
// own generated leaf. TestAutoIDEveryWidgetTwiceHasNoDuplicates renders closed
// tooltips, which put no ID in the tree, so the open cards are checked here.
func TestWithTooltipAutoID(t *testing.T) {
	// card builds an ID-less, Text-less wrapper around the control "box-<name>".
	// Its card is the shape "card-<name>".
	card := func(w *Window, name string) View {
		return WithTooltip(w, WithTooltipCfg{
			Card: func(*Window) []View {
				return []View{Column(ContainerCfg{ID: "card-" + name})}
			},
			Content: []View{Column(ContainerCfg{
				ID: "box-" + name, Sizing: FixedFixed, Width: 60, Height: 40,
				SizeBorder: NoBorder,
			})},
		})
	}
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	t.Cleanup(w.WindowCleanup)
	w.TestStep(0)
	w.TestRender(func(w *Window) View {
		return Row(ContainerCfg{
			Sizing: FillFill, Padding: PaddingNone, SizeBorder: NoBorder,
			Spacing: SpacingPx(20),
			Content: []View{card(w, "a"), card(w, "b")},
		})
	})

	keys := map[string]string{}
	for _, name := range []string{"a", "b"} {
		offTips(w)
		// Past the re-show time, so each hover is a fresh one.
		stepFor(w, int(2*tooltipReshow/stepFrame))
		onTip(t, w, name)
		keys[name] = w.viewState.tooltip.hoverID
		if keys[name] == "" {
			t.Fatalf("%s: no hover key", name)
		}
		stepFor(w, int(defaultTooltipStyle.Delay/stepFrame)+3)
		for _, other := range []string{"a", "b"} {
			// The card sits in the popup's scope.
			id := ScopeID(keys[name], "popup", "card-"+other)
			if _, ok := w.layout.FindByID(id); ok != (other == name) {
				t.Fatalf("hover %s: card %s shown = %v", name, other, ok)
			}
		}
		if dups := w.TestDuplicateIDs(); len(dups) != 0 {
			t.Fatalf("%s open: duplicate IDs %v", name, dups)
		}
	}
	if keys["a"] == keys["b"] {
		t.Fatalf("both wrappers took the key %q", keys["a"])
	}
}
