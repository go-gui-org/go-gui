package datagrid

import (
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// Tests for #977: pointer moves over a grid skip the layout rebuild
// unless the hover look changes, and the header controls follow the
// hover target the last arrange recorded.

// hoverGrid renders a two-column, three-row grid "g1" and counts view
// generations into gens.
func hoverGrid(t *testing.T, gens *int) (*gg.Window, *gg.Layout) {
	t.Helper()
	cfg := DataGridCfg{
		ID:              "g1",
		TextStyleHeader: gg.CurrentTheme().TextStyleDef,
		TextStyle:       gg.CurrentTheme().TextStyleDef,
		ColorsHeader: gg.ColorSet{
			Base:  gg.RGB(240, 240, 240),
			Hover: gg.RGB(200, 200, 200),
		},
		ColorsRow: gg.ColorSet{
			Base:   gg.RGB(255, 255, 255),
			Hover:  gg.RGB(220, 220, 250),
			Border: gg.RGB(180, 180, 180),
		},
		ColorsResize:  gg.ColorSet{Base: gg.RGB(180, 180, 180)},
		PaddingHeader: gg.NewPadding(2, 4, 2, 4),
		SizeBorder:    gg.NoBorder,
		Columns: []GridColumnCfg{
			{ID: "c1", Title: "One", Sortable: true, Resizable: true, Width: gg.SomeF(120)},
			{ID: "c2", Title: "Two", Sortable: true, Resizable: true, Width: gg.SomeF(120)},
		},
		Rows: []GridRow{
			{ID: "r1", Cells: map[string]string{"c1": "a", "c2": "b"}},
			{ID: "r2", Cells: map[string]string{"c1": "c", "c2": "d"}},
			{ID: "r3", Cells: map[string]string{"c1": "e", "c2": "f"}},
		},
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{})
	t.Cleanup(w.Close)
	root := w.TestRender(func(win *gg.Window) gg.View {
		*gens++
		return New(win, cfg)
	})
	return w, root
}

// center returns the center of the shape with effective ID id.
func center(t *testing.T, root *gg.Layout, id string) (float32, float32) {
	t.Helper()
	ly, ok := root.FindByID(id)
	if !ok {
		t.Fatalf("no shape %q", id)
	}
	s := ly.Shape
	return s.X + s.Width/2, s.Y + s.Height/2
}

// move sends one mouse move and runs one frame. It returns the number
// of generations that frame ran.
func move(w *gg.Window, gens *int, x, y float32) int {
	*gens = 0
	w.EventFn(&gg.Event{Type: gg.EventMouseMove, MouseX: x, MouseY: y})
	w.FrameFn()
	return *gens
}

// A move inside a row, which only has a HoverStyle, skips the rebuild
// and keeps the row's hover fill.
func TestGridIdleMoveInsideRowSkips(t *testing.T) {
	gens := 0
	w, root := hoverGrid(t, &gens)
	x, y := center(t, root, "g1:row:r2")
	move(w, &gens, x, y)
	ly, _ := root.FindByID("g1:row:r2")
	if ly.Shape.Color != gg.RGB(220, 220, 250) {
		t.Fatalf("row hover fill = %v, want the hover color", ly.Shape.Color)
	}
	if n := move(w, &gens, x+3, y); n != 0 {
		t.Fatalf("move inside a row: %d generations, want 0", n)
	}
	ly, _ = root.FindByID("g1:row:r2")
	if ly.Shape.Color != gg.RGB(220, 220, 250) {
		t.Fatalf("row hover fill lost: %v", ly.Shape.Color)
	}
}

// hoverCols are hoverGrid's columns, as dataGridHoveredColID reads them.
var hoverCols = []GridColumnCfg{{ID: "c1"}, {ID: "c2"}}

// hoverStrip reports whether the zone with effective ID id paints the
// strip color hoverGrid sets.
func hoverStrip(t *testing.T, root *gg.Layout, id string) bool {
	t.Helper()
	ly, ok := root.FindByID(id)
	if !ok {
		t.Fatalf("no resize zone %q", id)
	}
	return ly.Shape.Color == gg.RGB(180, 180, 180)
}

// Hovering a header cell shows its controls; moving onto the resize
// handle keeps them; leaving the header hides them. The strip paints
// only for the handle under the pointer, not for a hovered cell (#1474).
func TestGridHeaderControlsFollowHover(t *testing.T) {
	gens := 0
	w, root := hoverGrid(t, &gens)
	hovered := func() string {
		t.Helper()
		col, _ := dataGridHoveredColID(w, "g1", hoverCols, "", "")
		return col
	}
	if got := hovered(); got != "" {
		t.Fatalf("hovered column %q before any hover", got)
	}
	x, y := center(t, root, "g1:header:c1")
	move(w, &gens, x, y)
	if got := hovered(); got != "c1" {
		t.Fatalf("hovering c1's cell: hovered column %q, want c1", got)
	}
	if hoverStrip(t, root, "g1:resize:c1") || hoverStrip(t, root, "g1:resize:c2") {
		t.Fatal("hovering a cell painted a strip")
	}

	// The handle's ID is absolute, so the hover target there is not
	// under the cell. The controls must stay shown anyway; two moves,
	// so a frame that hides them and one that shows them again would
	// both be caught.
	hx, hy := center(t, root, "g1:resize:c1")
	for i := range 2 {
		move(w, &gens, hx, hy)
		if got := hovered(); got != "c1" {
			t.Fatalf("move %d onto the resize handle: hovered column %q, want c1", i, got)
		}
		if !hoverStrip(t, root, "g1:resize:c1") {
			t.Fatalf("move %d onto the resize handle: no strip", i)
		}
	}

	rx, ry := center(t, root, "g1:row:r3")
	move(w, &gens, rx, ry)
	if got := hovered(); got != "" {
		t.Fatalf("leaving the header: hovered column %q, want none", got)
	}
	if hoverStrip(t, root, "g1:resize:c1") {
		t.Fatal("leaving the header left the strip")
	}
}

// The zone of c1's handle in c2's cell counts as c2's cell, as the
// padding it took the place of did: a pointer on it keeps c2's controls
// shown, whether it came from c2 or crossed the border from c1. c1's
// strip shows, since the pointer is on c1's handle, and only that one
// (#1474).
func TestGridLeadZoneHoverKeepsItsCell(t *testing.T) {
	for _, from := range []string{"c2", "c1"} {
		gens := 0
		w, root := hoverGrid(t, &gens)
		x, y := center(t, root, "g1:header:"+from)
		move(w, &gens, x, y)
		lx, ly := center(t, root, "g1:resize_lead:c1")
		for i := range 2 {
			move(w, &gens, lx, ly)
			if col, handle := dataGridHoveredColID(w, "g1", hoverCols, "", ""); col != "c2" || handle != "c1" {
				t.Fatalf("from %s, move %d onto c1's zone in c2: hovered column %q, handle %q; want c2 and c1",
					from, i, col, handle)
			}
		}
		if !hoverStrip(t, root, "g1:resize:c1") {
			t.Errorf("from %s: no strip for c1 with the pointer on its handle", from)
		}
		if hoverStrip(t, root, "g1:resize:c2") || hoverStrip(t, root, "g1:resize_lead:c1") {
			t.Errorf("from %s: a second strip", from)
		}
	}
}

// A move inside a header cell, once its controls show, skips the
// rebuild too: the grid has no position handler left.
func TestGridIdleMoveInsideHeaderSkips(t *testing.T) {
	gens := 0
	w, root := hoverGrid(t, &gens)
	x, y := center(t, root, "g1:header:c1")
	move(w, &gens, x, y)
	if n := move(w, &gens, x+1, y); n != 0 {
		t.Fatalf("move inside a header cell: %d generations, want 0", n)
	}
}

// A non-sortable header cell has no hover look, so it takes no hover:
// an app OnHover around the grid fires over it (#977). A row still
// takes the hover, so the same OnHover does not fire over a row.
func TestGridNonSortableHeaderPassesHover(t *testing.T) {
	outer := 0
	cfg := DataGridCfg{
		ID:              "g1",
		TextStyleHeader: gg.CurrentTheme().TextStyleDef,
		TextStyle:       gg.CurrentTheme().TextStyleDef,
		SizeBorder:      gg.NoBorder,
		Columns: []GridColumnCfg{
			{ID: "c1", Title: "One", Width: gg.SomeF(120)},
		},
		Rows: []GridRow{{ID: "r1", Cells: map[string]string{"c1": "a"}}},
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{})
	t.Cleanup(w.Close)
	root := w.TestRender(func(win *gg.Window) gg.View {
		return gg.Column(gg.ContainerCfg{
			Sizing: gg.FillFill, Padding: gg.NoPadding, SizeBorder: gg.NoBorder,
			OnHover: func(gg.EventCtx) { outer++ },
			Content: []gg.View{New(win, cfg)},
		})
	})
	gens := 0
	x, y := center(t, root, "g1:header:c1")
	move(w, &gens, x, y)
	if outer == 0 {
		t.Fatal("app OnHover did not fire over a non-sortable header")
	}
	outer = 0
	rx, ry := center(t, root, "g1:row:r1")
	move(w, &gens, rx, ry)
	if outer != 0 {
		t.Fatal("app OnHover fired over a row, which takes the hover")
	}
}
