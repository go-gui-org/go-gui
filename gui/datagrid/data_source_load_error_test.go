package datagrid_test

import (
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// OnLoadError tells the app once for each fetch that fails, so it can
// log or notify without comparing LoadError between frames (#1619).

// loadErrors records the calls of OnLoadError.
type loadErrors struct{ texts []string }

func (l *loadErrors) cfg(src datagrid.DataGridDataSource) *datagrid.DataGridCfg {
	return &datagrid.DataGridCfg{
		DataSource: src, PageLimit: 50, PaginationKind: datagrid.GridPaginationOffset,
		OnLoadError: func(text string, ctx gui.EventCtx) {
			if ctx.Layout != nil || ctx.Window == nil {
				panic("OnLoadError: want a nil Layout and a Window")
			}
			l.texts = append(l.texts, text)
		},
	}
}

func (l *loadErrors) want(t *testing.T, when string, n int) {
	t.Helper()
	if len(l.texts) != n {
		t.Errorf("%s: OnLoadError ran %d times (%q), want %d", when, len(l.texts), l.texts, n)
	}
}

func TestOnLoadErrorOncePerFailure(t *testing.T) {
	var fail atomic.Bool
	fail.Store(true)
	src := pagedSource(300)
	fetch := src.fetch
	src.fetch = func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
		if fail.Load() {
			return datagrid.GridDataResult{}, errors.New("db down")
		}
		return fetch(req)
	}
	var calls loadErrors
	w := guideGrid(t, calls.cfg(src))
	calls.want(t, "the first page fails", 1)
	if len(calls.texts) == 1 && calls.texts[0] != "db down" {
		t.Errorf("text %q, want %q", calls.texts[0], "db down")
	}
	renderAgain(t, w)
	calls.want(t, "a frame more", 1)
	// The same failure again is a new one.
	datagrid.RetrySource(w, "g")
	renderAgain(t, w)
	calls.want(t, "the retry fails too", 2)
	fail.Store(false)
	datagrid.RetrySource(w, "g")
	renderAgain(t, w)
	calls.want(t, "the retry loads", 2)
}

// A fetch that a newer one replaced does not tell the app: its result
// is no longer the grid's.
func TestOnLoadErrorNotForReplacedFetch(t *testing.T) {
	started := make(chan struct{})
	gate := make(chan struct{})
	done := make(chan struct{})
	src := pagedSource(300)
	fetch := src.fetch
	src.fetch = func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
		if req.Page.(datagrid.GridOffsetPageReq).StartIndex == 50 {
			defer close(done)
			close(started)
			<-gate
			return datagrid.GridDataResult{}, errors.New("late failure")
		}
		return fetch(req)
	}
	var calls loadErrors
	cfg := calls.cfg(src)
	w := guideGrid(t, cfg)
	cfg.PageIndex = 1
	w.TestRender(nil) // the fetch of page 2 waits at the gate
	// Replaced only once it runs: a fetch cancelled before it starts
	// never calls the source.
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("the fetch of page 2 did not start")
	}
	cfg.PageIndex = 2
	renderAgain(t, w)
	guideWants(t, w, "page 3", "Rows 101-150/300")
	close(gate)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the held fetch did not return")
	}
	for range 20 {
		w.FrameFn()
		time.Sleep(time.Millisecond)
	}
	calls.want(t, "the replaced fetch failed", 0)
}

// A source that pages neither way fails before any fetch; the app hears
// of it once.
func TestOnLoadErrorSetupError(t *testing.T) {
	src := pagedSource(0)
	src.caps = datagrid.GridDataCapabilities{}
	var calls loadErrors
	w := guideGrid(t, calls.cfg(src))
	w.FrameFn()
	renderAgain(t, w)
	calls.want(t, "a source that pages neither way", 1)
	if len(calls.texts) == 1 && !strings.Contains(calls.texts[0], "SupportsOffsetPagination") {
		t.Errorf("text %q does not name the setting", calls.texts[0])
	}
}
