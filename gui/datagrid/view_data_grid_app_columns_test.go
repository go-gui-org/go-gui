package datagrid

import (
	"math"
	"reflect"
	"slices"
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// The grid's Columns share their array with the app's, so the grid must
// not write its defaults into them. An app that keeps one slice across
// frames sees only the values it set.
func TestGridLeavesAppColumnsAlone(t *testing.T) {
	style := gg.TextStyle{Size: 13}
	columns := []GridColumnCfg{
		{ID: "a", Title: "A"},
		{ID: "b", Title: "B", Flex: 1, Editable: true, Editor: GridCellEditorCheckbox},
		{ID: "c", Title: "C", Flex: float32(math.Inf(1))},
		{ID: "d", Title: "D", Flex: 1e9},
		{ID: "e", Title: "E", Flex: -1, Editable: true, Editor: GridCellEditorSelect,
			EditorOptions: []string{"x", "y"}, TextStyle: &style},
	}
	want := slices.Clone(columns)
	for i := range want {
		want[i].EditorOptions = slices.Clone(columns[i].EditorOptions)
	}
	view := func(w *gg.Window) gg.View {
		return New(w, DataGridCfg{
			ID:      "g",
			Columns: columns,
			Rows: []GridRow{
				{ID: "1", Cells: map[string]string{"a": "a1", "b": "true", "e": "x"}},
				{ID: "2", Cells: map[string]string{"a": "a2", "b": "false", "e": "y"}},
			},
			OnCellEdit: func(GridCellEdit, gg.EventCtx) {},
		})
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 900, Height: 300})
	w.TestRender(view)
	// After the first frame: TestRender(view) resets the window state.
	// The focus in an editor keeps the row in edit mode (#1489).
	dataGridSetEditingRow("g", "1", w)
	w.SetFocus(gg.ScopeIDN("g", dataGridEditFocusScope, 1))
	var root *gg.Layout
	for range 3 {
		root = w.TestRender(nil)
	}
	if _, ok := root.FindByID(gg.ScopeIDN("g", dataGridEditFocusScope, 1)); !ok {
		t.Fatal("the row's editors are not drawn, so their reads were not run")
	}
	if !reflect.DeepEqual(columns, want) {
		for i := range columns {
			if !reflect.DeepEqual(columns[i], want[i]) {
				t.Errorf("the grid changed the app's column %q:\n got %+v\nwant %+v",
					want[i].ID, columns[i], want[i])
			}
		}
	}
}

// A checkbox editor with no EditorTrueValue or EditorFalseValue commits
// "true" and "false", though the grid no longer writes them into the
// column.
func TestCheckboxEditorDefaultValues(t *testing.T) {
	for _, tc := range []struct{ cell, want string }{
		{"false", "true"},
		{"true", "false"},
	} {
		var got []string
		cfg := DataGridCfg{
			ID: "g",
			Columns: []GridColumnCfg{
				{ID: "a", Title: "A"},
				{ID: "b", Title: "B", Editable: true, Editor: GridCellEditorCheckbox},
			},
			Rows: []GridRow{{ID: "1", Cells: map[string]string{"a": "a1", "b": tc.cell}}},
			OnCellEdit: func(edit GridCellEdit, _ gg.EventCtx) {
				got = append(got, edit.Value)
			},
		}
		w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
		w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
		editorID := dataGridCellEditorFocusID(&cfg, len(cfg.Columns), 0, 1)
		dataGridSetEditingRow("g", "1", w)
		w.SetFocus(editorID) // as a double-click does; it keeps the edit (#1489)
		w.TestRender(nil)
		if err := w.TestClick(editorID); err != nil {
			t.Fatalf("cell %q: TestClick: %v", tc.cell, err)
		}
		if !slices.Equal(got, []string{tc.want}) {
			t.Errorf("cell %q: committed %q, want [%q]", tc.cell, got, tc.want)
		}
	}
}
