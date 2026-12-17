package datagrid_test

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// guidePeople answers the queries of the guide's two SQL examples from
// a list. It knows only the conditions those queries use and takes their
// values in the order of the ?, as a database does.
type guidePeople struct {
	people []customer
	asked  []string // the queries, with their values filled in
}

func (g *guidePeople) find(query string, args []any) []customer {
	shown := query
	next := func(part string) (string, bool) {
		if !strings.Contains(query, part) {
			return "", false
		}
		value := fmt.Sprint(args[0])
		args = args[1:]
		shown = strings.Replace(shown, "?", value, 1)
		return value, true
	}
	number := func(part string) (int, bool) {
		value, ok := next(part)
		n, _ := strconv.Atoi(value)
		return n, ok
	}
	search, _ := next("like ?")
	from, hasFrom := number("id >= ?")
	below, hasBelow := number("id < ?")
	limit, hasLimit := number("LIMIT ?")
	offset, _ := number("OFFSET ?")
	g.asked = append(g.asked, shown)

	var out []customer
	for _, c := range g.people {
		if strings.Contains(strings.ToLower(c.Name), strings.Trim(search, "%")) &&
			(!hasFrom || c.ID >= from) && (!hasBelow || c.ID < below) {
			out = append(out, c)
		}
	}
	slices.SortFunc(out, func(a, b customer) int {
		switch {
		case strings.Contains(query, "ORDER BY full_name desc"):
			return strings.Compare(b.Name, a.Name)
		case strings.Contains(query, "ORDER BY id DESC"):
			return cmp.Compare(b.ID, a.ID)
		}
		return cmp.Compare(a.ID, b.ID)
	})
	if hasLimit {
		out = out[min(offset, len(out)):]
		out = out[:min(limit, len(out))]
	}
	return out
}

func (g *guidePeople) Rows(query string, args ...any) ([]datagrid.GridRow, error) {
	var rows []datagrid.GridRow
	for _, c := range g.find(query, args) {
		rows = append(rows, datagrid.GridRow{ID: strconv.Itoa(c.ID), Cells: map[string]string{"name": c.Name}})
	}
	return rows, nil
}

func (g *guidePeople) Count(query string, args ...any) (int, error) {
	return len(g.find(query, args)), nil
}

// guideAsked checks the queries since the last call.
func guideAsked(t *testing.T, db *guidePeople, when string, want ...string) {
	t.Helper()
	if !slices.Equal(db.asked, want) {
		t.Errorf("%s: queries\n%s\nwant\n%s", when, strings.Join(db.asked, "\n"), strings.Join(want, "\n"))
	}
	db.asked = nil
}

func TestGuideOrmByPosition(t *testing.T) {
	db := &guidePeople{people: sevenPeople()}
	src, err := newPeopleByPosition(db)
	if err != nil {
		t.Fatal(err)
	}
	// The app has only FetchByPosition, so that is how the grid pages,
	// whatever PaginationKind says.
	cfg := &datagrid.DataGridCfg{DataSource: src, PageLimit: 3, PaginationKind: datagrid.GridPaginationCursor}
	w := guideGrid(t, cfg)
	guideWants(t, w, "first page", "Rows 1-3/7", "Ada", "Ben", "Cleo")
	guideAsked(t, db, "first page",
		"SELECT id, full_name FROM people ORDER BY id LIMIT 3 OFFSET 0", "SELECT count(*) FROM people")
	guideClick(t, w, "g", "g:src_next")
	guideWants(t, w, "second page", "Rows 4-6/7", "Dan", "Eva", "Finn")
	guideAsked(t, db, "second page",
		"SELECT id, full_name FROM people ORDER BY id LIMIT 3 OFFSET 3", "SELECT count(*) FROM people")
	guideClick(t, w, "g", "g:src_next")
	guideWants(t, w, "last page", "Rows 7-7/7", "Gus")
	if !guideDisabled(t, w, "g:src_next") {
		t.Error("last page: the forward button is enabled")
	}
	guideClick(t, w, "g", "g:src_prev")
	guideWants(t, w, "back", "Rows 4-6/7", "Dan", "Eva", "Finn")

	db.asked = nil
	cfg.Query = datagrid.GridQueryState{QuickFilter: "N",
		Sorts: []datagrid.GridSort{{ColID: "name", Dir: datagrid.GridSortDesc}}}
	w.TestRender(nil)
	guideLoad(t, w, "g")
	guideWants(t, w, "search and sort", "Rows 1-3/3", "Finn", "Dan", "Ben")
	guideAsked(t, db, "search and sort",
		`SELECT id, full_name FROM people WHERE (lower(full_name) like %n% escape '\') ORDER BY full_name desc, id LIMIT 3 OFFSET 0`,
		`SELECT count(*) FROM people WHERE (lower(full_name) like %n% escape '\')`)
}

func TestGuideOrmByCursor(t *testing.T) {
	db := &guidePeople{people: sevenPeople()}
	src, err := newPeopleByCursor(db)
	if err != nil {
		t.Fatal(err)
	}
	// The app has only FetchByCursor, so the grid pages by cursor.
	cfg := &datagrid.DataGridCfg{DataSource: src, PageLimit: 3}
	w := guideGrid(t, cfg)
	guideWants(t, w, "first page", "Page 1", "Ada", "Ben", "Cleo")
	if !guideDisabled(t, w, "g:src_prev") {
		t.Error("first page: the back button is enabled")
	}
	db.asked = nil
	guideClick(t, w, "g", "g:src_next")
	guideWants(t, w, "second page", "Page 2", "Dan", "Eva", "Finn")
	guideAsked(t, db, "second page",
		"SELECT id, full_name FROM people WHERE id >= 640 ORDER BY id LIMIT 4",
		"SELECT id, full_name FROM people WHERE id < 640 ORDER BY id DESC LIMIT 3")
	guideClick(t, w, "g", "g:src_next")
	guideWants(t, w, "last page", "Page 3", "Gus")
	if !guideDisabled(t, w, "g:src_next") {
		t.Error("last page: the forward button is enabled")
	}
	guideClick(t, w, "g", "g:src_prev")
	guideWants(t, w, "back", "Page 2", "Dan", "Eva", "Finn")

	// The marker is the row, not a number of rows: Dan stays first on his
	// page when someone before him is deleted.
	db.people = db.people[1:]
	guideClick(t, w, "g", "g:src_next")
	guideClick(t, w, "g", "g:src_prev")
	guideWants(t, w, "Ada deleted", "Dan", "Eva", "Finn")

	db.asked = nil
	cfg.Query.QuickFilter = "N"
	w.TestRender(nil)
	guideLoad(t, w, "g")
	guideWants(t, w, "search", "Page 1", "Ben", "Dan", "Finn")
	guideAsked(t, db, "search",
		`SELECT id, full_name FROM people WHERE (lower(full_name) like %n% escape '\') AND id >= 0 ORDER BY id LIMIT 4`,
		`SELECT id, full_name FROM people WHERE (lower(full_name) like %n% escape '\') AND id < 0 ORDER BY id DESC LIMIT 3`)
}

// An app can open the grid at a row it knows.
func TestGuideOrmOpensAtRow(t *testing.T) {
	src, err := newPeopleByCursor(&guidePeople{people: sevenPeople()})
	if err != nil {
		t.Fatal(err)
	}
	w := guideGrid(t, &datagrid.DataGridCfg{DataSource: src, PageLimit: 3, Cursor: "640"})
	guideWants(t, w, "opened at Dan", "Dan", "Eva", "Finn")
	guideClick(t, w, "g", "g:src_prev")
	guideWants(t, w, "back", "Page 1", "Ada", "Ben", "Cleo")
}
