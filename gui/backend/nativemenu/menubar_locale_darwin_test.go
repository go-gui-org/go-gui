//go:build darwin && !ios

package nativemenu

import (
	"slices"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/go-gui-org/go-gui/gui"
)

func useLocale(t *testing.T, l gui.Locale) {
	t.Helper()
	saved := gui.CurrentLocale()
	gui.SetLocale(l)
	t.Cleanup(func() { gui.SetLocale(saved) })
}

// allTitles lists the titles of every menu and item under menu.
func allTitles(menu objc.ID) []string {
	out := []string{goStr(menu.Send(sel("title")))}
	for i := range objc.Send[int](menu, sel("numberOfItems")) {
		it := item(menu, i)
		out = append(out, goStr(it.Send(sel("title"))))
		if sub := it.Send(sel("submenu")); sub != 0 {
			out = append(out, allTitles(sub)...)
		}
	}
	return out
}

var localeTestCfg = gui.NativeMenubarCfg{
	AppName: "App", IncludeEditMenu: true, IncludeWindowMenu: true,
	Menus: []gui.NativeMenuCfg{
		{Title: "File", Items: []gui.NativeMenuItemCfg{{ID: "new", Text: "New"}}},
		{Title: "Hilfe"},
	},
}

// A menubar built in German, and one built in English and then given the
// German titles, read the same (#1567). The app's own menus keep theirs.
// Undo and Redo stay as they are: macOS names them when the menu opens.
func TestMenubarFollowsLocale(t *testing.T) {
	want := []string{
		"", "App", "App", "Über App", "", "App beenden",
		"File", "File", "New",
		"Bearbeiten", "Bearbeiten", "Undo", "Redo", "",
		"Ausschneiden", "Kopieren", "Einfügen", "", "Alles auswählen",
		"Fenster", "Fenster", "Schließen", "Im Dock ablegen", "Zoomen", "",
		"Alle nach vorne bringen",
		"Hilfe", "Hilfe",
	}
	withPool(t, func() {
		useLocale(t, gui.LocaleDeDE)
		german := buildMenubar(localeTestCfg)
		if got := allTitles(german.bar); !slices.Equal(got, want) {
			t.Errorf("built in German:\n got %q\nwant %q", got, want)
		}

		// Built in English, the Window menu goes last: "Hilfe" is not the
		// English word. Only the titles are compared, so drop that menu.
		cfg := localeTestCfg
		cfg.Menus = cfg.Menus[:1]
		gui.SetLocale(gui.LocaleEnUS)
		switched := buildMenubar(cfg)
		if got := allTitles(switched.bar); !slices.Contains(got, "Quit App") ||
			!slices.Contains(got, "Select All") {
			t.Fatalf("built in English: %q", got)
		}
		de := gui.LocaleDeDE
		switched.setTitles(&de)
		if got := allTitles(switched.bar); !slices.Equal(got, want[:len(want)-2]) {
			t.Errorf("switched to German:\n got %q\nwant %q", got, want[:len(want)-2])
		}
	})
}

// An app whose name is the locale's word for Help: its app menu is not the
// Help menu, so it stays first.
func TestWindowMenuAppNamedHelp(t *testing.T) {
	withPool(t, func() {
		useLocale(t, gui.LocaleDeDE)
		m := buildMenubar(gui.NativeMenubarCfg{
			AppName: "Hilfe", IncludeWindowMenu: true,
			Menus: []gui.NativeMenuCfg{{Title: "File"}, {Title: "Hilfe"}},
		})
		want := []string{"Hilfe", "File", "Fenster", "Hilfe"}
		if got := titles(m.bar); !slices.Equal(got, want) {
			t.Errorf("menubar = %q, want %q", got, want)
		}
	})
}

// The items that macOS adds are removed from the Edit menu also when its
// title is not "Edit".
func TestStripSystemEditItemsTranslated(t *testing.T) {
	withPool(t, func() {
		useLocale(t, gui.LocaleDeDE)
		m := buildMenubar(gui.NativeMenubarCfg{AppName: "App", IncludeEditMenu: true})
		n := objc.Send[int](m.edit, sel("numberOfItems"))
		m.edit.Send(sel("addItem:"), newItem("AutoFill", 0, ""))
		stripSystemEditItems(m.bar, m.edit)
		if got := objc.Send[int](m.edit, sel("numberOfItems")); got != n {
			t.Errorf("Edit menu has %d items, want %d: %q", got, n, titles(m.edit))
		}
	})
}

func TestWithAppName(t *testing.T) {
	t.Parallel()
	for _, c := range [][3]string{
		{"Quit %s", "App", "Quit App"},
		{"%s beenden", "App", "App beenden"},
		{"Quit", "App", "Quit"},
		{"Quit %s", "100%s", "Quit 100%s"},
	} {
		if got := withAppName(c[0], c[1]); got != c[2] {
			t.Errorf("withAppName(%q, %q) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
}
