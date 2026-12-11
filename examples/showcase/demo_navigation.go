package main

import (
	"strconv"

	"github.com/go-gui-org/go-gui/gui"
)

func demoBreadcrumb(w *gui.Window) gui.View {
	app := appState(w)
	t := gui.CurrentTheme()
	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			gui.Breadcrumb(gui.BreadcrumbCfg{
				ID: "breadcrumb-demo",
				Items: []gui.BreadcrumbItemCfg{
					gui.NewBreadcrumbItem("home", "Home", nil),
					gui.NewBreadcrumbItem("docs", "Docs", nil),
					gui.NewBreadcrumbItem("api", "API Reference", nil),
					gui.NewBreadcrumbItem("widgets", "Widgets", nil),
				},
				Selected: app.BCSelected,
				OnSelect: func(id string, ctx gui.EventCtx) {
					appState(ctx.Window).BCSelected = id
				},
			}),
			gui.Text(gui.TextCfg{
				Text:      "Selected: " + app.BCSelected,
				TextStyle: t.TextStyleBody,
			}),
		},
	})
}

func demoTabBar(w *gui.Window) gui.View {
	app := appState(w)
	t := gui.CurrentTheme()

	// The bar draws the tabs only. The app picks the content.
	var content string
	switch app.TabSelected {
	case "tab2":
		content = "Details tab content."
	case "tab3":
		content = "Settings tab content."
	default:
		content = "Overview tab content."
	}

	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			// TabUnderline is the default variant.
			gui.TabBar(gui.TabBarCfg{
				ID: "tab-demo",
				Items: []gui.TabBarItem{
					{ID: "tab1", Label: "Overview"},
					{ID: "tab2", Label: "Details"},
					{ID: "tab3", Label: "Settings"},
				},
				Selected: app.TabSelected,
				OnSelect: func(id string, ctx gui.EventCtx) {
					appState(ctx.Window).TabSelected = id
				},
			}),
			gui.Column(gui.ContainerCfg{
				Sizing:  gui.FillFit,
				Padding: gui.PaddingMedium,
				Content: []gui.View{
					gui.Text(gui.TextCfg{Text: content, TextStyle: t.TextStyleBody}),
				},
			}),
			tabVariantDemo(app, "tab-lifted", "TabLifted", gui.TabLifted),
			tabVariantDemo(app, "tab-boxed", "TabBoxed", gui.TabBoxed),
			tabWidthDemo(app, "tab-equal", "TabWidthEqual", gui.TabWidthEqual),
			tabWidthDemo(app, "tab-stretch", "TabWidthStretch",
				gui.TabWidthStretch),
			tabOverflowDemo(app, "tab-scroll", "TabScroll", gui.TabScroll),
			tabOverflowDemo(app, "tab-menu", "TabMenu", gui.TabMenu),
			tabOverflowDemo(app, "tab-shrink", "TabShrink", gui.TabShrink),
			tabSidesDemo(app),
		},
	})
}

// tabSidesDemo shows views at the two ends of a bar. Home selects the first
// tab and + adds a tab. They stay in place while the tabs scroll between them.
func tabSidesDemo(app *ShowcaseApp) gui.View {
	t := gui.CurrentTheme()
	side := func(id, label string, onClick func(gui.EventCtx)) gui.View {
		return gui.Button(gui.ButtonCfg{
			ID: id,
			Content: []gui.View{
				gui.Text(gui.TextCfg{Text: label, TextStyle: t.TextStyleBody}),
			},
			OnClick: onClick,
		})
	}
	home := func(ctx gui.EventCtx) {
		a := appState(ctx.Window)
		a.SideTabSelected = a.SideTabs[0].ID
		ctx.Consume()
	}
	add := func(ctx gui.EventCtx) {
		a := appState(ctx.Window)
		n := len(a.SideTabs) + 1
		id := "tab" + strconv.Itoa(n)
		a.SideTabs = append(a.SideTabs,
			gui.TabBarItem{ID: id, Label: "Tab " + strconv.Itoa(n)})
		a.SideTabSelected = id
		ctx.Consume()
	}
	bar := gui.TabBar(gui.TabBarCfg{
		ID:       "tab-sides",
		Items:    app.SideTabs,
		Selected: app.SideTabSelected,
		OnSelect: func(id string, ctx gui.EventCtx) {
			appState(ctx.Window).SideTabSelected = id
		},
		Leading:  []gui.View{side("tab-sides-home", "Home", home)},
		Trailing: []gui.View{side("tab-sides-new", "+", add)},
	})
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FixedFit,
		Width:      320,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text: "Leading and Trailing", TextStyle: t.TextStyleBody,
			}),
			bar,
		},
	})
}

// tabWidthDemo shows one width mode. The labels differ in length, so the
// modes look different.
func tabWidthDemo(app *ShowcaseApp, id, name string, m gui.TabWidth) gui.View {
	t := gui.CurrentTheme()
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			gui.Text(gui.TextCfg{Text: name, TextStyle: t.TextStyleBody}),
			gui.TabBar(gui.TabBarCfg{
				ID:       id,
				TabWidth: m,
				Items: []gui.TabBarItem{
					{ID: "tab1", Label: "Overview"},
					{ID: "tab2", Label: "Details"},
					{ID: "tab3", Label: "Account settings"},
				},
				Selected: app.TabSelected,
				OnSelect: func(id string, ctx gui.EventCtx) {
					appState(ctx.Window).TabSelected = id
				},
			}),
		},
	})
}

// tabOverflowDemo shows one overflow policy on a strip that is too narrow
// for its tabs.
func tabOverflowDemo(
	app *ShowcaseApp, id, name string, o gui.TabOverflow,
) gui.View {
	t := gui.CurrentTheme()
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FixedFit,
		Width:      320,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			gui.Text(gui.TextCfg{Text: name, TextStyle: t.TextStyleBody}),
			gui.TabBar(gui.TabBarCfg{
				ID:       id,
				Overflow: o,
				Items: []gui.TabBarItem{
					{ID: "tab1", Label: "Overview"},
					{ID: "tab2", Label: "Details"},
					{ID: "tab3", Label: "Settings"},
					{ID: "tab4", Label: "Members"},
					{ID: "tab5", Label: "Billing"},
					{ID: "tab6", Label: "History"},
				},
				Selected: app.TabSelected,
				OnSelect: func(id string, ctx gui.EventCtx) {
					appState(ctx.Window).TabSelected = id
				},
			}),
		},
	})
}

// tabVariantDemo shows one variant above a panel. The bar and the panel have
// no gap, so a lifted tab opens into the panel.
func tabVariantDemo(app *ShowcaseApp, id, name string, v gui.TabVariant) gui.View {
	t := gui.CurrentTheme()
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Spacing:    gui.NoSpacing,
		Content: []gui.View{
			gui.TabBar(gui.TabBarCfg{
				ID:      id,
				Variant: v,
				Items: []gui.TabBarItem{
					{ID: "tab1", Label: "Overview"},
					{ID: "tab2", Label: "Details"},
					{ID: "tab3", Label: "Settings"},
				},
				Selected: app.TabSelected,
				OnSelect: func(id string, ctx gui.EventCtx) {
					appState(ctx.Window).TabSelected = id
				},
			}),
			gui.Column(gui.ContainerCfg{
				Sizing:     gui.FillFit,
				Padding:    gui.PaddingMedium,
				SizeBorder: gui.NoBorder,
				Radius:     gui.NoRadius,
				Color:      t.ColorPanel,
				Content: []gui.View{
					gui.Text(gui.TextCfg{Text: name, TextStyle: t.TextStyleBody}),
				},
			}),
		},
	})
}

func demoMenus(w *gui.Window) gui.View {
	app := appState(w)
	th := gui.CurrentTheme()
	fieldPad := th.PaddingField

	return gui.Menubar(w, gui.MenubarCfg{
		ID: "menubar-demo",
		Items: []gui.MenuItemCfg{
			{
				ID:   "file",
				Text: "File",
				Submenu: []gui.MenuItemCfg{
					gui.MenuSubmenu("new", "New", []gui.MenuItemCfg{
						gui.MenuItemText("here", "Here"),
						gui.MenuItemText("there", "There"),
					}),
					gui.MenuSubmenu("open", "Open", []gui.MenuItemCfg{
						gui.MenuItemText("no-where", "No Where"),
						gui.MenuItemText("some-where", "Some Where"),
						gui.MenuSubmenu("keep-going", "Keep Going", []gui.MenuItemCfg{
							gui.MenuItemText("you-are-done", "OK, you're done"),
						}),
					}),
					gui.MenuSeparator(),
					gui.MenuItemText("exit", "Exit"),
				},
			},
			{
				ID:   "edit",
				Text: "Edit",
				Submenu: []gui.MenuItemCfg{
					gui.MenuItemText("cut", "Cut"),
					gui.MenuItemText("copy", "Copy"),
					gui.MenuItemText("paste", "Paste"),
					gui.MenuSeparator(),
					gui.MenuItemText("emoji", "Emoji & Symbols"),
					gui.MenuItemText("too-long", "Long menu text item to test line wrapping in menu"),
				},
			},
			{
				ID:   "view",
				Text: "View",
				Submenu: []gui.MenuItemCfg{
					gui.MenuItemText("zoom-in", "Zoom In"),
					gui.MenuItemText("zoom-out", "Zoom Out"),
					gui.MenuItemText("zoom-reset", "Reset Zoom"),
					gui.MenuSeparator(),
					gui.MenuItemText("project-panel", "Project Panel"),
					gui.MenuItemText("outline-panel", "Outline Panel"),
					gui.MenuItemText("terminal-panel", "Terminal Panel"),
					gui.MenuSeparator(),
					gui.MenuItemText("full-screen", "Enter Full Screen"),
				},
			},
			{
				ID:   "go",
				Text: "Go",
				Submenu: []gui.MenuItemCfg{
					gui.MenuItemText("go-back", "Back"),
					gui.MenuItemText("go-forward", "Forward"),
					gui.MenuSeparator(),
					gui.MenuItemText("go-definition", "Go to Definition"),
					gui.MenuItemText("go-declaration", "Go to Declaration"),
					gui.MenuItemText("go-to-moon-alice", "Go to the Moon Alice"),
				},
			},
			{
				ID:   "window",
				Text: "Window",
				Submenu: []gui.MenuItemCfg{
					gui.MenuItemText("window-fill", "Fill"),
					gui.MenuItemText("window-center", "Center"),
					gui.MenuSeparator(),
					gui.MenuSubmenu("window-move", "Move & Resize", []gui.MenuItemCfg{
						gui.MenuSubtitle("Halves"),
						gui.MenuItemText("half-left", "Left"),
						gui.MenuItemText("half-top", "Top"),
						gui.MenuItemText("half-right", "Right"),
						gui.MenuItemText("half-bottom", "Bottom"),
						gui.MenuSeparator(),
						gui.MenuSubtitle("Quarters"),
						gui.MenuItemText("quarter-top-left", "Top Left"),
						gui.MenuItemText("quarter-top-right", "Top Right"),
						gui.MenuItemText("quarter-bottom-left", "Bottom Left"),
						gui.MenuItemText("quarter-bottom-right", "Bottom Right"),
					}),
					gui.MenuItemText("window-full-screen-tile", "Full Screen Tile"),
				},
			},
			{
				ID:   "help",
				Text: "Help",
				Submenu: []gui.MenuItemCfg{
					{
						ID:      "search",
						Padding: gui.NoPadding,
						CustomView: gui.Input(gui.InputCfg{
							Text:             app.MenuSearchText,
							ID:               "showcase_menu_search",
							Width:            100,
							MinWidth:         100,
							MaxWidth:         100,
							Sizing:           gui.FixedFill,
							Placeholder:      "Search",
							Padding:          gui.NewPadding(fieldPad.Top, fieldPad.Right, fieldPad.Bottom, fieldPad.Left),
							Radius:           gui.NoRadius,
							SizeBorder:       gui.NoBorder,
							TextStyle:        th.TextStyleDef,
							PlaceholderStyle: th.TextStyleDef,
							OnTextChanged: func(s string, ctx gui.EventCtx) {
								appState(ctx.Window).MenuSearchText = s
							},
						}),
					},
					gui.MenuSeparator(),
					gui.MenuItemText("help-me", "Help"),
				},
			},
		},
		Action: func(id string, ctx gui.EventCtx) {
			ctx.Window.Toast(gui.ToastCfg{Title: "Menu", Body: "Action: " + id})
		},
	})
}

func demoCommandPalette(w *gui.Window) gui.View {
	// Deferred: the button closes over the palette's effective ID,
	// which is only known inside GenerateLayout under the detail
	// panel's scope. Resolving in the factory body (or via
	// ctx.EffID from the sibling button) keys the wrong state slot
	// and the toggle silently misses.
	return commandPaletteDemoView{}
}

// commandPaletteDemoView defers the demo build to generation time so
// w.EffID joins "cmd-palette" against the enclosing panel scope.
// The OnClick handler closes over that resolved key, which stays
// valid while the ancestor IDs above it do.
type commandPaletteDemoView struct{}

func (v commandPaletteDemoView) GenerateLayout(w *gui.Window) gui.Layout {
	t := gui.CurrentTheme()
	app := appState(w)

	id := w.EffID("cmd-palette")

	return gui.GenerateViewLayout(gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Spacing: gui.SpacingMedium,
		Padding: gui.NoPadding,
		Content: []gui.View{
			// The button and the palette share a no-spacing column: the card
			// opens at the palette's spot, so any gap between the two is the
			// column's spacing. With none, the card touches the button.
			gui.Column(gui.ContainerCfg{
				Sizing:     gui.FillFit,
				Spacing:    gui.NoSpacing,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Content: []gui.View{
					gui.Button(gui.ButtonCfg{
						ID: "btn-palette",
						Content: []gui.View{
							gui.Text(gui.TextCfg{Text: "Open Command Palette", TextStyle: t.TextStyleBody}),
						},
						OnClick: func(ctx gui.EventCtx) {
							gui.CommandPaletteToggle(id, ctx.Window)
						},
					}),
					gui.CommandPalette(gui.CommandPaletteCfg{
						ID:          id,
						Placeholder: "Type a command...",
						Items: []gui.CommandPaletteItem{
							{ID: "new-file", Label: "New File", Icon: gui.IconPlus, Group: "File"},
							{ID: "open-file", Label: "Open File", Icon: gui.IconBook, Group: "File"},
							{ID: "save", Label: "Save", Icon: gui.IconDownload, Group: "File"},
							{ID: "toggle-theme", Label: "Toggle Theme", Icon: gui.IconMoon, Group: "View"},
							{ID: "search", Label: "Search", Icon: gui.IconSearch, Group: "Edit"},
						},
						OnAction: func(id string, ctx gui.EventCtx) {
							appState(ctx.Window).PaletteAction = id
						},
					}),
				},
			}),
			gui.Text(gui.TextCfg{
				Text:      "Last action: " + app.PaletteAction,
				TextStyle: t.TextStyleBody,
			}),
		},
	}), w)
}
