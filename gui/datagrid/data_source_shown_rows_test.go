package datagrid_test

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// SourceStats gives the numbers of the page bar, so an app's own bar
// can show the rows on the screen in its own words (#1623).

func shownWants(t *testing.T, w *gui.Window, when string, first, last, page, pageCount int) {
	t.Helper()
	s := datagrid.GetSourceStats(w, "g")
	if s.FirstRow != first || s.LastRow != last || s.Page != page || s.PageCount != pageCount {
		t.Errorf("%s: rows %d-%d page %d/%d, want rows %d-%d page %d/%d",
			when, s.FirstRow, s.LastRow, s.Page, s.PageCount, first, last, page, pageCount)
	}
}

func TestSourceShownRowsByPosition(t *testing.T) {
	w, cfg, _ := stepGrid(t, datagrid.GridPaginationOffset)
	shownWants(t, w, "first page", 1, 50, 0, 0)
	// A new page size keeps the first row shown: rows 26-75, which no
	// PageIndex names.
	cfg.PageLimit = 25
	renderAgain(t, w)
	stepNext(t, w)
	cfg.PageLimit = 50
	renderAgain(t, w)
	guideWants(t, w, "rows 26-75", "no-26")
	shownWants(t, w, "rows 26-75", 26, 75, 0, 0)
}

// The last row stops at the total, as on the bar.
func TestSourceShownRowsStopAtTotal(t *testing.T) {
	src := pagedSource(300)
	fetch := src.fetch
	src.fetch = func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
		r, err := fetch(req)
		r.RowCount = 280
		return r, err
	}
	w := guideGrid(t, &datagrid.DataGridCfg{DataSource: src, PageLimit: 50, PageIndex: 5})
	guideWants(t, w, "the last page", "Rows 251-280/280")
	shownWants(t, w, "the last page", 251, 280, 0, 0)
}

// A total below the first row shown, as from a source that counts in a
// second query while rows are deleted, does not turn the range around:
// the rows on the screen stay what they are.
func TestSourceShownRowsTotalBelowStart(t *testing.T) {
	src := pagedSource(300)
	fetch := src.fetch
	src.fetch = func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
		r, err := fetch(req)
		r.RowCount = 240
		return r, err
	}
	w := guideGrid(t, &datagrid.DataGridCfg{DataSource: src, PageLimit: 50, PageIndex: 5})
	guideWants(t, w, "a total below the page", "Rows 251-300/240")
	shownWants(t, w, "a total below the page", 251, 300, 0, 0)
}

func TestSourceShownRowsNoRows(t *testing.T) {
	w := guideGrid(t, &datagrid.DataGridCfg{DataSource: pagedSource(0), PageLimit: 50})
	shownWants(t, w, "no rows", 0, 0, 0, 0)
}

// While a page loads and after one that failed, the numbers are those
// of the rows still on the screen.
func TestSourceShownRowsWhileLoadingAndAfterFailure(t *testing.T) {
	var fail, hold atomic.Bool
	gate := make(chan struct{})
	src := pagedSource(300)
	fetch := src.fetch
	src.fetch = func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
		if hold.Load() {
			<-gate
		}
		if fail.Load() {
			return datagrid.GridDataResult{}, errors.New("page fails")
		}
		return fetch(req)
	}
	cfg := &datagrid.DataGridCfg{DataSource: src, PageLimit: 50, PaginationKind: datagrid.GridPaginationOffset}
	w := guideGrid(t, cfg)
	hold.Store(true)
	cfg.PageIndex = 1
	w.TestRender(nil)
	if !datagrid.GetSourceStats(w, "g").Loading {
		t.Fatal("page 2 does not load")
	}
	shownWants(t, w, "while page 2 loads", 1, 50, 0, 0)
	hold.Store(false)
	fail.Store(true)
	close(gate)
	deadline := time.Now().Add(5 * time.Second)
	for datagrid.GetSourceStats(w, "g").LoadError() == "" {
		if time.Now().After(deadline) {
			t.Fatal("page 2 did not fail")
		}
		w.FrameFn()
		w.TestRender(nil)
		time.Sleep(time.Millisecond)
	}
	shownWants(t, w, "after page 2 failed", 1, 50, 0, 0)
}

func TestSourceShownPagesByCursor(t *testing.T) {
	w, _, _ := stepGrid(t, datagrid.GridPaginationCursor)
	shownWants(t, w, "first page", 0, 0, 1, 6)
	stepNext(t, w)
	shownWants(t, w, "second page", 0, 0, 2, 6)
	// Without a total the page count is not known.
	w = guideGrid(t, &datagrid.DataGridCfg{
		DataSource: noTotal{datagrid.NewInMemoryDataSource(guideRows(300))},
		PageLimit:  50, PaginationKind: datagrid.GridPaginationCursor,
	})
	shownWants(t, w, "no total", 0, 0, 1, 0)
	// Started at the app's cursor, the grid cannot count the page.
	w = guideGrid(t, &datagrid.DataGridCfg{
		DataSource: datagrid.NewInMemoryDataSource(guideRows(300)),
		PageLimit:  50, PaginationKind: datagrid.GridPaginationCursor, Cursor: "i:100",
	})
	guideWants(t, w, "the app's cursor", "Rows: 300")
	shownWants(t, w, "the app's cursor", 0, 0, 0, 6)
}
