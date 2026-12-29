package main

import (
	"slices"
	"strconv"

	"github.com/go-gui-org/go-gui/gui"
)

func (u *ui) customers(room float32) gui.View {
	a, st := u.app, u.app.Lists[pageCustomers]
	showOrders := func(w *gui.Window, name string) {
		a.show(pageOrders)
		a.Lists[pageOrders].Search = name
		a.focusTable(w)
	}
	page := listPage[Customer]{
		rows: customersOf(a.Orders),
		one:  "customer", many: "customers",
		searchText: func(c Customer) string { return c.Name + " " + c.City },
		traits:     func(c Customer) []string { return c.Tags },
		groups:     []filterGroup{{"Tags", orderTags, u.tagColor}},
		table: table[Customer]{
			id:   "customers",
			st:   st,
			key:  func(c Customer) string { return c.ID },
			name: func(c Customer) string { return c.Name },
			open: func(c Customer, w *gui.Window) { showOrders(w, c.Name) },
			menu: func(c Customer) []menuItem {
				return []menuItem{
					{
						id: "orders", icon: iconOrder, label: "Show orders",
						do: func(w *gui.Window) { showOrders(w, c.Name) },
					},
					{
						id: "add", icon: iconPlus, label: "Add order…",
						do: func(w *gui.Window) {
							a.newOrder(w)
							a.draft.customer = c.Name
						},
					},
				}
			},
		},
	}
	page.table.cols = []tableCol[Customer]{
		{
			id: "name", title: "Customer",
			cell:    func(c Customer) gui.View { return u.nameCell(c.Name, c.City, u.app.Compact) },
			compare: by(func(c Customer) string { return c.Name }),
		},
		{
			id: "tags", title: "Tags", width: 210, rank: 2,
			cell:    func(c Customer) gui.View { return u.tagRow(c.Tags, 210) },
			compare: by(func(c Customer) string { return c.Tags[0] }),
		},
		{
			id: "open", title: "Open orders", width: 110,
			cell:    func(c Customer) gui.View { return label(strconv.Itoa(c.Open), u.TextStyleBody) },
			compare: by(func(c Customer) int { return c.Open }),
		},
		{
			id: "kilos", title: "Ordered", width: 90, rank: 1,
			cell:    func(c Customer) gui.View { return label(kg(c.Kilos), u.TextStyleBody) },
			compare: by(func(c Customer) int { return c.Kilos }),
		},
	}
	return page.view(u, room, nil)
}

// nameCell is the first cell of a row; a compact row has no second line.
func (u *ui) nameCell(name, sub string, compact bool) gui.View {
	if compact {
		return cut(name, u.TextStyleTitleSmall)
	}
	return u.twoLines(name, sub)
}

func (u *ui) stock(room float32) gui.View {
	a, st := u.app, u.app.Lists[pageStock]
	page := listPage[Stock]{
		rows: a.Stock,
		one:  "coffee", many: "coffees",
		searchText: func(s Stock) string { return s.Coffee + " " + s.Origin },
		traits:     func(s Stock) []string { return []string{s.level().String()} },
		groups:     []filterGroup{{"Status", levelNames[:], u.levelColor}},
		table: table[Stock]{
			id:   "stock",
			st:   st,
			key:  func(s Stock) string { return s.Coffee },
			name: func(s Stock) string { return s.Coffee },
			menu: func(s Stock) []menuItem {
				return []menuItem{{
					id: "refill", icon: iconStock, label: "Refill",
					do: func(w *gui.Window) { a.refill(w, s.Coffee) },
				}}
			},
		},
	}
	page.table.cols = []tableCol[Stock]{
		{
			id: "coffee", title: "Coffee",
			cell:    func(s Stock) gui.View { return u.nameCell(s.Coffee, s.Origin, u.app.Compact) },
			compare: by(func(s Stock) string { return s.Coffee }),
		},
		{
			id: "tags", title: "Tags", width: 180, rank: 2,
			cell:    func(s Stock) gui.View { return u.tagRow(s.Tags, 180) },
			compare: by(func(s Stock) string { return s.Tags[0] }),
		},
		{
			id: "level", title: "Status", width: 110,
			cell: func(s Stock) gui.View {
				return u.badge(s.level().String(), s.level().tone())
			},
			compare: by(Stock.share),
		},
		{
			id: "left", title: "Left", width: 220, rank: 1,
			cell: func(s Stock) gui.View {
				c := u.ColorSuccess
				if s.level() != InStock {
					c = u.ColorWarning
				}
				text := strconv.Itoa(s.Kilos) + " of " + kg(s.Full)
				return row(gui.SpacingMedium,
					u.meter(s.Coffee, 110, s.share(), c), label(text, u.TextStyleBodySmall))
			},
			compare: by(func(s Stock) int { return s.Kilos }),
		},
	}
	return page.view(u, room, nil)
}

func (u *ui) levelColor(name string) gui.Color {
	colors := [...]gui.Color{
		InStock: u.ColorSuccess, RunningLow: u.ColorWarning, SoldOut: u.ColorError,
	}
	return colors[slices.Index(levelNames[:], name)]
}

func (u *ui) activity(room float32) gui.View {
	st := u.app.Lists[pageActivity]
	page := listPage[Entry]{
		rows: u.app.Log,
		one:  "entry", many: "entries",
		searchText: func(e Entry) string { return e.Action + " " + e.Subject + " " + e.User },
		traits:     func(e Entry) []string { return []string{e.result()} },
		groups: []filterGroup{{"Result", []string{resultDone, resultFailed},
			func(name string) gui.Color {
				if name == resultDone {
					return u.ColorSuccess
				}
				return u.ColorError
			}}},
		table: table[Entry]{
			id:   "activity",
			st:   st,
			key:  func(e Entry) string { return strconv.Itoa(e.Number) },
			name: func(e Entry) string { return e.Action + " " + e.Subject },
		},
	}
	page.table.cols = []tableCol[Entry]{
		{
			id: "action", title: "Action",
			cell: func(e Entry) gui.View {
				return row(gui.SpacingMedium,
					u.entryTile(e), u.nameCell(e.Action, e.Subject, u.app.Compact))
			},
			compare: by(func(e Entry) string { return e.Action }),
		},
		{
			id: "user", title: "By", width: 90, rank: 2,
			cell:    func(e Entry) gui.View { return label(e.User, u.TextStyleBody) },
			compare: by(func(e Entry) string { return e.User }),
		},
		{
			id: "result", title: "Result", width: 100,
			cell:    u.entryBadge,
			compare: by(Entry.result),
		},
		{
			id: "time", title: "Time", width: 130, rank: 1,
			cell:    func(e Entry) gui.View { return label(ago(e.Minutes), u.TextStyleBody) },
			compare: by(func(e Entry) int { return e.Minutes }),
		},
	}
	return page.view(u, room, nil)
}

func (u *ui) entryTile(e Entry) gui.View {
	if e.Failed {
		return u.tile(e.icon(), 32, toneBad)
	}
	return u.tile(e.icon(), 32, toneAccent)
}

func (u *ui) entryBadge(e Entry) gui.View {
	if e.Failed {
		return u.badge(e.result(), toneBad)
	}
	return u.badge(e.result(), toneGood)
}
