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
