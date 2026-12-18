package datagrid_test

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// Cases from the review of #1578.

// A new page size fails to load, so the rows and cursors of the old size
// stay. The page they lead to has no number: Dan is the fourth of seven,
// and with two rows per page, page 2 starts with Cleo.
func TestCursorPageNumberAfterFailedPageSize(t *testing.T) {
	src := &pageSource{people: sevenPeople()}
	w, cfg := pageGrid(t, src)
	src.fail = true
	cfg.PageLimit = 2
	w.TestRender(nil)
	guideLoad(t, w, "g")
	pageWants(t, w, "failed", "Ada", "Error Retry Page 1/3")
	src.fail = false
	guideClick(t, w, "g", "g:src_next")
	pageWants(t, w, "forward", "Dan", "Rows: 7")
	guideClick(t, w, "g", "g:src_prev")
	guideClick(t, w, "g", "g:src_prev")
	pageWants(t, w, "first page", "Ada", "Page 1/4")

	// The same on the way back.
	guideClick(t, w, "g", "g:src_next")
	guideClick(t, w, "g", "g:src_next")
	pageWants(t, w, "third page", "Eva", "Page 3/4")
	src.fail = true
	cfg.PageLimit = 3
	w.TestRender(nil)
	guideLoad(t, w, "g")
	src.fail = false
	guideClick(t, w, "g", "g:src_prev")
	pageWants(t, w, "back", "Cleo", "Rows: 7")
}

// PageIndex counts in pages of PageLimit, with or without PageSize
// (#1603; before, it needed PageSize).
func TestGuidePageIndexWithPageLimit(t *testing.T) {
	for _, tc := range []struct {
		pageSize int
		want     string
	}{{0, "Rows 4-6/9"}, {3, "Rows 4-6/9"}, {5, "Rows 4-6/9"}} {
		cfg := &datagrid.DataGridCfg{
			DataSource: datagrid.NewInMemoryDataSource(guideRows(9)),
			PageLimit:  3, PageSize: tc.pageSize,
			PaginationKind: datagrid.GridPaginationOffset,
		}
		w := guideGrid(t, cfg)
		cfg.PageIndex = 1
		w.TestRender(nil)
		guideLoad(t, w, "g")
		guideWants(t, w, "PageIndex 1", tc.want)
	}
}
