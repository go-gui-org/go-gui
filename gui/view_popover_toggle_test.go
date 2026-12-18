package gui

import "testing"

// A click on the trigger of an open popover closes it. The press moves
// focus to the trigger and a frame runs before the release, so the
// focus-driven close has already happened when the click toggles.
func TestPopoverTriggerClickClosesOpenPopover(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{State: new(string)})
	view := func(w *Window) View {
		return Column(ContainerCfg{
			ID:     "pane",
			Sizing: FillFill,
			Content: []View{Popover(w, PopoverCfg{
				ID: "pop",
				Trigger: func(toggle func(EventCtx)) View {
					return Button(ButtonCfg{
						ID: "open", Label: "Open",
						OnClick: func(ctx EventCtx) { toggle(ctx); ctx.Consume() },
					})
				},
				Content: []View{Text(TextCfg{Text: "body"})},
			})},
		})
	}
	w.TestRender(view)
	trig := ScopeID("pane", "pop", "open")
	if err := w.TestClick(trig); err != nil {
		t.Fatal(err)
	}
	if !PopoverIsOpen("pane:pop", w) {
		t.Fatal("first click did not open")
	}
	if err := w.TestClick(trig); err != nil {
		t.Fatal(err)
	}
	if PopoverIsOpen("pane:pop", w) {
		t.Fatal("second click on the trigger left it open")
	}
}
