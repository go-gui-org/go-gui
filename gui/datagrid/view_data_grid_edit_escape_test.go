package datagrid

import (
	"testing"
	"time"

	gg "github.com/go-gui-org/go-gui/gui"
)

// escCfg is a CRUD grid with one editor of each kind.
func escCfg() DataGridCfg {
	return DataGridCfg{
		ID:              "g",
		ShowCRUDToolbar: true,
		Columns: []GridColumnCfg{
			{ID: "name", Title: "Name", Editable: true, Width: gg.SomeF(100)},
			{ID: "role", Title: "Role", Editable: true, Editor: GridCellEditorSelect,
				EditorOptions: []string{"QA", "Dev"}, Width: gg.SomeF(90)},
			{ID: "start", Title: "Start", Editable: true, Editor: GridCellEditorDate, Width: gg.SomeF(170)},
			{ID: "on", Title: "On", Editable: true, Editor: GridCellEditorCheckbox, Width: gg.SomeF(60)},
		},
		Rows: []GridRow{{ID: "1", Cells: map[string]string{
			"name": "Alex", "role": "QA", "start": "1/2/2024", "on": "false",
		}}},
	}
}

func escWindow(t *testing.T) *gg.Window {
	t.Helper()
	cfg := escCfg()
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
	w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	w.TestRender(nil)
	return w
}

// escPress sends key to whatever holds the focus, as the backend does.
func escPress(w *gg.Window, key gg.KeyCode) {
	down := gg.Event{Type: gg.EventKeyDown, KeyCode: key}
	w.EventFn(&down)
	w.TestRender(nil)
	up := gg.Event{Type: gg.EventKeyUp, KeyCode: key}
	w.EventFn(&up)
	w.TestRender(nil)
}

func escType(w *gg.Window, text string) {
	for _, r := range text {
		e := gg.Event{Type: gg.EventChar, CharCode: uint32(r)}
		w.EventFn(&e)
		w.TestRender(nil)
	}
}

func escCell(w *gg.Window, colID string) string {
	return dateEditCell(w, "1", colID)
}

func escDirty(w *gg.Window) bool {
	state, _ := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate).Get("g")
	return state.DirtyRowIDs["1"]
}

// Escape in any editor puts back the value the cell had when the edit
// started, ends the edit and gives the focus to the grid (#1490).
func TestEscapeCancelsTheCellEdit(t *testing.T) {
	for _, tc := range []struct {
		col, want string
		change    func(w *gg.Window)
	}{
		{"name", "Alex", func(w *gg.Window) { escType(w, "Z") }},
		{"role", "QA", func(w *gg.Window) {
			escPress(w, gg.KeySpace) // open
			escPress(w, gg.KeyDown)
			escPress(w, gg.KeyEnter) // pick Dev
		}},
		{"start", "1/2/2024", func(w *gg.Window) {
			// Pick the day a week on in the calendar; Enter in the
			// text field would end the edit.
			escPress(w, gg.KeyDown)
			escPress(w, gg.KeyDown)
			escPress(w, gg.KeyEnter)
		}},
		{"on", "false", func(w *gg.Window) { escPress(w, gg.KeySpace) }},
	} {
		t.Run(tc.col, func(t *testing.T) {
			w := escWindow(t)
			editClickDouble(t, w, gg.ScopeID("g", "cell", "1", tc.col))
			tc.change(w)
			if got := escCell(w, tc.col); got == tc.want {
				t.Fatalf("%s not changed: %q", tc.col, got)
			}
			if got := dataGridEditingRowID("g", w); got != "1" {
				t.Fatalf("editing row %q before Escape, want 1", got)
			}
			escPress(w, gg.KeyEscape)
			if got := escCell(w, tc.col); got != tc.want {
				t.Errorf("%s after Escape %q, want %q", tc.col, got, tc.want)
			}
			if got := dataGridEditingRowID("g", w); got != "" {
				t.Errorf("editing row %q, want none", got)
			}
			if got := w.FocusID(); got != "g" {
				t.Errorf("focus %q, want g", got)
			}
		})
	}
}

// Escape takes back only the cell it is pressed in: the row's other
// cells keep their changes.
func TestEscapeKeepsTheOtherCells(t *testing.T) {
	w := escWindow(t)
	editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "name"))
	escType(w, "Z")
	w.SetFocus(gg.ScopeIDN("g", dataGridEditFocusScope, 3))
	w.TestRender(nil)
	escPress(w, gg.KeySpace)
	escPress(w, gg.KeyEscape)
	if got := escCell(w, "on"); got != "false" {
		t.Errorf("on %q, want false", got)
	}
	if got := escCell(w, "name"); got != "ZAlex" {
		t.Errorf("name %q, want ZAlex", got)
	}
}

// An open list or calendar closes on the first Escape, and the edit
// stays; the second Escape cancels it.
func TestEscapeClosesAPopupFirst(t *testing.T) {
	for _, col := range []string{"role", "start"} {
		t.Run(col, func(t *testing.T) {
			w := escWindow(t)
			editClickDouble(t, w, gg.ScopeID("g", "cell", "1", col))
			if col == "role" {
				escPress(w, gg.KeySpace)
			} else {
				escPress(w, gg.KeyDown)
			}
			escPress(w, gg.KeyEscape)
			if got := dataGridEditingRowID("g", w); got != "1" {
				t.Fatalf("editing row %q after the first Escape, want 1", got)
			}
			escPress(w, gg.KeyEscape)
			if got := dataGridEditingRowID("g", w); got != "" {
				t.Errorf("editing row %q after the second Escape, want none", got)
			}
		})
	}
}

// A date typed but not committed is dropped by Escape: nothing is
// written, the row is not marked changed, and the next edit of the
// cell shows the cell's date, not the dropped text.
func TestEscapeDropsATypedDate(t *testing.T) {
	w := escWindow(t)
	cell := gg.ScopeID("g", "cell", "1", "start")
	input := gg.ScopeID(gg.ScopeIDN("g", dataGridEditFocusScope, 2), "input")
	editClickDouble(t, w, cell)
	for range 12 {
		escPress(w, gg.KeyBackspace)
	}
	escType(w, "03152025")
	escPress(w, gg.KeyEscape)
	w.TestRender(nil)
	if got := escCell(w, "start"); got != "1/2/2024" {
		t.Errorf("start %q, want 1/2/2024", got)
	}
	if escDirty(w) {
		t.Error("row marked changed")
	}
	editClickDouble(t, w, cell)
	ly, ok := w.TestRender(nil).FindByID(input)
	if !ok {
		t.Fatal("no date input")
	}
	if got := pinFirstText(ly); got != "01/02/2024" {
		t.Errorf("date input shows %q, want 01/02/2024", got)
	}
}

// Leaving a date cell untouched writes nothing: the blur commit sends
// the same date back, in the editor's spelling, whatever the cell's.
func TestDateBlurWithoutTypingWritesNothing(t *testing.T) {
	for _, start := range []string{"1/2/2024", "2024-01-02", "2024-01-02T00:00:00Z"} {
		t.Run(start, func(t *testing.T) {
			cfg := escCfg()
			cfg.Rows[0].Cells["start"] = start
			w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
			w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
			w.TestRender(nil)
			editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "start"))
			w.SetFocus("elsewhere")
			w.TestRender(nil)
			w.TestRender(nil)
			if escDirty(w) {
				t.Error("row marked changed")
			}
			if got := escCell(w, "start"); got != start {
				t.Errorf("start %q, want %q", got, start)
			}
		})
	}
}

// A key typed and Escape pressed before the next frame: Escape still
// takes the typed key back.
func TestEscapeRightAfterAKey(t *testing.T) {
	w := escWindow(t)
	editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "name"))
	c := gg.Event{Type: gg.EventChar, CharCode: 'Z'}
	w.EventFn(&c)
	esc := gg.Event{Type: gg.EventKeyDown, KeyCode: gg.KeyEscape}
	w.EventFn(&esc)
	w.TestRender(nil)
	if got := escCell(w, "name"); got != "Alex" {
		t.Errorf("name %q, want Alex", got)
	}
	if escDirty(w) {
		t.Error("row still marked changed")
	}
}

func TestSameDay(t *testing.T) {
	d := func(y int, m time.Month, day, h int) time.Time { return time.Date(y, m, day, h, 0, 0, 0, time.UTC) }
	for _, tc := range []struct {
		a, b time.Time
		want bool
	}{
		{d(2024, 1, 2, 0), d(2024, 1, 2, 15), true},
		{d(2024, 1, 2, 0), d(2024, 1, 3, 0), false},
		{d(2024, 1, 2, 0), time.Time{}, false},
		{time.Time{}, time.Time{}, false},
	} {
		if got := dataGridSameDay(tc.a, tc.b); got != tc.want {
			t.Errorf("%v %v: got %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}

// A mouse button held during Escape does not stop the cancel: some
// backends add held buttons to Modifiers.
func TestEscapeWithAMouseButtonHeld(t *testing.T) {
	w := escWindow(t)
	editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "name"))
	escType(w, "Z")
	down := gg.Event{Type: gg.EventKeyDown, KeyCode: gg.KeyEscape, Modifiers: gg.ModLMB}
	w.EventFn(&down)
	w.TestRender(nil)
	if got := escCell(w, "name"); got != "Alex" {
		t.Errorf("name %q, want Alex", got)
	}
}

// Escape that puts the row back as it was leaves it unchanged for Save.
// A row changed before its edit started stays changed, and so does a
// row with another cell still changed.
func TestEscapeUnmarksAnUnchangedRow(t *testing.T) {
	t.Run("only change taken back", func(t *testing.T) {
		w := escWindow(t)
		editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "name"))
		escType(w, "Z")
		escPress(w, gg.KeyEscape)
		if escDirty(w) {
			t.Error("row still marked changed")
		}
	})
	t.Run("changed before the edit", func(t *testing.T) {
		w := escWindow(t)
		editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "name"))
		escType(w, "Z")
		w.SetFocus("elsewhere")
		w.TestRender(nil)
		w.TestRender(nil)
		editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "on"))
		escPress(w, gg.KeySpace)
		escPress(w, gg.KeyEscape)
		if !escDirty(w) {
			t.Error("row no longer marked changed, but name is still ZAlex")
		}
	})
	t.Run("new row", func(t *testing.T) {
		w := escWindow(t)
		if err := w.TestKey("g", gg.KeyInsert, 0); err != nil {
			t.Fatal(err)
		}
		draft := dataGridEditingRowID("g", w)
		w.TestRender(nil)
		escType(w, "Z")
		escPress(w, gg.KeyEscape)
		state, _ := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate).Get("g")
		if !state.DirtyRowIDs[draft] {
			t.Error("new row no longer marked changed")
		}
	})
	t.Run("another cell still changed", func(t *testing.T) {
		w := escWindow(t)
		editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "name"))
		escType(w, "Z")
		w.SetFocus(gg.ScopeIDN("g", dataGridEditFocusScope, 3))
		w.TestRender(nil)
		escPress(w, gg.KeySpace)
		escPress(w, gg.KeyEscape)
		if !escDirty(w) {
			t.Error("row no longer marked changed, but name is still ZAlex")
		}
	})
}

func TestCellsEqual(t *testing.T) {
	for _, tc := range []struct {
		a, b map[string]string
		want bool
	}{
		{map[string]string{"a": "1"}, map[string]string{"a": "1"}, true},
		{map[string]string{"a": ""}, nil, true},
		{nil, map[string]string{"a": ""}, true},
		{map[string]string{"a": "1"}, map[string]string{"a": "2"}, false},
		{map[string]string{"a": "1"}, nil, false},
		{nil, map[string]string{"b": "1"}, false},
	} {
		if got := dataGridCellsEqual(tc.a, tc.b); got != tc.want {
			t.Errorf("%v %v: got %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}

// Enter in a text, date or checkbox editor ends the edit and keeps what
// was entered. In a date cell that holds with nothing typed, with a
// typed date, and after Escape closed the calendar.
func TestEnterEndsTheEdit(t *testing.T) {
	for _, tc := range []struct {
		name, col, want string
		before          func(w *gg.Window)
	}{
		{"text", "name", "ZAlex", func(w *gg.Window) { escType(w, "Z") }},
		{"date", "start", "1/2/2024", func(*gg.Window) {}},
		{"typed date", "start", "3/15/2025", func(w *gg.Window) {
			for range 12 {
				escPress(w, gg.KeyBackspace)
			}
			escType(w, "03152025")
		}},
		{"date after the calendar", "start", "1/2/2024", func(w *gg.Window) {
			escPress(w, gg.KeyDown)
			escPress(w, gg.KeyEscape)
		}},
		{"checkbox", "on", "true", func(w *gg.Window) { escPress(w, gg.KeySpace) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := escWindow(t)
			editClickDouble(t, w, gg.ScopeID("g", "cell", "1", tc.col))
			tc.before(w)
			if got := dataGridEditingRowID("g", w); got != "1" {
				t.Fatalf("editing row %q before Enter, want 1", got)
			}
			escPress(w, gg.KeyEnter)
			if got := dataGridEditingRowID("g", w); got != "" {
				t.Errorf("editing row %q, want none", got)
			}
			if got := w.FocusID(); got != "g" {
				t.Errorf("focus %q, want g", got)
			}
			if got := escCell(w, tc.col); got != tc.want {
				t.Errorf("%s %q, want %q", tc.col, got, tc.want)
			}
		})
	}
}

// An edit that ends and starts again on the same row before the next
// frame: Escape in the new edit goes back to what the first edit wrote,
// and the row stays marked changed.
func TestEscapeAfterAnEditRestartedInOneFrame(t *testing.T) {
	w := escWindow(t)
	editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "name"))
	escType(w, "Z")
	enter := gg.Event{Type: gg.EventKeyDown, KeyCode: gg.KeyEnter}
	w.EventFn(&enter)
	f2 := gg.Event{Type: gg.EventKeyDown, KeyCode: gg.KeyF2}
	w.EventFn(&f2)
	w.TestRender(nil)
	if got := dataGridEditingRowID("g", w); got != "1" {
		t.Fatalf("editing row %q after F2, want 1", got)
	}
	escType(w, "Y")
	escPress(w, gg.KeyEscape)
	if got := escCell(w, "name"); got != "ZAlex" {
		t.Errorf("name %q, want ZAlex", got)
	}
	if !escDirty(w) {
		t.Error("row no longer marked changed")
	}
}

// Escape with no editor open discards nothing: a change kept with
// Enter survives it, and so does a second Escape after a cell's own.
// Only the Cancel button throws unsaved changes away.
func TestEscapeOnTheGridKeepsChanges(t *testing.T) {
	w := escWindow(t)
	editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "name"))
	escType(w, "Z")
	escPress(w, gg.KeyEnter)
	editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "on"))
	escPress(w, gg.KeySpace)
	escPress(w, gg.KeyEscape) // the checkbox cell's own
	escPress(w, gg.KeyEscape) // on the grid
	escPress(w, gg.KeyEscape)
	if got := escCell(w, "name"); got != "ZAlex" {
		t.Errorf("name %q, want ZAlex", got)
	}
	if got := escCell(w, "on"); got != "false" {
		t.Errorf("on %q, want false", got)
	}
	if !escDirty(w) {
		t.Error("row no longer marked changed")
	}
}
