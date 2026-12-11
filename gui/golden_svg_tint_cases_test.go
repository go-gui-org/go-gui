package gui

// goldenSvgTintCases records the SvgCfg.Color tint rule (#1479). An
// unset tint (Color{}) draws the SVG in its own colors. ColorTransparent
// is a set tint with alpha 0, so the SVG draws nothing. The SVG sits in a
// filled row: the golden harness rejects a frame with no commands, and
// the row shows where the hidden SVG would be. The golden window has no
// SVG parser; build installs the mock, or the SVG would record as an
// error placeholder.
func goldenSvgTintCases() []goldenCase {
	return []goldenCase{
		{
			name:  "svg_tint_unset",
			build: goldenSvgTintCard(Color{}),
		},
		{
			name:  "svg_tint_transparent",
			build: goldenSvgTintCard(ColorTransparent),
		},
	}
}

// goldenSvgTintCard returns a build func for a filled row that holds one
// 24x24 SVG with the given tint.
func goldenSvgTintCard(tint Color) func(*Window) View {
	return func(w *Window) View {
		w.SetSvgParser(&mockSvgParser{width: 24, height: 24})
		return Row(ContainerCfg{
			ID:      "card",
			Sizing:  FitFit,
			Color:   RGB(60, 60, 60),
			Padding: PadAll(4),
			Content: []View{
				Svg(SvgCfg{
					ID:      "svg",
					SvgData: "<svg></svg>",
					Width:   24,
					Height:  24,
					Color:   tint,
				}),
			},
		})
	}
}
