package gui

import (
	"testing"
	"time"
)

// A select's OnKeyDown gets the keys the select does not use. Space
// opens the list and the open list's Escape closes it, neither reaching
// the handler; Escape on the closed list does (#1490).
func TestSelectOnKeyDownGetsTheOtherKeys(t *testing.T) {
	var keys []KeyCode
	w := NewTestWindow(t, WindowCfg{State: new(int)})
	w.TestRender(func(*Window) View {
		return Select(SelectCfg{
			ID:    "s",
			Items: []string{"a", "b"},
			OnKeyDown: func(ctx EventCtx) {
				keys = append(keys, ctx.Event.KeyCode)
				ctx.Consume()
			},
		})
	})
	for _, k := range []KeyCode{KeySpace, KeyEscape, KeyEscape} {
		if err := w.TestKey("s", k, 0); err != nil {
			t.Fatal(err)
		}
		w.TestRender(nil)
	}
	if len(keys) != 1 || keys[0] != KeyEscape {
		t.Errorf("keys %v, want one Escape", keys)
	}
}

// A date field's OnKeyDown gets the keys its text field does not use:
// Down opens the calendar and the open calendar's Escape closes it,
// neither reaching the handler. Escape with the calendar closed first
// drops a typed date, then reaches it. OnEnter runs after a typed date
// is committed (#1490).
func TestInputDateKeyHooks(t *testing.T) {
	var keys []KeyCode
	var log []string
	date := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	w := NewTestWindow(t, WindowCfg{State: new(int)})
	w.TestRender(func(*Window) View {
		return InputDate(InputDateCfg{
			ID:         "d",
			Date:       date,
			DateFormat: "MM/DD/YYYY",
			OnSelect: func(d []time.Time, _ EventCtx) {
				if len(d) == 1 {
					log = append(log, "select "+d[0].Format("2006-01-02"))
				}
			},
			OnKeyDown: func(ctx EventCtx) {
				keys = append(keys, ctx.Event.KeyCode)
				ctx.Consume()
			},
			OnEnter: func(ctx EventCtx) {
				log = append(log, "enter")
				ctx.Consume()
			},
		})
	})
	input := ScopeID("d", "input")
	press := func(k KeyCode) {
		t.Helper()
		down := Event{Type: EventKeyDown, KeyCode: k}
		w.EventFn(&down)
		w.TestRender(nil)
	}
	if err := w.TestFocus(input); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	press(KeyDown)   // opens the calendar
	press(KeyEscape) // closes it
	if len(keys) != 0 {
		t.Fatalf("keys %v after the calendar, want none", keys)
	}
	if got := w.FocusID(); got != input {
		t.Fatalf("focus %q after the calendar, want %q", got, input)
	}
	// Focus going into the calendar commits the field's unchanged
	// text, which selects the same date again; not what this tests.
	log = nil
	for range 10 {
		press(KeyBackspace)
	}
	if err := w.TestType(input, "03152025"); err != nil {
		t.Fatal(err)
	}
	press(KeyEscape)
	if got := StateReadOr(w, nsInputDateText, "d", ""); got != "01/02/2024" {
		t.Errorf("text %q after Escape, want 01/02/2024", got)
	}
	if len(keys) == 0 || keys[len(keys)-1] != KeyEscape {
		t.Errorf("keys %v, want Escape last", keys)
	}
	if len(log) != 0 {
		t.Errorf("log %v after Escape, want nothing committed", log)
	}
	for range 10 {
		press(KeyBackspace)
	}
	if err := w.TestType(input, "03152025"); err != nil {
		t.Fatal(err)
	}
	press(KeyEnter)
	if len(log) != 2 || log[0] != "select 2025-03-15" || log[1] != "enter" {
		t.Errorf("log %v, want select 2025-03-15 then enter", log)
	}
}

// A select with no items can still be opened with the mouse. Escape
// closes that list first and does not reach OnKeyDown; on the closed
// list it does (#1490).
func TestSelectEscapeClosesAnEmptyList(t *testing.T) {
	var keys []KeyCode
	w := NewTestWindow(t, WindowCfg{State: new(int)})
	w.TestRender(func(*Window) View {
		return Select(SelectCfg{
			ID: "s",
			OnKeyDown: func(ctx EventCtx) {
				keys = append(keys, ctx.Event.KeyCode)
				ctx.Consume()
			},
		})
	})
	if err := w.TestFocus("s"); err != nil {
		t.Fatal(err)
	}
	StateMap[string, bool](w, nsSelect, capModerate).Set("s", true)
	w.TestRender(nil)
	if !StateReadOr(w, nsSelect, "s", false) {
		t.Fatal("empty list not open")
	}
	for range 2 {
		if err := w.TestKey("s", KeyEscape, 0); err != nil {
			t.Fatal(err)
		}
		w.TestRender(nil)
	}
	if StateReadOr(w, nsSelect, "s", false) {
		t.Error("list still open")
	}
	if len(keys) != 1 {
		t.Errorf("keys %v, want the second Escape only", keys)
	}
}
