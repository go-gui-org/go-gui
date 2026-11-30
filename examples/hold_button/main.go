// This example demonstrates a hold-to-action button: a destructive
// action that needs a press-and-hold instead of a click.
package main

import (
	"flag"
	"log"
	"os"
	"time"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
	"github.com/go-gui-org/go-gui/gui/backend/soft"
)

// holdToDelete is how long the button must be held. About a second is
// long enough to stop an accident and short enough not to annoy.
const holdToDelete = 1200 * time.Millisecond

// App is the window state: the items still in the list.
type App struct {
	Items []string
}

func newApp() *App {
	return &App{Items: []string{
		"Quarterly report", "Holiday photos", "Old backups",
		"Draft invoice", "Scratch notes",
	}}
}

func main() {
	screenshot := flag.String("screenshot", "", "write screenshot and exit")
	flag.Parse()

	gui.SetTheme(gui.ThemeDark)

	w := gui.NewWindow(gui.WindowCfg{
		State:  newApp(),
		Title:  "Hold Button",
		Width:  420,
		Height: 360,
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

// itemID is the ID of an item's delete button. Items are told apart by
// name, so the ID follows the item and not its place in the list.
func itemID(name string) string {
	return gui.ScopeID("delete", name)
}

func mainView(w *gui.Window) gui.View {
	app := gui.State[App](w)

	rows := make([]gui.View, 0, len(app.Items))
	for _, name := range app.Items {
		rows = append(rows, itemRow(name))
	}
	if len(rows) == 0 {
		rows = append(rows, gui.Text(gui.TextCfg{Text: "Nothing left to delete."}))
	}

	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFill,
		Spacing: gui.SpacingMedium,
		Content: append([]gui.View{
			gui.Text(gui.TextCfg{
				Text: "Press and hold Delete (or hold Space on it) until it fills.",
			}),
		}, rows...),
	})
}

// itemRow is one list item with its hold-to-delete button. Releasing
// early, moving off the button or losing focus cancels the hold.
func itemRow(name string) gui.View {
	return gui.Row(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		VAlign:     gui.VAlignMiddle,
		Spacing:    gui.SpacingMedium,
		Content: []gui.View{
			gui.Text(gui.TextCfg{Text: name}),
			// A spacer that takes the free width, so the button sits right.
			gui.Row(gui.ContainerCfg{
				Sizing:     gui.FillFit,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
			}),
			gui.Button(gui.ButtonCfg{
				ID:           itemID(name),
				Variant:      gui.ButtonDanger,
				Label:        "Hold to delete",
				HoldDuration: holdToDelete,
				OnClick: func(ctx gui.EventCtx) {
					app := gui.State[App](ctx.Window)
					app.Items = removeItem(app.Items, name)
					ctx.Consume()
				},
			}),
		},
	})
}

// removeItem returns items without name, in the same order.
func removeItem(items []string, name string) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		if it != name {
			out = append(out, it)
		}
	}
	return out
}
