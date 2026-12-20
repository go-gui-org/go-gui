package main

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func gridPageWindow(t *testing.T) *gui.Window {
	t.Helper()
	app := newShowcaseApp()
	app.SelectedGroup = groupLayout
	app.SelectedComponent = "grid"
	w := gui.NewTestWindow(t, gui.WindowCfg{State: app, Width: 950, Height: 1200})
	w.TestRender(mainView)
	w.TestRender(nil)
	return w
}

func TestGridPageNoFindings(t *testing.T) {
	w := gridPageWindow(t)
	if found := w.TestFindings(gui.DebugAll); len(found) > 0 {
		t.Fatalf("findings:\n%v", found)
	}
}

// The Fixed, Fit and Fill columns of the demo sit side by side: the Fill
// column starts where the Fit column ends, and the heading spans all of
// them.
func TestGridPageTracks(t *testing.T) {
	w := gridPageWindow(t)
	shapeOf := func(leaf string) *gui.Shape {
		id := gui.ScopeID("detail", "grid-tracks", leaf)
		ly, ok := w.TestRender(nil).FindByID(id)
		if !ok {
			t.Fatalf("%q not found", id)
		}
		return ly.Shape
	}
	head, fixed, fit, fill := shapeOf("head"), shapeOf("fixed"), shapeOf("fit"), shapeOf("fill")
	if fit.X <= fixed.X || fill.X <= fit.X {
		t.Errorf("columns at x=%.0f, %.0f, %.0f, want increasing", fixed.X, fit.X, fill.X)
	}
	if got := fill.X + fill.Width; got != head.X+head.Width {
		t.Errorf("fill column ends at %.0f, heading at %.0f, want the same", got, head.X+head.Width)
	}
}
