// Coffee shop demo is the order manager of a made-up coffee roastery. It
// is a small complete app with a finished look: a title bar of its own, a
// sidebar, cards, charts, tables and a dialog, in a light and a dark
// theme. It is built from stock widgets and theme roles.
package main

import (
	_ "embed"
	"flag"
	"log"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
	"github.com/go-gui-org/go-gui/gui/backend/soft"
)

//go:embed icon.png
var iconPNG []byte

func main() {
	screenshot := flag.String("screenshot", "", "write screenshot and exit")
	dark := flag.Bool("dark", false, "start in the dark theme")
	start := flag.String("page", pageDashboard, "ID of the page to start with")
	flag.Parse()

	if pageIndex(*start) < 0 {
		log.Fatalf("no page %q", *start)
	}
	app := newApp(*dark)
	app.goTo(*start)
	w := gui.NewWindow(windowCfg(app))

	if *screenshot != "" {
		if err := soft.RenderToPNG(w, 2, *screenshot); err != nil {
			log.Fatalf("screenshot: %v", err)
		}
		return
	}
	backend.Run(w)
}

func windowCfg(app *App) gui.WindowCfg {
	return gui.WindowCfg{
		State:       app,
		Title:       "Roastery",
		IconPNG:     iconPNG,
		Width:       1280,
		Height:      860,
		MinWidth:    560,
		MinHeight:   480,
		Decorations: gui.DecorationHiddenTitlebar,
		// The macOS window buttons sit in the middle of the header.
		TitlebarHeight: titleHeight,
		OnEvent:        openMenuOnArrow,
		OnInit: func(w *gui.Window) {
			applyTheme(w)
			w.SetView(mainView)
		},
	}
}
