package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
)

// twoCards is the room from which two cards stand next to each other.
const twoCards = 680

func (u *ui) dashboard(room float32) gui.View {
	width, height := room, float32(180)
	if room >= twoCards {
		width, height = (room-u.SpacingLarge)/2, 217
	}
	return u.scroll(room,
		gui.Column(u.statusCard(room)),
		gui.Column(u.attentionCard()),
		u.cardPair(room, u.weeksCard(width, height, 6), u.recentCard()))
}

// statusCard shows how many orders are at each step. A click shows them.
func (u *ui) statusCard(room float32) gui.ContainerCfg {
	a := u.app
	var counts [len(statusNames)]int
	for _, o := range a.Orders {
		counts[o.Status]++
	}
	parts := 0
	for _, n := range counts {
		if n > 0 {
			parts++
		}
	}
	inner := room - 2*u.PaddingMedium.Left - float32(max(0, parts-1))*u.SpacingTight
	colors := u.statusColors()
	var bar, legend []gui.View
	for i, n := range counts {
		if n == 0 {
			continue
		}
		name := statusNames[i]
		text := strconv.Itoa(n) + " " + name
		show := act(func(*gui.Window) { a.show(pageOrders, name) })
		bar = append(bar, gui.Row(bare(gui.ContainerCfg{
			ID:      "bar_" + name,
			Width:   inner * float32(n) / float32(len(a.Orders)),
			Height:  16,
			Sizing:  gui.FixedFixed,
			Color:   colors[i],
			Radius:  gui.RadiusPx(u.RadiusSmall / 2),
			OnClick: show, // the button in the legend does it for the keyboard
		})))
		legend = append(legend, gui.Button(gui.ButtonCfg{
			ID:      "legend_" + name,
			A11YCfg: gui.A11YCfg{A11YLabel: text},
			Variant: gui.ButtonGhost,
			Height:  28,
			Sizing:  gui.FitFixed,
			Padding: gui.PadVH(0, u.PaddingSmall.Left),
			Content: []gui.View{hug(gui.SpacingSmall,
				dot(colors[i]),
				label(strconv.Itoa(n), u.TextStyleTitleSmall),
				label(name, u.TextStyleBody))},
			OnClick: show,
		}))
	}
	hint := "Click to show these orders"
	if len(a.Orders) == 0 {
		hint = "Add one to start"
	}
	return u.card(u.inset(gui.SpacingMedium,
		row(gui.NoSpacing,
			label(plural(len(a.Orders), "order", "orders"), u.TextStyleTitleSmall),
			space(), label(hint, u.quiet)),
		row(gui.SpacingTight, bar...),
		outdent(u.PaddingSmall.Left, 0, hug(gui.SpacingTight, legend...))))
}

// attentionCard lists what waits for someone, the most urgent first.
func (u *ui) attentionCard() gui.ContainerCfg {
	a := u.app
	var late, ready []Order
	for _, o := range a.Orders {
		if o.late() {
			late = append(late, o)
		}
		if o.Status == Ready {
			ready = append(ready, o)
		}
	}
	var low []string
	for _, s := range a.Stock {
		if s.level() != InStock {
			low = append(low, s.Coffee+" ("+kg(s.Kilos)+")")
		}
	}

	var parts []gui.View
	if n := len(late); n > 0 {
		names := make([]string, n)
		for i, o := range late {
			names[i] = o.Customer + ", due " + strings.ToLower(dueText(o.Due))
		}
		parts = append(parts, u.todo(iconWarn, toneBad,
			plural(n, "order is late", "orders are late"), names,
			u.endLink("view_late", "View", "View what is late", func(w *gui.Window) {
				a.show(pageOrders, ToRoast.String(), ToPack.String(), Ready.String())
				a.Lists[pageOrders].Sort, a.Lists[pageOrders].SortDown = "due", false
				if n == 1 {
					a.openOrder(w, late[0].ID)
				}
			})))
	}
	if n := len(ready); n > 0 {
		names, ids := make([]string, n), make([]string, n)
		for i, o := range ready {
			names[i], ids[i] = o.Customer, o.ID
		}
		parts = append(parts, u.todo(iconShip, toneGood,
			plural(n, "order is ready to ship", "orders are ready to ship"), names,
			gui.Button(u.primary("ship_ready", "", "Ship "+plural(n, "order", "orders"),
				func(w *gui.Window) { a.advance(w, ids...) }))))
	}
	if n := len(low); n > 0 {
		parts = append(parts, u.todo(iconStock, toneWarn,
			plural(n, "coffee runs low", "coffees run low"), low,
			u.endLink("view_low", "View", "View the coffees that run low", func(*gui.Window) {
				a.show(pageStock, RunningLow.String(), SoldOut.String())
			})))
	}
	if len(parts) == 0 {
		return u.sheet("Attention", nil, u.todo(iconCheck, toneGood, "All done",
			[]string{"Nothing is late, waits for shipping or runs low."},
			u.endLink("view_orders", "View", "View all orders", func(*gui.Window) { a.show(pageOrders) })))
	}
	return u.sheet("Attention", u.badge(strconv.Itoa(len(parts)), toneNone), parts...)
}

func (u *ui) todo(path string, t tone, title string, names []string, action gui.View) gui.View {
	return u.listRow(64,
		u.tile(path, 36, t), u.twoLines(title, strings.Join(names, ", ")), action)
}

// endLink ends a row or the head of a card. name says where it leads, for
// assistive technology.
func (u *ui) endLink(id, text, name string, do func(*gui.Window)) gui.View {
	c := trail(u.link(id, "", text, do), iconRight, u.TextStyleLink.Color)
	c.A11YLabel = name
	return outdent(0, u.PaddingSmall.Right, gui.Button(c))
}

func (u *ui) recentCard() gui.ContainerCfg {
	a := u.app
	var parts []gui.View
	for _, e := range a.Log[:min(5, len(a.Log))] {
		parts = append(parts, u.listRow(60,
			u.entryTile(e),
			column(gui.SpacingTight,
				row(gui.SpacingSmall,
					label(e.Action, u.TextStyleTitleSmall),
					cut(e.Subject, u.TextStyleSecondary)),
				cut(ago(e.Minutes)+", "+e.User, u.quiet)),
			u.entryBadge(e)))
	}
	all := u.endLink("all_activity", "Activity", "View all activity",
		func(*gui.Window) { a.show(pageActivity) })
	return u.sheet("Recent activity", all, parts...)
}

// weeksCard is a chart of the last weeks: shipped next to roasted.
// width is that of the card, height that of the plot.
func (u *ui) weeksCard(width, height float32, weeks int) gui.ContainerCfg {
	const (
		most      = 400 // kilos at the top of the axis
		lineBox   = 20  // height of the labels
		axisWidth = 36
	)
	roasted := weeksRoasted[len(weeksRoasted)-weeks:]
	shipped := weeksShipped[len(weeksShipped)-weeks:]
	inner := width - 2*u.PaddingMedium.Left
	plot := inner - axisWidth
	base := height + lineBox/2
	scale := height / most

	var views []gui.View
	for _, kilos := range []int{0, most / 2, most} {
		y := base - float32(kilos)*scale
		views = append(views,
			at(0, y-lineBox/2, gui.Row(line(gui.ContainerCfg{
				Width:   axisWidth - u.SpacingSmall,
				Height:  lineBox,
				Sizing:  gui.FixedFixed,
				HAlign:  gui.HAlignRight,
				Content: []gui.View{label(strconv.Itoa(kilos), u.quiet)},
			}))),
			at(axisWidth, y, gui.Separator(gui.SeparatorCfg{Length: plot})))
	}
	slot := plot / float32(weeks)
	bar := min(14, slot*0.32)
	values := make([]string, weeks)
	for i := range weeks {
		x := axisWidth + slot*float32(i)
		low, high := float32(roasted[i])*scale, float32(shipped[i])*scale
		middle := x + slot/2
		name := weekName(weeks, i)
		values[i] = fmt.Sprintf("%s: %d kg roasted, %d kg shipped", name, roasted[i], shipped[i])
		views = append(views,
			at(middle-bar-1, base-low, block(bar, low, u.chart1)),
			at(middle+1, base-high, block(bar, high, u.chart2)),
			at(x, base+u.SpacingTight, centered(slot, lineBox, label(name, u.quiet))))
	}

	legend := []gui.View{
		hug(gui.SpacingSmall, dot(u.chart1), label("Roasted", u.TextStyleBodySmall)),
		hug(gui.SpacingSmall, dot(u.chart2), label("Shipped", u.TextStyleBodySmall)),
		space(),
	}
	if inner > 380 {
		legend = append(legend, label(values[weeks-1], u.quiet))
	}
	return u.sheet("Kilos per week", nil, u.inset(gui.SpacingMedium,
		row(gui.SpacingLarge, legend...),
		gui.Canvas(bare(gui.ContainerCfg{
			Width:    inner,
			Height:   base + u.SpacingTight + lineBox,
			A11YRole: gui.AccessRoleImage,
			A11YCfg: gui.A11YCfg{
				A11YLabel: "Kilos per week", A11YDescription: strings.Join(values, "; "),
			},
			Sizing:  gui.FixedFixed,
			Content: views,
		}))))
}
