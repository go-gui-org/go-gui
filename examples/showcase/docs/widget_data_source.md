A data source provides rows to the grid in chunks, called "pages". It also
answers the grid's search, filter and sort requests. All of this happens
asynchronously, so the window does not freeze while rows load. Without a data
source, you give the grid all rows at once in the plain `Rows` field.

Usually you use a data source with a database or a server, and query it for each
page. There are two built-in variants:

- `InMemoryDataSource`, for simple use cases and tests. It keeps all rows in
  memory.
- `GridOrmDataSource`, for SQL databases. It translates the grid's requests into
  the parts of a SQL query, which your code then runs.

You can also provide your own type that implements the
`datagrid.DataGridDataSource` interface.

The Data Grid Paging page explains how the page bar works, and how to page by
position or by cursor.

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

The view function runs again each time the window updates. Create the source
outside of it, and keep it in the app's state.

When you switch the data source, also change the grid's `ID`. The grid keeps its
loaded rows under that `ID`, so with the same `ID` it goes on showing the old
rows.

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

By cursor, it makes markers such as `i:50`, which means position 50. To open the
grid there, set the grid's `Cursor` to `i:50`. Any other marker is an error.

## GridOrmDataSource

`GridOrmDataSource` stands between the grid and your SQL database. `BuildSQL`
turns the user's search, filters and sorting into SQL. You write the rest of the
query and run it.

First decide how your query finds a page. You tell the source by the function
you set:

| You set           | You receive          | You return                                 |
| ----------------- | -------------------- | ------------------------------------------ |
| `FetchByPosition` | `Offset` and `Limit` | The rows                                   |
| `FetchByCursor`   | `Cursor` and `Limit` | The rows, and the next and previous cursor |

The grid asks only in a way you have a function for. If you set both, the grid's
`PaginationKind` picks one. If you set none, `NewGridOrmDataSource` returns an
error.

By position is simpler, and the page bar can jump to a row. By cursor stays fast
in very large tables, also on the last page.

### SQL pages by position

`Offset` is how many rows to skip. On the second page of three rows each, the
query ends with `LIMIT 3 OFFSET 3`.

```go
// peopleDB runs the app's SQL.
type peopleDB interface {
	// Rows runs a query that selects id and full_name.
	Rows(query string, args ...any) ([]datagrid.GridRow, error)
	// Count runs a query that counts rows.
	Count(query string, args ...any) (int, error)
}

// peopleByPosition finds a page with LIMIT and OFFSET.
type peopleByPosition struct {
	db  peopleDB
	src *datagrid.GridOrmDataSource
}

func newPeopleByPosition(db peopleDB) (*datagrid.GridOrmDataSource, error) {
	p := &peopleByPosition{db: db}
	var err error
	p.src, err = datagrid.NewGridOrmDataSource(datagrid.GridOrmDataSource{
		Columns: []datagrid.GridOrmColumnSpec{
			{ID: "name", DBField: "full_name", Sortable: true, QuickFilter: true, CaseInsensitive: true},
		},
		RowCountKnown:   true,
		FetchByPosition: p.fetch, // I find a page by its position.
	})
	return p.src, err
}

func (p *peopleByPosition) fetch(spec datagrid.GridOrmPositionSpec, _ *gui.GridAbortSignal) (datagrid.GridOrmPositionPage, error) {
	parts, err := p.src.BuildSQL(spec.Query) // What does the user search and sort?
	if err != nil {
		return datagrid.GridOrmPositionPage{}, err
	}
	where, order := "", "id"
	if parts.WhereSQL != "" {
		where = " WHERE " + parts.WhereSQL
	}
	if parts.OrderSQL != "" {
		order = parts.OrderSQL + ", id" // id keeps equal names in a fixed order
	}

	rows, err := p.db.Rows("SELECT id, full_name FROM people"+where+" ORDER BY "+order+" LIMIT ? OFFSET ?",
		append(parts.Params, spec.Limit, spec.Offset)...)
	if err != nil {
		return datagrid.GridOrmPositionPage{}, err
	}
	total, err := p.db.Count("SELECT count(*) FROM people"+where, parts.Params...)
	return datagrid.GridOrmPositionPage{Rows: rows, RowCount: total}, err
}
```

### SQL pages by cursor

The cursor is a marker that only you make and only you read. The grid keeps it
and gives it back unchanged. Here it is the ID of the first row on the page. If
that is Dan with the ID 640, the query contains `id >= 640`.

```go
// peopleByCursor finds a page by the ID of its first row.
type peopleByCursor struct {
	db  peopleDB // as above
	src *datagrid.GridOrmDataSource
}

func newPeopleByCursor(db peopleDB) (*datagrid.GridOrmDataSource, error) {
	p := &peopleByCursor{db: db}
	var err error
	p.src, err = datagrid.NewGridOrmDataSource(datagrid.GridOrmDataSource{
		Columns: []datagrid.GridOrmColumnSpec{
			// Not Sortable: the marker is an ID, so the order is by ID.
			{ID: "name", DBField: "full_name", QuickFilter: true, CaseInsensitive: true},
		},
		FetchByCursor: p.fetch, // I find a page by my marker.
	})
	return p.src, err
}

func (p *peopleByCursor) fetch(spec datagrid.GridOrmCursorSpec, _ *gui.GridAbortSignal) (datagrid.GridOrmCursorPage, error) {
	parts, err := p.src.BuildSQL(spec.Query) // What does the user search?
	if err != nil {
		return datagrid.GridOrmCursorPage{}, err
	}
	where := " WHERE "
	if parts.WhereSQL != "" {
		where += parts.WhereSQL + " AND "
	}
	firstID := spec.Cursor // our marker, for example "640"
	if firstID == "" {
		firstID = "0" // the first page
	}

	// The page, and one row more: that is where the next page starts.
	rows, err := p.db.Rows("SELECT id, full_name FROM people"+where+"id >= ? ORDER BY id LIMIT ?",
		append(parts.Params, firstID, spec.Limit+1)...)
	if err != nil {
		return datagrid.GridOrmCursorPage{}, err
	}
	// Walk back one page: the last row is where the page before starts.
	before, err := p.db.Rows("SELECT id, full_name FROM people"+where+"id < ? ORDER BY id DESC LIMIT ?",
		append(parts.Params, firstID, spec.Limit)...)
	if err != nil {
		return datagrid.GridOrmCursorPage{}, err
	}

	page := datagrid.GridOrmCursorPage{Rows: rows, RowCount: -1} // We do not count them.
	if len(rows) > spec.Limit {
		page.NextCursor = rows[spec.Limit].ID
		page.Rows = rows[:spec.Limit]
	}
	if len(before) > 0 {
		page.PrevCursor = before[len(before)-1].ID
	}
	return page, nil
}
```

To let the user sort by name, put the name into the marker too. The section
"Pages by cursor" below shows the query for that.

### What BuildSQL returns

- `WhereSQL` is the search and the filters, `OrderSQL` the sorting. They come
  without the words `WHERE` and `ORDER BY`, and are empty when there is nothing
  to search or sort.
- `Params` holds the values for the `?` in `WhereSQL`. Put your own values
  behind them, as the examples do.

Sorts and filters on columns that do not allow them are left out. A search or
filter text of more than 500 characters is an error, so the grid shows `Error`.

### Fields

| Field           | Type                     | Description                                                              |
| --------------- | ------------------------ | ------------------------------------------------------------------------ |
| Columns         | []GridOrmColumnSpec      | The columns and their database fields                                    |
| FetchByPosition | GridOrmFetchByPositionFn | Loads a page by position                                                 |
| FetchByCursor   | GridOrmFetchByCursorFn   | Loads a page by cursor                                                   |
| CreateFn        | GridOrmCreateFn          | Saves new rows                                                           |
| UpdateFn        | GridOrmUpdateFn          | Saves changed rows                                                       |
| DeleteFn        | GridOrmDeleteFn          | Deletes one row                                                          |
| DeleteManyFn    | GridOrmDeleteManyFn      | Deletes several rows at once; used instead of `DeleteFn` if both are set |
| DefaultLimit    | int                      | Rows per page for a request without a limit (0: 100)                     |
| RowCountKnown   | bool                     | Your function tells the number of all rows                               |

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

## Provide your own data source

To get rows from anywhere else, implement the `datagrid.DataGridDataSource`
interface. It has three functions:

- `Capabilities` tells the grid what the data source supports. The grid asks for
  it when it first appears, and again after each save.
- `FetchData` loads one page. It is called in a goroutine, apart from the main
  GUI goroutine. It must never touch the app's state. It only returns the
  requested rows, or an error.
- `MutateData` saves the changes a user made with the CRUD toolbar. It is also
  called in a goroutine, so the same rule applies.

### Capabilities

Think of it as the data source answering the question "What can you do?".
Anything you leave out means "no".

```go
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
```

Support at least one of the two ways to page. `SupportsNumberedPages` and
`SupportsBatchDelete` exist too, but the grid does not use them today.

### FetchData: what you receive

`FetchData` receives a `GridDataRequest`. These three fields matter most:

**`Page`** says which rows the grid wants. It comes in one of two forms:

- By position, `GridOffsetPageReq`: a zero-based range, with `EndIndex`
  excluded. `StartIndex: 50` and `EndIndex: 100` means "get the rows 50 to 99".
  The page bar counts from 1, so it shows them as `Rows 51-100`.
- By cursor, `GridCursorPageReq`: a marker and a number of rows. `Cursor: "640"`
  and `Limit: 50` means "get 50 rows, starting at this marker". For the first
  page, the cursor is empty.

**`Query`** contains the user's search, filter and sorting criteria. Your data
source must return only the rows that match, in the requested order.

**`Signal`** tells your data source about a cancellation. If
`Signal.IsAborted()` returns true, stop the current request and return. The grid
ignores the answer to a cancelled request, so it does not matter what you
return.

`GridID` and `RequestID` are additional metadata, useful for logging for
example.

### FetchData: what you return

`Rows` are the rows of this page.

`RowCount` is the total number of rows: all rows in the database, or, with a
search or filter, all rows that match it. The page bar needs it for
`Rows 51-100/4,200` by position and `Page 2/84` by cursor. If you do not know
it, return `-1`, and the bar shows `Rows 51-100/?` or `Page 2`. Do not leave it
out: Go's default value is 0, and then the grid thinks that there are no more
rows. By position, the user could not go past the first page.

`NextCursor` and `PrevCursor` are only for pages by cursor, explained below.

`HasMore` is only for pages by position with a total you do not know. Set it to
true if there is a next page.

If a page cannot be loaded, return an error. The grid shows `Error` and a
`Retry` button, but not the text of your error, because it may name tables or
servers. You can read that text with `GetSourceStats`, described below.

### Pages by position

The grid keeps track of where it is. You only hand over the rows it asks for.

Take a list of seven names and a grid with three rows per page:

| The user  | The grid asks for            | You return     | The page bar shows |
| --------- | ---------------------------- | -------------- | ------------------ |
| opens it  | `StartIndex: 0, EndIndex: 3` | Ada, Ben, Cleo | `Rows 1-3/7`       |
| presses ▶ | `StartIndex: 3, EndIndex: 6` | Dan, Eva, Finn | `Rows 4-6/7`       |
| presses ▶ | `StartIndex: 6, EndIndex: 9` | Gus            | `Rows 7-7/7`       |

```go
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
```

With a database, pass the same numbers on. `LIMIT` is how many rows to take, and
`OFFSET` how many to skip:

```sql
SELECT id, name FROM customers ORDER BY name, id LIMIT 3 OFFSET 3
```

The numbers are places in the sorted list, not IDs, so gaps between the IDs do
not matter. Always write an `ORDER BY`. Without it, a database may return the
rows in any order, and pages could repeat or skip rows.

The database walks past all the rows it skips. With a few thousand rows, you
will not notice. In a very large table, pages far back get slower and slower.
Then page by cursor.

### Pages by cursor

A cursor is a marker for the place where a page starts. You make it up, and the
grid gives it back to you:

1. You return the first page, and in `NextCursor` the marker for the next one.
2. The user presses ▶, and the grid sends you that marker as `Cursor`.
3. You return the page that starts there. Now you also set `PrevCursor`, the
   marker for the page before. The grid sends it when the user presses ◀.

Leave `NextCursor` empty on the last page and `PrevCursor` empty on the first.
That turns ▶ or ◀ off.

The marker contains the value you sort by, plus the ID. If you sort by ID, the
ID is enough. With an index on the columns you sort by, the database goes
straight to that place, so the last page is as fast as the first. Here the page
starts with Dan, who has the ID 640:

| The user            | The query for this page                                                  |
| ------------------- | ------------------------------------------------------------------------ |
| does nothing        | `WHERE id >= 640 ORDER BY id`                                            |
| searches for Berlin | `WHERE city = 'Berlin' AND id >= 640 ORDER BY id`                        |
| sorts by name       | `WHERE (name, id) >= ('Dan', 640) ORDER BY name, id`                     |
| does both           | `WHERE city = 'Berlin' AND (name, id) >= ('Dan', 640) ORDER BY name, id` |

A search adds a condition. Sorting changes the `ORDER BY`, and the marker has to
match it. When the user changes the search or the sorting, the grid starts again
at the first page, with an empty cursor.

The marker can be any text. The grid does not read it, it only sends it back.

The grid does not know where in the list it is, but it counts the pages: the
page bar shows `Page 2/84`. Return full pages, except for the last one, or the
count does not fit and the bar shows only the total. There is no Jump field.

If your server already gives you cursors, as many web services do, pass them on
as they are.

### A complete example

It shows a table sorted by ID, and looks for the text in the search field.

```go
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
func marker(c customer) string { return strconv.Itoa(c.ID) }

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
		id, err := strconv.Atoi(page.Cursor)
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
```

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
