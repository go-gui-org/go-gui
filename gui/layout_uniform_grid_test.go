package gui

import (
	"strings"
	"testing"
)

// Tests for UniformGrid (issue #1579). Cells use gbox, gfill and gfillMin
// from layout_grid_test.go.

func ugridCfg(c ContainerCfg, cols, rows, first int, content ...View) UniformGridCfg {
	c.ID = "g"
	c.Padding = PaddingNone
	c.SizeBorder = NoBorder
	if !c.Spacing.IsSet() {
		c.Spacing = NoSpacing
	}
	c.Content = content
	return UniformGridCfg{ContainerCfg: c, Columns: cols, Rows: rows, FirstColumn: first}
}

func TestUniformGridFitIsLargestChild(t *testing.T) {
	l := gridRender(t, 400, 300, UniformGrid(ugridCfg(
		ContainerCfg{Sizing: FitFit}, 2, 0, 0,
		gbox("a", 10, 10), gbox("b", 30, 20),
		gbox("c", 20, 5), gbox("d", 5, 5))))
	// Every column is 30 wide and every row 20 tall.
	gotRect(t, gshape(t, l, ""), "grid", 0, 0, 60, 40)
	gotRect(t, gshape(t, l, "a"), "a", 0, 0, 10, 10)
	gotRect(t, gshape(t, l, "b"), "b", 30, 0, 30, 20)
	gotRect(t, gshape(t, l, "c"), "c", 0, 20, 20, 5)
	gotRect(t, gshape(t, l, "d"), "d", 30, 20, 5, 5)
}

func TestUniformGridGapsCountInFitSize(t *testing.T) {
	cfg := ugridCfg(ContainerCfg{Sizing: FitFit, Spacing: SpacingPx(4)}, 2, 0, 0,
		gbox("a", 10, 10), gbox("b", 10, 10), gbox("c", 10, 10), gbox("d", 10, 10))
	cfg.RowSpacing = SpacingPx(1)
	l := gridRender(t, 400, 300, UniformGrid(cfg))
	gotRect(t, gshape(t, l, ""), "grid", 0, 0, 24, 21)
	gotRect(t, gshape(t, l, "d"), "d", 14, 11, 10, 10)
}

func TestUniformGridFillSplitsEvenly(t *testing.T) {
	l := gridRender(t, 400, 300, UniformGrid(ugridCfg(
		ContainerCfg{Sizing: FixedFit, Width: 100}, 2, 0, 0,
		gfill("a", 10), gfill("b", 10))))
	gotRect(t, gshape(t, l, "a"), "a", 0, 0, 50, 10)
	gotRect(t, gshape(t, l, "b"), "b", 50, 0, 50, 10)
}

func TestUniformGridShrinksTogetherToTheLargestFloor(t *testing.T) {
	mk := func(width float32) *Layout {
		return gridRender(t, 400, 300, UniformGrid(ugridCfg(
			ContainerCfg{Sizing: FixedFit, Width: width}, 2, 0, 0,
			gfillMin("a", 10, 10), gfillMin("b", 30, 10))))
	}
	// Both columns take the larger floor, 30, whatever the grid gives.
	l := mk(40)
	gotRect(t, gshape(t, l, "a"), "a", 0, 0, 30, 10)
	gotRect(t, gshape(t, l, "b"), "b", 30, 0, 30, 10)
	// Enough room: an even split.
	l = mk(100)
	gotRect(t, gshape(t, l, "b"), "b", 50, 0, 50, 10)
}

func TestUniformGridFirstColumn(t *testing.T) {
	l := gridRender(t, 400, 300, UniformGrid(ugridCfg(
		ContainerCfg{Sizing: FitFit}, 3, 0, 1,
		gbox("a", 10, 10), gbox("b", 10, 10), gbox("c", 10, 10), gbox("d", 10, 10))))
	gotRect(t, gshape(t, l, ""), "grid", 0, 0, 30, 20)
	gotRect(t, gshape(t, l, "a"), "a", 10, 0, 10, 10)
	gotRect(t, gshape(t, l, "c"), "c", 0, 10, 10, 10)
	gotRect(t, gshape(t, l, "d"), "d", 10, 10, 10, 10)
}

func TestUniformGridCountInference(t *testing.T) {
	five := func() []View {
		var v []View
		for _, id := range []string{"a", "b", "c", "d", "e"} {
			v = append(v, gbox(id, 10, 10))
		}
		return v
	}
	for _, tc := range []struct {
		name       string
		cols, rows int
		w, h       float32
	}{
		{"square", 0, 0, 30, 30},    // ceil(sqrt(5)) = 3: 3 columns and 3 rows, as WPF
		{"rows only", 0, 2, 30, 20}, // 5 children over 2 rows -> 3 columns
		{"cols only", 2, 0, 20, 30}, // 5 children over 2 columns -> 3 rows
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := ugridCfg(ContainerCfg{Sizing: FitFit}, tc.cols, tc.rows, 0, five()...)
			l := gridRender(t, 400, 300, UniformGrid(cfg))
			s := gshape(t, l, "")
			nearF(t, "grid.Width", s.Width, tc.w, 0.01)
			nearF(t, "grid.Height", s.Height, tc.h, 0.01)
		})
	}
}

func TestUniformGridHidesChildrenPastTheLastCell(t *testing.T) {
	buf := captureDebugMask(t, DebugSizing)
	l := gridRender(t, 400, 300, UniformGrid(ugridCfg(
		ContainerCfg{Sizing: FitFit}, 2, 1, 0,
		gbox("a", 10, 10), gbox("b", 10, 10), gbox("c", 10, 10))))
	gotRect(t, gshape(t, l, ""), "grid", 0, 0, 20, 10)
	if got := gshape(t, l, "c").shapeType; got != shapeNone {
		t.Errorf("hidden child shapeType = %v, want shapeNone", got)
	}
	if !strings.Contains(buf.String(), "have no cell") {
		t.Errorf("want a finding for the hidden child, got %q", buf.String())
	}
}

func TestUniformGridReportsGridCell(t *testing.T) {
	buf := captureDebugMask(t, DebugSizing)
	gridRender(t, 400, 300, UniformGrid(ugridCfg(
		ContainerCfg{Sizing: FitFit}, 2, 0, 0,
		GridCell(GridCellCfg{ColSpan: 2, Content: gbox("a", 10, 10)}),
		gbox("b", 10, 10))))
	if !strings.Contains(buf.String(), "GridCell has no effect") {
		t.Errorf("want a GridCell finding, got %q", buf.String())
	}
}

func TestUniformGridEmptyAndNil(t *testing.T) {
	l := gridRender(t, 400, 300, UniformGrid(ugridCfg(
		ContainerCfg{Sizing: FitFit}, 0, 0, 0)))
	gotRect(t, gshape(t, l, ""), "empty grid", 0, 0, 0, 0)

	l = gridRender(t, 400, 300, UniformGrid(ugridCfg(
		ContainerCfg{Sizing: FitFit}, 2, 0, 0, nil, gbox("a", 10, 10))))
	gotRect(t, gshape(t, l, "a"), "a", 0, 0, 10, 10)
}

func TestGridUniformCounts(t *testing.T) {
	for _, tc := range []struct {
		name                          string
		count, first, cols, rows      int
		wantCols, wantRows, wantFirst int
	}{
		{"both set", 5, 0, 2, 2, 2, 2, 0},
		{"rows from cols", 5, 0, 2, 0, 2, 3, 0},
		{"cols from rows", 5, 0, 0, 2, 3, 2, 0},
		{"square", 5, 0, 0, 0, 3, 3, 0},
		{"square exact", 4, 0, 0, 0, 2, 2, 0},
		{"first counts", 4, 2, 3, 0, 3, 2, 2},
		{"first past last column", 4, 3, 3, 0, 3, 2, 0},
		{"none", 0, 0, 0, 0, 1, 1, 0},
		{"negative", 3, -1, -2, -2, 2, 2, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, r, f := gridUniformCounts(tc.count, tc.first, tc.cols, tc.rows)
			if c != tc.wantCols || r != tc.wantRows || f != tc.wantFirst {
				t.Errorf("got cols=%d rows=%d first=%d, want %d %d %d",
					c, r, f, tc.wantCols, tc.wantRows, tc.wantFirst)
			}
		})
	}
}

// Children past Rows x Columns are hidden with their whole subtree: no tab
// stop is left behind.
func TestUniformGridHiddenChildDropsFocus(t *testing.T) {
	btn := func(id string) View {
		return Column(ContainerCfg{ID: id, Focusable: true, Width: 5, Height: 5,
			Sizing: FixedFixed, Content: []View{
				Column(ContainerCfg{ID: id + "x", Focusable: true, Width: 2, Height: 2,
					Sizing: FixedFixed}),
			}})
	}
	win := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	l := win.TestRender(func(*Window) View {
		return UniformGrid(UniformGridCfg{
			ContainerCfg: ContainerCfg{ID: "u", Sizing: FitFit,
				Content: []View{btn("a"), btn("b")}},
			Columns: 1, Rows: 1})
	})
	for _, id := range []string{ScopeID("u", "b"), ScopeID("u", "b", "bx")} {
		n, ok := l.FindByID(id)
		if !ok {
			t.Fatalf("%s not found", id)
		}
		if n.Shape.Focusable {
			t.Errorf("%s is still focusable", id)
		}
	}
}
