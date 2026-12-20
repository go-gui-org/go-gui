// This example demonstrates Grid and UniformGrid. A form lines its labels
// and fields up in two columns, with a heading that spans both. A tile
// board shows UniformGrid: equal cells, filled row by row.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
	"github.com/go-gui-org/go-gui/gui/backend/soft"
)

// Grid and UniformGrid
//
// A Row or a Column sizes each of its children alone, so the fields of two
// rows do not line up unless the labels have the same width. A Grid sizes
// the whole column at once.
//
// Each column and row is a track:
//
//   - TrackFixed is a number of pixels.
//   - TrackFit is as large as its largest cell.
//   - TrackFill takes the space the other tracks leave.
//
// The form below has a Fit column for the labels and a Fill column for
// the fields. The labels set the width of the first column. The fields
// take the rest, and follow the window when it is resized.
//
// A cell that spans more than one row or column is wrapped in GridCell.
// The heading spans both columns of the form.
//
// UniformGrid gives every cell the same size: the width of the widest
// child and the height of the tallest. Children fill it row by row.

// fieldIDs are the form fields, in order.
var fieldIDs = [...]string{"name", "email", "city"}

// fieldLabels are the labels for fieldIDs.
var fieldLabels = [...]string{"Name", "E-mail", "City"}

// app holds the text of each form field and the number of tile columns.
type app struct {
	fields [len(fieldIDs)]string
	// tiles is the number of columns of the tile board.
	tiles int
}

func newApp() *app { return &app{tiles: 3} }

func main() {
	screenshot := flag.String("screenshot", "", "write screenshot and exit")
	flag.Parse()

	gui.SetTheme(gui.ThemeDark)

	w := gui.NewWindow(gui.WindowCfg{
		State:  newApp(),
		Title:  "Grid",
		Width:  520,
		Height: 460,
		OnInit: func(w *gui.Window) {
			w.SetView(mainView)
		},
	})

	if *screenshot != "" {
		if err := soft.RenderToPNG(w, 2, *screenshot); err != nil {
			log.Fatalf("screenshot: %v", err)
		}
		os.Exit(0)
	}
	backend.Run(w)
}

func mainView(w *gui.Window) gui.View {
	s := gui.State[app](w)
	theme := gui.CurrentTheme()
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFill,
		Spacing: gui.SpacingLarge,
		Content: []gui.View{
			form(s, theme),
			board(s, theme),
		},
	})
}

// form lines labels and fields up in two columns. The first column is Fit,
// so it is as wide as the longest label. The second is Fill, so the fields
// take the rest of the width. The heading spans both columns.
func form(s *app, theme gui.Theme) gui.View {
	content := make([]gui.View, 0, 1+2*len(fieldIDs))
	content = append(content, gui.GridCell(gui.GridCellCfg{
		ColSpan: 2,
		Content: gui.Label("Contact", theme.TextStyleTitle),
	}))
	for i, id := range fieldIDs {
		content = append(content,
			gui.Label(fieldLabels[i], theme.TextStyleLabel),
			gui.Input(gui.InputCfg{
				ID:          id,
				Text:        s.fields[i],
				Placeholder: fieldLabels[i],
				Sizing:      gui.FillFit,
				OnTextChanged: func(text string, ctx gui.EventCtx) {
					gui.State[app](ctx.Window).fields[i] = text
				},
			}))
	}
	return gui.Grid(gui.GridCfg{
		ContainerCfg: gui.ContainerCfg{
			ID:         "form",
			Sizing:     gui.FillFit,
			Spacing:    gui.SpacingMedium,
			Padding:    gui.NoPadding,
			SizeBorder: gui.NoBorder,
			VAlign:     gui.VAlignMiddle,
			Content:    content,
		},
		Columns: []gui.GridTrack{gui.TrackFit(), gui.TrackFill()},
	})
}

// tileColors are the tile fills, used in turn.
var tileColors = [...]gui.Color{
	gui.RGB(200, 70, 70), gui.RGB(70, 170, 90), gui.RGB(70, 100, 200),
}

// board is a UniformGrid of tiles of different sizes. Every cell is as
// large as the largest tile, and HAlign and VAlign center each tile in its
// cell. FirstColumn leaves the first cell blank.
func board(s *app, theme gui.Theme) gui.View {
	tiles := make([]gui.View, 0, 7)
	for i := range 7 {
		tiles = append(tiles, gui.Column(gui.ContainerCfg{
			ID:         fmt.Sprintf("tile%d", i),
			Width:      float32(36 + 6*(i%3)),
			Height:     float32(28 + 4*(i%4)),
			Sizing:     gui.FixedFixed,
			Color:      tileColors[i%len(tileColors)],
			Radius:     gui.RadiusMedium,
			SizeBorder: gui.NoBorder,
			HAlign:     gui.HAlignCenter,
			VAlign:     gui.VAlignMiddle,
			Content:    []gui.View{gui.Label(strconv.Itoa(i+1), theme.TextStyleLabel)},
		}))
	}
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Spacing:    gui.SpacingSmall,
		Content: []gui.View{
			gui.Label("Tiles", theme.TextStyleTitle),
			gui.UniformGrid(gui.UniformGridCfg{
				ContainerCfg: gui.ContainerCfg{
					ID:         "board",
					Sizing:     gui.FitFit,
					Spacing:    gui.SpacingSmall,
					Padding:    gui.NoPadding,
					SizeBorder: gui.NoBorder,
					HAlign:     gui.HAlignCenter,
					VAlign:     gui.VAlignMiddle,
					Content:    tiles,
				},
				Columns:     s.tiles,
				FirstColumn: 1,
			}),
		},
	})
}
