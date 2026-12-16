package datagrid_test

import (
	"errors"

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

// doc:snippet-begin source-by-position
//
// Quoted in widget_data_source.md under "Pages by position".

// ticketServer is the app's client for its server.
type ticketServer interface {
	// Tickets returns up to count tickets from position first on, and
	// how many tickets match the query in all.
	Tickets(first, count int, query datagrid.GridQueryState) (rows []datagrid.GridRow, total int, err error)
}

type ticketSource struct{ Server ticketServer }

func (s ticketSource) Capabilities() datagrid.GridDataCapabilities {
	return datagrid.GridDataCapabilities{
		SupportsOffsetPagination: true,
		RowCountKnown:            true,
	}
}

func (s ticketSource) FetchData(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
	page, ok := req.Page.(datagrid.GridOffsetPageReq)
	if !ok {
		return datagrid.GridDataResult{}, errors.New("tickets: not a page by position")
	}
	rows, total, err := s.Server.Tickets(page.StartIndex, page.EndIndex-page.StartIndex, req.Query)
	if err != nil {
		return datagrid.GridDataResult{}, err
	}
	return datagrid.GridDataResult{Rows: rows, RowCount: total}, nil
}

func (s ticketSource) MutateData(datagrid.GridMutationRequest) (datagrid.GridMutationResult, error) {
	return datagrid.GridMutationResult{}, errors.New("tickets: read only")
}

// doc:snippet-end source-by-position

// doc:snippet-begin source-by-cursor
//
// Quoted in widget_data_source.md under "Pages by cursor".

// messageServer is the app's client for its server.
type messageServer interface {
	// Messages returns up to count messages from a cursor on; "" is the
	// first page. next and prev are the cursors of the pages around it,
	// or "" at the end and at the start.
	Messages(cursor string, count int, query datagrid.GridQueryState) (rows []datagrid.GridRow, next, prev string, err error)
}

type messageSource struct{ Server messageServer }

func (s messageSource) Capabilities() datagrid.GridDataCapabilities {
	return datagrid.GridDataCapabilities{SupportsCursorPagination: true}
}

func (s messageSource) FetchData(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
	page, ok := req.Page.(datagrid.GridCursorPageReq)
	if !ok {
		return datagrid.GridDataResult{}, errors.New("messages: not a page by cursor")
	}
	rows, next, prev, err := s.Server.Messages(page.Cursor, page.Limit, req.Query)
	if err != nil {
		return datagrid.GridDataResult{}, err
	}
	return datagrid.GridDataResult{
		Rows:       rows,
		NextCursor: next,
		PrevCursor: prev,
		RowCount:   -1, // This server does not count its messages.
	}, nil
}

func (s messageSource) MutateData(datagrid.GridMutationRequest) (datagrid.GridMutationResult, error) {
	return datagrid.GridMutationResult{}, errors.New("messages: read only")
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
