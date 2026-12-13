package datagrid

import (
	"strings"
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// Escape in a cell whose editor wrote nothing tells the app nothing. A
// grid without CRUD cannot see the app's copy, so an untouched cell
// must not be reported as an edit; a touched one sends the start value
// back. A cell written in an earlier edit of the row counts as
// untouched again (#1490).
func TestEscapeWithoutCrudReportsOnlyTouchedCells(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(t *testing.T, w *gg.Window)
		want   []string
	}{
		{"untouched", func(*testing.T, *gg.Window) {}, nil},
		{"typed", func(_ *testing.T, w *gg.Window) { escType(w, "Z") }, []string{"ZAlex", "Alex"}},
		{"typed in an earlier edit", func(t *testing.T, w *gg.Window) {
			escType(w, "Z")
			escPress(w, gg.KeyEnter)
			editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "name"))
		}, []string{"ZAlex"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var edits []string
			cfg := escCfg()
			cfg.ShowCRUDToolbar = false
			cfg.OnCellEdit = func(e GridCellEdit, _ gg.EventCtx) {
				edits = append(edits, e.Value)
			}
			w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
			w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
			w.TestRender(nil)
			editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "name"))
			tc.change(t, w)
			escPress(w, gg.KeyEscape)
			w.TestRender(nil)
			if strings.Join(edits, ",") != strings.Join(tc.want, ",") {
				t.Errorf("edits %q, want %q", edits, tc.want)
			}
			if got := dataGridEditingRowID("g", w); got != "" {
				t.Errorf("editing row %q, want none", got)
			}
		})
	}
}

// Escape puts back a value longer than the limit for new input whole:
// the limit cuts what is typed, not what the row already had.
func TestEscapeRestoresALongValueWhole(t *testing.T) {
	long := strings.Repeat("a", dataGridMaxCellValueLen+10)
	cfg := escCfg()
	cfg.Rows[0].Cells["name"] = long
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
	w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	w.TestRender(nil)
	editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "name"))
	escType(w, "Z")
	if got := len(escCell(w, "name")); got != dataGridMaxCellValueLen {
		t.Fatalf("typed value %d runes, want it cut to %d", got, dataGridMaxCellValueLen)
	}
	escPress(w, gg.KeyEscape)
	if got := escCell(w, "name"); got != long {
		t.Errorf("name %d runes after Escape, want %d", len(got), len(long))
	}
	if escDirty(w) {
		t.Error("row still marked changed")
	}
}

// Escape after picking a date in a blank date cell leaves it blank,
// and the date does not come back when the cell is opened again: the
// editor's text follows its date back to empty.
func TestEscapeInABlankDateCell(t *testing.T) {
	cfg := escCfg()
	cfg.Rows[0].Cells["start"] = ""
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
	w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	w.TestRender(nil)
	cell := gg.ScopeID("g", "cell", "1", "start")
	editClickDouble(t, w, cell)
	escPress(w, gg.KeyDown) // open the calendar
	escPress(w, gg.KeyEnter)
	picked := escCell(w, "start")
	if picked == "" {
		t.Fatal("no date picked")
	}
	escPress(w, gg.KeyEscape)
	if got := escCell(w, "start"); got != "" {
		t.Fatalf("start %q after Escape, want blank", got)
	}
	editClickDouble(t, w, cell)
	w.SetFocus("elsewhere")
	w.TestRender(nil)
	w.TestRender(nil)
	if got := escCell(w, "start"); got != "" {
		t.Errorf("start %q after reopening, want blank (picked %q)", got, picked)
	}
	if escDirty(w) {
		t.Error("row marked changed")
	}
}

// Enter, F2 and a key before the next frame: the editors still on
// screen take the key before any frame keeps a new copy of the row.
// Escape goes back to what the first edit left, not to the key, with
// and without CRUD.
func TestEscapeAfterAKeyInARestartedEdit(t *testing.T) {
	for _, crud := range []bool{true, false} {
		t.Run(map[bool]string{true: "crud", false: "callback"}[crud], func(t *testing.T) {
			var edits []string
			cfg := escCfg()
			cfg.ShowCRUDToolbar = crud
			cfg.OnCellEdit = func(e GridCellEdit, _ gg.EventCtx) {
				edits = append(edits, e.Value)
			}
			w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
			w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
			w.TestRender(nil)
			editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "name"))
			escType(w, "Z")
			for _, e := range []gg.Event{
				{Type: gg.EventKeyDown, KeyCode: gg.KeyEnter},
				{Type: gg.EventKeyDown, KeyCode: gg.KeyF2},
				{Type: gg.EventChar, CharCode: 'Y'},
			} {
				w.EventFn(&e)
			}
			w.TestRender(nil)
			if got := dataGridEditingRowID("g", w); got != "1" {
				t.Fatalf("editing row %q after F2, want 1", got)
			}
			if got := edits[len(edits)-1]; !strings.Contains(got, "Y") {
				t.Fatalf("edits %q: the key after F2 was not written", edits)
			}
			escPress(w, gg.KeyEscape)
			if got := edits[len(edits)-1]; got != "ZAlex" {
				t.Errorf("edits %q, want ZAlex sent back last", edits)
			}
			if crud {
				if got := escCell(w, "name"); got != "ZAlex" {
					t.Errorf("name %q, want ZAlex", got)
				}
				if !escDirty(w) {
					t.Error("row no longer marked changed")
				}
			}
		})
	}
}

// More edits restarted before the next frame. Each starts from the row
// as the edit before left it: after Escape, the cell's start value;
// after a long value, the value as cut; after Enter with no key, the
// cell counts as untouched.
func TestEscapeInMoreRestartedEdits(t *testing.T) {
	long := strings.Repeat("a", dataGridMaxCellValueLen+10)
	for _, tc := range []struct {
		name, start string
		batch       []gg.Event
		want        string // "" without CRUD: no working copy to read
		wantEdits   int    // OnCellEdit calls after the batch's Escape
	}{
		{"after Escape", "Alex", []gg.Event{
			{Type: gg.EventKeyDown, KeyCode: gg.KeyEscape},
			{Type: gg.EventKeyDown, KeyCode: gg.KeyF2},
			{Type: gg.EventChar, CharCode: 'Y'},
		}, "Alex", 1},
		{"after a long value", long, []gg.Event{
			{Type: gg.EventKeyDown, KeyCode: gg.KeyEnter},
			{Type: gg.EventKeyDown, KeyCode: gg.KeyF2},
			{Type: gg.EventChar, CharCode: 'Y'},
		}, "Z" + long[:dataGridMaxCellValueLen-1], 1},
		{"untouched", "Alex", []gg.Event{
			{Type: gg.EventKeyDown, KeyCode: gg.KeyEnter},
			{Type: gg.EventKeyDown, KeyCode: gg.KeyF2},
		}, "ZAlex", 0},
		{"untouched without CRUD", "Alex", []gg.Event{
			{Type: gg.EventKeyDown, KeyCode: gg.KeyEnter},
			{Type: gg.EventKeyDown, KeyCode: gg.KeyF2},
		}, "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			edits := 0
			cfg := escCfg()
			cfg.Rows[0].Cells["name"] = tc.start
			cfg.ShowCRUDToolbar = tc.want != ""
			cfg.OnCellEdit = func(GridCellEdit, gg.EventCtx) { edits++ }
			w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
			w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
			w.TestRender(nil)
			editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "name"))
			escType(w, "Z")
			for _, e := range tc.batch {
				w.EventFn(&e)
			}
			w.TestRender(nil)
			if got := dataGridEditingRowID("g", w); got != "1" {
				t.Fatalf("editing row %q after F2, want 1", got)
			}
			edits = 0
			escPress(w, gg.KeyEscape)
			if got := escCell(w, "name"); tc.want != "" && got != tc.want {
				t.Errorf("name %.12q (%d runes), want %.12q (%d runes)",
					got, len(got), tc.want, len(tc.want))
			}
			if edits != tc.wantEdits {
				t.Errorf("%d OnCellEdit calls on Escape, want %d", edits, tc.wantEdits)
			}
		})
	}
}

// A double-click moves the edit to another row: what the first row's
// editors wrote does not count for the second. Escape in its untouched
// cell sends nothing, in a grid without CRUD.
func TestEscapeInAnotherRowAfterWriting(t *testing.T) {
	var edits []string
	cfg := escCfg()
	cfg.ShowCRUDToolbar = false
	cfg.Rows = append(cfg.Rows, GridRow{ID: "2", Cells: map[string]string{
		"name": "Bo", "role": "Dev", "start": "1/3/2024", "on": "true",
	}})
	cfg.OnCellEdit = func(e GridCellEdit, _ gg.EventCtx) {
		edits = append(edits, e.RowID+"="+e.Value)
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
	w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	w.TestRender(nil)
	editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "name"))
	escType(w, "Z")
	editClickDouble(t, w, gg.ScopeID("g", "cell", "2", "name"))
	if got := dataGridEditingRowID("g", w); got != "2" {
		t.Fatalf("editing row %q, want 2", got)
	}
	edits = nil
	escPress(w, gg.KeyEscape)
	if len(edits) != 0 {
		t.Errorf("edits %q on Escape, want none", edits)
	}
}
