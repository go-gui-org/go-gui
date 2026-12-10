package datagrid

import (
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// TestGoldenDataGridToolbar records the toolbar, the column chooser
// popup and the filter row (#1451): the toolbar on one line and, in a
// narrow window, on two; the popup open; the filter row fixed with the
// header and scrolling with the rows, each with a focused input; and
// the filter row's plain cells.
func TestGoldenDataGridToolbar(t *testing.T) {
	popup := gg.ScopeID("g", "col-chooser")
	filter := gg.ScopeID("g", "filter", "name")
	for _, c := range []struct {
		name  string
		width int
		focus string
		open  bool
		mut   func(*DataGridCfg)
	}{
		{name: "data_grid_toolbar", width: 1100},
		{name: "data_grid_toolbar_two_lines", width: 520},
		{name: "data_grid_toolbar_chooser", width: 1100, focus: popup, open: true},
		{name: "data_grid_filter_row_focus", width: 520, focus: filter},
		{name: "data_grid_filter_row_scrolling", width: 520, focus: filter,
			mut: func(c *DataGridCfg) { c.FreezeHeader = new(false) }},
		{name: "data_grid_filter_row_plain", width: 520,
			mut: func(c *DataGridCfg) { c.SizeBorderFilter = gg.NoBorder }},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: c.width, Height: 260})
			w.SetTextMeasurer(dataGridRenderTextMeasurer{})
			w.SetView(func(w *gg.Window) gg.View {
				if c.open {
					gg.StateMap[string, bool](w, nsDgChooserOpen, capModerate).Set("g", true)
				}
				cfg := DataGridCfg{
					ID: "g",
					Columns: []GridColumnCfg{
						{ID: "name", Title: "Name", Width: gg.SomeF(120), Filterable: true},
						{ID: "val", Title: "Value", Width: gg.SomeF(120)},
					},
					Rows:                  makeTestRows(3),
					Sizing:                gg.FillFixed,
					Height:                240,
					ShowQuickFilter:       true,
					ShowColumnChooser:     true,
					ShowCRUDToolbar:       true,
					ShowFilterRow:         true,
					OnQueryChange:         func(GridQueryState, gg.EventCtx) {},
					OnRowsChange:          func([]GridRow, gg.EventCtx) {},
					OnHiddenColumnsChange: func(map[string]bool, gg.EventCtx) {},
				}
				if c.mut != nil {
					c.mut(&cfg)
				}
				return New(w, cfg)
			})
			// The toolbar picks its line count from the frame before.
			w.TestRender(nil)
			w.TestGolden(t, gg.GoldenCfg{Name: c.name, Dir: "testdata/goldens", FocusID: c.focus})
		})
	}
}
