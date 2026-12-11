package gui

import "testing"

func sideButton(id string) View {
	return Button(ButtonCfg{ID: id, Content: []View{Text(TextCfg{Text: "+"})}})
}

// Leading and Trailing sit at the two ends of the bar. Their IDs are not
// scoped by the bar, and they stay in the window in every overflow mode,
// also when the tabs do not fit.
func TestTabBarSidesStayVisible(t *testing.T) {
	for _, variant := range []TabVariant{TabUnderline, TabLifted, TabBoxed} {
		for _, mode := range []TabOverflow{TabScroll, TabMenu, TabShrink} {
			w := tabBarWindow(&TabBarCfg{
				ID: "bar", Items: manyTabs(), Variant: variant, Overflow: mode,
				Leading:  []View{sideButton("first")},
				Trailing: []View{nil, sideButton("add"), sideButton("more")},
			})
			first := mustShape(t, w, "first")
			bar := mustShape(t, w, "bar")
			more := mustShape(t, w, "more")
			add := mustShape(t, w, "add")
			if first.X+first.Width > bar.X+f32Tolerance {
				t.Errorf("variant %d mode %d: leading ends at %v, strip starts at %v",
					variant, mode, first.X+first.Width, bar.X)
			}
			if bar.X+bar.Width > add.X+f32Tolerance {
				t.Errorf("variant %d mode %d: strip ends at %v, trailing starts at %v",
					variant, mode, bar.X+bar.Width, add.X)
			}
			if add.X+add.Width > more.X+f32Tolerance ||
				more.X+more.Width > 400+f32Tolerance {
				t.Errorf("variant %d mode %d: trailing ends at %v",
					variant, mode, more.X+more.Width)
			}
			if _, ok := w.layout.FindByID(tabButtonID("bar", "a")); !ok {
				t.Errorf("variant %d mode %d: tab IDs changed", variant, mode)
			}
			if found := w.TestFindings(DebugAll); len(found) != 0 {
				t.Errorf("variant %d mode %d: %v", variant, mode, found)
			}
		}
	}
}

// The strip keeps its keys and focus with sides, a disabled bar disables
// them, and an invisible bar hides them.
func TestTabBarSidesState(t *testing.T) {
	got := ""
	cfg := &TabBarCfg{
		ID: "bar", Items: tabBarTestItems(),
		Trailing: []View{sideButton("add")},
		OnSelect: func(id string, _ EventCtx) { got = id },
	}
	w := tabBarWindow(cfg)
	if err := w.TestKey("bar", KeyRight, ModNone); err != nil {
		t.Fatal(err)
	}
	if got != "c" {
		t.Errorf("arrow selected %q, want c", got)
	}
	cfg.Disabled = true
	w = tabBarWindow(cfg)
	if !mustShape(t, w, "add").Disabled {
		t.Error("a disabled bar should disable its sides")
	}
	cfg.Disabled, cfg.Invisible = false, true
	w = tabBarWindow(cfg)
	if _, ok := w.layout.FindByID("add"); ok {
		if mustShape(t, w, "add").Width > 0 {
			t.Error("an invisible bar should hide its sides")
		}
	}
}

// The focus ring goes around the whole bar, once.
func TestTabBarSidesFocusRing(t *testing.T) {
	w := tabBarWindow(&TabBarCfg{
		ID: "bar", Items: manyTabs(), Trailing: []View{sideButton("add")},
	})
	w.SetFocus("bar")
	w.TestRender(nil)
	bar := mustShape(t, w, "bar")
	if bar.fx != nil && bar.fx.Shadow != nil {
		t.Error("the strip has its own ring")
	}
	frame, _ := w.layout.FindByID("bar")
	if s := frame.Parent.Shape; s.fx == nil || s.fx.Shadow == nil {
		t.Error("the frame has no ring")
	}

	// Without focus the frame paints no ring.
	w = tabBarWindow(&TabBarCfg{
		ID: "bar", Items: manyTabs(), Trailing: []View{sideButton("add")},
	})
	w.TestRender(nil)
	frame, _ = w.layout.FindByID("bar")
	if s := frame.Parent.Shape; s.fx != nil && s.fx.Shadow != nil {
		t.Error("an unfocused bar should paint no ring")
	}
}

// sideBox is a side child of the given sizing, with a size to keep.
func sideBox(id string, s Sizing) View {
	return Column(ContainerCfg{
		ID: id, Sizing: s, Width: 30, Height: 20, MinWidth: 30, MinHeight: 20,
		Padding: NoPadding, SizeBorder: NoBorder,
	})
}

// Every kind of side child is measured. Empty and nil sides take no room, and
// the tabs keep the rest of the bar. Each side ends on the baseline.
func TestTabBarSidesChildKinds(t *testing.T) {
	for _, tc := range []struct {
		name string
		s    Sizing
	}{
		{"fit", FitFit}, {"fixed", FixedFixed}, {"fill", FillFill},
		{"fill-width", FillFit}, {"fill-height", FitFill},
	} {
		w := tabBarWindow(&TabBarCfg{
			ID: "bar", Items: manyTabs(), Overflow: TabMenu,
			Leading:  []View{nil, sideBox("lead", tc.s)},
			Trailing: []View{},
		})
		lead := mustShape(t, w, "lead")
		if lead.Width < 30-f32Tolerance || lead.Height < 20-f32Tolerance {
			t.Errorf("%s: side is %vx%v, want at least 30x20",
				tc.name, lead.Width, lead.Height)
		}
		bar := mustShape(t, w, "bar")
		if bar.Width <= 0 || bar.X < lead.X+lead.Width-f32Tolerance {
			t.Errorf("%s: strip at %v wide %v, side ends at %v",
				tc.name, bar.X, bar.Width, lead.X+lead.Width)
		}
		frame, _ := w.layout.FindByID("bar")
		fr := frame.Parent
		if len(fr.Children) != 2 {
			t.Errorf("%s: frame has %d children, want the side and the strip",
				tc.name, len(fr.Children))
		}
		side := fr.Children[0].Shape
		if d := (side.Y + side.Height) - (bar.Y + bar.Height); d*d > 0.01 {
			t.Errorf("%s: side bottom is %v off the strip bottom", tc.name, d)
		}
	}
}

// Sides that are all empty or nil build no frame: the bar is as before.
func TestTabBarSidesEmpty(t *testing.T) {
	w := tabBarWindow(&TabBarCfg{
		ID: "bar", Items: manyTabs(), Leading: []View{}, Trailing: nil,
	})
	// Without a frame the strip is a child of the root column.
	bar, _ := w.layout.FindByID("bar")
	if bar.Parent == nil || bar.Parent.Parent != nil {
		t.Errorf("empty sides built a frame")
	}
	w = tabBarWindow(&TabBarCfg{
		ID: "bar", Items: manyTabs(), Trailing: []View{nil},
	})
	if mustShape(t, w, "bar").Width <= 0 {
		t.Error("a nil side took the strip's room")
	}
}

// A TabBar in a side of a TabBar is a bar of its own, with its own IDs.
func TestTabBarSidesNested(t *testing.T) {
	w := tabBarWindow(&TabBarCfg{
		ID: "bar", Items: manyTabs()[:2], Selected: "a",
		Trailing: []View{TabBar(TabBarCfg{
			ID: "inner", Items: manyTabs()[:2], Selected: "b",
			Leading: []View{sideButton("deep")},
		})},
	})
	inner := mustShape(t, w, "inner")
	outer := mustShape(t, w, "bar")
	if inner.Width <= 0 || inner.X < outer.X+outer.Width-f32Tolerance {
		t.Errorf("inner bar at %v wide %v, outer ends at %v",
			inner.X, inner.Width, outer.X+outer.Width)
	}
	_ = mustShape(t, w, "deep")
	_ = mustShape(t, w, tabButtonID("inner", "b"))
	if found := w.TestDuplicateIDs(); len(found) != 0 {
		t.Errorf("duplicate IDs: %v", found)
	}
}
