package main

import (
	"slices"
	"strconv"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
)

// draft is the order in the dialog, as the user typed it.
type draft struct {
	customer string
	coffee   string
	kilos    string
	tried    bool // to save it; from then on the form shows what is wrong
}

// maxKilos is the most that one order may have.
const maxKilos = 5000

func (d draft) customerError() string {
	if strings.TrimSpace(d.customer) == "" {
		return "Who is it for?"
	}
	return ""
}

func (d draft) kilosError() string {
	n, err := strconv.Atoi(strings.TrimSpace(d.kilos))
	if err != nil || n < 1 || n > maxKilos {
		return "From 1 to " + strconv.Itoa(maxKilos)
	}
	return ""
}

func (a *App) newOrder(w *gui.Window) {
	const width = 440
	a.draft = draft{coffee: a.Stock[0].Coffee}
	w.Dialog(gui.DialogCfg{
		ID:           "new_order",
		DialogType:   gui.DialogCustom,
		FocusID:      "customer",
		CurtainColor: curtain,
		MinWidth:     gui.Some[float32](width),
		MaxWidth:     gui.Some[float32](width),
		CustomView:   func(win *gui.Window) gui.View { return newUI(win).orderForm() },
	})
}

// saveOrder adds the draft and shows it, if nothing is wrong with it.
func (a *App) saveOrder(w *gui.Window) {
	d := &a.draft
	d.tried = true
	if d.customerError() != "" || d.kilosError() != "" {
		return
	}
	kilos, _ := strconv.Atoi(strings.TrimSpace(d.kilos)) // kilosError checked it
	a.lastID++
	order := Order{
		ID:       strconv.Itoa(a.lastID),
		Customer: strings.TrimSpace(d.customer),
		City:     "New customer",
		Tags:     []string{"express"},
		Due:      5,
		Lines:    []Line{{d.coffee, kilos}},
	}
	known := slices.IndexFunc(a.Orders,
		func(o Order) bool { return strings.EqualFold(o.Customer, order.Customer) })
	if known >= 0 {
		o := a.Orders[known]
		order.Customer, order.City, order.Tags = o.Customer, o.City, o.Tags
	}
	a.Orders = slices.Insert(a.Orders, 0, order)
	a.log(actionAdd, order.title())
	w.DialogDismiss()
	a.show(pageOrders)
	a.openOrder(w, order.ID)
}

func (u *ui) orderForm() gui.View {
	a, d := u.app, &u.app.draft
	coffees := make([]string, len(a.Stock))
	for i, s := range a.Stock {
		coffees[i] = s.Coffee
	}
	coffee := gui.Select(gui.SelectCfg{
		ID:       "coffee",
		Label:    "Coffee",
		Items:    coffees,
		Selected: []string{d.coffee},
		Sizing:   gui.FillFit,
		Padding:  u.fieldPadding(),
		OnSelect: func(picked []string, _ gui.EventCtx) {
			if len(picked) > 0 {
				d.coffee = picked[0]
			}
		},
	})
	return column(gui.SpacingLarge,
		column(gui.SpacingTight,
			label("Add order", u.TextStyleTitle),
			label("It starts at the first step, To roast.", u.TextStyleSecondary)),
		u.formField("customer", "Customer", "Name of the café or shop",
			&d.customer, d.customerError()),
		gui.Row(bare(gui.ContainerCfg{
			Sizing:  gui.FillFit,
			Spacing: gui.SpacingMedium,
			Content: []gui.View{
				column(gui.NoSpacing, coffee),
				fixed(140, u.formField("kilos", "Kilos", "12", &d.kilos, d.kilosError())),
			},
		})),
		u.dialogButtons(
			u.primary("save", "", "Add order", a.saveOrder),
			u.button("cancel", "", "Cancel", (*gui.Window).DialogDismiss)))
}

// formField is an input that writes to value. Once the user tried to
// save, it shows what is wrong below.
func (u *ui) formField(id, name, hint string, value *string, wrong string) gui.View {
	c := gui.InputCfg{
		ID:              id,
		Label:           name,
		Text:            *value,
		Placeholder:     hint,
		Sizing:          gui.FillFit,
		NoMinWidthFloor: true,
		Padding:         u.fieldPadding(),
		OnTextChanged:   func(text string, _ gui.EventCtx) { *value = text },
		OnEnter:         act(u.app.saveOrder),
	}
	if wrong == "" || !u.app.draft.tried {
		return column(gui.NoSpacing, gui.Input(c))
	}
	c.Colors.Border = u.TextStyleError.Color
	c.Colors.BorderFocus = u.TextStyleError.Color
	c.A11YDescription = wrong
	return column(gui.SpacingSmall, gui.Input(c),
		label(wrong, tint(u.TextStyleBodySmall, u.TextStyleError.Color)))
}
