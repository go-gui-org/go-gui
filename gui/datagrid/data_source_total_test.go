package datagrid_test

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// A grid with a DataSource takes its total and its end from the source:
// it ignores the app's cfg.RowCount, and without a total ▶ follows the
// source's HasMore alone, from the first page on (#1617).

// noTotal is a source that sends no count of its rows. Its HasMore is
// that of the source it wraps.
type noTotal struct{ datagrid.DataGridDataSource }

func (n noTotal) Capabilities() datagrid.GridDataCapabilities {
	caps := n.DataGridDataSource.Capabilities()
	caps.RowCountKnown = false
	return caps
}

func (n noTotal) FetchData(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
	res, err := n.DataGridDataSource.FetchData(req)
	res.RowCount = -1
	return res, err
}

func totalGrid(t *testing.T, src datagrid.DataGridDataSource, page int, total *int) *gui.Window {
	t.Helper()
	cfg := &datagrid.DataGridCfg{
		DataSource: src, PageLimit: 50, PageIndex: page,
		PaginationKind: datagrid.GridPaginationOffset, RowCount: total,
	}
	cfg.OnSelectionChange = func(sel datagrid.GridSelection, _ gui.EventCtx) { cfg.Selection = sel }
	return guideGrid(t, cfg)
}

func TestSourceGridIgnoresCfgRowCount(t *testing.T) {
	total := 300
	w := totalGrid(t, noTotal{datagrid.NewInMemoryDataSource(guideRows(300))}, 0, &total)
	guideWants(t, w, "no total from the source", "Rows 1-50/?")
	// Alt+End needs a total, and the app's is not one.
	pageKey(t, w, gui.KeyEnd, gui.ModAlt)
	guideWants(t, w, "Alt+End", "Rows 1-50/?")
	w = totalGrid(t, pagedSource(200), 0, &total)
	guideWants(t, w, "the source's total", "Rows 1-50/200")
}

// The hand test of #1617: the last page is full, and the source says
// that no rows follow. ▶ does not load an empty page.
func TestSourceNextFollowsHasMore(t *testing.T) {
	src := noTotal{datagrid.NewInMemoryDataSource(guideRows(300))}
	w := totalGrid(t, src, 4, nil)
	if !datagrid.GetSourceStats(w, "g").CanNext || guideDisabled(t, w, "g:src_next") {
		t.Error("rows 201-250: ▶ is off although the source has more")
	}
	w = totalGrid(t, src, 5, nil)
	guideWants(t, w, "the last page", "Rows 251-300/?")
	if datagrid.GetSourceStats(w, "g").CanNext || !guideDisabled(t, w, "g:src_next") {
		t.Error("rows 251-300: ▶ is on although the source has no more")
	}
}
