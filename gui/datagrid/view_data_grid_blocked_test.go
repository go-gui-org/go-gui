package datagrid

import (
	"testing"
	"time"

	gg "github.com/go-gui-org/go-gui/gui"
)

// What a source cannot save, the user cannot change (#1578).

func TestDataGridBlocked(t *testing.T) {
	all := GridDataCapabilities{SupportsCreate: true, SupportsUpdate: true, SupportsDelete: true}
	for _, tc := range []struct {
		name   string
		cfg    DataGridCfg
		source bool
		caps   GridDataCapabilities
		want   dataGridBlocked
	}{
		{"no toolbar", DataGridCfg{}, true, GridDataCapabilities{}, dataGridBlocked{}},
		{"rows of the app", DataGridCfg{ShowCRUDToolbar: true}, false, GridDataCapabilities{}, dataGridBlocked{}},
		{"rows of the app, turned off", DataGridCfg{ShowCRUDToolbar: true, AllowCreate: new(false), AllowDelete: new(false)},
			false, GridDataCapabilities{}, dataGridBlocked{add: true, delete: true}},
		{"source that saves all", DataGridCfg{ShowCRUDToolbar: true}, true, all, dataGridBlocked{noID: true}},
		{"source that saves all, turned off", DataGridCfg{ShowCRUDToolbar: true, AllowDelete: new(false)},
			true, all, dataGridBlocked{delete: true, noID: true}},
		{"read-only source", DataGridCfg{ShowCRUDToolbar: true}, true, GridDataCapabilities{},
			dataGridBlocked{add: true, edit: true, deleteSaved: true, noID: true}},
		{"source that cannot delete", DataGridCfg{ShowCRUDToolbar: true}, true,
			GridDataCapabilities{SupportsCreate: true, SupportsUpdate: true}, dataGridBlocked{deleteSaved: true, noID: true}},
	} {
		if got := newDataGridBlocked(&tc.cfg, tc.source, tc.caps); got != tc.want {
			t.Errorf("%s: %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

// blockedSource is an in-memory source that can save only what caps says.
type blockedSource struct {
	*InMemoryDataSource
	caps GridDataCapabilities
}

func (s blockedSource) Capabilities() GridDataCapabilities {
	caps := s.InMemoryDataSource.Capabilities()
	caps.SupportsCreate = s.caps.SupportsCreate
	caps.SupportsUpdate = s.caps.SupportsUpdate
	caps.SupportsDelete = s.caps.SupportsDelete
	return caps
}

type blockedGrid struct {
	w   *gg.Window
	sel GridSelection
}

func newBlockedGrid(t *testing.T, caps GridDataCapabilities, kind GridPaginationKind, ids ...string) *blockedGrid {
	t.Helper()
	var rows []GridRow
	for _, id := range ids {
		rows = append(rows, GridRow{ID: id, Cells: map[string]string{"name": "n" + id}})
	}
	src := blockedSource{NewInMemoryDataSource(rows), caps}
	g := &blockedGrid{w: gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})}
	g.w.TestRender(func(w *gg.Window) gg.View {
		return New(w, DataGridCfg{ID: "g", Sizing: gg.FillFill, ShowCRUDToolbar: true, DataSource: src, PaginationKind: kind,
			Columns:   []GridColumnCfg{{ID: "name", Title: "Name", Editable: true}},
			Selection: g.sel, OnSelectionChange: func(s GridSelection, _ gg.EventCtx) { g.sel = s }})
	})
	g.wait(t)
	return g
}

// wait runs frames until the source has answered.
func (g *blockedGrid) wait(t *testing.T) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(time.Millisecond) {
		g.w.FrameFn()
		g.w.TestRender(nil)
		state, _ := gg.StateMap[string, dataGridSourceState](g.w, nsDgSource, capModerate).Get("g")
		crud, _ := gg.StateMap[string, dataGridCrudState](g.w, nsDgCrud, capModerate).Get("g")
		if state.HasLoaded && !state.Loading && !crud.Saving {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the grid still waits after 10 s")
		}
	}
}

func (g *blockedGrid) selectRow(id string) {
	g.sel = GridSelection{ActiveRowID: id, AnchorRowID: id, SelectedRowIDs: map[string]bool{id: true}}
	g.w.TestRender(nil)
}

func (g *blockedGrid) key(t *testing.T, key gg.KeyCode) {
	t.Helper()
	if err := g.w.TestKey("g", key, 0); err != nil {
		t.Fatal(err)
	}
	g.w.TestRender(nil)
}

func (g *blockedGrid) disabled(t *testing.T, id string) bool {
	t.Helper()
	l, ok := g.w.TestRender(nil).FindByID(id)
	if !ok {
		t.Fatalf("no widget %q", id)
	}
	return l.Shape.Disabled
}

func (g *blockedGrid) crud() dataGridCrudState {
	state, _ := gg.StateMap[string, dataGridCrudState](g.w, nsDgCrud, capModerate).Get("g")
	return state
}

func (g *blockedGrid) wantEditing(t *testing.T, how, want string) {
	t.Helper()
	if got := dataGridEditingRowID("g", g.w); got != want {
		t.Errorf("%s: editing row %q, want %q", how, got, want)
	}
}

func TestReadOnlySourceCannotBeChanged(t *testing.T) {
	g := newBlockedGrid(t, GridDataCapabilities{}, GridPaginationOffset, "a", "b")
	g.selectRow("a")
	for _, id := range []string{"g:crud_add", "g:crud_delete"} {
		if !g.disabled(t, id) {
			t.Errorf("%s is enabled", id)
		}
	}
	// The keys do what the buttons do: nothing.
	g.key(t, gg.KeyInsert)
	g.key(t, gg.KeyDelete)
	g.key(t, gg.KeyF2)
	g.wantEditing(t, "F2", "")
	editClickDouble(t, g.w, gg.ScopeID("g", "cell", "a", "name"))
	g.wantEditing(t, "double-click", "")
	if dataGridCrudHasUnsaved(g.crud()) {
		t.Errorf("unsaved changes: %+v", g.crud())
	}
}

// A new row can be filled in although the source cannot change rows. Once
// it is saved, it is a row like the others.
func TestNewRowIsEditableWithoutUpdate(t *testing.T) {
	g := newBlockedGrid(t, GridDataCapabilities{SupportsCreate: true}, GridPaginationOffset, "a", "b")
	if err := g.w.TestClick("g:crud_add"); err != nil {
		t.Fatal(err)
	}
	g.w.TestRender(nil)
	draft := g.sel.ActiveRowID
	g.wantEditing(t, "Add", draft)
	g.w.SetFocus("g")
	g.w.TestRender(nil)
	g.wantEditing(t, "focus left", "")
	g.key(t, gg.KeyF2)
	g.wantEditing(t, "F2 on the new row", draft)

	if err := g.w.TestClick("g:crud_save"); err != nil {
		t.Fatal(err)
	}
	g.wait(t)
	g.wait(t)
	if g.crud().SaveError != "" || len(g.crud().WorkingRows) != 3 {
		t.Fatalf("after the save: %+v", g.crud())
	}
	g.key(t, gg.KeyF2)
	g.wantEditing(t, "F2 on the saved row", "")
}

// The grid makes an ID for a row without one, so that the row can be
// selected. The source does not know that ID.
func TestRowWithoutIDCannotBeChanged(t *testing.T) {
	all := GridDataCapabilities{SupportsCreate: true, SupportsUpdate: true, SupportsDelete: true}
	for _, kind := range []GridPaginationKind{GridPaginationOffset, GridPaginationCursor} {
		g := newBlockedGrid(t, all, kind, "a", "")
		rows := g.crud().WorkingRows
		if len(rows) != 2 || !dataGridSourceMadeRowID(rows[1].ID) || dataGridSourceMadeRowID(rows[0].ID) {
			t.Fatalf("kind %v: rows %+v", kind, rows)
		}
		made := rows[1].ID
		g.selectRow(made)
		if !g.disabled(t, "g:crud_delete") || !g.disabled(t, "g:row-delete:"+made) {
			t.Error("a row without an ID can be deleted")
		}
		g.key(t, gg.KeyDelete)
		g.key(t, gg.KeyF2)
		g.wantEditing(t, "F2", "")
		if dataGridCrudHasUnsaved(g.crud()) {
			t.Errorf("unsaved changes: %+v", g.crud())
		}
		// With both selected, the one with an ID goes.
		g.sel = GridSelection{ActiveRowID: "a", SelectedRowIDs: map[string]bool{"a": true, made: true}}
		g.w.TestRender(nil)
		g.key(t, gg.KeyDelete)
		if d := g.crud().DeletedRowIDs; len(d) != 1 || !d["a"] {
			t.Errorf("deleted %v, want a", d)
		}
	}
}
