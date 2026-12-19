package main

import (
	"slices"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// The custom-row Listbox demo (#1583) builds, selects and reorders
// through the list's own keys, and the debug checks find nothing wrong.
func TestListboxDemoCustomRows(t *testing.T) {
	app := newShowcaseApp()
	app.SelectedGroup = groupChoices
	app.SelectedComponent = "listbox"
	w := gui.NewTestWindow(t, gui.WindowCfg{State: app, Width: 950, Height: 900})
	w.TestRender(mainView)
	w.TestRender(nil)

	ids := w.ResolveID("listbox-cards")
	if len(ids) != 1 {
		t.Fatalf("ResolveID(listbox-cards) = %q, want one match", ids)
	}
	id := ids[0]

	// Enter selects the highlighted first row; Down then Space adds the
	// second, because the list is Multiple.
	for _, k := range []gui.KeyCode{gui.KeyEnter, gui.KeyDown, gui.KeySpace} {
		if err := w.TestKey(id, k, 0); err != nil {
			t.Fatalf("TestKey: %v", err)
		}
		w.TestRender(nil)
	}
	if want := []string{"inbox", "drafts"}; !slices.Equal(app.ListboxCardsSelected, want) {
		t.Errorf("selected = %q, want %q", app.ListboxCardsSelected, want)
	}

	// Alt+Down moves the focused row (drafts) one place down.
	if err := w.TestKey(id, gui.KeyDown, gui.ModAlt); err != nil {
		t.Fatalf("TestKey: %v", err)
	}
	w.TestRender(nil)
	got := dragListIDs(app.ListboxCards)
	if want := []string{"inbox", "sent", "drafts", "archive", "trash"}; !slices.Equal(got, want) {
		t.Errorf("order = %q, want %q", got, want)
	}
	if f := w.TestFindings(gui.DebugAll); len(f) != 0 {
		t.Errorf("debug findings: %q", f)
	}
}
