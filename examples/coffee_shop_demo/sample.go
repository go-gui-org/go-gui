package main

import "strconv"

// The sample data of the app. Kilos and dates are made up.

const lastSampleID = 2062

func sampleOrders() []Order {
	return []Order{
		{
			ID: "2041", Customer: "Harbour Street Café", City: "Bristol",
			Tags:   []string{"subscription", "express"},
			Status: ToPack, Due: 0,
			Lines: []Line{{"Guji", 12}, {"House blend", 24}},
		},
		{
			ID: "2042", Customer: "Nora & Finch", City: "Leeds",
			Tags:   []string{"organic"},
			Status: ToRoast, Due: 0,
			Lines: []Line{{"House blend", 18}},
		},
		{
			ID: "2043", Customer: "The Slow Press", City: "York",
			Tags:   []string{"subscription"},
			Status: ToRoast, Due: -1,
			Lines: []Line{{"Huila", 6}, {"Sidamo", 6}},
		},
		{
			ID: "2044", Customer: "Bakery Lindqvist", City: "Malmö",
			Tags:   []string{"export", "organic", "subscription"},
			Status: Ready, Due: 0,
			Lines: []Line{{"House blend", 40}},
		},
		{
			ID: "2045", Customer: "Copper Kettle", City: "Edinburgh",
			Tags:   []string{"subscription"},
			Status: Ready, Due: 1,
			Lines: []Line{{"Guji", 8}, {"Huila", 8}},
		},
		{
			ID: "2046", Customer: "Atelier Brun", City: "Lyon",
			Tags:   []string{"export", "organic"},
			Status: Ready, Due: 1,
			Lines: []Line{{"Kirinyaga", 10}},
		},
		{
			ID: "2047", Customer: "Station Coffee", City: "Leeds",
			Tags:   []string{"subscription", "express"},
			Status: Ready, Due: 2,
			Lines: []Line{{"House blend", 30}, {"Decaf", 6}},
		},
		{
			ID: "2048", Customer: "Marble Arch Deli", City: "London",
			Tags:   []string{"express"},
			Status: ToPack, Due: 1,
			Lines: []Line{{"House blend", 15}},
		},
		{
			ID: "2049", Customer: "Kiosk 48", City: "Hamburg",
			Tags:   []string{"export", "subscription"},
			Status: ToPack, Due: 2,
			Lines: []Line{{"Santos", 20}, {"Decaf", 4}},
		},
		{
			ID: "2050", Customer: "Fern & Field", City: "Bath",
			Tags:   []string{"organic", "subscription"},
			Status: ToRoast, Due: 2,
			Lines: []Line{{"Sidamo", 12}},
		},
		{
			ID: "2051", Customer: "Old Mill Roasts", City: "Cardiff",
			Tags:   []string{"subscription"},
			Status: ToRoast, Due: 3,
			Lines: []Line{{"Santos", 25}, {"House blend", 25}},
		},
		{
			ID: "2052", Customer: "Bureau", City: "Rotterdam",
			Tags:   []string{"export"},
			Status: ToRoast, Due: 3,
			Lines: []Line{{"Kirinyaga", 8}, {"Guji", 8}},
		},
		{
			ID: "2053", Customer: "Little Owl", City: "Durham",
			Tags:   []string{"organic"},
			Status: ToPack, Due: 3,
			Lines: []Line{{"Huila", 10}},
		},
		{
			ID: "2054", Customer: "Northlight Books", City: "Glasgow",
			Tags:   []string{"subscription"},
			Status: ToRoast, Due: 4,
			Lines: []Line{{"House blend", 9}},
		},
		{
			ID: "2055", Customer: "Casa Marina", City: "Porto",
			Tags:   []string{"export", "organic", "express"},
			Status: ToRoast, Due: 5,
			Lines: []Line{{"Santos", 30}},
		},
		{
			ID: "2056", Customer: "Green Door", City: "Bristol",
			Tags:   []string{"organic", "subscription"},
			Status: ToRoast, Due: 6,
			Lines: []Line{{"Sidamo", 14}, {"Decaf", 5}},
		},
		{
			ID: "2057", Customer: "Tide & Table", City: "Brighton",
			Tags:   []string{"subscription"},
			Status: Shipped, Due: -1,
			Lines: []Line{{"House blend", 22}},
		},
		{
			ID: "2058", Customer: "Elm Row Pantry", City: "Edinburgh",
			Tags:   []string{"organic"},
			Status: Shipped, Due: -1,
			Lines: []Line{{"Guji", 6}},
		},
		{
			ID: "2059", Customer: "Workshop Nine", City: "Sheffield",
			Tags:   []string{"subscription"},
			Status: Shipped, Due: -2,
			Lines: []Line{{"Santos", 16}},
		},
		{
			ID: "2060", Customer: "Café Merle", City: "Strasbourg",
			Tags:   []string{"export", "organic"},
			Status: Shipped, Due: -2,
			Lines: []Line{{"Kirinyaga", 12}, {"Huila", 6}},
		},
		{
			ID: "2061", Customer: "Paper Lantern", City: "London",
			Tags:   []string{"express", "subscription"},
			Status: Shipped, Due: -3,
			Lines: []Line{{"House blend", 28}},
		},
		{
			ID: "2062", Customer: "Quay House", City: "Liverpool",
			Tags:   []string{"subscription"},
			Status: Shipped, Due: -4,
			Lines: []Line{{"Decaf", 7}, {"House blend", 14}},
		},
	}
}

func sampleStock() []Stock {
	return []Stock{
		{"House blend", "Brazil, Ethiopia", []string{"natural", "washed"}, 320, 480},
		{"Santos", "Brazil", []string{"natural"}, 210, 300},
		{"Huila", "Colombia", []string{"washed", "organic"}, 38, 180},
		{"Sidamo", "Ethiopia", []string{"washed", "organic"}, 96, 180},
		{"Guji", "Ethiopia", []string{"natural", "organic"}, 122, 180},
		{"Kirinyaga", "Kenya", []string{"washed"}, 22, 120},
		{"Decaf", "Mexico", []string{"decaf", "organic"}, 54, 90},
		{"Geisha", "Panama", []string{"washed"}, 0, 30},
	}
}

// sampleLog has the last steps of the sample orders, and a refill that
// failed.
func sampleLog() []Entry {
	const entries, failed = 24, 7
	users := []string{"Mira", "Mira", "Jonas"}
	actions := [...]string{
		ToRoast: actionAdd, ToPack: actionRoast, Ready: actionPack, Shipped: actionShip,
	}
	orders := sampleOrders()
	var log []Entry
	for i := 0; len(log) < entries; i++ {
		n := len(log)
		e := Entry{Number: 1000 - n, Minutes: 12 + n*17 + n*n*9, User: users[n%len(users)]}
		if n == failed {
			e.Action, e.Subject, e.Failed = actionRefill, "Kirinyaga", true
			log = append(log, e)
			n++
			e = Entry{Number: 1000 - n, Minutes: 12 + n*17 + n*n*9, User: users[n%len(users)]}
		}
		// The first round has the latest step of each order, the next one the
		// step before it.
		o := orders[(16+i*5)%len(orders)]
		step := int(o.Status) - i/len(orders)
		if step < 0 {
			continue
		}
		e.Action, e.Subject = actions[step], o.title()
		log = append(log, e)
	}
	return log
}

// thisWeek is the number of the last week in the charts.
const thisWeek = 52

// Kilos per week, up to this week.
var (
	weeksRoasted = []int{212, 240, 198, 265, 251, 288, 272, 236, 301, 284, 312, 226}
	weeksShipped = []int{196, 221, 230, 214, 262, 240, 290, 228, 268, 295, 281, 184}
)

var weekdays = [...]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}

// weekName is the name of week i of the last weeks.
func weekName(weeks, i int) string { return "W" + strconv.Itoa(thisWeek-weeks+1+i) }

// roastedOn makes up the kilos of one day. The days of a week add up to
// the kilos of that week.
func roastedOn(week, day int) int {
	percent := [len(weekdays)]int{26, 22, 18, 24, 10, 0}
	before, all := 0, 0
	for d, p := range percent {
		if d == day {
			before = all
		}
		all += p * (7 + (week*5+d*3)%7)
	}
	until := before + percent[day]*(7+(week*5+day*3)%7)
	kilos := weeksRoasted[week]
	return kilos*until/all - kilos*before/all
}
