package main

import (
	"encoding/json"
	"io/fs"
	"reflect"
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// keepLocale puts the active locale back when the test ends. The
// locale is global, so a test that switches it would leak into the
// tests that run after it.
func keepLocale(t *testing.T) {
	t.Helper()
	saved := gui.CurrentLocale()
	t.Cleanup(func() { gui.SetLocale(saved) })
}

// localePageWindow renders the showcase at the Locale page, with the
// showcase locale files registered.
func localePageWindow(t *testing.T) *gui.Window {
	t.Helper()
	loadEmbeddedLocales()
	app := newShowcaseApp()
	app.SelectedGroup = groupApp
	app.SelectedComponent = "locale"
	w := gui.NewTestWindow(t, gui.WindowCfg{State: app, Width: 950, Height: 1400})
	w.TestRender(mainView)
	w.TestRender(nil)
	return w
}

// The showcase locale files replace the registered presets while
// the example runs, so each must translate every widget string the
// preset does. Each value is prefixed with a marker, so a field
// still holding its en-US default names the missing key, and a
// blank value is caught behind the marker.
func TestShowcaseLocalesTranslateEveryString(t *testing.T) {
	const marker = "marker:"
	names, globErr := fs.Glob(showcaseFS, "locales/*.json")
	if globErr != nil || len(names) == 0 {
		t.Fatalf("no showcase locales: %v", globErr)
	}
	for _, name := range names {
		data, err := showcaseFS.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err = json.Unmarshal(data, &doc); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		strs, _ := doc["strings"].(map[string]any)
		for k, val := range strs {
			s, _ := val.(string)
			strs[k] = marker + s
		}
		marked, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		locale, err := gui.LocaleParse(string(marked))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		v := reflect.ValueOf(locale)
		for i := range v.NumField() {
			f := v.Type().Field(i)
			if !strings.HasPrefix(f.Name, "Str") || f.Type.Kind() != reflect.String {
				continue
			}
			got := v.Field(i).String()
			s, ok := strings.CutPrefix(got, marker)
			if !ok {
				t.Errorf("%s: no string for %s, falls back to %q",
					name, f.Name, got)
			} else if strings.TrimSpace(s) == "" {
				t.Errorf("%s: blank string %q for %s", name, s, f.Name)
			}
		}
	}
}

// The page lays out clean in every locale the showcase cycles,
// right-to-left Arabic included.
func TestLocalePageNoFindings(t *testing.T) {
	keepLocale(t)
	for idx, id := range showcaseLocaleIDs {
		w := localePageWindow(t)
		setShowcaseLocale(w, idx)
		w.TestRender(mainView)
		w.TestRender(nil)
		if found := w.TestFindings(gui.DebugAll); len(found) > 0 {
			t.Fatalf("%s findings:\n%v", id, found)
		}
	}
}

// A pick in the page's own switch sets the locale and moves the
// catalog button with it: both read LocaleIndex.
func TestLocalePageSwitchSetsLocale(t *testing.T) {
	keepLocale(t)
	w := localePageWindow(t)
	for idx, id := range showcaseLocaleIDs {
		opt := gui.ScopeIDN(gui.ScopeID("detail", localeSwitchID), "opt", idx)
		if err := w.TestClick(opt); err != nil {
			t.Fatalf("TestClick %s: %v", opt, err)
		}
		if got := appState(w).LocaleIndex; got != idx {
			t.Fatalf("LocaleIndex = %d after a click on %s, want %d", got, id, idx)
		}
		if got := gui.CurrentLocale().ID; got != id {
			t.Fatalf("locale = %q after a click on %s, want %q", got, id, id)
		}
		w.TestRender(mainView)
		w.TestRender(nil)
	}
}

// The catalog button steps to the next locale and wraps at the end.
func TestCatalogLocaleButtonCycles(t *testing.T) {
	keepLocale(t)
	w := localePageWindow(t)
	button := gui.ScopeID(catalogScopeID, localeButtonID)
	for step := 1; step <= len(showcaseLocaleIDs); step++ {
		if err := w.TestClick(button); err != nil {
			t.Fatalf("TestClick %s: %v", button, err)
		}
		want := step % len(showcaseLocaleIDs)
		if got := appState(w).LocaleIndex; got != want {
			t.Fatalf("LocaleIndex = %d after %d clicks, want %d", got, step, want)
		}
		if got, wantID := gui.CurrentLocale().ID, showcaseLocaleIDs[want]; got != wantID {
			t.Fatalf("locale = %q after %d clicks, want %q", got, step, wantID)
		}
		w.TestRender(mainView)
		w.TestRender(nil)
	}
}

// An index outside the list changes nothing.
func TestSetShowcaseLocaleOutOfRange(t *testing.T) {
	keepLocale(t)
	w := localePageWindow(t)
	before := gui.CurrentLocale().ID
	for _, idx := range []int{-1, len(showcaseLocaleIDs)} {
		setShowcaseLocale(w, idx)
		if got := appState(w).LocaleIndex; got != 0 {
			t.Fatalf("LocaleIndex = %d after index %d, want 0", got, idx)
		}
		if got := gui.CurrentLocale().ID; got != before {
			t.Fatalf("locale = %q after index %d, want %q", got, idx, before)
		}
	}
}

// Every translated locale has every key the page looks up. A key
// missing from a file shows as English, which looks like a bug in
// the page and not in the file.
func TestLocaleTranslationsComplete(t *testing.T) {
	loadEmbeddedLocales()
	for _, id := range showcaseLocaleIDs {
		if id == "en-US" {
			// The keys are the English text: en-US needs no block.
			continue
		}
		locale, ok := gui.LocaleGet(id)
		if !ok {
			t.Fatalf("locale %s is not registered", id)
		}
		for _, key := range localeTranslationKeys {
			// Every translation differs from its English key, so a
			// key that comes back as itself has no entry.
			if got := locale.T(key); got == key || got == "" {
				t.Errorf("%s has no translation for %q", id, key)
			}
		}
	}
}

// The button's accessible label names the locale it is on now, and
// its tooltip points at the page that shows what it changes.
func TestLocaleButtonLabels(t *testing.T) {
	for idx, id := range showcaseLocaleIDs {
		if got := localeButtonA11YLabel(idx); !strings.Contains(got, id) {
			t.Errorf("A11Y label %q does not name %s", got, id)
		}
	}
	// An index outside the list falls back to en-US, the same as
	// localeLabel, and does not panic.
	for _, idx := range []int{-1, len(showcaseLocaleIDs)} {
		if got := localeButtonA11YLabel(idx); !strings.Contains(got, "en-US") {
			t.Errorf("A11Y label %q for index %d, want en-US", got, idx)
		}
	}
	if !strings.Contains(localeButtonTooltip, "App & Window") {
		t.Errorf("tooltip %q does not point at the Locale page", localeButtonTooltip)
	}
}

// A switch keeps the number of the page's input and shows it in the
// new locale, also when the app holds no committed value.
func TestLocalePageNumberSurvivesSwitch(t *testing.T) {
	keepLocale(t)
	for _, value := range []gui.Opt[float64]{gui.Some(1234567.5), {}} {
		setLocaleByID(t, "en-US")
		w := localePageWindow(t)
		appState(w).LocaleNumValue = value
		for _, step := range []struct {
			idx  int
			want string
		}{{1, "1.234.567,50"}, {0, "1,234,567.50"}} {
			setShowcaseLocale(w, step.idx)
			if !showsText(w.TestRender(nil), step.want) {
				t.Errorf("locale %s: the input does not show %q", showcaseLocaleIDs[step.idx], step.want)
			}
		}
	}
}

// A page that first opens in German writes its numbers the German way.
func TestNumericPageOpensInLocale(t *testing.T) {
	keepLocale(t)
	setLocaleByID(t, "de-DE")
	w := localePageWindow(t)
	app := appState(w)
	app.SelectedGroup, app.SelectedComponent = groupEntry, "numeric_input"
	w.TestRender(mainView)
	layout := w.TestRender(nil)
	for _, want := range []string{"1,234.50", "1.234,50", "$1.234,50", "12,50%"} {
		if !showsText(layout, want) {
			t.Errorf("the page does not show %q", want)
		}
	}
}

func setLocaleByID(t *testing.T, id string) {
	t.Helper()
	if err := gui.SetLocaleID(id); err != nil {
		t.Fatal(err)
	}
}

func showsText(l *gui.Layout, want string) bool {
	if l.Shape != nil && l.Shape.TC != nil && l.Shape.TC.Text == want {
		return true
	}
	for i := range l.Children {
		if showsText(&l.Children[i], want) {
			return true
		}
	}
	return false
}

// The switch marks the locale the page shows, even when the locale
// was set some other way and LocaleIndex is stale.
func TestLocalePageSwitchMarksActiveLocale(t *testing.T) {
	keepLocale(t)
	w := localePageWindow(t)
	de, ok := gui.LocaleGet("de-DE")
	if !ok {
		t.Fatal("de-DE is not registered")
	}
	gui.SetLocale(de) // LocaleIndex stays 0 (en-US)
	layout := w.TestRender(mainView)
	for idx, id := range showcaseLocaleIDs {
		opt := gui.ScopeIDN(gui.ScopeID("detail", localeSwitchID), "opt", idx)
		seg, found := layout.FindByID(opt)
		if !found {
			t.Fatalf("segment %s not found", opt)
		}
		selected := seg.Shape.A11YState == gui.AccessStateSelected
		if selected != (id == "de-DE") {
			t.Errorf("%s selected = %v, want %v", id, selected, id == "de-DE")
		}
	}
}

// The page's number input reads the active locale's separators: in
// de-DE, "2.000,5" is two thousand and a half.
func TestLocalePageNumberParsesActiveLocale(t *testing.T) {
	keepLocale(t)
	w := localePageWindow(t)
	setShowcaseLocale(w, 1) // de-DE
	app := appState(w)
	app.LocaleNumValue = gui.Opt[float64]{}
	app.LocaleNumText = ""
	w.TestRender(mainView)
	w.TestRender(nil)

	ids := w.ResolveID("showcase-locale-number")
	if len(ids) == 0 {
		t.Fatal("number input not found")
	}
	if err := w.TestType(ids[0], "2.000,5"); err != nil {
		t.Fatalf("TestType: %v", err)
	}
	if err := w.TestKey(ids[0], gui.KeyEnter, gui.ModNone); err != nil {
		t.Fatalf("TestKey: %v", err)
	}
	v, ok := app.LocaleNumValue.Value()
	if !ok || v != 2000.5 {
		t.Fatalf("LocaleNumValue = %v (set %v), want 2000.5", v, ok)
	}
}
