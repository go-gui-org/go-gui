package main

import "testing"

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
