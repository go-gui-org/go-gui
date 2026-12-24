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

When you give the grid another source, it starts over: it asks the new source
what it can do and loads its first page. The rows of the old source go at once,
and so do changes the user has not saved and the selection. The grid sees a new
source by comparing it with the old one. Keep a source as a pointer, such as
`&customerSource{...}`: Go cannot compare a struct that holds a function or a
map, and the grid then does not notice the change.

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
`SupportsCursor` or `SupportsOffset`, the grid shows `Error`.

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
		firstID = "0" // the first page: our IDs start at 1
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

In this example, the user can search but not sort. The list is always in the
order of the IDs, so the ID is enough as a marker.

The marker needs the values the list is sorted by. If the user should also sort
by name, put the name and the ID into it, such as `Dan` and `640`. The ID is
needed because there may be more than one Dan. "Pages by cursor" below shows the
query.

### What the examples leave out

The SQL in this guide is complete and works, but it is kept simple. In a large
table, you will want to make it faster:

- **Indexes.** Create one on the columns the user can sort by, together with the
  ID. Without it, the database reads and sorts the whole table for each page.
  The search looks for text anywhere in a name, and a normal index does not help
  with that. Many databases have a special index for it, often called a
  full-text or trigram index.
- **Counting.** The example by position runs `SELECT count(*)` again for each
  page. You can keep the total in a small table of its own, and let a trigger
  update it when rows are added or deleted. That gives you the total of all
  rows, but not of a search. For a search, count once and remember the result
  until the search changes. Or do not count at all and return `-1`, as the
  example by cursor does.
- **Cancelled requests.** When the user changes the search before a page has
  arrived, the examples still finish the query. The second parameter of your
  function, here `_`, tells you about this. Check it between two queries, and
  stop when its `IsAborted()` returns true.
- **Search characters.** The complete example further down puts the search text
  into `LIKE` as it is. There, `%` and `_` stand for any text, so a search for
  `_` finds every name. `BuildSQL` escapes these characters for you. Do the same
  in SQL you write yourself.

How to do this depends on your database.

### What BuildSQL returns

- `WhereSQL` is the search and the filters, `OrderSQL` the sorting. They come
  without the words `WHERE` and `ORDER BY`, and are empty when there is nothing
  to search or sort.
- `Params` holds the values for the `?` in `WhereSQL`. Put your own values
  behind them, as the examples do.

Sorts and filters on columns that do not allow them are left out. A search or
filter text of more than 500 characters is an error, so the grid shows `Error`.

### Fields

| Field           | Type                                                  | Description                                             |
| --------------- | ----------------------------------------------------- | ------------------------------------------------------- |
| Columns         | []GridOrmColumnSpec                                   | The columns and their database fields                   |
| FetchByPosition | GridOrmFetchByPositionFn                              | Loads a page by position                                |
| FetchByCursor   | GridOrmFetchByCursorFn                                | Loads a page by cursor                                  |
| Save            | func(GridMutationRequest) (GridMutationResult, error) | Saves what the user changed, see "Saving changes" below |
| SupportsCreate  | bool                                                  | `Save` can save new rows                                |
| SupportsUpdate  | bool                                                  | `Save` can save changed cells                           |
| SupportsDelete  | bool                                                  | `Save` can delete rows                                  |
| DefaultLimit    | int                                                   | Rows per page for a request without a limit (0: 100)    |
| RowCountKnown   | bool                                                  | Your function tells the number of all rows              |

If you set `Save` without one of the three switches, or a switch without `Save`,
`NewGridOrmDataSource` returns an error.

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
  it when it first appears, after each save, and when it gets another source.
- `FetchData` loads one page. It is called in a goroutine, apart from the main
  GUI goroutine. It must never touch the app's state. It only returns the
  requested rows, or an error.
- `MutateData` saves the changes a user made with the CRUD toolbar. It is also
  called in a goroutine, so the same rule applies. "Saving changes" below shows
  how to write it.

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

Support at least one of the two ways to page. A source that supports neither
gets no request: the grid shows `Error`, and `LoadError` says what is missing.
If your source has no pages at all, see "A source that does not page" below.

In the names of the grid's types, pages by position are called offset:
`SupportsOffsetPagination`, `GridOffsetPageReq` and `GridPaginationOffset`.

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
rows. By position, the user could not go past the first page. The grid takes the
total only from here: `RowCount` in the grid's settings is for `Rows`.

`NextCursor` and `PrevCursor` are only for pages by cursor, explained below.

`HasMore` is only for pages by position with a total you do not know. Set it to
true if there is a next page. Without a total, ▶ goes by it alone, from the
first page on: a source that leaves it false stops at the first page.

If a page cannot be loaded, return an error. The grid shows `Error` and a
`Retry` button, but not the text of your error, because it may name tables or
servers. You can read that text with `GetSourceStats`, described below. To log
or report each failure once, set the grid's `OnLoadError`: it runs once for each
fetch that fails, also when a retry fails with the same text, and not for a
fetch that a newer one replaced.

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

### A source that does not page

Some sources return all their rows at once: a small table, or a web service
without pages. There are two ways to show them:

- **All rows fit in memory.** Load them once and give them to
  `NewInMemoryDataSource`. The grid then pages, searches and sorts in memory.
- **The source returns all rows for each request.** Set
  `SupportsOffsetPagination`, return all rows whatever range the grid asks for,
  and set `RowCount`. A page with more rows than the grid asked for, or with as
  many rows as its `RowCount`, counts as all rows, from the first one. The grid
  shows them on one page, with ▶ greyed out, and Jump selects a row among them.
  The search, filters and sorting in `Query` are still yours to apply. Without
  `RowCount`, the bar shows `?` as the total, and a page with exactly as many
  rows as asked for does not count as all rows: the grid offers ▶, and asks for
  the next page.

### A complete example

It shows a table sorted by ID, and looks for the text in the search field. The
SQL is kept simple here too, see "What the examples leave out" above.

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
	// Where does the page start? An empty cursor is the first page:
	// our IDs start at 1.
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

## Saving changes

The user can add, change and delete rows right in the grid. The grid collects
these changes. Nothing reaches your database until the user presses Save.

The user can go to other pages, search and sort in between. The grid remembers
the changes by the `ID` of the row and shows them again when the row is back on
the screen. New rows stay at the top until they are saved. Save sends the
changes of all pages, and Cancel drops them all.

Delete takes all selected rows, also those on other pages. The toolbar shows how
many are selected.

### The grid

`ShowCRUDToolbar` shows the buttons above the rows, and `Editable` lets the user
change a column:

```go
// customersApp is the app's own state.
type customersApp struct {
	Source    datagrid.DataGridDataSource
	Selection datagrid.GridSelection
}

func customersGrid(w *gui.Window) gui.View {
	app := gui.State[customersApp](w)
	return datagrid.New(w, datagrid.DataGridCfg{
		ID:     "customers",
		Sizing: gui.FillFill,
		Columns: []datagrid.GridColumnCfg{
			{ID: "name", Title: "Name", Editable: true},
		},
		DataSource:      app.Source,
		PageLimit:       50,
		ShowCRUDToolbar: true, // Add, Delete, Save and Cancel
		Selection:       app.Selection,
		// The Delete button deletes the selected rows.
		OnSelectionChange: func(sel datagrid.GridSelection, ctx gui.EventCtx) {
			gui.State[customersApp](ctx.Window).Selection = sel
		},
	})
}
```

What your source cannot save, the user cannot change. The grid looks at
`Capabilities`:

- Without `SupportsCreate`, the Add button and the Insert key are off.
- Without `SupportsDelete`, Delete only drops new rows that are not saved yet.
- Without `SupportsUpdate`, only the cells of new rows can be edited.

Every row needs an `ID` of its own. A row without one can be seen but not
changed or deleted, because your source could not know which row is meant. Do
not use IDs that begin with `__draft_` or `__src_`: the grid makes such IDs
itself, for new rows and for rows without an ID.

### What the source receives

When the user presses Save, the grid calls the source once, with everything that
changed:

| The user      | You receive                                                             |
| ------------- | ----------------------------------------------------------------------- |
| added rows    | `NewRows`: the new rows, each with a temporary ID                       |
| changed cells | `Edits`: only the changed cells. `EditedRows`: the same rows as a whole |
| deleted rows  | `DeletedIDs`: the IDs of the deleted rows                               |

If the user only renamed Dan, you get one edit and nothing else:
`RowID: "640", ColID: "name", Value: "Daniel"`.

**Save everything, or save nothing and return an error.** With a database, do it
in one transaction.

### MutateData

This source adds saving to the complete example above:

```go
// customerTx is one database transaction.
type customerTx interface {
	// Insert adds a row and returns the ID the database gave it.
	Insert(query string, args ...any) (int, error)
	// Exec runs a query that changes or deletes rows.
	Exec(query string, args ...any) error
}

// customerTable loads its pages like customerSource, and can save.
type customerTable struct {
	customerSource
	// InTx runs save in a transaction. If save returns an error, the
	// database takes everything back.
	InTx func(save func(tx customerTx) error) error
}

func (s customerTable) Capabilities() datagrid.GridDataCapabilities {
	caps := s.customerSource.Capabilities()
	caps.SupportsCreate = true // I can save new rows.
	caps.SupportsUpdate = true // I can save changed rows.
	caps.SupportsDelete = true // I can delete rows.
	return caps
}

func (s customerTable) MutateData(req datagrid.GridMutationRequest) (datagrid.GridMutationResult, error) {
	var result datagrid.GridMutationResult
	err := s.InTx(func(tx customerTx) error {
		for _, row := range req.NewRows {
			id, err := tx.Insert("INSERT INTO customers (name) VALUES (?)", row.Cells["name"])
			if err != nil {
				return err
			}
			row.ID = strconv.Itoa(id) // replaces the grid's temporary ID
			result.Created = append(result.Created, row)
		}
		for _, edit := range req.Edits {
			if edit.ColID != "name" {
				return fmt.Errorf("customers: cannot change %q", edit.ColID)
			}
			if err := tx.Exec("UPDATE customers SET name = ? WHERE id = ?", edit.Value, edit.RowID); err != nil {
				return err
			}
		}
		for _, id := range req.DeletedIDs {
			if err := tx.Exec("DELETE FROM customers WHERE id = ?", id); err != nil {
				return err
			}
		}
		return nil
	})
	return result, err
}
```

With `GridOrmDataSource`, set `Save` to a function like this `MutateData`, and
say with `SupportsCreate`, `SupportsUpdate` and `SupportsDelete` what it can
save. List every column of the grid in `Columns`, or the source refuses new
rows.

### What you return

Return the new rows in `Created`, in the same order and with the IDs from your
database. Until then, the grid only has the temporary ones. If a row is missing
there, the grid shows `Save failed` and drops it from the changes, so that the
next Save does not store it twice.

For changed and deleted rows, it is enough to return no error.

After a save, the grid loads the page again. It then shows the new total, and
values your database changed itself. A new row moves to its place in the sorted
list, which may be on another page.

### When saving fails

Return an error. The grid keeps your text in `GetCRUDStats` and calls
`OnCRUDError` with it, for a log or a sound. All changes stay in the grid, so
the user can correct them and press Save again. The toolbar shows both, for
example `Save failed | Draft 0 Dirty 1 Delete 0`, until the next change.

The grid cannot tell which rows were wrong, so say it in your text. This source
saves only names that start with a capital letter, and lists the others. The app
reads the text from `GetCRUDStats` and shows it in a banner above the grid:

```go
// checkedTable saves like customerTable, but only names that start with a
// capital letter.
type checkedTable struct{ customerTable }

func (s checkedTable) MutateData(req datagrid.GridMutationRequest) (datagrid.GridMutationResult, error) {
	var refused []string
	for _, row := range req.NewRows {
		if !capitalized(row.Cells["name"]) {
			refused = append(refused, strconv.Quote(row.Cells["name"]))
		}
	}
	for _, edit := range req.Edits {
		if edit.ColID == "name" && !capitalized(edit.Value) {
			refused = append(refused, strconv.Quote(edit.Value))
		}
	}
	if len(refused) > 0 {
		// Save nothing. The grid keeps this text in GetCRUDStats.
		return datagrid.GridMutationResult{}, fmt.Errorf(
			"Not saved. Start these names with a capital letter: %s", strings.Join(refused, ", "))
	}
	return s.customerTable.MutateData(req)
}

func capitalized(name string) bool {
	first, _ := utf8.DecodeRuneInString(name)
	return unicode.IsUpper(first)
}

// customersPage shows the text of a failed save in a banner above the grid.
func customersPage(w *gui.Window) gui.View {
	stats := datagrid.GetCRUDStats(w, "customers")
	theme := w.Theme()
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFill,
		Spacing:    gui.SpacingSmall,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			gui.Row(gui.ContainerCfg{
				Sizing:    gui.FillFit,
				Padding:   gui.PaddingMedium,
				Radius:    gui.RadiusMedium,
				Color:     theme.ColorErrorSubtle,
				Invisible: stats.SaveError == "", // the grid clears it on Cancel, a change or a save
				Content: []gui.View{
					gui.Text(gui.TextCfg{Text: stats.SaveError, TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap}),
				},
			}),
			customersGrid(w),
		},
	})
}
```

If the user types `gus` in a new row and changes Dan to `dan`, the banner reads
`Not saved. Start these names with a capital letter: "gus", "dan"`. The grid
keeps the text until the user presses Cancel, changes something or saves again,
and the banner goes with it.

The text is yours to shape. If your app wants to do more than show it, for
example mark the refused rows, put their IDs in a form it can read back, such as
JSON. A new row has the grid's temporary ID from `NewRows`.

## Data that changes outside the grid

The grid loads its page again after a save. It cannot see other changes: a
rollback, SQL your app ran itself, or another program. Tell it with
`datagrid.ReloadSource(w, gridID)`, for example from a button:

```go
// refreshButton loads the page of the customers grid again.
func refreshButton() gui.View {
	return gui.Button(gui.ButtonCfg{
		ID:    "refresh",
		Label: "Refresh",
		OnClick: func(ctx gui.EventCtx) {
			datagrid.ReloadSource(ctx.Window, "customers")
			ctx.Consume()
		},
	})
}
```

The grid stays on its page, and the selection stays. Changes the user has not
saved stay too: the grid finds their rows in the new page by the `ID`, and shows
the other cells as they are now. Rows without an `ID` are known only by their
position, so the selection or an open editor can then be on another row. Give
every row an `ID` if your app stores the edits itself, through `OnCellEdit`.

If a load still runs, the grid gives it up and starts a new one. If the last
page failed to load, the grid asks for that page, as `Retry` does.

While a save runs, the grid loads nothing. A reload, another page or a search
waits until the save has ended, and a load that still runs starts again then.
Until then, `Loading` below is true.

Do not make a new source for this: with another source, the grid starts over on
the first page and drops the unsaved changes. And do not call `ReloadSource`
while your view builds, or the grid loads again on each frame.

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
| CanPrev        | bool   | ◀ of the page bar would move now                |
| CanNext        | bool   | ▶ of the page bar would move now                |
| FirstRow       | int    | First row on the screen by position, from 1     |
| LastRow        | int    | Last row on the screen by position              |
| Page           | int    | Page shown by cursor, or 0 if not known         |
| PageCount      | int    | Pages by cursor, or 0 without a total           |

`datagrid.SourcePrevPage(w, gridID)` and `SourceNextPage` do what ◀ and ▶ do,
and `datagrid.RetrySource(w, gridID)` asks again for a page that failed to load.
`datagrid.ReloadSource(w, gridID)` loads the page again in any case, see above.
"Your own page bar" on the Data Grid Paging page shows them in use.

A change that cannot be saved goes to the state of the save, below.

## State of the save

`datagrid.GetCRUDStats(w, gridID)` tells what the CRUD toolbar has not saved
yet. It takes the same `gridID`. For an ID that is not a grid, all values are
zero.

| Value     | Type   | Description                                                |
| --------- | ------ | ---------------------------------------------------------- |
| Saving    | bool   | A save runs                                                |
| SaveError | string | Why the last save failed, until Cancel, a change or a save |
| New       | int    | Added rows not saved yet                                   |
| Changed   | int    | Existing rows with unsaved changes, new rows not counted   |
| Deleted   | int    | Deleted rows not saved yet                                 |

Each unsaved row counts once, so `New`, `Changed` or `Deleted` above 0 means
unsaved changes, for example to ask the user before the window closes. The
toolbar counts a new row as dirty too: its Draft, Dirty and Delete are `New`,
`New` + `Changed` and `Deleted`. Read the values while your view builds, as the
banner under "When saving fails" does: what you show then follows the grid.

The callbacks tell you the moment something happens: `OnCRUDError` when a save
fails, `OnRowsChange` when one works. Use them for a log, a sound or a message
that shows once.
