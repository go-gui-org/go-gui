package datagrid

import (
	"fmt"
	"maps"
	"strings"
	"testing"
	"time"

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
// Escape goes back to the row as the first edit left it, not to the
// key: with CRUD and with an app that keeps each write, ZAlex. An app
// that drops every write still holds Alex, so that goes back.
func TestEscapeAfterAKeyInARestartedEdit(t *testing.T) {
	for _, tc := range []struct {
		name       string
		crud, keep bool
		want       string
	}{
		{"crud", true, false, "ZAlex"},
		{"callback, app keeps", false, true, "ZAlex"},
		{"callback, app drops", false, false, "Alex"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var edits []string
			cfg := escCfg()
			cfg.ShowCRUDToolbar = tc.crud
			cfg.OnCellEdit = func(e GridCellEdit, _ gg.EventCtx) {
				edits = append(edits, e.Value)
				if tc.keep {
					cfg.Rows[0].Cells[e.ColID] = e.Value
				}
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
			if got := edits[len(edits)-1]; got != tc.want {
				t.Errorf("edits %q, want %s sent back last", edits, tc.want)
			}
			if tc.crud {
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

// Down, Enter, Down, Enter before the next frame, the calendar open:
// the first pair picks a week on, the second reopens the calendar and
// picks the start day again. The second pick is written: the same-day
// check compares with the value written last, not the frame's.
func TestDateRepickedBeforeTheNextFrame(t *testing.T) {
	w := escWindow(t)
	editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "start"))
	escPress(w, gg.KeyDown) // open the calendar
	for _, k := range []gg.KeyCode{gg.KeyDown, gg.KeyEnter, gg.KeyDown, gg.KeyEnter} {
		e := gg.Event{Type: gg.EventKeyDown, KeyCode: k}
		w.EventFn(&e)
	}
	w.TestRender(nil)
	got := dataGridParseEditorDate(escCell(w, "start"))
	if want := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC); !dataGridSameDay(got, want) {
		t.Errorf("start %q, want the day picked last, 1/2/2024", escCell(w, "start"))
	}
}

// A double-click on a cell that cannot be edited ends the edit, and F2
// before the next frame starts it again: Escape in the untouched cell
// keeps what the first edit wrote.
func TestEscapeAfterAMouseEndedEditRestarted(t *testing.T) {
	cfg := escCfg()
	cfg.Columns = append(cfg.Columns, GridColumnCfg{ID: "id", Title: "ID", Width: gg.SomeF(60)})
	cfg.Rows[0].Cells["id"] = "7"
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})
	w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	w.TestRender(nil)
	editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "name"))
	escType(w, "Z")
	// A double-click on the ID cell, with no frame after it.
	w.TestStep(16 * time.Millisecond)
	x, y := editClickPoint(t, w.TestRender(nil), gg.ScopeID("g", "cell", "1", "id"))
	for range 2 {
		down := gg.Event{Type: gg.EventMouseDown, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y}
		w.EventFn(&down)
		up := gg.Event{Type: gg.EventMouseUp, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y}
		w.EventFn(&up)
	}
	if got := dataGridEditingRowID("g", w); got != "" {
		t.Fatalf("editing row %q after the double-click, want none", got)
	}
	f2 := gg.Event{Type: gg.EventKeyDown, KeyCode: gg.KeyF2}
	w.EventFn(&f2)
	w.TestRender(nil)
	escPress(w, gg.KeyEscape)
	if got := escCell(w, "name"); got != "ZAlex" {
		t.Errorf("name %q, want ZAlex", got)
	}
}

// Space twice before the next frame toggles the checkbox cell twice,
// back to where it was; so does Space, Enter, F2, Space. After Escape
// has taken a toggle back, F2 and Space toggle it on again.
func TestCheckboxToggledTwiceBeforeTheNextFrame(t *testing.T) {
	for _, tc := range []struct {
		name    string
		keys    []gg.KeyCode
		refocus bool // F2 put the cursor in the first cell; Space after
		want    string
	}{
		{"two toggles", []gg.KeyCode{gg.KeySpace, gg.KeySpace}, false, "false"},
		{"across a restart", []gg.KeyCode{gg.KeySpace, gg.KeyEnter, gg.KeyF2}, true, "false"},
		{"after Escape", []gg.KeyCode{gg.KeySpace, gg.KeyEscape, gg.KeyF2}, true, "true"},
	} {
		for _, crud := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s crud=%v", tc.name, crud), func(t *testing.T) {
				// Without CRUD the cell is what the last OnCellEdit
				// call sent; the app keeps none of it.
				last := ""
				cfg := escCfg()
				cfg.ShowCRUDToolbar = crud
				cfg.OnCellEdit = func(e GridCellEdit, _ gg.EventCtx) { last = e.Value }
				w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
				w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
				w.TestRender(nil)
				editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "on"))
				// Space clicks on its key up, so each key goes down and up.
				press := func(k gg.KeyCode) {
					down := gg.Event{Type: gg.EventKeyDown, KeyCode: k}
					w.EventFn(&down)
					up := gg.Event{Type: gg.EventKeyUp, KeyCode: k}
					w.EventFn(&up)
				}
				for _, k := range tc.keys {
					press(k)
				}
				if tc.refocus {
					w.SetFocus(gg.ScopeIDN("g", dataGridEditFocusScope, 3))
					press(gg.KeySpace)
				}
				w.TestRender(nil)
				if crud {
					last = escCell(w, "on")
				}
				if last != tc.want {
					t.Errorf("on %q, want %q", last, tc.want)
				}
			})
		}
	}
}

// A click on another row ends the edit. Before the next frame the
// first row's editors are still on screen: a click in one, a key and
// Escape take back only that key, not what the ended edit kept.
func TestEscapeAfterAClickAwayAndBack(t *testing.T) {
	cfg := escCfg()
	cfg.Rows = append(cfg.Rows, GridRow{ID: "2", Cells: map[string]string{
		"name": "Bo", "role": "Dev", "start": "1/3/2024", "on": "true",
	}})
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
	w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	w.TestRender(nil)
	editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "name"))
	escType(w, "Z")
	root := w.TestRender(nil)
	click := func(id string) {
		x, y := editClickPoint(t, root, id)
		down := gg.Event{Type: gg.EventMouseDown, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y}
		w.EventFn(&down)
		up := gg.Event{Type: gg.EventMouseUp, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y}
		w.EventFn(&up)
	}
	click(gg.ScopeID("g", "cell", "2", "role"))
	if got := dataGridEditingRowID("g", w); got != "" {
		t.Fatalf("editing row %q after the click away, want none", got)
	}
	click(gg.ScopeIDN("g", dataGridEditFocusScope, 0))
	c := gg.Event{Type: gg.EventChar, CharCode: 'Y'}
	w.EventFn(&c)
	esc := gg.Event{Type: gg.EventKeyDown, KeyCode: gg.KeyEscape}
	w.EventFn(&esc)
	w.TestRender(nil)
	if got := escCell(w, "name"); got != "ZAlex" {
		t.Errorf("name %q, want ZAlex", got)
	}
}

// An app that drops every write, without CRUD: the cell keeps showing
// its value, and a toggle or a pick in a later frame starts from what
// the frame shows, not from the dropped write. Both tries are sent.
func TestEditAfterTheAppDroppedAWrite(t *testing.T) {
	for _, tc := range []struct {
		col  string
		act  func(w *gg.Window)
		want string
	}{
		{"on", func(w *gg.Window) { escPress(w, gg.KeySpace) }, "true"},
		{"start", func(w *gg.Window) {
			escPress(w, gg.KeyDown) // open the calendar
			escPress(w, gg.KeyDown) // a week on
			escPress(w, gg.KeyEnter)
		}, "1/9/2024"},
	} {
		t.Run(tc.col, func(t *testing.T) {
			var edits []string
			cfg := escCfg()
			cfg.ShowCRUDToolbar = false
			cfg.OnCellEdit = func(e GridCellEdit, _ gg.EventCtx) {
				edits = append(edits, e.Value)
			}
			w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
			w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
			w.TestRender(nil)
			editClickDouble(t, w, gg.ScopeID("g", "cell", "1", tc.col))
			tc.act(w)
			w.TestRender(nil)
			tc.act(w)
			w.TestRender(nil)
			if len(edits) != 2 || edits[0] != tc.want || edits[1] != tc.want {
				t.Errorf("edits %q, want %q twice", edits, tc.want)
			}
		})
	}
}

// A write counts for the cell's later keys until the grid is built
// again, and only for the row it went to: a blur commit from the row
// an edit just left can land after the build that shows the next row.
func TestLatestCellValue(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int)})
	gg.StateMap[string, dataGridEditState](w, nsDgEdit, capModerate).Set("g", dataGridEditState{})
	dataGridMarkWritten("g", "1", "on", "true", w)
	if got := dataGridLatestCellValue("g", false, "1", "on", "false", w); got != "true" {
		t.Errorf("row 1 %q, want the write, true", got)
	}
	if got := dataGridLatestCellValue("g", false, "2", "on", "false", w); got != "false" {
		t.Errorf("row 2 %q, want its own value, false", got)
	}
	dataGridKeepEditStart("g", nil, "", false, w) // the next build
	if got := dataGridLatestCellValue("g", false, "1", "on", "false", w); got != "false" {
		t.Errorf("row 1 after a build %q, want the built value, false", got)
	}
}

// The Cancel button drops a toggle; a click before the next frame on
// the checkbox still on screen starts from the cell as Cancel left it.
func TestCheckboxClickedAfterCancelBeforeTheNextFrame(t *testing.T) {
	w := escWindow(t)
	editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "on"))
	escPress(w, gg.KeySpace)
	if got := escCell(w, "on"); got != "true" {
		t.Fatalf("on %q after Space, want true", got)
	}
	root := w.TestRender(nil)
	click := func(id string) {
		x, y := editClickPoint(t, root, id)
		down := gg.Event{Type: gg.EventMouseDown, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y}
		w.EventFn(&down)
		up := gg.Event{Type: gg.EventMouseUp, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y}
		w.EventFn(&up)
	}
	click(gg.ScopeID("g", "crud_cancel"))
	if got := escCell(w, "on"); got != "false" {
		t.Fatalf("on %q after Cancel, want false", got)
	}
	click(gg.ScopeIDN("g", dataGridEditFocusScope, 3))
	w.TestRender(nil)
	if got := escCell(w, "on"); got != "true" {
		t.Errorf("on %q, want true", got)
	}
}

// Without CRUD, an app that keeps each write: a toggle shown by a
// frame, then Escape and a click on the checkbox still on screen, both
// before the next frame. The click starts from what Escape sent back.
func TestCheckboxClickedAfterEscapeWithoutCrud(t *testing.T) {
	var edits []string
	cfg := escCfg()
	cfg.ShowCRUDToolbar = false
	cfg.OnCellEdit = func(e GridCellEdit, _ gg.EventCtx) {
		edits = append(edits, e.Value)
		cfg.Rows[0].Cells[e.ColID] = e.Value
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
	w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	w.TestRender(nil)
	editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "on"))
	escPress(w, gg.KeySpace)
	root := w.TestRender(nil)
	esc := gg.Event{Type: gg.EventKeyDown, KeyCode: gg.KeyEscape}
	w.EventFn(&esc)
	x, y := editClickPoint(t, root, gg.ScopeIDN("g", dataGridEditFocusScope, 3))
	down := gg.Event{Type: gg.EventMouseDown, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y}
	w.EventFn(&down)
	up := gg.Event{Type: gg.EventMouseUp, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y}
	w.EventFn(&up)
	w.TestRender(nil)
	if strings.Join(edits, ",") != "true,false,true" {
		t.Errorf("edits %q, want true, false, true", edits)
	}
}

// Without CRUD, an app that drops every write still holds Alex after
// Z was typed. An edit ended by a click and started again keeps that,
// not the dropped ZAlex: Escape after a key sends Alex back. Both ways
// a click ends an edit: a double-click on a cell that cannot be edited
// (then F2 and a frame), and a click on another row (then a click back
// in the editor still on screen, before the next frame).
func TestEscapeAfterADroppedWriteAndAClick(t *testing.T) {
	for _, way := range []string{"double-click", "click away"} {
		t.Run(way, func(t *testing.T) {
			var edits []string
			cfg := escCfg()
			cfg.ShowCRUDToolbar = false
			cfg.Columns = append(cfg.Columns, GridColumnCfg{ID: "id", Title: "ID", Width: gg.SomeF(60)})
			cfg.Rows[0].Cells["id"] = "7"
			cfg.Rows = append(cfg.Rows, GridRow{ID: "2", Cells: map[string]string{
				"name": "Bo", "role": "Dev", "start": "1/3/2024", "on": "true", "id": "8",
			}})
			cfg.OnCellEdit = func(e GridCellEdit, _ gg.EventCtx) { edits = append(edits, e.Value) }
			w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})
			w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
			w.TestRender(nil)
			editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "name"))
			escType(w, "Z")
			w.TestStep(16 * time.Millisecond)
			root := w.TestRender(nil)
			click := func(id string) {
				x, y := editClickPoint(t, root, id)
				down := gg.Event{Type: gg.EventMouseDown, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y}
				w.EventFn(&down)
				up := gg.Event{Type: gg.EventMouseUp, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y}
				w.EventFn(&up)
			}
			if way == "double-click" {
				click(gg.ScopeID("g", "cell", "1", "id"))
				click(gg.ScopeID("g", "cell", "1", "id"))
				f2 := gg.Event{Type: gg.EventKeyDown, KeyCode: gg.KeyF2}
				w.EventFn(&f2)
				w.TestRender(nil)
			} else {
				click(gg.ScopeID("g", "cell", "2", "role"))
				click(gg.ScopeIDN("g", dataGridEditFocusScope, 0))
			}
			c := gg.Event{Type: gg.EventChar, CharCode: 'Y'}
			w.EventFn(&c)
			esc := gg.Event{Type: gg.EventKeyDown, KeyCode: gg.KeyEscape}
			w.EventFn(&esc)
			w.TestRender(nil)
			if got := edits[len(edits)-1]; got != "Alex" {
				t.Errorf("edits %q, want Alex sent back last", edits)
			}
		})
	}
}

// The Cancel button drops a change; F2, a key and Escape before the
// next frame go back to the row as Cancel left it, and the row is not
// marked changed.
func TestEscapeAfterCancelAndARestart(t *testing.T) {
	w := escWindow(t)
	editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "name"))
	escType(w, "Z")
	root := w.TestRender(nil)
	x, y := editClickPoint(t, root, gg.ScopeID("g", "crud_cancel"))
	down := gg.Event{Type: gg.EventMouseDown, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y}
	w.EventFn(&down)
	up := gg.Event{Type: gg.EventMouseUp, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y}
	w.EventFn(&up)
	for _, e := range []gg.Event{
		{Type: gg.EventKeyDown, KeyCode: gg.KeyF2},
		{Type: gg.EventChar, CharCode: 'Y'},
		{Type: gg.EventKeyDown, KeyCode: gg.KeyEscape},
	} {
		w.EventFn(&e)
	}
	w.TestRender(nil)
	if got := escCell(w, "name"); got != "Alex" {
		t.Errorf("name %q, want Alex", got)
	}
	if escDirty(w) {
		t.Error("row marked changed")
	}
}

// Without CRUD, an app that keeps each write in a new map: Z, Enter,
// F2, Y and Escape all before the next frame. The row the first edit
// left is ZAlex, written in this frame and not yet built, and Escape
// sends that back.
func TestEscapeAfterARestartInOneFrameWithoutCrud(t *testing.T) {
	var edits []string
	cfg := escCfg()
	cfg.ShowCRUDToolbar = false
	cfg.OnCellEdit = func(e GridCellEdit, _ gg.EventCtx) {
		edits = append(edits, e.Value)
		cells := maps.Clone(cfg.Rows[0].Cells)
		cells[e.ColID] = e.Value
		cfg.Rows[0].Cells = cells
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
	w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	w.TestRender(nil)
	editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "name"))
	for _, e := range []gg.Event{
		{Type: gg.EventChar, CharCode: 'Z'},
		{Type: gg.EventKeyDown, KeyCode: gg.KeyEnter},
		{Type: gg.EventKeyDown, KeyCode: gg.KeyF2},
		{Type: gg.EventChar, CharCode: 'Y'},
		{Type: gg.EventKeyDown, KeyCode: gg.KeyEscape},
	} {
		w.EventFn(&e)
	}
	w.TestRender(nil)
	if got := edits[len(edits)-1]; got != "ZAlex" {
		t.Errorf("edits %q, want ZAlex sent back last", edits)
	}
}

// A grid built with CRUD, then without it: the working copy stays
// stored but no longer counts. Enter, F2, Y and Escape before the next
// frame send back what the app holds, ZBo, not the old copy's Alex.
func TestEscapeAfterCrudTurnedOff(t *testing.T) {
	var edits []string
	cfg := escCfg()
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
	w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	w.TestRender(nil)
	cfg.ShowCRUDToolbar = false
	cfg.Rows[0].Cells["name"] = "Bo"
	cfg.OnCellEdit = func(e GridCellEdit, _ gg.EventCtx) {
		edits = append(edits, e.Value)
		cfg.Rows[0].Cells[e.ColID] = e.Value
	}
	w.TestRender(nil)
	editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "name"))
	escType(w, "Z")
	for _, e := range []gg.Event{
		{Type: gg.EventKeyDown, KeyCode: gg.KeyEnter},
		{Type: gg.EventKeyDown, KeyCode: gg.KeyF2},
		{Type: gg.EventChar, CharCode: 'Y'},
		{Type: gg.EventKeyDown, KeyCode: gg.KeyEscape},
	} {
		w.EventFn(&e)
	}
	w.TestRender(nil)
	if got := edits[len(edits)-1]; got != "ZBo" {
		t.Errorf("edits %q, want ZBo sent back last", edits)
	}
}

// Without CRUD: Z, Enter and F2 before the next frame, then a frame,
// then Y and Escape. The frame shows what the app took of Z, and
// Escape goes back to that: Alex when the app drops every write, ZAlex
// when it keeps each one. The same when Y comes before the frame. An
// app that changes each write it keeps, such as to upper case, gets
// back the Z write, or what a frame showed of it, and not the Y write.
// Backspace that takes Z back before the frame does not hide the Z.
func TestEscapeAfterARestartAndAFrameWithoutCrud(t *testing.T) {
	upper := strings.ToUpper
	clearY := func(v string) string {
		if strings.Contains(v, "Y") {
			return ""
		}
		return v
	}
	for _, tc := range []struct {
		name      string
		keep      bool
		fix       func(string) string // how the app changes a write it keeps
		yBefore   bool                // Y typed before the frame
		zBuilt    bool                // a frame between Z and Enter
		backspace bool                // Backspace in place of Y
		want      string
	}{
		{name: "app drops", want: "Alex"},
		{name: "app keeps", keep: true, want: "ZAlex"},
		{name: "app drops, Y before the frame", yBefore: true, want: "Alex"},
		{name: "app keeps, Y before the frame", keep: true, yBefore: true, want: "ZAlex"},
		{name: "app upper-cases", keep: true, fix: upper, want: "ZALEX"},
		{name: "app upper-cases, Y before the frame", keep: true, fix: upper, yBefore: true, want: "ZAlex"},
		{name: "app upper-cases, Z built, Y before the frame", keep: true, fix: upper, yBefore: true, zBuilt: true, want: "ZALEX"},
		{name: "app clears a write with Y, Z built, Y before the frame", keep: true, fix: clearY, yBefore: true, zBuilt: true, want: "ZAlex"},
		{name: "app keeps, Backspace before the frame", keep: true, yBefore: true, backspace: true, want: "ZAlex"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var edits []string
			cfg := escCfg()
			cfg.ShowCRUDToolbar = false
			cfg.OnCellEdit = func(e GridCellEdit, _ gg.EventCtx) {
				edits = append(edits, e.Value)
				if tc.keep {
					cells := maps.Clone(cfg.Rows[0].Cells)
					cells[e.ColID] = e.Value
					if tc.fix != nil {
						cells[e.ColID] = tc.fix(e.Value)
					}
					cfg.Rows[0].Cells = cells
				}
			}
			w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
			w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
			w.TestRender(nil)
			editClickDouble(t, w, gg.ScopeID("g", "cell", "1", "name"))
			send := func(events ...gg.Event) {
				for _, e := range events {
					w.EventFn(&e)
				}
				w.TestRender(nil)
			}
			first := []gg.Event{{Type: gg.EventChar, CharCode: 'Z'}}
			if tc.zBuilt {
				send(first...)
				first = nil
			}
			first = append(first, []gg.Event{
				{Type: gg.EventKeyDown, KeyCode: gg.KeyEnter},
				{Type: gg.EventKeyDown, KeyCode: gg.KeyF2},
			}...)
			second := gg.Event{Type: gg.EventChar, CharCode: 'Y'}
			if tc.backspace {
				second = gg.Event{Type: gg.EventKeyDown, KeyCode: gg.KeyBackspace}
			}
			if tc.yBefore {
				send(append(first, second)...)
				send(gg.Event{Type: gg.EventKeyDown, KeyCode: gg.KeyEscape})
			} else {
				send(first...)
				send(second, gg.Event{Type: gg.EventKeyDown, KeyCode: gg.KeyEscape})
			}
			if got := edits[len(edits)-1]; got != tc.want {
				t.Errorf("edits %q, want %s sent back last", edits, tc.want)
			}
		})
	}
}
