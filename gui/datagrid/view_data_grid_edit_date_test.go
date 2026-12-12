package datagrid

import (
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// dateEditCfg is a CRUD grid whose first editable column, Start, is a
// date editor. Start is empty, so typed digits are the whole date.
func dateEditCfg() DataGridCfg {
	return DataGridCfg{
		ID:              "g",
		ShowCRUDToolbar: true,
		Columns: []GridColumnCfg{
			{ID: "name", Title: "Name", Width: gg.SomeF(100)},
			{ID: "start", Title: "Start", Editable: true, Editor: GridCellEditorDate, Width: gg.SomeF(160)},
		},
		Rows:      []GridRow{{ID: "1", Cells: map[string]string{"name": "Alex"}}},
		Selection: GridSelection{ActiveRowID: "1", SelectedRowIDs: map[string]bool{"1": true}},
	}
}

// dateEditCell is the value of colID in the grid's working copy.
func dateEditCell(w *gg.Window, rowID, colID string) string {
	state, _ := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate).Get("g")
	for _, row := range state.WorkingRows {
		if row.ID == rowID {
			return row.Cells[colID]
		}
	}
	return ""
}

// Each way into editing puts the cursor where a date editor takes
// typing: its text field, not the date field around it, which holds
// the focus and drops the keys. Typed digits and Enter set the date.
func TestDateEditorTakesTyping(t *testing.T) {
	for _, tc := range []struct {
		name  string
		start func(t *testing.T, w *gg.Window)
	}{
		{"double-click", func(t *testing.T, w *gg.Window) {
			editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "start"))
		}},
		{"F2", func(t *testing.T, w *gg.Window) {
			if err := w.TestKey("g", gg.KeyF2, 0); err != nil {
				t.Fatal(err)
			}
		}},
		{"Add button", func(t *testing.T, w *gg.Window) {
			if err := w.TestClick(gg.ScopeID("g", "crud_add")); err != nil {
				t.Fatal(err)
			}
		}},
		{"Insert key", func(t *testing.T, w *gg.Window) {
			if err := w.TestKey("g", gg.KeyInsert, 0); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := dateEditCfg()
			w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 500, Height: 300})
			w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
			w.TestRender(nil)
			tc.start(t, w)
			row := dataGridEditingRowID("g", w)
			if row == "" {
				t.Fatal("no row opened for editing")
			}
			w.TestRender(nil)
			input := gg.ScopeID(gg.ScopeIDN("g", dataGridEditFocusScope, 1), "input")
			if got := w.FocusID(); got != input {
				t.Fatalf("focus %q, want %q", got, input)
			}
			// As the backend sends them, to whatever holds the focus.
			for _, r := range "03152025" {
				e := gg.Event{Type: gg.EventChar, CharCode: uint32(r)}
				w.EventFn(&e)
				w.TestRender(nil)
			}
			enter := gg.Event{Type: gg.EventKeyDown, KeyCode: gg.KeyEnter}
			w.EventFn(&enter)
			w.TestRender(nil)
			if got := dateEditCell(w, row, "start"); got != "3/15/2025" {
				t.Errorf("start %q, want 3/15/2025", got)
			}
		})
	}
}

// Add on a later page, in a grid that cannot change the page, adds a
// row the page does not show. The cursor cannot go to its editor, so it
// stays on the grid rather than jump to the first control in the
// window, and the edit ends. A page past the end shows as the last
// one, counted with the new row: with 2 rows and pages of 10, that is
// the first page, which shows the new row, so the cursor goes to its
// editor.
func TestAddOnAnotherPageKeepsTheFocus(t *testing.T) {
	editor := gg.ScopeIDN("g", dataGridEditFocusScope, 1)
	for _, page := range []struct {
		name      string
		size      int
		wantFocus string
		editing   bool
	}{
		{"page 2 of 3", 1, "g", false},
		// The new row makes the second page: it is shown, not clamped.
		{"page 2 of 2", 2, "g", false},
		{"page 2 of 1", 10, editor, true},
	} {
		for _, tc := range []struct {
			name string
			add  func(w *gg.Window) error
		}{
			{"Add button", func(w *gg.Window) error { return w.TestClick(gg.ScopeID("g", "crud_add")) }},
			{"Insert key", func(w *gg.Window) error { return w.TestKey("g", gg.KeyInsert, 0) }},
		} {
			t.Run(page.name+"/"+tc.name, func(t *testing.T) {
				cfg := editClickCfg()
				cfg.OnCellEdit = nil
				cfg.ShowCRUDToolbar = true
				cfg.PageSize = page.size
				cfg.PageIndex = 1
				w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})
				w.TestRender(func(w *gg.Window) gg.View {
					return gg.Column(gg.ContainerCfg{
						Sizing: gg.FillFill,
						Content: []gg.View{
							gg.Input(gg.InputCfg{ID: "before"}),
							New(w, cfg),
						},
					})
				})
				w.TestRender(nil)
				if err := tc.add(w); err != nil {
					t.Fatal(err)
				}
				draft := dataGridEditingRowID("g", w)
				w.TestRender(nil)
				if got := w.FocusID(); got != page.wantFocus {
					t.Errorf("focus %q, want %q", got, page.wantFocus)
				}
				if !page.editing {
					draft = ""
				}
				editBlurEditing(t, w, draft)
			})
		}
	}
}
