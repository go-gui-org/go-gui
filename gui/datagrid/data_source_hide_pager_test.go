package datagrid_test

import (
	"errors"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// An app with its own page buttons hides the page bar. The grid still
// pages; the app reads the load state and the cursors from
// GetSourceStats and retries with RetrySource (#1603).

func pageKey(t *testing.T, w *gui.Window, k gui.KeyCode, mods gui.Modifier) {
	t.Helper()
	if err := w.TestKey("g", k, mods); err != nil {
		t.Fatal(err)
	}
	guideLoad(t, w, "g")
}

// noPageBar fails when the window shows a part of the page bar.
func noPageBar(t *testing.T, w *gui.Window, when string) {
	t.Helper()
	root := w.TestRender(nil)
	for _, id := range []string{"g:src_pager", "g:src_next", "g:pager_next", "g:jump"} {
		if _, found := root.FindByID(id); found {
			t.Errorf("%s: the hidden page bar has %s", when, id)
		}
	}
	texts := guideTexts(w)
	for _, text := range []string{"Jump", "Rows 1-50/300", "Rows 51-100/300"} {
		if slices.Contains(texts, text) {
			t.Errorf("%s: the hidden page bar shows %q", when, text)
		}
	}
}

func TestSourceHiddenPagerStillPages(t *testing.T) {
	w, cfg, told := followGrid(t, datagrid.GridPaginationOffset)
	hidden := false
	cfg.ShowPager = &hidden
	renderAgain(t, w)
	noPageBar(t, w, "first page")
	pageKey(t, w, gui.KeyPageDown, gui.ShortcutModifier())
	renderAgain(t, w)
	guideWants(t, w, "Ctrl+Page Down", "no-51")
	noPageBar(t, w, "second page")
	cfg.PageIndex = 4
	renderAgain(t, w)
	guideWants(t, w, "PageIndex 4", "no-201")
	followWants(t, "hidden bar", told, "1")
}

func TestRowsHiddenPagerStillPages(t *testing.T) {
	hidden := false
	cfg := &datagrid.DataGridCfg{Rows: guideRows(300), PageSize: 50, ShowPager: &hidden}
	cfg.OnPageChange = func(page int, _ gui.EventCtx) { cfg.PageIndex = page }
	w := guideGrid(t, cfg)
	noPageBar(t, w, "first page")
	pageKey(t, w, gui.KeyPageDown, gui.ShortcutModifier())
	if cfg.PageIndex != 1 {
		t.Fatalf("Ctrl+Page Down: PageIndex %d, want 1", cfg.PageIndex)
	}
	renderAgain(t, w)
	guideWants(t, w, "second page", "no-51")
}

func TestRetrySource(t *testing.T) {
	var fail atomic.Bool
	src := pagedSource(300)
	fetch := src.fetch
	src.fetch = func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
		if fail.Load() {
			return datagrid.GridDataResult{}, errors.New("page fails")
		}
		return fetch(req)
	}
	hidden := false
	w := guideGrid(t, &datagrid.DataGridCfg{
		DataSource: src, PageLimit: 50, PaginationKind: datagrid.GridPaginationOffset,
		ShowPager: &hidden,
	})
	// Without an error it asks for nothing.
	asked := datagrid.GetSourceStats(w, "g").RequestCount
	datagrid.RetrySource(w, "g")
	renderAgain(t, w)
	if n := datagrid.GetSourceStats(w, "g").RequestCount; n != asked {
		t.Errorf("RetrySource without an error asked the source %d times", n-asked)
	}
	fail.Store(true)
	pageKey(t, w, gui.KeyPageDown, gui.ShortcutModifier())
	if datagrid.GetSourceStats(w, "g").LoadError() == "" {
		t.Fatal("the failed page shows no error")
	}
	fail.Store(false)
	datagrid.RetrySource(w, "g")
	renderAgain(t, w)
	if err := datagrid.GetSourceStats(w, "g").LoadError(); err != "" {
		t.Fatalf("after RetrySource: error %q", err)
	}
	guideWants(t, w, "after RetrySource", "no-51")
	// An unknown grid is no error.
	datagrid.RetrySource(w, "nothere")
}

// By cursor, the app's own ▶ and ◀ set Cursor to NextCursor and
// PrevCursor.
func TestSourceStatsCursors(t *testing.T) {
	w, cfg, told := followGrid(t, datagrid.GridPaginationCursor)
	hidden := false
	cfg.ShowPager = &hidden
	renderAgain(t, w)
	stats := datagrid.GetSourceStats(w, "g")
	if stats.PrevCursor != "" || stats.NextCursor == "" {
		t.Fatalf("first page: PrevCursor %q, NextCursor %q", stats.PrevCursor, stats.NextCursor)
	}
	cfg.Cursor = stats.NextCursor
	renderAgain(t, w)
	guideWants(t, w, "Cursor = NextCursor", "no-51")
	stats = datagrid.GetSourceStats(w, "g")
	if stats.PrevCursor == "" {
		t.Fatal("second page: no PrevCursor")
	}
	cfg.Cursor = stats.PrevCursor
	renderAgain(t, w)
	guideWants(t, w, "Cursor = PrevCursor", "no-1")
	// The app moved the grid itself: nothing to tell it.
	followWants(t, "app's own buttons", told)
	// By position there are no cursors.
	w, _, _ = followGrid(t, datagrid.GridPaginationOffset)
	if stats = datagrid.GetSourceStats(w, "g"); stats.NextCursor != "" || stats.PrevCursor != "" {
		t.Errorf("by position: NextCursor %q, PrevCursor %q", stats.NextCursor, stats.PrevCursor)
	}
}

// The rows get the height of the hidden bar.
func TestHiddenPagerGivesRowsItsHeight(t *testing.T) {
	bodyHeight := func(show bool) float32 {
		t.Helper()
		cfg := &datagrid.DataGridCfg{
			DataSource: datagrid.NewInMemoryDataSource(guideRows(300)),
			PageLimit:  50, ShowPager: &show,
		}
		w := guideGrid(t, cfg)
		body, ok := w.TestRender(nil).FindByID("g:scroll")
		if !ok {
			t.Fatal("no g:scroll")
		}
		return body.Shape.Height
	}
	shown, hidden := bodyHeight(true), bodyHeight(false)
	if hidden <= shown {
		t.Errorf("rows %v high with the bar hidden, %v with it shown", hidden, shown)
	}
}

// shopOwnBarView is shopOrders of the guide with ShowPager: new(false),
// and shopButtons under it.
func shopOwnBarView(w *gui.Window) gui.View {
	shop := gui.State[shopApp](w)
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill,
		Content: []gui.View{
			datagrid.New(w, datagrid.DataGridCfg{
				ID:             "orders",
				Sizing:         gui.FillFill,
				Columns:        []datagrid.GridColumnCfg{{ID: "name", Title: "Name"}},
				DataSource:     shop.Orders,
				PaginationKind: datagrid.GridPaginationOffset,
				PageLimit:      shopPageRows,
				ShowPager:      new(false),
				PageIndex:      shop.Page,
				OnPageChange: func(page int, ctx gui.EventCtx) {
					gui.State[shopApp](ctx.Window).Page = page
				},
			}),
			shopButtons(w),
		},
	})
}

// The guide's own buttons under a grid without its page bar.
func TestGuideSourceOwnBar(t *testing.T) {
	var fail atomic.Bool
	src := pagedSource(120)
	fetch := src.fetch
	src.fetch = func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
		if fail.Load() {
			return datagrid.GridDataResult{}, errors.New("page fails")
		}
		// RowCount, and no HasMore: Next follows the total.
		return fetch(req)
	}
	app := &shopApp{Orders: src}
	w := guideWindow(t, app, shopOwnBarView, "orders")
	guideClick(t, w, "orders", "orders-next")
	guideWants(t, w, "Next page", "no-51")
	if app.Page != 1 {
		t.Fatalf("Next page: Page %d, want 1", app.Page)
	}
	fail.Store(true)
	guideClick(t, w, "orders", "orders-next")
	guideWants(t, w, "a failed page", "Try again")
	if !guideDisabled(t, w, "orders-next") {
		t.Error("a failed page: Next page is enabled")
	}
	fail.Store(false)
	guideClick(t, w, "orders", "orders-retry")
	guideWants(t, w, "Try again", "no-101")
	if !guideDisabled(t, w, "orders-next") {
		t.Error("last page: Next page is enabled")
	}
}

// loadingApp shows "loading" above its grid while GetSourceStats says
// so, as an app with its own page bar does.
func loadingAppView(w *gui.Window) gui.View {
	app := gui.State[pageApp](w)
	status := "idle"
	if datagrid.GetSourceStats(w, "g").Loading {
		status = "loading"
	}
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill,
		Content: []gui.View{
			gui.Text(gui.TextCfg{Text: status}),
			datagrid.New(w, datagrid.DataGridCfg{
				ID:             "g",
				Sizing:         gui.FillFill,
				Columns:        []datagrid.GridColumnCfg{{ID: "name", Title: "Name"}},
				DataSource:     app.Source,
				PageLimit:      50,
				PaginationKind: datagrid.GridPaginationOffset,
				ShowPager:      new(false),
				PageIndex:      app.Page,
				OnPageChange: func(page int, ctx gui.EventCtx) {
					gui.State[pageApp](ctx.Window).Page = page
				},
			}),
		},
	})
}

// The app's view reads the stats before the grid asks for the page,
// so the grid asks for one more frame when a page starts to load: else
// the app shows Loading only when the page has arrived. Driven by
// FrameFn, as a backend does (see TestSourceReportRebuildsTheApp).
func TestSourceLoadRebuildsTheApp(t *testing.T) {
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	src := pagedSource(300)
	fetch := src.fetch
	var block atomic.Bool
	src.fetch = func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
		if block.Load() {
			<-release
		}
		return fetch(req)
	}
	app := &pageApp{Source: src}
	w := guideWindow(t, app, loadingAppView, "g")
	block.Store(true)
	app.Page = 1 // the app's own Next page
	w.InvalidateLayout()
	w.FrameFn() // the view says idle, then the grid asks for page 2
	if !datagrid.GetSourceStats(w, "g").Loading {
		t.Fatal("the grid did not ask for page 2")
	}
	if !w.FrameFn() {
		t.Error("page 2 loads, but no frame was built to show it")
	}
}

// A source that does not page returns all rows at once: the guide's
// Next has nothing to go to.
func TestGuideSourceOwnBarAllRows(t *testing.T) {
	src := &guideFake{
		caps: datagrid.GridDataCapabilities{SupportsOffsetPagination: true, RowCountKnown: true},
		fetch: func(datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
			return datagrid.GridDataResult{Rows: guideRows(120), RowCount: 120}, nil
		},
	}
	w := guideWindow(t, &shopApp{Orders: src}, shopOwnBarView, "orders")
	if n := datagrid.GetSourceStats(w, "orders").ReceivedCount; n != 120 {
		t.Fatalf("all rows: %d rows received, want 120", n)
	}
	if !guideDisabled(t, w, "orders-next") {
		t.Error("all rows shown: Next page is enabled")
	}
}
