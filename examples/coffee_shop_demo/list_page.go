package main

import (
	"slices"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
)

// filterGroup is a heading of the filter menu and the names below it.
type filterGroup struct {
	title string
	names []string
	color func(name string) gui.Color
}

// listPage is a table with a toolbar above it.
type listPage[T any] struct {
	table      table[T]
	rows       []T
	one, many  string           // what a row is called
	searchText func(T) string   // what the search looks at
	traits     func(T) []string // what the filter looks at
	// owner may be nil. A search for exactly one owner finds only the rows
	// of that one, not those whose name contains it.
	owner  func(T) string
	groups []filterGroup
	// picked returns the tools for the picked rows with these keys. It may
	// be nil.
	picked func(keys []string, room float32) []gui.View
}

// matching returns the rows that pass the search and the filter.
func (p *listPage[T]) matching() []T {
	st := p.table.st
	search := strings.ToLower(strings.TrimSpace(st.Search))
	found := func(r T) bool { return strings.Contains(strings.ToLower(p.searchText(r)), search) }
	if p.owner != nil {
		owned := func(r T) bool { return strings.ToLower(p.owner(r)) == search }
		if slices.ContainsFunc(p.rows, owned) {
			found = owned
		}
	}
	var rows []T
	for _, r := range p.rows {
		if found(r) &&
			passes(st.Filter, p.groups, p.traits(r)) {
			rows = append(rows, r)
		}
	}
	return rows
}

// passes says if traits hold one name of every group that has a name in
// the filter. The names of one group are alternatives.
func passes(filter map[string]bool, groups []filterGroup, traits []string) bool {
	for _, g := range groups {
		used, found := false, false
		for _, name := range g.names {
			if filter[name] {
				used = true
				found = found || slices.Contains(traits, name)
			}
		}
		if used && !found {
			return false
		}
	}
	return true
}

// view shows the page in a width of room. side is a card at the right of
// the table and may be nil.
func (p *listPage[T]) view(u *ui, room float32, side gui.View) gui.View {
	rows := p.matching()
	p.table.label = p.many
	main := func(width float32) gui.View {
		if len(rows) == 0 {
			return u.nothingFound(p.table.st, len(p.rows) == 0, p.many)
		}
		return p.table.view(u, rows, width)
	}
	var content gui.View
	if side == nil {
		content = main(room)
	} else {
		width := room - detailWidth - u.SpacingLarge
		content = gui.Row(bare(gui.ContainerCfg{
			Sizing:  gui.FillFill,
			Spacing: gui.SpacingLarge,
			Content: []gui.View{
				gui.Row(bare(gui.ContainerCfg{
					Width:   width,
					Sizing:  gui.FixedFill,
					Content: []gui.View{main(width)},
				})),
				side,
			},
		}))
	}
	views := []gui.View{p.toolbar(u, room, rows)}
	if len(p.table.st.Filter) > 0 {
		views = append(views, u.filterChips(p.table.st, p.groups))
	}
	return u.listFrame(append(views, content)...)
}

// listFrame is the area of a page that does not scroll as a whole.
func (u *ui) listFrame(views ...gui.View) gui.View {
	return gui.Column(bare(gui.ContainerCfg{
		Sizing:  gui.FillFill,
		Padding: gui.NewPadding(0, barRoom, u.PaddingLarge.Bottom, 0),
		Spacing: gui.SpacingMedium,
		Content: views,
	}))
}

// toolbar has the search, the count or the tools for the picked rows, and
// the menus for filter and display.
func (p *listPage[T]) toolbar(u *ui, room float32, rows []T) gui.View {
	st := p.table.st
	// A picked row that the filter hides stays picked, but no tool may
	// change what the user cannot see.
	var picked []string
	for _, r := range rows {
		if key := p.table.key(r); st.Picked[key] {
			picked = append(picked, key)
		}
	}
	views := []gui.View{u.search("search", st.Search, min(280, room*0.42),
		func(text string) { st.Search = text })}
	if p.picked != nil && len(picked) > 0 {
		views = append(views, p.picked(picked, room)...)
	} else {
		views = append(views, label(plural(len(rows), p.one, p.many), u.TextStyleSecondary))
	}
	views = append(views, space())
	if len(p.groups) > 0 {
		filter := u.iconButton("", iconFilter, "Filter", nil)
		if len(st.Filter) > 0 {
			filter.Color = u.ColorHover
		}
		views = append(views, u.tip("Filter", u.menu(menuCfg{
			id:        "filter",
			placement: gui.PlacementBottomEnd,
			trigger:   filter,
			items:     p.filterItems,
		})))
	}
	views = append(views, u.tip("Display", u.menu(menuCfg{
		id:        "display",
		placement: gui.PlacementBottomEnd,
		trigger:   u.iconButton("", iconSliders, "Display", nil),
		items:     func() []menuItem { return p.displayItems(u.app, u.neutral) },
	})))
	return row(gui.SpacingSmall, views...)
}

func (p *listPage[T]) filterItems() []menuItem {
	filter := p.table.st.Filter
	var items []menuItem
	for i, g := range p.groups {
		items = append(items, menuItem{label: g.title, heading: true, ruleAbove: i > 0})
		for _, name := range g.names {
			items = append(items, menuItem{
				id:        "filter_" + name,
				label:     name,
				color:     g.color(name),
				checked:   filter[name],
				staysOpen: true,
				do:        func(*gui.Window) { setIn(filter, name, !filter[name]) },
			})
		}
	}
	return items
}

func (p *listPage[T]) displayItems(a *App, c gui.Color) []menuItem {
	st := p.table.st
	items := []menuItem{
		{
			id:        "compact",
			label:     "Compact rows",
			color:     c,
			checked:   a.Compact,
			staysOpen: true,
			do:        func(*gui.Window) { a.Compact = !a.Compact },
		},
		{label: "Columns", heading: true, ruleAbove: true},
	}
	// The first column names the row, so it always shows.
	for _, col := range p.table.cols[1:] {
		items = append(items, menuItem{
			id:        "column_" + col.id,
			label:     col.title,
			color:     c,
			checked:   !st.Hidden[col.id],
			staysOpen: true,
			do:        func(*gui.Window) { setIn(st.Hidden, col.id, !st.Hidden[col.id]) },
		})
	}
	return items
}

// filterChips shows each name in the filter with a cross to remove it.
func (u *ui) filterChips(st *listState, groups []filterGroup) gui.View {
	fg := u.TextStyleLink.Color
	var views []gui.View
	for _, g := range groups {
		for _, name := range g.names {
			if !st.Filter[name] {
				continue
			}
			views = append(views, gui.Button(gui.ButtonCfg{
				ID:      "chip_" + name,
				A11YCfg: gui.A11YCfg{A11YLabel: "Remove the filter " + name},
				Height:  24,
				Sizing:  gui.FitFixed,
				Padding: gui.PadVH(0, u.PaddingSmall.Left),
				Radius:  gui.RadiusSmall,
				Colors:  gui.ColorSet{Base: u.ColorAccentSubtle, Border: edge(fg)},
				Content: []gui.View{hug(gui.SpacingSmall,
					label(name, tint(u.TextStyleBodySmall, fg)),
					icon(iconCross, iconSizeSmall, fg))},
				OnClick: act(func(*gui.Window) { delete(st.Filter, name) }),
			}))
		}
	}
	views = append(views, gui.Button(u.link("clear_filters", "", "Clear filters",
		func(w *gui.Window) {
			clear(st.Filter)
			u.app.focusTable(w)
		})))
	return gui.Wrap(bare(gui.ContainerCfg{
		Sizing: gui.FillFit, Spacing: gui.SpacingSmall, Content: views,
	}))
}

// nothingFound stands in for a table without rows. If a search or a filter
// hides them, it has a way out.
func (u *ui) nothingFound(st *listState, empty bool, many string) gui.View {
	views := []gui.View{
		u.tile(iconSearch, 44, toneQuiet),
		label("Nothing matches", u.TextStyleTitle),
		label("Try another word, or remove a filter.", u.TextStyleSecondary),
		gui.Button(u.button("clear", "", "Show everything", func(w *gui.Window) {
			st.Search = ""
			clear(st.Filter)
			u.app.focusTable(w)
		})),
	}
	if empty {
		views = []gui.View{
			u.tile(iconOrder, 44, toneQuiet),
			label("No "+many+" yet", u.TextStyleTitle),
			label("New ones show up here.", u.TextStyleSecondary),
		}
	}
	c := u.card(views...)
	c.Sizing = gui.FillFill
	c.HAlign = gui.HAlignCenter
	c.VAlign = gui.VAlignMiddle
	c.Spacing = gui.SpacingMedium
	return gui.Column(c)
}
