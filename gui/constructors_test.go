package gui

import "testing"

// These tests cover the thin convenience constructors (issue #325).
// Each asserts that the helper forwards exactly the caller's arguments
// to the Cfg form — no new behavior, no surprise defaults beyond the
// documented padding.

func TestTextButtonStructure(t *testing.T) {
	w := newTestWindow()
	v := TextButton("Click Me", noop)
	layout := generateViewLayout(v, w)

	if len(layout.Children) != 1 {
		t.Fatalf("got %d children, want 1", len(layout.Children))
	}
	if got := layout.Children[0].Shape.TC.Text; got != "Click Me" {
		t.Fatalf("button label = %q, want %q", got, "Click Me")
	}
	// The theme's button inset, not a literal (issue #850), so a
	// TextButton shares a row height with an Input.
	if got := layout.Shape.Padding; got != defaultButtonStyle.Padding {
		t.Fatalf("padding = %v, want the theme inset %v",
			got, defaultButtonStyle.Padding)
	}
}

func TestTextButtonClickFires(t *testing.T) {
	type state struct{ clicks int }
	w := NewTestWindow(t, WindowCfg{State: &state{}})
	w.TestRender(func(w *Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill,
			Content: []View{
				TextButton("Click Me", func(ctx EventCtx) {
					State[state](ctx.Window).clicks++
				}),
			},
		})
	})

	ids := w.ResolveID("~button0")
	if len(ids) != 1 {
		t.Fatalf("ResolveID(~button0) = %q, want one ID", ids)
	}
	if err := w.TestClick(ids[0]); err != nil {
		t.Fatalf("TestClick: %v", err)
	}
	if got := State[state](w).clicks; got != 1 {
		t.Fatalf("clicks = %d, want 1", got)
	}
}

func TestLabelZeroStyleDefaults(t *testing.T) {
	w := newTestWindow()
	layout := generateViewLayout(Label("hi", TextStyle{}), w)
	if layout.Shape.TC.Text != "hi" {
		t.Fatalf("text = %q, want %q", layout.Shape.TC.Text, "hi")
	}
	ts := *layout.Shape.TC.TextStyle
	if ts.Color != DefaultTextStyle.Color ||
		ts.Size != DefaultTextStyle.Size ||
		ts.Family != DefaultTextStyle.Family {
		t.Fatalf("style = %v, want DefaultTextStyle", ts)
	}
	// The zero-style fallback is exactly what the defaulted-color
	// marker exists for (visual-refresh §6): a filled button variant
	// may recolor this label.
	if !ts.defaultedColor {
		t.Error("zero-style Label must carry the defaulted-color marker")
	}
}

func TestLabelKeepsExplicitStyle(t *testing.T) {
	w := newTestWindow()
	style := TextStyle{Size: 24}
	layout := generateViewLayout(Label("hi", style), w)
	if got := *layout.Shape.TC.TextStyle; got.Size != 24 {
		t.Fatalf("style size = %v, want 24", got.Size)
	}
}

func TestLabeledCheckboxForwards(t *testing.T) {
	w := newTestWindow()

	sel := generateViewLayout(LabeledCheckbox("t1", "Accept", true, noop), w)
	if sel.Shape.A11YRole != AccessRoleCheckbox {
		t.Fatalf("role = %v, want checkbox", sel.Shape.A11YRole)
	}
	if sel.Shape.A11YState != AccessStateChecked {
		t.Fatalf("state = %v, want checked", sel.Shape.A11YState)
	}
	if len(sel.Children) != 2 {
		t.Fatalf("got %d children, want 2 (box + label)", len(sel.Children))
	}
	// The label sits inside the shared trailingLabel wrapper, which
	// carries the gap between control and name (issue #335).
	if got := sel.Children[1].Children[0].Shape.TC.Text; got != "Accept" {
		t.Fatalf("label = %q, want %q", got, "Accept")
	}

	unsel := generateViewLayout(LabeledCheckbox("t2", "Accept", false, noop), w)
	if unsel.Shape.A11YState != AccessStateNone {
		t.Fatalf("state = %v, want none", unsel.Shape.A11YState)
	}
}

func TestLabeledCheckboxClickFires(t *testing.T) {
	type state struct{ hits int }
	w := NewTestWindow(t, WindowCfg{State: &state{}})
	w.TestRender(func(w *Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill,
			Content: []View{
				LabeledCheckbox("t1", "Accept", false, func(ctx EventCtx) {
					State[state](ctx.Window).hits++
				}),
			},
		})
	})

	if err := w.TestClick("t1"); err != nil {
		t.Fatalf("TestClick: %v", err)
	}
	if got := State[state](w).hits; got != 1 {
		t.Fatalf("hits = %d, want 1", got)
	}
}

func TestLabeledSwitchForwards(t *testing.T) {
	w := newTestWindow()

	sel := generateViewLayout(LabeledSwitch("s1", "Auto", true, noop), w)
	if sel.Shape.A11YRole != AccessRoleSwitchToggle {
		t.Fatalf("role = %v, want switch-toggle", sel.Shape.A11YRole)
	}
	if sel.Shape.A11YState != AccessStateChecked {
		t.Fatalf("state = %v, want checked", sel.Shape.A11YState)
	}
	if len(sel.Children) != 2 {
		t.Fatalf("got %d children, want 2 (pill + label)", len(sel.Children))
	}
	if got := sel.Children[1].Children[0].Shape.TC.Text; got != "Auto" {
		t.Fatalf("label = %q, want %q", got, "Auto")
	}

	unsel := generateViewLayout(LabeledSwitch("s2", "Auto", false, noop), w)
	if unsel.Shape.A11YState != AccessStateNone {
		t.Fatalf("state = %v, want none", unsel.Shape.A11YState)
	}
}

func TestLabeledSwitchClickFires(t *testing.T) {
	type state struct{ hits int }
	w := NewTestWindow(t, WindowCfg{State: &state{}})
	w.TestRender(func(w *Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill,
			Content: []View{
				LabeledSwitch("s1", "Auto", true, func(ctx EventCtx) {
					State[state](ctx.Window).hits++
				}),
			},
		})
	})

	if err := w.TestClick("s1"); err != nil {
		t.Fatalf("TestClick: %v", err)
	}
	if got := State[state](w).hits; got != 1 {
		t.Fatalf("hits = %d, want 1", got)
	}
}

func TestSimpleWindowForwards(t *testing.T) {
	type appState struct{ n int }

	var installed func(*Window) View
	w := SimpleWindow("T", 400, 300, &appState{n: 7}, func(w *Window) {
		installed = func(w *Window) View { return Label("root", TextStyle{}) }
		w.SetView(installed)
	})

	if w.Config.Title != "T" || w.Config.Width != 400 || w.Config.Height != 300 {
		t.Fatalf("config = %+v, want Title=T 400x300", w.Config)
	}
	if got := State[appState](w).n; got != 7 {
		t.Fatalf("state = %d, want 7", got)
	}
	if w.Config.OnInit == nil {
		t.Fatal("OnInit not wired")
	}

	// Backends invoke OnInit after NewWindow; simulate that and render.
	// composeLayout may wrap the root, so locate the text shape by content.
	w.Config.OnInit(w)
	layout := w.TestRender(nil)
	if _, ok := layout.FindLayout(func(l Layout) bool {
		return l.Shape.TC != nil && l.Shape.TC.Text == "root"
	}); !ok {
		t.Fatalf("rendered view missing text %q", "root")
	}
}
