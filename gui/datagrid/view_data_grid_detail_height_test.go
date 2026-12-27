package datagrid

import (
	"strconv"
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// Tests for #1403: an expanded detail row takes the height of its content.

const (
	detailTestRowH = float32(20)
	detailTestTall = float32(120)
)

// detailGrid renders a grid of n rows, with the rows in expanded showing
// a detail view of height detailH.
func detailGrid(t *testing.T, n int, detailH float32, expanded []int,
	mut func(*DataGridCfg)) (*gg.Window, *gg.Layout) {
	t.Helper()
	rows := make([]GridRow, n)
	for i := range rows {
		rows[i] = GridRow{ID: strconv.Itoa(i),
			Cells: map[string]string{"name": "row " + strconv.Itoa(i)}}
	}
	open := map[string]bool{}
	for _, i := range expanded {
		open[strconv.Itoa(i)] = true
	}
	cfg := DataGridCfg{
		ID:        "g",
		Columns:   []GridColumnCfg{{ID: "name", Title: "Name", Width: gg.SomeF(200)}},
		Rows:      rows,
		RowHeight: detailTestRowH,
		Height:    300,
		// Fixed height, so that Height is the viewport (#1406).
		Sizing:               gg.FillFixed,
		DetailExpandedRowIDs: open,
		DetailRowView: func(GridRow, *gg.Window) gg.View {
			return gg.Rectangle(gg.RectangleCfg{
				Width: 50, Height: detailH, Sizing: gg.FixedFixed,
			})
		},
		PaddingCell: gg.NoPadding,
		// The header stays out of the scroll body, so the body
		// holds rows and spacers only.
		FreezeHeader: new(true),
	}
	if mut != nil {
		mut(&cfg)
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 400, Height: 400})
	layout := w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	return w, layout
}

func detailTestFind(t *testing.T, layout *gg.Layout, parts ...string) *gg.Layout {
	t.Helper()
	id := gg.ScopeID("g", parts...)
	ly, ok := layout.FindByID(id)
	if !ok {
		t.Fatalf("no layout %q", id)
	}
	return ly
}

// detailTestContentHeight is the scroll extent: from the top of the
// scroll body's first row or spacer to the bottom of its last. Rows
// overlap by one border (#1450), so their heights do not add up to it.
func detailTestContentHeight(t *testing.T, layout *gg.Layout) float32 {
	t.Helper()
	var top, bottom float32
	seen := false
	for _, c := range detailTestFind(t, layout, "scroll").Children {
		// Scrollbars float over the body and take no room in it.
		if c.Shape.OverDraw {
			continue
		}
		if !seen {
			top, seen = c.Shape.Y, true
		}
		bottom = c.Shape.Y + c.Shape.Height
	}
	return bottom - top
}

// detailTestOverlap returns the border width the rows overlap by
// (#1450): the theme's grid border, which these grids do not override.
// It fails unless row 1 reaches that far over row 0, so a grid that
// drops the overlap cannot pass by expecting none.
func detailTestOverlap(t *testing.T, layout *gg.Layout) float32 {
	t.Helper()
	want := gg.CurrentDataGridStyle().SizeBorder
	if want <= 0 {
		t.Fatalf("theme grid border = %v, the test needs one", want)
	}
	if got := detailTestMeasuredOverlap(t, layout); !f32AlmostEqual(got, want) {
		t.Fatalf("row 1 overlaps row 0 by %v, want the border %v", got, want)
	}
	return want
}

// detailTestMeasuredOverlap is how far row 1, or detail row 0, reaches
// over row 0.
func detailTestMeasuredOverlap(t *testing.T, layout *gg.Layout) float32 {
	t.Helper()
	r0 := detailTestFind(t, layout, "row", "0").Shape
	next := gg.ScopeID("g", "row", "1")
	if _, ok := layout.FindByID(gg.ScopeID("g", "detail", "0")); ok {
		next = gg.ScopeID("g", "detail", "0")
	}
	r1, ok := layout.FindByID(next)
	if !ok {
		t.Fatalf("no layout %q", next)
	}
	return r0.Y + r0.Height - r1.Shape.Y
}

func TestDetailRowFitsContent(t *testing.T) {
	_, layout := detailGrid(t, 5, detailTestTall, []int{1}, nil)
	detail := detailTestFind(t, layout, "detail", "1")
	if detail.Shape.Height < detailTestTall {
		t.Fatalf("detail height = %v, want at least %v",
			detail.Shape.Height, detailTestTall)
	}
	next := detailTestFind(t, layout, "row", "2")
	overlap := detailTestOverlap(t, layout)
	if want := detail.Shape.Y + detail.Shape.Height - overlap; next.Shape.Y != want {
		t.Errorf("row 2 Y = %v, want %v", next.Shape.Y, want)
	}
}

func TestDetailRowShortContentKeepsRowHeight(t *testing.T) {
	_, layout := detailGrid(t, 5, 4, []int{1}, nil)
	got := detailTestFind(t, layout, "detail", "1").Shape.Height
	if got != detailTestRowH {
		t.Errorf("detail height = %v, want %v", got, detailTestRowH)
	}
}

func TestDetailRowSpacersCoverContent(t *testing.T) {
	const n = 200
	w, layout := detailGrid(t, n, detailTestTall, []int{1}, nil)
	h := detailTestFind(t, layout, "detail", "1").Shape.Height
	overlap := detailTestOverlap(t, layout)
	// n rows and the detail row, each one overlap above the next.
	want := float32(n)*(detailTestRowH-overlap) + h
	if got := detailTestContentHeight(t, layout); got != want {
		t.Errorf("at top: content height = %v, want %v", got, want)
	}
	// Scroll the detail row far out of the window: the leading spacer
	// must still count its height.
	w.ScrollVerticalTo(gg.ScopeID("g", "scroll"), -2000)
	layout = w.TestRender(nil)
	if _, ok := layout.FindByID(gg.ScopeID("g", "detail", "1")); ok {
		t.Fatal("detail row should be virtualized away")
	}
	if got := detailTestContentHeight(t, layout); got != want {
		t.Errorf("scrolled: content height = %v, want %v", got, want)
	}
}

func TestDetailRowVisibleRangeInsideTallDetail(t *testing.T) {
	// One detail taller than the viewport: scrolled into its middle,
	// the detail itself must still be built.
	w, _ := detailGrid(t, 200, 1000, []int{1}, nil)
	w.ScrollVerticalTo(gg.ScopeID("g", "scroll"), -600)
	layout := w.TestRender(nil)
	detailTestFind(t, layout, "detail", "1")
}

func TestDetailRowScrollIntoView(t *testing.T) {
	const n = 100
	w, layout := detailGrid(t, n, detailTestTall, []int{1}, func(c *DataGridCfg) {
		c.OnSelectionChange = func(GridSelection, gg.EventCtx) {}
	})
	h := detailTestFind(t, layout, "detail", "1").Shape.Height
	overlap := detailTestOverlap(t, layout)
	viewport := detailTestFind(t, layout, "scroll").Shape
	if err := w.TestKey("g", gg.KeyEnd, gg.ModNone); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	_, y, err := w.TestScrollOffset(gg.ScopeID("g", "scroll"))
	if err != nil {
		t.Fatal(err)
	}
	// The last row's bottom edge sits at the bottom of the viewport.
	want := float32(n)*(detailTestRowH-overlap) + h -
		(viewport.Height - viewport.Padding.Height())
	if got := -y; got < want-1 || got > want+viewport.Padding.Height()+1 {
		t.Errorf("scroll offset = %v, want about %v", got, want)
	}
}

func TestDetailRowFrozenTop(t *testing.T) {
	_, layout := detailGrid(t, 50, detailTestTall, []int{0}, func(c *DataGridCfg) {
		c.FrozenTopRowIDs = []string{"0"}
	})
	detail := detailTestFind(t, layout, "detail", "0").Shape
	body := detailTestFind(t, layout, "scroll").Shape
	if detail.Height < detailTestTall {
		t.Fatalf("frozen detail height = %v", detail.Height)
	}
	if bottom := detail.Y + detail.Height; body.Y < bottom {
		t.Errorf("body Y = %v overlaps frozen detail bottom %v", body.Y, bottom)
	}
}

// A settled grid must not keep asking for frames.
func TestDetailRowSettles(t *testing.T) {
	w, _ := detailGrid(t, 50, detailTestTall, []int{1, 3}, nil)
	w.TestStep(0)
	if w.TestStep(0) {
		t.Error("grid still rebuilds after it settled")
	}
}

// With a pinned column the detail content sits in a scroll window, which
// must pass the content height on.
func TestDetailRowFitsContentWithPins(t *testing.T) {
	_, layout := detailGrid(t, 5, detailTestTall, []int{1}, func(c *DataGridCfg) {
		c.Columns = []GridColumnCfg{
			{ID: "name", Title: "Name", Width: gg.SomeF(100), Pin: GridColumnPinLeft},
			{ID: "b", Title: "B", Width: gg.SomeF(600)},
		}
	})
	got := detailTestFind(t, layout, "detail", "1").Shape.Height
	if got < detailTestTall {
		t.Errorf("detail height = %v, want at least %v", got, detailTestTall)
	}
}

func TestDataGridRowGeom(t *testing.T) {
	// Rows of 10; rows 1 and 3 are detail rows with 30 and 5 extra.
	g := dataGridRowGeom{rowHeight: 10, details: []int{1, 3}, cum: []float32{0, 30, 35}}
	for i, want := range []float32{0, 10, 50, 60, 75, 85} {
		if got := g.top(i); got != want {
			t.Errorf("top(%d) = %v, want %v", i, got, want)
		}
	}
	for _, c := range []struct {
		y    float32
		want int
	}{{0, 0}, {10, 1}, {49, 1}, {50, 2}, {74, 3}, {75, 4}, {999, 4}} {
		if got := g.indexAt(c.y, 5); got != c.want {
			t.Errorf("indexAt(%v) = %d, want %d", c.y, got, c.want)
		}
	}
	if got := g.span(1, 4, 10); got != 65 {
		t.Errorf("span(1,4) = %v, want 65", got)
	}
}

// A detail view that fills the height still stretches over a row of one
// RowHeight, as it did when the row had a fixed height.
func TestDetailRowFillContentStretches(t *testing.T) {
	for _, pinned := range []bool{false, true} {
		_, layout := detailGrid(t, 5, 0, []int{1}, func(c *DataGridCfg) {
			if pinned {
				c.Columns = []GridColumnCfg{
					{ID: "name", Title: "Name", Width: gg.SomeF(100), Pin: GridColumnPinLeft},
					{ID: "b", Title: "B", Width: gg.SomeF(600)},
				}
			}
			c.DetailRowView = func(GridRow, *gg.Window) gg.View {
				return gg.Column(gg.ContainerCfg{
					ID: "fill", Sizing: gg.FillFill,
					Padding: gg.NoPadding, SizeBorder: gg.NoBorder,
				})
			}
		})
		detail := detailTestFind(t, layout, "detail", "1")
		fill, ok := detail.FindByID(gg.ScopeID("g", "detail", "1", "fill"))
		if !ok {
			t.Fatalf("pinned=%v: no fill view", pinned)
		}
		want := detailTestRowH - detail.Shape.Padding.Height()
		if detail.Shape.Height != detailTestRowH || fill.Shape.Height != want {
			t.Errorf("pinned=%v: row %v, fill %v, want %v and %v", pinned,
				detail.Shape.Height, fill.Shape.Height, detailTestRowH, want)
		}
	}
}

// A frozen detail row taller than the viewport must not turn
// virtualization off.
func TestDetailRowFrozenTallStaysVirtualized(t *testing.T) {
	_, layout := detailGrid(t, 500, 1000, []int{0}, func(c *DataGridCfg) {
		c.FrozenTopRowIDs = []string{"0"}
	})
	if _, ok := layout.FindByID(gg.ScopeID("g", "row", "400")); ok {
		t.Error("row 400 is built: the grid is not virtualized")
	}
}

// PageUp and PageDown move by about one viewport, so a tall detail row
// shortens the step.
func TestDetailRowPageStep(t *testing.T) {
	for _, c := range []struct {
		name     string
		from     string
		key      gg.KeyCode
		expanded []int
		want     string
	}{
		// Rows are RowHeight less one border apart (#1450).
		{"down uniform", "0", gg.KeyPageDown, nil, "13"},
		{"down over detail", "0", gg.KeyPageDown, []int{2}, "6"},
		{"up over detail", "10", gg.KeyPageUp, []int{2}, "3"},
		// A detail taller than the page still moves one row.
		{"down past huge detail", "2", gg.KeyPageDown, []int{2}, "3"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var got string
			h := detailTestTall
			if c.name == "down past huge detail" {
				h = 1000
			}
			w, _ := detailGrid(t, 100, h, c.expanded, func(cfg *DataGridCfg) {
				cfg.Selection = GridSelection{ActiveRowID: c.from,
					SelectedRowIDs: map[string]bool{c.from: true}}
				cfg.OnSelectionChange = func(s GridSelection, _ gg.EventCtx) {
					got = s.ActiveRowID
				}
			})
			if err := w.TestKey("g", c.key, gg.ModNone); err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("active row = %q, want %q", got, c.want)
			}
		})
	}
}
