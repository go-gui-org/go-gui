package main

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
)

func (u *ui) reports(room float32) gui.View {
	a := u.app
	options := []string{"4 weeks", "8 weeks", "12 weeks"}
	pick := choice("weeks", "Period", strconv.Itoa(a.Weeks)+" weeks", options, false,
		func(v string, _ *gui.Window) { a.Weeks = 4 * (slices.Index(options, v) + 1) })

	width := room
	if room >= twoCards {
		width = (room - u.SpacingLarge) / 2
	}
	return u.scroll(room,
		row(gui.NoSpacing, pick, space()),
		u.figures(room),
		gui.Column(u.weeksCard(room, 190, a.Weeks)),
		u.cardPair(room, u.coffeesCard(width), u.daysCard(width, a.Weeks)))
}

// figures are the totals of the period, each on a card.
func (u *ui) figures(room float32) gui.View {
	a := u.app
	roasted := sumOfLast(weeksRoasted, a.Weeks)
	open := 0
	for _, o := range a.Orders {
		if o.Status != Shipped {
			open += o.kilos()
		}
	}
	period := "in " + strconv.Itoa(a.Weeks) + " weeks"
	figure := func(kilos int, name, sub string) gui.View {
		return gui.Column(u.card(u.inset(gui.SpacingTight,
			label(kg(kilos), u.TextStyleDisplay),
			cut(name, u.TextStyleBody),
			cut(sub, u.quiet))))
	}
	cards := []gui.View{
		figure(roasted, "Roasted", period),
		figure(sumOfLast(weeksShipped, a.Weeks), "Shipped", period),
		figure(roasted/a.Weeks, "Per week", "roasted on average"),
		figure(open, "Still to ship", "from open orders"),
	}
	if room >= twoCards {
		return row(gui.SpacingLarge, cards...)
	}
	return column(gui.SpacingLarge,
		row(gui.SpacingLarge, cards[:2]...), row(gui.SpacingLarge, cards[2:]...))
}

func sumOfLast(values []int, n int) int {
	sum := 0
	for _, v := range values[len(values)-n:] {
		sum += v
	}
	return sum
}

// coffeesCard ranks the coffees by the kilos in all orders.
func (u *ui) coffeesCard(width float32) gui.ContainerCfg {
	const nameWidth, kiloWidth = 92, 52
	kilos := map[string]int{}
	most := 1
	for _, o := range u.app.Orders {
		for _, l := range o.Lines {
			kilos[l.Coffee] += l.Kilos
			most = max(most, kilos[l.Coffee])
		}
	}
	names := slices.SortedFunc(maps.Keys(kilos), func(a, b string) int {
		return cmp.Or(cmp.Compare(kilos[b], kilos[a]), cmp.Compare(a, b))
	})
	bar := width - 2*u.PaddingMedium.Left - nameWidth - kiloWidth - 2*u.SpacingMedium
	bars := make([]gui.View, len(names))
	for i, name := range names {
		n := kilos[name]
		bars[i] = row(gui.SpacingMedium,
			fixed(nameWidth, cut(name, u.TextStyleBodySmall)),
			u.meter(name, bar, float32(n)/float32(most), u.chart1),
			fixed(kiloWidth, space(), label(kg(n), u.TextStyleBodySmall)))
	}
	return u.sheet("Ordered coffees", nil, u.inset(gui.SpacingLarge, bars...))
}

// daysCard shows on which days of the week how much was roasted.
func (u *ui) daysCard(width float32, weeks int) gui.ContainerCfg {
	const nameWidth, boxHeight, apart, weekHeight = 40, 22, 3, 18
	shade := func(kilos int) gui.Color {
		if kilos == 0 {
			return u.ColorActive
		}
		return u.chart1.WithOpacity(min(1, 0.16+float32(kilos)/85)).Over(u.ColorPanel)
	}
	inner := width - 2*u.PaddingMedium.Left
	slot := (inner - nameWidth) / float32(weeks)
	var views []gui.View
	totals := make([]string, len(weekdays))
	for day, name := range weekdays {
		total := 0
		y := float32(day * (boxHeight + apart))
		views = append(views, at(0, y, gui.Row(line(gui.ContainerCfg{
			Height:  boxHeight,
			Sizing:  gui.FitFixed,
			Content: []gui.View{label(name, u.quiet)},
		}))))
		for i := range weeks {
			kilos := roastedOn(len(weeksRoasted)-weeks+i, day)
			total += kilos
			views = append(views, at(nameWidth+slot*float32(i), y,
				block(slot-apart, boxHeight, shade(kilos))))
		}
		totals[day] = name + ": " + kg(total)
	}
	every := 1 // week has a name; in a narrow card each second one
	if slot < 30 {
		every = 2
	}
	bottom := float32(len(weekdays) * (boxHeight + apart))
	for i := 0; i < weeks; i += every {
		views = append(views, at(nameWidth+slot*float32(i), bottom,
			centered(slot-apart, weekHeight, label(weekName(weeks, i), u.quiet))))
	}
	scale := []gui.View{label("Less", u.quiet)}
	for _, kilos := range []int{0, 15, 35, 55, 72} {
		scale = append(scale, block(12, 12, shade(kilos)))
	}
	scale = append(scale, label("More", u.quiet))
	return u.sheet("Roasting days", hug(gui.SpacingTight, scale...),
		u.inset(gui.NoSpacing, gui.Canvas(bare(gui.ContainerCfg{
			Width:    inner,
			Height:   bottom + weekHeight,
			A11YRole: gui.AccessRoleImage,
			A11YCfg: gui.A11YCfg{
				A11YLabel: "Kilos per weekday", A11YDescription: strings.Join(totals, "; "),
			},
			Sizing:  gui.FixedFixed,
			Content: views,
		}))))
}
