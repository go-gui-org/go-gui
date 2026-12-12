package datagrid

import (
	"testing"
	"time"

	gg "github.com/go-gui-org/go-gui/gui"
)

// editBlurOpen opens row 2 of the editClickCfg grid for editing with a
// double-click on its Email cell, so the cursor is in the Email editor.
func editBlurOpen(t *testing.T) *gg.Window {
	t.Helper()
	w := editClickWindow(t)
	editClickDouble(t, w, gg.ScopeID("g", "cell", "2", "email"))
	if got := dataGridEditingRowID("g", w); got != "2" {
		t.Fatalf("editing row %q, want 2", got)
	}
	return w
}

func editBlurEditing(t *testing.T, w *gg.Window, want string) {
	t.Helper()
	w.TestRender(nil)
	if got := dataGridEditingRowID("g", w); got != want {
		t.Errorf("editing row %q, want %q", got, want)
	}
}

// A row leaves edit mode once the focus has left its editors: a click
// outside the grid, on the header, on another control, or on the grid
// itself, a plain cell of the row included (#1489).
func TestEditEndsWhenTheFocusLeaves(t *testing.T) {
	for _, tc := range []struct {
		name string
		move func(t *testing.T, w *gg.Window)
	}{
		{"click outside", func(_ *testing.T, w *gg.Window) { w.ClearFocus() }},
		{"header", func(_ *testing.T, w *gg.Window) { w.SetFocus(dataGridHeaderCellID("g", "team")) }},
		{"another control", func(_ *testing.T, w *gg.Window) { w.SetFocus("elsewhere") }},
		{"the grid", func(_ *testing.T, w *gg.Window) { w.SetFocus("g") }},
		{"a plain cell of the row", func(t *testing.T, w *gg.Window) {
			// One click, past the double-click window of the last one.
			w.TestStep(time.Second)
			x, y := editClickPoint(t, w.TestRender(nil), gg.ScopeID("g", "cell", "2", "team"))
			down := gg.Event{Type: gg.EventMouseDown, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y}
			w.EventFn(&down)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := editBlurOpen(t)
			tc.move(t, w)
			editBlurEditing(t, w, "")
		})
	}
}

// The edit stays while the focus moves between the row's editors or
// into an editor's own popup. Escape in an editor does nothing (#1489).
func TestEditStaysWhileTheFocusIsInTheRow(t *testing.T) {
	email := gg.ScopeIDN("g", dataGridEditFocusScope, 3)
	for _, tc := range []struct {
		name string
		move func(t *testing.T, w *gg.Window)
	}{
		{"another editor", func(_ *testing.T, w *gg.Window) {
			w.SetFocus(gg.ScopeIDN("g", dataGridEditFocusScope, 1))
		}},
		{"an editor's popup", func(_ *testing.T, w *gg.Window) {
			w.SetFocus(gg.ScopeID(email, "picker"))
		}},
		{"Escape", func(t *testing.T, w *gg.Window) {
			if err := w.TestKey(email, gg.KeyEscape, 0); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := editBlurOpen(t)
			tc.move(t, w)
			editBlurEditing(t, w, "2")
		})
	}
}

// What was typed stays when the edit ends: each change is written at
// once, and ending the edit writes nothing more (#1489).
func TestEditEndKeepsTheValue(t *testing.T) {
	var edits []GridCellEdit
	cfg := editClickCfg()
	cfg.OnCellEdit = func(e GridCellEdit, _ gg.EventCtx) { edits = append(edits, e) }
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})
	w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	editClickDouble(t, w, gg.ScopeID("g", "cell", "2", "email"))
	if err := w.TestType(gg.ScopeIDN("g", dataGridEditFocusScope, 3), "Z"); err != nil {
		t.Fatal(err)
	}
	// TestType types at the caret, which a focus puts at the start.
	if len(edits) != 1 || edits[0].ColID != "email" || edits[0].Value != "Zmina@example.com" {
		t.Fatalf("edits %+v, want one: email = Zmina@example.com", edits)
	}
	w.ClearFocus()
	editBlurEditing(t, w, "")
	if len(edits) != 1 {
		t.Errorf("ending the edit wrote %+v", edits[1:])
	}
}

// The CRUD Add button and the Insert key open the new row for editing
// with the cursor in its first editable cell, which keeps the edit
// (#1489).
func TestEditOfAnAddedRowStays(t *testing.T) {
	for _, tc := range []struct {
		name string
		add  func(w *gg.Window) error
	}{
		{"Add button", func(w *gg.Window) error { return w.TestClick(gg.ScopeID("g", "crud_add")) }},
		{"Insert key", func(w *gg.Window) error { return w.TestKey("g", gg.KeyInsert, 0) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := editClickCfg()
			cfg.OnCellEdit = nil
			cfg.ShowCRUDToolbar = true
			w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})
			w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
			w.TestRender(nil)
			if err := tc.add(w); err != nil {
				t.Fatal(err)
			}
			draft := dataGridEditingRowID("g", w)
			if draft == "" {
				t.Fatal("no row opened for editing")
			}
			// Name: Team, the first column, cannot be edited.
			if got, want := w.FocusID(), gg.ScopeIDN("g", dataGridEditFocusScope, 1); got != want {
				t.Errorf("focus %q, want %q", got, want)
			}
			for range 2 {
				editBlurEditing(t, w, draft)
			}
			w.ClearFocus()
			editBlurEditing(t, w, "")
		})
	}
}

func TestFocusKeepsEdit(t *testing.T) {
	for _, tc := range []struct {
		focus string
		want  bool
	}{
		{"g", false},
		{"g:efocus:0", true},
		{"g:efocus:3:picker", true},
		{"", false},
		{"g:efocus:", false},
		{"g:header:team", false},
		{"gx:efocus:0", false},
		{"elsewhere", false},
	} {
		if got := dataGridFocusKeepsEdit("g", tc.focus); got != tc.want {
			t.Errorf("%q: got %v, want %v", tc.focus, got, tc.want)
		}
	}
	var keep bool
	if n := testing.AllocsPerRun(100, func() { keep = dataGridFocusKeepsEdit("g", "g:efocus:3:picker") }); n != 0 || !keep {
		t.Errorf("allocates %v times, want 0", n)
	}
}

// A date typed into a date editor is written when the focus leaves:
// the date input writes it in its blur commit, which needs the editor
// on screen in the frame the focus leaves. The edit ends a frame later
// (#1489).
func TestEditEndKeepsATypedDate(t *testing.T) {
	var edits []GridCellEdit
	cfg := DataGridCfg{
		ID:         "g",
		OnCellEdit: func(e GridCellEdit, _ gg.EventCtx) { edits = append(edits, e) },
		Columns: []GridColumnCfg{
			{ID: "name", Title: "Name", Width: gg.SomeF(100)},
			{ID: "start", Title: "Start", Editable: true, Editor: GridCellEditorDate, Width: gg.SomeF(160)},
		},
		Rows: []GridRow{{ID: "1", Cells: map[string]string{"name": "Alex", "start": "1/2/2024"}}},
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 500, Height: 300})
	w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "start"))
	input := gg.ScopeID(gg.ScopeIDN("g", dataGridEditFocusScope, 1), "input")
	w.TestRender(nil)
	if got := w.FocusID(); got != input {
		t.Fatalf("focus %q, want %q", got, input)
	}
	for range 12 {
		if err := w.TestKey(input, gg.KeyBackspace, 0); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.TestType(input, "03152025"); err != nil {
		t.Fatal(err)
	}
	edits = nil
	w.SetFocus("elsewhere")
	w.TestRender(nil)
	w.TestRender(nil)
	if got := dataGridEditingRowID("g", w); got != "" {
		t.Errorf("editing row %q, want none", got)
	}
	if len(edits) != 1 || edits[0].ColID != "start" || edits[0].Value != "3/15/2025" {
		t.Errorf("edits %+v, want one: start = 3/15/2025", edits)
	}
}

// The frame the focus leaves in keeps the editors and asks for the next
// one, so the edit ends in the same frame tick, with no event to wait
// for (#1489).
func TestEditEndsWithinOneFrame(t *testing.T) {
	w := editBlurOpen(t)
	// As a click elsewhere does: move the focus and ask for a frame.
	w.SetFocus("elsewhere")
	w.InvalidateLayout()
	w.TestStep(16 * time.Millisecond)
	if got := dataGridEditingRowID("g", w); got != "" {
		t.Errorf("editing row %q after one frame, want none", got)
	}
}
