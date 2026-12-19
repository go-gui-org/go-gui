package datagrid_test

import (
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// A source must say how it pages. One that says neither way gets no
// request, and the grid shows Error (#1604).
func TestSourceThatPagesNeitherWay(t *testing.T) {
	for _, kind := range []datagrid.GridPaginationKind{datagrid.GridPaginationNone, datagrid.GridPaginationCursor, datagrid.GridPaginationOffset} {
		src := pagedSource(120)
		src.caps.SupportsOffsetPagination = false
		w := guideGrid(t, &datagrid.DataGridCfg{DataSource: src, PageLimit: 50, PaginationKind: kind})
		guideWants(t, w, "first load", "Error", "Retry")
		guideClick(t, w, "g", "g:src_retry")
		guideWants(t, w, "after Retry", "Error", "Retry")
		stats := datagrid.GetSourceStats(w, "g")
		if stats.RequestCount != 0 {
			t.Errorf("kind %d: the source got %d requests", kind, stats.RequestCount)
		}
		if msg := stats.LoadError(); !strings.Contains(msg, "SupportsOffsetPagination") {
			t.Errorf("kind %d: LoadError() = %q", kind, msg)
		}
	}
}

// A source that does not page returns all rows at once. Without a total
// too, ▶ is off: without a total ▶ follows HasMore alone (#1617).
func TestSourceReturnsAllRows(t *testing.T) {
	for _, tc := range []struct {
		name   string
		result datagrid.GridDataResult
		next   bool
		bar    string
	}{
		{"all rows, total", datagrid.GridDataResult{Rows: guideRows(300), RowCount: 300}, false, "Rows 1-300/300"},
		{"all rows, no total", datagrid.GridDataResult{Rows: guideRows(300), RowCount: -1}, false, "Rows 1-300/?"},
		{"all rows, HasMore", datagrid.GridDataResult{Rows: guideRows(300), RowCount: -1, HasMore: true}, true, "Rows 1-300/?"},
		{"a full page, no total", datagrid.GridDataResult{Rows: guideRows(50), RowCount: -1}, false, "Rows 1-50/?"},
		{"a full page, HasMore", datagrid.GridDataResult{Rows: guideRows(50), RowCount: -1, HasMore: true}, true, "Rows 1-50/?"},
		{"a short page, no total", datagrid.GridDataResult{Rows: guideRows(20), RowCount: -1}, false, "Rows 1-20/?"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := pagedSource(0)
			src.fetch = func(datagrid.GridDataRequest) (datagrid.GridDataResult, error) { return tc.result, nil }
			w := guideGrid(t, &datagrid.DataGridCfg{DataSource: src, PageLimit: 50})
			guideWants(t, w, "first page", tc.bar)
			if next := !guideDisabled(t, w, "g:src_next"); next != tc.next {
				t.Errorf("▶ on: %v, want %v", next, tc.next)
			}
		})
	}
}
