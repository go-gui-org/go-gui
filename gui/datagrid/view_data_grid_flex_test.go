package datagrid

import (
	"fmt"
	"math"
	"strings"
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// Tests for #1457: columns with a Flex share the width the columns leave
// free in the grid.

// flexGrid renders grid "g" with the given columns and three rows in a
// window width x 400, and runs the frames the grid needs to see its
// arranged body.
func flexGrid(t *testing.T, width int, columns []GridColumnCfg, mut func(*DataGridCfg)) (*gg.Window, *gg.Layout) {
	t.Helper()
	cfg := DataGridCfg{
		ID:      "g",
		Columns: columns,
		Rows: []GridRow{
			{ID: "1", Cells: map[string]string{"a": "a1", "b": "b1", "c": "c1"}},
			{ID: "2", Cells: map[string]string{"a": "a2", "b": "b2", "c": "c2"}},
			{ID: "3", Cells: map[string]string{"a": "a3", "b": "b3", "c": "c3"}},
		},
		FreezeHeader: new(true),
	}
	if mut != nil {
		mut(&cfg)
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: width, Height: 400})
	w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	w.TestRender(nil)
	return w, w.TestRender(nil)
}

func flexColumns(b, c GridColumnCfg) []GridColumnCfg {
	b.ID, b.Title = "b", "B"
	c.ID, c.Title = "c", "C"
	return []GridColumnCfg{{ID: "a", Title: "A", Width: gg.SomeF(100)}, b, c}
}

// flexHeader is the arranged header cell of column colID.
func flexHeader(t *testing.T, layout *gg.Layout, colID string) gg.Shape {
	t.Helper()
	ly, ok := layout.FindByID(dataGridHeaderCellID("g", colID))
	if !ok {
		t.Fatalf("no header cell %q", colID)
	}
	return *ly.Shape
}

// flexRowsEnd is the right edge of the room for rows in the scroll body.
func flexRowsEnd(t *testing.T, layout *gg.Layout) float32 {
	t.Helper()
	body := detailTestFind(t, layout, "scroll").Shape
	return body.X + body.Width - body.Padding.Right
}

func flexNear(a, b, tol float32) bool {
	return float32(math.Abs(float64(a-b))) <= tol
}

func TestFlexColumnsFillTheGrid(t *testing.T) {
	_, layout := flexGrid(t, 800, flexColumns(
		GridColumnCfg{Width: gg.SomeF(100), Flex: 1},
		GridColumnCfg{Width: gg.SomeF(100), Flex: 3}), nil)
	a, b, c := flexHeader(t, layout, "a"), flexHeader(t, layout, "b"), flexHeader(t, layout, "c")
	if a.Width != 100 {
		t.Errorf("fixed column width = %v, want 100", a.Width)
	}
	if end := flexRowsEnd(t, layout); !flexNear(c.X+c.Width, end, 1) {
		t.Errorf("last column ends at %v, rows end at %v", c.X+c.Width, end)
	}
	if growB, growC := b.Width-100, c.Width-100; growB < 50 || !flexNear(growC, 3*growB, 1.5) {
		t.Errorf("grown by %v and %v, want a share of 1:3", growB, growC)
	}
	for _, s := range []gg.Shape{b, c} {
		if s.Width != float32(math.Floor(float64(s.Width))) {
			t.Errorf("flex width %v is not a whole pixel", s.Width)
		}
	}
}

// The rows, the frozen header and a frozen top row keep their cells in
// line with a flex column, and the rows end where the body does. Without
// cell borders, pinned columns add an edge line to the rows.
func TestFlexCellsLineUp(t *testing.T) {
	for _, border := range []gg.Border{{}, gg.NoBorder} {
		for _, pin := range []GridColumnPin{GridColumnPinNone, GridColumnPinLeft} {
			name := fmt.Sprintf("border %v pin %v", border.IsSet(), pin)
			_, layout := flexGrid(t, 800, flexColumns(
				GridColumnCfg{Width: gg.SomeF(100), Flex: 1, Pin: pin},
				GridColumnCfg{Width: gg.SomeF(100)}), func(c *DataGridCfg) {
				c.FrozenTopRowIDs = []string{"1"}
				c.SizeBorder = border
			})
			flexCheckLineUp(t, name, layout)
		}
	}
}

func flexCheckLineUp(t *testing.T, name string, layout *gg.Layout) {
	t.Helper()
	for _, col := range []string{"a", "b", "c"} {
		head := flexHeader(t, layout, col)
		for _, row := range []string{"1", "2"} {
			cell, ok := layout.FindByID(gg.ScopeID("g", "cell", row, col))
			if !ok {
				t.Fatalf("%s: no cell %s/%s", name, row, col)
			}
			if !flexNear(cell.Shape.X, head.X, 0.01) || !flexNear(cell.Shape.Width, head.Width, 0.01) {
				t.Errorf("%s: cell %s/%s at %v+%v, header at %v+%v", name, row, col,
					cell.Shape.X, cell.Shape.Width, head.X, head.Width)
			}
		}
	}
	if b := flexHeader(t, layout, "b"); b.Width <= 100 {
		t.Errorf("%s: flex column width = %v, want it grown", name, b.Width)
	}
	end := flexRowsEnd(t, layout)
	row, ok := layout.FindByID(gg.ScopeID("g", "row", "2"))
	if !ok {
		t.Fatalf("%s: no row 2", name)
	}
	// A row past the end would scroll sideways; one short of it would
	// leave a gap after the last column.
	if rowEnd := row.Shape.X + row.Shape.Width; rowEnd > end+0.01 || rowEnd < end-1 {
		t.Errorf("%s: row ends at %v, body rows end at %v", name, rowEnd, end)
	}
	if c := flexHeader(t, layout, "c"); c.X+c.Width > end+0.01 || c.X+c.Width < end-1 {
		t.Errorf("%s: last column ends at %v, body rows end at %v", name, c.X+c.Width, end)
	}
}

// A grid with no flex column records no width and keeps its widths.
func TestFlexNoneUnchanged(t *testing.T) {
	w, layout := flexGrid(t, 800, flexColumns(
		GridColumnCfg{Width: gg.SomeF(100)},
		GridColumnCfg{Width: gg.SomeF(100)}), nil)
	for _, col := range []string{"a", "b", "c"} {
		if s := flexHeader(t, layout, col); s.Width != 100 {
			t.Errorf("column %s width = %v, want 100", col, s.Width)
		}
	}
	if gg.StateMap[string, float32](w, nsDgFlexRoom, capViewport).Contains("g") {
		t.Error("a grid with no flex column recorded its width")
	}
}

// A Fit grid that MinWidth makes wider than its columns shares that
// width, and gives it back when MinWidth goes: the shares do not widen
// the grid, so they do not hold it at a width it had once.
func TestFlexFitGridMinWidth(t *testing.T) {
	minWidth := float32(700)
	cfg := DataGridCfg{
		ID: "g",
		Columns: flexColumns(
			GridColumnCfg{Width: gg.SomeF(100), Flex: 1},
			GridColumnCfg{Width: gg.SomeF(100)}),
		Rows:   []GridRow{{ID: "1", Cells: map[string]string{"a": "a1"}}},
		Sizing: gg.FitFill,
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 800, Height: 400})
	w.TestRender(func(w *gg.Window) gg.View {
		c := cfg
		c.MinWidth = minWidth
		return New(w, c)
	})
	w.TestRender(nil)
	layout := w.TestRender(nil)
	if grid := detailTestFind(t, layout).Shape; grid.Width != minWidth {
		t.Errorf("Fit grid width = %v, want its MinWidth %v", grid.Width, minWidth)
	}
	c := flexHeader(t, layout, "c")
	if s := flexHeader(t, layout, "b"); s.Width <= 100 {
		t.Errorf("flex column width with MinWidth = %v, want a share", s.Width)
	}
	if end := flexRowsEnd(t, layout); !flexNear(c.X+c.Width, end, 1) {
		t.Errorf("last column ends at %v, rows end at %v", c.X+c.Width, end)
	}
	minWidth = 0
	w.TestRender(nil)
	layout = w.TestRender(nil)
	if s := flexHeader(t, layout, "b"); s.Width != 100 {
		t.Errorf("flex column width after MinWidth went = %v, want 100", s.Width)
	}
	if grid := detailTestFind(t, layout).Shape; grid.Width > 400 {
		t.Errorf("Fit grid width = %v, want it back to its columns", grid.Width)
	}
}

// A Fit grid that its toolbar makes wider than its columns shares that
// width, with the header band and the rows in line, and the shares do
// not make the grid any wider than the toolbar did.
func TestFlexFitGridToolbar(t *testing.T) {
	gridWidth := func(flex float32) (float32, *gg.Layout) {
		_, layout := flexGrid(t, 1200, flexColumns(
			GridColumnCfg{Width: gg.SomeF(60), Flex: flex},
			GridColumnCfg{Width: gg.SomeF(60)}), func(c *DataGridCfg) {
			c.Sizing = gg.FitFill
			c.ShowCRUDToolbar = true
			c.AllowDelete = new(false) // no row-delete button after the columns
			c.ShowQuickFilter = true
			c.ShowColumnChooser = true
		})
		return detailTestFind(t, layout).Shape.Width, layout
	}
	plain, _ := gridWidth(0)
	flexed, layout := gridWidth(1)
	if flexed != plain {
		t.Errorf("Fit grid width with flex = %v, without = %v", flexed, plain)
	}
	if s := flexHeader(t, layout, "b"); s.Width <= 60 {
		t.Errorf("flex column width = %v next to a wide toolbar, want a share", s.Width)
	}
	flexCheckLineUp(t, "toolbar", layout)
}

// Width is the narrowest a flex column gets: a narrow grid scrolls.
func TestFlexNarrowGridKeepsWidth(t *testing.T) {
	_, layout := flexGrid(t, 200, flexColumns(
		GridColumnCfg{Width: gg.SomeF(100), Flex: 1},
		GridColumnCfg{Width: gg.SomeF(100), Flex: 1}), nil)
	for _, col := range []string{"b", "c"} {
		if s := flexHeader(t, layout, col); s.Width != 100 {
			t.Errorf("column %s width = %v, want 100", col, s.Width)
		}
	}
}

// A flex column stops at its MaxWidth, and the other takes the rest. One
// with no MaxWidth passes the 600 default of other columns.
func TestFlexMaxWidthSpills(t *testing.T) {
	_, layout := flexGrid(t, 1400, flexColumns(
		GridColumnCfg{Width: gg.SomeF(100), Flex: 1, MaxWidth: gg.SomeF(150)},
		GridColumnCfg{Width: gg.SomeF(100), Flex: 1}), nil)
	b, c := flexHeader(t, layout, "b"), flexHeader(t, layout, "c")
	if b.Width != 150 {
		t.Errorf("capped column width = %v, want 150", b.Width)
	}
	if c.Width <= 600 {
		t.Errorf("uncapped column width = %v, want past 600", c.Width)
	}
	if end := flexRowsEnd(t, layout); !flexNear(c.X+c.Width, end, 1) {
		t.Errorf("last column ends at %v, rows end at %v", c.X+c.Width, end)
	}
}

// The shares follow the window.
func TestFlexFollowsResize(t *testing.T) {
	w, layout := flexGrid(t, 600, flexColumns(
		GridColumnCfg{Width: gg.SomeF(100), Flex: 1},
		GridColumnCfg{Width: gg.SomeF(100)}), nil)
	before := flexHeader(t, layout, "b").Width
	w.EventFn(&gg.Event{Type: gg.EventResized, WindowWidth: 900, WindowHeight: 400})
	w.TestRender(nil)
	layout = w.TestRender(nil)
	if after := flexHeader(t, layout, "b").Width; !flexNear(after-before, 300, 1) {
		t.Errorf("flex column grew by %v with the window's 300", after-before)
	}
	w.EventFn(&gg.Event{Type: gg.EventResized, WindowWidth: 600, WindowHeight: 400})
	w.TestRender(nil)
	layout = w.TestRender(nil)
	if after := flexHeader(t, layout, "b").Width; !flexNear(after, before, 1) {
		t.Errorf("flex column width %v after the window shrank back, want %v", after, before)
	}
}

// A Fill grid in a container that sizes to its content shares the width
// a wider sibling gives that container, and gives it back when the
// sibling gets narrow: the shares do not widen the container. The
// container may be the view's root, which a Fit width sizes to its
// content too.
func TestFlexFillGridInFitParent(t *testing.T) {
	for _, atRoot := range []bool{false, true} {
		wide := float32(700)
		cfg := DataGridCfg{
			ID: "g",
			Columns: flexColumns(
				GridColumnCfg{Width: gg.SomeF(100), Flex: 1},
				GridColumnCfg{Width: gg.SomeF(100)}),
			Rows:   []GridRow{{ID: "1", Cells: map[string]string{"a": "a1"}}},
			Sizing: gg.FillFill,
		}
		w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 1000, Height: 400})
		w.TestRender(func(w *gg.Window) gg.View {
			fit := gg.Column(gg.ContainerCfg{
				Sizing:  gg.FitFill,
				Padding: gg.NoPadding,
				Content: []gg.View{
					gg.Rectangle(gg.RectangleCfg{Width: wide, Height: 10, Sizing: gg.FixedFixed}),
					New(w, cfg),
				},
			})
			if atRoot {
				return fit
			}
			return gg.Column(gg.ContainerCfg{
				Sizing:  gg.FillFill,
				Padding: gg.NoPadding,
				Content: []gg.View{fit},
			})
		})
		w.TestRender(nil)
		layout := w.TestRender(nil)
		if grid := detailTestFind(t, layout).Shape; grid.Width != wide {
			t.Errorf("root %v: grid width = %v next to a wide sibling, want %v", atRoot, grid.Width, wide)
		}
		c := flexHeader(t, layout, "c")
		if end := flexRowsEnd(t, layout); !flexNear(c.X+c.Width, end, 1) {
			t.Errorf("root %v: last column ends at %v, rows end at %v", atRoot, c.X+c.Width, end)
		}
		wide = 50
		for range 3 {
			w.TestRender(nil)
		}
		layout = w.TestRender(nil)
		if s := flexHeader(t, layout, "b"); s.Width != 100 {
			t.Errorf("root %v: flex column width = %v after the sibling got narrow, want 100", atRoot, s.Width)
		}
		if grid := detailTestFind(t, layout).Shape; grid.Width > 400 {
			t.Errorf("root %v: grid width = %v after the sibling got narrow, want its columns", atRoot, grid.Width)
		}
	}
}

// A grid that settled asks for no more frames, and a settled share
// allocates nothing.
func TestFlexSettles(t *testing.T) {
	columns := flexColumns(
		GridColumnCfg{Width: gg.SomeF(100), Flex: 1},
		GridColumnCfg{Width: gg.SomeF(100), Flex: 2})
	w, _ := flexGrid(t, 800, columns, nil)
	w.TestStep(0)
	if w.TestStep(0) {
		t.Error("grid still rebuilds after it settled")
	}
	base := dataGridColumnWidths("g", columns, w)
	if _, ok := dataGridFlexWidths("g", columns, base, 200, w); !ok {
		t.Fatal("no share of 200 free")
	}
	allocs := testing.AllocsPerRun(20, func() {
		dataGridFlexWidths("g", columns, base, 200, w)
	})
	if allocs != 0 {
		t.Errorf("settled share allocates %v times", allocs)
	}
}

// flexDragHandle drags the resize handle of column colID by dx through
// the window's events, as a user would: focus on the header cell shows
// the handle. The drag must start from shown, the width on screen.
func flexDragHandle(t *testing.T, w *gg.Window, colID string, shown, dx float32) {
	t.Helper()
	if err := w.TestFocus(dataGridHeaderCellID("g", colID)); err != nil {
		t.Fatal(err)
	}
	handle, ok := w.TestRender(nil).FindByID(gg.ScopeID("g", dataGridResizeScope, colID))
	if !ok {
		t.Fatalf("no resize handle on column %q", colID)
	}
	x := handle.Shape.X + handle.Shape.Width/2
	y := handle.Shape.Y + handle.Shape.Height/2
	w.EventFn(&gg.Event{Type: gg.EventMouseDown, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y})
	resize, _ := gg.StateMap[string, dataGridResizeState](w, nsDgResize, capModerate).Get("g")
	if !resize.Active || resize.StartWidth != shown {
		t.Fatalf("drag started = %v from %v, want from the shown width %v",
			resize.Active, resize.StartWidth, shown)
	}
	w.EventFn(&gg.Event{Type: gg.EventMouseMove, MouseButton: gg.MouseLeft, MouseX: x + dx, MouseY: y})
	w.EventFn(&gg.Event{Type: gg.EventMouseUp, MouseButton: gg.MouseLeft, MouseX: x + dx, MouseY: y})
	w.TestRender(nil)
}

// A drag starts from the width on screen. The column then keeps the
// dragged width, and the other flex column takes the free width.
func TestFlexHandResizeStopsFlex(t *testing.T) {
	columns := flexColumns(
		GridColumnCfg{Width: gg.SomeF(100), Flex: 1, Resizable: true},
		GridColumnCfg{Width: gg.SomeF(100), Flex: 1})
	w, layout := flexGrid(t, 800, columns, nil)
	shown := flexHeader(t, layout, "b").Width
	flexDragHandle(t, w, "b", shown, -20)
	layout = w.TestRender(nil)
	b, c := flexHeader(t, layout, "b"), flexHeader(t, layout, "c")
	if !flexNear(b.Width, shown-20, 0.01) {
		t.Errorf("dragged column width = %v, want %v", b.Width, shown-20)
	}
	if end := flexRowsEnd(t, layout); !flexNear(c.X+c.Width, end, 1) {
		t.Errorf("last column ends at %v, rows end at %v", c.X+c.Width, end)
	}
}

// A flex column with no MaxWidth can be dragged past the 600 that caps
// other columns.
func TestFlexHandResizePastDefaultCap(t *testing.T) {
	columns := flexColumns(
		GridColumnCfg{Width: gg.SomeF(100)},
		GridColumnCfg{Width: gg.SomeF(100), Flex: 1, Resizable: true})
	w, layout := flexGrid(t, 1400, columns, nil)
	shown := flexHeader(t, layout, "c").Width
	if shown <= 600 {
		t.Fatalf("flex column width = %v, want past 600", shown)
	}
	flexDragHandle(t, w, "c", shown, -20)
	if got := flexHeader(t, w.TestRender(nil), "c").Width; !flexNear(got, shown-20, 0.01) {
		t.Errorf("dragged column width = %v, want %v", got, shown-20)
	}
}

func TestShareFlexWholePixels(t *testing.T) {
	columns := []GridColumnCfg{
		{ID: "a", Flex: 1}, {ID: "b", Flex: 1}, {ID: "c", Flex: 1},
	}
	base := map[string]float32{"a": 100, "b": 100, "c": 100}
	got := dataGridShareFlex(columns, base, nil, 100)
	var sum float32
	for _, id := range []string{"a", "b", "c"} {
		grow := got[id] - 100
		if grow != float32(math.Floor(float64(grow))) {
			t.Errorf("%s grew by %v, not a whole pixel", id, grow)
		}
		sum += grow
	}
	if sum != 100 {
		t.Errorf("shares add up to %v, want 100", sum)
	}
	if base["a"] != 100 {
		t.Error("the base widths changed")
	}
}

func TestShareFlexSkipsFixedAndFull(t *testing.T) {
	columns := []GridColumnCfg{
		{ID: "a", Flex: 1},
		{ID: "b", Flex: 1, MaxWidth: gg.SomeF(100)},
		{ID: "", Flex: 1},
	}
	base := map[string]float32{"a": 100, "b": 100}
	if got := dataGridShareFlex(columns, base, map[string]bool{"a": true}, 50); got != nil {
		t.Errorf("share = %v, want none: a is fixed, b is full, the third has no ID", got)
	}
}

// A column sized by hand stays fixed when the widths are rebuilt for a
// change of columns, and the mark goes with the column. A column that is
// not a flex column is marked too, in case it becomes one.
func TestFlexFixedSurvivesRebuild(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 800, Height: 400})
	columns := flexColumns(GridColumnCfg{Flex: 1}, GridColumnCfg{Flex: 1})
	dataGridColumnWidths("g", columns, w)
	dataGridSetColumnWidth("g", columns[1], 150, w)
	dataGridSetColumnWidth("g", columns[0], 150, w) // not a flex column
	fixedOf := func() map[string]bool {
		stored, _ := gg.StateMap[string, dataGridColWidths](w, nsDgColWidths, capModerate).Get("g")
		return stored.Fixed
	}
	if got := fixedOf(); !got["a"] || !got["b"] || len(got) != 2 {
		t.Fatalf("fixed = %v, want a and b", got)
	}
	added := append(append([]GridColumnCfg{}, columns...), GridColumnCfg{ID: "d"})
	dataGridColumnWidths("g", added, w)
	if got := fixedOf(); !got["b"] {
		t.Errorf("fixed after a column was added = %v, want b kept", got)
	}
	dataGridColumnWidths("g", []GridColumnCfg{columns[0], columns[2]}, w)
	if got := fixedOf(); !got["a"] || len(got) != 1 {
		t.Errorf("fixed after b was removed = %v, want only a", got)
	}
}

// A full room map of grids no longer shown does not keep a grid from
// its frame: the stale entries go first. A change of width alone asks
// for no frame through the viewport height, so the flex hook must.
func TestFlexFullMapOfStaleGrids(t *testing.T) {
	w, layout := flexGrid(t, 600, flexColumns(
		GridColumnCfg{Width: gg.SomeF(100), Flex: 1},
		GridColumnCfg{Width: gg.SomeF(100)}), nil)
	before := flexHeader(t, layout, "b").Width
	rooms := gg.StateMap[string, float32](w, nsDgFlexRoom, capViewport)
	for i := range capViewport {
		rooms.Set(fmt.Sprintf("gone%d", i), 500)
	}
	if rooms.Contains("g") {
		t.Fatal("the grid's entry was not evicted")
	}
	w.EventFn(&gg.Event{Type: gg.EventResized, WindowWidth: 900, WindowHeight: 400})
	if after := flexHeader(t, w.TestRender(nil), "b").Width; !flexNear(after-before, 300, 1) {
		t.Errorf("flex column grew by %v with the window's 300", after-before)
	}
}

// The shares never add up to more than a fractional free width: rows
// wider than the body would scroll sideways.
func TestShareFlexStaysWithinFree(t *testing.T) {
	columns := []GridColumnCfg{
		{ID: "a", Flex: 1}, {ID: "b", Flex: 1}, {ID: "c", Flex: 1},
	}
	base := map[string]float32{"a": 100, "b": 100, "c": 100}
	for _, free := range []float32{100.6, 100.4, 0.9, 1.5, 2.7} {
		got := dataGridShareFlex(columns, base, nil, free)
		var sum float32
		for _, id := range []string{"a", "b", "c"} {
			sum += got[id] - 100
		}
		if sum > free || sum <= free-1 {
			t.Errorf("free %v: shares add up to %v", free, sum)
		}
	}
}

// Auto-fit keeps a flex column with no MaxWidth at the 600 default: one
// long cell must not make it thousands of pixels wide.
func TestFlexAutoFitKeepsDefaultCap(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 400, Height: 200})
	w.SetTextMeasurer(lineBreakMeasurer{})
	rows := []GridRow{{ID: "1", Cells: map[string]string{"c": strings.Repeat("x", 500)}}}
	for _, tc := range []struct {
		name string
		col  GridColumnCfg
		want float32
	}{
		{"flex", GridColumnCfg{ID: "c", Flex: 1}, 600},
		{"flex with MaxWidth", GridColumnCfg{ID: "c", Flex: 1, MaxWidth: gg.SomeF(900)}, 900},
		{"flex with MinWidth past 600", GridColumnCfg{ID: "c", Flex: 1, MinWidth: gg.SomeF(700)}, 700},
	} {
		got := dataGridAutoFitWidth(rows, gg.TextStyle{}, gg.TextStyle{}, gg.PaddingNone, tc.col, w)
		if got != tc.want {
			t.Errorf("%s: auto-fit width = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// A weight that is not finite counts as none, and huge weights stay
// finite in sum: no column gets a NaN width.
func TestFlexWeightsStayFinite(t *testing.T) {
	inf := float32(math.Inf(1))
	nan := float32(math.NaN())
	for _, tc := range []struct {
		name   string
		b, c   float32
		growsB bool
	}{
		{"+Inf", inf, 1, false},
		{"NaN", nan, 1, false},
		{"-Inf", float32(math.Inf(-1)), 1, false},
		{"two huge", math.MaxFloat32, math.MaxFloat32, true},
	} {
		_, layout := flexGrid(t, 800, flexColumns(
			GridColumnCfg{Width: gg.SomeF(100), Flex: tc.b},
			GridColumnCfg{Width: gg.SomeF(100), Flex: tc.c}), nil)
		b, c := flexHeader(t, layout, "b"), flexHeader(t, layout, "c")
		for _, s := range []gg.Shape{b, c} {
			if !(s.Width >= 100) || math.IsInf(float64(s.Width), 0) {
				t.Errorf("%s: column width = %v", tc.name, s.Width)
			}
		}
		if grew := b.Width > 100; grew != tc.growsB {
			t.Errorf("%s: column b width = %v, want grown %v", tc.name, b.Width, tc.growsB)
		}
		if end := flexRowsEnd(t, layout); !flexNear(c.X+c.Width, end, 1) {
			t.Errorf("%s: last column ends at %v, rows end at %v", tc.name, c.X+c.Width, end)
		}
	}
}

// The content of an open detail row ends where a data row does, less
// the detail padding, so a grid whose flex columns fill it does not
// scroll sideways. This holds in every grid: with or without flex and
// pinned columns, and with the row-delete button, which the detail
// content spans as well.
func TestDetailRowMatchesDataRow(t *testing.T) {
	for _, flex := range []float32{0, 1} {
		for _, pin := range []GridColumnPin{GridColumnPinNone, GridColumnPinLeft} {
			for _, del := range []bool{false, true} {
				name := fmt.Sprintf("flex %v pin %v delete %v", flex, pin, del)
				w, layout := flexGrid(t, 800, flexColumns(
					GridColumnCfg{Width: gg.SomeF(100), Flex: flex, Pin: pin},
					GridColumnCfg{Width: gg.SomeF(100)}), func(c *DataGridCfg) {
					c.ShowCRUDToolbar = del
					c.DetailExpandedRowIDs = map[string]bool{"1": true}
					c.DetailRowView = func(GridRow, *gg.Window) gg.View {
						return gg.Rectangle(gg.RectangleCfg{ID: "dv", Height: 30, Sizing: gg.FillFixed})
					}
				})
				row := detailTestFind(t, layout, "row", "1").Shape
				detail := detailTestFind(t, layout, "detail", "1").Shape
				ids := w.ResolveID("dv")
				if len(ids) != 1 {
					t.Fatalf("%s: detail view IDs %v", name, ids)
				}
				view, _ := layout.FindByID(ids[0])
				got := view.Shape.X + view.Shape.Width
				want := row.X + row.Width - detail.Padding.Right
				if !flexNear(got, want, 0.01) || !flexNear(view.Shape.X, row.X+detail.Padding.Left, 0.01) {
					t.Errorf("%s: detail content at %v..%v, want %v..%v", name,
						view.Shape.X, got, row.X+detail.Padding.Left, want)
				}
				if end := flexRowsEnd(t, layout); detail.X+detail.Width > end+0.01 {
					t.Errorf("%s: detail row ends at %v, past the rows' end %v",
						name, detail.X+detail.Width, end)
				}
			}
		}
	}
}

// A flex column the user has not sized takes its width from the config,
// not from the width it had under an earlier config.
func TestFlexBaseFollowsConfig(t *testing.T) {
	maxWidth := gg.SomeF(150)
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 200, Height: 400})
	view := func(w *gg.Window) gg.View {
		return New(w, DataGridCfg{
			ID: "g",
			Columns: flexColumns(
				GridColumnCfg{Width: gg.SomeF(220), MaxWidth: maxWidth, Flex: 1},
				GridColumnCfg{Width: gg.SomeF(100)}),
			Rows: []GridRow{{ID: "1", Cells: map[string]string{"a": "a1"}}},
		})
	}
	w.TestRender(view)
	layout := w.TestRender(nil)
	if s := flexHeader(t, layout, "b"); s.Width != 150 {
		t.Fatalf("capped width = %v, want 150", s.Width)
	}
	maxWidth = gg.Opt[float32]{}
	w.TestRender(nil)
	layout = w.TestRender(nil)
	if s := flexHeader(t, layout, "b"); s.Width != 220 {
		t.Errorf("width after MaxWidth was removed = %v, want 220", s.Width)
	}
}

// Large weights keep their ratio.
func TestFlexLargeWeightsKeepRatio(t *testing.T) {
	widths := func(k float32) (float32, float32) {
		_, layout := flexGrid(t, 800, flexColumns(
			GridColumnCfg{Width: gg.SomeF(100), Flex: k},
			GridColumnCfg{Width: gg.SomeF(100), Flex: 2 * k}), nil)
		return flexHeader(t, layout, "b").Width, flexHeader(t, layout, "c").Width
	}
	b, c := widths(1)
	for _, k := range []float32{1e6, 1e38} {
		if gb, gc := widths(k); gb != b || gc != c {
			t.Errorf("weights %v and %v: %v and %v, want %v and %v",
				k, 2*k, gb, gc, b, c)
		}
	}
}
