package gui

import "testing"

func buildFuzzLayoutTree(depth, childCount int, width, height float32) Layout {
	root := Layout{
		Shape: &Shape{
			shapeType: shapeRectangle,
			Axis:      axisTopToBottom,
			Sizing:    FillFill,
			Width:     width,
			Height:    height,
		},
	}
	if depth > 0 && childCount > 0 {
		root.Children = make([]Layout, childCount)
		childH := height / f32Max(float32(childCount), 1)
		for i := range childCount {
			axis := axisTopToBottom
			if i%2 == 0 {
				axis = axisLeftToRight
			}
			root.Children[i] = Layout{
				Shape: &Shape{
					shapeType: shapeRectangle,
					Axis:      axis,
					Sizing:    FillFit,
					Width:     width / 2,
					Height:    childH,
				},
			}
			if depth > 1 {
				sub := buildFuzzLayoutTree(
					depth-1, childCount/2, width/2, childH)
				root.Children[i].Children = sub.Children
			}
		}
	}
	return root
}

func walkLayoutAssertNonNegative(t *testing.T, layout *Layout) {
	t.Helper()
	if layout.Shape.Width < 0 {
		t.Errorf("negative width: %f", layout.Shape.Width)
	}
	if layout.Shape.Height < 0 {
		t.Errorf("negative height: %f", layout.Shape.Height)
	}
	for i := range layout.Children {
		walkLayoutAssertNonNegative(t, &layout.Children[i])
	}
}

// walkLayoutAssertInvariants runs the shared sizing invariants over an
// arranged tree. Every layout fuzz target reaches it through
// walkLayoutAssertNonNegative, so the fuzzers and the
// DebugLayoutInvariants category check the same rules from one source
// (docs/specs/layout-sizing-rules.md) and cannot drift apart.
func walkLayoutAssertInvariants(t *testing.T, layout *Layout) {
	t.Helper()
	checkLayoutInvariants(layout, func(subject, format string, args ...any) {
		t.Errorf(format, args...)
	})
}

func FuzzLayoutPipelineDimensions(f *testing.F) {
	f.Add(uint8(3), uint8(5), float32(800), float32(600))
	f.Add(uint8(1), uint8(50), float32(100), float32(100))
	f.Add(uint8(0), uint8(0), float32(0), float32(0))
	f.Add(uint8(5), uint8(1), float32(1920), float32(1080))
	f.Add(uint8(2), uint8(10), float32(1), float32(1))
	f.Fuzz(func(t *testing.T, depth, childCount uint8, width, height float32) {
		d := int(depth % 6)
		n := int(childCount % 20)
		// Clamp to reasonable positive values.
		if width < 0 {
			width = -width
		}
		if height < 0 {
			height = -height
		}
		if width > 4096 {
			width = 4096
		}
		if height > 4096 {
			height = 4096
		}
		w := &Window{scratch: newScratchPools()}
		w.windowWidth = int(width)
		w.windowHeight = int(height)
		layout := buildFuzzLayoutTree(d, n, width, height)
		layoutPipeline(&layout, w)
		walkLayoutAssertNonNegative(t, &layout)
		walkLayoutAssertInvariants(t, &layout)
	})
}

// fuzzGridView builds a Grid or UniformGrid from fuzz inputs: tracks of
// every kind, cells of every sizing, and explicit or spanning placement.
// Every value is bounded, so a failure is the layout's and not the
// generator's.
func fuzzGridView(cols, rows, n uint8, seed uint32, uniform bool) View {
	next := func(mod uint32) uint32 {
		seed = seed*1664525 + 1013904223
		return (seed >> 8) % mod
	}
	nc, nr := int(cols%6)+1, int(rows%5)
	tracks := func(count int) []GridTrack {
		out := make([]GridTrack, count)
		for i := range out {
			switch next(3) {
			case 0:
				out[i] = TrackFixed(float32(next(80)))
			case 1:
				out[i] = TrackFit()
			default:
				out[i] = TrackFill()
				out[i].MinSize = float32(next(30))
				if next(2) == 0 {
					out[i].MaxSize = float32(next(120))
				}
			}
		}
		return out
	}
	var content []View
	for i := 0; i < int(n%24); i++ {
		sizing := [3]Sizing{FixedFixed, FitFit, FillFill}[next(3)]
		v := Column(ContainerCfg{
			Sizing: sizing, Width: float32(next(70)), Height: float32(next(50)),
			MinWidth: float32(next(20)), Padding: PaddingNone, SizeBorder: NoBorder,
		})
		if !uniform && next(3) == 0 {
			cell := GridCellCfg{
				RowSpan: int(next(4)), ColSpan: int(next(4)), Content: v,
			}
			if next(2) == 0 {
				cell.Row = Some(int(next(8)))
			}
			if next(2) == 0 {
				cell.Column = Some(int(next(8)))
			}
			v = GridCell(cell)
		}
		content = append(content, v)
	}
	base := ContainerCfg{
		ID: "g", Spacing: SpacingPx(float32(next(8))), Padding: PaddingNone,
		SizeBorder: NoBorder, Content: content,
		Sizing: [3]Sizing{FitFit, FillFill, FixedFixed}[next(3)],
		Width:  float32(next(300)), Height: float32(next(300)),
	}
	if uniform {
		return UniformGrid(UniformGridCfg{
			ContainerCfg: base, Columns: int(cols % 5), Rows: int(rows % 4),
			FirstColumn: int(next(4)),
		})
	}
	return Grid(GridCfg{ContainerCfg: base, Columns: tracks(nc), Rows: tracks(nr)})
}

func FuzzGridLayout(f *testing.F) {
	f.Add(uint8(3), uint8(2), uint8(9), uint32(1), uint16(400), uint16(300), false)
	f.Add(uint8(1), uint8(0), uint8(23), uint32(7), uint16(10), uint16(10), false)
	f.Add(uint8(5), uint8(4), uint8(0), uint32(3), uint16(0), uint16(0), false)
	f.Add(uint8(2), uint8(2), uint8(11), uint32(99), uint16(120), uint16(80), true)
	f.Add(uint8(0), uint8(0), uint8(5), uint32(5), uint16(4096), uint16(4096), true)
	f.Fuzz(func(t *testing.T, cols, rows, n uint8, seed uint32, ww, wh uint16, uniform bool) {
		win := NewTestWindow(t, WindowCfg{
			Width: int(ww%4096) + 1, Height: int(wh%4096) + 1,
		})
		layout := win.TestRender(func(*Window) View {
			return Column(ContainerCfg{
				Sizing: FillFill, Padding: PaddingNone, SizeBorder: NoBorder,
				Content: []View{fuzzGridView(cols, rows, n, seed, uniform)},
			})
		})
		walkLayoutAssertNonNegative(t, layout)
		walkLayoutAssertFinite(t, layout)
	})
}
