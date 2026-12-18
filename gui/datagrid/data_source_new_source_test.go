package datagrid_test

import (
	"errors"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// A grid notices a new DataSource and starts over with it (#1604).

func pagedSource(rows int) *guideFake {
	return &guideFake{
		caps: datagrid.GridDataCapabilities{SupportsOffsetPagination: true, RowCountKnown: true},
		fetch: func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
			p := req.Page.(datagrid.GridOffsetPageReq)
			all := guideRows(rows)
			return datagrid.GridDataResult{Rows: all[min(rows, p.StartIndex):min(rows, p.EndIndex)], RowCount: rows}, nil
		},
	}
}

// swapSource gives the grid another source and waits for its page.
func swapSource(t *testing.T, w *gui.Window, cfg *datagrid.DataGridCfg, src datagrid.DataGridDataSource) {
	t.Helper()
	cfg.DataSource = src
	w.TestRender(nil)
	guideLoad(t, w, cfg.ID)
}

func TestNewSourceStartsOver(t *testing.T) {
	old := pagedSource(120)
	cfg := &datagrid.DataGridCfg{DataSource: old, PageLimit: 50}
	w := guideGrid(t, cfg)
	guideClick(t, w, "g", "g:src_next")
	guideWants(t, w, "second page", "Rows 51-100/120", "no-51")

	next := pagedSource(70)
	next.caps.RowCountKnown = false
	swapSource(t, w, cfg, next)
	guideWants(t, w, "new source", "Rows 1-50/70", "no-1")
	if old.capsCalls != 1 || next.capsCalls != 1 {
		t.Errorf("Capabilities asked %d times of the old source and %d of the new one, want once each",
			old.capsCalls, next.capsCalls)
	}
	// The same source again changes nothing.
	swapSource(t, w, cfg, next)
	if next.capsCalls != 1 {
		t.Errorf("Capabilities asked %d times, want once", next.capsCalls)
	}
}

// The rows of the old source go at once: they never stay beside an error
// of the new one.
func TestNewSourceDropsOldRows(t *testing.T) {
	cfg := &datagrid.DataGridCfg{DataSource: pagedSource(120), PageLimit: 50}
	w := guideGrid(t, cfg)
	down := pagedSource(70)
	down.fetch = func(datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
		return datagrid.GridDataResult{}, errors.New("down")
	}
	swapSource(t, w, cfg, down)
	guideWants(t, w, "new source fails", "Error", "Retry")
	for _, text := range guideTexts(w) {
		if text == "no-1" || text == "Rows 1-50/120" {
			t.Errorf("the old source's %q is still on the screen", text)
		}
	}
}

// Go cannot compare these: one holds a map, the other an interface with
// a map in it. Asked to, it panics. Go compares the fields in order and
// stops at one that differs, so the map comes first.
type sourceWithMap struct {
	tags map[string]bool
	*datagrid.InMemoryDataSource
}

type sourceWithAny struct {
	extra any
	*datagrid.InMemoryDataSource
}

// A source Go cannot compare counts as unchanged, as before #1604. A
// source of another type is noticed.
func TestSourceThatCannotBeCompared(t *testing.T) {
	for _, tc := range []struct {
		name      string
		old, next datagrid.DataGridDataSource
	}{
		{"map", sourceWithMap{map[string]bool{}, datagrid.NewInMemoryDataSource(guideRows(120))},
			sourceWithMap{map[string]bool{}, datagrid.NewInMemoryDataSource(guideRows(70))}},
		{"map in an interface", sourceWithAny{map[string]bool{}, datagrid.NewInMemoryDataSource(guideRows(120))},
			sourceWithAny{map[string]bool{}, datagrid.NewInMemoryDataSource(guideRows(70))}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &datagrid.DataGridCfg{DataSource: tc.old, PageLimit: 50}
			w := guideGrid(t, cfg)
			swapSource(t, w, cfg, tc.next)
			guideWants(t, w, "same type", "Rows 1-50/120")
			swapSource(t, w, cfg, datagrid.NewInMemoryDataSource(guideRows(70)))
			guideWants(t, w, "other type", "Rows 1-50/70")
		})
	}
}

// Unsaved changes and the selection belong to the old source: a Save
// would send them to the new one.
func TestNewSourceDropsUnsavedChanges(t *testing.T) {
	w, app, _ := guideSaveWindow(t)
	guideSelect(w, app, "640")
	if err := w.TestKey("customers", gui.KeyF2, 0); err != nil {
		t.Fatal(err)
	}
	guideEdit(t, w, "iel")
	if guideDisabled(t, w, "customers:crud_save") {
		t.Fatal("Save is off after an edit")
	}

	store := &guideStore{rows: []customer{{640, "Bea"}, {700, "Cy"}}}
	app.Source = &customerTable{customerSource{Query: store.query}, store.inTx}
	w.TestRender(nil)
	guideLoad(t, w, "customers")
	w.FrameFn()
	guideWants(t, w, "new source", "Bea", "Cy")
	if !guideDisabled(t, w, "customers:crud_save") {
		t.Error("Save is on: the change to the old source is still there")
	}
	if len(app.Selection.SelectedRowIDs) != 0 || app.Selection.ActiveRowID != "" {
		t.Errorf("selection %+v, want none", app.Selection)
	}
	if len(store.asked) != 0 {
		t.Errorf("the new source was asked %q", store.asked)
	}
}
