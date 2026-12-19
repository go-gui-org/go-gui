package datagrid_test

import (
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// These tests check GetCRUDStats, the save state of a grid (#1629).

func crudStatsWindow(t *testing.T) (*gui.Window, *customersApp, *guideStore) {
	t.Helper()
	store := &guideStore{rows: []customer{{18, "Eva"}, {640, "Dan"}, {1007, "Ada"}}}
	app := &customersApp{Source: checkedTable{customerTable{customerSource{Query: store.query}, store.inTx}}}
	return guideWindow(t, app, customersGrid, "customers"), app, store
}

func wantCRUDStats(t *testing.T, w *gui.Window, when string, want datagrid.CRUDStats) {
	t.Helper()
	wantCRUDStatsOf(t, w, "customers", when, want)
}

func wantCRUDStatsOf(t *testing.T, w *gui.Window, gridID, when string, want datagrid.CRUDStats) {
	t.Helper()
	if got := datagrid.GetCRUDStats(w, gridID); got != want {
		t.Errorf("%s: stats %+v, want %+v", when, got, want)
	}
}

// Each unsaved row counts once: a new row is not also a changed one,
// and a deleted row is no longer a changed one.
func TestCRUDStatsCounts(t *testing.T) {
	w, app, _ := crudStatsWindow(t)
	wantCRUDStats(t, w, "at the start", datagrid.CRUDStats{})

	guideClick(t, w, "customers", "customers:crud_add")
	guideEdit(t, w, "Gus")
	added := app.Selection.ActiveRowID
	wantCRUDStats(t, w, "after Add", datagrid.CRUDStats{New: 1})

	guideSelect(w, app, "640")
	guideRetype(t, w, "R")
	wantCRUDStats(t, w, "after an edit", datagrid.CRUDStats{New: 1, Changed: 1})
	// The toolbar counts the new row as dirty too: Dirty is New+Changed.
	guideWants(t, w, "the toolbar after an edit", "Draft 1 Dirty 2 Delete 0")

	guideSelect(w, app, "18")
	guideClick(t, w, "customers", "customers:crud_delete")
	wantCRUDStats(t, w, "after Delete", datagrid.CRUDStats{New: 1, Changed: 1, Deleted: 1})

	guideSelect(w, app, "640")
	guideClick(t, w, "customers", "customers:crud_delete")
	wantCRUDStats(t, w, "after deleting the changed row", datagrid.CRUDStats{New: 1, Deleted: 2})

	guideSelect(w, app, added)
	guideClick(t, w, "customers", "customers:crud_delete")
	wantCRUDStats(t, w, "after deleting the new row", datagrid.CRUDStats{Deleted: 2})
}

// SaveError holds the text of a failed save until Cancel, the next edit
// or a save clears it.
func TestCRUDStatsSaveError(t *testing.T) {
	const refused = `Not saved. Start these names with a capital letter: "dan"`
	w, app, store := crudStatsWindow(t)
	refuse := func() {
		t.Helper()
		guideSelect(w, app, "640")
		guideRetype(t, w, "d")
		guideSave(t, w, "customers")
		wantCRUDStats(t, w, "after the refused save", datagrid.CRUDStats{SaveError: refused, Changed: 1})
	}

	refuse()
	guideClick(t, w, "customers", "customers:crud_cancel")
	guideLoad(t, w, "customers")
	wantCRUDStats(t, w, "after Cancel", datagrid.CRUDStats{})

	refuse()
	guideRetype(t, w, "R")
	wantCRUDStats(t, w, "after the next edit", datagrid.CRUDStats{Changed: 1})

	guideSave(t, w, "customers")
	wantCRUDStats(t, w, "after a save that worked", datagrid.CRUDStats{})
	guideStored(t, store, "Eva Ran Ada", "UPDATE customers SET name = Ran WHERE id = 640")
}

// waitingTable saves like checkedTable once release is closed.
type waitingTable struct {
	checkedTable
	release chan struct{}
}

func (s waitingTable) MutateData(req datagrid.GridMutationRequest) (datagrid.GridMutationResult, error) {
	<-s.release
	return s.checkedTable.MutateData(req)
}

func TestCRUDStatsSaving(t *testing.T) {
	w, app, store := crudStatsWindow(t)
	release := make(chan struct{})
	app.Source = waitingTable{app.Source.(checkedTable), release}
	w.TestRender(nil)
	guideLoad(t, w, "customers") // another source loads its page again

	guideSelect(w, app, "640")
	guideRetype(t, w, "R")
	if err := w.TestClick(gui.ScopeID("customers", "crud_save")); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	wantCRUDStats(t, w, "while saving", datagrid.CRUDStats{Saving: true, Changed: 1})

	close(release)
	for deadline := time.Now().Add(10 * time.Second); datagrid.GetCRUDStats(w, "customers").Saving; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the grid still saves after 10 s")
		}
		w.FrameFn() // runs the queued end of the save
	}
	guideLoad(t, w, "customers")
	wantCRUDStats(t, w, "after the save", datagrid.CRUDStats{})
	guideStored(t, store, "Eva Ran Ada", "UPDATE customers SET name = Ran WHERE id = 640")
}

// gridID is the effective ID; any other ID reads as nothing to save.
func TestCRUDStatsGridID(t *testing.T) {
	fresh := gui.NewTestWindow(t, gui.WindowCfg{})
	wantCRUDStatsOf(t, fresh, "customers", "a window without grids", datagrid.CRUDStats{})

	store := &guideStore{rows: []customer{{18, "Eva"}, {640, "Dan"}}}
	app := &customersApp{Source: checkedTable{customerTable{customerSource{Query: store.query}, store.inTx}}}
	w := guideWindow(t, app, func(w *gui.Window) gui.View {
		return gui.Column(gui.ContainerCfg{
			ID: "detail", Sizing: gui.FillFill, SizeBorder: gui.NoBorder,
			Content: []gui.View{customersGrid(w)},
		})
	}, "detail:customers")
	guideClick(t, w, "detail:customers", "detail:customers:crud_add")
	wantCRUDStatsOf(t, w, "detail:customers", "the effective ID", datagrid.CRUDStats{New: 1})
	wantCRUDStatsOf(t, w, "customers", "the bare leaf", datagrid.CRUDStats{})
	wantCRUDStatsOf(t, w, "nope", "an unknown ID", datagrid.CRUDStats{})
}

// A banner built before the grid shows the state of this frame, not of
// the one before.
func TestCRUDStatsBannerAboveGrid(t *testing.T) {
	store := &guideStore{rows: []customer{{18, "Eva"}, {640, "Dan"}}}
	app := &customersApp{Source: checkedTable{customerTable{customerSource{Query: store.query}, store.inTx}}}
	w := guideWindow(t, app, func(w *gui.Window) gui.View {
		stats := datagrid.GetCRUDStats(w, "customers")
		return gui.Column(gui.ContainerCfg{
			Sizing: gui.FillFill, SizeBorder: gui.NoBorder,
			Content: []gui.View{
				gui.Text(gui.TextCfg{Text: "banner: " + stats.SaveError}),
				customersGrid(w),
			},
		})
	}, "customers")
	guideSelect(w, app, "640")
	guideRetype(t, w, "d")
	guideSave(t, w, "customers")
	guideWants(t, w, "after the refused save", `banner: Not saved. Start these names with a capital letter: "dan"`)
	guideClick(t, w, "customers", "customers:crud_cancel")
	guideWants(t, w, "after Cancel", "banner: ")
}

// A grid with Rows and the CRUD toolbar has a save state too.
func TestCRUDStatsRowsGrid(t *testing.T) {
	rows := []datagrid.GridRow{{ID: "1", Cells: map[string]string{"name": "Dan"}}}
	sel := datagrid.GridSelection{ActiveRowID: "1", SelectedRowIDs: map[string]bool{"1": true}}
	w := guideWindow(t, nil, func(w *gui.Window) gui.View {
		return datagrid.New(w, datagrid.DataGridCfg{
			ID: "g", Sizing: gui.FillFill, Rows: rows, ShowCRUDToolbar: true, Selection: sel,
			Columns:      []datagrid.GridColumnCfg{{ID: "name", Title: "Name", Editable: true}},
			OnRowsChange: func(saved []datagrid.GridRow, _ gui.EventCtx) { rows = saved },
		})
	}, "g")
	editor := gui.ScopeIDN("g", "efocus", 0)
	for _, err := range []error{
		w.TestKey("g", gui.KeyF2, 0),
		w.TestKey(editor, gui.KeyEnd, 0),
		w.TestType(editor, "iel"),
		w.TestKey(editor, gui.KeyEnter, 0),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	wantCRUDStatsOf(t, w, "g", "after an edit", datagrid.CRUDStats{Changed: 1})
	guideSave(t, w, "g")
	wantCRUDStatsOf(t, w, "g", "after the save", datagrid.CRUDStats{})
	if rows[0].Cells["name"] != "Daniel" {
		t.Errorf("stored %q", rows[0].Cells["name"])
	}
}
