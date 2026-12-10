package main

import (
	"os"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// TestMain sets the theme once, before any test runs. SetTheme writes
// package-level style state that rendering reads, so calling it inside
// the parallel tests races with the other test's frames.
func TestMain(m *testing.M) {
	gui.SetTheme(gui.ThemeDark)
	os.Exit(m.Run())
}

func newTestWindow(t *testing.T) (*gui.Window, *App) {
	t.Helper()
	app := newApp()
	w := gui.NewTestWindow(t, gui.WindowCfg{State: app, Width: 760, Height: 480})
	w.TestRender(mainView)
	return w, app
}

func hasID(w *gui.Window, id string) bool {
	_, ok := w.TestRender(nil).FindByID(id)
	return ok
}

// Typing in the search field sets the grid's query, and the grid then
// shows only the matching rows. Clear empties it again.
func TestSearchFiltersRows(t *testing.T) {
	t.Parallel()
	w, app := newTestWindow(t)
	mina, alex := gui.ScopeID("people", "row", "6"), gui.ScopeID("people", "row", "0")
	if err := w.TestType("search", "mina"); err != nil {
		t.Fatal(err)
	}
	if app.Query.QuickFilter != "mina" {
		t.Fatalf("QuickFilter = %q, want %q", app.Query.QuickFilter, "mina")
	}
	if !hasID(w, mina) || hasID(w, alex) {
		t.Fatal("after the search the grid should show Mina's row only")
	}
	if err := w.TestClick("clear"); err != nil {
		t.Fatal(err)
	}
	if app.Query.QuickFilter != "" || !hasID(w, alex) {
		t.Fatal("Clear should empty the search and show every row")
	}
}

// A column switch hides and shows its column; the last shown column
// stays.
func TestColumnSwitches(t *testing.T) {
	t.Parallel()
	w, app := newTestWindow(t)
	team := gui.ScopeID("people", "header", "team")
	if err := w.TestClick(gui.ScopeID("columns", "team")); err != nil {
		t.Fatal(err)
	}
	if !app.Hidden["team"] || hasID(w, team) {
		t.Fatal("the Team switch should hide the Team column")
	}
	for _, id := range []string{"name", "city"} {
		if err := w.TestClick(gui.ScopeID("columns", id)); err != nil {
			t.Fatal(err)
		}
		w.TestRender(nil)
	}
	if app.Hidden["city"] {
		t.Fatalf("hidden = %v, want the last shown column kept", app.Hidden)
	}
	if err := w.TestClick(gui.ScopeID("columns", "team")); err != nil {
		t.Fatal(err)
	}
	if app.Hidden["team"] || !hasID(w, team) {
		t.Fatal("the Team switch should show the Team column again")
	}
}

// The Fixed header switch sets FreezeHeader, and neither setting leaves
// a layout finding.
func TestFixedHeaderSwitch(t *testing.T) {
	t.Parallel()
	w, app := newTestWindow(t)
	for _, want := range []bool{false, true} {
		if err := w.TestClick("freeze-header"); err != nil {
			t.Fatal(err)
		}
		if app.FreezeHeader != want {
			t.Fatalf("FreezeHeader = %v, want %v", app.FreezeHeader, want)
		}
		w.TestRender(nil)
		if found := w.TestFindings(gui.DebugAll); len(found) != 0 {
			t.Fatalf("FreezeHeader %v: findings: %v", want, found)
		}
	}
}
