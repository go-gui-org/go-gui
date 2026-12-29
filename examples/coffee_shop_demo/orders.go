package main

import (
	"slices"
	"strconv"

	"github.com/go-gui-org/go-gui/gui"
)

const (
	detailWidth = 340
	// detailBeside is the room from which the details of an order stand
	// next to the list. In less room they take its place.
	detailBeside = 860
)

func (u *ui) orders(room float32) gui.View {
	a, st := u.app, u.app.Lists[pageOrders]
	i := slices.IndexFunc(a.Orders, func(o Order) bool { return o.ID == st.Opened })
	if i < 0 {
		page := u.orderList()
		return page.view(u, room, nil)
	}
	detail := u.orderDetail(a.Orders[i])
	if room >= detailBeside {
		detail.Width, detail.Sizing = detailWidth, gui.FixedFill
		page := u.orderList()
		return page.view(u, room, gui.Column(detail))
	}
	back := u.link("back_to_list", iconLeft, "Orders", a.closeOrder)
	return u.listFrame(gui.Button(back), gui.Column(detail))
}

// openOrder shows the details of an order. Where they take the place of
// the list, they take its focus too.
func (a *App) openOrder(w *gui.Window, id string) {
	a.goTo(pageOrders)
	a.Lists[pageOrders].Opened = id
	if newUIWith(w, w.Theme()).room() < detailBeside {
		a.focusDetail(w)
	} else {
		a.focusTable(w)
	}
}

func (a *App) focusDetail(w *gui.Window) {
	w.SetFocus(gui.ScopeID("page_"+pageOrders, "detail"))
}

func (a *App) closeOrder(w *gui.Window) {
	a.Lists[pageOrders].Opened = ""
	a.focusTable(w)
}

func (u *ui) orderList() listPage[Order] {
	a, st := u.app, u.app.Lists[pageOrders]
	page := listPage[Order]{
		rows: a.Orders,
		one:  "order", many: "orders",
		searchText: func(o Order) string { return o.ID + " " + o.Customer + " " + o.City },
		owner:      func(o Order) string { return o.Customer },
		traits:     func(o Order) []string { return append([]string{o.Status.String()}, o.Tags...) },
		groups: []filterGroup{
			{"Status", statusNames[:], u.statusColor},
			{"Tags", orderTags, u.tagColor},
		},
		picked: u.pickedOrders,
		table: table[Order]{
			id:       "orders",
			st:       st,
			key:      func(o Order) string { return o.ID },
			name:     Order.title,
			pickable: true,
			open:     func(o Order, w *gui.Window) { a.openOrder(w, o.ID) },
			menu:     func(o Order) []menuItem { return a.orderMenu(o) },
		},
	}
	page.table.cols = []tableCol[Order]{
		{
			id: "customer", title: "Customer",
			cell: func(o Order) gui.View {
				return u.nameCell(o.Customer, "#"+o.ID+" · "+o.City, a.Compact)
			},
			compare: by(func(o Order) string { return o.Customer }),
		},
		{
			id: "tags", title: "Tags", width: 176, rank: 3,
			cell:    func(o Order) gui.View { return u.tagRow(o.Tags, 176) },
			compare: by(func(o Order) string { return o.Tags[0] }),
		},
		{
			id: "status", title: "Status", width: 92,
			cell:    func(o Order) gui.View { return u.badge(o.Status.String(), o.Status.tone()) },
			compare: by(func(o Order) Status { return o.Status }),
		},
		{
			id: "kilos", title: "Weight", width: 70, rank: 2,
			cell:    func(o Order) gui.View { return label(kg(o.kilos()), u.TextStyleBody) },
			compare: by(Order.kilos),
		},
		{
			id: "due", title: "Due", width: 96, rank: 1,
			cell:    u.dueLabel,
			compare: by(func(o Order) int { return o.Due }),
		},
	}
	return page
}

func (u *ui) statusColor(name string) gui.Color {
	return u.statusColors()[slices.Index(statusNames[:], name)]
}

func (u *ui) statusColors() [len(statusNames)]gui.Color {
	return [...]gui.Color{
		ToRoast: u.ColorWarning, ToPack: u.chart1, Ready: u.ColorSuccess, Shipped: u.neutral,
	}
}

func (u *ui) dueLabel(o Order) gui.View {
	style := u.TextStyleBody
	if o.late() {
		style = u.TextStyleError.Bold()
	}
	return label(dueText(o.Due), style)
}

func (a *App) orderMenu(o Order) []menuItem {
	items := []menuItem{{
		id: "details", icon: iconOrder, label: "Show details",
		do: func(w *gui.Window) { a.openOrder(w, o.ID) },
	}}
	if o.Status != Shipped {
		items = append(items, menuItem{
			id: "advance", icon: iconCheck, label: o.Status.nextStep(),
			do: func(w *gui.Window) { a.advance(w, o.ID) },
		})
	}
	return append(items, menuItem{
		id: "cancel", icon: iconTrash, label: "Cancel order…", ruleAbove: true, danger: true,
		do: func(w *gui.Window) { a.cancel(w, o.ID) },
	})
}

// pickedOrders takes the place of the count while orders are picked.
func (u *ui) pickedOrders(ids []string, room float32) []gui.View {
	a, picked := u.app, u.app.Lists[pageOrders].Picked
	text := strconv.Itoa(len(ids))
	if room >= twoCards {
		text += " selected"
	}
	return []gui.View{
		label(text, u.TextStyleTitleSmall),
		gui.Button(u.button("advance_picked", iconCheck, "Next step", func(w *gui.Window) {
			a.advance(w, ids...)
			for _, id := range ids {
				delete(picked, id)
			}
			a.focusTable(w)
		})),
		gui.Button(u.ghostIcon("clear_picked", iconCross, "Clear the selection", controlHeight,
			func(w *gui.Window) {
				clear(picked)
				a.focusTable(w)
			})),
	}
}

// orderDetail is the card with everything about one order.
func (u *ui) orderDetail(o Order) gui.ContainerCfg {
	a := u.app
	head := u.inset(gui.SpacingMedium,
		row(gui.SpacingMedium,
			u.tile(iconOrder, 36, toneAccent), u.twoLines(o.Customer, o.City)),
		u.steps(o.Status))
	facts := u.inset(gui.SpacingMedium,
		u.fact("Due", u.dueLabel(o)),
		u.fact("Status", u.badge(o.Status.String(), o.Status.tone())),
		u.fact("Tags", u.tagRow(o.Tags, 210)))
	coffees := []gui.View{label("Coffees", u.TextStyleTitleSmall)}
	for _, l := range o.Lines {
		coffees = append(coffees, row(gui.SpacingSmall,
			dot(u.chart1), label(l.Coffee, u.TextStyleBody),
			space(), label(kg(l.Kilos), u.TextStyleBody)))
	}
	coffees = append(coffees, rule(),
		u.fact("Total", label(kg(o.kilos()), u.TextStyleTitleSmall)))

	drop := u.face(u.button("cancel", "", "", func(w *gui.Window) { a.cancel(w, o.ID) }),
		"", "Cancel order…", u.TextStyleError.Color)
	drop.A11YLabel = "Cancel order"
	drop.Variant, drop.Shadow = gui.ButtonGhost, nil
	foot := []gui.View{outdent(paddingButton, 0, gui.Button(drop)), space()}
	if o.Status != Shipped {
		foot = append(foot, gui.Button(u.primary("advance", "", o.Status.nextStep(),
			func(w *gui.Window) {
				a.advance(w, o.ID)
				if o.Status == Ready { // it was the last step, so the button goes
					a.focusDetail(w)
				}
			})))
	}

	body := gui.Column(bare(gui.ContainerCfg{
		ID:         "body",
		Scrollable: true,
		ScrollMode: gui.ScrollVerticalOnly,
		Sizing:     gui.FillFill,
		Radius:     gui.NoRadius,
		Content: []gui.View{
			head, rule(), facts, rule(), u.inset(gui.SpacingMedium, coffees...),
		},
	}))
	closeButton := u.ghostIcon("close", iconCross, "Close", 28, a.closeOrder)
	c := u.sheet("Order #"+o.ID, outdent(0, u.PaddingSmall.Right, gui.Button(closeButton)),
		body, u.listRow(56, foot...))
	c.ID = "detail"
	c.Sizing = gui.FillFill
	c.Focusable = true
	c.A11YRole = gui.AccessRoleGroup
	c.A11YLabel = "Order #" + o.ID
	c.OnKeyDown = func(ctx gui.EventCtx) {
		if ctx.Event.KeyCode == gui.KeyEscape {
			a.closeOrder(ctx.Window)
			ctx.Consume()
		}
	}
	return c
}

func (u *ui) fact(name string, value gui.View) gui.View {
	return row(gui.SpacingMedium, label(name, u.TextStyleSecondary), space(), value)
}

// steps shows how far an order is.
func (u *ui) steps(status Status) gui.View {
	views := make([]gui.View, len(statusNames))
	for i, name := range statusNames {
		c, style := u.track, u.quiet
		if Status(i) <= status {
			c = u.chart1
		}
		if Status(i) == status {
			style = u.TextStyleBodySmall.Bold()
		}
		bar := gui.Row(bare(gui.ContainerCfg{
			Height: 4, Sizing: gui.FillFixed, Color: c, Radius: gui.RadiusSmall,
		}))
		views[i] = column(gui.SpacingSmall, bar, label(name, style))
	}
	return row(gui.SpacingSmall, views...)
}
