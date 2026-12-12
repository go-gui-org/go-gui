package datagrid

import (
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// A resize drag leaves the focus where it was. Once the pointer leaves
// the column, its header controls hide as after any other hover; the
// drag used to focus the header cell, which kept the handle and the
// pin and reorder buttons shown (#1474). The handle stays in the tree
// and paints ColorsResize.Base only while the controls show.
func TestResizeLeavesFocusAlone(t *testing.T) {
	base := gg.RGB(180, 180, 180)
	cfg := DataGridCfg{
		ID:           "g1",
		ColorsResize: gg.ColorSet{Base: base},
		Columns: []GridColumnCfg{
			{ID: "c1", Title: "One", Resizable: true, Width: gg.SomeF(120)},
			{ID: "c2", Title: "Two", Resizable: true, Width: gg.SomeF(120)},
		},
		Rows: []GridRow{
			{ID: "r1", Cells: map[string]string{"c1": "a", "c2": "b"}},
			{ID: "r2", Cells: map[string]string{"c1": "c", "c2": "d"}},
		},
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
	w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	root := w.TestRender(nil)

	center := func(id string) (float32, float32) {
		t.Helper()
		ly, ok := root.FindByID(id)
		if !ok {
			t.Fatalf("no %q in the tree", id)
		}
		s := ly.Shape
		return s.X + s.Width/2, s.Y + s.Height/2
	}
	move := func(x, y float32) {
		w.EventFn(&gg.Event{Type: gg.EventMouseMove, MouseX: x, MouseY: y})
		root = w.TestRender(nil)
	}

	// Hover the header cell: its controls, and the handle, show.
	move(center(dataGridHeaderCellID("g1", "c1")))
	x, y := center(gg.ScopeID("g1", dataGridResizeScope, "c1"))
	startWidth := dataGridColumnWidthFor(cfg.Columns[0], dataGridColumnWidths("g1", cfg.Columns, w))

	w.FrameFn()
	w.EventFn(&gg.Event{Type: gg.EventMouseDown, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y})
	root = w.TestRender(nil)
	if w.IsFocus(dataGridHeaderCellID("g1", "c1")) {
		t.Error("the press on the handle focused the header cell")
	}
	w.EventFn(&gg.Event{Type: gg.EventMouseMove, MouseX: x + 30, MouseY: y})
	w.EventFn(&gg.Event{Type: gg.EventMouseUp, MouseButton: gg.MouseLeft, MouseX: x + 30, MouseY: y})
	root = w.TestRender(nil)
	if w.IsFocus(dataGridHeaderCellID("g1", "c1")) {
		t.Error("the release focused the header cell")
	}
	if got := dataGridColumnWidthFor(cfg.Columns[0], dataGridColumnWidths("g1", cfg.Columns, w)); got <= startWidth {
		t.Fatalf("column width %v after the drag, want more than %v", got, startWidth)
	}

	// The pointer moves down to a data row: the header controls hide.
	rx, ry := center(dataGridHeaderCellID("g1", "c1"))
	move(rx, ry+80)
	if ly, ok := root.FindByID(gg.ScopeID("g1", dataGridResizeScope, "c1")); !ok || ly.Shape.Color == base {
		t.Error("the resize handle still shows after the pointer left the column")
	}
}
