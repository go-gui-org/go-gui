package datagrid_test

import (
	"strconv"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// A page with more rows than the grid asked for has all rows, from the
// first one: the bar and Jump count from there (#1607).

// allRowsGrid shows a source that returns the same n rows, and the
// total n, for every request. asked lists the first row of each
// request.
func allRowsGrid(t *testing.T, cfg *datagrid.DataGridCfg, n int) (*gui.Window, *datagrid.GridSelection, *[]int) {
	t.Helper()
	sel := &datagrid.GridSelection{}
	asked := &[]int{}
	src := pagedSource(0)
	src.fetch = func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
		*asked = append(*asked, req.Page.(datagrid.GridOffsetPageReq).StartIndex+1)
		return datagrid.GridDataResult{Rows: guideRows(n), RowCount: n}, nil
	}
	cfg.DataSource = src
	cfg.PageLimit = 50
	cfg.PaginationKind = datagrid.GridPaginationOffset
	cfg.OnSelectionChange = func(s datagrid.GridSelection, _ gui.EventCtx) { *sel = s }
	return guideGrid(t, cfg), sel, asked
}

func TestJumpInAllRows(t *testing.T) {
	w, sel, asked := allRowsGrid(t, &datagrid.DataGridCfg{}, 300)
	guideWants(t, w, "first load", "Rows 1-300/300")
	if err := w.TestType("g:jump", "120"); err != nil {
		t.Fatal(err)
	}
	if err := w.TestKey("g:jump", gui.KeyEnter, 0); err != nil {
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

// The app's PageIndex asks for rows 101-150; all rows come back. Jump
// then selects from the rows shown, not from row 101 on.
func TestPageIndexWithAllRows(t *testing.T) {
	w, sel, asked := allRowsGrid(t, &datagrid.DataGridCfg{PageSize: 50, PageIndex: 2}, 300)
	guideWants(t, w, "PageIndex 2", "Rows 1-300/300", "no-1")
	if !guideDisabled(t, w, "g:src_prev") {
		t.Error("◀ is on, but the rows shown start at the first")
	}
	if err := w.TestType("g:jump", "120"); err != nil {
		t.Fatal(err)
	}
	if err := w.TestKey("g:jump", gui.KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	guideLoad(t, w, "g")
	w.FrameFn()
	if len(sel.SelectedRowIDs) != 1 || !sel.SelectedRowIDs["120"] {
		t.Errorf("jump to 120 selected %v", sel.SelectedRowIDs)
	}
	if len(*asked) != 1 {
		t.Errorf("requests from rows %v, want one: row 120 is on the screen", *asked)
	}
}

// All rows that fit in one page, with the total, are all rows too,
// whatever position the grid asked for.
func TestPageIndexWithAllRowsInOnePage(t *testing.T) {
	for _, n := range []int{50, 30} {
		w, _, _ := allRowsGrid(t, &datagrid.DataGridCfg{PageSize: 50, PageIndex: 2}, n)
		total := strconv.Itoa(n)
		want := "Rows 1-" + total + "/" + total
		guideWants(t, w, want, want, "no-1")
		if !guideDisabled(t, w, "g:src_prev") {
			t.Errorf("%d rows: ◀ is on, but the rows shown start at the first", n)
		}
	}
}
