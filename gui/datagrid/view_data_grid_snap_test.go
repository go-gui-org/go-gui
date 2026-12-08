package datagrid

import (
	"math"
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// The grid computes its columns and spacing from dataGridLineWidth, and layout
// draws a marked line with its own rule in gui. The two must agree, or cells
// do not meet their borders (#1436).
func TestDataGridLineWidthMatchesLayout(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{Width: 100, Height: 100})
	for _, s := range []float32{0, 1, 1.25, 1.3, 1.5, 1.75, 2, 2.6, 3} {
		for _, v := range []float32{0.25, 0.5, 1, 1.5, 2, 3} {
			w.BackingScale = s
			want := gg.Rectangle(gg.RectangleCfg{Width: v, Sizing: gg.FixedFill,
				SnapAsRule: gg.SnapRuleBoth}).GenerateLayout(w).Shape.Width
			if got := dataGridLineWidth(v, s); got != want {
				t.Errorf("width %v scale %v: grid %v, layout %v", v, s, got, want)
			}
		}
	}
}

// No line and broken values pass through, and an unset border stays unset.
func TestDataGridSnapBorderEdgeCases(t *testing.T) {
	nan, inf := float32(math.NaN()), float32(math.Inf(1))
	for _, c := range []struct{ v, s, want float32 }{
		{0, 1.25, 0},
		{-1, 1.25, -1},
		{1, 0, 1},
		{1, -2, 1},
		{1, nan, 1},
		{1, inf, 1},
	} {
		if got := dataGridLineWidth(c.v, c.s); got != c.want {
			t.Errorf("dataGridLineWidth(%v, %v) = %v, want %v", c.v, c.s, got, c.want)
		}
	}
	var cfg DataGridCfg
	dataGridSnapBorder(&cfg, 1.25)
	if cfg.SizeBorder.IsSet() {
		t.Error("an unset border became set")
	}
	cfg.SizeBorder = gg.BorderPx(1)
	dataGridSnapBorder(&cfg, 1.25)
	// A second pass must not move the width.
	dataGridSnapBorder(&cfg, 1.25)
	if got := cfg.SizeBorder.Or(0); got != 0.8 {
		t.Errorf("border %v, want 0.8", got)
	}
}

// The scroll range counts the snapped pin edge, so the last column ends at the
// viewport's edge when scrolled to the end (#1436).
func TestDataGridPinsEdgeSnappedScrollRange(t *testing.T) {
	w := pinWindow(t, 520, map[int]GridColumnPin{0: GridColumnPinLeft},
		func(c *DataGridCfg) { c.SizeBorder = gg.NoBorder })
	w.BackingScale = 1.25
	w.TestRender(nil)
	l := pinScroll(w, -100000)
	body, ok := l.FindByID(pinScrollID)
	if !ok {
		t.Fatal("scroll body not found")
	}
	right := body.Shape.X + body.Shape.Width - body.Shape.Padding.Right
	last := pinFind(t, l, "g:cell:0:c9")
	if end := last.X + last.Width; !near(end, right, 0.05) {
		t.Fatalf("last column ends at %.2f, viewport at %.2f", end, right)
	}
}
