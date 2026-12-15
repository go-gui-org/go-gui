package gui

import "testing"

// numericApp is an app that stores what its NumericInput reports, as
// every app does, and no more.
type numericApp struct {
	cfg  NumericInputCfg
	hide bool
}

// numericAppWindow shows cfg in a window, above a second field that can
// take the focus.
func numericAppWindow(t *testing.T, cfg NumericInputCfg) (*Window, *numericApp) {
	t.Helper()
	app := &numericApp{cfg: cfg}
	app.cfg.ID = "n"
	app.cfg.OnTextChanged = func(text string, _ EventCtx) { app.cfg.Text = text }
	app.cfg.OnValueCommit = func(v Opt[float64], text string, _ EventCtx) {
		app.cfg.Value, app.cfg.Text = v, text
	}
	w := NewTestWindow(t, WindowCfg{Width: 300, Height: 200})
	w.TestRender(func(*Window) View {
		content := []View{Input(InputCfg{ID: "other"})}
		if !app.hide {
			content = append(content, NumericInput(app.cfg))
		}
		return Column(ContainerCfg{Content: content})
	})
	return w, app
}

// visit focuses the field and leaves it, with no key typed.
func visitNumeric(w *Window) {
	w.SetFocus("n")
	w.TestRender(nil)
	w.SetFocus("other")
	w.TestRender(nil)
}

func wantNumericShown(t *testing.T, w *Window, want string) {
	t.Helper()
	if layout := w.TestRender(nil); !layoutContainsText(layout, want) {
		t.Errorf("the field does not show %q", want)
	}
}

func wantNumericValue(t *testing.T, app *numericApp, value float64, text string) {
	t.Helper()
	if v, ok := app.cfg.Value.Value(); !ok || v != value || app.cfg.Text != text {
		t.Errorf("value %v (set %v), text %q, want %v and %q", v, ok, app.cfg.Text, value, text)
	}
}

// A NumericInput reads and writes numbers as the locale does.
func TestNumericInputFollowsLocale(t *testing.T) {
	restoreLocale(t)
	SetLocale(LocaleDeDE)
	w, app := numericAppWindow(t, NumericInputCfg{Decimals: 2})
	if err := w.TestType("n", "1234,5"); err != nil {
		t.Fatal(err)
	}
	w.SetFocus("other")
	w.TestRender(nil)
	wantNumericValue(t, app, 1234.5, "1.234,50")
	if err := w.TestKey("n", KeyUp, 0); err != nil {
		t.Fatal(err)
	}
	wantNumericValue(t, app, 1235.5, "1.235,50")
}

// The currency symbol belongs to the amount: only the number around it
// follows the locale.
func TestNumericInputCurrencySymbolStays(t *testing.T) {
	restoreLocale(t)
	SetLocale(LocaleDeDE)
	w, app := numericAppWindow(t, NumericInputCfg{Mode: NumericCurrency, Decimals: 2, Text: "1234,5"})
	visitNumeric(w)
	wantNumericValue(t, app, 1234.5, "$1.234,50")
}

// Number wins over the locale. A symbol it leaves out is the en-US one
// in every locale, as Locale.FormatNumber has it.
func TestNumericInputNumberOverridesLocale(t *testing.T) {
	restoreLocale(t)
	for _, l := range []Locale{LocaleEnUS, LocaleDeDE, LocaleFrFR} {
		SetLocale(l)
		for _, c := range []struct {
			number NumberFormat
			want   string
		}{
			{LocaleEnUS.Number, "1,234.50"},
			{NumberFormat{DecimalSep: ',', GroupSep: '.'}, "1.234,50"},
			{NumberFormat{GroupSep: '\''}, "1'234.50"},
			// The unset group separator is "," too: no grouping.
			{NumberFormat{DecimalSep: ','}, "1234,50"},
		} {
			w, app := numericAppWindow(t, NumericInputCfg{Decimals: 2, Number: c.number, Value: Some(1233.5)})
			if err := w.TestKey("n", KeyUp, 0); err != nil {
				t.Fatal(err)
			}
			wantNumericValue(t, app, 1234.5, c.want)
			if got := (Locale{Number: c.number}).FormatNumber(1234.5, 2, 2); got != c.want {
				t.Errorf("FormatNumber = %q, the field writes %q", got, c.want)
			}
		}
	}
}

// A language switch must not change a number. "1,500" reads as 1.5 in
// German, and the field commits when the focus leaves it, also when the
// user typed nothing.
func TestNumericInputKeepsNumberOnLocaleSwitch(t *testing.T) {
	restoreLocale(t)
	for _, c := range []struct {
		name           string
		from, to       Locale
		mode           NumericInputMode
		decimals       int
		value          float64
		text, switched string
	}{
		{"whole number", LocaleEnUS, LocaleDeDE, NumericNumber, 0, 1500, "1,500", "1.500"},
		{"and back", LocaleDeDE, LocaleEnUS, NumericNumber, 0, 1500, "1.500", "1,500"},
		{"three decimals", LocaleEnUS, LocaleDeDE, NumericNumber, 3, 1.25, "1.250", "1,250"},
		{"negative", LocaleEnUS, LocaleFrFR, NumericNumber, 2, -1234.5, "-1,234.50", "-1 234,50"},
		{"currency", LocaleEnUS, LocaleDeDE, NumericCurrency, 2, 1234.5, "$1,234.50", "$1.234,50"},
		{"percent", LocaleEnUS, LocaleDeDE, NumericPercent, 1, 0.125, "12.5%", "12,5%"},
	} {
		for _, buttons := range []bool{false, true} {
			SetLocale(c.from)
			w, app := numericAppWindow(t, NumericInputCfg{
				Mode: c.mode, Decimals: c.decimals, Text: c.text, Value: Some(c.value),
				StepCfg: NumericStepCfg{ShowButtons: buttons},
			})
			wantNumericShown(t, w, c.text)
			SetLocale(c.to)
			wantNumericShown(t, w, c.switched)
			if app.cfg.Text != c.text {
				t.Errorf("%s: the switch changed the app's text to %q", c.name, app.cfg.Text)
			}
			if buttons {
				w.SetFocus(ScopeID("n", "field"))
				w.TestRender(nil)
				w.SetFocus("other")
				w.TestRender(nil)
			} else {
				visitNumeric(w)
			}
			wantNumericValue(t, app, c.value, c.switched)
			// The app's text is in the new format now.
			wantNumericShown(t, w, c.switched)
		}
	}
}

// The text alone carries the number in an app that sets no Value.
func TestNumericInputLocaleSwitchWithoutValue(t *testing.T) {
	restoreLocale(t)
	SetLocale(LocaleEnUS)
	w, app := numericAppWindow(t, NumericInputCfg{Decimals: 2, Text: "1,234.50"})
	SetLocale(LocaleDeDE)
	visitNumeric(w)
	wantNumericValue(t, app, 1234.5, "1.234,50")
}

// Number can change while the field shows, such as by a setting of the
// app. The text is converted then too, also from a partly set Number.
func TestNumericInputNumberChanges(t *testing.T) {
	restoreLocale(t)
	SetLocale(LocaleDeDE)
	w, app := numericAppWindow(t, NumericInputCfg{Decimals: 2, Text: "1'234.50",
		Number: NumberFormat{GroupSep: '\''}})
	app.cfg.Number = NumberFormat{}
	wantNumericShown(t, w, "1.234,50")
	visitNumeric(w)
	wantNumericValue(t, app, 1234.5, "1.234,50")
}

// Switching twice with no edit in between comes back to the app's text.
func TestNumericInputLocaleSwitchAndBack(t *testing.T) {
	restoreLocale(t)
	SetLocale(LocaleEnUS)
	w, _ := numericAppWindow(t, NumericInputCfg{Text: "1500", Value: Some(1500.0)})
	SetLocale(LocaleDeDE)
	wantNumericShown(t, w, "1.500")
	SetLocale(LocaleEnUS)
	wantNumericShown(t, w, "1500")
}

// A switch while the user types: the next key edits the converted text.
func TestNumericInputLocaleSwitchWhileTyping(t *testing.T) {
	restoreLocale(t)
	SetLocale(LocaleEnUS)
	w, app := numericAppWindow(t, NumericInputCfg{Decimals: 2})
	if err := w.TestType("n", "12.25"); err != nil {
		t.Fatal(err)
	}
	SetLocale(LocaleDeDE)
	wantNumericShown(t, w, "12,25")
	if err := w.TestKey("n", KeyBackspace, 0); err != nil {
		t.Fatal(err)
	}
	if app.cfg.Text != "12,2" {
		t.Errorf("text after a key = %q, want 12,2", app.cfg.Text)
	}
	w.SetFocus("other")
	w.TestRender(nil)
	wantNumericValue(t, app, 12.2, "12,20")
}

// Text that is not a number gives way to the committed value, as on
// commit. With no value it stays.
func TestNumericInputLocaleSwitchHalfTyped(t *testing.T) {
	restoreLocale(t)
	for _, c := range []struct {
		value Opt[float64]
		want  string
	}{
		{Some(7.0), "7,00"},
		{Opt[float64]{}, "-"},
	} {
		SetLocale(LocaleEnUS)
		w, _ := numericAppWindow(t, NumericInputCfg{Decimals: 2, Text: "-", Value: c.value})
		SetLocale(LocaleDeDE)
		wantNumericShown(t, w, c.want)
	}
}

// An app that writes the text anew after the switch, in the new format,
// is taken at its word.
func TestNumericInputLocaleSwitchAppWritesText(t *testing.T) {
	restoreLocale(t)
	SetLocale(LocaleEnUS)
	w, app := numericAppWindow(t, NumericInputCfg{Text: "1,500", Value: Some(1500.0)})
	SetLocale(LocaleDeDE)
	app.cfg.Text = CurrentLocale().FormatNumber(1500, 0, 0)
	wantNumericShown(t, w, "1.500")
	visitNumeric(w)
	wantNumericValue(t, app, 1500, "1.500")
}

// A field that was hidden during the switch, such as one on another
// tab, still knows the format of its text.
func TestNumericInputLocaleSwitchWhileHidden(t *testing.T) {
	restoreLocale(t)
	SetLocale(LocaleEnUS)
	w, app := numericAppWindow(t, NumericInputCfg{Text: "1,500", Value: Some(1500.0)})
	app.hide = true
	w.TestRender(nil)
	SetLocale(LocaleDeDE)
	w.TestRender(nil)
	app.hide = false
	wantNumericShown(t, w, "1.500")
}

// With more fields than an ordinary state map holds, none may lose the
// format of its text.
func TestNumericInputLocaleSwitchManyFields(t *testing.T) {
	restoreLocale(t)
	SetLocale(LocaleEnUS)
	w := NewTestWindow(t, WindowCfg{Width: 300, Height: 200})
	w.TestRender(func(*Window) View {
		fields := make([]View, 300)
		for i := range fields {
			fields[i] = NumericInput(NumericInputCfg{ID: ScopeIDN("", "f", i), Text: "1,500"})
		}
		return Column(ContainerCfg{Content: fields})
	})
	SetLocale(LocaleDeDE)
	if layout := w.TestRender(nil); layoutContainsText(layout, "1,500") {
		t.Error("a field still shows the en-US text in de-DE")
	}
}

// An edit that gives the very text the app still holds is in the new
// format, so it is not converted again.
func TestNumericInputLocaleSwitchEditToSameText(t *testing.T) {
	restoreLocale(t)
	SetLocale(LocaleEnUS)
	w, app := numericAppWindow(t, NumericInputCfg{Decimals: 3, Text: "1,500", Value: Some(1500.0)})
	SetLocale(LocaleDeDE)
	wantNumericShown(t, w, "1.500,000")
	w.SetFocus("n")
	w.TestRender(nil)
	if err := w.TestKey("n", KeyA, ModCtrl); err != nil {
		t.Fatal(err)
	}
	w.SetClipboardGetFn(func() string { return "1,500" })
	if err := w.TestKey("n", KeyV, ModCtrl); err != nil {
		t.Fatal(err)
	}
	wantNumericShown(t, w, "1,500")
	w.SetFocus("other")
	w.TestRender(nil)
	wantNumericValue(t, app, 1.5, "1,500")
}

// The same for a step: from 1.499 in German, one up gives "1,500".
func TestNumericInputLocaleSwitchStepToSameText(t *testing.T) {
	restoreLocale(t)
	SetLocale(LocaleEnUS)
	w, app := numericAppWindow(t, NumericInputCfg{
		Decimals: 3, Text: "1,500", Value: Some(1.499),
		StepCfg: NumericStepCfg{Step: 0.001},
	})
	SetLocale(LocaleDeDE)
	w.SetFocus("n")
	w.TestRender(nil)
	if err := w.TestKey("n", KeyUp, 0); err != nil {
		t.Fatal(err)
	}
	wantNumericShown(t, w, "1,500")
	wantNumericValue(t, app, 1.5, "1,500")
}

// A field with no ID and no focus still steps with the wheel, from the
// number its text had before the switch.
func TestNumericInputLocaleSwitchWithoutID(t *testing.T) {
	restoreLocale(t)
	for _, buttons := range []bool{false, true} {
		SetLocale(LocaleEnUS)
		cfg := NumericInputCfg{
			FocusDisabled: true, Text: "1,500", Decimals: 3,
			StepCfg: NumericStepCfg{Step: 1, MouseWheel: true, ShowButtons: buttons},
		}
		cfg.OnValueCommit = func(v Opt[float64], text string, _ EventCtx) { cfg.Value, cfg.Text = v, text }
		w := NewTestWindow(t, WindowCfg{Width: 300, Height: 200})
		w.TestRender(func(*Window) View {
			return Column(ContainerCfg{Content: []View{NumericInput(cfg)}})
		})
		SetLocale(LocaleDeDE)
		wantNumericShown(t, w, "1.500,000")
		field, ok := w.TestRender(nil).FindLayout(func(l Layout) bool {
			return l.Shape.events != nil && l.Shape.events.OnMouseScroll != nil
		})
		if !ok {
			t.Fatal("no field takes the wheel")
		}
		field.Shape.events.OnMouseScroll(EventCtx{field, &Event{Type: EventMouseScroll, ScrollY: 1}, w})
		if v, _ := cfg.Value.Value(); v != 1501 || cfg.Text != "1.501,000" {
			t.Errorf("buttons %v: one step up gives %v and %q, want 1501 and 1.501,000", buttons, v, cfg.Text)
		}
	}
}

// An app that turns an edit down still holds the old text, which is
// still in the old format.
func TestNumericInputLocaleSwitchEditRejected(t *testing.T) {
	restoreLocale(t)
	SetLocale(LocaleEnUS)
	w, app := numericAppWindow(t, NumericInputCfg{Decimals: 3, Text: "1,500", Value: Some(1500.0)})
	app.cfg.OnTextChanged = func(string, EventCtx) {}
	SetLocale(LocaleDeDE)
	if err := w.TestType("n", "7"); err != nil {
		t.Fatal(err)
	}
	wantNumericShown(t, w, "1.500,000")
}

// A hidden NumericInput with no ID keeps its count for the text-format record. If it
// did not, the next ID-less field would take the hidden one's record, see a text it
// did not write, and show its own text unconverted after a locale switch (#1549).
func TestNumericInputLocaleSwitchHiddenFieldWithoutID(t *testing.T) {
	restoreLocale(t)
	SetLocale(LocaleEnUS)
	hide := false
	w := NewTestWindow(t, WindowCfg{Width: 300, Height: 200})
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{Content: []View{
			NumericInput(NumericInputCfg{FocusDisabled: true, Invisible: hide, Text: "2", Decimals: 3}),
			NumericInput(NumericInputCfg{FocusDisabled: true, Text: "1,500", Decimals: 3}),
		}})
	})
	// Hide and switch in one frame: the second field must still find
	// its own record, which says its text is in en-US.
	hide = true
	SetLocale(LocaleDeDE)
	wantNumericShown(t, w, "1.500,000")
}
