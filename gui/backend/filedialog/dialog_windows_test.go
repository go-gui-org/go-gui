package filedialog

import (
	"testing"
	"unicode/utf16"
	"unsafe"

	"github.com/go-gui-org/go-gui/gui"
)

// The name of the file type filter follows the locale (#1567).
func TestBuildFilterFollowsLocale(t *testing.T) {
	saved := gui.CurrentLocale()
	t.Cleanup(func() { gui.SetLocale(saved) })
	exts := []string{"txt", "md"}
	for _, c := range []struct {
		loc  gui.Locale
		exts []string
		want string
	}{
		{gui.LocaleEnUS, exts, "Files (*.txt, *.md)\x00*.txt;*.md\x00\x00"},
		{gui.LocaleDeDE, exts, "Dateien (*.txt, *.md)\x00*.txt;*.md\x00\x00"},
		// Not nil: Windows needs a filter to resolve a shortcut (#1690).
		{gui.LocaleEnUS, nil, "All files\x00*.*\x00\x00"},
		{gui.LocaleDeDE, nil, gui.LocaleDeDE.StrAllFiles + "\x00*.*\x00\x00"},
	} {
		gui.SetLocale(c.loc)
		n := len(utf16.Encode([]rune(c.want)))
		got := string(utf16.Decode(unsafe.Slice(buildFilter(c.exts), n)))
		if got != c.want {
			t.Errorf("%s: filter = %q, want %q", c.loc.ID, got, c.want)
		}
	}
}
