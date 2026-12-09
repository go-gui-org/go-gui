package gui

import "testing"

// paletteTestPress sends a left press at (x, y) through real dispatch and
// settles the frame.
func paletteTestPress(w *Window, x, y float32) {
	down := Event{Type: EventMouseDown, MouseButton: MouseLeft,
		MouseX: x, MouseY: y}
	w.EventFn(&down)
	w.settle()
}

// Issue #1440: the palette backdrop must cover the window, so a click
// outside the card closes it. Driven through real dispatch: the unit test
// that calls OnClick directly cannot see a backdrop that is too small.
func TestCommandPaletteOutsideClickCloses(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{State: &counterState{}})
	t.Cleanup(w.WindowCleanup)
	view := func(_ *Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill,
			Content: []View{
				CommandPalette(CommandPaletteCfg{
					ID:    "pal",
					Items: []CommandPaletteItem{{ID: "a", Label: "A"}},
				}),
			},
		})
	}
	click := func(x, y float32) { paletteTestPress(w, x, y) }
	w.TestRender(view)
	CommandPaletteShow("pal", w)
	w.TestRender(nil)
	if !CommandPaletteIsVisible("pal", w) {
		t.Fatal("palette should be visible")
	}
	ww, wh := w.WindowSize()

	// A click inside the card must not dismiss it.
	card, err := w.testTarget("pal")
	if err != nil {
		t.Fatal(err)
	}
	click(card.Shape.X+card.Shape.Width/2, card.Shape.Y+4)
	if !CommandPaletteIsVisible("pal", w) {
		t.Fatal("click on the card border closed the palette")
	}

	// Far from the card, in the window corner.
	click(float32(ww)-5, float32(wh)-5)
	if CommandPaletteIsVisible("pal", w) {
		t.Error("outside click did not close the palette")
	}
}

// A palette nested in an offset container: the backdrop must still sit at
// the window origin and cover the whole window (#1440 review).
func TestCommandPaletteBackdropNestedCoversWindow(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{State: &counterState{}})
	t.Cleanup(w.WindowCleanup)
	view := func(_ *Window) View {
		return Row(ContainerCfg{
			Sizing:  FillFill,
			Padding: PadAll(40),
			Content: []View{
				Column(ContainerCfg{Width: 120, Sizing: FixedFill}),
				Column(ContainerCfg{
					Sizing: FillFill,
					Content: []View{
						CommandPalette(CommandPaletteCfg{
							ID:    "pal",
							Items: []CommandPaletteItem{{ID: "a", Label: "A"}},
						}),
					},
				}),
			},
		})
	}
	w.TestRender(view)
	CommandPaletteShow("pal", w)
	w.TestRender(nil)
	ww, wh := w.WindowSize()
	var found *Layout
	var walk func(l *Layout)
	walk = func(l *Layout) {
		if l.Shape.Float && l.Shape.hasEvents() && l.Shape.events.OnClick != nil &&
			l.Shape.Width >= float32(ww)-1 {
			found = l
		}
		for i := range l.Children {
			walk(&l.Children[i])
		}
	}
	walk(&w.layout)
	if found == nil {
		t.Fatal("no window-sized backdrop found")
	}
	if found.Shape.X != 0 || found.Shape.Y != 0 ||
		found.Shape.Width != float32(ww) || found.Shape.Height != float32(wh) {
		t.Errorf("backdrop at (%v,%v) size %vx%v, want (0,0) %dx%d",
			found.Shape.X, found.Shape.Y, found.Shape.Width, found.Shape.Height, ww, wh)
	}
	// The card keeps its place at the host, not the window origin.
	card, err := w.testTarget("pal")
	if err != nil {
		t.Fatal(err)
	}
	if card.Shape.X <= 40 || card.Shape.Y < 40 {
		t.Errorf("card at (%v,%v), want it at its host past the padding",
			card.Shape.X, card.Shape.Y)
	}
	// Top-left strip the host's offset used to leave uncovered.
	for _, pt := range [][2]float32{{5, 5}, {float32(ww) - 5, float32(wh) - 5}} {
		CommandPaletteShow("pal", w)
		w.TestRender(nil)
		paletteTestPress(w, pt[0], pt[1])
		if CommandPaletteIsVisible("pal", w) {
			t.Errorf("click at %v did not close the palette", pt)
		}
	}
}

// An outside click is the dismissal: it runs OnDismiss and does not reach
// the widget the backdrop covers (#1440).
func TestCommandPaletteOutsideClickBlocksWidgetBelow(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{State: &counterState{}})
	t.Cleanup(w.WindowCleanup)
	pressed, dismissed := false, 0
	view := func(_ *Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill,
			Content: []View{
				Button(ButtonCfg{
					ID:      "under",
					Content: []View{Text(TextCfg{Text: "Under"})},
					OnClick: func(_ EventCtx) { pressed = true },
				}),
				CommandPalette(CommandPaletteCfg{
					ID:        "pal",
					Items:     []CommandPaletteItem{{ID: "a", Label: "A"}},
					OnDismiss: func(_ *Window) { dismissed++ },
				}),
			},
		})
	}
	w.TestRender(view)
	CommandPaletteShow("pal", w)
	w.TestRender(nil)
	under, err := w.testTarget("under")
	if err != nil {
		t.Fatal(err)
	}
	paletteTestPress(w, under.Shape.X+under.Shape.Width/2,
		under.Shape.Y+under.Shape.Height/2)
	if pressed {
		t.Error("click reached the button under the backdrop")
	}
	if dismissed != 1 || CommandPaletteIsVisible("pal", w) {
		t.Errorf("dismissed = %d, visible = %v; want 1, false",
			dismissed, CommandPaletteIsVisible("pal", w))
	}
}

// A render-only frame with a view transform re-places anchored floats from
// their host's box. The backdrop must stay at the window origin, or a click
// in the top-left strip stops closing the palette (#1440 review).
func TestCommandPaletteBackdropSurvivesRenderOnlyFrame(t *testing.T) {
	tr := Transform{}
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	t.Cleanup(w.WindowCleanup)
	view := func(_ *Window) View {
		return Row(ContainerCfg{
			Sizing:  FillFill,
			Padding: PadAll(40),
			Content: []View{
				Column(ContainerCfg{
					ID:          "xf",
					Width:       50,
					Sizing:      FixedFit,
					TransformFn: func() Transform { return tr },
				}),
				Column(ContainerCfg{
					Sizing: FillFill,
					Content: []View{
						CommandPalette(CommandPaletteCfg{
							ID:    "pal",
							Items: []CommandPaletteItem{{ID: "a", Label: "A"}},
						}),
					},
				}),
			},
		})
	}
	w.TestRender(view)
	CommandPaletteShow("pal", w)
	w.TestRender(nil)
	tr = Translate(5, 0)
	w.markRenderOnlyRefresh(refreshAnimation)
	w.updateRenderOnly()
	paletteTestPress(w, 5, 5)
	if CommandPaletteIsVisible("pal", w) {
		t.Error("top-left click did not close the palette after a render-only frame")
	}
}

// The backdrop covers the window, so a widget under it must not see hover
// while the palette is open.
func TestCommandPaletteBackdropBlocksHover(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{State: &counterState{}})
	t.Cleanup(w.WindowCleanup)
	hovered := false
	view := func(_ *Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill,
			Content: []View{
				Row(ContainerCfg{
					ID: "under", Width: 100, Height: 40, Sizing: FixedFixed,
					OnHover: func(_ EventCtx) { hovered = true },
				}),
				CommandPalette(CommandPaletteCfg{
					ID:    "pal",
					Items: []CommandPaletteItem{{ID: "a", Label: "A"}},
				}),
			},
		})
	}
	w.TestRender(view)
	CommandPaletteShow("pal", w)
	w.TestRender(nil)
	under, err := w.testTarget("under")
	if err != nil {
		t.Fatal(err)
	}
	mv := Event{Type: EventMouseMove,
		MouseX: under.Shape.X + under.Shape.Width/2,
		MouseY: under.Shape.Y + under.Shape.Height/2}
	w.EventFn(&mv)
	w.settle()
	if hovered {
		t.Error("button under the backdrop got hover")
	}
}
