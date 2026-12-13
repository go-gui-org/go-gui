package main

import (
	"slices"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// selectDemoWindow renders the showcase at the Select page.
func selectDemoWindow(t *testing.T, app *ShowcaseApp) *gui.Window {
	t.Helper()
	app.SelectedGroup = groupChoices
	app.SelectedComponent = "select"
	w := gui.NewTestWindow(t, gui.WindowCfg{State: app, Width: 950, Height: 900})
	w.TestRender(mainView)
	w.TestRender(nil)
	return w
}

// selectDemoPickFirst opens the select with the leaf ID and picks the
// option it highlights first, the way a keyboard user does: Enter opens,
// Enter picks.
func selectDemoPickFirst(t *testing.T, w *gui.Window, leaf string) {
	t.Helper()
	ids := w.ResolveID(leaf)
	if len(ids) != 1 {
		t.Fatalf("ResolveID(%s) = %q, want one match", leaf, ids)
	}
	for range 2 {
		if err := w.TestKey(ids[0], gui.KeyEnter, 0); err != nil {
			t.Fatalf("TestKey(%s): %v", leaf, err)
		}
		w.TestRender(nil)
	}
}

// The single and the multi select each keep their own selection. A pick
// in one does not show up in the other (#1523).
func TestSelectDemoSingleAndMultiAreIndependent(t *testing.T) {
	app := newShowcaseApp()
	w := selectDemoWindow(t, app)

	selectDemoPickFirst(t, w, "select-single")
	if want := []string{"go"}; !slices.Equal(app.SelectValue, want) {
		t.Fatalf("single = %q, want %q", app.SelectValue, want)
	}
	if len(app.SelectMultiValue) != 0 {
		t.Errorf("multi = %q after a pick in the single select, want empty",
			app.SelectMultiValue)
	}

	selectDemoPickFirst(t, w, "select-multi")
	if want := []string{"go"}; !slices.Equal(app.SelectMultiValue, want) {
		t.Errorf("multi = %q, want %q", app.SelectMultiValue, want)
	}
	if want := []string{"go"}; !slices.Equal(app.SelectValue, want) {
		t.Errorf("single = %q after a pick in the multi select, want %q",
			app.SelectValue, want)
	}
}
