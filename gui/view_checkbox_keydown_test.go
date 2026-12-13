package gui

import "testing"

// A checkbox's OnKeyDown gets the keys the checkbox does not use. Space
// still toggles it, even under a handler that consumes every key it is
// given; Escape reaches the handler (#1490).
func TestCheckboxOnKeyDownGetsTheOtherKeys(t *testing.T) {
	clicks := 0
	var keys []KeyCode
	w := NewTestWindow(t, WindowCfg{State: new(int)})
	w.TestRender(func(*Window) View {
		return Checkbox(CheckboxCfg{
			ID:      "c",
			OnClick: func(ctx EventCtx) { clicks++; ctx.Consume() },
			OnKeyDown: func(ctx EventCtx) {
				keys = append(keys, ctx.Event.KeyCode)
				ctx.Consume()
			},
		})
	})
	if err := w.TestKey("c", KeySpace, 0); err != nil {
		t.Fatal(err)
	}
	if err := w.TestKey("c", KeyEscape, 0); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Errorf("clicks %d, want 1", clicks)
	}
	if len(keys) != 1 || keys[0] != KeyEscape {
		t.Errorf("keys %v, want Escape only", keys)
	}
}
