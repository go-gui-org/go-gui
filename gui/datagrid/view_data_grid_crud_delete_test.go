package datagrid

import (
	"slices"
	"strings"
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// Delete takes every selected row, also those on another page (#1578).

// deleteSource records what a save sends.
type deleteSource struct {
	*InMemoryDataSource
	saves chan GridMutationRequest
}

func (s deleteSource) MutateData(req GridMutationRequest) (GridMutationResult, error) {
	s.saves <- req
	return s.InMemoryDataSource.MutateData(req)
}

// deleteGrid shows two rows per page.
type deleteGrid struct {
	blockedGrid
	src deleteSource
}

func newDeleteGrid(t *testing.T, ids ...string) *deleteGrid {
	t.Helper()
	var rows []GridRow
	for _, id := range ids {
		rows = append(rows, GridRow{ID: id, Cells: map[string]string{"name": "n" + id}})
	}
	g := &deleteGrid{src: deleteSource{NewInMemoryDataSource(rows), make(chan GridMutationRequest, 1)}}
	g.w = gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})
	g.w.TestRender(func(w *gg.Window) gg.View {
		return New(w, DataGridCfg{ID: "g", Sizing: gg.FillFill, ShowCRUDToolbar: true, DataSource: g.src, PageLimit: 2,
			Columns:   []GridColumnCfg{{ID: "name", Title: "Name", Editable: true}},
			Selection: g.sel, OnSelectionChange: func(s GridSelection, _ gg.EventCtx) { g.sel = s }})
	})
	g.wait(t)
	return g
}

func (g *deleteGrid) click(t *testing.T, id string) {
	t.Helper()
	if err := g.w.TestClick(id); err != nil {
		t.Fatalf("click %s: %v", id, err)
	}
	g.wait(t)
}

func (g *deleteGrid) selectRows(ids ...string) {
	g.sel = GridSelection{SelectedRowIDs: map[string]bool{}}
	for _, id := range ids {
		g.sel.SelectedRowIDs[id] = true
	}
	g.w.TestRender(nil)
}

func (g *deleteGrid) wantDeleted(t *testing.T, when string, want ...string) {
	t.Helper()
	if got := sortedMapKeys(g.crud().DeletedRowIDs); !slices.Equal(got, want) {
		t.Errorf("%s: deleted %q, want %q", when, got, want)
	}
}

func TestDeleteRowsOnOtherPage(t *testing.T) {
	for _, how := range []string{"button", "key"} {
		t.Run(how, func(t *testing.T) {
			g := newDeleteGrid(t, "1", "2", "3", "4")
			// Row 1 is changed first: a deleted row is not sent as changed.
			g.selectRow("1")
			g.key(t, gg.KeyF2)
			if err := g.w.TestType(gg.ScopeIDN("g", "efocus", 0), "x"); err != nil {
				t.Fatal(err)
			}
			g.click(t, "g:src_next")
			if len(g.crud().KeptRows) != 1 {
				t.Fatalf("kept %v, want row 1", g.crud().KeptRows)
			}
			g.selectRows("1", "3")
			if how == "button" {
				g.click(t, "g:crud_delete")
			} else {
				g.key(t, gg.KeyDelete)
			}
			g.wantDeleted(t, "after Delete", "1", "3")
			if len(g.sel.SelectedRowIDs) != 0 {
				t.Errorf("still selected: %v", g.sel.SelectedRowIDs)
			}
			g.click(t, "g:src_prev")
			if got := pageNames(g.crud().WorkingRows); !slices.Equal(got, []string{"n2/"}) {
				t.Errorf("first page %q, want n2 only", got)
			}

			g.click(t, "g:crud_save")
			req := <-g.src.saves
			if !slices.Equal(req.DeletedIDs, []string{"1", "3"}) ||
				len(req.Edits) != 0 || len(req.EditedRows) != 0 || len(req.NewRows) != 0 {
				t.Errorf("saved %+v, want only rows 1 and 3 deleted", req)
			}
			g.wait(t)
			if got := pageNames(g.src.Rows); !slices.Equal(got, []string{"n2/", "n4/"}) {
				t.Errorf("the source has %q", got)
			}
		})
	}
}

func TestCancelBringsDeletedRowsBack(t *testing.T) {
	g := newDeleteGrid(t, "1", "2", "3", "4")
	g.click(t, "g:src_next")
	g.selectRows("1", "3")
	g.click(t, "g:crud_delete")
	g.click(t, "g:crud_cancel")
	g.wantDeleted(t, "after Cancel")
	if got := pageNames(g.crud().WorkingRows); !slices.Equal(got, []string{"n3/", "n4/"}) {
		t.Errorf("second page %q", got)
	}
	g.click(t, "g:src_prev")
	if got := pageNames(g.crud().WorkingRows); !slices.Equal(got, []string{"n1/", "n2/"}) {
		t.Errorf("first page %q", got)
	}
}

// Cancel drops new rows. They do not stay selected, and the source is
// never asked to delete one, also when the app selects it again.
func TestDroppedNewRowIsNotDeleted(t *testing.T) {
	g := newDeleteGrid(t, "1", "2", "3")
	g.click(t, "g:crud_add")
	dropped := g.sel.ActiveRowID
	if !strings.HasPrefix(dropped, dataGridDraftRowPrefix) {
		t.Fatalf("selected %q, want the new row", dropped)
	}
	g.selectRows("3", dropped)
	g.click(t, "g:crud_cancel")
	if got := sortedMapKeys(g.sel.SelectedRowIDs); !slices.Equal(got, []string{"3"}) {
		t.Errorf("selected after Cancel: %q, want row 3", got)
	}
	g.selectRows("3", dropped)
	g.click(t, "g:crud_delete")
	g.wantDeleted(t, "after Delete", "3")
}

// " 1" is not row 1.
func TestDeleteTakesTheExactID(t *testing.T) {
	g := newDeleteGrid(t, " 1", "1", "2")
	g.selectRows(" 1")
	g.click(t, "g:crud_delete")
	g.wantDeleted(t, "after Delete", " 1")
	if got := pageNames(g.crud().WorkingRows); !slices.Equal(got, []string{"n1/"}) {
		t.Errorf("rows %q", got)
	}
}

// A grid with plain Rows has every row. An ID it does not have is none.
func TestDeleteUnknownRowWithoutSource(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})
	sel := GridSelection{SelectedRowIDs: map[string]bool{"1": true, "gone": true}}
	w.TestRender(func(w *gg.Window) gg.View {
		return New(w, DataGridCfg{ID: "g", Sizing: gg.FillFill, ShowCRUDToolbar: true, Selection: sel,
			Columns: []GridColumnCfg{{ID: "name", Title: "Name"}},
			Rows:    []GridRow{pageRow("1", "Ada", ""), pageRow("2", "Ben", "")}})
	})
	if err := w.TestClick("g:crud_delete"); err != nil {
		t.Fatal(err)
	}
	state, _ := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate).Get("g")
	if got := sortedMapKeys(state.DeletedRowIDs); !slices.Equal(got, []string{"1"}) {
		t.Errorf("deleted %q, want row 1", got)
	}
}
