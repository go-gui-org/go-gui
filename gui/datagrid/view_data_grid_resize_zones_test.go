package datagrid

import (
	"fmt"
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// zoneShape is the arranged shape with effective ID id, or nil.
func zoneShape(root *gg.Layout, id string) *gg.Shape {
	ly, ok := root.FindByID(id)
	if !ok {
		return nil
	}
	return ly.Shape
}

// zoneLabel is the label row of a header cell: its only clipped child.
func zoneLabel(t *testing.T, cell *gg.Layout) *gg.Shape {
	t.Helper()
	for i := range cell.Children {
		if s := cell.Children[i].Shape; s.Clip {
			return s
		}
	}
	t.Fatalf("header cell %q has no label row", cell.Shape.ID)
	return nil
}

// A column's resize handle sits on its end border: one zone at the end of
// its cell and one at the start of the next. Each zone covers its cell's
// border, so the divider is part of the handle and the zones meet on it.
// A zone takes the place of the padding on its side, so the label stays
// where the padding puts it, and gives up label room only where the
// padding is narrower than the zone (#1474).
func TestResizeZonesStraddleTheBorder(t *testing.T) {
	pads := []gg.Padding{
		gg.NewPadding(2, 5, 2, 5),
		gg.NewPadding(2, 0, 2, 0),
		gg.NewPadding(2, 2, 2, 2),
		gg.NewPadding(2, 12, 2, 12),
		gg.NewPadding(2, 8, 2, 1),
	}
	for _, pad := range pads {
		for _, border := range []float32{0, 1, 2} {
			name := fmt.Sprintf("pad %v/%v border %v", pad.Left, pad.Right, border)
			t.Run(name, func(t *testing.T) {
				zoneCase(t, pad, border)
			})
		}
	}
}

func zoneCase(t *testing.T, pad gg.Padding, border float32) {
	cfg := DataGridCfg{
		ID:            "g",
		PaddingHeader: pad,
		SizeBorder:    gg.BorderPx(border),
		Columns: []GridColumnCfg{
			{ID: "a", Title: "A", Resizable: true, Width: gg.SomeF(120)},
			{ID: "b", Title: "B", Resizable: true, Width: gg.SomeF(120)},
			{ID: "c", Title: "C", Width: gg.SomeF(120)},
			{ID: "d", Title: "D", Resizable: true, Width: gg.SomeF(120)},
		},
		Rows: []GridRow{{ID: "1", Cells: map[string]string{"a": "1"}}},
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})
	root := w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	const z = dataGridResizeZone

	trail := func(col string) *gg.Shape { return zoneShape(root, gg.ScopeID("g", dataGridResizeScope, col)) }
	lead := func(col string) *gg.Shape { return zoneShape(root, gg.ScopeID("g", dataGridResizeLeadScope, col)) }
	cell := func(col string) *gg.Layout {
		ly, ok := root.FindByID(dataGridHeaderCellID("g", col))
		if !ok {
			t.Fatalf("no header cell %q", col)
		}
		return ly
	}

	// Which zones exist: a column's end zone when it is resizable, and
	// a zone in the next cell when that column is.
	for _, tc := range []struct {
		col         string
		trail, lead bool // lead: the zone in the next cell, for col
	}{
		{"a", true, true},
		{"b", true, true},
		{"c", false, false},
		{"d", true, false},
	} {
		if got := trail(tc.col) != nil; got != tc.trail {
			t.Errorf("%s: end zone %v, want %v", tc.col, got, tc.trail)
		}
		if got := lead(tc.col) != nil; got != tc.lead {
			t.Errorf("%s: zone in the next cell %v, want %v", tc.col, got, tc.lead)
		}
	}

	for _, pair := range [][2]string{{"a", "b"}, {"b", "c"}} {
		left, right := cell(pair[0]).Shape, cell(pair[1]).Shape
		end, start := trail(pair[0]), lead(pair[0])
		if end.Width != border+z || start.Width != border+z {
			t.Errorf("%s: zones %v and %v wide, want %v", pair[0], end.Width, start.Width, border+z)
		}
		if got, want := end.X+end.Width, left.X+left.Width; got != want {
			t.Errorf("%s: end zone ends at %v, want %v (the cell's outer edge)", pair[0], got, want)
		}
		if got, want := start.X, right.X; got != want {
			t.Errorf("%s: zone in %s starts at %v, want %v (the cell's outer edge)", pair[0], pair[1], got, want)
		}
		// The cells share the divider, right.X up to right.X+border, and
		// both zones cover it: there is no gap a pointer could fall in.
		if end.X+end.Width < right.X+border || start.X > right.X {
			t.Errorf("%s: zones %v..%v and %v..%v leave the divider %v..%v uncovered", pair[0],
				end.X, end.X+end.Width, start.X, start.X+start.Width, right.X, right.X+border)
		}
	}

	// The label keeps its padding: on a side with a zone it starts
	// after the wider of zone and padding, on a side without one after
	// the padding.
	for _, tc := range []struct {
		col         string
		start, stop bool // a zone at the cell's start, at its end
	}{
		{"a", false, true},
		{"b", true, true},
		{"c", true, false},
		{"d", false, true},
	} {
		c := cell(tc.col)
		label := zoneLabel(t, c)
		left, right := pad.Left, pad.Right
		if tc.start {
			left = max(left, z)
		}
		if tc.stop {
			right = max(right, z)
		}
		if got, want := label.X, c.Shape.X+border+left; got != want {
			t.Errorf("%s: label starts at %v, want %v", tc.col, got, want)
		}
		if got, want := label.X+label.Width, c.Shape.X+c.Shape.Width-border-right; got != want {
			t.Errorf("%s: label ends at %v, want %v", tc.col, got, want)
		}
	}
}

// In a column too narrow for whole zones the zones share its room, and
// the padding on a side without a zone gives way to them, so every zone
// stays inside the cell's clip and can still be grabbed. The clip is the
// cell's content box, as gui computes it from padding and border.
func TestResizeZonesInANarrowColumn(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cols  []GridColumnCfg
		cell  string
		zones []string
	}{
		{"6 px between two resizable columns",
			[]GridColumnCfg{
				{ID: "a", Title: "A", Resizable: true, Width: gg.SomeF(80)},
				{ID: "b", Title: "B", Resizable: true, Width: gg.SomeF(6), MinWidth: gg.SomeF(1)},
				{ID: "c", Title: "C", Resizable: true, Width: gg.SomeF(80)},
			}, "b",
			[]string{gg.ScopeID("g", dataGridResizeLeadScope, "a"), gg.ScopeID("g", dataGridResizeScope, "b")}},
		{"8 px first column, padding kept on its start",
			[]GridColumnCfg{
				{ID: "a", Title: "A", Resizable: true, Width: gg.SomeF(8), MinWidth: gg.SomeF(1)},
				{ID: "b", Title: "B", Width: gg.SomeF(80)},
			}, "a",
			[]string{gg.ScopeID("g", dataGridResizeScope, "a")}},
	} {
		cfg := DataGridCfg{
			ID:            "g",
			SizeBorder:    gg.BorderPx(1),
			PaddingHeader: gg.NewPadding(2, 5, 2, 5),
			Columns:       tc.cols,
			Rows:          []GridRow{{ID: "1", Cells: map[string]string{"a": "1"}}},
		}
		w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 500, Height: 300})
		root := w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
		cellLy, ok := root.FindByID(dataGridHeaderCellID("g", tc.cell))
		if !ok {
			t.Fatalf("%s: no header cell %q", tc.name, tc.cell)
		}
		c := cellLy.Shape
		clipL := c.X + c.Padding.Left + c.SizeBorder
		clipR := c.X + c.Width - c.Padding.Right - c.SizeBorder
		for _, id := range tc.zones {
			s := zoneShape(root, id)
			if s == nil {
				t.Fatalf("%s: no zone %q", tc.name, id)
			}
			if s.Width < 1 {
				t.Errorf("%s: %s is %v wide, want at least 1", tc.name, id, s.Width)
			}
			if s.X < clipL || s.X+s.Width > clipR {
				t.Errorf("%s: %s spans %v..%v, outside the cell's clip %v..%v",
					tc.name, id, s.X, s.X+s.Width, clipL, clipR)
			}
		}
	}
}

// The zones stop at a pin edge: the first column of a pinned part does
// not resize the column on the other side of the edge.
func TestResizeZonesStopAtThePinEdge(t *testing.T) {
	cfg := DataGridCfg{
		ID: "g",
		Columns: []GridColumnCfg{
			{ID: "a", Title: "A", Resizable: true, Width: gg.SomeF(100), Pin: GridColumnPinLeft},
			{ID: "b", Title: "B", Resizable: true, Width: gg.SomeF(100)},
			{ID: "c", Title: "C", Resizable: true, Width: gg.SomeF(100)},
			{ID: "d", Title: "D", Resizable: true, Width: gg.SomeF(100), Pin: GridColumnPinRight},
		},
		Rows: []GridRow{{ID: "1", Cells: map[string]string{"a": "1"}}},
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 700, Height: 300})
	root := w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	for col, want := range map[string]bool{"a": false, "b": true, "c": false, "d": false} {
		if got := zoneShape(root, gg.ScopeID("g", dataGridResizeLeadScope, col)) != nil; got != want {
			t.Errorf("%s: zone in the next cell %v, want %v", col, got, want)
		}
	}
	for _, col := range []string{"a", "b", "c", "d"} {
		if zoneShape(root, gg.ScopeID("g", dataGridResizeScope, col)) == nil {
			t.Errorf("%s: no end zone", col)
		}
	}
}

// A drag on the zone in the next cell resizes the column before it, as
// the zone at that column's end does.
func TestResizeFromTheNextCell(t *testing.T) {
	cfg := DataGridCfg{
		ID: "g",
		Columns: []GridColumnCfg{
			{ID: "a", Title: "A", Resizable: true, Width: gg.SomeF(120)},
			{ID: "b", Title: "B", Resizable: true, Width: gg.SomeF(120)},
		},
		Rows: []GridRow{{ID: "1", Cells: map[string]string{"a": "1"}}},
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
	root := w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	s := zoneShape(root, gg.ScopeID("g", dataGridResizeLeadScope, "a"))
	if s == nil {
		t.Fatal("no zone for a in b's cell")
	}
	x, y := s.X+s.Width/2, s.Y+s.Height/2
	width := func(col int) float32 {
		return dataGridColumnWidthFor(cfg.Columns[col], dataGridColumnWidths("g", cfg.Columns, w))
	}
	a0, b0 := width(0), width(1)
	w.FrameFn()
	w.EventFn(&gg.Event{Type: gg.EventMouseDown, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y})
	w.EventFn(&gg.Event{Type: gg.EventMouseMove, MouseX: x + 30, MouseY: y})
	w.EventFn(&gg.Event{Type: gg.EventMouseUp, MouseButton: gg.MouseLeft, MouseX: x + 30, MouseY: y})
	w.TestRender(nil)
	if got := width(0); got != a0+30 {
		t.Errorf("a is %v wide after the drag, want %v", got, a0+30)
	}
	if got := width(1); got != b0 {
		t.Errorf("b is %v wide after the drag, want %v (unchanged)", got, b0)
	}
}

// An app's ColorsResize shows as one square strip against the border:
// only the zone in the column's own cell paints. It paints while the
// pointer is on either zone of the column's handle, also when the
// pointer comes straight onto a zone with no column hovered or focused
// before. Two painted zones read as two strips with the border line
// between (#1474).
func TestResizeStripIsOneStrip(t *testing.T) {
	base := gg.RGB(150, 150, 150)
	cols := []GridColumnCfg{
		{ID: "a", Title: "A", Resizable: true, Width: gg.SomeF(120)},
		{ID: "b", Title: "B", Resizable: true, Width: gg.SomeF(120)},
	}
	for _, tc := range []struct {
		zone         string // the zone the pointer lands on
		cell, handle string // the hovered column and the handle's
	}{
		{gg.ScopeID("g", dataGridResizeLeadScope, "a"), "b", "a"},
		{gg.ScopeID("g", dataGridResizeScope, "a"), "a", "a"},
	} {
		cfg := DataGridCfg{
			ID:           "g",
			ColorsResize: gg.ColorSet{Base: base, Click: gg.RGB(60, 120, 240)},
			Columns:      cols,
			Rows:         []GridRow{{ID: "1", Cells: map[string]string{"a": "1"}}},
		}
		w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
		root := w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
		z := zoneShape(root, tc.zone)
		if z == nil {
			t.Fatalf("no zone %q", tc.zone)
		}
		w.EventFn(&gg.Event{Type: gg.EventMouseMove, MouseX: z.X + z.Width/2, MouseY: z.Y + z.Height/2})
		root = w.TestRender(nil)
		if cell, handle := dataGridHoveredColID(w, "g", cols, "", ""); cell != tc.cell || handle != tc.handle {
			t.Errorf("%s: hovered column %q, handle %q; want %q and %q", tc.zone, cell, handle, tc.cell, tc.handle)
		}
		end := zoneShape(root, gg.ScopeID("g", dataGridResizeScope, "a"))
		lead := zoneShape(root, gg.ScopeID("g", dataGridResizeLeadScope, "a"))
		if end.Color != base {
			t.Errorf("%s: a's zone in its own cell = %v, want the strip color %v", tc.zone, end.Color, base)
		}
		if lead.Color != gg.ColorTransparent {
			t.Errorf("%s: a's zone in b's cell = %v, want transparent", tc.zone, lead.Color)
		}
		if end.Radius != 0 {
			t.Errorf("%s: strip radius %v, want square", tc.zone, end.Radius)
		}
	}
}

// A focused column paints no strip: after a click on Team's header,
// which sorts and focuses it, the pointer in the ID cell shows no strip,
// and on ID's handle only ID's. A strip for the focused column used to
// stay beside the one under the pointer (#1474).
func TestResizeStripNotForFocus(t *testing.T) {
	base := gg.RGB(150, 150, 150)
	cfg := DataGridCfg{
		ID:           "g",
		ColorsResize: gg.ColorSet{Base: base, Click: gg.RGB(60, 120, 240)},
		Columns: []GridColumnCfg{
			{ID: "team", Title: "Team", Resizable: true, Sortable: true, Width: gg.SomeF(150)},
			{ID: "id", Title: "ID", Resizable: true, Sortable: true, Width: gg.SomeF(150)},
		},
		Rows: []GridRow{{ID: "1", Cells: map[string]string{"team": "x"}}},
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
	root := w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	at := func(id string) (float32, float32) {
		t.Helper()
		s := zoneShape(root, id)
		if s == nil {
			t.Fatalf("no shape %q", id)
		}
		return s.X + s.Width/2, s.Y + s.Height/2
	}
	strip := func(col string) bool {
		return zoneShape(root, gg.ScopeID("g", dataGridResizeScope, col)).Color == base
	}
	x, y := at(dataGridHeaderCellID("g", "team"))
	w.EventFn(&gg.Event{Type: gg.EventMouseMove, MouseX: x, MouseY: y})
	w.EventFn(&gg.Event{Type: gg.EventMouseDown, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y})
	w.EventFn(&gg.Event{Type: gg.EventMouseUp, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y})
	root = w.TestRender(nil)
	if !w.IsFocus(dataGridHeaderCellID("g", "team")) {
		t.Fatal("the click did not focus Team's header; the test needs it focused")
	}

	x, y = at(dataGridHeaderCellID("g", "id"))
	w.EventFn(&gg.Event{Type: gg.EventMouseMove, MouseX: x, MouseY: y})
	root = w.TestRender(nil)
	if strip("team") || strip("id") {
		t.Errorf("pointer in the ID cell: strips team %v, id %v; want none", strip("team"), strip("id"))
	}

	x, y = at(gg.ScopeID("g", dataGridResizeScope, "id"))
	w.EventFn(&gg.Event{Type: gg.EventMouseMove, MouseX: x, MouseY: y})
	root = w.TestRender(nil)
	if strip("team") || !strip("id") {
		t.Errorf("pointer on ID's handle: strips team %v, id %v; want only id", strip("team"), strip("id"))
	}
}

// The divider between two header cells is part of the handle: a pointer
// on it is on the handle of the column before it, a drag there resizes
// that column, and the press does not sort (#1474).
func TestResizeOnTheDivider(t *testing.T) {
	for _, border := range []float32{1, 2} {
		sorted := 0
		cfg := DataGridCfg{
			ID:         "g",
			SizeBorder: gg.BorderPx(border),
			Columns: []GridColumnCfg{
				{ID: "a", Title: "A", Resizable: true, Sortable: true, Width: gg.SomeF(120)},
				{ID: "b", Title: "B", Resizable: true, Sortable: true, Width: gg.SomeF(120)},
			},
			Rows:          []GridRow{{ID: "1", Cells: map[string]string{"a": "1"}}},
			OnQueryChange: func(GridQueryState, gg.EventCtx) { sorted++ },
		}
		w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
		root := w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
		bLy, ok := root.FindByID(dataGridHeaderCellID("g", "b"))
		if !ok {
			t.Fatal("no header cell b")
		}
		b := bLy.Shape
		// The middle of the divider, which the two cells share.
		x, y := b.X+border/2, b.Y+b.Height/2
		w.EventFn(&gg.Event{Type: gg.EventMouseMove, MouseX: x, MouseY: y})
		w.TestRender(nil)
		if _, handle := dataGridHoveredColID(w, "g", cfg.Columns, "", ""); handle != "a" {
			t.Errorf("border %v: pointer on the divider is on handle %q, want a", border, handle)
		}
		width := func() float32 {
			return dataGridColumnWidthFor(cfg.Columns[0], dataGridColumnWidths("g", cfg.Columns, w))
		}
		a0 := width()
		w.FrameFn()
		w.EventFn(&gg.Event{Type: gg.EventMouseDown, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y})
		w.EventFn(&gg.Event{Type: gg.EventMouseMove, MouseX: x + 20, MouseY: y})
		w.EventFn(&gg.Event{Type: gg.EventMouseUp, MouseButton: gg.MouseLeft, MouseX: x + 20, MouseY: y})
		w.TestRender(nil)
		if got := width(); got != a0+20 {
			t.Errorf("border %v: a is %v wide after a drag on the divider, want %v", border, got, a0+20)
		}
		if sorted != 0 {
			t.Errorf("border %v: the press on the divider sorted %d times", border, sorted)
		}
	}
}

// A drag that begins outside the handle does not resize, so the handle
// it crosses shows neither the resize cursor nor a strip, on either of
// its zones (#1474).
func TestResizeNotFromADragBegunElsewhere(t *testing.T) {
	base := gg.RGB(150, 150, 150)
	cfg := DataGridCfg{
		ID:           "g",
		ColorsResize: gg.ColorSet{Base: base, Click: gg.RGB(60, 120, 240)},
		Columns: []GridColumnCfg{
			{ID: "a", Title: "A", Resizable: true, Width: gg.SomeF(120)},
			{ID: "b", Title: "B", Resizable: true, Width: gg.SomeF(120)},
		},
		Rows: []GridRow{{ID: "1", Cells: map[string]string{"a": "1"}}},
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
	root := w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	at := func(id string) (float32, float32) {
		t.Helper()
		s := zoneShape(root, id)
		if s == nil {
			t.Fatalf("no shape %q", id)
		}
		return s.X + s.Width/2, s.Y + s.Height/2
	}
	width := func() float32 {
		return dataGridColumnWidthFor(cfg.Columns[0], dataGridColumnWidths("g", cfg.Columns, w))
	}
	a0 := width()

	x, y := at(dataGridHeaderCellID("g", "a"))
	w.EventFn(&gg.Event{Type: gg.EventMouseMove, MouseX: x, MouseY: y})
	w.FrameFn()
	w.EventFn(&gg.Event{Type: gg.EventMouseDown, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y})
	root = w.TestRender(nil)
	for _, zone := range []string{
		gg.ScopeID("g", dataGridResizeScope, "a"),
		gg.ScopeID("g", dataGridResizeLeadScope, "a"),
	} {
		zx, zy := at(zone)
		w.EventFn(&gg.Event{Type: gg.EventMouseMove, MouseX: zx, MouseY: zy, MouseButton: gg.MouseLeft})
		root = w.TestRender(nil)
		if c := w.MouseCursorState(); c == gg.CursorResizeEW {
			t.Errorf("held press from the cell, pointer on %s: resize cursor", zone)
		}
		for _, id := range []string{gg.ScopeID("g", dataGridResizeScope, "a"), gg.ScopeID("g", dataGridResizeLeadScope, "a")} {
			if c := zoneShape(root, id).Color; c != gg.ColorTransparent {
				t.Errorf("held press from the cell, pointer on %s: %s paints %v", zone, id, c)
			}
		}
		x, y = zx, zy
	}
	w.EventFn(&gg.Event{Type: gg.EventMouseMove, MouseX: x + 20, MouseY: y, MouseButton: gg.MouseLeft})
	w.EventFn(&gg.Event{Type: gg.EventMouseUp, MouseButton: gg.MouseLeft, MouseX: x + 20, MouseY: y})
	w.TestRender(nil)
	if got := width(); got != a0 {
		t.Errorf("a is %v wide after a drag begun in its cell, want %v", got, a0)
	}
}
