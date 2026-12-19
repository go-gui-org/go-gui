// This example demonstrates the full go-gui widget gallery with a dev-mode inspector (advanced: inspector).
// Package main implements a faithful showcase port for the Go-Gui framework.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
	"github.com/go-gui-org/go-gui/gui/backend/soft"
)

const (
	scrollCatalog = "catalog"
	scrollDetail  = "detail"

	// docsSectionID wraps a page's appended widget doc; docsLinkID is
	// the title bar button that scrolls to it.
	docsSectionID = "docs"
	docsLinkID    = "btn-docs"
)

const catalogWidth float32 = 300

// screenshotWarmFrames is how many frames -screenshot renders and drops
// before the one it saves. The catalog scroll converges within
// virtualScrollMaxAge (4) frames of the first.
const screenshotWarmFrames = 5

func main() {
	screenshot := flag.String("screenshot", "", "write screenshot and exit")
	component := flag.String("component", "",
		"open the demo for this component (see -h for names)")
	flag.Usage = func() { writeUsage(flag.CommandLine.Output()) }
	flag.Parse()
	if err := checkComponent(*component); err != nil {
		fmt.Fprintln(os.Stderr, "showcase:", err)
		os.Exit(2)
	}

	gui.SetTheme(gui.ThemeDark)
	gui.SetMarkdownExternalAPIsEnabled(true)

	app := gui.NewApp()
	app.ExitMode = gui.ExitOnMainClose

	w := newShowcaseWindow(*component)

	if *screenshot != "" {
		// A virtual list places its rows from an estimated height on the
		// first frame and corrects as it measures them. A one-frame
		// capture would show the catalog scroll at the estimate, so
		// render a few throwaway frames to let it settle. OnInit runs in
		// the first one.
		for range screenshotWarmFrames {
			if _, err := soft.RenderToImage(w, 2); err != nil {
				log.Fatalf("screenshot: %v", err)
			}
		}
		if err := soft.RenderToPNG(w, 2, *screenshot); err != nil {
			log.Fatalf("screenshot: %v", err)
		}
		os.Exit(0)
	}
	defer cleanupEmbeddedAssets()
	backend.RunApp(app, w)
}

// showcaseWindowCfg is the showcase's window: its state, size and the
// OnInit that loads locales, registers commands and installs the view.
// main and the soak test (soak_test.go) build the same window from it.
func showcaseWindowCfg() gui.WindowCfg {
	return gui.WindowCfg{
		State:  newShowcaseApp(),
		Title:  "Gui Showcase " + gui.Version,
		Width:  950,
		Height: 700,
		OnInit: func(w *gui.Window) {
			loadEmbeddedLocales()
			// Fade the colors on a theme switch instead of snapping
			// (issue #753).
			w.SetThemeTransition(250 * time.Millisecond)
			sa := appState(w)
			syncThemeGenFromCfg(sa, gui.CurrentTheme().Cfg)
			_ = w.RegisterCommands(
				gui.Command{
					ID: "sc.greet", Label: "Greet", Icon: gui.IconBell,
					Shortcut: gui.Shortcut{Key: gui.KeyF5},
					Execute: func(_ *gui.Event, w *gui.Window) {
						w.Toast(gui.ToastCfg{Title: "Command", Body: "Hello from CommandButton!"})
					},
				},
				gui.Command{
					ID: "sc.count", Label: "Count", Icon: gui.IconPlus,
					Shortcut: gui.Shortcut{Key: gui.KeyF5, Modifiers: gui.ModShift},
					Execute: func(_ *gui.Event, w *gui.Window) {
						appState(w).CmdButtonCount++
					},
				},
				gui.Command{
					ID: "sc.disabled", Label: "Delete", Icon: gui.IconTrash,
					CanExecute: func(_ *gui.Window) bool { return false },
				},
				closeCatalogCommand(),
			)
			w.SetView(mainView)
		},
	}
}

// newShowcaseWindow builds the showcase window. A non-empty component
// opens on that demo, with the catalog scrolled to its row.
func newShowcaseWindow(component string) *gui.Window {
	cfg := showcaseWindowCfg()
	if component != "" {
		// showcaseWindowCfg's State is always a *ShowcaseApp.
		selectComponent(cfg.State.(*ShowcaseApp), component)
		init := cfg.OnInit
		cfg.OnInit = func(w *gui.Window) {
			init(w)
			scrollCatalogToSelected(w)
		}
	}
	return gui.NewWindow(cfg)
}
