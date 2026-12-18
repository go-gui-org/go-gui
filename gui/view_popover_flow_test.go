package gui

import "testing"

// A field inside an open popover takes a click and then text. This runs
// the real event and frame pipeline, not handler calls.
func TestPopoverFieldTakesTyping(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{State: new(string)})
	view := func(w *Window) View {
		return Column(ContainerCfg{
			ID:     "pane",
			Sizing: FillFill,
			Content: []View{
				Popover(w, PopoverCfg{
					ID:         "pop",
					OverlayCfg: OverlayCfg{Placement: PlacementRightCenter},
					Trigger: func(toggle func(EventCtx)) View {
						return Button(ButtonCfg{
							ID:      "open",
							Label:   "Rename",
							OnClick: func(ctx EventCtx) { toggle(ctx); ctx.Consume() },
						})
					},
					Content: []View{Input(InputCfg{
						ID:   "name",
						Text: *State[string](w),
						OnTextChanged: func(s string, ctx EventCtx) {
							*State[string](ctx.Window) = s
						},
						Sizing: FixedFit,
						Width:  180,
					})},
				}),
			},
		})
	}
	w.TestRender(view)
	if err := w.TestClick(ScopeID("pane", "pop", "open")); err != nil {
		t.Fatal(err)
	}
	if !PopoverIsOpen("pane:pop", w) {
		t.Fatalf("not open; focus=%q ids=%v", w.FocusID(), w.EffectiveIDs())
	}
	field := ScopeID("pane", "pop", "popup", "name")
	if err := w.TestClick(field); err != nil {
		t.Fatalf("click field: %v (ids %v)", err, w.EffectiveIDs())
	}
	if !PopoverIsOpen("pane:pop", w) {
		t.Fatal("clicking the field closed the popover")
	}
	if w.FocusID() != field {
		t.Fatalf("focus = %q, want %q", w.FocusID(), field)
	}
	if err := w.TestType(field, "abc"); err != nil {
		t.Fatal(err)
	}
	if got := *State[string](w); got != "abc" {
		t.Fatalf("typed text = %q, want abc", got)
	}
}
