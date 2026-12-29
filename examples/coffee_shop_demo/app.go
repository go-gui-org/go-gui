package main

import (
	"slices"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
)

// App is the window state.
type App struct {
	Orders []Order
	Stock  []Stock
	Log    []Entry // the newest first

	Page       string                // ID of a page
	Lists      map[string]*listState // by the ID of the page
	Weeks      int                   // that the reports show
	Dark       bool
	Compact    bool // rows of all tables
	NarrowNav  bool // the sidebar shows only icons
	past       []string
	ahead      []string
	navCursor  string // the page that the arrow keys are at in the sidebar
	menuCursor int    // the item that they are at in the open menu
	draft      draft
	lastID     int // of an order; a canceled one does not give its number back
}

func newApp(dark bool) *App {
	a := &App{
		Page:      pageDashboard,
		Lists:     map[string]*listState{},
		Weeks:     len(weeksRoasted),
		Dark:      dark,
		navCursor: pageDashboard,
	}
	a.resetData()
	for _, p := range pages {
		a.Lists[p.id] = newListState()
	}
	return a
}

func (a *App) resetData() {
	a.Orders, a.Stock, a.Log = sampleOrders(), sampleStock(), sampleLog()
	a.lastID = lastSampleID
	for _, st := range a.Lists {
		st.Opened, st.cursor = "", ""
		clear(st.Picked)
	}
}

// goTo opens a page and remembers the way back.
func (a *App) goTo(page string) {
	if page == a.Page {
		return
	}
	a.past, a.ahead = append(a.past, a.Page), nil
	a.Page, a.navCursor = page, page
}

func (a *App) back()    { a.step(&a.past, &a.ahead) }
func (a *App) forward() { a.step(&a.ahead, &a.past) }

// step moves the current page to one history and takes the next page
// from the other.
func (a *App) step(from, to *[]string) {
	last := len(*from) - 1
	if last < 0 {
		return
	}
	*to = append(*to, a.Page)
	a.Page, a.navCursor = (*from)[last], (*from)[last]
	*from = (*from)[:last]
}

// show opens a list page with only these names in its filter.
func (a *App) show(page string, filter ...string) {
	st := a.Lists[page]
	st.Search, st.Opened = "", ""
	clear(st.Filter)
	for _, name := range filter {
		st.Filter[name] = true
	}
	a.goTo(page)
}

func (a *App) log(action, subject string) {
	number := 1
	if len(a.Log) > 0 {
		number = a.Log[0].Number + 1
	}
	a.Log = slices.Insert(a.Log, 0, Entry{
		Number: number, Action: action, Subject: subject, User: "Mira",
	})
}

// advance moves the orders with these IDs one step on.
func (a *App) advance(w *gui.Window, ids ...string) {
	actions := [...]string{ToRoast: actionRoast, ToPack: actionPack, Ready: actionShip}
	var customers []string
	for i := range a.Orders {
		o := &a.Orders[i]
		if o.Status == Shipped || !slices.Contains(ids, o.ID) {
			continue
		}
		a.log(actions[o.Status], o.title())
		o.Status++
		customers = append(customers, o.Customer)
	}
	if len(customers) == 0 {
		return
	}
	w.Toast(gui.ToastCfg{
		Title:    plural(len(customers), "order", "orders") + " moved on",
		Body:     strings.Join(customers[:min(3, len(customers))], ", "),
		Severity: gui.ToastSuccess,
	})
}

// cancel asks first, then removes an order.
func (a *App) cancel(w *gui.Window, id string) {
	i := slices.IndexFunc(a.Orders, func(o Order) bool { return o.ID == id })
	if i < 0 {
		return
	}
	order := a.Orders[i]
	ask(w, question{
		title: "Cancel order #" + id + "?",
		text:  order.Customer + " ordered " + kg(order.kilos()) + ". This cannot be undone.",
		no:    "Keep order",
		yes:   "Cancel order",
		do: func(win *gui.Window) {
			a.Orders = slices.DeleteFunc(a.Orders, func(o Order) bool { return o.ID == id })
			st := a.Lists[pageOrders]
			delete(st.Picked, id)
			if st.Opened == id {
				st.Opened = ""
			}
			a.log(actionCancel, order.title())
			a.focusTable(win)
		},
	})
}

// refill fills up these coffees, or all of them.
func (a *App) refill(w *gui.Window, coffees ...string) {
	for i := range a.Stock {
		s := &a.Stock[i]
		if len(coffees) == 0 || slices.Contains(coffees, s.Coffee) {
			s.Kilos = s.Full
		}
	}
	what := "All coffees"
	if len(coffees) > 0 {
		what = strings.Join(coffees, ", ")
	}
	a.log(actionRefill, what)
	w.Toast(gui.ToastCfg{
		Title: "Stock is full again", Body: what, Severity: gui.ToastSuccess,
	})
}

// focusTable moves the focus to the table of the page. It is for controls
// that go away with their own click.
func (a *App) focusTable(w *gui.Window) {
	w.SetFocus(gui.ScopeID("page_"+a.Page, a.Page))
}
