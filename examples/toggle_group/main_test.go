package main

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func newTestWindow(t *testing.T, app *App) *gui.Window {
	t.Helper()
	gui.SetTheme(gui.ThemeDark)
	w := gui.NewTestWindow(t, gui.WindowCfg{State: app, Width: 520, Height: 420})
	w.TestRender(mainView)
	return w
}

func TestMainViewNoPanic(t *testing.T) {
	w := newTestWindow(t, &App{Align: "left"})
	if dups := w.TestDuplicateIDs(); len(dups) != 0 {
		t.Fatalf("duplicate IDs: %v", dups)
	}
	if f := w.TestFindings(gui.DebugAll); len(f) != 0 {
		t.Fatalf("findings: %v", f)
	}
}

// A click on an alignment option stores its value: single selection.
func TestAlignSelectsOne(t *testing.T) {
	app := &App{Align: "left"}
	w := newTestWindow(t, app)
	if err := w.TestClick(gui.ScopeIDN("align", "opt", 2)); err != nil {
		t.Fatal(err)
	}
	if app.Align != "right" {
		t.Fatalf("Align = %q, want right", app.Align)
	}
}

// A click on a switch adds its value; a second click removes it.
func TestNotifyFlipsValue(t *testing.T) {
	app := &App{Align: "left"}
	w := newTestWindow(t, app)
	id := gui.ScopeIDN("notify", "opt", 1)
	for i, want := range [][]string{{"push"}, {}} {
		if err := w.TestClick(id); err != nil {
			t.Fatalf("click %d: %v", i, err)
		}
		w.TestRender(nil)
		if !slices.Equal(app.Notify, want) {
			t.Fatalf("after click %d: Notify = %v, want %v", i, app.Notify, want)
		}
	}
}

// The checkbox options sit inside the Layout wrapper and keep the
// group's ID scope.
func TestToppingsLayoutKeepsScope(t *testing.T) {
	app := &App{Align: "left"}
	w := newTestWindow(t, app)
	if err := w.TestClick(gui.ScopeIDN("toppings", "opt", 4)); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(app.Toppings, []string{"basil"}) {
		t.Fatalf("Toppings = %v, want [basil]", app.Toppings)
	}
}

// The README quotes both snippets byte for byte.
func TestReadmeQuotesSnippets(t *testing.T) {
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"align-toolbar", "notify-group"} {
		begin := "// doc:snippet-begin " + name + "\n"
		end := "// doc:snippet-end " + name
		s := string(src)
		i := strings.Index(s, begin)
		j := strings.Index(s, end)
		if i < 0 || j < i {
			t.Fatalf("snippet %s: markers not found in main.go", name)
		}
		snippet := strings.TrimSpace(s[i+len(begin) : j])
		if !strings.Contains(string(readme), snippet) {
			t.Errorf("README.md does not quote the %s snippet", name)
		}
	}
}
