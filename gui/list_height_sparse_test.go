package gui

import (
	"math"
	"testing"
)

// Tests for #1404: the sparse list height model, which is a uniform
// model with a few taller rows.

func sparseTestModel(t *testing.T, w *Window, h ListHeights) *listHeightModel {
	t.Helper()
	RegisterListHeights(w, "list", h)
	m, ok := listHeightLookup(w, "list")
	if !ok {
		t.Fatal("no model registered")
	}
	return m
}

func TestRegisterListHeightsSparseMatchesRows(t *testing.T) {
	w := &Window{}
	m := sparseTestModel(t, w, ListHeights{
		Count: 10, RowHeight: 20, StaticTop: 5,
		TallAt: []int{0, 3, 4, 9}, TallExtra: []float32{7, 100, 30, 50},
	})
	extra := map[int]float32{0: 7, 3: 100, 4: 30, 9: 50}
	y := float32(5)
	for i := range 10 {
		h := 20 + extra[i]
		if got := m.Prefix(i); got != y {
			t.Errorf("Prefix(%d) = %v, want %v", i, got, y)
		}
		if got := m.Height(i); got != h {
			t.Errorf("Height(%d) = %v, want %v", i, got, h)
		}
		for _, at := range []float32{y, y + h/2, y + h - 0.5} {
			if got := m.IndexAt(at); got != i {
				t.Errorf("IndexAt(%v) = %d, want %d", at, got, i)
			}
		}
		y += h
	}
	if got := m.Total(); got != y {
		t.Errorf("Total = %v, want %v", got, y)
	}
	if got := m.IndexAt(y + 1000); got != 9 {
		t.Errorf("IndexAt past the end = %d, want 9", got)
	}
}

// Bad exceptions are dropped, so Prefix stays monotonic.
func TestRegisterListHeightsDropsBadEntries(t *testing.T) {
	w := &Window{}
	m := sparseTestModel(t, w, ListHeights{
		Count: 5, RowHeight: 10,
		TallAt:    []int{-1, 2, 2, 1, 3, 9, 4},
		TallExtra: []float32{5, 5, 5, 5, -4, 5},
	})
	if got := m.Total(); got != 55 {
		t.Errorf("Total = %v, want 55 (only row 2 is taller)", got)
	}
}

func TestRegisterListHeightsReplacesAndClears(t *testing.T) {
	w := &Window{}
	tall := ListHeights{Count: 5, RowHeight: 10,
		TallAt: []int{1}, TallExtra: []float32{40}}
	sparseTestModel(t, w, tall)
	m := sparseTestModel(t, w, ListHeights{Count: 5, RowHeight: 10})
	if got := m.Total(); got != 50 {
		t.Errorf("Total after dropping exceptions = %v, want 50", got)
	}
	// An internal uniform registration must drop them too.
	sparseTestModel(t, w, tall)
	listHeightRegisterUniform(w, "list", 5, 10, 0, 0)
	if got := m.Total(); got != 50 {
		t.Errorf("Total after uniform re-register = %v, want 50", got)
	}
	// An emptied list must not leave the old model behind.
	RegisterListHeights(w, "list", ListHeights{RowHeight: 10})
	if _, ok := listHeightLookup(w, "list"); ok {
		t.Error("model still registered for an empty list")
	}
}

func TestRegisterListHeightsSteadyAllocs(t *testing.T) {
	w := &Window{}
	h := ListHeights{Count: 100000, RowHeight: 20,
		TallAt: []int{1, 50, 900}, TallExtra: []float32{10, 20, 30}}
	RegisterListHeights(w, "list", h)
	if n := testing.AllocsPerRun(100, func() {
		RegisterListHeights(w, "list", h)
	}); n != 0 {
		t.Errorf("re-register allocates %v per run, want 0", n)
	}
}

// A nil window and an empty ID are no-ops, not panics.
func TestRegisterListHeightsNoTarget(t *testing.T) {
	RegisterListHeights(nil, "list", ListHeights{Count: 5, RowHeight: 10})
	w := &Window{}
	RegisterListHeights(w, "", ListHeights{Count: 5, RowHeight: 10})
	RegisterListHeights(w, "list", ListHeights{})
	if _, ok := listHeightLookup(w, "list"); ok {
		t.Error("an empty registration created a model")
	}
}

// A row height that cannot be used must not leave the old rows behind.
func TestRegisterListHeightsBadRowHeightRemovesModel(t *testing.T) {
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	for _, rowH := range []float32{0, -4, nan, inf} {
		w := &Window{}
		sparseTestModel(t, w, ListHeights{Count: 5, RowHeight: 10})
		RegisterListHeights(w, "list", ListHeights{Count: 9, RowHeight: rowH,
			TallAt: []int{1}, TallExtra: []float32{40}})
		if _, ok := listHeightLookup(w, "list"); ok {
			t.Errorf("RowHeight %v: old model still registered", rowH)
		}
	}
}

// An empty registration over a variable list must drop the whole model,
// and the list must be able to build it again.
func TestRegisterListHeightsEmptyOverVariableModel(t *testing.T) {
	w := &Window{}
	spec := listHeightSpec{n: 5, estimate: 10, width: 100}
	listHeightEnsureVariable(w, "list", spec)
	RegisterListHeights(w, "list", ListHeights{RowHeight: 10})
	if got := listHeightEnsureVariable(w, "list", spec).Total(); got != 50 {
		t.Errorf("Total = %v, want 50", got)
	}
}

func TestRegisterListHeightsBadFloats(t *testing.T) {
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	for _, top := range []float32{nan, inf, -30} {
		w := &Window{}
		m := sparseTestModel(t, w, ListHeights{
			Count: 5, RowHeight: 10, StaticTop: top,
			TallAt:    []int{0, 1, 2, 3, 4},
			TallExtra: []float32{nan, inf, math.MaxFloat32, math.MaxFloat32, 5},
		})
		// Row 2 keeps its huge height. Row 3 would overflow the sum.
		if got := m.Prefix(0); got != 0 {
			t.Errorf("StaticTop %v: Prefix(0) = %v, want 0", top, got)
		}
		for i := range 5 {
			if h := m.Height(i); !f32IsFinite(h) || !f32IsFinite(m.Prefix(i+1)) {
				t.Errorf("row %d: height %v, bottom %v", i, h, m.Prefix(i+1))
			}
		}
	}
}

// Slices of different lengths pair up to the shorter one.
func TestRegisterListHeightsUnevenSlices(t *testing.T) {
	w := &Window{}
	m := sparseTestModel(t, w, ListHeights{Count: 5, RowHeight: 10,
		TallAt: []int{1, 2, 3}, TallExtra: []float32{4}})
	if got := m.Total(); got != 54 {
		t.Errorf("Total = %v, want 54", got)
	}
}

// The caller can reuse its slices after the call.
func TestRegisterListHeightsCopiesSlices(t *testing.T) {
	w := &Window{}
	at, extra := []int{1}, []float32{40}
	m := sparseTestModel(t, w, ListHeights{Count: 5, RowHeight: 10,
		TallAt: at, TallExtra: extra})
	at[0], extra[0] = 4, 999
	if got := m.Prefix(2); got != 60 {
		t.Errorf("Prefix(2) = %v, want 60", got)
	}
}

func TestSparseModelIndexAtOutOfRange(t *testing.T) {
	w := &Window{}
	m := sparseTestModel(t, w, ListHeights{Count: 3, RowHeight: 10,
		TallAt: []int{2}, TallExtra: []float32{40}})
	for y, want := range map[float32]int{
		-5: 0, 0: 0, math.MaxFloat32: 2, float32(math.Inf(1)): 2,
	} {
		if got := m.IndexAt(y); got != want {
			t.Errorf("IndexAt(%v) = %d, want %d", y, got, want)
		}
	}
	if got := m.IndexAt(float32(math.NaN())); got != 0 {
		t.Errorf("IndexAt(NaN) = %d, want 0", got)
	}
}

// A row listed with no extra height keeps a jump live: it is not
// measured yet.
func TestSparseModelExact(t *testing.T) {
	w := &Window{}
	m := sparseTestModel(t, w, ListHeights{Count: 3, RowHeight: 10,
		TallAt: []int{1}, TallExtra: []float32{0}})
	if m.exact() {
		t.Error("model with an unmeasured row is exact")
	}
	m = sparseTestModel(t, w, ListHeights{Count: 3, RowHeight: 10})
	if !m.exact() {
		t.Error("model with equal rows is not exact")
	}
}

// IndexBase shifts the caller's indices, taller rows included.
func TestVirtualScrollTargetSparseIndexBase(t *testing.T) {
	w := &Window{}
	m := sparseTestModel(t, w, ListHeights{Count: 10, RowHeight: 10,
		IndexBase: 2, TallAt: []int{1}, TallExtra: []float32{40}})
	got, ok := virtualScrollTarget(virtualScrollReq{index: 5}, m, 20, -1000, 0)
	if !ok || got != -70 {
		t.Errorf("target = %v, %v, want -70, true", got, ok)
	}
}

// A large extra on an earlier row must not round away the height of a later one.
func TestSparseModelHeightAfterLargeExtra(t *testing.T) {
	m := sparseTestModel(t, &Window{}, ListHeights{
		Count: 4, RowHeight: 10,
		TallAt: []int{0, 2}, TallExtra: []float32{1 << 28, 0},
	})
	if got := m.Height(2); got != 10 {
		t.Fatalf("Height(2) = %v, want 10", got)
	}
}
