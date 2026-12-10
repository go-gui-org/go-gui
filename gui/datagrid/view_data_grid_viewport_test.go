package datagrid

import (
	"math"
	"strconv"
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// Tests for #1406: the grid virtualizes and scrolls against the arranged
// height of its scroll body, not against Height.

const (
	viewportTestRows = 200
	viewportTestRowH = float32(20)
)

// viewportGrid renders a grid of viewportTestRows rows in a 400x600
// window and runs the frames the grid needs to see its arranged body.
func viewportGrid(t *testing.T, mut func(*DataGridCfg)) (*gg.Window, *gg.Layout) {
	t.Helper()
	cfg := DataGridCfg{
		ID:           "g",
		Columns:      []GridColumnCfg{{ID: "name", Title: "Name", Width: gg.SomeF(200)}},
		Rows:         viewportTestData(),
		RowHeight:    viewportTestRowH,
		PaddingCell:  gg.NoPadding,
		FreezeHeader: new(true),
	}
	if mut != nil {
		mut(&cfg)
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 400, Height: 600})
	w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	return w, w.TestRender(nil)
}

func viewportResize(w *gg.Window, width, height int) {
	w.EventFn(&gg.Event{Type: gg.EventResized,
		WindowWidth: width, WindowHeight: height})
}

func viewportTestData() []GridRow {
	rows := make([]GridRow, viewportTestRows)
	for i := range rows {
		rows[i] = GridRow{ID: strconv.Itoa(i),
			Cells: map[string]string{"name": "row " + strconv.Itoa(i)}}
	}
	return rows
}

// viewportRows reports the number of built rows of grid gridID, how many
// of them start inside the 600 high window, and the lowest bottom edge.
func viewportRows(layout *gg.Layout, gridID string) (count, shown int, bottom float32) {
	for i := range viewportTestRows {
		ly, ok := layout.FindByID(gg.ScopeIDN(gridID, "row", i))
		if !ok {
			continue
		}
		count++
		if ly.Shape.Y >= 0 && ly.Shape.Y < 600 {
			shown++
		}
		bottom = max(bottom, ly.Shape.Y+ly.Shape.Height)
	}
	return count, shown, bottom
}

// viewportCheckCovered fails when a part of the scroll body has no row.
func viewportCheckCovered(t *testing.T, layout *gg.Layout) {
	t.Helper()
	body := detailTestFind(t, layout, "scroll").Shape
	want := body.Y + body.Height - body.Padding.Height()
	count, _, bottom := viewportRows(layout, "g")
	if bottom < want {
		t.Errorf("last built row ends at %v, body ends at %v", bottom, want)
	}
	if count >= viewportTestRows {
		t.Errorf("built %d rows: the grid is not virtualized", count)
	}
}

func TestViewportCoversArrangedBody(t *testing.T) {
	for _, c := range []struct {
		name string
		mut  func(*DataGridCfg)
	}{
		{"height 300", func(c *DataGridCfg) { c.Height = 300 }},
		{"height 100", func(c *DataGridCfg) { c.Height = 100 }},
		{"max height 100", func(c *DataGridCfg) { c.MaxHeight = 100 }},
		{"no height", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			w, _ := viewportGrid(t, c.mut)
			w.ScrollVerticalTo(gg.ScopeID("g", "scroll"), -1000)
			viewportCheckCovered(t, w.TestRender(nil))
		})
	}
}

// A Fit grid keeps the viewport from Height: its body height follows its
// content, so it is no measure of the room the grid has.
func TestViewportFitUnchanged(t *testing.T) {
	_, layout := viewportGrid(t, func(c *DataGridCfg) {
		c.Sizing = gg.FitFit
		c.Height = 300
	})
	count, _, _ := viewportRows(layout, "g")
	if count == 0 || count >= 30 {
		t.Errorf("built %d rows, want about one 300 high viewport", count)
	}
}

// A grid that settled on its arranged height asks for no more frames.
func TestViewportSettles(t *testing.T) {
	for _, h := range []float32{0, 100} {
		w, _ := viewportGrid(t, func(c *DataGridCfg) { c.Height = h })
		w.TestStep(0)
		if w.TestStep(0) {
			t.Errorf("height %v: grid still rebuilds after it settled", h)
		}
	}
}

// A body with no room must not turn virtualization off.
func TestViewportCollapsedStaysVirtualized(t *testing.T) {
	w, _ := viewportGrid(t, func(c *DataGridCfg) { c.Height = 100 })
	viewportResize(w, 400, 10)
	w.TestRender(nil)
	if count, _, _ := viewportRows(w.TestRender(nil), "g"); count >= viewportTestRows {
		t.Errorf("built %d rows", count)
	}
}

func TestViewportFollowsResize(t *testing.T) {
	w, _ := viewportGrid(t, func(c *DataGridCfg) { c.Height = 100 })
	viewportResize(w, 400, 800)
	w.TestRender(nil)
	viewportCheckCovered(t, w.TestRender(nil))
}

// Keyboard scroll-into-view measures against the arranged body: a move
// to a row that is on screen already does not scroll.
func TestViewportKeyScroll(t *testing.T) {
	w, layout := viewportGrid(t, func(c *DataGridCfg) {
		c.Height = 100
		c.Selection = GridSelection{ActiveRowID: "10",
			SelectedRowIDs: map[string]bool{"10": true}}
		c.OnSelectionChange = func(GridSelection, gg.EventCtx) {}
	})
	if body := detailTestFind(t, layout, "scroll").Shape; body.Height < 300 {
		t.Fatalf("body height = %v, want the grid to fill", body.Height)
	}
	if err := w.TestKey("g", gg.KeyDown, gg.ModNone); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	_, y, err := w.TestScrollOffset(gg.ScopeID("g", "scroll"))
	if err != nil {
		t.Fatal(err)
	}
	if y != 0 {
		t.Errorf("scroll offset = %v, want 0", y)
	}
}

// viewportUnbounded renders a grid inside parent in a 400x600 window.
// The grid ID is the effective one of "g" under the parent.
func viewportUnbounded(t *testing.T, height float32,
	parent func(grid gg.View) gg.View) *gg.Window {
	t.Helper()
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 400, Height: 600})
	w.TestRender(func(w *gg.Window) gg.View {
		return parent(New(w, DataGridCfg{
			ID:        "g",
			Columns:   []GridColumnCfg{{ID: "name", Title: "Name"}},
			Rows:      viewportTestData(),
			RowHeight: viewportTestRowH,
			Height:    height,
		}))
	})
	return w
}

// In a parent with no height of its own, the body is as high as all of
// its rows. For a grid with Height the window height caps the viewport,
// so the grid stays virtualized and still covers what the window shows.
func TestViewportUnboundedParent(t *testing.T) {
	for _, parent := range []gg.ContainerCfg{
		{ID: "fit", Sizing: gg.FillFit},
		{ID: "page", Sizing: gg.FillFill, Scrollable: true},
	} {
		t.Run(parent.ID, func(t *testing.T) {
			w := viewportUnbounded(t, 300, func(grid gg.View) gg.View {
				c := parent
				c.Content = []gg.View{grid}
				return gg.Column(c)
			})
			count, _, bottom := viewportRows(w.TestRender(nil),
				gg.ScopeID(parent.ID, "g"))
			if count >= viewportTestRows {
				t.Errorf("built %d rows: the grid is not virtualized", count)
			}
			if bottom < 550 {
				t.Errorf("last built row ends at %v, want the window covered",
					bottom)
			}
		})
	}
}

// A grid without Height in such a parent is as long as the page that
// scrolls it. A cap would leave the lower part of the page blank.
func TestViewportNoHeightScrolledPage(t *testing.T) {
	w := viewportUnbounded(t, 0, func(grid gg.View) gg.View {
		return gg.Column(gg.ContainerCfg{
			ID: "page", Sizing: gg.FillFill, Scrollable: true,
			Content: []gg.View{gg.Column(gg.ContainerCfg{
				ID: "fit", Sizing: gg.FillFit, Content: []gg.View{grid},
			})},
		})
	})
	w.TestRender(nil)
	w.ScrollVerticalTo("page", -2000)
	_, shown, _ := viewportRows(w.TestRender(nil), gg.ScopeID("page", "fit", "g"))
	if shown < 20 {
		t.Errorf("%d rows in the window, want the window covered", shown)
	}
}

// More grids than a viewport map holds must still settle. A grid whose
// entry was evicted must not ask for a new frame on every frame. The
// first count is above the other grid state maps, the second above the
// viewport map itself.
func TestViewportManyGridsSettle(t *testing.T) {
	for _, grids := range []int{capModerate + 10, capViewport + 10} {
		t.Run(strconv.Itoa(grids), func(t *testing.T) {
			w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 400, Height: 600})
			w.TestRender(func(w *gg.Window) gg.View {
				content := make([]gg.View, grids)
				for i := range content {
					content[i] = New(w, DataGridCfg{
						ID:      "g" + strconv.Itoa(i),
						Columns: []GridColumnCfg{{ID: "name", Title: "Name"}},
						Rows: []GridRow{{
							ID: "0", Cells: map[string]string{"name": "row"},
						}},
						Height: 100,
					})
				}
				return gg.Column(gg.ContainerCfg{
					ID: "page", Sizing: gg.FillFill, Scrollable: true, Content: content,
				})
			})
			for range 5 {
				w.TestStep(0)
			}
			if w.TestStep(0) {
				t.Error("grids still rebuild after they settled")
			}
		})
	}
}

// A map that is full of entries from grids no longer shown must not
// hold back the correction frame of a new grid.
func TestViewportFullOfStaleEntries(t *testing.T) {
	grid := func(w *gg.Window, id string, height float32) gg.View {
		return New(w, DataGridCfg{
			ID:      id,
			Columns: []GridColumnCfg{{ID: "name", Title: "Name"}},
			Rows:    []GridRow{{ID: "0", Cells: map[string]string{"name": "row"}}},
			Height:  height,
		})
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 400, Height: 600})
	// One view function for both screens: SetView clears the state maps.
	single, builds := false, 0
	w.TestRender(func(w *gg.Window) gg.View {
		if single {
			builds++
			return grid(w, "new", 100)
		}
		content := make([]gg.View, capViewport+10)
		for i := range content {
			content[i] = grid(w, "g"+strconv.Itoa(i), 100)
		}
		return gg.Column(gg.ContainerCfg{
			ID: "page", Sizing: gg.FillFill, Scrollable: true, Content: content,
		})
	})
	for range 5 {
		w.TestStep(0)
	}
	viewports := gg.StateMap[string, float32](w, nsDgViewport, capViewport)
	if viewports.Len() != capViewport {
		t.Fatalf("%d viewports stored, want a full map", viewports.Len())
	}

	// A root FillFill grid takes the window, far from its Height of 100.
	// TestRender runs the correction frame itself, so count the builds.
	single = true
	w.TestRender(nil)
	if builds != 2 {
		t.Errorf("new grid built %d times, want the first and a correction", builds)
	}
	if w.TestStep(0) {
		t.Error("new grid still rebuilds after its correction frame")
	}
	if v := viewports.GetOr("new", 0); v <= 100 {
		t.Errorf("viewport %v, want the arranged body", v)
	}
}

// A body height that is not a number must not become the viewport: the
// row range math turns it into an arbitrary integer. A height that the
// cap or the minimum makes finite is stored as that limit.
func TestViewportAmendNonFinite(t *testing.T) {
	const none = 0 // no entry stored
	nan := float32(math.NaN())
	posInf, negInf := float32(math.Inf(1)), float32(math.Inf(-1))
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 400, Height: 600})
	for _, tc := range []struct {
		capMin, h, want float32
	}{
		{0, nan, none},
		{0, posInf, none},
		{0, negInf, 20},
		{300, nan, none},
		{300, posInf, 600}, // the window height is the cap
		{300, negInf, 20},
	} {
		viewports := gg.StateMap[string, float32](w, nsDgViewport, capViewport)
		viewports.Delete("g")
		amend := dataGridViewportAmend(
			viewports, &dataGridViewportCount{}, "g", 100, 0, 20, tc.capMin)
		layout := &gg.Layout{Shape: &gg.Shape{Height: tc.h}}
		amend(gg.EventCtx{Layout: layout, Window: w})
		v, ok := viewports.Get("g")
		if ok != (tc.want != none) || v != tc.want {
			t.Errorf("cap %v, height %v: stored %v (%t), want %v",
				tc.capMin, tc.h, v, ok, tc.want)
		}
	}
}

// A window with no size has nothing to cap the viewport with. A grid
// with Height keeps that figure; a grid without it builds every row.
func TestViewportZeroSizeWindow(t *testing.T) {
	for _, height := range []float32{0, 300} {
		// Not NewTestWindow: it gives an unsized window a size.
		w := gg.NewWindow(gg.WindowCfg{State: new(int)})
		t.Cleanup(w.Close)
		w.TestRender(func(w *gg.Window) gg.View {
			return New(w, DataGridCfg{ID: "g", Rows: viewportTestData(), Height: height,
				Columns: []GridColumnCfg{{ID: "name", Title: "Name"}}})
		})
		count, _, _ := viewportRows(w.TestRender(nil), "g")
		if virtualized := count < viewportTestRows; virtualized != (height > 0) {
			t.Errorf("height %v: built %d rows", height, count)
		}
	}
}

// Chrome around the body (quick filter, frozen top row, no scrollbar
// strip) is not part of the arranged viewport, and the rows still cover
// the body.
func TestViewportCoversBodyWithChrome(t *testing.T) {
	_, layout := viewportGrid(t, func(c *DataGridCfg) {
		c.Height = 100
		c.ShowQuickFilter = true
		c.FrozenTopRowIDs = []string{"0"}
		c.Scrollbar = gg.ScrollbarHidden
	})
	viewportCheckCovered(t, layout)
}

// End puts the last row at the bottom of the arranged body, not at the
// bottom of a viewport of Height.
func TestViewportEndKey(t *testing.T) {
	w, layout := viewportGrid(t, func(c *DataGridCfg) {
		c.Height = 100
		c.OnSelectionChange = func(GridSelection, gg.EventCtx) {}
	})
	body := detailTestFind(t, layout, "scroll").Shape
	viewport := body.Height - body.Padding.Height()
	overlap := detailTestOverlap(t, layout)
	if err := w.TestKey("g", gg.KeyEnd, gg.ModNone); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	_, y, err := w.TestScrollOffset(gg.ScopeID("g", "scroll"))
	if err != nil {
		t.Fatal(err)
	}
	// The rows overlap by one border (#1450); the last keeps its own.
	want := float32(viewportTestRows)*(viewportTestRowH-overlap) + overlap - viewport
	if got := -y; got < want-1 || got > want+1 {
		t.Errorf("scroll offset = %v, want %v", got, want)
	}
}

// A grid that is taller than the window by its own Cfg builds all that
// the Cfg gives it: a page can scroll to the lower part. The window cap
// is for a grid whose parent gives it no height.
func TestViewportTallerThanWindow(t *testing.T) {
	for _, c := range []struct {
		name string
		mut  func(*DataGridCfg)
	}{
		{"fixed height", func(c *DataGridCfg) {
			c.Height = 1000
			c.Sizing = gg.FillFixed
		}},
		{"max height", func(c *DataGridCfg) { c.MaxHeight = 1000 }},
		{"height under max height", func(c *DataGridCfg) {
			c.Height = 100
			c.MaxHeight = 1000
		}},
		{"min height", func(c *DataGridCfg) {
			c.Height = 100
			c.MinHeight = 1000
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			cfg := DataGridCfg{
				ID:        "g",
				Columns:   []GridColumnCfg{{ID: "name", Title: "Name"}},
				Rows:      viewportTestData(),
				RowHeight: viewportTestRowH,
			}
			c.mut(&cfg)
			w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int),
				Width: 400, Height: 600})
			w.TestRender(func(w *gg.Window) gg.View {
				return gg.Column(gg.ContainerCfg{
					ID: "page", Sizing: gg.FillFill, Scrollable: true,
					Content: []gg.View{gg.Column(gg.ContainerCfg{
						ID: "fit", Sizing: gg.FillFit,
						Content: []gg.View{New(w, cfg)},
					})},
				})
			})
			w.TestRender(nil)
			w.ScrollVerticalTo("page", -500)
			layout := w.TestRender(nil)
			gridID := gg.ScopeID("page", "fit", "g")
			body, ok := layout.FindByID(gg.ScopeID(gridID, "scroll"))
			if !ok {
				t.Fatal("no scroll body")
			}
			want := min(600,
				body.Shape.Y+body.Shape.Height-body.Shape.Padding.Height())
			count, _, bottom := viewportRows(layout, gridID)
			if bottom < want {
				t.Errorf("last built row ends at %v, want %v", bottom, want)
			}
			if count >= viewportTestRows {
				t.Errorf("built %d rows: the grid is not virtualized", count)
			}
		})
	}
}
