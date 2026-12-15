package gui

import (
	"reflect"
	"strings"
	"testing"
)

func TestLocaleDefaults(t *testing.T) {
	l := localeDefaults()
	if l.ID != "en-US" {
		t.Fatalf("ID = %q, want en-US", l.ID)
	}
	if l.TextDir != TextDirLTR {
		t.Fatalf("TextDir = %d, want LTR", l.TextDir)
	}
	if l.Number.DecimalSep != '.' {
		t.Fatalf("DecimalSep = %c, want '.'", l.Number.DecimalSep)
	}
	if l.Number.GroupSep != ',' {
		t.Fatalf("GroupSep = %c, want ','", l.Number.GroupSep)
	}
	if l.Number.GroupSizes != [2]int{3} {
		t.Fatalf("GroupSizes = %v, want [3 0]", l.Number.GroupSizes)
	}
	if l.Currency.Symbol != "$" {
		t.Fatalf("Symbol = %q, want $", l.Currency.Symbol)
	}
	if l.Currency.Decimals != 2 {
		t.Fatalf("Decimals = %d, want 2", l.Currency.Decimals)
	}
	if l.StrOK != "OK" {
		t.Fatalf("StrOK = %q, want OK", l.StrOK)
	}
	if l.WeekdaysFull[0] != "Sunday" {
		t.Fatalf("WeekdaysFull[0] = %q, want Sunday", l.WeekdaysFull[0])
	}
	if l.MonthsFull[11] != "December" {
		t.Fatalf("MonthsFull[11] = %q, want December", l.MonthsFull[11])
	}
}

func TestEffectiveTextDir(t *testing.T) {
	old := CurrentLocale()
	defer func() { SetLocale(old) }()

	SetLocale(LocaleArSA)
	s := &Shape{TextDir: TextDirAuto}
	if effectiveTextDir(s) != TextDirRTL {
		t.Fatal("auto should fall back to RTL locale")
	}
	s.TextDir = TextDirLTR
	if effectiveTextDir(s) != TextDirLTR {
		t.Fatal("explicit LTR should override locale")
	}
}

func TestSetLocaleAndGet(t *testing.T) {
	old := CurrentLocale()
	defer func() { SetLocale(old) }()

	SetLocale(LocaleDeDE)
	cur := CurrentLocale()
	if cur.ID != "de-DE" {
		t.Fatalf("CurrentLocale().ID = %q, want de-DE", cur.ID)
	}
}

func TestLocalePresets(t *testing.T) {
	if LocaleEnUS.ID != "en-US" {
		t.Fatalf("LocaleEnUS.ID = %q", LocaleEnUS.ID)
	}
	if LocaleDeDE.ID != "de-DE" {
		t.Fatalf("LocaleDeDE.ID = %q", LocaleDeDE.ID)
	}
	if LocaleArSA.ID != "ar-SA" {
		t.Fatalf("LocaleArSA.ID = %q", LocaleArSA.ID)
	}
	if LocaleArSA.TextDir != TextDirRTL {
		t.Fatal("ar-SA should be RTL")
	}
	if LocaleDeDE.Currency.Symbol != "\u20AC" {
		t.Fatalf("de-DE symbol = %q, want \u20AC", LocaleDeDE.Currency.Symbol)
	}
	if LocaleDeDE.Date.FirstDayOfWeek != 1 {
		t.Fatalf("de-DE FirstDayOfWeek = %d, want 1",
			LocaleDeDE.Date.FirstDayOfWeek)
	}
}

// Every bundled locale translates every widget string. A key a
// bundle omits falls back to en-US silently, so a Str field added
// without a key in each bundle fails here. Each value is prefixed
// with a marker, so a field still holding its en-US default names
// the missing key, and a blank value is caught behind the marker.
func TestLocaleBundlesTranslateEveryString(t *testing.T) {
	const marker = "marker:"
	entries, dirErr := localeFS.ReadDir("locales")
	if dirErr != nil {
		t.Fatal(dirErr)
	}
	for _, e := range entries {
		data, err := localeFS.ReadFile("locales/" + e.Name())
		if err != nil {
			t.Fatal(err)
		}
		b, err := decodeBundle(data)
		if err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		for k, s := range b.Strings {
			b.Strings[k] = marker + s
		}
		l, err := b.toLocale()
		if err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		eachLocaleStr(l, func(name, got string) {
			s, ok := strings.CutPrefix(got, marker)
			if !ok {
				t.Errorf("%s: no string for %s, falls back to %q",
					e.Name(), name, got)
			} else if strings.TrimSpace(s) == "" {
				t.Errorf("%s: blank string %q for %s", e.Name(), s, name)
			}
		})
	}
}

// Every en-US default is set: it is what a custom bundle shows for
// a key it omits, so a blank default leaves a widget unlabeled.
func TestLocaleDefaultsHaveEveryString(t *testing.T) {
	n := 0
	eachLocaleStr(localeDefaults(), func(name, s string) {
		n++
		if strings.TrimSpace(s) == "" {
			t.Errorf("en-US: blank string %q for %s", s, name)
		}
	})
	if n == 0 {
		t.Fatal("no Str fields on Locale")
	}
}

// eachLocaleStr calls fn with the name and value of every Str field
// on l: the widget strings a bundle translates.
func eachLocaleStr(l Locale, fn func(name, s string)) {
	v := reflect.ValueOf(l)
	for i := range v.NumField() {
		f := v.Type().Field(i)
		if strings.HasPrefix(f.Name, "Str") && f.Type.Kind() == reflect.String {
			fn(f.Name, v.Field(i).String())
		}
	}
}

// --- public locale-switching API ---

func TestSetLocaleID(t *testing.T) {
	old := CurrentLocale()
	defer func() { SetLocale(old) }()

	w := NewTestWindow(t, WindowCfg{State: new(int)})
	view := func(*Window) View { return Text(TextCfg{Text: "a"}) }
	w.TestRender(view)

	if err := SetLocaleID("xx-XX"); err == nil {
		t.Fatal("SetLocaleID(unknown) must return an error")
	}
	if got := CurrentLocale().ID; got != old.ID {
		t.Fatalf("CurrentLocale() changed to %q on a failed lookup", got)
	}
	if w.layoutPending() {
		t.Fatal("a failed lookup must not request a redraw")
	}

	if err := SetLocaleID("de-DE"); err != nil {
		t.Fatalf("SetLocaleID(de-DE) error = %v", err)
	}
	if got := CurrentLocale().ID; got != "de-DE" {
		t.Fatalf("CurrentLocale().ID = %q, want de-DE", got)
	}
	if !w.layoutPending() {
		t.Fatal("SetLocaleID must request a redraw")
	}
}

func TestLocaleCopiesAreIndependent(t *testing.T) {
	old := CurrentLocale()
	defer func() { SetLocale(old) }()

	// Mutating a LocaleGet result must not corrupt the registry.
	first, ok := LocaleGet("de-DE")
	if !ok {
		t.Fatal("de-DE not registered")
	}
	first.StrOK = "MUTATED"
	first = first.WithTranslations(map[string]string{"k": "v"})
	first.Number.GroupSizes[0] = 99
	second, ok := LocaleGet("de-DE")
	if !ok {
		t.Fatal("de-DE not registered")
	}
	if second.StrOK == "MUTATED" {
		t.Error("LocaleGet shares string state with the registry")
	}
	if got := second.T("k"); got != "k" {
		t.Error("LocaleGet shares the translations map with the registry")
	}
	if second.Number.GroupSizes[0] == 99 {
		t.Error("LocaleGet shares GroupSizes with the registry")
	}

	// Mutating CurrentLocale's result must not corrupt the global.
	cur := CurrentLocale()
	cur.StrCancel = "MUTATED"
	if CurrentLocale().StrCancel == "MUTATED" {
		t.Error("CurrentLocale shares state with the global")
	}

	// Nor does changing the value given to SetLocale.
	src := LocaleEnUS
	SetLocale(src)
	src.StrOK = "MUTATED"
	if CurrentLocale().StrOK == "MUTATED" {
		t.Error("SetLocale aliases the caller's struct")
	}
}

func TestLocaleConcurrentAccess(t *testing.T) {
	old := CurrentLocale()
	defer func() { SetLocale(old) }()

	done := make(chan bool)
	for range 4 {
		go func() {
			for range 25 {
				SetLocale(LocaleDeDE)
				_ = CurrentLocale()
				_ = CurrentLocale().T("missing")
				_ = LocaleRegisteredNames()
			}
			done <- true
		}()
	}
	for range 4 {
		<-done
	}
}

// A hand-built global locale may carry TextDir Auto; readers resolve
// it to LTR so no caller handles a third case.
func TestActiveTextDirAutoResolvesLTR(t *testing.T) {
	saved := CurrentLocale()
	t.Cleanup(func() { SetLocale(saved) })
	SetLocale(Locale{TextDir: TextDirAuto})
	if got := effectiveTextDir(&Shape{}); got != TextDirLTR {
		t.Fatalf("effectiveTextDir = %d, want LTR", got)
	}
}
