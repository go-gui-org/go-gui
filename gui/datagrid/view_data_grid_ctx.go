package datagrid

import gg "github.com/go-gui-org/go-gui/gui"

// dataGridCtx bundles commonly repeated DataGrid parameters
// to reduce function signatures. Constructed once per frame
// in DataGrid() and passed by value.
type dataGridCtx struct {
	cfg          *DataGridCfg
	columnWidths map[string]float32
	w            *gg.Window
	editingRowID string
	columns      []GridColumnCfg
	// exportaudit:keep — caller-facing config (issue #372)
	RowHeight float32
	focusID   string
	scrollID  string
	// detailHeights holds the measured height of each expanded detail
	// row, by row ID. Nil when no row is expanded, and in a hand-built
	// dctx (tests).
	detailHeights map[string]float32
	// geom places the rows of the scroll body.
	geom dataGridRowGeom
	// frozenExtra is the height the frozen-top detail rows take above
	// one RowHeight each.
	frozenExtra float32
	// rowWidth is the widest a data row gets: the width of its cells.
	// 0 (no limit) in a hand-built dctx (tests).
	rowWidth float32
	// rowClick is what every row's OnClick shares this frame. Nil
	// in a hand-built dctx (tests); dataGridRowView then makes one.
	rowClick *dataGridRowClickCtx
}

// dataGridPresentation is the flattened display row list
// with a data-row-index → display-index map.
type dataGridPresentation struct {
	DataToDisplay map[int]int
	Rows          []dataGridDisplayRow
	// Details holds the display indices of the detail rows, ascending.
	// Nil when no detail row is expanded.
	Details []int
}
