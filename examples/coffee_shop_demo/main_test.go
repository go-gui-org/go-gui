package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/svg"
)

func newTestWindow(t *testing.T, app *App) *gui.Window {
	t.Helper()
	w := gui.NewTestWindow(t, windowCfg(app))
	w.SetSvgParser(svg.New()) // without it the icons have no size
	return w
}

// openPage returns a window that shows a page.
func openPage(t *testing.T, page string) (*gui.Window, *App) {
	t.Helper()
	app := newApp(false)
	app.goTo(page)
	w := newTestWindow(t, app)
	w.TestRender(nil)
	return w, app
}

// find returns the effective ID of the one widget with this leaf ID.
func find(t *testing.T, w *gui.Window, leaf string) string {
	t.Helper()
	ids := w.ResolveID(leaf)
	if len(ids) != 1 {
		t.Fatalf("%q is the ID of %v, want one widget", leaf, ids)
	}
	return ids[0]
}

// click clicks the widgets with these leaf IDs one after the other.
func click(t *testing.T, w *gui.Window, leaves ...string) {
	t.Helper()
	for _, leaf := range leaves {
		if err := w.TestClick(find(t, w, leaf)); err != nil {
			t.Fatal(err)
		}
		w.TestRender(nil)
	}
}

func openMenu(t *testing.T, w *gui.Window, leaf string) {
	t.Helper()
	if err := w.TestClick(gui.ScopeID(find(t, w, leaf), "open")); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
}

func press(t *testing.T, w *gui.Window, leaf string, keys ...gui.KeyCode) {
	t.Helper()
	id := find(t, w, leaf)
	for _, key := range keys {
		if err := w.TestKey(id, key, 0); err != nil {
			t.Fatal(err)
		}
		w.TestRender(nil)
	}
}

func typeText(t *testing.T, w *gui.Window, leaf, text string) {
	t.Helper()
	if err := w.TestType(find(t, w, leaf), text); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
}

func isShown(w *gui.Window, leaf string) bool { return len(w.ResolveID(leaf)) > 0 }

// confirm goes on with the question in the open dialog.
func confirm(t *testing.T, w *gui.Window) {
	t.Helper()
	w.TestRender(nil)
	// The stock dialog puts the focus on the button that changes nothing
	// and derives the ID of the other one from it.
	no := w.FocusID()
	noFindings(t, w, "question")
	if err := w.TestClick(gui.ScopeIDN(no, "", 1)); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	if w.DialogIsVisible() {
		t.Fatal("the dialog is still open")
	}
}

func wantFocus(t *testing.T, w *gui.Window, leaf string) {
	t.Helper()
	if got, want := w.FocusID(), find(t, w, leaf); got != want {
		t.Errorf("the focus is at %q, want %q", got, want)
	}
}

func noFindings(t *testing.T, w *gui.Window, what string) {
	t.Helper()
	w.TestRender(nil)
	if ids := w.TestDuplicateIDs(); len(ids) > 0 {
		t.Errorf("%s: duplicate IDs %v", what, ids)
	}
	for _, f := range w.TestFindings(gui.DebugAll) {
		t.Errorf("%s: %v", what, f)
	}
}

func countStatus(app *App, s Status) int {
	n := 0
	for _, o := range app.Orders {
		if o.Status == s {
			n++
		}
	}
	return n
}

func TestPagesHaveNoFindings(t *testing.T) {
	for _, dark := range []bool{false, true} {
		app := newApp(dark)
		w := newTestWindow(t, app)
		for _, p := range pages {
			app.goTo(p.id)
			noFindings(t, w, fmt.Sprintf("%s, dark %v", p.id, dark))
		}
	}
}

func TestSidebarAndHistory(t *testing.T) {
	w, app := openPage(t, pageDashboard)
	click(t, w, "nav_stock", "nav_reports", "back")
	if app.Page != pageStock {
		t.Fatalf("back leads to %s, want %s", app.Page, pageStock)
	}
	click(t, w, "forward")
	if app.Page != pageReports {
		t.Fatalf("forward leads to %s, want %s", app.Page, pageReports)
	}
	press(t, w, "nav", gui.KeyHome, gui.KeyDown, gui.KeyEnter)
	if app.Page != pageOrders {
		t.Fatalf("the keys lead to %s, want %s", app.Page, pageOrders)
	}
}

func TestShipReadyOrders(t *testing.T) {
	w, app := openPage(t, pageDashboard)
	want := countStatus(app, Ready) + countStatus(app, Shipped)
	click(t, w, "ship_ready")
	if got := countStatus(app, Shipped); got != want {
		t.Errorf("%d orders are shipped, want %d", got, want)
	}
	if got := app.Log[0].Action; got != actionShip {
		t.Errorf("the last entry is %q, want %q", got, actionShip)
	}
}

func TestPickAndMoveOn(t *testing.T) {
	w, app := openPage(t, pageOrders)
	want := countStatus(app, ToRoast) - 2
	click(t, w,
		"check_2042", "check_2043",
		"advance_picked")
	if got := countStatus(app, ToRoast); got != want {
		t.Errorf("%d orders to roast, want %d", got, want)
	}
	if n := len(app.Lists[pageOrders].Picked); n != 0 {
		t.Errorf("%d orders are still picked", n)
	}
}

func TestSortUpDownNone(t *testing.T) {
	w, app := openPage(t, pageOrders)
	st := app.Lists[pageOrders]
	for _, want := range []struct {
		sort  string
		down  bool
		first string // order in the table
	}{{"kilos", false, "2058"}, {"kilos", true, "2051"}, {"", false, "2041"}} {
		click(t, w, "sort_kilos")
		if st.Sort != want.sort || st.SortDown != want.down {
			t.Fatalf("sort %q, down %v, want %+v", st.Sort, st.SortDown, want)
		}
		press(t, w, "orders", gui.KeyHome)
		if st.cursor != want.first {
			t.Errorf("sort %+v: the first order is %s", want, st.cursor)
		}
	}
}

func TestSearchFilterAndClear(t *testing.T) {
	w, _ := openPage(t, pageOrders)
	typeText(t, w, "search", "nora")
	if !isShown(w, "row_2042") || isShown(w, "row_2041") {
		t.Fatal("the search does not narrow the list")
	}
	// The order that is left has another status.
	openMenu(t, w, "filter")
	click(t, w, "filter_Shipped")
	if isShown(w, "row_2042") {
		t.Fatal("the filter does not narrow the list")
	}
	click(t, w, "clear")
	if !isShown(w, "row_2041") {
		t.Fatal("the list is not back")
	}
}

func TestPassesNeedsOneNameOfEachGroup(t *testing.T) {
	groups := []filterGroup{{names: []string{"a", "b"}}, {names: []string{"x", "y"}}}
	for _, test := range []struct {
		filter, traits []string
		want           bool
	}{
		{nil, []string{"a"}, true},
		{[]string{"a", "b"}, []string{"b", "y"}, true},
		{[]string{"a", "x"}, []string{"a", "x"}, true},
		{[]string{"a", "x"}, []string{"a", "y"}, false},
	} {
		filter := map[string]bool{}
		for _, name := range test.filter {
			filter[name] = true
		}
		if got := passes(filter, groups, test.traits); got != test.want {
			t.Errorf("filter %v, traits %v: got %v", test.filter, test.traits, got)
		}
	}
}

func TestTableKeys(t *testing.T) {
	w, app := openPage(t, pageOrders)
	st := app.Lists[pageOrders]
	press(t, w, "orders", gui.KeyHome, gui.KeyDown, gui.KeySpace, gui.KeyEnter)
	if !st.Picked["2042"] || st.Opened != "2042" {
		t.Fatalf("picked %v, opened %q, want 2042 for both", st.Picked, st.Opened)
	}
	press(t, w, "orders", gui.KeyEscape)
	if len(st.Picked) != 1 || st.Opened != "" {
		t.Errorf("the first Escape leaves picked %v, opened %q", st.Picked, st.Opened)
	}
	press(t, w, "orders", gui.KeyEscape)
	if len(st.Picked) != 0 {
		t.Errorf("the second Escape leaves picked %v", st.Picked)
	}
}

func TestRowClickOpensDetail(t *testing.T) {
	w, app := openPage(t, pageOrders)
	click(t, w, "row_2042", "advance")
	if got := app.Orders[1].Status; got != ToPack {
		t.Errorf("the status is %v, want %v", got, ToPack)
	}
	click(t, w, "close")
	if isShown(w, "advance") {
		t.Error("the detail is still open")
	}
}

func TestCancelAsksFirst(t *testing.T) {
	w, app := openPage(t, pageOrders)
	n := len(app.Orders)
	click(t, w, "row_2042", "cancel")
	if len(app.Orders) != n || !w.DialogIsVisible() {
		t.Fatal("the order went without a question")
	}
	confirm(t, w)
	if len(app.Orders) != n-1 || slices.ContainsFunc(app.Orders,
		func(o Order) bool { return o.ID == "2042" }) {
		t.Error("the order is still there, or another one went")
	}
	wantFocus(t, w, "orders")
}

func TestNewOrderNeedsCustomerAndKilos(t *testing.T) {
	w, app := openPage(t, pageOrders)
	n := len(app.Orders)
	app.newOrder(w)
	app.saveOrder(w)
	if len(app.Orders) != n || !w.DialogIsVisible() {
		t.Fatal("an empty order was added")
	}
	app.draft.customer, app.draft.kilos = "nora & finch", "7"
	app.saveOrder(w)
	w.TestRender(nil)
	if len(app.Orders) != n+1 || w.DialogIsVisible() {
		t.Fatalf("%d orders, want %d and no dialog", len(app.Orders), n+1)
	}
	// The customer is known, so the order takes over the rest.
	o := app.Orders[0]
	if o.Customer != "Nora & Finch" || o.City != "Leeds" || o.kilos() != 7 {
		t.Errorf("got %+v", o)
	}
}

func TestThemeMenu(t *testing.T) {
	w, _ := openPage(t, pageDashboard)
	openMenu(t, w, "person")
	click(t, w, "dark")
	if got, want := w.Theme().Name, darkTheme().Name; got != want {
		t.Errorf("the theme is %q, want %q", got, want)
	}
}

func TestColumnsMakeRoom(t *testing.T) {
	u := newUI(newTestWindow(t, newApp(false)))
	page := u.orderList()
	ids := func(width float32) []string {
		var out []string
		for _, c := range page.table.visibleCols(u, width) {
			out = append(out, c.id)
		}
		return out
	}
	if got := ids(1000); len(got) != len(page.table.cols) {
		t.Errorf("a wide table shows only %v", got)
	}
	if got := ids(600); slices.Contains(got, "tags") || !slices.Contains(got, "status") {
		t.Errorf("a narrow table shows %v, want no tags but the status", got)
	}
}

func TestMenuKeys(t *testing.T) {
	w, app := openPage(t, pageStock)
	press(t, w, "stock", gui.KeyHome, gui.KeyDown, gui.KeyDown, gui.KeyEnter)
	press(t, w, menuListID, gui.KeyDown, gui.KeyEnter)
	if s := app.Stock[2]; s.Kilos != s.Full {
		t.Errorf("%s has %d of %d kilos", s.Coffee, s.Kilos, s.Full)
	}
	if isShown(w, menuListID) {
		t.Error("the menu is still open")
	}
}

func TestMoveOnSkipsHiddenOrders(t *testing.T) {
	w, app := openPage(t, pageOrders)
	click(t, w, "check_2042")
	typeText(t, w, "search", "harbour")
	if isShown(w, "advance_picked") {
		t.Fatal("there is a tool for an order that is not in the list")
	}
	click(t, w, "check_2041", "advance_picked")
	if got := app.Orders[1].Status; got != ToRoast {
		t.Errorf("the hidden order is at %v, want %v", got, ToRoast)
	}
}

func TestDetailTakesFocusInNarrowWindow(t *testing.T) {
	app := newApp(false)
	app.goTo(pageOrders)
	cfg := windowCfg(app)
	cfg.Width = 800
	w := gui.NewTestWindow(t, cfg)
	w.SetSvgParser(svg.New())
	w.TestRender(nil)
	press(t, w, "orders", gui.KeyHome, gui.KeyEnter)
	if got, want := w.FocusID(), find(t, w, "detail"); got != want {
		t.Fatalf("the focus is at %q, want %q", got, want)
	}
	press(t, w, "detail", gui.KeyEscape)
	if got, want := w.FocusID(), find(t, w, "orders"); got != want {
		t.Errorf("the focus is at %q, want %q", got, want)
	}
}

func TestResetForgetsPicks(t *testing.T) {
	app := newApp(false)
	st := app.Lists[pageOrders]
	st.Opened = "2042"
	setIn(st.Picked, "2042", true)
	app.resetData()
	if st.Opened != "" || len(st.Picked) != 0 {
		t.Errorf("opened %q, picked %v", st.Opened, st.Picked)
	}
}

func TestHiddenColumnDoesNotSort(t *testing.T) {
	app := newApp(false)
	u := newUI(newTestWindow(t, app))
	st := app.Lists[pageOrders]
	st.Sort = "kilos"
	setIn(st.Hidden, "kilos", true)
	page := u.orderList()
	cols := page.table.visibleCols(u, 1000)
	if got, want := page.table.sorted(app.Orders, cols)[0].ID, app.Orders[0].ID; got != want {
		t.Errorf("the first order is %s, want %s", got, want)
	}
}

func TestArrowKeysScrollTheTable(t *testing.T) {
	w, _ := openPage(t, pageOrders)
	press(t, w, "orders", gui.KeyEnd)
	if w.ScrollVerticalOffset(find(t, w, "rows")) == 0 {
		t.Error("the last row is out of view")
	}
}

func TestOpenPartsHaveNoFindings(t *testing.T) {
	w, app := openPage(t, pageOrders)
	click(t, w, "row_2042")
	noFindings(t, w, "detail")
	openMenu(t, w, "display")
	noFindings(t, w, "menu")
	press(t, w, menuListID, gui.KeyTab)
	if isShown(w, menuListID) {
		t.Error("Tab leaves the menu open")
	}
	app.newOrder(w)
	app.saveOrder(w)
	noFindings(t, w, "dialog with errors")
	w.DialogDismiss()
	app.Orders = nil
	noFindings(t, w, "no orders")
	if isShown(w, "clear") {
		t.Error("a list without orders offers to clear the search")
	}
}

func TestOrderFormWithKeyboard(t *testing.T) {
	w, app := openPage(t, pageOrders)
	click(t, w, "add")
	typeText(t, w, "customer", "Owl")
	typeText(t, w, "kilos", "99999999999")
	click(t, w, "save")
	if !w.DialogIsVisible() {
		t.Fatal("the form takes any weight")
	}
	app.draft.kilos = "7"
	w.TestRender(nil)
	press(t, w, "kilos", gui.KeyEnter)
	if w.DialogIsVisible() || app.Orders[0].Customer != "Owl" {
		t.Fatal("Enter does not add the order")
	}
	wantFocus(t, w, "orders")

	// "Little Owl" is another customer.
	app.goTo(pageCustomers)
	w.TestRender(nil)
	click(t, w, "row_Owl")
	if !isShown(w, "row_"+app.Orders[0].ID) || isShown(w, "row_2053") {
		t.Error("the list does not show the orders of one customer")
	}
}

func TestOrderNumbersAreNotReused(t *testing.T) {
	w, app := openPage(t, pageOrders)
	add := func() string {
		app.newOrder(w)
		app.draft.customer, app.draft.kilos = "Owl", "7"
		app.saveOrder(w)
		w.TestRender(nil)
		return app.Orders[0].ID
	}
	first := add()
	app.cancel(w, first)
	confirm(t, w)
	if second := add(); second == first {
		t.Errorf("two orders got the number %s", first)
	}
}

func TestClickThenKeys(t *testing.T) {
	w, app := openPage(t, pageOrders)
	click(t, w, "row_2042")
	wantFocus(t, w, "orders")
	press(t, w, "orders", gui.KeySpace)
	if len(app.Lists[pageOrders].Picked) != 0 {
		t.Error("Space picks a row before a cursor shows")
	}
	press(t, w, "orders", gui.KeySpace, gui.KeyMenu)
	if !app.Lists[pageOrders].Picked["2042"] || !isShown(w, menuListID) {
		t.Error("the keys do not reach the row")
	}
}

func TestLateOrderTakesFocusInNarrowWindow(t *testing.T) {
	app := newApp(false)
	cfg := windowCfg(app)
	cfg.Width = 800
	w := gui.NewTestWindow(t, cfg)
	w.SetSvgParser(svg.New())
	w.TestRender(nil)
	click(t, w, "view_late")
	wantFocus(t, w, "detail")
}

func TestDisplayMenu(t *testing.T) {
	w, app := openPage(t, pageStock)
	openMenu(t, w, "display")
	click(t, w, "compact", "column_tags")
	if !app.Compact || isShown(w, "sort_tags") {
		t.Error("the menu does not change the table")
	}
}

func TestResetAsksFirst(t *testing.T) {
	w, app := openPage(t, pageSettings)
	app.Orders = nil
	click(t, w, "reset")
	if len(app.Orders) != 0 {
		t.Fatal("the reset does not ask")
	}
	confirm(t, w)
	if len(app.Orders) != len(sampleOrders()) {
		t.Error("the orders are not back")
	}
}

func TestSampleDataAgrees(t *testing.T) {
	for week, want := range weeksRoasted {
		sum := 0
		for day := range weekdays {
			sum += roastedOn(week, day)
		}
		if sum != want {
			t.Errorf("week %d: the days have %d kilos, the week %d", week, sum, want)
		}
	}
	// The newest entry of an order is its last step.
	seen := map[string]bool{}
	for _, e := range sampleLog() {
		i := slices.IndexFunc(sampleOrders(), func(o Order) bool { return o.title() == e.Subject })
		if i < 0 || seen[e.Subject] {
			continue
		}
		seen[e.Subject] = true
		o := sampleOrders()[i]
		want := [...]string{actionAdd, actionRoast, actionPack, actionShip}[o.Status]
		if e.Action != want {
			t.Errorf("%s is at %v, but its last entry is %q", e.Subject, o.Status, e.Action)
		}
	}
	if last := sampleOrders()[len(sampleOrders())-1].ID; last != strconv.Itoa(lastSampleID) {
		t.Errorf("the last ID is %s, want %d", last, lastSampleID)
	}
}

// Menus wrap at both ends (NAV-WRAP), also from no item at all.
func TestMenuKeysWrap(t *testing.T) {
	w, app := openPage(t, pageOrders)
	press(t, w, "orders", gui.KeyHome, gui.KeyMenu)
	press(t, w, menuListID, gui.KeyUp)
	last := app.menuCursor
	if last < 1 {
		t.Fatalf("Up in a new menu leads to item %d, want the last one", last)
	}
	press(t, w, menuListID, gui.KeyDown)
	if app.menuCursor != 0 {
		t.Errorf("Down at the end leads to item %d, want 0", app.menuCursor)
	}
	press(t, w, menuListID, gui.KeyUp)
	if app.menuCursor != last {
		t.Errorf("Up at the start leads to item %d, want %d", app.menuCursor, last)
	}
}

// A table that scrolls pages by the rows in view and stops at its ends.
func TestTablePageKeys(t *testing.T) {
	w, app := openPage(t, pageOrders)
	st := app.Lists[pageOrders]
	at := func() int {
		return slices.IndexFunc(app.Orders, func(o Order) bool { return o.ID == st.cursor })
	}
	press(t, w, "orders", gui.KeyHome, gui.KeyPageDown)
	page := at()
	if page < 2 || page >= len(app.Orders)-1 {
		t.Fatalf("PageDown leads to row %d, want one page down", page)
	}
	press(t, w, "orders", gui.KeyPageUp)
	if at() != 0 {
		t.Errorf("PageUp leads to row %d, want 0", at())
	}
	press(t, w, "orders", gui.KeyPageUp)
	if at() != 0 {
		t.Errorf("PageUp at the start leads to row %d, want 0", at())
	}
	press(t, w, "orders", gui.KeyEnd, gui.KeyPageDown)
	if at() != len(app.Orders)-1 {
		t.Errorf("PageDown at the end leads to row %d", at())
	}
}

// The window buttons of macOS are centered in the header the app draws.
func TestTitlebarHeight(t *testing.T) {
	if got := windowCfg(newApp(false)).TitlebarHeight; got != titleHeight {
		t.Errorf("TitlebarHeight is %v, want %v", got, titleHeight)
	}
}

// A closed menu opens on the arrow keys (POPUP-OPEN).
func TestMenuOpensOnArrowKeys(t *testing.T) {
	w, _ := openPage(t, pageOrders)
	for _, key := range []gui.KeyCode{gui.KeyDown, gui.KeyUp} {
		trigger := gui.ScopeID(find(t, w, "display"), "open")
		if err := w.TestKey(trigger, key, 0); err != nil {
			t.Fatal(err)
		}
		w.TestRender(nil)
		if !isShown(w, menuListID) {
			t.Fatalf("key %v does not open the menu", key)
		}
		press(t, w, menuListID, gui.KeyTab)
	}
}

// Tab closes a menu and moves the focus on (POPUP-TAB).
func TestTabLeavesMenu(t *testing.T) {
	w, _ := openPage(t, pageOrders)
	for _, mods := range []gui.Modifier{0, gui.ModShift} {
		trigger := gui.ScopeID(find(t, w, "display"), "open")
		// Where the same key leads from the trigger of a closed menu.
		if err := w.TestKey(trigger, gui.KeyTab, mods); err != nil {
			t.Fatal(err)
		}
		want := w.FocusID()
		openMenu(t, w, "display")
		if err := w.TestKey(find(t, w, menuListID), gui.KeyTab, mods); err != nil {
			t.Fatal(err)
		}
		w.TestRender(nil)
		if isShown(w, menuListID) || want == trigger || w.FocusID() != want {
			t.Errorf("modifiers %v: the focus is at %q, want %q", mods, w.FocusID(), want)
		}
	}
}

// The cursor stays on a customer when one of their orders goes.
func TestCustomerKeyOutlivesAnOrder(t *testing.T) {
	w, app := openPage(t, pageCustomers)
	name := app.Orders[0].Customer
	app.newOrder(w)
	app.draft.customer, app.draft.kilos = name, "7"
	app.saveOrder(w)
	app.goTo(pageCustomers)
	w.TestRender(nil)
	press(t, w, "customers", gui.KeyHome)
	app.Orders = slices.DeleteFunc(app.Orders,
		func(o Order) bool { return o.ID == "2041" })
	w.TestRender(nil)
	press(t, w, "customers", gui.KeyEnter)
	if app.Page != pageOrders || app.Lists[pageOrders].Search != name {
		t.Errorf("Enter leads to %s, search %q", app.Page, app.Lists[pageOrders].Search)
	}
}

// Many filters in a narrow window wrap, so that all of them stay in reach.
func TestFilterChipsWrap(t *testing.T) {
	app := newApp(false)
	app.goTo(pageOrders)
	filter := app.Lists[pageOrders].Filter
	for _, name := range statusNames {
		filter[name] = true
	}
	for _, name := range orderTags {
		filter[name] = true
	}
	cfg := windowCfg(app)
	cfg.Width = 560
	w := gui.NewTestWindow(t, cfg)
	w.SetSvgParser(svg.New())
	w.TestRender(nil)
	root := w.TestRender(nil)
	chip, ok := root.FindByID(find(t, w, "clear_filters"))
	if !ok {
		t.Fatal("no link to clear the filters")
	}
	if right := chip.Shape.X + chip.Shape.Width; right > float32(cfg.Width) {
		t.Errorf("the link ends at %v, outside the window", right)
	}
}

// Two names must not share a row, whatever they hold.
func TestCustomerKeysDoNotCollide(t *testing.T) {
	seen := map[string]string{}
	for _, name := range []string{"A:B", "A B", "A%3AB", "A%B"} {
		key := Customer{Name: name}.key()
		if strings.Contains(key, gui.IDSep) || seen[key] != "" {
			t.Errorf("%q has the key %q, as %q has", name, key, seen[key])
		}
		seen[key] = name
	}
}

// titlebarPlatform counts the window gestures. The nil NativePlatform it
// embeds is never called for the rest, except for the methods below.
type titlebarPlatform struct {
	gui.NativePlatform
	drags, maxes int
}

func (p *titlebarPlatform) StartWindowDrag()                                 { p.drags++ }
func (p *titlebarPlatform) MaximizeWindow()                                  { p.maxes++ }
func (p *titlebarPlatform) SetSystemAppearanceCallback(func(gui.Appearance)) {}
func (p *titlebarPlatform) A11yDestroy()                                     {}

func TestTitleBarDoubleClickMaximizes(t *testing.T) {
	w := newTestWindow(t, newApp(false))
	np := &titlebarPlatform{}
	w.SetNativePlatform(np)
	w.TestRender(nil)
	w.TestStep(0) // a manual clock, so the two clicks are quick
	click(t, w, "title_bar", "title_bar")
	if np.drags != 1 || np.maxes != 1 {
		t.Errorf("drags, maximizes = %d, %d, want 1, 1", np.drags, np.maxes)
	}
}

func (p *titlebarPlatform) A11yInit(func(action, index int))  {}
func (p *titlebarPlatform) A11ySync([]gui.A11yNode, int, int) {}
func (p *titlebarPlatform) A11yAnnounce(string)               {}
func (p *titlebarPlatform) WindowPosition() (int, int, bool)  { return 0, 0, true }
