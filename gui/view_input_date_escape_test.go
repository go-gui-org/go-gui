package gui

import (
	"testing"
	"time"
)

// inputDateEscWindow is a date field holding *date, with the focus in
// its text field. OnSelect adds each picked date to *log.
func inputDateEscWindow(t *testing.T, date *time.Time, log *[]string) *Window {
	t.Helper()
	w := NewTestWindow(t, WindowCfg{State: new(int)})
	w.TestRender(func(*Window) View {
		return InputDate(InputDateCfg{
			ID:         "d",
			Date:       *date,
			DateFormat: "MM/DD/YYYY",
			OnSelect: func(d []time.Time, _ EventCtx) {
				if len(d) == 1 {
					*log = append(*log, d[0].Format("2006-01-02"))
				}
			},
		})
	})
	if err := w.TestFocus(ScopeID("d", "input")); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	return w
}

// Escape and Enter before the next frame: Enter reads the text from
// the layout, so Escape must put the date back there too, or Enter
// commits the date Escape dropped (#1490).
func TestInputDateEscapeThenEnterInOneBatch(t *testing.T) {
	date := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	var log []string
	w := inputDateEscWindow(t, &date, &log)
	input := ScopeID("d", "input")
	for range 10 {
		if err := w.TestKey(input, KeyBackspace, 0); err != nil {
			t.Fatal(err)
		}
		w.TestRender(nil)
	}
	if err := w.TestType(input, "03152025"); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	for _, k := range []KeyCode{KeyEscape, KeyEnter} {
		e := Event{Type: EventKeyDown, KeyCode: k}
		w.EventFn(&e)
	}
	w.TestRender(nil)
	for _, got := range log {
		if got == "2025-03-15" {
			t.Fatalf("log %v: Enter committed the date Escape dropped", log)
		}
	}
}

// A date the app clears clears the field's text. A field whose date
// was never set keeps what is typed into it.
func TestInputDateClearedDateClearsText(t *testing.T) {
	date := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	var log []string
	w := inputDateEscWindow(t, &date, &log)
	if got := StateReadOr(w, nsInputDateText, "d", ""); got != "01/02/2024" {
		t.Fatalf("text %q, want 01/02/2024", got)
	}
	date = time.Time{}
	w.TestRender(nil)
	if got := StateReadOr(w, nsInputDateText, "d", ""); got != "" {
		t.Errorf("text %q after the date was cleared, want none", got)
	}
	if err := w.TestType(ScopeID("d", "input"), "03"); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	w.TestRender(nil)
	if got := StateReadOr(w, nsInputDateText, "d", ""); got != "03" {
		t.Errorf("typed text %q, want 03", got)
	}
}

// Down opens the calendar while a mouse button is held: some backends
// add held buttons to Modifiers.
func TestInputDateDownWithAMouseButtonHeld(t *testing.T) {
	date := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	var log []string
	w := inputDateEscWindow(t, &date, &log)
	for _, mods := range []Modifier{ModLMB, ModAlt | ModLMB} {
		e := Event{Type: EventKeyDown, KeyCode: KeyDown, Modifiers: mods}
		w.EventFn(&e)
		w.TestRender(nil)
		if !StateReadOr(w, nsInputDate, "d", false) {
			t.Errorf("mods %v: calendar closed, want open", mods)
		}
		inputDateClose("d", w)
		if err := w.TestFocus(ScopeID("d", "input")); err != nil {
			t.Fatal(err)
		}
		w.TestRender(nil)
	}
}

// Two Escapes before the next frame, the calendar open and the focus
// in the text field (a mouse open): the first closes the calendar, the
// second reaches the app, as it would a frame later (#1490).
func TestInputDateTwoEscapesInOneBatch(t *testing.T) {
	var keys []KeyCode
	w := NewTestWindow(t, WindowCfg{State: new(int)})
	w.TestRender(func(*Window) View {
		return InputDate(InputDateCfg{
			ID:         "d",
			Date:       time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
			DateFormat: "MM/DD/YYYY",
			OnKeyDown: func(ctx EventCtx) {
				keys = append(keys, ctx.Event.KeyCode)
				ctx.Consume()
			},
		})
	})
	input := ScopeID("d", "input")
	if err := w.TestFocus(input); err != nil {
		t.Fatal(err)
	}
	StateMap[string, bool](w, nsInputDate, capModerate).Set("d", true)
	w.TestRender(nil)
	if got := w.FocusID(); got != input {
		t.Fatalf("focus %q, want %q", got, input)
	}
	for range 2 {
		e := Event{Type: EventKeyDown, KeyCode: KeyEscape}
		w.EventFn(&e)
	}
	w.TestRender(nil)
	if StateReadOr(w, nsInputDate, "d", false) {
		t.Error("calendar still open")
	}
	if len(keys) != 1 || keys[0] != KeyEscape {
		t.Errorf("keys %v, want the second Escape", keys)
	}
}

// Enter, Escape, Enter before the next frame, with a typed date or
// with the text cleared: the first Enter commits it, so Escape has
// nothing to drop and the second Enter commits the same, not the date
// the frame showed.
func TestInputDateEnterEscapeEnterInOneBatch(t *testing.T) {
	for _, tc := range []struct{ typed, want string }{
		{"03152025", "2025-03-15"},
		{"", "none"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			date := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
			w := NewTestWindow(t, WindowCfg{State: new(int)})
			w.TestRender(func(*Window) View {
				return InputDate(InputDateCfg{
					ID:         "d",
					Date:       date,
					DateFormat: "MM/DD/YYYY",
					OnSelect: func(d []time.Time, _ EventCtx) {
						date = time.Time{}
						if len(d) == 1 {
							date = d[0]
						}
					},
				})
			})
			input := ScopeID("d", "input")
			if err := w.TestFocus(input); err != nil {
				t.Fatal(err)
			}
			w.TestRender(nil)
			end := Event{Type: EventKeyDown, KeyCode: KeyEnd}
			w.EventFn(&end)
			for range 10 {
				e := Event{Type: EventKeyDown, KeyCode: KeyBackspace}
				w.EventFn(&e)
				w.TestRender(nil)
			}
			if got := StateReadOr(w, nsInputDateText, "d", "?"); got != "" {
				t.Fatalf("text %q after the backspaces, want none", got)
			}
			if tc.typed != "" {
				if err := w.TestType(input, tc.typed); err != nil {
					t.Fatal(err)
				}
				w.TestRender(nil)
			}
			for _, k := range []KeyCode{KeyEnter, KeyEscape, KeyEnter} {
				e := Event{Type: EventKeyDown, KeyCode: k}
				w.EventFn(&e)
			}
			w.TestRender(nil)
			got := "none"
			if !date.IsZero() {
				got = date.Format("2006-01-02")
			}
			if got != tc.want {
				t.Errorf("date %s, want %s", got, tc.want)
			}
		})
	}
}
