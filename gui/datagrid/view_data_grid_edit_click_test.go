package datagrid

import (
	"fmt"
	"testing"
	"time"

	gg "github.com/go-gui-org/go-gui/gui"
)

// editClickDouble double-clicks the middle of the shape with effective
// ID id, as the backend sends it: two presses and releases, a frame
// apart.
func editClickDouble(t *testing.T, w *gg.Window, id string) {
	t.Helper()
	editClickPair(t, w, id, id)
}

// editClickPair clicks the middle of shape first, then of shape second,
// quickly enough for a double-click.
func editClickPair(t *testing.T, w *gg.Window, first, second string) {
	t.Helper()
	// A first click at frame 0 does not count as the start of a double
	// click.
	w.TestStep(16 * time.Millisecond)
	for _, id := range []string{first, second} {
		x, y := editClickPoint(t, w.TestRender(nil), id)
		down := gg.Event{Type: gg.EventMouseDown, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y}
		w.EventFn(&down)
		up := gg.Event{Type: gg.EventMouseUp, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y}
		w.EventFn(&up)
		w.TestRender(nil)
	}
}

// editClickPoint is the middle of the shape with effective ID id, which
// must show there.
func editClickPoint(t *testing.T, root *gg.Layout, id string) (float32, float32) {
	t.Helper()
	ly, ok := root.FindByID(id)
	if !ok {
		t.Fatalf("no shape %q", id)
	}
	x, y := ly.Shape.X+ly.Shape.Width/2, ly.Shape.Y+ly.Shape.Height/2
	if !ly.Shape.PointInShape(x, y) {
		t.Fatalf("the middle of %q is not visible", id)
	}
	return x, y
}

func editClickCfg() DataGridCfg {
	return DataGridCfg{
		ID:         "g",
		OnCellEdit: func(GridCellEdit, gg.EventCtx) {},
		Columns: []GridColumnCfg{
			{ID: "team", Title: "Team", Width: gg.SomeF(100)},
			{ID: "name", Title: "Name", Editable: true, Width: gg.SomeF(100)},
			{ID: "city", Title: "City", Editable: true, Width: gg.SomeF(100)},
			{ID: "email", Title: "Email", Editable: true, Width: gg.SomeF(150)},
			{ID: "role", Title: "Role", Width: gg.SomeF(100)},
		},
		Rows: []GridRow{
			{ID: "1", Cells: map[string]string{"name": "Alex", "team": "Core", "city": "Austin", "email": "alex@example.com", "role": "QA"}},
			{ID: "2", Cells: map[string]string{"name": "Mina", "team": "Data", "city": "Boston", "email": "mina@example.com", "role": "Engineer"}},
		},
	}
}

func editClickWindow(t *testing.T) *gg.Window {
	t.Helper()
	cfg := editClickCfg()
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})
	w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	return w
}

// A double-click starts editing the row with the cursor in the cell
// that was clicked. Name, the first editable column, is not clicked:
// the cursor once went there whatever the click (#1488).
func TestEditStartsInTheClickedCell(t *testing.T) {
	for _, tc := range []struct {
		col  string
		want int
	}{
		{"email", 3},
		{"city", 2},
	} {
		t.Run(tc.col, func(t *testing.T) {
			w := editClickWindow(t)
			editClickDouble(t, w, gg.ScopeID("g", "cell", "2", tc.col))
			if got := dataGridEditingRowID("g", w); got != "2" {
				t.Fatalf("editing row %q, want 2", got)
			}
			want := gg.ScopeIDN("g", dataGridEditFocusScope, tc.want)
			if got := w.FocusID(); got != want {
				t.Errorf("focus %q, want %q", got, want)
			}
		})
	}
}

// A double-click on a cell that cannot be edited starts nothing, and
// ends the edit of its row (#1488).
func TestEditNotFromAFixedCell(t *testing.T) {
	team := gg.ScopeID("g", "cell", "2", "team")
	t.Run("starts nothing", func(t *testing.T) {
		w := editClickWindow(t)
		editClickDouble(t, w, team)
		if got := dataGridEditingRowID("g", w); got != "" {
			t.Errorf("editing row %q, want none", got)
		}
		if got := w.FocusID(); got != "g" {
			t.Errorf("focus %q, want the grid", got)
		}
	})
	t.Run("ends the row's edit", func(t *testing.T) {
		w := editClickWindow(t)
		editClickDouble(t, w, gg.ScopeID("g", "cell", "2", "email"))
		if got := dataGridEditingRowID("g", w); got != "2" {
			t.Fatalf("editing row %q, want 2", got)
		}
		editClickDouble(t, w, team)
		if got := dataGridEditingRowID("g", w); got != "" {
			t.Errorf("editing row %q, want none", got)
		}
		if got := w.FocusID(); got != "g" {
			t.Errorf("focus %q, want the grid", got)
		}
	})
}

// With pinned columns, the cell is found by what shows: a scrolling
// cell that has moved under a pinned one does not take its clicks. The
// right pin is where that counts: the row holds it after the scrolling
// cells.
func TestEditStartsInTheClickedPinnedCell(t *testing.T) {
	last := pinTestCols - 1
	mut := func(cfg *DataGridCfg) {
		cfg.OnCellEdit = func(GridCellEdit, gg.EventCtx) {}
		for i := range cfg.Columns {
			cfg.Columns[i].Editable = true
		}
	}
	pins := map[int]GridColumnPin{0: GridColumnPinLeft, 1: GridColumnPinLeft, last: GridColumnPinRight}
	w := pinWindow(t, 500, pins, mut)
	// Halfway through a column, so a scrolling cell lies under each
	// pinned one.
	pinScroll(w, -165)
	for _, c := range []int{1, 4, last} {
		t.Run(fmt.Sprint("c", c), func(t *testing.T) {
			editClickDouble(t, w, gg.ScopeID("g", "cell", "4", fmt.Sprint("c", c)))
			want := gg.ScopeIDN("g", dataGridEditFocusScope, c)
			if got := w.FocusID(); got != want {
				t.Errorf("focus %q, want %q", got, want)
			}
			dataGridClearEditingRow("g", w)
		})
	}
}

// Two quick clicks on different cells of a row are not a double-click
// (#1488).
func TestEditNotFromClicksOnTwoCells(t *testing.T) {
	team := gg.ScopeID("g", "cell", "2", "team")
	email := gg.ScopeID("g", "cell", "2", "email")
	for _, pair := range [][2]string{{team, email}, {email, team}} {
		t.Run(pair[0]+" then "+pair[1], func(t *testing.T) {
			w := editClickWindow(t)
			editClickPair(t, w, pair[0], pair[1])
			if got := dataGridEditingRowID("g", w); got != "" {
				t.Errorf("editing row %q, want none", got)
			}
		})
	}
	t.Run("an open edit stays", func(t *testing.T) {
		w := editClickWindow(t)
		editClickDouble(t, w, email)
		// Team and Role are the open row's plain cells: two quick clicks
		// on them are no double-click on a cell that cannot be edited.
		editClickPair(t, w, team, gg.ScopeID("g", "cell", "2", "role"))
		if got := dataGridEditingRowID("g", w); got != "2" {
			t.Errorf("editing row %q, want 2", got)
		}
	})
}

// The cell lookup runs on every row click of an editable grid, so it
// allocates nothing.
func TestEditCellLookupAllocatesNothing(t *testing.T) {
	w := editClickWindow(t)
	root := w.TestRender(nil)
	row, ok := root.FindByID(gg.ScopeID("g", "row", "2"))
	if !ok {
		t.Fatal("no row")
	}
	cell, _ := root.FindByID(gg.ScopeID("g", "cell", "2", "email"))
	e := &gg.Event{
		MouseX: cell.Shape.X + cell.Shape.Width/2 - row.Shape.X,
		MouseY: row.Shape.Height / 2,
	}
	if colID, hit := dataGridClickedColID(row, "g", "2", e); !hit || colID != "email" {
		t.Fatalf("lookup gave %q, %v; want email", colID, hit)
	}
	if n := testing.AllocsPerRun(100, func() { dataGridClickedColID(row, "g", "2", e) }); n != 0 {
		t.Errorf("lookup allocates %v times, want 0", n)
	}
}
