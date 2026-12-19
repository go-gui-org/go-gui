package datagrid_test

import (
	"errors"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// An app's own page buttons call SourceNextPage and SourcePrevPage and
// read CanNext and CanPrev: they step as ◀ and ▶ of the grid's bar do,
// from the rows shown (#1603).

// stepGrid is followGrid without its page bar.
func stepGrid(t *testing.T, kind datagrid.GridPaginationKind) (*gui.Window, *datagrid.DataGridCfg, *[]string) {
	t.Helper()
	w, cfg, told := followGrid(t, kind)
	cfg.ShowPager = new(false)
	renderAgain(t, w)
	return w, cfg, told
}

func stepNext(t *testing.T, w *gui.Window) {
	t.Helper()
	datagrid.SourceNextPage(w, "g")
	renderAgain(t, w)
}

func stepPrev(t *testing.T, w *gui.Window) {
	t.Helper()
	datagrid.SourcePrevPage(w, "g")
	renderAgain(t, w)
}

func canStep(t *testing.T, w *gui.Window, when string, prev, next bool) {
	t.Helper()
	stats := datagrid.GetSourceStats(w, "g")
	if stats.CanPrev != prev || stats.CanNext != next {
		t.Errorf("%s: CanPrev %t CanNext %t, want %t %t", when, stats.CanPrev, stats.CanNext, prev, next)
	}
}

func TestSourceStepByPosition(t *testing.T) {
	w, cfg, told := stepGrid(t, datagrid.GridPaginationOffset)
	canStep(t, w, "first page", false, true)
	stepNext(t, w)
	guideWants(t, w, "SourceNextPage", "no-51")
	canStep(t, w, "second page", true, true)
	// Two clicks before the next frame step from the rows shown, so
	// both ask for the same page.
	datagrid.SourceNextPage(w, "g")
	stepNext(t, w)
	guideWants(t, w, "SourceNextPage twice in a frame", "no-101")
	stepPrev(t, w)
	guideWants(t, w, "SourcePrevPage", "no-51")
	renderAgain(t, w)
	followWants(t, "steps", told, "1", "2", "1")
	// The last page: nothing to go to.
	cfg.PageIndex = 5
	renderAgain(t, w)
	canStep(t, w, "last page", true, false)
	asked := datagrid.GetSourceStats(w, "g").RequestCount
	stepNext(t, w)
	if n := datagrid.GetSourceStats(w, "g").RequestCount; n != asked {
		t.Errorf("SourceNextPage on the last page asked %d times", n-asked)
	}
	// An unknown grid is no error.
	datagrid.SourceNextPage(w, "nothere")
	datagrid.SourcePrevPage(w, "nothere")
}

// A new page size keeps the first row shown, so the page shown need not
// start where a page of that size starts.
func TestSourceStepAfterPageSize(t *testing.T) {
	w, cfg, _ := stepGrid(t, datagrid.GridPaginationOffset)
	cfg.PageLimit = 25
	renderAgain(t, w)
	stepNext(t, w)
	cfg.PageLimit = 50 // rows 26-75: page 0 counts from row 1
	renderAgain(t, w)
	guideWants(t, w, "50 a page from row 26", "no-26")
	canStep(t, w, "rows 26-75", true, true)
	stepNext(t, w)
	guideWants(t, w, "SourceNextPage from row 26", "no-76")
	stepPrev(t, w)
	stepPrev(t, w)
	guideWants(t, w, "SourcePrevPage twice from row 76", "no-1")
	// Rows 276-300, then 50 a page: the grid reports page 5, and
	// 5*50+25 < 300 would say there is one more. There is not.
	cfg.PageLimit = 25
	cfg.PageIndex = 11
	renderAgain(t, w)
	cfg.PageLimit = 50
	renderAgain(t, w)
	guideWants(t, w, "rows 276-300, 50 a page", "no-276")
	canStep(t, w, "rows 276-300, 50 a page", true, false)
}

// A source that tells no total: ▶ follows its HasMore, as the bar's ▶
// does (#1617).
func TestSourceStepUnknownTotal(t *testing.T) {
	src := pagedSource(120)
	src.caps.RowCountKnown = false
	fetch := src.fetch
	src.fetch = func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
		r, err := fetch(req)
		r.RowCount = -1
		r.HasMore = req.Page.(datagrid.GridOffsetPageReq).EndIndex < 120
		return r, err
	}
	w := guideGrid(t, &datagrid.DataGridCfg{
		DataSource: src, PageLimit: 50, PaginationKind: datagrid.GridPaginationOffset,
		ShowPager: new(false),
	})
	canStep(t, w, "a full page, no total", false, true)
	stepNext(t, w)
	stepNext(t, w)
	guideWants(t, w, "the short last page", "no-101")
	canStep(t, w, "the short last page", true, false)
}

func TestSourceStepByCursor(t *testing.T) {
	w, _, told := stepGrid(t, datagrid.GridPaginationCursor)
	canStep(t, w, "first page", false, true)
	stepNext(t, w)
	guideWants(t, w, "SourceNextPage", "no-51")
	stepPrev(t, w)
	guideWants(t, w, "SourcePrevPage", "no-1")
	renderAgain(t, w)
	followWants(t, "steps by cursor", told, "cursor i:50", "cursor i:0")
}

// After a page fails, the rows before stay, and the next step goes on
// from them: it asks for the page that failed, not the one after it.
func TestSourceStepAfterFailure(t *testing.T) {
	var fail atomic.Bool
	src := pagedSource(300)
	fetch := src.fetch
	src.fetch = func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
		if fail.Load() {
			return datagrid.GridDataResult{}, errors.New("page fails")
		}
		return fetch(req)
	}
	w := guideGrid(t, &datagrid.DataGridCfg{
		DataSource: src, PageLimit: 50, PaginationKind: datagrid.GridPaginationOffset,
		ShowPager: new(false),
	})
	fail.Store(true)
	stepNext(t, w)
	if datagrid.GetSourceStats(w, "g").LoadError() == "" {
		t.Fatal("the failed page shows no error")
	}
	canStep(t, w, "a failed page", false, true)
	fail.Store(false)
	stepNext(t, w)
	guideWants(t, w, "SourceNextPage after a failure", "no-51")
	if err := datagrid.GetSourceStats(w, "g").LoadError(); err != "" {
		t.Errorf("after the step: error %q", err)
	}
}

// A page size that failed to load leaves the rows of the old size on
// screen. The step goes on from them and not back to the last page of
// the new size: rows 81-90 of 100, then 50 a page that fails, gives
// rows 91-100, not 51-100. ▶ of the bar shares it.
func TestSourceStepAfterFailedPageSize(t *testing.T) {
	for _, bar := range []bool{false, true} {
		var fail atomic.Bool
		src := pagedSource(100)
		fetch := src.fetch
		src.fetch = func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
			if fail.Load() {
				return datagrid.GridDataResult{}, errors.New("page fails")
			}
			return fetch(req)
		}
		cfg := &datagrid.DataGridCfg{
			DataSource: src, PageLimit: 10, PageIndex: 8,
			PaginationKind: datagrid.GridPaginationOffset, ShowPager: new(bar),
		}
		w := guideGrid(t, cfg)
		guideWants(t, w, "page 9", "no-81")
		fail.Store(true)
		cfg.PageLimit = 50
		renderAgain(t, w)
		if datagrid.GetSourceStats(w, "g").LoadError() == "" {
			t.Fatal("the failed page size shows no error")
		}
		fail.Store(false)
		if bar {
			guideClick(t, w, "g", "g:src_next")
			renderAgain(t, w)
		} else {
			stepNext(t, w)
		}
		guideWants(t, w, "step after the failed page size", "no-91", "no-100")
		if slices.Contains(guideTexts(w), "no-51") {
			t.Errorf("bar %t: the step went back to row 51", bar)
		}
	}
}

// After a page size that failed, the step starts right after the rows
// shown, as by cursor: rows 1-10, then 50 a page that fails, gives rows
// 11-60, not 51-100.
func TestSourceStepRightAfterRowsShown(t *testing.T) {
	for _, bar := range []bool{false, true} {
		var fail atomic.Bool
		src := pagedSource(300)
		fetch := src.fetch
		src.fetch = func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
			if fail.Load() {
				return datagrid.GridDataResult{}, errors.New("page fails")
			}
			return fetch(req)
		}
		cfg := &datagrid.DataGridCfg{
			DataSource: src, PageLimit: 10,
			PaginationKind: datagrid.GridPaginationOffset, ShowPager: new(bar),
		}
		w := guideGrid(t, cfg)
		fail.Store(true)
		cfg.PageLimit = 50
		renderAgain(t, w)
		fail.Store(false)
		if bar {
			guideClick(t, w, "g", "g:src_next")
			renderAgain(t, w)
		} else {
			stepNext(t, w)
		}
		guideWants(t, w, "step after the failed page size", "no-11")
		if slices.Contains(guideTexts(w), "no-51") {
			t.Errorf("bar %t: the step skipped to row 51", bar)
		}
	}
}

// A source that reports more rows than it gives leaves an empty page on
// screen. The step does not ask for that page again.
func TestSourceStepAfterEmptyPage(t *testing.T) {
	var fail atomic.Bool
	var asked []int
	src := pagedSource(100)
	fetch := src.fetch
	src.fetch = func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
		p := req.Page.(datagrid.GridOffsetPageReq)
		asked = append(asked, p.StartIndex)
		if fail.Load() {
			return datagrid.GridDataResult{}, errors.New("page fails")
		}
		if p.StartIndex >= 95 {
			return datagrid.GridDataResult{RowCount: 100}, nil
		}
		return fetch(req)
	}
	cfg := &datagrid.DataGridCfg{
		DataSource: src, PageLimit: 5, PageIndex: 19,
		PaginationKind: datagrid.GridPaginationOffset, ShowPager: new(false),
	}
	w := guideGrid(t, cfg)
	fail.Store(true)
	cfg.PageLimit = 10
	renderAgain(t, w)
	fail.Store(false)
	stepNext(t, w)
	if last := asked[len(asked)-1]; last == 95 {
		t.Errorf("the step asked for the empty page again: %v", asked)
	}
}
