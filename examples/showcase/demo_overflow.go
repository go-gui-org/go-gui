package main

import (
	"fmt"
	"strconv"

	"github.com/go-gui-org/go-gui/gui"
)

func demoOverflowPanel(_ *gui.Window) gui.View {
	t := gui.CurrentTheme()
	// The subtle washes are made to sit under body text. The raw status
	// colors are fills for a badge or toast accent: under the body
	// color they read at about 2:1.
	colors := []gui.Color{
		t.ColorActive, t.ColorSuccessSubtle, t.ColorWarningSubtle, t.ColorErrorSubtle,
		t.ColorActive, t.ColorSuccessSubtle, t.ColorWarningSubtle, t.ColorErrorSubtle,
	}
	items := make([]gui.OverflowItem, len(colors))
	for i := range items {
		label := fmt.Sprintf("Item %d", i+1)
		items[i] = gui.OverflowItem{
			ID: label,
			View: gui.Button(gui.ButtonCfg{
				// Per item: a constant ID here would give all eight
				// buttons one tab stop and one state slot.
				ID:      "demo_layout_demo_overflow_panel_" + strconv.Itoa(i),
				Color:   colors[i],
				Content: []gui.View{gui.Text(gui.TextCfg{Text: label})},
			}),
			Text:   label,
			Action: func(_ *gui.MenuItemCfg, _ gui.EventCtx) {},
		}
	}
	// On a large window (1920 px) the detail pane is wide enough for all
	// eight items. Then the panel hides nothing, the ⋮ trigger does not
	// show, and the demo looks like a plain row (#1527). A width cap makes
	// the overflow show at every window size; more items would only move
	// the threshold. FillFit with MaxWidth still shrinks on a narrow window.
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		SizeBorder: gui.NoBorder,
		Padding:    gui.NoPadding,
		Spacing:    gui.SpacingSmall,
		Content: []gui.View{
			// Wrap, not single-line: a single-line caption takes its
			// whole line as a minimum width, and the column passes that
			// up, so the panel could not shrink on a narrow pane.
			gui.Text(gui.TextCfg{
				Text:      "Width capped at 400 px so the last items move into the ⋮ menu.",
				TextStyle: t.TextStyleSecondary,
				Mode:      gui.TextModeWrap,
			}),
			gui.Row(gui.ContainerCfg{
				Sizing:     gui.FillFit,
				MaxWidth:   400,
				SizeBorder: gui.NoBorder,
				Padding:    gui.NoPadding,
				Content: []gui.View{
					gui.OverflowPanel(gui.OverflowPanelCfg{
						ID:        "overflow_panel_demo",
						Focusable: true,
						Items:     items,
					}),
				},
			}),
		},
	})
}
