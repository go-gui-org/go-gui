package datagrid

import (
	"strconv"
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// Tests for #1450: the line between two rows is one border thick. Rows overlap
// by one border width, as the cells of a row already do sideways, so a
// row's bottom line and the next row's top line land on the same pixels.

const (
	rowLinesRowH   = float32(20)
	rowLinesBorder = float32(1)
)

// rowLinesGrid renders a grid of n rows with a one-pixel border.
func rowLinesGrid(t *testing.T, n int, mut func(*DataGridCfg)) (*gg.Window, *gg.Layout) {
	t.Helper()
	rows := make([]GridRow, n)
	for i := range rows {
		rows[i] = GridRow{ID: strconv.Itoa(i), Cells: map[string]string{
			"name": "row " + strconv.Itoa(i), "team": "t" + strconv.Itoa(i%3)}}
	}
	cfg := DataGridCfg{
		ID: "g",
		Columns: []GridColumnCfg{
			{ID: "name", Title: "Name", Width: gg.SomeF(120)},
			{ID: "team", Title: "Team", Width: gg.SomeF(120)},
		},
		Rows:          rows,
		RowHeight:     rowLinesRowH,
		SizeBorder:    gg.BorderPx(rowLinesBorder),
		PaddingCell:   gg.NoPadding,
		Sizing:        gg.FillFit,
		OnQueryChange: func(GridQueryState, gg.EventCtx) {},
	}
	if mut != nil {
		mut(&cfg)
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 500, Height: 600})
	layout := w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	return w, layout
}

func rowLinesFind(t *testing.T, layout *gg.Layout, id string) *gg.Layout {
	t.Helper()
	ly, ok := layout.FindByID(id)
	if !ok {
		t.Fatalf("no layout %q", id)
	}
	return ly
}

// rowLinesCheckStack fails unless each shape starts one border above the
// bottom of the shape before it: the two lines between them coincide.
func rowLinesCheckStack(t *testing.T, names []string, shapes []*gg.Shape) {
	t.Helper()
	for i := 1; i < len(shapes); i++ {
		prev, cur := shapes[i-1], shapes[i]
		want := prev.Y + prev.Height - rowLinesBorder
		if !f32AlmostEqual(cur.Y, want) {
			t.Errorf("%s starts at y=%v, want %v (one border above the bottom of %s, y=%v h=%v)",
				names[i], cur.Y, want, names[i-1], prev.Y, prev.Height)
		}
	}
}

func f32AlmostEqual(a, b float32) bool {
	d := a - b
	return d < 0.01 && d > -0.01
}

// The header, the filter row and every data row share one line with the
// row below them while they all scroll together.
func TestRowLinesHeaderFilterAndRowsShareLines(t *testing.T) {
	_, layout := rowLinesGrid(t, 4, func(cfg *DataGridCfg) {
		cfg.ShowFilterRow = true
		cfg.FreezeHeader = new(false)
	})
	names := []string{"header", "filter"}
	shapes := []*gg.Shape{
		rowLinesFind(t, layout, dataGridHeaderCellID("g", "name")).Shape,
		rowLinesFind(t, layout, gg.ScopeID("g", "filter_cell", "name")).Shape,
	}
	for i := range 4 {
		id := gg.ScopeID("g", "cell", strconv.Itoa(i), "name")
		names = append(names, id)
		shapes = append(shapes, rowLinesFind(t, layout, id).Shape)
	}
	rowLinesCheckStack(t, names, shapes)
}

// A filter row with padding at the top and bottom still shares its lines
// with the header and the first row: the padding goes inside the cells.
func TestRowLinesFilterPaddingKeepsLinesShared(t *testing.T) {
	_, layout := rowLinesGrid(t, 2, func(cfg *DataGridCfg) {
		cfg.ShowFilterRow = true
		cfg.FreezeHeader = new(false)
		cfg.PaddingFilter = gg.PadAll(3)
	})
	rowLinesCheckStack(t, []string{"header", "filter", "row 0"}, []*gg.Shape{
		rowLinesFind(t, layout, dataGridHeaderCellID("g", "name")).Shape,
		rowLinesFind(t, layout, gg.ScopeID("g", "filter_cell", "name")).Shape,
		rowLinesFind(t, layout, gg.ScopeID("g", "cell", "0", "name")).Shape,
	})
}

// A fixed header and filter row share one line in their band, which is
// exactly as tall as the two overlapped rows. The first data row starts
// at the bottom of the band, as it does under a fixed header alone.
func TestRowLinesFrozenHeaderAndFilterShareLine(t *testing.T) {
	_, layout := rowLinesGrid(t, 2, func(cfg *DataGridCfg) {
		cfg.ShowFilterRow = true
	})
	header := rowLinesFind(t, layout, dataGridHeaderCellID("g", "name")).Shape
	filter := rowLinesFind(t, layout, gg.ScopeID("g", "filter_cell", "name")).Shape
	row := rowLinesFind(t, layout, gg.ScopeID("g", "cell", "0", "name")).Shape
	rowLinesCheckStack(t, []string{"header", "filter"}, []*gg.Shape{header, filter})
	if end := filter.Y + filter.Height; !f32AlmostEqual(row.Y, end) {
		t.Errorf("row 0 starts at y=%v, want the bottom of the fixed band %v", row.Y, end)
	}
}

// The last row keeps its bottom line: scrolled to the end of a fixed,
// virtualized body, it ends inside the body's content box, so the body's
// clip does not cut it.
func TestRowLinesLastRowKeepsBottomLine(t *testing.T) {
	w, _ := rowLinesGrid(t, 300, func(cfg *DataGridCfg) {
		cfg.Sizing = gg.FillFixed
		cfg.Height = 200
		cfg.FreezeHeader = new(true)
	})
	sid := ScrollID("g")
	w.ScrollY().Set(sid, -1e6)
	w.TestRender(nil)
	layout := w.TestRender(nil)
	body := rowLinesFind(t, layout, sid).Shape
	last := rowLinesFind(t, layout, gg.ScopeID("g", "row", "299")).Shape
	contentBottom := body.Y + body.Height - body.Padding.Bottom
	if end := last.Y + last.Height; !f32AlmostEqual(end, contentBottom) {
		t.Fatalf("last row ends at %v, want the body's content bottom %v", end, contentBottom)
	}
}

// A group header band draws no line of its own: a band spans the grid,
// and its line would run past the last column. Its fill starts one border
// below its top, so the line of the row above, which it overlaps, shows.
// The first band of the body has no row above it: under the frozen header
// its fill starts at its top, so no strip of background shows there.
func TestRowLinesGroupHeaderSharesLines(t *testing.T) {
	_, layout := rowLinesGrid(t, 4, func(cfg *DataGridCfg) {
		cfg.GroupBy = []string{"team"}
		cfg.FreezeHeader = new(true)
	})
	body := rowLinesFind(t, layout, ScrollID("g"))
	var names []string
	var shapes []*gg.Shape
	for i := range body.Children {
		c := &body.Children[i]
		if c.Shape.OverDraw {
			continue
		}
		if c.Shape.ID == "" { // a group header band
			if len(c.Children) != 1 {
				t.Fatalf("body child %d (a group header) has %d children, want its fill",
					i, len(c.Children))
			}
			fill := c.Children[0].Shape
			if c.Shape.SizeBorder != 0 || fill.SizeBorder != 0 {
				t.Errorf("body child %d (a group header) has borders %v and %v, want none",
					i, c.Shape.SizeBorder, fill.SizeBorder)
			}
			want := c.Shape.Y + rowLinesBorder
			if len(shapes) == 0 {
				want = c.Shape.Y
			}
			if !f32AlmostEqual(fill.Y, want) {
				t.Errorf("body child %d (a group header) fill starts at y=%v, want %v",
					i, fill.Y, want)
			}
		}
		names = append(names, "body child "+strconv.Itoa(i))
		shapes = append(shapes, c.Shape)
	}
	if len(shapes) < 5 {
		t.Fatalf("body has %d rows, want group headers and data rows", len(shapes))
	}
	rowLinesCheckStack(t, names, shapes)
}

// An expanded detail row is transparent, so the line of the row above
// shows through it, and shares the lines with the rows around it.
func TestRowLinesDetailRowSharesLines(t *testing.T) {
	_, layout := rowLinesGrid(t, 3, func(cfg *DataGridCfg) {
		cfg.FreezeHeader = new(true)
		cfg.DetailExpandedRowIDs = map[string]bool{"1": true}
		cfg.DetailRowView = func(GridRow, *gg.Window) gg.View {
			return gg.Rectangle(gg.RectangleCfg{Width: 50, Height: 60, Sizing: gg.FixedFixed})
		}
	})
	detail := rowLinesFind(t, layout, gg.ScopeID("g", "detail", "1")).Shape
	// It overlaps the bottom line of row 1, so a fill would hide it.
	if detail.Color.A != 0 {
		t.Errorf("detail row fill = %v, want transparent", detail.Color)
	}
	rowLinesCheckStack(t,
		[]string{"row 1", "detail 1", "row 2"},
		[]*gg.Shape{
			rowLinesFind(t, layout, gg.ScopeID("g", "row", "1")).Shape,
			detail,
			rowLinesFind(t, layout, gg.ScopeID("g", "row", "2")).Shape,
		})
}

// Frozen top rows share their lines too, and their band is exactly as
// tall as the overlapped rows.
func TestRowLinesFrozenTopRows(t *testing.T) {
	// A RowHeight below 0 takes the grid's fallback height; the frozen
	// rows overlap by the border all the same.
	for _, rowH := range []float32{rowLinesRowH, -1} {
		t.Run(strconv.FormatFloat(float64(rowH), 'f', -1, 32), func(t *testing.T) {
			_, layout := rowLinesGrid(t, 5, func(cfg *DataGridCfg) {
				cfg.RowHeight = rowH
				cfg.FreezeHeader = new(true)
				cfg.FrozenTopRowIDs = []string{"0", "1"}
			})
			r0 := rowLinesFind(t, layout, gg.ScopeID("g", "row", "0")).Shape
			r1 := rowLinesFind(t, layout, gg.ScopeID("g", "row", "1")).Shape
			rowLinesCheckStack(t, []string{"frozen row 0", "frozen row 1"}, []*gg.Shape{r0, r1})
			rows := rowLinesFind(t, layout, gg.ScopeID("g", "row", "0")).Parent.Shape
			want := 2*(r0.Height-rowLinesBorder) + rowLinesBorder
			if !f32AlmostEqual(rows.Height, want) {
				t.Errorf("frozen rows height = %v, want %v", rows.Height, want)
			}
			// The rows fit the band that clips them: row 1 keeps its
			// bottom line.
			band := rowLinesFind(t, layout, gg.ScopeID("g", "row", "0")).Parent.Parent.Shape
			if end, bottom := r1.Y+r1.Height, band.Y+band.Height-band.Padding.Bottom; !f32AlmostEqual(end, bottom) {
				t.Errorf("frozen row 1 ends at %v, want its band's content bottom %v", end, bottom)
			}
		})
	}
}

// In a virtualized grid scrolled down, each built row sits where the row
// geometry says: one row height less one border per row.
func TestRowLinesVirtualizedRowsSitOnGeometry(t *testing.T) {
	w, _ := rowLinesGrid(t, 300, func(cfg *DataGridCfg) {
		cfg.Sizing = gg.FillFixed
		cfg.Height = 200
		cfg.FreezeHeader = new(true)
	})
	sid := ScrollID("g")
	w.ScrollY().Set(sid, -2000)
	layout := w.TestRender(nil)
	body := rowLinesFind(t, layout, sid)
	off, _ := w.ScrollY().Get(sid)
	origin := body.Shape.Y + body.Shape.Padding.Top + off
	pitch := rowLinesRowH - rowLinesBorder
	built := 0
	for i := range 300 {
		ly, ok := layout.FindByID(gg.ScopeID("g", "row", strconv.Itoa(i)))
		if !ok {
			continue
		}
		built++
		want := origin + float32(i)*pitch
		if !f32AlmostEqual(ly.Shape.Y, want) {
			t.Errorf("row %d at y=%v, want %v", i, ly.Shape.Y, want)
		}
	}
	if built == 0 || built == 300 {
		t.Fatalf("built %d of 300 rows, want a virtualized window", built)
	}
}

// Scrolling a row into view from above brings its bottom line on
// screen: the row ends one overlap below where the next row starts.
func TestRowLinesScrollIntoViewShowsBottomLine(t *testing.T) {
	for _, c := range []struct {
		name string
		row  string
		do   func(t *testing.T, w *gg.Window)
	}{
		{"ScrollRowIntoView", "150", func(t *testing.T, w *gg.Window) {
			if !ScrollRowIntoView(w, "g", 150) {
				t.Fatal("ScrollRowIntoView = false")
			}
		}},
		{"ScrollToRowAt bottom", "150", func(t *testing.T, w *gg.Window) {
			if !ScrollToRowAt(w, "g", 150, 1) {
				t.Fatal("ScrollToRowAt = false")
			}
		}},
		// An app may call the window APIs on the scroll body. Without
		// groups or detail rows, display row 150 is data row 150.
		{"Window.ScrollIndexIntoView", "150", func(_ *testing.T, w *gg.Window) {
			w.ScrollIndexIntoView(ScrollID("g"), 150)
		}},
		{"Window.ScrollToIndexAt bottom", "150", func(_ *testing.T, w *gg.Window) {
			w.ScrollToIndexAt(ScrollID("g"), 150, 1)
		}},
		{"End key", "299", func(t *testing.T, w *gg.Window) {
			if err := w.TestKey("g", gg.KeyEnd, gg.ModNone); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w, _ := rowLinesGrid(t, 300, func(cfg *DataGridCfg) {
				cfg.Sizing = gg.FillFixed
				cfg.Height = 200
				cfg.FreezeHeader = new(true)
				cfg.OnSelectionChange = func(GridSelection, gg.EventCtx) {}
			})
			c.do(t, w)
			// Each of them scrolls at once, not on the next build.
			if _, y, err := w.TestScrollOffset(ScrollID("g")); err != nil || y == 0 {
				t.Fatalf("scroll offset right after the call = %v (err %v), want moved", y, err)
			}
			w.TestRender(nil)
			layout := w.TestRender(nil)
			body := rowLinesFind(t, layout, ScrollID("g")).Shape
			bottom := body.Y + body.Height - body.Padding.Bottom
			row := rowLinesFind(t, layout, gg.ScopeID("g", "row", c.row)).Shape
			if end := row.Y + row.Height; !f32AlmostEqual(end, bottom) {
				t.Errorf("row %s ends at %v, want the viewport bottom %v", c.row, end, bottom)
			}
		})
	}
}

// Rows overlap only while the step from one row to the next stays at
// least 1, the smallest step gg.ListHeights takes as it is. Below that the
// grid and the index scroll APIs would step by different amounts.
func TestRowLinesOverlapKeepsStepForListHeights(t *testing.T) {
	cfg := DataGridCfg{SizeBorder: gg.BorderPx(1)}
	for _, c := range []struct {
		rowH, want float32
	}{
		{20, 1},
		{2, 1},   // step 1: still overlaps
		{1.5, 0}, // step 0.5: ListHeights would count 1
		{1, 0},   // a border as tall as the row
	} {
		if got := dataGridRowOverlap(&cfg, c.rowH); got != c.want {
			t.Errorf("RowHeight %v: overlap = %v, want %v", c.rowH, got, c.want)
		}
		geom := newDataGridRowGeom(&cfg, dataGridPresentation{}, nil, c.rowH)
		if step := c.rowH - c.want; geom.rowHeight != step || step < dataGridMinRowStep {
			t.Errorf("RowHeight %v: geometry step = %v, want %v and at least %v",
				c.rowH, geom.rowHeight, step, dataGridMinRowStep)
		}
	}
}

// With a header, a filter row and a column chooser that scroll with the
// rows, each of them overlaps the next by one border, and the scroll
// APIs count that: the row still ends exactly at the viewport bottom. The
// End key goes through the grid's own scroll math, the others through
// gg.ListHeights.
func TestRowLinesScrollIntoViewUnderScrollingBands(t *testing.T) {
	for _, c := range []struct {
		name string
		row  string
		do   func(t *testing.T, w *gg.Window)
	}{
		{"ScrollRowIntoView", "150", func(t *testing.T, w *gg.Window) {
			if !ScrollRowIntoView(w, "g", 150) {
				t.Fatal("ScrollRowIntoView = false")
			}
		}},
		{"ScrollToRowAt bottom", "150", func(t *testing.T, w *gg.Window) {
			if !ScrollToRowAt(w, "g", 150, 1) {
				t.Fatal("ScrollToRowAt = false")
			}
		}},
		{"Window.ScrollIndexIntoView", "150", func(_ *testing.T, w *gg.Window) {
			w.ScrollIndexIntoView(ScrollID("g"), 150)
		}},
		{"End key", "299", func(t *testing.T, w *gg.Window) {
			if err := w.TestKey("g", gg.KeyEnd, gg.ModNone); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w, _ := rowLinesGrid(t, 300, func(cfg *DataGridCfg) {
				cfg.Sizing = gg.FillFixed
				cfg.Height = 200
				cfg.ShowFilterRow = true
				cfg.ShowColumnChooser = true
				cfg.OnSelectionChange = func(GridSelection, gg.EventCtx) {}
			})
			c.do(t, w)
			w.TestRender(nil)
			layout := w.TestRender(nil)
			body := rowLinesFind(t, layout, ScrollID("g")).Shape
			bottom := body.Y + body.Height - body.Padding.Bottom
			row := rowLinesFind(t, layout, gg.ScopeID("g", "row", c.row)).Shape
			if end := row.Y + row.Height; !f32AlmostEqual(end, bottom) {
				t.Errorf("row %s ends at %v, want the viewport bottom %v", c.row, end, bottom)
			}
		})
	}
}

// A band in the scroll body shorter than the border would start the rows
// above the body's top, where gg.ListHeights cannot follow (it counts a
// StaticTop below 0 as 0). Rows do not overlap then, so the scroll APIs
// and the arranged rows agree.
func TestRowLinesShortHeaderKeepsScrollAligned(t *testing.T) {
	w, _ := rowLinesGrid(t, 300, func(cfg *DataGridCfg) {
		cfg.Sizing = gg.FillFixed
		cfg.Height = 200
		cfg.RowHeight = 30
		cfg.HeaderHeight = 1
		cfg.SizeBorder = gg.BorderPx(2)
	})
	if !ScrollToRowAt(w, "g", 150, 0) {
		t.Fatal("ScrollToRowAt = false")
	}
	w.TestRender(nil)
	layout := w.TestRender(nil)
	body := rowLinesFind(t, layout, ScrollID("g")).Shape
	top := body.Y + body.Padding.Top
	row := rowLinesFind(t, layout, gg.ScopeID("g", "row", "150")).Shape
	if !f32AlmostEqual(row.Y, top) {
		t.Errorf("row 150 starts at %v, want the viewport top %v", row.Y, top)
	}
}

// A short header limits the overlap only when a band of its height
// scrolls with the rows. Frozen or hidden it cannot move the rows above
// the body's top, so the rows keep sharing lines. A frozen filter row
// sits in the header's band, out of the body, too (issue #1451).
func TestRowLinesShortHeaderOutsideBodyKeepsOverlap(t *testing.T) {
	hide := false
	for _, c := range []struct {
		name string
		cfg  DataGridCfg
		want float32
	}{
		{"frozen", DataGridCfg{FreezeHeader: new(true)}, 2},
		{"hidden", DataGridCfg{ShowHeader: &hide}, 2},
		{"frozen by default", DataGridCfg{}, 2},
		{"scrolling", DataGridCfg{FreezeHeader: new(false)}, 0},
		{"frozen with filter row", DataGridCfg{FreezeHeader: new(true), ShowFilterRow: true}, 2},
		{"scrolling with filter row", DataGridCfg{FreezeHeader: new(false), ShowFilterRow: true}, 0},
	} {
		cfg := c.cfg
		cfg.RowHeight = 30
		cfg.HeaderHeight = 1
		cfg.SizeBorder = gg.BorderPx(2)
		if got := dataGridRowOverlap(&cfg, cfg.RowHeight); got != c.want {
			t.Errorf("%s: overlap = %v, want %v", c.name, got, c.want)
		}
	}
}
