package main

import (
	"slices"

	"github.com/go-gui-org/go-gui/gui"
)

// The IDs of the pages.
const (
	pageDashboard = "dashboard"
	pageOrders    = "orders"
	pageCustomers = "customers"
	pageStock     = "stock"
	pageReports   = "reports"
	pageActivity  = "activity"
	pageSettings  = "settings"
)

type page struct{ id, name, icon, group string }

// pages are in the order of the sidebar.
var pages = []page{
	{pageDashboard, "Dashboard", iconHome, ""},
	{pageOrders, "Orders", iconOrder, "Sales"},
	{pageCustomers, "Customers", iconUser, "Sales"},
	{pageStock, "Stock", iconStock, "Roastery"},
	{pageReports, "Reports", iconChart, "Roastery"},
	{pageActivity, "Activity", iconLog, "System"},
	{pageSettings, "Settings", iconSliders, "System"},
}

func pageIndex(id string) int {
	return slices.IndexFunc(pages, func(p page) bool { return p.id == id })
}

const (
	titleHeight  = 44
	navWide      = 220
	navNarrow    = 68
	navIcon      = 20
	narrowWindow = 960 // up to this width the sidebar shows only icons
	barRoom      = 18  // of the page margin, where the scrollbar is
)

// smallWindow says if the window has no room for the names in the sidebar.
func (u *ui) smallWindow() bool { return u.width <= narrowWindow }

func (u *ui) navIsNarrow() bool { return u.app.NarrowNav || u.smallWindow() }

func (u *ui) navWidth() float32 {
	if u.navIsNarrow() {
		return navNarrow
	}
	return navWide
}

func mainView(w *gui.Window) gui.View {
	u := newUI(w)
	return gui.Column(bare(gui.ContainerCfg{
		Sizing: gui.FillFill,
		Color:  u.ColorBackground,
		Radius: gui.NoRadius,
		Content: []gui.View{
			u.titleBar(),
			rule(),
			gui.Row(bare(gui.ContainerCfg{
				Sizing:  gui.FillFill,
				Content: []gui.View{u.sidebar(), u.page()},
			})),
		},
	}))
}

// titleBar stands in for the title bar of the OS, which the window hides.
func (u *ui) titleBar() gui.View {
	const height = titleHeight - 1
	a, area := u.app, u.w.TitlebarArea()
	title := label("Roastery · Bristol", u.quiet.Bold())
	tools := hug(gui.NoSpacing,
		u.titleTool("nav_toggle", iconSidebar, "Show or hide the names in the sidebar", !u.smallWindow(),
			func(*gui.Window) { a.NarrowNav = !a.NarrowNav }),
		u.titleTool("back", iconLeft, "Back", len(a.past) > 0,
			func(*gui.Window) { a.back() }),
		u.titleTool("forward", iconRight, "Forward", len(a.ahead) > 0,
			func(*gui.Window) { a.forward() }))
	views := []gui.View{
		at(0, 0, centered(u.width, height, title)),
		at(area.LeadingInset+u.SpacingSmall, 0, gui.Row(line(gui.ContainerCfg{
			Height: height, Sizing: gui.FitFixed, Content: []gui.View{tools},
		}))),
	}
	if area.Height > 0 && !area.NativeControls {
		views = append(views, at(0, 0, gui.Row(line(gui.ContainerCfg{
			Width:   u.width,
			Height:  height,
			Sizing:  gui.FixedFixed,
			HAlign:  gui.HAlignRight,
			Content: []gui.View{gui.WindowControls(u.w)},
		}))))
	}
	return gui.Canvas(bare(gui.ContainerCfg{
		ID:          "title_bar",
		Height:      height,
		Sizing:      gui.FillFixed,
		Color:       u.navFill,
		Radius:      gui.NoRadius,
		OnMouseDown: act((*gui.Window).StartWindowDrag),
		Content:     views,
	}))
}

func (u *ui) titleTool(id, path, name string, enabled bool, do func(*gui.Window)) gui.View {
	c := u.ghostIcon(id, path, name, 28, do)
	c.Colors.Hover = u.navHover
	c.Disabled = !enabled
	fg := u.TextStyleBody.Color
	if !enabled {
		fg = u.neutral
	}
	c.Content = []gui.View{icon(path, navIcon, fg)}
	return u.tip(name, gui.Button(c))
}

// sidebar has one Tab stop for all pages; the arrow keys move in it.
func (u *ui) sidebar() gui.View {
	pageList := gui.Interactive("nav", func(s gui.InteractionState) gui.View {
		a := u.app
		views := []gui.View{u.brand()}
		group := ""
		for _, p := range pages {
			if p.group != group {
				group = p.group
				views = append(views, u.navGroup(group))
			}
			views = append(views, u.navEntry(p, s.FocusVisible && a.navCursor == p.id))
		}
		return gui.Column(bare(gui.ContainerCfg{
			ID:         "nav",
			Focusable:  true,
			Scrollable: true, // in a low window
			ScrollMode: gui.ScrollVerticalOnly,
			Sizing:     gui.FillFill,
			Radius:     gui.NoRadius,
			A11YRole:   gui.AccessRoleList,
			A11YCfg:    gui.A11YCfg{A11YLabel: "Pages"},
			OnKeyDown:  a.onNavKey,
			Content:    views,
		}))
	})
	return gui.Column(bare(gui.ContainerCfg{
		Width:   u.navWidth(),
		Sizing:  gui.FixedFill,
		Color:   u.navFill,
		Radius:  gui.NoRadius,
		Padding: gui.NewPadding(u.PaddingLarge.Top, 0, 0, 0),
		Content: []gui.View{pageList, rule(), u.person()},
	}))
}

func (u *ui) brand() gui.View {
	views := []gui.View{centered(28, 28, logo(26, u.chart1, u.navFill))}
	if !u.navIsNarrow() {
		views = append(views, column(gui.NoSpacing,
			label("Roastery", u.TextStyleTitle), label("Demo", u.quiet)))
	}
	side := (navNarrow - 28) / 2
	return gui.Row(line(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Padding: gui.NewPadding(0, 0, u.PaddingMedium.Bottom, float32(side)),
		Spacing: gui.SpacingSmall,
		Content: views,
	}))
}

// navGroup is a heading, or a rule where there is no room for one.
func (u *ui) navGroup(name string) gui.View {
	if u.navIsNarrow() {
		return gui.Separator(gui.SeparatorCfg{Inset: gui.PadVH(u.PaddingSmall.Top, 0)})
	}
	return gui.Row(line(gui.ContainerCfg{
		Sizing: gui.FillFit,
		Padding: gui.NewPadding(
			u.PaddingMedium.Top, 0, u.SpacingTight, u.PaddingLarge.Left),
		Content: []gui.View{label(name, u.quiet)},
	}))
}

func (u *ui) navEntry(p page, cursor bool) gui.View {
	a, side := u.app, u.SpacingMedium
	style := u.TextStyleBody
	c := line(gui.ContainerCfg{
		ID:       "nav_" + p.id,
		Height:   controlHeight,
		Sizing:   gui.FillFixed,
		Padding:  gui.PadVH(0, (navNarrow-navIcon)/2-side),
		Spacing:  gui.SpacingSmall,
		Radius:   gui.RadiusMedium,
		Hover:    gui.HoverStyle{Color: u.navHover},
		A11YRole: gui.AccessRoleListItem,
		A11YCfg:  gui.A11YCfg{A11YLabel: p.name},
		OnClick:  act(func(*gui.Window) { a.goTo(p.id) }),
	})
	if a.Page == p.id {
		style.Color = u.TextStyleLink.Color
		c.Color = u.ColorAccentSubtle
		c.ColorBorder = edge(style.Color)
		c.SizeBorder = gui.BorderThin
		c.Hover = gui.HoverStyle{}
		c.A11YState = gui.AccessStateSelected
	}
	if cursor {
		c.ColorBorder = u.ColorBorderFocus
		c.SizeBorder = gui.BorderPx(2) // ergonomics-audit:spacing — focus ring, heavier than the theme hairline
	}
	c.Content = []gui.View{icon(p.icon, navIcon, style.Color)}
	if !u.navIsNarrow() {
		c.Content = append(c.Content, label(p.name, style))
	}
	return gui.Row(bare(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Padding: gui.PadVH(0, side),
		Content: []gui.View{gui.Row(c)},
	}))
}

func (a *App) onNavKey(ctx gui.EventCtx) {
	key := ctx.Event.KeyCode
	if i, ok := moveCursor(key, pageIndex(a.navCursor), len(pages)); ok {
		a.navCursor = pages[i].id
		ctx.Window.ScrollToView(gui.ScopeID(ctx.Window.FocusID(), "nav_"+a.navCursor))
	} else if key == gui.KeyEnter || key == gui.KeySpace {
		a.goTo(a.navCursor)
	} else {
		return
	}
	ctx.Consume()
}

// person is the entry at the foot of the sidebar, with its menu.
func (u *ui) person() gui.View {
	const height, face = 48, 32
	a := u.app
	accent, area := u.tone(toneAccent)
	views := []gui.View{gui.Row(line(gui.ContainerCfg{
		Width:   face,
		Height:  face,
		Sizing:  gui.FixedFixed,
		Color:   area,
		Radius:  gui.RadiusPx(face / 2),
		HAlign:  gui.HAlignCenter,
		Content: []gui.View{label("MK", tint(u.TextStyleCaption.Bold(), accent))},
	}))}
	if !u.navIsNarrow() {
		views = append(views,
			column(gui.SpacingTight,
				label("Mira Kern", u.TextStyleTitleSmall),
				row(gui.SpacingSmall, dot(u.ColorSuccess), label("Bristol", u.quiet))),
			icon(iconUpDown, iconSizeSmall, u.TextStyleSecondary.Color))
	}
	side := u.SpacingTight
	return gui.Row(bare(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Padding: gui.PadVH(u.PaddingSmall.Top, side),
		Content: []gui.View{u.menu(menuCfg{
			id:        "person",
			placement: gui.PlacementTopStart,
			trigger: gui.ButtonCfg{
				A11YCfg: gui.A11YCfg{A11YLabel: "Mira Kern, Bristol"},
				Variant: gui.ButtonGhost,
				Width:   u.navWidth() - 2*side,
				Height:  height,
				Sizing:  gui.FixedFixed,
				Padding: gui.PadVH(0, (navNarrow-face)/2-side),
				Colors:  gui.ColorSet{Hover: u.navHover},
				Content: []gui.View{row(gui.SpacingSmall, views...)},
			},
			items: a.personItems,
		})},
	}))
}

func (a *App) personItems() []menuItem {
	look := func(id, path, name string, dark bool) menuItem {
		return menuItem{
			id: id, icon: path, label: name, checked: a.Dark == dark,
			do: func(w *gui.Window) {
				a.Dark = dark
				applyTheme(w)
			},
		}
	}
	return []menuItem{
		{label: "Look", heading: true},
		look("light", iconSun, "Light", false),
		look("dark", iconMoon, "Dark", true),
		{
			id: "settings", icon: iconSliders, label: "Settings", ruleAbove: true,
			do: func(*gui.Window) { a.goTo(pageSettings) },
		},
	}
}

// room is the width that a page has for its content.
func (u *ui) room() float32 { return u.width - u.navWidth() - 2*u.PaddingLarge.Left }

// page is the heading with its actions, and what the page shows.
func (u *ui) page() gui.View {
	a, margin := u.app, u.PaddingLarge.Left
	head := []gui.View{label(pages[pageIndex(a.Page)].name, u.TextStyleDisplay), space()}
	if action := u.pageAction(); action != nil {
		head = append(head, action)
	}
	return gui.Column(bare(gui.ContainerCfg{
		ID:      "page_" + a.Page,
		Sizing:  gui.FillFill,
		Padding: gui.NewPadding(margin, margin-barRoom, 0, margin),
		Spacing: gui.SpacingLarge,
		Content: []gui.View{
			gui.Row(line(gui.ContainerCfg{
				Height:  controlHeight,
				Sizing:  gui.FillFixed,
				Padding: gui.NewPadding(0, barRoom, 0, 0),
				Content: head,
			})),
			u.pageBody(u.room()),
		},
	}))
}

func (u *ui) pageBody(room float32) gui.View {
	switch u.app.Page {
	case pageOrders:
		return u.orders(room)
	case pageCustomers:
		return u.customers(room)
	case pageStock:
		return u.stock(room)
	case pageReports:
		return u.reports(room)
	case pageActivity:
		return u.activity(room)
	case pageSettings:
		return u.settings(room)
	}
	return u.dashboard(room)
}

// pageAction is the button next to the heading, or nil.
func (u *ui) pageAction() gui.View {
	a := u.app
	refillAll := func(w *gui.Window) { a.refill(w) }
	switch a.Page {
	case pageDashboard:
		return u.menu(menuCfg{
			id:        "add",
			placement: gui.PlacementBottomEnd,
			trigger: trail(u.button("", iconPlus, "Add", nil),
				iconDown, u.TextStyleBody.Color),
			items: func() []menuItem {
				return []menuItem{
					{id: "order", icon: iconOrder, label: "Order…", do: a.newOrder},
					{id: "stock", icon: iconStock, label: "Refill the stock", do: refillAll},
				}
			},
		})
	case pageOrders:
		return gui.Button(u.primary("add", iconPlus, "Add order", a.newOrder))
	case pageStock:
		return gui.Button(u.button("refill", iconStock, "Refill all", refillAll))
	}
	return nil
}

// scroll is a page of cards. Cards that go on below the window fade out.
func (u *ui) scroll(room float32, cards ...gui.View) gui.View {
	// The margin below is a view, because padding would clip the cards.
	margin := gui.Row(bare(gui.ContainerCfg{
		Height: u.PaddingLarge.Bottom - u.SpacingLarge, Sizing: gui.FillFixed,
	}))
	cards = append(cards, margin)
	return gui.ViewFunc(func(w *gui.Window) gui.View {
		const fadeHeight = 32
		width := room + barRoom
		height := u.height - titleHeight - u.PaddingLarge.Top - controlHeight - u.SpacingLarge
		views := []gui.View{at(0, 0, gui.Column(bare(gui.ContainerCfg{
			ID:         "cards",
			Scrollable: true,
			ScrollMode: gui.ScrollVerticalOnly,
			Width:      width,
			Height:     height,
			Sizing:     gui.FixedFixed,
			// The top leaves room for the shadow of the first card.
			Padding: gui.NewPadding(u.SpacingTight, barRoom, 0, 0),
			Spacing: gui.SpacingLarge,
			Content: cards,
		})))}
		id := w.EffID("cards")
		overflow, known := w.ScrollOverflowY(id)
		// Nothing is known before the first layout: then the fade shows.
		if below := overflow + w.ScrollVerticalOffset(id); !known || below > u.PaddingLarge.Bottom {
			views = append(views, at(0, height-fadeHeight, gui.Row(bare(gui.ContainerCfg{
				Width:  room,
				Height: fadeHeight,
				Sizing: gui.FixedFixed,
				Radius: gui.NoRadius,
				Gradient: &gui.GradientDef{
					Direction: gui.GradientToBottom,
					Stops: []gui.GradientStop{
						{Color: u.ColorBackground.WithOpacity(0), Pos: 0},
						{Color: u.ColorBackground, Pos: 1},
					},
				},
			}))))
		}
		return gui.Canvas(bare(gui.ContainerCfg{
			Width: width, Height: height, Sizing: gui.FixedFixed, Content: views,
		}))
	})
}
