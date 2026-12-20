package gui

import "testing"

// Layout and generation cost of a 10x10 Grid and UniformGrid (#1579).
// The view is built once and generated each frame, as a cached view is, so
// the numbers are the grid's own: placement, track buffers and sizing.

func benchGridView(uniform bool) View {
	cells := make([]View, 0, 100)
	for range 100 {
		cells = append(cells, Column(ContainerCfg{
			Sizing: FixedFixed, Width: 20, Height: 12,
			Padding: PaddingNone, SizeBorder: NoBorder,
		}))
	}
	base := ContainerCfg{
		ID: "g", Sizing: FillFill, Spacing: SpacingPx(2),
		Padding: PaddingNone, SizeBorder: NoBorder, Content: cells,
	}
	if uniform {
		return UniformGrid(UniformGridCfg{ContainerCfg: base, Columns: 10})
	}
	cols := make([]GridTrack, 10)
	for i := range cols {
		cols[i] = TrackFit()
	}
	cols[9] = TrackFill()
	return Grid(GridCfg{ContainerCfg: base, Columns: cols})
}

func gridFrame(w *Window, v View) {
	w.scratch.resetViewPools()
	layout := generateViewLayout(v, w)
	layoutPipeline(&layout, w)
}

func BenchmarkGridFrame(b *testing.B) {
	for _, tc := range []struct {
		name    string
		uniform bool
	}{{"grid_10x10", false}, {"uniform_10x10", true}} {
		b.Run(tc.name, func(b *testing.B) {
			w := &Window{scratch: newScratchPools()}
			w.windowWidth, w.windowHeight = 800, 600
			v := benchGridView(tc.uniform)
			gridFrame(w, v) // warm the arenas
			b.ReportAllocs()
			for b.Loop() {
				gridFrame(w, v)
			}
		})
	}
}

// TestGridFrameAllocs gates the steady-state allocations of one frame. The
// ceiling sits just above the measured cost (4, whatever the cell count);
// a rise means a per-cell or per-track allocation came back.
func TestGridFrameAllocs(t *testing.T) {
	for _, tc := range []struct {
		name    string
		uniform bool
		max     float64
	}{{"grid", false, 6}, {"uniform", true, 6}} {
		t.Run(tc.name, func(t *testing.T) {
			w := &Window{scratch: newScratchPools()}
			w.windowWidth, w.windowHeight = 800, 600
			v := benchGridView(tc.uniform)
			gridFrame(w, v)
			allocs := testing.AllocsPerRun(50, func() { gridFrame(w, v) })
			t.Logf("%s: %v allocs per frame", tc.name, allocs)
			if allocs > tc.max {
				t.Errorf("%v allocs per frame, want <= %v", allocs, tc.max)
			}
		})
	}
}
