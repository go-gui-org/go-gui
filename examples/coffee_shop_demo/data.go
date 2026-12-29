package main

import (
	"slices"
	"strconv"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
)

// Status is the step an order is at.
type Status uint8

// The steps in working order.
const (
	ToRoast Status = iota
	ToPack
	Ready
	Shipped
)

var statusNames = [...]string{
	ToRoast: "To roast", ToPack: "To pack", Ready: "Ready", Shipped: "Shipped",
}

func (s Status) String() string { return statusNames[s] }

func (s Status) tone() tone {
	return [...]tone{
		ToRoast: toneWarn, ToPack: toneAccent, Ready: toneGood, Shipped: toneQuiet,
	}[s]
}

// nextStep is the label of the button that moves an order on. A shipped
// order has none.
func (s Status) nextStep() string {
	return [...]string{
		ToRoast: "Mark as roasted", ToPack: "Mark as packed", Ready: "Mark as shipped",
		Shipped: "",
	}[s]
}

// Line is one coffee of an order.
type Line struct {
	Coffee string
	Kilos  int
}

// Order is one wholesale order.
type Order struct {
	ID       string
	Customer string
	City     string
	Tags     []string // at least one
	Status   Status
	Due      int // in days from today
	Lines    []Line
}

func (o Order) title() string { return "#" + o.ID + " " + o.Customer }

func (o Order) kilos() int {
	sum := 0
	for _, l := range o.Lines {
		sum += l.Kilos
	}
	return sum
}

func (o Order) late() bool { return o.Due < 0 && o.Status != Shipped }

// Customer is a buyer with the totals of their orders.
type Customer struct {
	Name  string
	City  string
	Tags  []string
	Open  int // orders that are not shipped
	Kilos int
}

// key names the row of a customer. It must outlive each of their orders,
// and a ":" would make it a path of IDs. The escape keeps two names apart.
func (c Customer) key() string { return idEscaper.Replace(c.Name) }

var idEscaper = strings.NewReplacer("%", "%25", gui.IDSep, "%3A")

func customersOf(orders []Order) []Customer {
	var list []Customer
	for _, o := range orders {
		i := slices.IndexFunc(list, func(c Customer) bool { return c.Name == o.Customer })
		if i < 0 {
			i = len(list)
			list = append(list, Customer{Name: o.Customer, City: o.City, Tags: o.Tags})
		}
		list[i].Kilos += o.kilos()
		if o.Status != Shipped {
			list[i].Open++
		}
	}
	return list
}

// Stock is what is left of a green coffee, and what a full store holds.
type Stock struct {
	Coffee string
	Origin string
	Tags   []string // at least one
	Kilos  int
	Full   int
}

func (s Stock) share() float32 { return float32(s.Kilos) / float32(s.Full) }

// Level says how urgent a refill is.
type Level uint8

// The levels, the most urgent last.
const (
	InStock Level = iota
	RunningLow
	SoldOut
)

var levelNames = [...]string{
	InStock: "In stock", RunningLow: "Running low", SoldOut: "Sold out",
}

func (l Level) String() string { return levelNames[l] }

func (l Level) tone() tone {
	return [...]tone{InStock: toneGood, RunningLow: toneWarn, SoldOut: toneBad}[l]
}

func (s Stock) level() Level {
	switch {
	case s.Kilos == 0:
		return SoldOut
	case s.share() < 0.25:
		return RunningLow
	}
	return InStock
}

// The actions of the activity log.
const (
	actionAdd    = "Add order"
	actionRoast  = "Roast batch"
	actionPack   = "Pack order"
	actionShip   = "Ship order"
	actionCancel = "Cancel order"
	actionRefill = "Refill stock"
)

const (
	resultDone   = "Done"
	resultFailed = "Failed"
)

// Entry is a line of the activity log.
type Entry struct {
	Number  int
	Minutes int // since it happened
	Action  string
	Subject string
	User    string
	Failed  bool
}

func (e Entry) result() string {
	if e.Failed {
		return resultFailed
	}
	return resultDone
}

func (e Entry) icon() string {
	switch e.Action {
	case actionShip:
		return iconShip
	case actionRoast:
		return iconFire
	case actionCancel:
		return iconTrash
	case actionPack, actionRefill:
		return iconStock
	}
	return iconOrder
}

// orderTags are the tags of orders and customers.
var orderTags = []string{"subscription", "express", "organic", "export"}

func (u *ui) tagColor(name string) gui.Color {
	switch name {
	case "subscription", "washed":
		return u.tags.cyan
	case "organic":
		return u.tags.green
	case "natural":
		return u.tags.amber
	case "export":
		return u.tags.violet
	case "express", "decaf":
		return u.tags.red
	}
	return u.neutral
}

func kg(n int) string { return strconv.Itoa(n) + " kg" }

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

func dueText(days int) string {
	switch {
	case days < -1:
		return strconv.Itoa(-days) + " days ago"
	case days == -1:
		return "Yesterday"
	case days == 0:
		return "Today"
	case days == 1:
		return "Tomorrow"
	}
	return "In " + strconv.Itoa(days) + " days"
}

func ago(minutes int) string {
	const hour, day = 60, 24 * 60
	switch {
	case minutes < 1:
		return "Just now"
	case minutes < hour:
		return plural(minutes, "minute", "minutes") + " ago"
	case minutes < 2*day:
		return plural(minutes/hour, "hour", "hours") + " ago"
	}
	return plural(minutes/day, "day", "days") + " ago"
}
