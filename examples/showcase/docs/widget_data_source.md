A data source gives a data grid its rows in parts: one page at a time, in the
background, with search, filter and sort done where the data is. Use one when
the rows come from a server or a database, or when there are too many to hand
over at once.

There are three ways to get one:

- `InMemoryDataSource`, for rows the app already has. Good for a start and for
  tests.
- `GridOrmDataSource`, for a SQL database. It checks the query and writes the
  SQL parts.
- Your own type, for anything else.

The Data Grid Paging page explains the page bar, and how to page by position or
by cursor.

## Usage

```go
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
```

Make the source once and keep it in the app's state. The grid remembers the rows
it has loaded by its own `ID`. It does not notice a new `DataSource`, so show
other data in a grid with another `ID`.

## What the grid asks for

```go
type DataGridDataSource interface {
    Capabilities() GridDataCapabilities
    FetchData(req GridDataRequest) (GridDataResult, error)
    MutateData(req GridMutationRequest) (GridMutationResult, error)
}
```

- `Capabilities` says what the source can do. The grid asks once for each grid
  `ID`, and again after each save.
- `FetchData` loads one page. The grid calls it in a goroutine of its own, so it
  may take time. It must not touch the app's state.
- `MutateData` saves the rows the user added, changed or deleted with the CRUD
  toolbar. The grid calls it in a goroutine too.

`GridDataRequest`:

| Field     | Type             | Description                                                                       |
| --------- | ---------------- | --------------------------------------------------------------------------------- |
| Page      | GridPageRequest  | `GridOffsetPageReq` (StartIndex, EndIndex) or `GridCursorPageReq` (Cursor, Limit) |
| Query     | GridQueryState   | Search, filters and sorts                                                         |
| Signal    | *GridAbortSignal | `IsAborted()` is true once the grid no longer needs the answer                    |
| GridID    | string           | Effective ID of the grid                                                          |
| RequestID | uint64           | Grows with each request                                                           |

`GridDataResult`:

| Field         | Type      | Description                                                                                    |
| ------------- | --------- | ---------------------------------------------------------------------------------------------- |
| Rows          | []GridRow | The rows of the page                                                                           |
| RowCount      | int       | All rows that match the query, or -1 if not known                                              |
| NextCursor    | string    | By cursor: the next page, empty on the last one                                                |
| PrevCursor    | string    | By cursor: the page before, empty on the first one                                             |
| HasMore       | bool      | By position, when the total is not known: there is a next page. A full page turns ▶ on as well |
| ReceivedCount | int       | How many rows the page has. 0 takes the length of `Rows`                                       |

`GridDataCapabilities`:

| Field                    | Type | Description                              |
| ------------------------ | ---- | ---------------------------------------- |
| SupportsCursorPagination | bool | Can load pages by cursor                 |
| SupportsOffsetPagination | bool | Can load pages by position               |
| SupportsNumberedPages    | bool | Not used by the grid today               |
| RowCountKnown            | bool | `FetchData` tells the number of all rows |
| SupportsCreate           | bool | Can save new rows                        |
| SupportsUpdate           | bool | Can save changed rows                    |
| SupportsDelete           | bool | Can delete rows                          |
| SupportsBatchDelete      | bool | Not used by the grid today               |

## InMemoryDataSource

`NewInMemoryDataSource(rows)` can do everything: pages both ways, the total,
search, filter, sort, and saving changes into its `Rows`. Set its fields before
you give it to a grid.

| Field          | Type      | Description                                                  |
| -------------- | --------- | ------------------------------------------------------------ |
| Rows           | []GridRow | The rows                                                     |
| DefaultLimit   | int       | Rows per page for a request without a limit (100)            |
| LatencyMs      | int       | Waits this long before each answer, to try out a slow source |
| RowCountKnown  | bool      | Tell the number of all rows (true)                           |
| SupportsCursor | bool      | Pages by cursor (true)                                       |
| SupportsOffset | bool      | Pages by position (true)                                     |

The values in brackets are those of `NewInMemoryDataSource`. In a
`&InMemoryDataSource{...}` of your own, all switches are off: without
`SupportsCursor` or `SupportsOffset`, the bar shows the wrong row numbers.

## Your own source

### Pages by position

```go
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
```

### Pages by cursor

A cursor is a mark your server gives out, such as the ID of the last row of a
page. The grid does not read it; it only sends it back.

```go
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
```

### What to watch for

- Support at least one of the two ways to page.
- Set `RowCount` to -1 when you do not know it. Left at 0, it says that there
  are no rows: the bar shows `Rows 1-0/0`, and ▶ stays off.
- By cursor, set `NextCursor` and `PrevCursor`. Without them, ▶ or ◀ stays off.
  `HasMore` is not enough.
- Return an error when a page cannot be loaded. The grid shows `Error` and a
  `Retry` button, but not your error's text, which may name tables or servers.
  Read the text with `GetSourceStats`.
- In long work, check `req.Signal.IsAborted()` now and then, and stop when it is
  true. The grid gives up a request when the user searches, sorts, filters or
  uses Jump before it is done. It also drops a late answer by itself.

## GridOrmDataSource

`GridOrmDataSource` stands between the grid and your SQL. It drops sorts and
filters on columns that do not allow them, and `BuildSQL` turns the rest into
SQL parts with `?` in place of the values. You run the query.

```go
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
```

`parts.WhereSQL` and `parts.OrderSQL` come without the words `where` and
`order by`, and are empty when there is nothing to filter or sort. `LimitSQL` is
`limit ?`, and `OffsetSQL` is `offset ?`. `parts.Params` holds the values in the
order of their `?`, all as strings; the last two are the limit and the offset.

A search or filter text of more than 500 characters is an error, so the grid
shows `Error`.

| Field          | Type                | Description                                                              |
| -------------- | ------------------- | ------------------------------------------------------------------------ |
| Columns        | []GridOrmColumnSpec | The columns and their database fields                                    |
| FetchFn        | GridOrmFetchFn      | Loads a page (required)                                                  |
| CreateFn       | GridOrmCreateFn     | Saves new rows                                                           |
| UpdateFn       | GridOrmUpdateFn     | Saves changed rows                                                       |
| DeleteFn       | GridOrmDeleteFn     | Deletes one row                                                          |
| DeleteManyFn   | GridOrmDeleteManyFn | Deletes several rows at once; used instead of `DeleteFn` if both are set |
| DefaultLimit   | int                 | Rows per page for a request without a limit (0: 100)                     |
| SupportsOffset | bool                | Pages by position too. By cursor always works                            |
| RowCountKnown  | bool                | `FetchFn` tells the number of all rows                                   |

A change the source has no function for cannot be saved.

`GridOrmColumnSpec`:

| Field           | Type     | Description                                                                        |
| --------------- | -------- | ---------------------------------------------------------------------------------- |
| ID              | string   | The `ID` of the grid's column                                                      |
| DBField         | string   | The field in the database: letters, digits and `_`, with at most one dot           |
| Sortable        | bool     | Sorts on this column reach the query                                               |
| Filterable      | bool     | Filters on this column reach the query                                             |
| QuickFilter     | bool     | The search field looks in this column                                              |
| CaseInsensitive | bool     | Compare with `lower(field)`                                                        |
| AllowedOps      | []string | Some of `contains`, `equals`, `starts_with`, `ends_with`. Empty allows all of them |

Paging by cursor works without cursors of your own: set `HasMore`, and the
source makes a cursor from the position. Set `NextCursor` and `PrevCursor` in
`GridOrmPage` to use your own.

## State of the source

`datagrid.GetSourceStats(w, gridID)` tells what the source of a grid is doing.
`gridID` is the effective ID of the grid: `people`, or `detail:people` in a
container with the ID `detail`. For an ID that is not a grid with a source, all
values are zero.

| Value          | Type   | Description                                     |
| -------------- | ------ | ----------------------------------------------- |
| Loading        | bool   | A page is loading                               |
| RowCount       | *int   | All rows, or nil if not known                   |
| ReceivedCount  | int    | Rows in the page shown                          |
| RequestCount   | int    | Pages asked for                                 |
| CancelledCount | int    | Requests the grid gave up                       |
| StaleDropCount | int    | Late answers the grid dropped                   |
| LoadError()    | string | Why the last page could not be loaded, or empty |
| HasMore()      | bool   | The source's `HasMore` for the page shown       |

A change that cannot be saved goes to the grid's `OnCRUDError`.
