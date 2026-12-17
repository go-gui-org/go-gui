package datagrid_test

import (
	"errors"
	"strconv"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// This file is the source of the Go blocks in the showcase guides
// widget_data_paging.md and widget_data_source.md (#1578). Each block
// is a marked region here, quoted byte for byte and pinned by
// examples/showcase/sound_snippet_test.go. The tests in
// data_source_doc_test.go run them in a window and check what the
// guides say about them.

// doc:snippet-begin source-paging
//
// Quoted in widget_data_paging.md under "Pages from a data source", in
// widget_data_source.md under "Usage" and in widget_data_grid.md under
// "With DataSource".

// ordersApp is the app's own state. It keeps the source: make it once,
// not on every frame.
type ordersApp struct {
	Source    datagrid.DataGridDataSource
	Selection datagrid.GridSelection
}

func newOrdersApp(orders []datagrid.GridRow) *ordersApp {
	return &ordersApp{Source: datagrid.NewInMemoryDataSource(orders)}
}

func ordersGrid(w *gui.Window) gui.View {
	app := gui.State[ordersApp](w)
	return datagrid.New(w, datagrid.DataGridCfg{
		ID:     "orders",
		Sizing: gui.FillFill,
		Columns: []datagrid.GridColumnCfg{
			{ID: "number", Title: "Order"},
			{ID: "customer", Title: "Customer"},
		},
		DataSource:     app.Source,
		PaginationKind: datagrid.GridPaginationOffset,
		PageLimit:      50,
		Selection:      app.Selection,
		// The Jump field selects the row it goes to, so it works only
		// with this callback.
		OnSelectionChange: func(sel datagrid.GridSelection, ctx gui.EventCtx) {
			gui.State[ordersApp](ctx.Window).Selection = sel
		},
	})
}

// doc:snippet-end source-paging

// doc:snippet-begin rows-paging
//
// Quoted in widget_data_paging.md under "Pages of rows the app holds".

const carsPerPage = 20

// carsApp is the app's own state. Page is the page shown, from 0.
type carsApp struct {
	Cars []datagrid.GridRow
	Page int
}

func carsPage(w *gui.Window) gui.View {
	app := gui.State[carsApp](w)
	lastPage := max(0, (len(app.Cars)-1)/carsPerPage)
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill,
		Content: []gui.View{
			datagrid.New(w, datagrid.DataGridCfg{
				ID:     "cars",
				Sizing: gui.FillFill,
				Columns: []datagrid.GridColumnCfg{
					{ID: "model", Title: "Model"},
				},
				Rows:      app.Cars,
				PageSize:  carsPerPage,
				PageIndex: app.Page,
				OnPageChange: func(page int, ctx gui.EventCtx) {
					gui.State[carsApp](ctx.Window).Page = page
				},
			}),
			// A control of the app's own changes the same field.
			gui.Button(gui.ButtonCfg{
				ID:       "last-page",
				Disabled: app.Page >= lastPage,
				Content:  []gui.View{gui.Text(gui.TextCfg{Text: "Last page"})},
				OnClick: func(ctx gui.EventCtx) {
					gui.State[carsApp](ctx.Window).Page = lastPage
					ctx.Consume()
				},
			}),
		},
	})
}

// doc:snippet-end rows-paging

// doc:snippet-begin source-capabilities
//
// Quoted in widget_data_source.md under "Capabilities".

func customerCapabilities() datagrid.GridDataCapabilities {
	return datagrid.GridDataCapabilities{
		SupportsOffsetPagination: true, // I understand "rows 50 to 99".
		SupportsCursorPagination: true, // I understand "50 rows from this marker on".
		RowCountKnown:            true, // I can tell you the total number of rows.
		SupportsCreate:           true, // I can save new rows.
		SupportsUpdate:           true, // I can save changed rows.
		SupportsDelete:           true, // I can delete rows.
	}
}

// doc:snippet-end source-capabilities

// doc:snippet-begin source-by-position
//
// Quoted in widget_data_source.md under "Pages by position".

var names = []string{"Ada", "Ben", "Cleo", "Dan", "Eva", "Finn", "Gus"}

type nameSource struct{}

func (nameSource) Capabilities() datagrid.GridDataCapabilities {
	return datagrid.GridDataCapabilities{
		SupportsOffsetPagination: true, // I understand "rows 3 to 5".
		RowCountKnown:            true, // I can tell you the total number of rows.
	}
}

func (nameSource) FetchData(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
	page, ok := req.Page.(datagrid.GridOffsetPageReq) // From where to where?
	if !ok {
		return datagrid.GridDataResult{}, errors.New("names: not a page by position")
	}
	start := min(page.StartIndex, len(names))
	end := min(page.EndIndex, len(names)) // Do not go past the last name.

	var rows []datagrid.GridRow
	for _, name := range names[start:end] {
		rows = append(rows, datagrid.GridRow{ID: name, Cells: map[string]string{"name": name}})
	}
	return datagrid.GridDataResult{Rows: rows, RowCount: len(names)}, nil
}

func (nameSource) MutateData(datagrid.GridMutationRequest) (datagrid.GridMutationResult, error) {
	return datagrid.GridMutationResult{}, errors.New("names: read only")
}

// doc:snippet-end source-by-position

// doc:snippet-begin source-by-cursor
//
// Quoted in widget_data_source.md under "A complete example".

type customer struct {
	ID   int
	Name string
}

// customerSource shows a large table, sorted by ID.
type customerSource struct {
	// Query runs a query that selects id and name.
	Query func(query string, args ...any) ([]customer, error)
}

// marker makes the cursor for the page that starts with this customer.
func marker(c customer) string { return "id:" + strconv.Itoa(c.ID) }

func (s customerSource) Capabilities() datagrid.GridDataCapabilities {
	return datagrid.GridDataCapabilities{SupportsCursorPagination: true}
}

func (s customerSource) FetchData(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
	page, ok := req.Page.(datagrid.GridCursorPageReq)
	if !ok {
		return datagrid.GridDataResult{}, errors.New("customers: not a page by cursor")
	}
	// Where does the page start? An empty cursor is the first page.
	start := 0
	if page.Cursor != "" {
		id, err := strconv.Atoi(strings.TrimPrefix(page.Cursor, "id:"))
		if err != nil {
			return datagrid.GridDataResult{}, err
		}
		start = id
	}
	search := "%" + req.Query.QuickFilter + "%"

	// The page, and one row more: that is where the next page starts.
	found, err := s.Query(`SELECT id, name FROM customers
		WHERE name LIKE ? AND id >= ?
		ORDER BY id LIMIT ?`, search, start, page.Limit+1)
	if err != nil {
		return datagrid.GridDataResult{}, err
	}
	// Walk back one page: the last row is where the page before starts.
	before, err := s.Query(`SELECT id, name FROM customers
		WHERE name LIKE ? AND id < ?
		ORDER BY id DESC LIMIT ?`, search, start, page.Limit)
	if err != nil {
		return datagrid.GridDataResult{}, err
	}

	result := datagrid.GridDataResult{RowCount: -1} // We do not count them.
	if len(found) > page.Limit {
		result.NextCursor = marker(found[page.Limit])
		found = found[:page.Limit]
	}
	if len(before) > 0 {
		result.PrevCursor = marker(before[len(before)-1])
	}
	for _, c := range found {
		result.Rows = append(result.Rows, datagrid.GridRow{
			ID:    strconv.Itoa(c.ID),
			Cells: map[string]string{"name": c.Name},
		})
	}
	return result, nil
}

func (s customerSource) MutateData(datagrid.GridMutationRequest) (datagrid.GridMutationResult, error) {
	return datagrid.GridMutationResult{}, errors.New("customers: read only")
}

// doc:snippet-end source-by-cursor

// doc:snippet-begin source-orm
//
// Quoted in widget_data_source.md under "GridOrmDataSource".

// peopleDB runs the app's SQL.
type peopleDB interface {
	// People runs the query with these parts, and counts the rows that
	// match parts.WhereSQL.
	People(parts datagrid.GridOrmSQLBuilder) (rows []datagrid.GridRow, total int, err error)
}

func newPeopleSource(db peopleDB) (*datagrid.GridOrmDataSource, error) {
	var src *datagrid.GridOrmDataSource
	src, err := datagrid.NewGridOrmDataSource(datagrid.GridOrmDataSource{
		Columns: []datagrid.GridOrmColumnSpec{
			{ID: "name", DBField: "full_name", Sortable: true, Filterable: true, QuickFilter: true, CaseInsensitive: true},
			{ID: "score", DBField: "score", Sortable: true},
		},
		SupportsOffset: true,
		RowCountKnown:  true,
		FetchFn: func(spec datagrid.GridOrmQuerySpec, _ *gui.GridAbortSignal) (datagrid.GridOrmPage, error) {
			parts, errParts := src.BuildSQL(spec)
			if errParts != nil {
				return datagrid.GridOrmPage{}, errParts
			}
			rows, total, errQuery := db.People(parts)
			if errQuery != nil {
				return datagrid.GridOrmPage{}, errQuery
			}
			return datagrid.GridOrmPage{
				Rows:     rows,
				RowCount: total,
				// Pages by cursor need this: without it there is no
				// next page.
				HasMore: spec.Offset+len(rows) < total,
			}, nil
		},
	})
	return src, err
}

// doc:snippet-end source-orm
