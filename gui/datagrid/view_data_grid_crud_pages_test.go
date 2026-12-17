package datagrid

import (
	"slices"
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// Unsaved changes belong to rows, not to pages (#1578).

func pageRow(id, name, city string) GridRow {
	return GridRow{ID: id, Cells: map[string]string{"name": name, "city": city}}
}

func pageNames(rows []GridRow) []string {
	names := make([]string, len(rows))
	for i, row := range rows {
		names[i] = row.Cells["name"] + "/" + row.Cells["city"]
	}
	return names
}

func wantPage(t *testing.T, when string, state dataGridCrudState, want ...string) {
	t.Helper()
	if got := pageNames(state.WorkingRows); !slices.Equal(got, want) {
		t.Errorf("%s: rows %q, want %q", when, got, want)
	}
}

func changedPage() dataGridCrudState {
	first := []GridRow{pageRow("1", "Ada", "Ulm"), pageRow("2", "Ben", "Ulm"), pageRow("3", "Cleo", "Ulm")}
	return dataGridCrudState{
		CommittedRows: first,
		WorkingRows: []GridRow{pageRow("new", "Gus", ""), pageRow("1", "Ada X", "Ulm"),
			pageRow("3", "Cleo", "Ulm")},
		DraftRowIDs:   map[string]bool{"new": true},
		DirtyRowIDs:   map[string]bool{"new": true, "1": true, "3": true},
		DeletedRowIDs: map[string]bool{"2": true},
	}
}

func TestShowPageCarriesChangesOver(t *testing.T) {
	state := changedPage()
	dataGridCrudShowPage(&state, []GridRow{pageRow("4", "Dan", "Ulm")})
	wantPage(t, "other page", state, "Gus/", "Dan/Ulm")
	if state.DirtyRowIDs["3"] {
		t.Error("row 3 was changed back and still counts as changed")
	}
	create, update, edits, gone := dataGridCrudBuildPayload(state)
	if len(create) != 1 || len(update) != 1 || update[0].Cells["name"] != "Ada X" ||
		!slices.Equal(edits, []GridCellEdit{{RowID: "1", ColID: "name", Value: "Ada X"}}) ||
		!slices.Equal(gone, []string{"2"}) {
		t.Errorf("to save: new %v, changed %v, edits %v, deleted %v", create, update, edits, gone)
	}

	// Someone else has changed the city of row 1 in the meantime: only
	// the cell the user changed is written over it.
	dataGridCrudShowPage(&state, []GridRow{pageRow("1", "Ada", "Bonn"), pageRow("2", "Ben", "Ulm")})
	wantPage(t, "back", state, "Gus/", "Ada X/Bonn")
	if len(state.KeptRows) != 0 {
		t.Errorf("kept %v although the row is on the page", state.KeptRows)
	}
	if _, _, edits, _ = dataGridCrudBuildPayload(state); len(edits) != 1 || edits[0].ColID != "name" {
		t.Errorf("edits %v, want the name only", edits)
	}

	// The source has the new value already: nothing is left to save.
	dataGridCrudShowPage(&state, []GridRow{pageRow("1", "Ada X", "Bonn")})
	if state.DirtyRowIDs["1"] {
		t.Error("row 1 still counts as changed")
	}
}

// A page without rows has the signature 0, like a state that never had a
// page. The changes survive it.
func TestShowPageWithoutRows(t *testing.T) {
	w := gg.NewWindow(gg.WindowCfg{})
	defer w.Close()
	dgCrud := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate)
	dgSrc := gg.StateMap[string, dataGridSourceState](w, nsDgSource, capModerate)
	start := changedPage()
	start.PageShown = true
	start.SourceSignature = dataGridRowsSignature(start.CommittedRows, nil)
	dgCrud.Set("g", start)
	cfg := DataGridCfg{ID: "g", ShowCRUDToolbar: true, DataSource: NewInMemoryDataSource(nil)}
	for _, page := range [][]GridRow{nil, {pageRow("1", "Ada", "Ulm"), pageRow("2", "Ben", "Ulm")}} {
		dgSrc.Set("g", dataGridSourceState{Rows: page, RowsSignature: dataGridRowsSignature(page, nil)})
		cfg.Rows = page
		dataGridCrudResolveCfg(cfg, w)
	}
	state, _ := dgCrud.Get("g")
	wantPage(t, "after a page without rows", state, "Gus/", "Ada X/Ulm")
	if state.SourceChanged {
		t.Error("another page counts as a changed source")
	}

	dataGridCrudCancel("g", "", &gg.Event{}, w)
	state, _ = dgCrud.Get("g")
	wantPage(t, "after Cancel", state, "Ada/Ulm", "Ben/Ulm")
	if dataGridCrudHasUnsaved(state) || state.KeptRows != nil {
		t.Errorf("Cancel left changes: %+v", state)
	}
}

// Cancel also drops a change on another page.
func TestCancelDropsKeptRows(t *testing.T) {
	w := gg.NewWindow(gg.WindowCfg{})
	defer w.Close()
	dgCrud := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate)
	state := changedPage()
	dataGridCrudShowPage(&state, []GridRow{pageRow("4", "Dan", "Ulm")})
	dgCrud.Set("g", state)
	dataGridCrudCancel("g", "", &gg.Event{}, w)
	state, _ = dgCrud.Get("g")
	dataGridCrudShowPage(&state, changedPage().CommittedRows)
	wantPage(t, "first page after Cancel", state, "Ada/Ulm", "Ben/Ulm", "Cleo/Ulm")
}

// After a failed save, Cancel loads the page again: the save may have
// failed because someone else changed a row.
func TestCancelAfterFailedSaveReloads(t *testing.T) {
	for _, failed := range []bool{false, true} {
		w := gg.NewWindow(gg.WindowCfg{})
		dgSrc := gg.StateMap[string, dataGridSourceState](w, nsDgSource, capModerate)
		dgSrc.Set("g", dataGridSourceState{RequestKey: "page 1"})
		gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate).Set("g", changedPage())
		if failed {
			dataGridCrudSaveFailed("g", "no", nil, gg.SoundNone, &gg.Event{}, w)
		}
		dataGridCrudCancel("g", "", &gg.Event{}, w)
		src, _ := dgSrc.Get("g")
		if reload := src.RequestKey == ""; reload != failed {
			t.Errorf("failed %t: reload %t", failed, reload)
		}
		w.Close()
	}
}

// A source that returns a new row without an ID has saved it. The row
// leaves the grid and the selection, or the next Save would save it twice.
func TestCreatedRowWithoutID(t *testing.T) {
	w := gg.NewWindow(gg.WindowCfg{})
	defer w.Close()
	dgCrud := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate)
	dgCrud.Set("g", dataGridCrudState{
		WorkingRows: []GridRow{pageRow("d2", "Gus", ""), pageRow("d1", "Finn", ""), pageRow("1", "Ada", "Ulm")},
		DraftRowIDs: map[string]bool{"d1": true, "d2": true},
		DirtyRowIDs: map[string]bool{"d1": true, "d2": true},
	})
	result := dataGridCrudMutationResult{
		newRows: []GridRow{{ID: "d2"}, {ID: "d1"}},
		created: []GridRow{pageRow("", "Gus", ""), pageRow("8", "Finn", "")},
	}
	var msg string
	var sel GridSelection
	dataGridCrudApplySaveResult("g", result,
		func(m string, _ gg.EventCtx) { msg = m }, nil,
		GridSelection{SelectedRowIDs: map[string]bool{"d1": true, "d2": true}},
		func(s GridSelection, _ gg.EventCtx) { sel = s }, "", gg.SoundNone, w)
	state, _ := dgCrud.Get("g")
	wantPage(t, "after the save", state, "Finn/", "Ada/Ulm")
	if dataGridCrudHasUnsaved(state) || state.SaveError == "" || msg == "" {
		t.Errorf("message %q, state %+v", msg, state)
	}
	if len(sel.SelectedRowIDs) != 1 || !sel.SelectedRowIDs["8"] {
		t.Errorf("selected %v, want the row 8", sel.SelectedRowIDs)
	}
}
