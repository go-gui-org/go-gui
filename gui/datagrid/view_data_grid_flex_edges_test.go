package datagrid

import (
	"math"
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// Edge cases of flex columns (#1457), from review.

// flexShareSum returns the growth of each column and their sum, and
// fails the test for a share that is not a whole pixel.
func flexShareSum(t *testing.T, got, base map[string]float32) float32 {
	t.Helper()
	var sum float32
	for id, b := range base {
		grow := got[id] - b
		if grow != float32(math.Floor(float64(grow))) {
			t.Errorf("%s grew by %v, not a whole pixel", id, grow)
		}
		sum += grow
	}
	return sum
}

// A MaxWidth that leaves a fraction of a pixel to grow gives a whole
// share: the column stops a fraction short of it.
func TestShareFlexFractionalRoom(t *testing.T) {
	columns := []GridColumnCfg{
		{ID: "a", Flex: 1, MaxWidth: gg.SomeF(102.5)},
		{ID: "b", Flex: 1},
	}
	base := map[string]float32{"a": 100, "b": 100}
	got := dataGridShareFlex(columns, base, nil, 10)
	if sum := flexShareSum(t, got, base); sum != 10 {
		t.Errorf("shares add up to %v, want 10", sum)
	}
	if got["a"] > 102.5 {
		t.Errorf("capped column = %v, past its MaxWidth", got["a"])
	}
}

// A tiny weight does not lose its precision: one column takes the whole
// pixels of the free width, never more.
func TestShareFlexTinyWeight(t *testing.T) {
	columns := []GridColumnCfg{{ID: "a", Flex: math.SmallestNonzeroFloat32}}
	base := map[string]float32{"a": 100}
	got := dataGridShareFlex(columns, base, nil, 100.6)
	if sum := flexShareSum(t, got, base); sum != 100 {
		t.Errorf("share = %v, want 100", sum)
	}
}

// Weights whose float sum falls just short of a whole pixel still give
// that pixel: 0.1 three times shares as 1 three times does.
func TestShareFlexRoundingRemainder(t *testing.T) {
	for _, weight := range []float32{0.1, 1} {
		columns := []GridColumnCfg{
			{ID: "a", Flex: weight}, {ID: "b", Flex: weight}, {ID: "c", Flex: weight},
		}
		base := map[string]float32{"a": 100, "b": 100, "c": 100}
		got := dataGridShareFlex(columns, base, nil, 1)
		if sum := flexShareSum(t, got, base); sum != 1 {
			t.Errorf("weight %v: shares add up to %v, want 1", weight, sum)
		}
	}
}

// The grid writes no MaxWidth into the app's columns, so a column the
// app makes a flex column later has no cap, as one built that way.
func TestFlexColumnMadeFlexLater(t *testing.T) {
	columns := flexColumns(
		GridColumnCfg{Width: gg.SomeF(100)},
		GridColumnCfg{Width: gg.SomeF(100)})
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 1400, Height: 400})
	view := func(w *gg.Window) gg.View {
		return New(w, DataGridCfg{
			ID:      "g",
			Columns: columns,
			Rows:    []GridRow{{ID: "1", Cells: map[string]string{"a": "a1"}}},
		})
	}
	w.TestRender(view)
	w.TestRender(nil)
	if columns[1].MaxWidth.IsSet() {
		t.Errorf("the grid set MaxWidth %v in the app's columns", columns[1].MaxWidth.Get(0))
	}
	columns[1].Flex = 1
	w.TestRender(nil)
	layout := w.TestRender(nil)
	if s := flexHeader(t, layout, "b"); s.Width <= 600 {
		t.Errorf("column made flex later = %v wide, want past 600", s.Width)
	}
}

// Without a text measurer, auto-fit keeps the 600 cap too: a flex column
// with a wide Width does not fit to it.
func TestFlexAutoFitNoMeasurer(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 400, Height: 200})
	col := GridColumnCfg{ID: "c", Flex: 1, Width: gg.SomeF(1000)}
	gridColumnCfgDefaults(&col)
	if got := dataGridAutoFitWidth(nil, gg.TextStyle{}, gg.TextStyle{}, gg.PaddingNone, col, w); got != 600 {
		t.Errorf("auto-fit width = %v, want 600", got)
	}
}

// Detail padding wider than the row gives way: the detail row is no
// wider than a data row, and a wide detail view does not widen it.
func TestDetailRowPaddingWiderThanRow(t *testing.T) {
	_, layout := flexGrid(t, 800, []GridColumnCfg{{ID: "a", Title: "A", Width: gg.SomeF(60)}},
		func(c *DataGridCfg) {
			c.PaddingCell = gg.PadAll(40)
			c.DetailExpandedRowIDs = map[string]bool{"1": true}
			c.DetailRowView = func(GridRow, *gg.Window) gg.View {
				return gg.Rectangle(gg.RectangleCfg{Width: 500, Height: 30, Sizing: gg.FixedFixed})
			}
		})
	detail := detailTestFind(t, layout, "detail", "1")
	if len(detail.Children) == 0 {
		t.Fatal("detail row has no content")
	}
	if inner := detail.Children[0].Shape.Width; inner > 1 {
		t.Errorf("detail content row = %v wide, want 1 when the padding fills the row", inner)
	}
	// The detail row fills the body; what it measures is what a parent
	// sizes to, and what would widen the scroll range.
	row := detailTestFind(t, layout, "row", "1").Shape
	inner := detail.Children[0].Shape
	if need := inner.Width + detail.Shape.Padding.Width(); need > row.Width+0.01 {
		t.Errorf("detail row needs %v, data row is %v", need, row.Width)
	}
}
