package gui

import (
	"strconv"
	"sync"
	"testing"
	"time"
)

// Tests for the one app locale as a plain value (#1552).

// restoreLocale puts the active locale back when the test ends.
func restoreLocale(t *testing.T) {
	t.Helper()
	saved := CurrentLocale()
	t.Cleanup(func() { SetLocale(saved) })
}

// There is one locale, so a change redraws every window, also when it
// comes from another goroutine. (*Window).SetLocale redrew only its own
// window: the second one kept the old language until something else
// redrew it.
func TestSetLocaleRedrawsEveryWindow(t *testing.T) {
	restoreLocale(t)
	view := func(*Window) View {
		return Text(TextCfg{Text: CurrentLocale().StrCancel})
	}
	windows := make([]*Window, 2)
	for i := range windows {
		windows[i] = NewTestWindow(t, WindowCfg{State: new(int)})
		windows[i].TestRender(view)
		if windows[i].layoutPending() {
			t.Fatalf("window %d still has a redraw pending", i)
		}
	}

	var wg sync.WaitGroup
	wg.Go(func() { SetLocale(LocaleDeDE) })
	wg.Wait()

	for i, w := range windows {
		if !w.layoutPending() {
			t.Errorf("window %d: SetLocale requested no redraw", i)
		}
		if layout := w.TestRender(nil); !layoutContainsText(layout, LocaleDeDE.StrCancel) {
			t.Errorf("window %d does not show %q", i, LocaleDeDE.StrCancel)
		}
	}
}

// A Locale built by hand has no blanks: SetLocale and LocaleRegister take
// each unset field from en-US. This is the example of the locale guide.
func TestHandBuiltLocaleHasNoBlanks(t *testing.T) {
	restoreLocale(t)
	nl := Locale{
		ID:      "test-nl",
		TextDir: TextDirLTR,
		Number:  NumberFormat{DecimalSep: ',', GroupSep: '.'},
		Date:    DateFormat{ShortDate: "D-M-YYYY", FirstDayOfWeek: 1},
		StrOK:   "Oké",
	}
	LocaleRegister(nl)
	registered, ok := LocaleGet("test-nl")
	if !ok {
		t.Fatal("test-nl is not registered")
	}
	t.Cleanup(func() {
		localeRegistryMu.Lock()
		delete(localeRegistry, "test-nl")
		localeRegistryMu.Unlock()
	})
	SetLocale(nl)

	en := localeDefaults()
	for name, l := range map[string]Locale{
		"LocaleRegister": registered,
		"SetLocale":      CurrentLocale(),
	} {
		t.Run(name, func(t *testing.T) {
			// What was set stays.
			if l.ID != "test-nl" || l.StrOK != "Oké" ||
				l.Date.ShortDate != "D-M-YYYY" || l.Date.FirstDayOfWeek != 1 ||
				l.Number.DecimalSep != ',' || l.Number.GroupSep != '.' {
				t.Errorf("a set field changed: %+v", l)
			}
			// What was not is en-US.
			eachLocaleStr(l, func(field, s string) {
				if s == "" {
					t.Errorf("%s is blank", field)
				}
			})
			if l.MonthsFull != en.MonthsFull || l.MonthsShort != en.MonthsShort ||
				l.WeekdaysFull != en.WeekdaysFull || l.WeekdaysMed != en.WeekdaysMed ||
				l.WeekdaysShort != en.WeekdaysShort {
				t.Error("a month or weekday name is not the en-US one")
			}
			if l.Date.LongDate != en.Date.LongDate || l.Date.MonthYear != en.Date.MonthYear {
				t.Errorf("date patterns = %+v", l.Date)
			}
			if l.Number.MinusSign != '-' || l.Number.PlusSign != '+' ||
				l.Number.GroupSizes != [2]int{3} {
				t.Errorf("number format = %+v", l.Number)
			}
		})
	}

	day := time.Date(2026, time.March, 14, 0, 0, 0, 0, time.UTC)
	if got := LocaleFormatDate(day, CurrentLocale().Date.MonthYear); got != "March 2026" {
		t.Errorf("month header = %q, want March 2026", got)
	}
}

// One name set in a name list keeps its place; only the others fall back.
func TestHandBuiltLocalePartialNameList(t *testing.T) {
	l := Locale{MonthsFull: [12]string{2: "maart"}}.withDefaults()
	if l.MonthsFull[2] != "maart" || l.MonthsFull[3] != "April" {
		t.Errorf("MonthsFull = %v", l.MonthsFull)
	}
}

// The ID and the currency stay as given: a Locale without an ID is not
// en-US, and "$" would be the wrong currency for an unset symbol.
func TestHandBuiltLocaleKeepsIDAndCurrency(t *testing.T) {
	restoreLocale(t)
	SetLocale(Locale{Currency: CurrencyFormat{Code: "EUR", Decimals: 2}})
	l := CurrentLocale()
	if l.ID != "" {
		t.Errorf("ID = %q, want it left empty", l.ID)
	}
	if want := (CurrencyFormat{Code: "EUR", Decimals: 2}); l.Currency != want {
		t.Errorf("Currency = %+v, want %+v", l.Currency, want)
	}
	if got := LocaleFormatCurrency(5); got != "5.00" {
		t.Errorf("amount without a symbol = %q, want 5.00", got)
	}
}

// An unset second group size repeats the first. Taking it as "3" would
// group by 4 as 123,456,7890.
func TestGroupSizesUnsetSecondRepeatsFirst(t *testing.T) {
	for _, tt := range []struct {
		sizes [2]int
		want  string
	}{
		{[2]int{}, "1,234,567,890"},
		{[2]int{3}, "1,234,567,890"},
		{[2]int{3, 2}, "1,23,45,67,890"},
		{[2]int{4}, "12,3456,7890"},
		{[2]int{0, 2}, "1,23,45,67,890"},
		{[2]int{-1, -1}, "1,234,567,890"},
	} {
		l := LocaleEnUS
		l.Number.GroupSizes = tt.sizes
		if got := formatGroupedInt(1234567890, l); got != tt.want {
			t.Errorf("sizes %v: %s, want %s", tt.sizes, got, tt.want)
		}
	}
}

func TestLocaleParseGroupSizes(t *testing.T) {
	for content, want := range map[string][2]int{
		`{}`:                                  {3},
		`{"number": {"group_sizes": []}}`:     {3},
		`{"number": {"group_sizes": [4]}}`:    {4},
		`{"number": {"group_sizes": [3, 2]}}`: {3, 2},
	} {
		l, err := LocaleParse(content)
		if err != nil {
			t.Errorf("LocaleParse(%s): %v", content, err)
			continue
		}
		if l.Number.GroupSizes != want {
			t.Errorf("LocaleParse(%s): GroupSizes = %v, want %v",
				content, l.Number.GroupSizes, want)
		}
	}
}

// WithTranslations adds to the texts a locale has, so an app can extend
// one loaded from a file. Neither the locale it starts from nor the
// caller's map is tied to the result.
func TestWithTranslationsAdds(t *testing.T) {
	base := LocaleDeDE.WithTranslations(map[string]string{
		"Cart": "Korb", "Hello": "Hallo",
	})
	extra := map[string]string{"Cart": "Warenkorb", "Pay": "Zahlen"}
	both := base.WithTranslations(extra)
	extra["Pay"] = "changed later"

	for _, tt := range []struct {
		name, key, want string
		l               Locale
	}{
		{"kept", "Hello", "Hallo", both},
		{"replaced", "Cart", "Warenkorb", both},
		{"added", "Pay", "Zahlen", both},
		{"missing", "Bye", "Bye", both},
		{"base untouched", "Cart", "Korb", base},
		{"base not extended", "Pay", "Pay", base},
		{"preset untouched", "Cart", "Cart", LocaleDeDE},
	} {
		if got := tt.l.T(tt.key); got != tt.want {
			t.Errorf("%s: T(%q) = %q, want %q", tt.name, tt.key, got, tt.want)
		}
	}
	if both.ID != "de-DE" || both.StrCancel != LocaleDeDE.StrCancel {
		t.Error("WithTranslations changed another field")
	}
}

// Views read the locale many times per frame. A read costs the same with
// a thousand translations as with none (#1545).
func TestCurrentLocaleDoesNotAllocate(t *testing.T) {
	restoreLocale(t)
	texts := make(map[string]string, 1000)
	for i := range 1000 {
		texts["key "+strconv.Itoa(i)] = "text"
	}
	SetLocale(LocaleDeDE.WithTranslations(texts))
	var rows string
	if got := testing.AllocsPerRun(100, func() {
		rows = CurrentLocale().StrRows
	}); got != 0 {
		t.Errorf("CurrentLocale allocs = %v, want 0", got)
	}
	if rows != LocaleDeDE.StrRows {
		t.Errorf("StrRows = %q", rows)
	}
}
