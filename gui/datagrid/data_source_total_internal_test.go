package datagrid

import (
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// The total a source grid shows elsewhere, such as the search band's
// match count, is the source's: the app's cfg.RowCount is for Rows
// (#1617).
func TestSourceResolvedCfgIgnoresCfgRowCount(t *testing.T) {
	w := gg.NewWindow(gg.WindowCfg{})
	defer w.Close()
	total := 300
	cfg := DataGridCfg{ID: "g", DataSource: NewInMemoryDataSource(nil), RowCount: &total}
	resolved, _, _, _ := dataGridResolveSourceCfg(cfg, w)
	if resolved.RowCount != nil {
		t.Errorf("resolved RowCount %d, want none before the source sent one", *resolved.RowCount)
	}
}
