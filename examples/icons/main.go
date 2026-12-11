// The icons example shows gui.IconCfg and gui.Icon: built-in icon
// glyphs, a symbol from another font family, an inline SVG icon, and
// the IconCfg slots on ThemePicker, Combobox, Tree and ExpandPanel.
//
// A custom icon font: pass -font with the font file, -family with its
// family name and -glyph with one codepoint, for example
//
//	go run ./examples/icons -font myicons.ttf -family myicons -glyph X
//
// where X is the glyph's character.
package main

import (
	"flag"
	"log"
	"os"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
	"github.com/go-gui-org/go-gui/gui/backend/soft"
)

// App is the window state.
type App struct {
	// Custom is the icon from -font, -family and -glyph. Zero when no
	// font was given.
	Custom   gui.IconCfg
	Place    string
	OpenHelp bool
}

// heartSvg is a monochrome SVG icon. IconCfg.Color tints it.
const heartSvg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">` +
	`<path d="M12 21l-1.5-1.3C5.4 15.4 2 12.3 2 8.5 2 5.4 4.4 3 7.5 3` +
	`c1.7 0 3.4.8 4.5 2.1C13.1 3.8 14.8 3 16.5 3 19.6 3 22 5.4 22 8.5` +
	`c0 3.8-3.4 6.9-8.5 11.2L12 21z"/></svg>`

func main() {
	screenshot := flag.String("screenshot", "", "write screenshot and exit")
	fontPath := flag.String("font", "", "icon font file to register")
	family := flag.String("family", "", "family name of the -font file")
	glyph := flag.String("glyph", "", "codepoint to draw from -family")
	flag.Parse()

	app := &App{}
	if *fontPath != "" {
		data, err := os.ReadFile(*fontPath)
		if err != nil {
			log.Fatalf("font: %v", err)
		}
		app.Custom = customIcon(data, *family, *glyph)
	}

	gui.SetTheme(gui.ThemeDark)
	w := gui.NewWindow(gui.WindowCfg{
		State:  app,
		Title:  "Icons",
		Width:  560,
		Height: 560,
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

// doc:snippet-begin custom-icon-font

// customIcon registers an icon font and returns an IconCfg that draws
// glyph from it. Register fonts before backend.Run.
func customIcon(fontData []byte, family, glyph string) gui.IconCfg {
	gui.RegisterAppFontBytes(fontData)
	return gui.IconCfg{Glyph: glyph, Family: family}
}

// doc:snippet-end custom-icon-font

func mainView(w *gui.Window) gui.View {
	app := gui.State[App](w)
	t := gui.CurrentTheme()
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFill,
		Padding:    gui.PaddingLarge,
		Spacing:    gui.SpacingLarge,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			heading(t, "Icon"),
			iconRow(t, app),
			heading(t, "Icons on widgets"),
			widgetRow(app),
		},
	})
}

func heading(t gui.Theme, text string) gui.View {
	return gui.Text(gui.TextCfg{Text: text, TextStyle: t.TextStyleTitleSmall})
}

// doc:snippet-begin icon-cfg

// builtInIcons draws icons with gui.Icon.
func builtInIcons(t gui.Theme) []gui.View {
	return []gui.View{
		// A glyph from the theme icon font, at the icon medium role.
		gui.Icon(gui.IconCfg{Glyph: gui.IconHeart}),
		// Larger, and in the accent color.
		gui.Icon(gui.IconCfg{Glyph: gui.IconStar, Size: 32, Color: t.ColorAccent}),
		// A symbol from another font family.
		gui.Icon(gui.IconCfg{Glyph: "★", Family: t.TextStyleBody.Family, Size: 32}),
		// An inline SVG, tinted.
		gui.Icon(gui.IconCfg{SvgData: heartSvg, Size: 32, Color: gui.RGB(230, 60, 90)}),
	}
}

// doc:snippet-end icon-cfg

// iconRow shows standalone icons.
func iconRow(t gui.Theme, app *App) gui.View {
	icons := builtInIcons(t)
	if app.Custom != (gui.IconCfg{}) {
		icons = append(icons, gui.Icon(app.Custom))
	}
	return gui.Row(gui.ContainerCfg{
		Spacing:    gui.SpacingLarge,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		VAlign:     gui.VAlignMiddle,
		Content:    icons,
	})
}

// widgetRow shows the IconCfg slots on widgets.
func widgetRow(app *App) gui.View {
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Padding:    gui.NoPadding,
		Spacing:    gui.SpacingMedium,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			gui.ThemePicker(gui.ThemePickerCfg{
				ID:   "picker",
				Icon: gui.IconCfg{Glyph: gui.IconMoon},
			}),
			gui.Combobox(gui.ComboboxCfg{
				ID:          "place",
				Placeholder: "Pick a place",
				Value:       app.Place,
				Options: []gui.SelectOption{
					{Label: "Home", Value: "home", Icon: gui.IconCfg{Glyph: gui.IconHome}},
					{Label: "Office", Value: "office", Icon: gui.IconCfg{Glyph: gui.IconBuilding}},
					{Label: "Cloud", Value: "cloud", Icon: gui.IconCfg{Glyph: gui.IconCloud}},
				},
				OnSelect: func(v string, ctx gui.EventCtx) {
					gui.State[App](ctx.Window).Place = v
					ctx.Consume()
				},
			}),
			gui.Tree(gui.TreeCfg{
				ID:               "tree",
				Sizing:           gui.FillFit,
				DisclosureOpen:   gui.IconCfg{Glyph: gui.IconMinus},
				DisclosureClosed: gui.IconCfg{Glyph: gui.IconPlus},
				Nodes: []gui.TreeNodeCfg{
					{Text: "Fruit", Nodes: []gui.TreeNodeCfg{{Text: "Apple"}, {Text: "Pear"}}},
					{Text: "Vegetables", Nodes: []gui.TreeNodeCfg{{Text: "Leek"}}},
				},
			}),
			gui.ExpandPanel(gui.ExpandPanelCfg{
				ID:   "help",
				Open: app.OpenHelp,
				// An SVG takes a tint only when Color is set; without it the
				// path draws black, which vanishes on a dark theme.
				DisclosureOpen: gui.IconCfg{
					SvgData: heartSvg, Size: 14,
					Color: gui.CurrentTheme().TextStyleBody.Color,
				},
				DisclosureClosed: gui.IconCfg{Glyph: gui.IconHeart},
				Head:             gui.Text(gui.TextCfg{Text: "Help"}),
				Content:          gui.Text(gui.TextCfg{Text: "Disclosure icons can be SVG too."}),
				OnToggle: func(ctx gui.EventCtx) {
					a := gui.State[App](ctx.Window)
					a.OpenHelp = !a.OpenHelp
					ctx.Consume()
				},
			}),
		},
	})
}
