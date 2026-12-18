package datagrid_test

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// A page with more rows than the grid asked for has all rows, from the
// first one: the bar and Jump count from there (#1607).

// allRowsGrid shows a source that returns the same 300 rows for every
// request. asked lists the first row of each request.
func allRowsGrid(t *testing.T, cfg *datagrid.DataGridCfg) (*gui.Window, *datagrid.GridSelection, *[]int) {
	t.Helper()
	sel := &datagrid.GridSelection{}
	asked := &[]int{}
	src := pagedSource(0)
	src.fetch = func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
		*asked = append(*asked, req.Page.(datagrid.GridOffsetPageReq).StartIndex+1)
		return datagrid.GridDataResult{Rows: guideRows(300), RowCount: 300}, nil
	}
	cfg.DataSource = src
	cfg.PageLimit = 50
	cfg.PaginationKind = datagrid.GridPaginationOffset
	cfg.OnSelectionChange = func(s datagrid.GridSelection, _ gui.EventCtx) { *sel = s }
	return guideGrid(t, cfg), sel, asked
}

func TestJumpInAllRows(t *testing.T) {
	w, sel, asked := allRowsGrid(t, &datagrid.DataGridCfg{})
	guideWants(t, w, "first load", "Rows 1-300/300")
	if err := w.TestType("g:jump", "120"); err != nil {
		t.Fatal(err)
	}
	guideLoad(t, w, "g")
	w.FrameFn()
	guideWants(t, w, "after the jump", "Rows 1-300/300")
	if len(sel.SelectedRowIDs) != 1 || !sel.SelectedRowIDs["120"] {
		t.Errorf("jump to 120 selected %v", sel.SelectedRowIDs)
	}
	if len(*asked) != 1 {
		t.Errorf("requests from rows %v, want one: row 120 is on the screen", *asked)
	}
}

// The app's PageIndex asks for rows 101-150; all rows come back.
func TestPageIndexWithAllRows(t *testing.T) {
	w, _, _ := allRowsGrid(t, &datagrid.DataGridCfg{PageSize: 50, PageIndex: 2})
	guideWants(t, w, "PageIndex 2", "Rows 1-300/300", "no-1")
	if !guideDisabled(t, w, "g:src_prev") {
		t.Error("◀ is on, but the rows shown start at the first")
	}
}
