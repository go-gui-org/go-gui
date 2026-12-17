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
	fail  string   // a change that starts with this fails
}

func (g *guideStore) query(query string, args ...any) ([]customer, error) {
	return guideCustomers(g.rows)(query, args...)
}

func (g *guideStore) inTx(save func(customerTx) error) error {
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
func guideSave(t *testing.T, w *gui.Window) {
	t.Helper()
	if err := w.TestClick("customers:crud_save"); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(time.Millisecond) {
		guideLoad(t, w, "customers")
		if !slices.Contains(guideTexts(w), gui.CurrentLocale().StrSaving) {
			guideLoad(t, w, "customers")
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

// One Save sends new rows, changed cells and deleted rows, in this
// order, and nothing reaches the source before it.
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
	guideSave(t, w)
	guideStored(t, store, "Daniel Ada Gus",
		"INSERT INTO customers (name) VALUES (Gus)",
		"UPDATE customers SET name = Daniel WHERE id = 640",
		"DELETE FROM customers WHERE id = 18")
	guideWants(t, w, "after the save", "Daniel", "Ada", "Gus")
	if app.Message != "" {
		t.Errorf("message %q", app.Message)
	}
	// The new row has the ID of the database now.
	if !app.Selection.SelectedRowIDs["1008"] {
		t.Errorf("selected %v, want the new row 1008", app.Selection.SelectedRowIDs)
	}
}

// A failed save drops the unsaved changes and tells the app why.
func TestGuideSaveFails(t *testing.T) {
	w, app, store := guideSaveWindow(t)
	store.fail = "DELETE FROM customers WHERE id = 640"
	for _, id := range []string{"18", "640"} {
		guideSelect(w, app, id)
		guideClick(t, w, "customers", "customers:crud_delete")
	}
	guideSave(t, w)
	guideStored(t, store, "Eva Dan Ada",
		"DELETE FROM customers WHERE id = 18", "DELETE FROM customers WHERE id = 640")
	guideWants(t, w, "after the failed save", "Save failed", "Eva", "Dan", "Ada")
	if app.Message != "the database says no" {
		t.Errorf("message %q", app.Message)
	}
	if !guideDisabled(t, w, "customers:crud_save") {
		t.Error("changes are left to save")
	}
}

// When only a later call fails, the new row is saved once and the other
// changes stay for the next Save.
func TestGuideSaveFailsAfterCreate(t *testing.T) {
	w, app, store := guideSaveWindow(t)
	store.fail = "DELETE"
	guideSelect(w, app, "640")
	guideClick(t, w, "customers", "customers:crud_delete")
	guideClick(t, w, "customers", "customers:crud_add")
	guideEdit(t, w, "Gus")
	guideSave(t, w)
	guideWants(t, w, "after the failed save", "Save failed", "Gus")
	if app.Message == "" {
		t.Error("no message after the failed save")
	}
	if store.names() != "Eva Dan Ada Gus" {
		t.Errorf("stored %q", store.names())
	}

	store.fail, store.asked = "", nil
	guideSave(t, w)
	guideStored(t, store, "Eva Ada Gus", "DELETE FROM customers WHERE id = 640")
	guideWants(t, w, "after the second save", "Eva", "Ada", "Gus")
	if app.Message != "" {
		t.Errorf("the message %q stays after a save that worked", app.Message)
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
	guideSave(t, w)
	guideWants(t, w, "after the save", "Save failed")
	if store.names() != "Eva Dan Ada Gus" {
		t.Errorf("stored %q", store.names())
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

// With unsaved changes, the page bar moves on and the rows stay.
func TestGuideUnsavedChangesAndPages(t *testing.T) {
	src := datagrid.NewInMemoryDataSource(guideRows(7))
	cfg := &datagrid.DataGridCfg{DataSource: src, PageLimit: 3, ShowCRUDToolbar: true,
		Selection: datagrid.GridSelection{SelectedRowIDs: map[string]bool{"2": true}}}
	w := guideGrid(t, cfg)
	guideClick(t, w, "g", "g:crud_delete")
	guideClick(t, w, "g", "g:src_next")
	guideWants(t, w, "second page", "Rows 4-6/7", "no-1", "no-3")
}

// The functions of GridOrmDataSource receive what MutateData does.
func TestGuideSaveOrm(t *testing.T) {
	var got []string
	src, err := datagrid.NewGridOrmDataSource(datagrid.GridOrmDataSource{
		Columns: []datagrid.GridOrmColumnSpec{{ID: "name", DBField: "name"}},
		FetchByPosition: func(datagrid.GridOrmPositionSpec, *gui.GridAbortSignal) (datagrid.GridOrmPositionPage, error) {
			return datagrid.GridOrmPositionPage{Rows: []datagrid.GridRow{
				{ID: "18", Cells: map[string]string{"name": "Eva"}},
				{ID: "640", Cells: map[string]string{"name": "Dan"}},
			}, RowCount: 2}, nil
		},
		CreateFn: func(rows []datagrid.GridRow, _ *gui.GridAbortSignal) ([]datagrid.GridRow, error) {
			got = append(got, "create "+rows[0].Cells["name"])
			rows[0].ID = "1008"
			return rows, nil
		},
		UpdateFn: func(rows []datagrid.GridRow, edits []datagrid.GridCellEdit, _ *gui.GridAbortSignal) ([]datagrid.GridRow, error) {
			got = append(got, fmt.Sprintf("update %s %s=%s of %d", edits[0].RowID, edits[0].ColID, edits[0].Value, len(rows)))
			return nil, nil
		},
		DeleteFn: func(id string, _ *gui.GridAbortSignal) (string, error) {
			got = append(got, "delete "+id)
			return id, nil
		},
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
	guideSave(t, w)
	want := []string{"create Gus", "update 640 name=Daniel of 1", "delete 18"}
	if !slices.Equal(got, want) || app.Message != "" {
		t.Errorf("got %q, message %q, want %q", got, app.Message, want)
	}
}

// GridOrmDataSource refuses a row with a column it does not know.
func TestGuideSaveOrmUnknownColumn(t *testing.T) {
	src, err := datagrid.NewGridOrmDataSource(datagrid.GridOrmDataSource{
		Columns: []datagrid.GridOrmColumnSpec{{ID: "name", DBField: "name"}},
		FetchByPosition: func(datagrid.GridOrmPositionSpec, *gui.GridAbortSignal) (datagrid.GridOrmPositionPage, error) {
			return datagrid.GridOrmPositionPage{}, nil
		},
		CreateFn: func(rows []datagrid.GridRow, _ *gui.GridAbortSignal) ([]datagrid.GridRow, error) {
			return rows, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = src.MutateData(datagrid.GridMutationRequest{
		Kind: datagrid.GridMutationCreate,
		Rows: []datagrid.GridRow{{ID: "1", Cells: map[string]string{"name": "Gus", "city": "Berlin"}}},
	})
	if err == nil || !strings.Contains(err.Error(), "city") {
		t.Errorf("error %v, want one that names the column", err)
	}
}
