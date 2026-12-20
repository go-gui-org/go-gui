package main

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func newWindow(t *testing.T, width, height int) *gui.Window {
	t.Helper()
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State:  newApp(),
		Width:  width,
		Height: height,
	})
	w.TestRender(mainView)
	return w
}

// shape returns the arranged shape with the given effective ID.
func shape(t *testing.T, w *gui.Window, id string) *gui.Shape {
	t.Helper()
	ly, ok := w.TestRender(nil).FindByID(id)
	if !ok {
		t.Fatalf("%q not found", id)
	}
	return ly.Shape
}

func TestMainViewNoFindings(t *testing.T) {
	w := newWindow(t, 520, 460)
	if found := w.TestFindings(gui.DebugAll); len(found) > 0 {
		t.Fatalf("findings:\n%v", found)
	}
}

// The fields start at one x, because the first column is as wide as the
// longest label, and they are as wide as the Fill column leaves.
func TestFormFieldsLineUp(t *testing.T) {
	w := newWindow(t, 520, 460)
	first := shape(t, w, gui.ScopeID("form", fieldIDs[0]))
	if first.Width < 100 {
		t.Fatalf("field is %.0f wide, want the Fill column", first.Width)
	}
	for _, id := range fieldIDs[1:] {
		f := shape(t, w, gui.ScopeID("form", id))
		if f.X != first.X || f.Width != first.Width {
			t.Errorf("%s at x=%.0f w=%.0f, want x=%.0f w=%.0f",
				id, f.X, f.Width, first.X, first.Width)
		}
	}
}

// A wider window gives the Fill column the extra width, and the fields
// stay lined up.
func TestFormFollowsWindowWidth(t *testing.T) {
	narrow := shape(t, newWindow(t, 520, 460), gui.ScopeID("form", "name")).Width
	wide := shape(t, newWindow(t, 720, 460), gui.ScopeID("form", "name")).Width
	if got := wide - narrow; got < 199 || got > 201 {
		t.Errorf("field grew by %.0f, want 200", got)
	}
}

// UniformGrid: every cell is the same size, so the tiles step by one
// cell, and the blank first cell moves the first tile to column 1.
func TestBoardCellsAreEqual(t *testing.T) {
	w := newWindow(t, 520, 460)
	board := shape(t, w, "board")
	x := func(i int) float32 {
		return shape(t, w, gui.ScopeID("board", "tile"+string(rune('0'+i)))).X
	}
	if x(2) != board.X {
		t.Errorf("tile2 at x=%.0f, want the start of the second row (%.0f)", x(2), board.X)
	}
	if x(3) != x(0) {
		t.Errorf("tile3 at x=%.0f, want the column of tile0 (%.0f)", x(3), x(0))
	}
	if a, b := x(1)-x(0), x(4)-x(3); a != b || a <= 0 {
		t.Errorf("column steps %.0f and %.0f, want equal and positive", a, b)
	}
}
