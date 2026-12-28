package datagrid

import (
	"strings"
	"testing"
	"time"

	gg "github.com/go-gui-org/go-gui/gui"
)

// Double-click detection is a matter of time, not of frames (#1708). An idle
// window draws few frames, so these drive the clock with TestStep: each pause
// is long in time and short in frames.

// dblClickGrid renders a grid with one editable, resizable column.
func dblClickGrid(t *testing.T) *gg.Window {
	t.Helper()
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 400, Height: 200})
	w.TestRender(func(w *gg.Window) gg.View {
		return New(w, DataGridCfg{
			ID: "g1",
			Columns: []GridColumnCfg{{
				ID: "name", Title: "Name", Editable: true,
				Resizable: true, Width: gg.SomeF(120),
			}},
			OnCellEdit: func(GridCellEdit, gg.EventCtx) {},
			Rows:       []GridRow{{ID: "row1", Cells: map[string]string{"name": "Alex"}}},
		})
	})
	// Frame 0 was a special case of the old rule. Start past it.
	w.TestStep(time.Millisecond)
	return w
}

// pressAt clicks the left button at x, y with the given modifiers.
func pressAt(w *gg.Window, x, y float32, mods gg.Modifier) {
	for _, typ := range []gg.EventType{gg.EventMouseDown, gg.EventMouseUp} {
		w.EventFn(&gg.Event{Type: typ, MouseButton: gg.MouseLeft,
			MouseX: x, MouseY: y, Modifiers: mods})
	}
}

// cellPoint is a point inside the only cell of row1.
func cellPoint(t *testing.T, w *gg.Window) (float32, float32) {
	t.Helper()
	row, ok := w.TestRender(nil).FindByID(gg.ScopeID("g1", "row", "row1"))
	if !ok {
		t.Fatal("no row1")
	}
	return row.Shape.X + 50, row.Shape.Y + row.Shape.Height/2
}

func TestCellDoubleClickStartsEdit(t *testing.T) {
	w := dblClickGrid(t)
	x, y := cellPoint(t, w)
	pressAt(w, x, y, 0)
	w.TestStep(100 * time.Millisecond)
	pressAt(w, x, y, 0)
	if got := dataGridEditingRowID("g1", w); got != "row1" {
		t.Fatalf("editing=%q, want row1", got)
	}
}

func TestCellSlowClicksDoNotStartEdit(t *testing.T) {
	w := dblClickGrid(t)
	x, y := cellPoint(t, w)
	pressAt(w, x, y, 0)
	w.TestStep(2 * time.Second)
	pressAt(w, x, y, 0)
	if got := dataGridEditingRowID("g1", w); got != "" {
		t.Fatalf("editing=%q, want none", got)
	}
}

// A Ctrl-click is not the first half of a double-click, and it must not leave
// the record of an earlier plain click for the next one to match.
func TestCellModifierClickForgetsTheCell(t *testing.T) {
	w := dblClickGrid(t)
	x, y := cellPoint(t, w)
	pressAt(w, x, y, 0)
	w.TestStep(2 * time.Second)
	pressAt(w, x, y, gg.ModCtrl)
	w.TestStep(100 * time.Millisecond)
	pressAt(w, x, y, 0)
	if got := dataGridEditingRowID("g1", w); got != "" {
		t.Fatalf("editing=%q, want none", got)
	}
}

func TestResizeHandleSlowClicksDoNotAutoFit(t *testing.T) {
	w := dblClickGrid(t)
	w.SetFocus("g1:header:name")
	handle, ok := w.TestRender(nil).FindByID("g1:resize:name")
	if !ok {
		t.Fatal("no resize handle")
	}
	x := handle.Shape.X + handle.Shape.Width/2
	y := handle.Shape.Y + handle.Shape.Height/2
	pressAt(w, x, y, 0)
	w.TestStep(2 * time.Second)
	pressAt(w, x, y, 0)
	// Nothing was dragged, so only an auto-fit could fix a column's width.
	cw := gg.StateMap[string, dataGridColWidths](w, nsDgColWidths, capModerate)
	if widths, _ := cw.Get("g1"); widths.Fixed["name"] {
		t.Fatalf("column was auto-fitted: %v", widths.Widths)
	}
}

// A press on something else in the grid ends the pairing. Without that, the
// record of an old press stays, and a later press elsewhere within 4 px counts
// as the first half of the double-click.
func TestResizeHandleHeaderPressForgetsTheHandle(t *testing.T) {
	w := dblClickGrid(t)
	w.SetFocus("g1:header:name")
	handle, ok := w.TestRender(nil).FindByID("g1:resize:name")
	if !ok {
		t.Fatal("no resize handle")
	}
	x := handle.Shape.X + 1
	y := handle.Shape.Y + handle.Shape.Height/2
	pressAt(w, x, y, 0)
	w.TestStep(2 * time.Second)
	pressAt(w, x-2, y, 0) // the header cell, beside the handle
	w.TestStep(100 * time.Millisecond)
	pressAt(w, x, y, 0)
	cw := gg.StateMap[string, dataGridColWidths](w, nsDgColWidths, capModerate)
	if widths, _ := cw.Get("g1"); widths.Fixed["name"] {
		t.Fatalf("column was auto-fitted: %v", widths.Widths)
	}
}

func TestCellDetailTogglePressForgetsTheCell(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 400, Height: 200})
	w.TestRender(func(w *gg.Window) gg.View {
		return New(w, DataGridCfg{
			ID: "g1",
			Columns: []GridColumnCfg{{
				ID: "name", Title: "Name", Editable: true, Width: gg.SomeF(120),
			}},
			Rows:       []GridRow{{ID: "row1", Cells: map[string]string{"name": "Alex"}}},
			OnCellEdit: func(GridCellEdit, gg.EventCtx) {},
			DetailRowView: func(GridRow, *gg.Window) gg.View {
				return gg.Text(gg.TextCfg{Text: "detail"})
			},
			OnDetailExpandedChange: func(map[string]bool, gg.EventCtx) {},
		})
	})
	w.TestStep(time.Millisecond)
	toggle, ok := w.TestRender(nil).FindByID("g1:detail_toggle:row1")
	if !ok {
		t.Fatal("no detail toggle")
	}
	x := toggle.Shape.X + toggle.Shape.Width - 1
	y := toggle.Shape.Y + toggle.Shape.Height/2
	pressAt(w, x+2, y, 0) // the cell, beside the toggle
	w.TestStep(2 * time.Second)
	pressAt(w, x, y, 0) // the toggle
	w.TestStep(100 * time.Millisecond)
	pressAt(w, x+2, y, 0)
	if got := dataGridEditingRowID("g1", w); got != "" {
		t.Fatalf("editing=%q, want none", got)
	}
}

// A row that cannot be edited is a different target too.
func TestTrackRowEditClickBlockedRowForgetsTheCell(t *testing.T) {
	w, click := trackGrid(t, true)
	click("row1", 1, 50)
	// What dataGridRowClick passes for a blocked neighbour row.
	dataGridTrackRowEditClick("g1", false, "g1:efocus:", 1, nil, nil,
		"row2", "g1", &gg.Event{ClickCount: 1}, w)
	click("row1", 2, 50)
	if got := dataGridEditingRowID("g1", w); got != "" {
		t.Fatalf("editing=%q, want none", got)
	}
}

// secondPress sends a press that the window counts as the second of a run, as
// after a press in the filter input a few pixels away. A count set by the
// caller stands for the backend's.
func secondPress(w *gg.Window, x, y float32) {
	w.EventFn(&gg.Event{Type: gg.EventMouseDown, MouseButton: gg.MouseLeft,
		MouseX: x, MouseY: y, ClickCount: 2})
	w.EventFn(&gg.Event{Type: gg.EventMouseUp, MouseButton: gg.MouseLeft,
		MouseX: x, MouseY: y})
}

// filterGrid is dblClickGrid with a filter row and grouped rows.
func filterGrid(t *testing.T) *gg.Window {
	t.Helper()
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 400, Height: 300})
	w.TestRender(func(w *gg.Window) gg.View {
		return New(w, DataGridCfg{
			ID: "g1",
			Columns: []GridColumnCfg{{
				ID: "name", Title: "Name", Editable: true, Filterable: true,
				Resizable: true, Width: gg.SomeF(120),
			}},
			ShowFilterRow: true,
			GroupBy:       []string{"name"},
			OnQueryChange: func(GridQueryState, gg.EventCtx) {},
			OnCellEdit:    func(GridCellEdit, gg.EventCtx) {},
			Rows:          []GridRow{{ID: "row1", Cells: map[string]string{"name": "Alex"}}},
		})
	})
	w.TestStep(time.Millisecond)
	return w
}

// A press in a filter input moves the focus there, which is how the grid
// learns of it: the input takes the press itself.
func TestCellFilterFocusForgetsTheCell(t *testing.T) {
	w := filterGrid(t)
	x, y := cellPoint(t, w)
	pressAt(w, x, y, 0)
	w.TestStep(2 * time.Second)
	w.SetFocus(gg.ScopeID("g1", "filter", "name"))
	secondPress(w, x, y)
	if got := dataGridEditingRowID("g1", w); got != "" {
		t.Fatalf("editing=%q, want none", got)
	}
}

func TestResizeHandleFilterFocusForgetsTheHandle(t *testing.T) {
	w := filterGrid(t)
	w.SetFocus("g1:header:name")
	handle, ok := w.TestRender(nil).FindByID("g1:resize:name")
	if !ok {
		t.Fatal("no resize handle")
	}
	x := handle.Shape.X + handle.Shape.Width/2
	y := handle.Shape.Y + handle.Shape.Height/2
	pressAt(w, x, y, 0)
	w.TestStep(2 * time.Second)
	w.SetFocus(gg.ScopeID("g1", "filter", "name"))
	// The handle shows while its column has the focus or the pointer.
	w.EventFn(&gg.Event{Type: gg.EventMouseMove, MouseX: x, MouseY: y})
	w.TestRender(nil)
	secondPress(w, x, y)
	cw := gg.StateMap[string, dataGridColWidths](w, nsDgColWidths, capModerate)
	if widths, _ := cw.Get("g1"); widths.Fixed["name"] {
		t.Fatalf("column was auto-fitted: %v", widths.Widths)
	}
}

func TestCellGroupRowPressForgetsTheCell(t *testing.T) {
	w := filterGrid(t)
	row, ok := w.TestRender(nil).FindByID(gg.ScopeID("g1", "row", "row1"))
	if !ok {
		t.Fatal("no row1")
	}
	x, y := row.Shape.X+50, row.Shape.Y+2
	pressAt(w, x, y, 0)
	w.TestStep(2 * time.Second)
	pressAt(w, x, y-4, 0) // the group header above
	w.TestStep(100 * time.Millisecond)
	pressAt(w, x, y, 0)
	if got := dataGridEditingRowID("g1", w); got != "" {
		t.Fatalf("editing=%q, want none", got)
	}
}

// The focus between the two presses of a double-click is not the grid's to
// decide: a FocusDisabled grid cannot keep it, and OnSelectionChange may move
// it. Neither may stop the edit.
func TestCellDoubleClickWhenFocusMoves(t *testing.T) {
	tests := []struct {
		name      string
		disabled  bool
		filterRow bool
		moveFocus bool
	}{
		{name: "focus disabled", disabled: true},
		{name: "focus disabled with filters", disabled: true, filterRow: true},
		{name: "selection change moves focus", moveFocus: true},
		{name: "selection change, with filters", filterRow: true, moveFocus: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 400, Height: 300})
			w.TestRender(func(w *gg.Window) gg.View {
				cfg := DataGridCfg{
					ID: "g1",
					Columns: []GridColumnCfg{{
						ID: "name", Editable: true, Filterable: true, Width: gg.SomeF(120),
					}},
					FocusDisabled: tc.disabled,
					ShowFilterRow: tc.filterRow,
					OnQueryChange: func(GridQueryState, gg.EventCtx) {},
					OnCellEdit:    func(GridCellEdit, gg.EventCtx) {},
					Rows:          []GridRow{{ID: "row1", Cells: map[string]string{"name": "Alex"}}},
				}
				if tc.moveFocus {
					cfg.OnSelectionChange = func(_ GridSelection, ctx gg.EventCtx) {
						ctx.Window.SetFocus("other")
					}
				}
				return gg.Column(gg.ContainerCfg{Sizing: gg.FillFill, Content: []gg.View{
					New(w, cfg),
					gg.Button(gg.ButtonCfg{ID: "other", OnClick: func(gg.EventCtx) {}}),
				}})
			})
			w.TestStep(time.Millisecond)
			x, y := cellPoint(t, w)
			pressAt(w, x, y, 0)
			w.TestStep(100 * time.Millisecond)
			pressAt(w, x, y, 0)
			if got := dataGridEditingRowID("g1", w); got != "row1" {
				t.Fatalf("editing=%q, want row1", got)
			}
		})
	}
}

// The blank area beside the columns is not the cell.
func TestCellBackgroundPressForgetsTheCell(t *testing.T) {
	w := dblClickGrid(t)
	row, ok := w.TestRender(nil).FindByID(gg.ScopeID("g1", "row", "row1"))
	if !ok {
		t.Fatal("no row1")
	}
	// The one column is 120 px wide, so these are 4 px apart: on the cell
	// and past it.
	x, y := row.Shape.X+118, row.Shape.Y+row.Shape.Height/2
	pressAt(w, x, y, 0)
	w.TestStep(2 * time.Second)
	pressAt(w, x+4, y, 0)
	w.TestStep(100 * time.Millisecond)
	pressAt(w, x, y, 0)
	if got := dataGridEditingRowID("g1", w); got != "" {
		t.Fatalf("editing=%q, want none", got)
	}
}

// OnSelectionChange may focus a filter input. That is not a press on it.
func TestCellDoubleClickWhenSelectionFocusesFilter(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 400, Height: 300})
	w.TestRender(func(w *gg.Window) gg.View {
		return New(w, DataGridCfg{
			ID: "g1",
			Columns: []GridColumnCfg{{
				ID: "name", Editable: true, Filterable: true, Width: gg.SomeF(120),
			}},
			ShowFilterRow: true,
			OnQueryChange: func(GridQueryState, gg.EventCtx) {},
			OnCellEdit:    func(GridCellEdit, gg.EventCtx) {},
			OnSelectionChange: func(_ GridSelection, ctx gg.EventCtx) {
				ctx.Window.SetFocus(gg.ScopeID("g1", "filter", "name"))
			},
			Rows: []GridRow{{ID: "row1", Cells: map[string]string{"name": "Alex"}}},
		})
	})
	w.TestStep(time.Millisecond)
	x, y := cellPoint(t, w)
	pressAt(w, x, y, 0)
	w.TestStep(100 * time.Millisecond)
	pressAt(w, x, y, 0)
	if got := dataGridEditingRowID("g1", w); got != "row1" {
		t.Fatalf("editing=%q, want row1", got)
	}
}

// The handler that drops the click records consumes nothing, so it must sit
// where no ancestor in the grid also takes the click: the grid root.
func TestGridClickHandlersReportNoUnconsumedEvent(t *testing.T) {
	w := filterGrid(t)
	// The scrollbar parts, which have no ID, report on their own.
	for _, f := range w.TestUnconsumedEvents() {
		if strings.Contains(f, `"g1`) {
			t.Errorf("finding: %s", f)
		}
	}
}
