package datagrid_test

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// These tests run the blocks under "Saving changes" in the guide
// widget_data_source.md, and check what it says about a save (#1578).

// guideStore is a customers table for customerTable: it keeps the rows
// in memory, and takes a failed transaction back.
type guideStore struct {
	rows  []customer
	asked []string // each change, as SQL with its values
	saves int      // transactions
	fail  string   // a change that starts with this fails
}

func (g *guideStore) query(query string, args ...any) ([]customer, error) {
	return guideCustomers(g.rows)(query, args...)
}

func (g *guideStore) inTx(save func(customerTx) error) error {
	g.saves++
	before := slices.Clone(g.rows)
	err := save(g)
	if err != nil {
		g.rows = before
	}
	return err
}

func (g *guideStore) ask(query string, args []any) error {
	for _, a := range args {
		query = strings.Replace(query, "?", fmt.Sprint(a), 1)
	}
	g.asked = append(g.asked, query)
	if g.fail != "" && strings.HasPrefix(query, g.fail) {
		return errors.New("the database says no")
	}
	return nil
}

func (g *guideStore) Insert(query string, args ...any) (int, error) {
	id := g.rows[len(g.rows)-1].ID + 1
	g.rows = append(g.rows, customer{ID: id, Name: args[0].(string)})
	return id, g.ask(query, args)
}

func (g *guideStore) Exec(query string, args ...any) error {
	id, err := strconv.Atoi(args[len(args)-1].(string))
	if err != nil {
		return err
	}
	at := slices.IndexFunc(g.rows, func(c customer) bool { return c.ID == id })
	if at < 0 {
		return fmt.Errorf("no customer %d", id)
	}
	if strings.HasPrefix(query, "DELETE") {
		g.rows = slices.Delete(g.rows, at, at+1)
	} else {
		g.rows[at].Name = args[0].(string)
	}
	return g.ask(query, args)
}

func (g *guideStore) names() string {
	names := make([]string, len(g.rows))
	for i, c := range g.rows {
		names[i] = c.Name
	}
	return strings.Join(names, " ")
}

func guideSaveWindow(t *testing.T) (*gui.Window, *customersApp, *guideStore) {
	t.Helper()
	store := &guideStore{rows: []customer{{18, "Eva"}, {640, "Dan"}, {1007, "Ada"}}}
	app := &customersApp{Source: customerTable{customerSource{Query: store.query}, store.inTx}}
	return guideWindow(t, app, customersGrid, "customers"), app, store
}

// guideEdit adds text to the open editor of the first column.
func guideEdit(t *testing.T, w *gui.Window, text string) {
	t.Helper()
	editor := gui.ScopeIDN("customers", "efocus", 0)
	if err := w.TestKey(editor, gui.KeyEnd, 0); err != nil {
		t.Fatal(err)
	}
	if err := w.TestType(editor, text); err != nil {
		t.Fatal(err)
	}
}

func guideSelect(w *gui.Window, app *customersApp, id string) {
	app.Selection = datagrid.GridSelection{
		ActiveRowID: id, AnchorRowID: id, SelectedRowIDs: map[string]bool{id: true},
	}
	w.TestRender(nil)
}

// guideSave presses Save and waits until the grid has saved, or failed
// to, and has loaded the page again. Both run in a goroutine.
func guideSave(t *testing.T, w *gui.Window, gridID string) {
	t.Helper()
	if err := w.TestClick(gui.ScopeID(gridID, "crud_save")); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(time.Millisecond) {
		guideLoad(t, w, gridID)
		if !slices.Contains(guideTexts(w), gui.CurrentLocale().StrSaving) {
			guideLoad(t, w, gridID)
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the grid still saves after 10 s")
		}
	}
}

func guideStored(t *testing.T, g *guideStore, names string, asked ...string) {
	t.Helper()
	if g.names() != names {
		t.Errorf("stored %q, want %q", g.names(), names)
	}
	if !slices.Equal(g.asked, asked) {
		t.Errorf("asked %q, want %q", g.asked, asked)
	}
}

// One Save sends new rows, changed cells and deleted rows together, and
// nothing reaches the source before it.
func TestGuideSave(t *testing.T) {
	w, app, store := guideSaveWindow(t)

	guideSelect(w, app, "18")
	guideClick(t, w, "customers", "customers:crud_delete")

	guideSelect(w, app, "640")
	if err := w.TestKey("customers", gui.KeyF2, 0); err != nil {
		t.Fatal(err)
	}
	guideEdit(t, w, "iel")

	guideClick(t, w, "customers", "customers:crud_add")
	guideEdit(t, w, "Gus")

	guideStored(t, store, "Eva Dan Ada")
	guideSave(t, w, "customers")
	guideStored(t, store, "Daniel Ada Gus",
		"INSERT INTO customers (name) VALUES (Gus)",
		"UPDATE customers SET name = Daniel WHERE id = 640",
		"DELETE FROM customers WHERE id = 18")
	guideWants(t, w, "after the save", "Daniel", "Ada", "Gus")
	if msg := datagrid.GetCRUDStats(w, "customers").SaveError; msg != "" {
		t.Errorf("save error %q", msg)
	}
	if store.saves != 1 {
		t.Errorf("one Save took %d transactions", store.saves)
	}
	// The new row has the ID of the database now.
	if !app.Selection.SelectedRowIDs["1008"] {
		t.Errorf("selected %v, want the new row 1008", app.Selection.SelectedRowIDs)
	}
}

// A failed save tells the app why and keeps all changes, so the user can
// press Save again.
func TestGuideSaveFails(t *testing.T) {
	w, app, store := guideSaveWindow(t)
	store.fail = "DELETE"
	guideSelect(w, app, "18")
	guideClick(t, w, "customers", "customers:crud_delete")
	guideClick(t, w, "customers", "customers:crud_add")
	guideEdit(t, w, "Gus")
	guideSave(t, w, "customers")
	if store.names() != "Eva Dan Ada" {
		t.Errorf("a failed save stored %q", store.names())
	}
	guideWants(t, w, "after the failed save", "Save failed | Draft 1 Dirty 1 Delete 1", "Gus", "Dan", "Ada")
	if slices.Contains(guideTexts(w), "Eva") {
		t.Error("the deleted row is back")
	}
	if msg := datagrid.GetCRUDStats(w, "customers").SaveError; msg != "the database says no" {
		t.Errorf("save error %q", msg)
	}

	store.fail, store.asked = "", nil
	guideSave(t, w, "customers")
	guideStored(t, store, "Dan Ada Gus",
		"INSERT INTO customers (name) VALUES (Gus)", "DELETE FROM customers WHERE id = 18")
	guideWants(t, w, "after the second save", "Clean", "Dan", "Ada", "Gus")
	if msg := datagrid.GetCRUDStats(w, "customers").SaveError; msg != "" {
		t.Errorf("the save error %q stays after a save that worked", msg)
	}
}

// forgetful saves new rows but does not return them.
type forgetful struct{ customerTable }

func (s forgetful) MutateData(req datagrid.GridMutationRequest) (datagrid.GridMutationResult, error) {
	res, err := s.customerTable.MutateData(req)
	res.Created = nil
	return res, err
}

func TestGuideSaveWithoutCreated(t *testing.T) {
	w, app, store := guideSaveWindow(t)
	app.Source = forgetful{app.Source.(customerTable)}
	w.TestRender(nil)
	guideClick(t, w, "customers", "customers:crud_add")
	guideEdit(t, w, "Gus")
	guideSave(t, w, "customers")
	guideWants(t, w, "after the save", "Save failed", "Gus")
	// The row is saved. A second Save must not save it again.
	if !guideDisabled(t, w, "customers:crud_save") {
		t.Error("there is something left to save")
	}
	if store.names() != "Eva Dan Ada Gus" {
		t.Errorf("stored %q", store.names())
	}
	if datagrid.GetCRUDStats(w, "customers").SaveError == "" {
		t.Error("no save error")
	}
}

// A source that cannot save turns Add and Delete off.
func TestGuideSaveButtons(t *testing.T) {
	w, app, _ := guideSaveWindow(t)
	guideSelect(w, app, "640")
	for _, id := range []string{"customers:crud_add", "customers:crud_delete"} {
		if guideDisabled(t, w, id) {
			t.Errorf("%s is off with a source that can save", id)
		}
	}
	readOnly := &customersApp{Source: app.Source.(customerTable).customerSource}
	w = guideWindow(t, readOnly, customersGrid, "customers")
	guideSelect(w, readOnly, "640")
	for _, id := range []string{"customers:crud_add", "customers:crud_delete"} {
		if !guideDisabled(t, w, id) {
			t.Errorf("%s is on with a read-only source", id)
		}
	}
}

// Unsaved changes stay while the user pages and searches, and one Save
// sends those of all pages.
func TestGuideUnsavedChangesAndPages(t *testing.T) {
	src := datagrid.NewInMemoryDataSource(guideRows(7))
	var sel datagrid.GridSelection
	var query datagrid.GridQueryState
	w := guideWindow(t, nil, func(w *gui.Window) gui.View {
		return datagrid.New(w, datagrid.DataGridCfg{
			ID: "g", Sizing: gui.FillFill, DataSource: src, PageLimit: 3, ShowCRUDToolbar: true,
			Columns:   []datagrid.GridColumnCfg{{ID: "name", Title: "Name", Editable: true}},
			Query:     query,
			Selection: sel,
		})
	}, "g")
	pick := func(id string) {
		sel = datagrid.GridSelection{ActiveRowID: id, SelectedRowIDs: map[string]bool{id: true}}
		w.TestRender(nil)
	}
	rename := func(id, text string) {
		pick(id)
		if err := w.TestKey("g", gui.KeyF2, 0); err != nil {
			t.Fatal(err)
		}
		editor := gui.ScopeIDN("g", "efocus", 0)
		if err := errors.Join(w.TestKey(editor, gui.KeyEnd, 0), w.TestType(editor, text)); err != nil {
			t.Fatal(err)
		}
	}
	hidden := func(when, text string) {
		t.Helper()
		if slices.Contains(guideTexts(w), text) {
			t.Errorf("%s: %q shows", when, text)
		}
	}

	rename("1", " changed")
	pick("2")
	guideClick(t, w, "g", "g:crud_delete")
	guideClick(t, w, "g", "g:src_next")
	guideWants(t, w, "second page", "Rows 4-6/7", "no-4", "no-5", "no-6")
	hidden("second page", "no-3")
	rename("5", " too")
	guideClick(t, w, "g", "g:crud_add")
	if err := w.TestType(gui.ScopeIDN("g", "efocus", 0), "new"); err != nil {
		t.Fatal(err)
	}

	guideClick(t, w, "g", "g:src_prev")
	guideWants(t, w, "back", "new", "no-1 changed", "no-3", "Draft 1 Dirty 3 Delete 1")
	hidden("back", "no-2")

	query.QuickFilter = "no-5"
	w.TestRender(nil)
	guideLoad(t, w, "g")
	guideWants(t, w, "search", "new", "no-5 too")
	hidden("search", "no-1 changed")

	// A search that finds nothing is a page without rows.
	for _, search := range []string{"nothing", ""} {
		query.QuickFilter = search
		w.TestRender(nil)
		guideLoad(t, w, "g")
	}
	guideWants(t, w, "no search", "new", "no-1 changed", "no-3")

	guideSave(t, w, "g")
	var names []string
	for _, row := range src.Rows {
		names = append(names, row.Cells["name"])
	}
	want := []string{"no-1 changed", "no-3", "no-4", "no-5 too", "no-6", "no-7", "new"}
	if !slices.Equal(names, want) {
		t.Errorf("saved %q, want %q", names, want)
	}
	guideWants(t, w, "after the save", "Clean", "Rows 1-3/7", "no-1 changed", "no-3", "no-4")
}

// Save of GridOrmDataSource receives what MutateData does.
func TestGuideSaveOrm(t *testing.T) {
	store := &guideStore{rows: []customer{{18, "Eva"}, {640, "Dan"}}}
	table := customerTable{InTx: store.inTx}
	src, err := datagrid.NewGridOrmDataSource(datagrid.GridOrmDataSource{
		Columns: []datagrid.GridOrmColumnSpec{{ID: "name", DBField: "name"}},
		FetchByPosition: func(datagrid.GridOrmPositionSpec, *gui.GridAbortSignal) (datagrid.GridOrmPositionPage, error) {
			page := datagrid.GridOrmPositionPage{RowCount: len(store.rows)}
			for _, c := range store.rows {
				page.Rows = append(page.Rows, datagrid.GridRow{
					ID: strconv.Itoa(c.ID), Cells: map[string]string{"name": c.Name}})
			}
			return page, nil
		},
		Save:           table.MutateData,
		SupportsCreate: true,
		SupportsUpdate: true,
		SupportsDelete: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	app := &customersApp{Source: src}
	w := guideWindow(t, app, customersGrid, "customers")
	guideSelect(w, app, "18")
	guideClick(t, w, "customers", "customers:crud_delete")
	guideSelect(w, app, "640")
	if err = w.TestKey("customers", gui.KeyF2, 0); err != nil {
		t.Fatal(err)
	}
	guideEdit(t, w, "iel")
	guideClick(t, w, "customers", "customers:crud_add")
	guideEdit(t, w, "Gus")
	guideSave(t, w, "customers")
	guideStored(t, store, "Daniel Gus",
		"INSERT INTO customers (name) VALUES (Gus)",
		"UPDATE customers SET name = Daniel WHERE id = 640",
		"DELETE FROM customers WHERE id = 18")
	guideWants(t, w, "after the save", "Rows 1-2/2", "Daniel", "Gus")
	if msg := datagrid.GetCRUDStats(w, "customers").SaveError; msg != "" {
		t.Errorf("save error %q", msg)
	}
}
