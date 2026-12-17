package datagrid

import (
	"errors"
	"slices"
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// Cases from the review of #1578.

// A source that can add rows but not delete them: the user can still
// drop a new row, which the source does not have yet.
func TestNewRowCanBeDroppedWithoutDelete(t *testing.T) {
	for _, how := range []string{"button", "key"} {
		g := newBlockedGrid(t, GridDataCapabilities{SupportsCreate: true}, GridPaginationOffset, "a", "b")
		g.selectRow("a")
		if !g.disabled(t, "g:crud_delete") {
			t.Fatal("Delete is on for a row the source cannot delete")
		}
		g.key(t, gg.KeyInsert)
		first := g.sel.ActiveRowID
		g.key(t, gg.KeyInsert)
		second := g.sel.ActiveRowID
		if len(g.crud().DraftRowIDs) != 2 {
			t.Fatalf("new rows: %v", g.crud().DraftRowIDs)
		}
		// With a saved row selected too, only the new one goes.
		g.sel = GridSelection{ActiveRowID: second, SelectedRowIDs: map[string]bool{second: true, "a": true}}
		g.w.SetFocus("g")
		g.w.TestRender(nil)
		if how == "button" {
			if g.disabled(t, "g:crud_delete") {
				t.Fatal("Delete is off for a new row")
			}
			if err := g.w.TestClick("g:crud_delete"); err != nil {
				t.Fatal(err)
			}
		} else {
			g.key(t, gg.KeyDelete)
		}
		state := g.crud()
		if len(state.DraftRowIDs) != 1 || !state.DraftRowIDs[first] || len(state.DeletedRowIDs) != 0 {
			t.Errorf("%s: new rows %v, deleted %v; want only %s left and nothing deleted",
				how, state.DraftRowIDs, state.DeletedRowIDs, first)
		}
		if !g.sel.SelectedRowIDs["a"] {
			t.Errorf("%s: row a lost its selection: %v", how, g.sel.SelectedRowIDs)
		}
		if _, ok := g.w.TestRender(nil).FindByID(gg.ScopeID("g", "row-delete", "a")); ok {
			t.Errorf("%s: a row has a delete button", how)
		}
	}
}

// A row the source has is not a new row, also when its ID looks like the
// temporary ID of one. A source that cannot delete keeps it.
func TestSavedRowWithDraftLikeIDStays(t *testing.T) {
	saved := dataGridDraftRowIDPrefix("g") + "7"
	g := newBlockedGrid(t, GridDataCapabilities{SupportsCreate: true}, GridPaginationOffset, saved, "b")
	g.selectRow(saved)
	if !g.disabled(t, "g:crud_delete") {
		t.Error("Delete is on for a row the source cannot delete")
	}
	g.key(t, gg.KeyDelete)
	if state := g.crud(); dataGridCrudHasUnsaved(state) || len(state.WorkingRows) != 2 {
		t.Errorf("the row was deleted: %+v", state)
	}
}

// Only the exact form of an ID the grid makes counts as one. An ID of
// the app's own may begin the same way.
func TestRowIDsThatLookLikeTheGridsOwn(t *testing.T) {
	for id, want := range map[string]bool{
		"__src_o_12":                   true,
		"__src_cx_00000000000000ff_3":  true,
		"__src_o_customer":             false,
		"__src_o_":                     false,
		"__src_cx_customer_3":          false,
		"__src_cx_00000000000000ff_x":  false,
		"__src_cx_00000000000000ff":    false,
		"__src_cx_00000000000000fg_3":  false,
		"__src_cx_000000000000000ff_3": false,
	} {
		if got := dataGridSourceMadeRowID(id); got != want {
			t.Errorf("made by the grid, %q: %v, want %v", id, got, want)
		}
	}
	for id, want := range map[string]bool{
		"__draft_a_b_7":      true,
		"__draft_a_b_":       false,
		"__draft_a_b_x":      false,
		"__draft_customer":   false,
		"__draft_other_7":    false,
		"__draft_a_b_7_more": false,
	} {
		if got := dataGridIsDraftRowID("a:b", id); got != want {
			t.Errorf("new row of grid a:b, %q: %v, want %v", id, got, want)
		}
	}

	// Such rows of a source can be deleted, also from another page.
	g := newDeleteGrid(t, "__src_o_customer", "__draft_customer", "3", "4")
	g.selectRow("__src_o_customer")
	if g.disabled(t, "g:crud_delete") || g.disabled(t, gg.ScopeID("g", "row-delete", "__src_o_customer")) {
		t.Error("a row with an ID of the app's own cannot be deleted")
	}
	g.click(t, "g:src_next")
	g.selectRows("__src_o_customer", "__draft_customer")
	g.click(t, "g:crud_delete")
	g.wantDeleted(t, "from the second page", "__draft_customer", "__src_o_customer")
}

// A grid with plain Rows makes no IDs, so no ID is one of its own.
func TestRowsWithSourceLikeIDCanBeDeleted(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})
	sel := GridSelection{SelectedRowIDs: map[string]bool{"__src_o_1": true}}
	w.TestRender(func(w *gg.Window) gg.View {
		return New(w, DataGridCfg{ID: "g", Sizing: gg.FillFill, ShowCRUDToolbar: true, Selection: sel,
			Columns: []GridColumnCfg{{ID: "name", Title: "Name"}},
			Rows:    []GridRow{pageRow("__src_o_1", "Ada", ""), pageRow("2", "Ben", "")}})
	})
	for _, id := range []string{"g:crud_delete", gg.ScopeID("g", "row-delete", "__src_o_1")} {
		if l, ok := w.TestRender(nil).FindByID(id); !ok || l.Shape.Disabled {
			t.Errorf("%s is off or missing", id)
		}
	}
	if err := w.TestClick("g:crud_delete"); err != nil {
		t.Fatal(err)
	}
	state, _ := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate).Get("g")
	if got := sortedMapKeys(state.DeletedRowIDs); !slices.Equal(got, []string{"__src_o_1"}) {
		t.Errorf("deleted %q", got)
	}
}

// refusingSource saves nothing while refuse is set.
type refusingSource struct {
	*InMemoryDataSource
	refuse *bool
}

func (s refusingSource) MutateData(req GridMutationRequest) (GridMutationResult, error) {
	if *s.refuse {
		return GridMutationResult{}, errors.New("refused")
	}
	return s.InMemoryDataSource.MutateData(req)
}

// After a failed save, Cancel loads the page again, also when the user
// has changed something in between. That change clears the error text.
func TestCancelReloadsAfterFailedSaveAndEdit(t *testing.T) {
	refuse := true
	src := refusingSource{NewInMemoryDataSource([]GridRow{pageRow("1", "Ada", ""), pageRow("2", "Ben", "")}), &refuse}
	g := &blockedGrid{w: gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})}
	g.w.TestRender(func(w *gg.Window) gg.View {
		return New(w, DataGridCfg{ID: "g", Sizing: gg.FillFill, ShowCRUDToolbar: true, DataSource: src,
			Columns:   []GridColumnCfg{{ID: "name", Title: "Name", Editable: true}},
			Selection: g.sel, OnSelectionChange: func(s GridSelection, _ gg.EventCtx) { g.sel = s }})
	})
	g.wait(t)
	click := func(id string) {
		t.Helper()
		if err := g.w.TestClick(id); err != nil {
			t.Fatal(err)
		}
		g.wait(t)
	}
	g.selectRow("1")
	click("g:crud_delete")
	click("g:crud_save")
	if g.crud().SaveError == "" {
		t.Fatal("the save did not fail")
	}
	// Someone else changes Ben. That may be why the save failed.
	src.Rows[1].Cells["name"] = "Benno"
	click("g:crud_add")
	if g.crud().SaveError != "" {
		t.Fatal("the test expects that a change clears the error")
	}
	click("g:crud_cancel")
	if got := pageNames(g.crud().WorkingRows); !slices.Equal(got, []string{"Ada/", "Benno/"}) {
		t.Errorf("after Cancel: %q, want the page as the source has it now", got)
	}
	if g.crud().PageStale {
		t.Error("the page still counts as out of date")
	}
}

// A save fails, and the user then drops the only change, a new row.
// Nothing is left to cancel, so the grid loads the page again itself.
func TestDroppingLastChangeAfterFailedSaveReloads(t *testing.T) {
	refuse := true
	src := refusingSource{NewInMemoryDataSource([]GridRow{pageRow("1", "Ada", ""), pageRow("2", "Ben", "")}), &refuse}
	g := &blockedGrid{w: gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})}
	g.w.TestRender(func(w *gg.Window) gg.View {
		return New(w, DataGridCfg{ID: "g", Sizing: gg.FillFill, ShowCRUDToolbar: true, DataSource: src,
			Columns:   []GridColumnCfg{{ID: "name", Title: "Name", Editable: true}},
			Selection: g.sel, OnSelectionChange: func(s GridSelection, _ gg.EventCtx) { g.sel = s }})
	})
	g.wait(t)
	click := func(id string) {
		t.Helper()
		if err := g.w.TestClick(id); err != nil {
			t.Fatal(err)
		}
		g.wait(t)
	}
	click("g:crud_add")
	click("g:crud_save")
	if g.crud().SaveError == "" {
		t.Fatal("the save did not fail")
	}
	src.Rows[1].Cells["name"] = "Benno" // someone else changes Ben
	click("g:crud_delete")              // drops the new row, which is selected
	state := g.crud()
	if dataGridCrudHasUnsaved(state) || state.PageStale {
		t.Fatalf("unsaved %v, out of date %v; want neither", dataGridCrudHasUnsaved(state), state.PageStale)
	}
	if got := pageNames(state.WorkingRows); !slices.Equal(got, []string{"Ada/", "Benno/"}) {
		t.Errorf("rows %q, want the page as the source has it now", got)
	}
	if !g.disabled(t, "g:crud_cancel") {
		t.Error("Cancel is on with nothing to cancel")
	}
}
