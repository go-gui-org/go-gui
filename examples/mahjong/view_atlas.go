package main

import "github.com/go-gui-org/go-gui/gui"

// atlasView shows every atlas symbol with its id. Run it with -atlas to
// check the art after regenerating assets/tiles.svg.
func atlasView(w *gui.Window) gui.View {
	theme := gui.CurrentTheme()
	ids := atlasSymbolIDs(tileAtlas)
	cells := make([]gui.View, 0, len(ids))
	for _, id := range ids {
		doc, err := symbolDoc(tileAtlas, id)
		if err != nil {
			continue
		}
		cells = append(cells, gui.Column(gui.ContainerCfg{
			Padding:    gui.PaddingSmall,
			SizeBorder: gui.NoBorder,
			HAlign:     gui.HAlignCenter,
			Spacing:    gui.SpacingSmall,
			Content: []gui.View{
				gui.Column(gui.ContainerCfg{
					Color:      colorTileFree,
					Radius:     gui.RadiusSmall,
					Padding:    gui.PaddingSmall,
					SizeBorder: gui.BorderThin,
					Content: []gui.View{
						gui.Svg(gui.SvgCfg{SvgData: doc, Width: 66, Height: 88, Padding: gui.NoPadding}),
					},
				}),
				gui.Text(gui.TextCfg{Text: id, TextStyle: theme.TextStyleSecondary}),
			},
		}))
	}
	ww, wh := w.WindowSize()
	// The grid can be taller than the window (at the minimum size it
	// is), so the root scrolls vertically around the wrapped cells.
	return gui.Column(gui.ContainerCfg{
		ID:         "atlas",
		Width:      float32(ww),
		Height:     float32(wh),
		Sizing:     gui.FixedFixed,
		Color:      theme.ColorBackground,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Scrollable: true,
		ScrollMode: gui.ScrollVerticalOnly,
		Content: []gui.View{
			gui.Wrap(gui.ContainerCfg{
				Sizing:  gui.FillFit,
				Padding: gui.PaddingMedium,
				Content: cells,
			}),
		},
	})
}
