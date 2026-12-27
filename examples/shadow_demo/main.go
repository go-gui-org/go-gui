// This example demonstrates shadow and glow configurations with theme toggling.
// Shadow_demo compares shadow and glow configurations while
// letting the user toggle themes.
package main

import (
	"flag"
	"log"
	"os"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
	"github.com/go-gui-org/go-gui/gui/backend/soft"
)

type App struct {
	LightTheme bool
}

func main() {
	screenshot := flag.String("screenshot", "", "write screenshot and exit")
	flag.Parse()

	gui.SetTheme(flat(gui.ThemeLight))

	w := gui.NewWindow(gui.WindowCfg{
		State:  &App{LightTheme: true},
		Title:  "Drop Shadow Demo",
		Width:  800,
		Height: 800,
		OnInit: func(w *gui.Window) {
			w.SetView(mainView)
		},
		OnEvent: func(e *gui.Event, w *gui.Window) {
			if e.Type == gui.EventKeyDown &&
				e.KeyCode == gui.KeyP &&
				e.Modifiers == gui.ModCtrl {
				job := gui.NewPrintJob()
				job.Title = "Drop Shadow Demo"
				w.RunPrintJob(job)
				e.IsHandled = true
			}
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

// flat returns base without borders and without container padding.
func flat(base gui.Theme) gui.Theme {
	return base.WithChanges(func(c *gui.ThemeCfg) {
		c.SizeBorder = 0
		c.Padding = gui.PaddingNone
	})
}

func mainView(w *gui.Window) gui.View {
	app := gui.State[App](w)

	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFill,
		Spacing: gui.SpacingLarge,
		Padding: gui.NewPadding(gui.PadMedium, gui.PadLarge, gui.PadLarge, gui.PadLarge),
		HAlign:  gui.HAlignCenter,
		Content: []gui.View{
			gui.Row(gui.ContainerCfg{
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Content: []gui.View{
					gui.Text(gui.TextCfg{
						Text: "Drop Shadow Demo",
						TextStyle: gui.TextStyle{
							Size: 30,
						},
					}),
					gui.Rectangle(gui.RectangleCfg{Sizing: gui.FillFit}),
					toggleTheme(app),
				},
			}),
			gui.Row(gui.ContainerCfg{
				Spacing:    gui.SpacingLarge,
				SizeBorder: gui.NoBorder,
				Content: []gui.View{
					shadowCard("Soft Shadow\n(Blur: 10, OffsetY: 4)", gui.Color{}, &gui.BoxShadow{
						BlurRadius: 10,
						OffsetY:    4,
						Color:      gui.RGBA(0, 0, 0, 30),
					}),
					shadowCard("Material Elevation\n(Blur: 20, OffsetY: 10)", gui.Color{}, &gui.BoxShadow{
						BlurRadius: 20,
						OffsetY:    10,
						Color:      gui.RGBA(0, 0, 0, 40),
					}),
				},
			}),
			gui.Row(gui.ContainerCfg{
				Spacing:    gui.SpacingLarge,
				SizeBorder: gui.NoBorder,
				Content: []gui.View{
					shadowCard("Blue Glow\n(Blur: 30, Color: Blue)", gui.Color{}, &gui.BoxShadow{
						BlurRadius: 30,
						Color:      gui.RGBA(100, 100, 255, 100),
					}),
					shadowCard("Hard Offset\n(Blur: 0, X: 10, Y: 10)", gui.Color{}, &gui.BoxShadow{
						OffsetX: 10,
						OffsetY: 10,
						Color:   gui.RGBA(0, 0, 0, 100),
					}),
				},
			}),
			gui.Row(gui.ContainerCfg{
				Spacing:    gui.SpacingLarge,
				SizeBorder: gui.NoBorder,
				Content: []gui.View{
					shadowCard("Focus Ring\n(Spread: 2, Blur: 3)", gui.Color{}, &gui.BoxShadow{
						BlurRadius: 3,
						Spread:     2,
						Color:      gui.RGBA(0, 0, 0, 100),
					}),
					shadowCard("Blue BG\n(Blur: 15, OffsetY: 5)", gui.LightBlue, &gui.BoxShadow{
						BlurRadius: 15,
						OffsetY:    5,
						Color:      gui.RGBA(0, 0, 0, 50),
					}),
					shadowCard("Orange BG\n(Blur: 20, OffsetY: 8)", gui.Orange, &gui.BoxShadow{
						BlurRadius: 20,
						OffsetY:    8,
						Color:      gui.RGBA(0, 0, 0, 60),
					}),
				},
			}),
		},
	})
}

func shadowCard(text string, bg gui.Color, shadow *gui.BoxShadow) gui.View {
	cardText := gui.CurrentTheme().TextStyleBody
	cardText.Align = gui.TextAlignCenter
	return gui.Column(gui.ContainerCfg{
		Width:       200,
		Height:      150,
		Radius:      gui.RadiusLarge,
		ColorBorder: gui.CurrentTheme().ColorBorder,
		SizeBorder:  gui.BorderPx(1.5), // ergonomics-audit:spacing — emphasis border, heavier than the theme hairline
		Color:       bg,
		Shadow:      shadow,
		HAlign:      gui.HAlignCenter,
		VAlign:      gui.VAlignMiddle,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      text,
				TextStyle: cardText,
			}),
		},
	})
}

func toggleTheme(app *App) gui.View {
	return gui.Row(gui.ContainerCfg{
		HAlign:  gui.HAlignEnd,
		Sizing:  gui.FillFit,
		Padding: gui.NoPadding,
		Spacing: gui.SpacingSmall,
		VAlign:  gui.VAlignMiddle,
		Content: []gui.View{
			gui.Checkbox(gui.CheckboxCfg{
				ID:           "shadow_demo_toggle_theme",
				TextSelect:   gui.IconMoon,
				TextUnselect: gui.IconSunnyO,
				TextStyle:    gui.CurrentTheme().TextStyleIconMedium,
				Selected:     app.LightTheme,
				ColorSelect:  gui.RGBA(0, 0, 0, 0),
				Padding:      gui.PaddingSmall,
				A11YCfg:      gui.A11YCfg{A11YLabel: "Toggle theme"},

				OnClick: func(ctx gui.EventCtx) {
					a := gui.State[App](ctx.Window)
					// Swap themes first, then flip the toggle state to match.
					if a.LightTheme {
						ctx.Window.SetTheme(flat(gui.ThemeDark))
					} else {
						ctx.Window.SetTheme(flat(gui.ThemeLight))
					}
					a.LightTheme = !a.LightTheme
				},
			}),
		},
	})
}
