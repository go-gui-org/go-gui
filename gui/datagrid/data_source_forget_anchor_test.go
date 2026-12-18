package datagrid

import (
	"strconv"
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// The range anchor is part of the selection: a new source starts without
// one, also when a row of the new source has the old anchor's ID (#1606).
func TestNewSourceDropsTheRangeAnchor(t *testing.T) {
	w := gg.NewWindow(gg.WindowCfg{})
	defer w.Close()
	rows := make([]GridRow, 10)
	for i := range rows {
		rows[i] = GridRow{ID: strconv.Itoa(i + 1)}
	}
	cfg := DataGridCfg{ID: "g", DataSource: NewInMemoryDataSource(rows)}
	dataGridResolveSourceCfg(cfg, w)
	dataGridSetAnchor("g", "3", w)

	cfg.DataSource = NewInMemoryDataSource(rows)
	dataGridResolveSourceCfg(cfg, w)
	got := dataGridComputeRowSelection(rows, GridSelection{}, "g", true, true, "5",
		&gg.Event{Modifiers: gg.ModShift}, w)
	if len(got.SelectedRowIDs) != 1 || !got.SelectedRowIDs["5"] {
		t.Errorf("Shift-click on 5 after a new source selected %v, want only 5", got.SelectedRowIDs)
	}
}
