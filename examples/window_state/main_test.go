package main

import (
	"image"
	"slices"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func newTestWindow(t *testing.T) *gui.Window {
	t.Helper()
	gui.SetTheme(gui.ThemeDark)
	return gui.NewTestWindow(t, gui.WindowCfg{State: &App{}, Width: 520, Height: 300})
}

func TestMainViewNoPanic(t *testing.T) {
	w := newTestWindow(t)
	_ = mainView(w).GenerateLayout(w)
}

// The labels follow the getters, so they stay right when the user
// changes the state through the OS.
func TestViewFollowsState(t *testing.T) {
	w := newTestWindow(t)
	gui.DispatchWindowState(w, true, true)
	if !w.IsMaximized() || !w.IsFullscreen() {
		t.Fatal("dispatch did not reach the getters")
	}
	_ = mainView(w).GenerateLayout(w)
}

// Every request is a no-op with a nil native platform.
func TestRequestsWithoutPlatform(t *testing.T) {
	w := newTestWindow(t)
	w.Minimize()
	w.Maximize()
	w.Restore()
	w.SetFullscreen(true)
	w.SetWindowSize(640, 420)
	moveWindow(w)
}

// Each row has its label and value side by side, and the values line up in one
// column. Checked on the arranged frame: a Column has the same cells.
func TestReadoutIsATwoColumnGrid(t *testing.T) {
	w := newTestWindow(t)
	root := w.TestRender(mainView)
	grid, ok := root.FindByID(gui.ScopeID(stateScope, "info"))
	if !ok {
		t.Fatal("no readout grid")
	}
	rows := infoRows(w)
	cells := grid.Children
	if len(cells) != 2*len(rows) {
		t.Fatalf("grid has %d cells, want %d", len(cells), 2*len(rows))
	}
	valueX := cells[1].Shape.X
	for i := 0; i < len(cells); i += 2 {
		label, value := cells[i].Shape, cells[i+1].Shape
		name := rows[i/2][0]
		if label.Y != value.Y {
			t.Errorf("%s: label y %v, value y %v", name, label.Y, value.Y)
		}
		if value.X != valueX || value.X < label.X+label.Width {
			t.Errorf("%s: value x %v, want %v, right of the label", name,
				value.X, valueX)
		}
	}
	// With no native platform, one row says so for the whole monitor.
	want := [2]string{"Screen", "not reported here"}
	if rows[len(rows)-1] != want {
		t.Errorf("last row = %v, want %v", rows[len(rows)-1], want)
	}
}

// Wayland has no work area: the empty rect must not read as a size of zero.
func TestAreaText(t *testing.T) {
	for r, want := range map[image.Rectangle]string{
		{}:                         "not reported",
		image.Rect(0, 0, 800, 600): "800 × 600",
	} {
		if got := areaText(r); got != want {
			t.Errorf("areaText(%v) = %q, want %q", r, got, want)
		}
	}
}

// An empty field says so, and does not borrow another field's value.
func TestMonitorRows(t *testing.T) {
	got := monitorRows(gui.Screen{Connector: "DP-1", Maker: "DEL"})
	want := [][2]string{
		{"Monitor", "not reported"},
		{"Connector", "DP-1"},
		{"Maker", "DEL"},
		{"Model", "not reported"},
		{"Serial", "not reported"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("monitorRows = %v, want %v", got, want)
	}
}
