package datagrid_test

import (
	"errors"
	"testing"

	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// The grid shows only rows that belong together: the bar and the
// arrows go with the rows on screen (#1604).

// positionSource pages 120 rows by position. fail is only set between
// fetches, and asked lists the first row of each request.
type positionSource struct {
	fail  bool
	asked []int
}

func (s *positionSource) Capabilities() datagrid.GridDataCapabilities {
	return datagrid.GridDataCapabilities{SupportsOffsetPagination: true, RowCountKnown: true}
}

func (s *positionSource) FetchData(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
	p := req.Page.(datagrid.GridOffsetPageReq)
	s.asked = append(s.asked, p.StartIndex+1)
	if s.fail {
		return datagrid.GridDataResult{}, errors.New("down")
	}
	rows := guideRows(120)
	return datagrid.GridDataResult{Rows: rows[p.StartIndex:min(120, p.EndIndex)], RowCount: 120}, nil
}

func (s *positionSource) MutateData(datagrid.GridMutationRequest) (datagrid.GridMutationResult, error) {
	return datagrid.GridMutationResult{}, errors.New("read only")
}

// askedWants checks the first row of the last request.
func askedWants(t *testing.T, s *positionSource, when string, first int) {
	t.Helper()
	if n := len(s.asked); n == 0 || s.asked[n-1] != first {
		t.Errorf("%s: asked for pages from rows %v, want the last from row %d", when, s.asked, first)
	}
}

// After a page fails to load, the bar shows the rows still on screen,
// and the arrows count from them.
func TestFailedPageKeepsRowNumbers(t *testing.T) {
	src := &positionSource{}
	w := guideGrid(t, &datagrid.DataGridCfg{DataSource: src, PageLimit: 50})
	guideClick(t, w, "g", "g:src_next")
	guideWants(t, w, "second page", "Rows 51-100/120", "no-51")

	src.fail = true
	guideClick(t, w, "g", "g:src_next")
	guideWants(t, w, "third page failed", "Error", "Retry", "Rows 51-100/120", "no-51")
	askedWants(t, src, "third page failed", 101)
	if guideDisabled(t, w, "g:src_next") {
		t.Error("▶ is off, but the rows shown are not the last")
	}
	guideClick(t, w, "g", "g:src_next")
	guideWants(t, w, "▶ again", "Rows 51-100/120", "no-51")
	askedWants(t, src, "▶ again", 101)

	guideClick(t, w, "g", "g:src_prev")
	guideWants(t, w, "◀ after a failure", "Rows 51-100/120", "no-51")
	askedWants(t, src, "◀ after a failure", 1)

	src.fail = false
	guideClick(t, w, "g", "g:src_retry")
	guideWants(t, w, "retry", "Rows 1-50/120", "no-1")
	askedWants(t, src, "retry", 1)
}
