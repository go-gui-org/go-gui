package datagrid

import (
	"fmt"
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// The header controls fit in what the cell's sides leave, and each side
// takes its border too: a zone side takes the zone, a side without one
// its padding plus the border. With a 2 px border and no padding, the
// 25 px reorder control needs 37 px between two zones and 33 px beside
// one; a narrower cell drops it rather than push a zone out of the cell
// (#1474).
func TestResizeZonesLeaveRoomForControls(t *testing.T) {
	reorderW := dataGridHeaderControlsWidth(true, false)
	cases := []struct {
		name  string
		col   string
		fits  float32
		lead  bool
		trail bool
	}{
		{"first column", "a", reorderW + 2 + dataGridResizeZone + 2, false, true},
		{"between two zones", "b", reorderW + 2*(dataGridResizeZone+2), true, true},
		{"last column", "c", reorderW + 2 + dataGridResizeZone + 2, true, false},
	}
	for _, tc := range cases {
		for _, width := range []float32{tc.fits - 1, tc.fits} {
			t.Run(fmt.Sprintf("%s %v px", tc.name, width), func(t *testing.T) {
				budgetCase(t, tc.col, width, tc.trail, width >= tc.fits)
			})
		}
	}
}

func budgetCase(t *testing.T, colID string, width float32, trail, wantReorder bool) {
	cols := []GridColumnCfg{
		{ID: "a", Title: "A", Resizable: true, Reorderable: true, Width: gg.SomeF(100), MinWidth: gg.SomeF(1)},
		{ID: "b", Title: "B", Resizable: true, Reorderable: true, Width: gg.SomeF(100), MinWidth: gg.SomeF(1)},
		{ID: "c", Title: "C", Reorderable: true, Width: gg.SomeF(100), MinWidth: gg.SomeF(1)},
	}
	for i := range cols {
		if cols[i].ID == colID {
			cols[i].Width = gg.SomeF(width)
		}
	}
	cfg := DataGridCfg{
		ID:                  "g",
		PaddingHeader:       gg.NewPadding(2, 0, 2, 0),
		SizeBorder:          gg.BorderPx(2),
		OnColumnOrderChange: func([]string, gg.EventCtx) {},
		Columns:             cols,
		Rows:                []GridRow{{ID: "1", Cells: map[string]string{"a": "1"}}},
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 500, Height: 300})
	w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	w.SetFocus(dataGridHeaderCellID("g", colID))
	root := w.TestRender(nil)

	cellLy, ok := root.FindByID(dataGridHeaderCellID("g", colID))
	if !ok {
		t.Fatalf("no header cell %q", colID)
	}
	cell := cellLy.Shape
	if cell.Width != width {
		t.Fatalf("cell is %v px, want %v", cell.Width, width)
	}
	reorder := zoneShape(root, gg.ScopeID("g", dataGridReorderRightScope, colID))
	if got := reorder != nil; got != wantReorder {
		t.Fatalf("reorder shown %v, want %v", got, wantReorder)
	}
	end := cell.X + cell.Width
	if reorder != nil && reorder.X+reorder.Width > end {
		t.Errorf("reorder ends at %v, past the cell's end %v", reorder.X+reorder.Width, end)
	}
	if !trail {
		return
	}
	zone := zoneShape(root, gg.ScopeID("g", dataGridResizeScope, colID))
	if zone == nil {
		t.Fatal("no trailing resize zone")
	}
	if zone.X+zone.Width != end || zone.Width != dataGridResizeZone+2 {
		t.Errorf("trailing zone %v..%v, want %v..%v",
			zone.X, zone.X+zone.Width, end-dataGridResizeZone-2, end)
	}
}
