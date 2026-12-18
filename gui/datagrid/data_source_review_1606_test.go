package datagrid_test

import (
	"errors"
	"testing"

	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// Cases from the review of #1606.

// A new source starts on its first page. The app's PageIndex and Cursor
// were for the old one: they apply again only when they change.
func TestNewSourceIgnoresTheOldStartPage(t *testing.T) {
	cfg := &datagrid.DataGridCfg{DataSource: datagrid.NewInMemoryDataSource(guideRows(120)),
		PageSize: 50, PageIndex: 2, PaginationKind: datagrid.GridPaginationOffset}
	w := guideGrid(t, cfg)
	guideWants(t, w, "third page", "Rows 101-120/120")
	swapSource(t, w, cfg, datagrid.NewInMemoryDataSource(guideRows(70)))
	guideWants(t, w, "new source", "Rows 1-50/70", "no-1")
	// A PageIndex that changes with the source applies.
	cfg.PageIndex = 1
	swapSource(t, w, cfg, datagrid.NewInMemoryDataSource(guideRows(90)))
	guideWants(t, w, "new source and PageIndex 1", "Rows 51-90/90", "no-51")

	cur := &datagrid.DataGridCfg{DataSource: datagrid.NewInMemoryDataSource(guideRows(120)),
		PageLimit: 50, Cursor: "i:100", PaginationKind: datagrid.GridPaginationCursor}
	w = guideGrid(t, cur)
	guideWants(t, w, "opened at i:100", "no-101")
	swapSource(t, w, cur, datagrid.NewInMemoryDataSource(guideRows(70)))
	guideWants(t, w, "new source by cursor", "Page 1/2", "no-1")
	// A Cursor that changes with the source applies.
	cur.Cursor = "i:50"
	swapSource(t, w, cur, datagrid.NewInMemoryDataSource(guideRows(90)))
	guideWants(t, w, "new source and Cursor i:50", "no-51")
}

// Another way to page drops the rows, and with them the position they
// were shown at.
func TestKindChangeForgetsThePosition(t *testing.T) {
	fail := false
	src := pagedSource(200)
	src.caps.SupportsCursorPagination = true
	byPosition := src.fetch
	src.fetch = func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
		if fail {
			return datagrid.GridDataResult{}, errors.New("down")
		}
		if _, ok := req.Page.(datagrid.GridCursorPageReq); ok {
			return datagrid.GridDataResult{Rows: guideRows(50), RowCount: 200, NextCursor: "x"}, nil
		}
		return byPosition(req)
	}
	cfg := &datagrid.DataGridCfg{DataSource: src, PageLimit: 50, PaginationKind: datagrid.GridPaginationOffset}
	w := guideGrid(t, cfg)
	guideClick(t, w, "g", "g:src_next")
	guideClick(t, w, "g", "g:src_next")
	guideWants(t, w, "third page", "Rows 101-150/200")
	cfg.PaginationKind = datagrid.GridPaginationCursor
	w.TestRender(nil)
	guideLoad(t, w, "g")
	fail = true
	cfg.PaginationKind = datagrid.GridPaginationOffset
	w.TestRender(nil)
	guideLoad(t, w, "g")
	guideWants(t, w, "back by position, load fails", "Error", "Rows 0/200")
	if !guideDisabled(t, w, "g:src_prev") {
		t.Error("◀ is on without rows")
	}
}
