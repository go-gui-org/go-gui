package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui/backend/soft"
)

// Every catalog entry must show up in the help text, so an agent can
// read the valid names from -h alone.
func TestUsageListsEveryComponent(t *testing.T) {
	var buf bytes.Buffer
	writeUsage(&buf)
	out := buf.String()
	// Check only the list: the example line also names "button", so a
	// dropped button entry would pass a whole-text check.
	_, list, ok := strings.Cut(out, "Valid component names")
	if !ok {
		t.Fatal("usage has no component list")
	}
	// Match whole words: "input" is a substring of "input_date", so a
	// plain Contains would pass for a dropped entry.
	words := map[string]bool{}
	for f := range strings.FieldsSeq(list) {
		words[f] = true
	}
	for _, e := range demoEntries {
		if !words[e.ID] {
			t.Errorf("usage does not list component %q", e.ID)
		}
	}
	if !strings.Contains(out, "-component") {
		t.Error("usage does not mention -component")
	}
}

func TestCheckComponent(t *testing.T) {
	if err := checkComponent(""); err != nil {
		t.Errorf("empty name is the default and must pass: %v", err)
	}
	if err := checkComponent("input"); err != nil {
		t.Errorf("input is a real component: %v", err)
	}
	err := checkComponent("no_such_thing")
	if err == nil {
		t.Fatal("unknown component must fail")
	}
	// The error names the bad value and points at the valid list.
	if !strings.Contains(err.Error(), "no_such_thing") ||
		!strings.Contains(err.Error(), "input") {
		t.Errorf("error lacks the bad name or the valid list: %v", err)
	}
}

func TestSelectComponent(t *testing.T) {
	app := newShowcaseApp()
	// Start in a group that does not hold "input", so the reset is real.
	app.SelectedGroup = groupActions
	selectComponent(app, "input")
	if app.SelectedComponent != "input" || app.SelectedGroup != groupAll {
		t.Fatalf("got component %q group %q", app.SelectedComponent, app.SelectedGroup)
	}
	if !hasEntry(filteredEntries(app), "input") {
		t.Fatal("input is not in the filtered catalog")
	}
}

// -component with -screenshot renders frames the way main does. The
// selected row must sit inside the catalog list in the saved frame, not
// off-screen where the first frame's estimated row height put it.
func TestScreenshotShowsSelectedCatalogRow(t *testing.T) {
	w := newShowcaseWindow("tree")
	// NewWindow registers w in the global window set and the soft
	// renderer gives it a text system. Free both on every exit, t.Fatal
	// included.
	t.Cleanup(w.WindowCleanup)
	t.Cleanup(func() { soft.Release(w) })
	for range screenshotWarmFrames {
		if _, err := soft.RenderToImage(w, 2); err != nil {
			t.Fatal(err)
		}
	}
	assertRowVisible(t, w.TestRender(nil), "tree")
}
