package datagrid

import (
	"strconv"
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// Tests for #1404: the index scroll APIs work on a DataGrid.

// scrollAPIGrid renders 100 rows with a tall detail row under row 1.
// With fill set, the grid has no Height and fills the window.
func scrollAPIGrid(t *testing.T, fill bool, mut func(*DataGridCfg)) *gg.Window {
	t.Helper()
	w, _ := detailGrid(t, 100, detailTestTall, []int{1}, func(c *DataGridCfg) {
		// The default Sizing fills the window and ignores Height, so
		// the fixed case must ask for a fixed size.
		c.Sizing, c.Width = gg.FixedFixed, 300
		if fill {
			c.Height, c.Sizing = 0, gg.FillFill
		}
		if mut != nil {
			mut(c)
		}
	})
	return w
}

// scrollAPIRowPos renders a frame and returns the position of a row
// relative to the top of the viewport, and the viewport height.
func scrollAPIRowPos(t *testing.T, w *gg.Window, rowID string) (top, rowH, viewH float32) {
	t.Helper()
	layout := w.TestRender(nil)
	body := detailTestFind(t, layout, "scroll").Shape
	row := detailTestFind(t, layout, "row", rowID).Shape
	return row.Y - body.Y - body.Padding.Top, row.Height,
		body.Height - body.Padding.Height()
}

func TestScrollToRowAtPutsRowAtTop(t *testing.T) {
	for _, fill := range []bool{false, true} {
		w := scrollAPIGrid(t, fill, nil)
		if !ScrollToRowAt(w, "g", 40, 0) {
			t.Fatalf("fill=%v: ScrollToRowAt = false", fill)
		}
		w.TestRender(nil)
		top, _, _ := scrollAPIRowPos(t, w, "40")
		if top < -1 || top > 1 {
			t.Errorf("fill=%v: row top = %v, want 0", fill, top)
		}
	}
}

func TestScrollRowIntoViewShowsRow(t *testing.T) {
	for _, fill := range []bool{false, true} {
		w := scrollAPIGrid(t, fill, nil)
		if !ScrollRowIntoView(w, "g", 60) {
			t.Fatalf("fill=%v: ScrollRowIntoView = false", fill)
		}
		w.TestRender(nil)
		top, rowH, viewH := scrollAPIRowPos(t, w, "60")
		if top < -1 || top+rowH > viewH+1 {
			t.Errorf("fill=%v: row at %v..%v, viewport %v", fill, top, top+rowH, viewH)
		}
	}
}

// The raw window API takes display rows: the detail row under data row 1
// pushes data row 40 to display row 41.
func TestWindowScrollToIndexOnGrid(t *testing.T) {
	w := scrollAPIGrid(t, true, nil)
	w.ScrollToIndex(ScrollID("g"), 41)
	w.TestRender(nil)
	top, _, _ := scrollAPIRowPos(t, w, "40")
	if top < -1 || top > 1 {
		t.Errorf("row top = %v, want 0", top)
	}
}

// A group header row takes a display index of its own.
func TestScrollToRowAtWithGroups(t *testing.T) {
	w := scrollAPIGrid(t, true, func(c *DataGridCfg) {
		for i := range c.Rows {
			c.Rows[i].Cells["team"] = []string{"a", "b"}[i/50]
		}
		c.Columns = append(c.Columns,
			GridColumnCfg{ID: "team", Title: "Team", Width: gg.SomeF(80)})
		c.GroupBy = []string{"team"}
	})
	if !ScrollToRowAt(w, "g", 60, 0) {
		t.Fatal("ScrollToRowAt = false")
	}
	w.TestRender(nil)
	top, _, _ := scrollAPIRowPos(t, w, "60")
	if top < -1 || top > 1 {
		t.Errorf("row top = %v, want 0", top)
	}
}

func TestScrollToEndOnGrid(t *testing.T) {
	w := scrollAPIGrid(t, true, nil)
	w.ScrollToEnd(ScrollID("g"))
	w.TestRender(nil)
	top, rowH, viewH := scrollAPIRowPos(t, w, "99")
	if d := top + rowH - viewH; d < -1 || d > 1 {
		t.Errorf("last row bottom = %v, viewport %v", top+rowH, viewH)
	}
}

func TestScrollRowUnreachable(t *testing.T) {
	paged := scrollAPIGrid(t, false, func(c *DataGridCfg) { c.PageSize = 20 })
	frozen := scrollAPIGrid(t, false, func(c *DataGridCfg) {
		c.FrozenTopRowIDs = []string{"3"}
	})
	cases := []struct {
		name string
		w    *gg.Window
		grid string
		row  int
	}{
		{"other page", paged, "g", 50},
		{"frozen row", frozen, "g", 3},
		{"negative", paged, "g", -1},
		{"past the end", paged, "g", 1000},
		{"unknown grid", paged, "nope", 0},
		{"nil window", nil, "g", 0},
	}
	for _, c := range cases {
		if ScrollToRowAt(c.w, c.grid, c.row, 0) {
			t.Errorf("%s: ScrollToRowAt = true", c.name)
		}
		if ScrollRowIntoView(c.w, c.grid, c.row) {
			t.Errorf("%s: ScrollRowIntoView = true", c.name)
		}
	}
}

// A detail row just above the target is measured only after the jump
// builds it. The request must stay live and correct the offset.
func TestScrollToRowAtConvergesOnUnmeasuredDetail(t *testing.T) {
	w := scrollAPIGrid(t, true, func(c *DataGridCfg) {
		c.Height, c.Sizing = 300, gg.FixedFixed
		c.DetailExpandedRowIDs = map[string]bool{"59": true}
	})
	if !ScrollToRowAt(w, "g", 60, 0) {
		t.Fatal("ScrollToRowAt = false")
	}
	for range 3 {
		w.TestRender(nil)
	}
	top, _, _ := scrollAPIRowPos(t, w, "60")
	if top < -1 || top > 1 {
		t.Errorf("row top = %v, want 0", top)
	}
}

// A row that is in view already does not move the grid.
func TestScrollRowIntoViewKeepsVisibleRow(t *testing.T) {
	w := scrollAPIGrid(t, true, nil)
	if !ScrollRowIntoView(w, "g", 0) {
		t.Fatal("ScrollRowIntoView = false")
	}
	w.TestRender(nil)
	if got := w.ScrollY().GetOr(ScrollID("g"), 0); got != 0 {
		t.Errorf("scroll offset = %v, want 0", got)
	}
}

// scrollAPIRows makes n plain rows.
func scrollAPIRows(n int) []GridRow {
	rows := make([]GridRow, n)
	for i := range rows {
		rows[i] = GridRow{ID: strconv.Itoa(i),
			Cells: map[string]string{"name": "row " + strconv.Itoa(i)}}
	}
	return rows
}

// scrollAPIView builds a fill-sized grid over *rows, under a panel with an
// ID, so the effective ID of the grid is "panel:g".
func scrollAPIView(rows *[]GridRow) func(*gg.Window) gg.View {
	return func(w *gg.Window) gg.View {
		return gg.Column(gg.ContainerCfg{
			ID: "panel", Sizing: gg.FillFill,
			Content: []gg.View{New(w, DataGridCfg{
				ID:      "g",
				Columns: []GridColumnCfg{{ID: "name", Title: "Name", Width: gg.SomeF(200)}},
				Rows:    *rows,
			})},
		})
	}
}

// The grid is addressed by its effective ID, and a grid that loses all its
// rows leaves no rows for the index APIs.
func TestScrollOnScopedAndEmptiedGrid(t *testing.T) {
	rows := scrollAPIRows(100)
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 400, Height: 400})
	w.TestRender(scrollAPIView(&rows))
	if ScrollToRowAt(w, "g", 40, 0) {
		t.Error("ScrollToRowAt = true for the leaf ID")
	}
	if !ScrollToRowAt(w, "panel:g", 40, 0) {
		t.Fatal("ScrollToRowAt = false for the effective ID")
	}
	w.TestRender(nil)
	if got := w.ScrollY().GetOr(ScrollID("panel:g"), 0); got >= 0 {
		t.Errorf("scroll offset = %v, want a scrolled grid", got)
	}
	rows = nil
	w.TestRender(nil)
	if ScrollToRowAt(w, "panel:g", 40, 0) {
		t.Error("ScrollToRowAt = true on an empty grid")
	}
}
