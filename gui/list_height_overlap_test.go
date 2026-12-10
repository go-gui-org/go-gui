package gui

import (
	"math"
	"testing"
)

// Tests for ListHeights.Overlap (#1450): rows that overlap by a shared
// line draw past their step, and the index scroll APIs count that part.

// Row 10 of a list stepping 19 with an overlap of 1 spans 190 to 210.
// Aligned to the bottom of a view of 100, its bottom line is the last
// pixel of the view; aligned to the top, its top is the first.
func TestListHeightsOverlapAlignsRowEdges(t *testing.T) {
	w := &Window{}
	m := sparseTestModel(t, w, ListHeights{Count: 100, RowHeight: 19, Overlap: 1})
	for _, c := range []struct {
		name string
		req  virtualScrollReq
		cur  float32
		want float32
	}{
		{"at bottom", virtualScrollReq{index: 10, frac: 1}, 0, -110},
		{"at top", virtualScrollReq{index: 10, frac: 0}, 0, -190},
		{"into view from above", virtualScrollReq{index: 10, mode: virtualScrollIntoView}, 0, -110},
		{"into view from below", virtualScrollReq{index: 10, mode: virtualScrollIntoView}, -500, -190},
	} {
		got, ok := virtualScrollTarget(c.req, m, 100, -10000, c.cur)
		if !ok || got != c.want {
			t.Errorf("%s: target = %v, %v; want %v, true", c.name, got, ok, c.want)
		}
	}
}

// A row whose whole drawn part is in view does not move.
func TestListHeightsOverlapVisibleRowStays(t *testing.T) {
	w := &Window{}
	m := sparseTestModel(t, w, ListHeights{Count: 100, RowHeight: 19, Overlap: 1})
	if got, ok := virtualScrollTarget(virtualScrollReq{index: 10,
		mode: virtualScrollIntoView}, m, 100, -10000, -110); ok {
		t.Errorf("visible row scrolled to %v", got)
	}
}

// A thick line on a short row overlaps by a whole step or more: a row of
// 10 with a line of 5 steps 5 and overlaps 5. Its bottom line still
// counts.
func TestListHeightsOverlapOfAWholeStep(t *testing.T) {
	w := &Window{}
	m := sparseTestModel(t, w, ListHeights{Count: 100, RowHeight: 5, Overlap: 5})
	// Row 10 spans 50 to 60; at the bottom of a view of 20 it starts at 40.
	if got, ok := virtualScrollTarget(virtualScrollReq{index: 10, frac: 1},
		m, 20, -10000, 0); !ok || got != -40 {
		t.Errorf("target = %v, %v; want -40, true", got, ok)
	}
}

// An overlap below 0 or not finite counts as 0, and a list that
// registers again without it, or through the internal helper, loses it.
func TestListHeightsOverlapIgnoredAndReset(t *testing.T) {
	for _, bad := range []float32{-1, float32(math.Inf(1)), float32(math.NaN())} {
		w := &Window{}
		m := sparseTestModel(t, w, ListHeights{Count: 100, RowHeight: 19, Overlap: bad})
		if m.overlap != 0 {
			t.Errorf("Overlap %v: model overlap = %v, want 0", bad, m.overlap)
		}
	}
	w := &Window{}
	m := sparseTestModel(t, w, ListHeights{Count: 100, RowHeight: 19, Overlap: 1})
	RegisterListHeights(w, "list", ListHeights{Count: 100, RowHeight: 19})
	if m.overlap != 0 {
		t.Errorf("after a register without Overlap, overlap = %v, want 0", m.overlap)
	}
	RegisterListHeights(w, "list", ListHeights{Count: 100, RowHeight: 19, Overlap: 1})
	listHeightRegisterUniform(w, "list", 100, 19, 0, 0)
	if m.overlap != 0 {
		t.Errorf("after the internal register, overlap = %v, want 0", m.overlap)
	}
}
