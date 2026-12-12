package main

import (
	"os"
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func newTestWindow(t *testing.T, app *App) *gui.Window {
	t.Helper()
	gui.SetTheme(gui.ThemeDark)
	w := gui.NewTestWindow(t, gui.WindowCfg{State: app, Width: 480, Height: 320})
	w.TestRender(mainView)
	return w
}

func TestMainViewNoPanic(t *testing.T) {
	w := newTestWindow(t, &App{})
	if dups := w.TestDuplicateIDs(); len(dups) != 0 {
		t.Fatalf("duplicate IDs: %v", dups)
	}
}

// A click on a toolbar button flips its field; a second click flips it
// back. The app owns the state.
func TestToolbarTogglesState(t *testing.T) {
	app := &App{}
	w := newTestWindow(t, app)
	id := gui.ScopeID("format", "italic")
	for i, want := range []bool{true, false} {
		if err := w.TestClick(id); err != nil {
			t.Fatalf("click %d: %v", i, err)
		}
		w.TestRender(nil)
		if app.Italic != want {
			t.Fatalf("after click %d: Italic = %v, want %v", i, app.Italic, want)
		}
	}
}

func TestWrapAndApply(t *testing.T) {
	app := &App{}
	w := newTestWindow(t, app)
	if err := w.TestClick("wrap"); err != nil {
		t.Fatal(err)
	}
	if err := w.TestClick("apply"); err != nil {
		t.Fatal(err)
	}
	if !app.WrapLines || app.Applied != 1 {
		t.Fatalf("WrapLines = %v, Applied = %d", app.WrapLines, app.Applied)
	}
}

// The README quotes the format-toolbar snippet byte for byte.
func TestReadmeQuotesSnippet(t *testing.T) {
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	const begin = "// doc:snippet-begin format-toolbar\n"
	const end = "// doc:snippet-end format-toolbar"
	s := string(src)
	i := strings.Index(s, begin)
	j := strings.Index(s, end)
	if i < 0 || j < i {
		t.Fatal("snippet markers not found in main.go")
	}
	snippet := strings.TrimSpace(s[i+len(begin) : j])
	if !strings.Contains(string(readme), snippet) {
		t.Error("README.md does not quote the format-toolbar snippet")
	}
}
