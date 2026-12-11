// The toggle_button example shows gui.ToggleButton and ButtonCfg.Icon: a
// text-format toolbar of icon-only toggle buttons, a labeled toggle
// button with an icon, and a plain button with an icon and a label.
package main

import (
	"flag"
	"log"
	"os"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
	"github.com/go-gui-org/go-gui/gui/backend/soft"
)

// App is the window state. The app owns each toggle's state: a click
// flips the field, and the next frame draws the button from it.
type App struct {
	Bold      bool
	Italic    bool
	Underline bool
	WrapLines bool
	Applied   int
}

func main() {
	screenshot := flag.String("screenshot", "", "write screenshot and exit")
	flag.Parse()

	gui.SetTheme(gui.ThemeDark)
	w := gui.NewWindow(gui.WindowCfg{
		State:  &App{Bold: true, WrapLines: true},
		Title:  "Toggle Button",
		Width:  480,
		Height: 320,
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
	ww, wh := w.WindowSize()
	app := gui.State[App](w)
	return gui.Column(gui.ContainerCfg{
		Width:   float32(ww),
		Height:  float32(wh),
		Sizing:  gui.FixedFixed,
		Padding: gui.PaddingLarge,
		Spacing: gui.SpacingLarge,
		Content: []gui.View{
			formatToolbar(app),
			gui.ToggleButton(gui.ToggleButtonCfg{
				ID:       "wrap",
				Label:    "Wrap lines",
				Icon:     gui.IconCfg{Glyph: gui.IconAlignLeft},
				Selected: app.WrapLines,
				OnClick: func(ctx gui.EventCtx) {
					s := gui.State[App](ctx.Window)
					s.WrapLines = !s.WrapLines
					ctx.Consume()
				},
			}),
			gui.Button(gui.ButtonCfg{
				ID:      "apply",
				Label:   "Apply",
				Icon:    gui.IconCfg{Glyph: gui.IconCheck},
				Variant: gui.ButtonPrimary,
				OnClick: func(ctx gui.EventCtx) {
					gui.State[App](ctx.Window).Applied++
					ctx.Consume()
				},
			}),
			gui.Text(gui.TextCfg{Text: status(app)}),
		},
	})
}

// doc:snippet-begin format-toolbar

// formatToolbar is a row of icon-only toggle buttons. Each one keeps its
// own on/off state. Icon-only buttons set A11YLabel, because a glyph
// from an icon font gives a screen reader no name.
func formatToolbar(app *App) gui.View {
	toggle := func(id, label, glyph string, selected bool, flip func(s *App)) gui.View {
		return gui.ToggleButton(gui.ToggleButtonCfg{
			ID:       id,
			Icon:     gui.IconCfg{Glyph: glyph},
			Variant:  gui.ButtonGhost,
			Selected: selected,
			A11YCfg:  gui.A11YCfg{A11YLabel: label},
			OnClick: func(ctx gui.EventCtx) {
				flip(gui.State[App](ctx.Window))
				ctx.Consume()
			},
		})
	}
	return gui.Row(gui.ContainerCfg{
		ID:         "format",
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Spacing:    gui.SpacingSmall,
		Content: []gui.View{
			toggle("bold", "Bold", gui.IconBold, app.Bold, func(s *App) { s.Bold = !s.Bold }),
			toggle("italic", "Italic", gui.IconItalic, app.Italic, func(s *App) { s.Italic = !s.Italic }),
			toggle("underline", "Underline", gui.IconUnderline, app.Underline, func(s *App) { s.Underline = !s.Underline }),
		},
	})
}

// doc:snippet-end format-toolbar

// status lists the formats that are on.
func status(app *App) string {
	var on []string
	if app.Bold {
		on = append(on, "bold")
	}
	if app.Italic {
		on = append(on, "italic")
	}
	if app.Underline {
		on = append(on, "underline")
	}
	if len(on) == 0 {
		on = append(on, "none")
	}
	s := "Format: " + strings.Join(on, ", ")
	if app.WrapLines {
		s += " · wrap on"
	}
	return s
}
