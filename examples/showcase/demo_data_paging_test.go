package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// dataPageWindow shows a page of the data group, tall enough that every
// control is in view, and waits until its grid has loaded.
func dataPageWindow(t *testing.T, page, gridID string) (*gui.Window, *ShowcaseApp) {
	t.Helper()
	app := newShowcaseApp()
	app.SelectedGroup = groupData
	app.SelectedComponent = page
	w := gui.NewTestWindow(t, gui.WindowCfg{State: app, Width: 1200, Height: 1600})
	w.TestRender(mainView)
	dataPageLoad(t, w, gridID)
	return w, app
}

func dataPageLoad(t *testing.T, w *gui.Window, gridID string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		w.FrameFn()
		w.TestRender(nil)
		if !datagrid.GetSourceStats(w, gui.ScopeID(scrollDetail, gridID)).Loading {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("grid %s still loads after 10 s", gridID)
		}
		time.Sleep(time.Millisecond)
	}
}

func dataPageTexts(w *gui.Window) []string {
	var texts []string
	var walk func(l *gui.Layout)
	walk = func(l *gui.Layout) {
		if l.Shape != nil && l.Shape.TC != nil {
			texts = append(texts, l.Shape.TC.Text)
		}
		for i := range l.Children {
			walk(&l.Children[i])
		}
	}
	walk(w.TestRender(nil))
	return texts
}

// pagingClick clicks a control of the paging page and waits for the grid.
func pagingClick(t *testing.T, w *gui.Window, app *ShowcaseApp, parts ...string) {
	t.Helper()
	id := scrollDetail
	for _, p := range parts {
		id = gui.ScopeID(id, p)
	}
	if err := w.TestClick(id); err != nil {
		t.Fatalf("click %s: %v", id, err)
	}
	w.TestRender(nil)
	dataPageLoad(t, w, app.Paging.gridID())
}

func pagingWants(t *testing.T, w *gui.Window, when string, want ...string) {
	t.Helper()
	texts := dataPageTexts(w)
	for _, text := range want {
		if !slices.Contains(texts, text) {
			t.Errorf("%s: no text %q", when, text)
		}
	}
}

func TestDataPagingPageSource(t *testing.T) {
	w, app := dataPageWindow(t, "data_paging", "paging-source")
	pagingWants(t, w, "start", "Rows 1-25/200")
	pagingClick(t, w, app, "paging-source", "src_next")
	pagingWants(t, w, "next page", "Rows 26-50/200")
	app.Paging.PageLimit = 50
	w.TestRender(nil)
	dataPageLoad(t, w, "paging-source")
	pagingWants(t, w, "50 rows per page", "Rows 26-75/200")

	pagingClick(t, w, app, "paging-fail")
	pagingClick(t, w, app, "paging-source", "src_next")
	pagingWants(t, w, "a page that fails", "Error", "Retry")
	pagingClick(t, w, app, "paging-fail")
	pagingClick(t, w, app, "paging-source", "src_retry")
	pagingWants(t, w, "after Retry", "Rows 76-125/200")

	pagingClick(t, w, app, "paging-hide-total")
	pagingWants(t, w, "total not known", "Rows 1-50/?")

	app.Paging.ByCursor = true
	w.TestRender(nil)
	dataPageLoad(t, w, app.Paging.gridID())
	pagingClick(t, w, app, "paging-source-no-total", "src_next")
	pagingWants(t, w, "by cursor", "Rows 51-100/?")
}

func TestDataPagingPageLocal(t *testing.T) {
	w, app := dataPageWindow(t, "data_paging", "paging-source")
	pagingWants(t, w, "start", "Page 1/5", "Rows 1-5/23")
	pagingClick(t, w, app, "paging-last")
	pagingWants(t, w, "Last page", "Page 5/5", "Rows 21-23/23")
	pagingClick(t, w, app, "paging-local", "pager_prev")
	if app.Paging.LocalPage != 3 {
		t.Errorf("after the grid's back button: page %d, want 3", app.Paging.LocalPage)
	}
	pagingClick(t, w, app, "paging-first")
	pagingWants(t, w, "First page", "Page 1/5")
}

// The counters above the Data Source grid read the grid's effective ID.
// With the bare ID they stayed at zero (#1578).
func TestDataSourcePageCounters(t *testing.T) {
	w, _ := dataPageWindow(t, "data_source", "catalog-data-source")
	for _, text := range dataPageTexts(w) {
		if strings.HasPrefix(text, "loading=") {
			if want := "loading=false  req=1  rows=50/200"; text != want {
				t.Errorf("counters = %q, want %q", text, want)
			}
			return
		}
	}
	t.Error("the Data Source page shows no counters")
}
