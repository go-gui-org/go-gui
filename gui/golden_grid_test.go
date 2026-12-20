package gui

import "testing"

// Goldens for Grid and UniformGrid (#1579). Colored boxes, no text: the
// recording pins where each cell is drawn and how big, which is what
// the layout decides.

func goldenGridBox(id string, w, h float32, c Color) View {
	return Column(ContainerCfg{
		ID: id, Width: w, Height: h, Sizing: FixedFixed, Color: c,
		Padding: PaddingNone, SizeBorder: NoBorder,
	})
}

func goldenGridFill(id string, h float32, c Color) View {
	return Column(ContainerCfg{
		ID: id, Height: h, Sizing: FillFixed, Color: c,
		Padding: PaddingNone, SizeBorder: NoBorder,
	})
}

func TestGoldenGrid(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{
		State:  new(int),
		Width:  goldenWidth,
		Height: goldenHeight,
	})
	w.SetView(wrapGoldenRoot(goldenGrid))
	w.TestGolden(t, GoldenCfg{Dir: goldenDir, Name: "grid_tracks_spans"})
}

// goldenGrid has a Fixed, a Fit and a Fill column, a Fill row, a cell
// that spans two columns, one that spans two rows, and a Fill cell
// that takes what the Fill column and row leave.
func goldenGrid(_ *Window) View {
	red, green, blue := RGB(200, 70, 70), RGB(70, 170, 90), RGB(70, 100, 200)
	return Grid(GridCfg{
		ContainerCfg: ContainerCfg{
			ID: "g", Sizing: FillFill, Spacing: SpacingPx(6),
			Padding: PaddingNone, SizeBorder: NoBorder,
			Content: []View{
				GridCell(GridCellCfg{ColSpan: 2, Content: goldenGridFill("head", 20, red)}),
				goldenGridBox("side", 24, 16, green),
				goldenGridBox("a", 40, 30, blue),
				GridCell(GridCellCfg{RowSpan: 2, Content: goldenGridBox("tall", 30, 50, green)}),
				goldenGridFill("b", 30, red),
				goldenGridBox("c", 40, 20, blue),
				Column(ContainerCfg{
					ID: "rest", Sizing: FillFill, Color: red,
					Padding: PaddingNone, SizeBorder: NoBorder,
				}),
			},
		},
		Columns: []GridTrack{TrackFixed(60), TrackFit(), TrackFill()},
		Rows:    []GridTrack{TrackFixed(20), TrackFit(), TrackFill()},
	})
}

func TestGoldenUniformGrid(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{
		State:  new(int),
		Width:  goldenWidth,
		Height: goldenHeight,
	})
	w.SetView(wrapGoldenRoot(goldenUniformGrid))
	w.TestGolden(t, GoldenCfg{Dir: goldenDir, Name: "uniform_grid"})
}

func goldenUniformGrid(_ *Window) View {
	cols := []Color{RGB(200, 70, 70), RGB(70, 170, 90), RGB(70, 100, 200)}
	var content []View
	for i, id := range []string{"a", "b", "c", "d", "e"} {
		content = append(content,
			goldenGridBox(id, float32(20+8*i), float32(16+4*i), cols[i%3]))
	}
	return UniformGrid(UniformGridCfg{
		ContainerCfg: ContainerCfg{
			ID: "g", Sizing: FitFit, Spacing: SpacingPx(4),
			Padding: PaddingNone, SizeBorder: NoBorder,
			Content: content,
		},
		Columns:     3,
		FirstColumn: 1,
	})
}
