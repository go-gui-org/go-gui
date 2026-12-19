package main

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
	datagrid "github.com/go-gui-org/go-gui/gui/datagrid"
)

// The first grid of the paging page tells the app where it is, and the
// app's button moves it (#1603).
func TestDataPagingPageFollow(t *testing.T) {
	w, app := dataPageWindow(t, "data_paging", "paging-source")
	pagingClick(t, w, app, "paging-source", "src_next")
	pagingClick(t, w, app, "paging-source", "src_next")
	w.TestRender(nil)
	pagingWants(t, w, "▶ ▶", "Rows 51-75/200")
	if app.Paging.Page != 2 {
		t.Errorf("▶ ▶: the app was told page %d, want 2", app.Paging.Page)
	}
	pagingClick(t, w, app, "paging-app-first")
	pagingWants(t, w, "the app's first page", "Rows 1-25/200")

	app.Paging.ByCursor = true
	w.TestRender(nil)
	dataPageLoad(t, w, pagingGridID)
	pagingClick(t, w, app, "paging-source", "src_next")
	w.TestRender(nil)
	pagingWants(t, w, "▶ by cursor", "Page 2/8")
	if app.Paging.Cursor != "i:25" {
		t.Errorf("▶ by cursor: the app was told %q, want i:25", app.Paging.Cursor)
	}
	pagingClick(t, w, app, "paging-app-first")
	pagingWants(t, w, "the app's first page by cursor", "Page 1/8")
}

// With Your own page bar, the grid's bar is gone and the app's buttons
// page the grid by position and by cursor, and retry a failed page
// (#1603).
func TestDataPagingOwnBar(t *testing.T) {
	w, app := dataPageWindow(t, "data_paging", "paging-source")
	pagingClick(t, w, app, "paging-own-bar")
	if err := w.TestClick(gui.ScopeID(scrollDetail, pagingGridID, "src_next")); err == nil {
		t.Fatal("Your own page bar: the grid still has its ▶")
	}
	pagingClick(t, w, app, "paging-own-next")
	pagingClick(t, w, app, "paging-own-next")
	// The app shows the rows on the screen in its own words (#1623).
	pagingWants(t, w, "Next page twice", "Alan 51", "51 - 75 / 200")
	if app.Paging.Page != 2 {
		t.Errorf("Next page twice: Page %d, want 2", app.Paging.Page)
	}
	pagingClick(t, w, app, "paging-own-prev")
	if app.Paging.Page != 1 {
		t.Errorf("Previous page: Page %d, want 1", app.Paging.Page)
	}

	app.Paging.ByCursor = true
	w.TestRender(nil)
	dataPageLoad(t, w, pagingGridID)
	pagingClick(t, w, app, "paging-own-next")
	pagingWants(t, w, "Next page by cursor", "Grace 26", "page 2 of 8")
	if app.Paging.Cursor != "i:25" {
		t.Errorf("Next page by cursor: Cursor %q, want i:25", app.Paging.Cursor)
	}

	pagingClick(t, w, app, "paging-fail")
	pagingClick(t, w, app, "paging-own-next")
	pagingWants(t, w, "a failed page", "The page did not load.")
	pagingClick(t, w, app, "paging-fail")
	pagingClick(t, w, app, "paging-own-retry")
	if msg := datagrid.GetSourceStats(w, gui.ScopeID(scrollDetail, pagingGridID)).LoadError(); msg != "" {
		t.Errorf("Try again: error %q", msg)
	}
	pagingWants(t, w, "Try again", "Alan 51")
}

// After a failed page, the own Next goes on from the rows shown, as ▶
// does: it asks for the page that failed, and skips none (#1603).
func TestDataPagingOwnBarAfterFailure(t *testing.T) {
	w, app := dataPageWindow(t, "data_paging", "paging-source")
	pagingClick(t, w, app, "paging-own-bar")
	pagingClick(t, w, app, "paging-fail")
	pagingClick(t, w, app, "paging-own-next")
	pagingWants(t, w, "a failed page", "The page did not load.")
	// The grid told the app of the failure once (#1619).
	if app.Paging.LoadErrors != 1 {
		t.Errorf("a failed page: OnLoadError ran %d times, want 1", app.Paging.LoadErrors)
	}
	pagingClick(t, w, app, "paging-fail")
	pagingClick(t, w, app, "paging-own-next")
	pagingWants(t, w, "Next page after a failure", "Grace 26")
	w.TestRender(nil)
	if app.Paging.Page != 1 {
		t.Errorf("Next page after a failure: the app was told page %d, want 1", app.Paging.Page)
	}
}
