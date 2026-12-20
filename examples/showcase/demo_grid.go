package main

import (
	"fmt"

	"github.com/go-gui-org/go-gui/gui"
)

// demoGrid shows Grid with Fixed, Fit and Fill tracks and a spanning
// cell, and UniformGrid with equal cells.
func demoGrid(_ *gui.Window) gui.View {
	t := gui.CurrentTheme()
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text: "A Grid lines views up in rows and columns. Each column and" +
					" row is Fixed, Fit or Fill. A cell can span more than one.",
				TextStyle: t.TextStyleBody,
				Mode:      gui.TextModeWrap,
			}),
			gui.Text(gui.TextCfg{
				Text:      "Fixed 80 | Fit | Fill. The first row is a heading that spans all three columns.",
				TextStyle: t.TextStyleTitleSmall,
				Mode:      gui.TextModeWrap,
			}),
			demoGridTracks(t),
			gui.Text(gui.TextCfg{
				Text:      "UniformGrid: every cell is the size of the largest child.",
				TextStyle: t.TextStyleTitleSmall,
				Mode:      gui.TextModeWrap,
			}),
			demoGridUniform(t),
		},
	})
}

// demoGridBox is a colored box of a fixed size.
func demoGridBox(id string, w, h float32, c gui.Color) gui.View {
	return gui.Column(gui.ContainerCfg{
		ID: id, Width: w, Height: h, Sizing: gui.FixedFixed, Color: c,
		Radius: gui.RadiusSmall, Padding: gui.NoPadding, SizeBorder: gui.NoBorder,
	})
}

// demoGridTracks is a Grid with one column of each kind. The Fill column
// takes what the page leaves, and the heading spans all three columns.
func demoGridTracks(t gui.Theme) gui.View {
	red, green, blue := gui.RGB(200, 70, 70), gui.RGB(70, 170, 90), gui.RGB(70, 100, 200)
	return gui.Grid(gui.GridCfg{
		ContainerCfg: gui.ContainerCfg{
			ID:         "grid-tracks",
			Sizing:     gui.FillFit,
			Spacing:    gui.SpacingSmall,
			Padding:    gui.NoPadding,
			SizeBorder: gui.NoBorder,
			Content: []gui.View{
				gui.GridCell(gui.GridCellCfg{ColSpan: 3, Content: gui.Column(gui.ContainerCfg{
					ID: "head", Sizing: gui.FillFixed, Height: 28, Color: t.ColorPanel,
					Radius: gui.RadiusSmall, Padding: gui.PaddingSmall, SizeBorder: gui.NoBorder,
					Content: []gui.View{gui.Label("Heading", t.TextStyleLabel)},
				})}),
				demoGridBox("fixed", 40, 40, red),
				demoGridBox("fit", 70, 40, green),
				gui.Column(gui.ContainerCfg{
					ID: "fill", Sizing: gui.FillFixed, Height: 40, Color: blue,
					Radius: gui.RadiusSmall, Padding: gui.NoPadding, SizeBorder: gui.NoBorder,
				}),
			},
		},
		Columns: []gui.GridTrack{gui.TrackFixed(80), gui.TrackFit(), gui.TrackFill()},
	})
}

// demoGridUniform is a UniformGrid of tiles of different sizes.
func demoGridUniform(_ gui.Theme) gui.View {
	colors := [...]gui.Color{gui.RGB(200, 70, 70), gui.RGB(70, 170, 90), gui.RGB(70, 100, 200)}
	tiles := make([]gui.View, 0, 8)
	for i := range 8 {
		tiles = append(tiles, demoGridBox(fmt.Sprintf("tile%d", i),
			float32(30+6*(i%3)), float32(24+4*(i%4)), colors[i%len(colors)]))
	}
	return gui.UniformGrid(gui.UniformGridCfg{
		ContainerCfg: gui.ContainerCfg{
			ID:         "grid-uniform",
			Sizing:     gui.FitFit,
			Spacing:    gui.SpacingSmall,
			Padding:    gui.NoPadding,
			SizeBorder: gui.NoBorder,
			HAlign:     gui.HAlignCenter,
			VAlign:     gui.VAlignMiddle,
			Content:    tiles,
		},
		Columns: 4,
	})
}
