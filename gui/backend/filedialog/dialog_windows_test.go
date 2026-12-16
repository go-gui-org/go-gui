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
	for _, c := range []struct {
		loc  gui.Locale
		want string
	}{
		{gui.LocaleEnUS, "Files (*.txt, *.md)\x00*.txt;*.md\x00\x00"},
		{gui.LocaleDeDE, "Dateien (*.txt, *.md)\x00*.txt;*.md\x00\x00"},
	} {
		gui.SetLocale(c.loc)
		n := len(utf16.Encode([]rune(c.want)))
		got := string(utf16.Decode(unsafe.Slice(buildFilter([]string{"txt", "md"}), n)))
		if got != c.want {
			t.Errorf("%s: filter = %q, want %q", c.loc.ID, got, c.want)
		}
	}
	if buildFilter(nil) != nil {
		t.Error("no extensions gave a filter")
	}
}
