A data grid shows many rows in pages, with a page bar below the rows. There are
two ways to do it:

| Where the rows are                    | Set                                                | Who keeps the page |
| ------------------------------------- | -------------------------------------------------- | ------------------ |
| A server or database, loaded in parts | `DataSource`, `PageLimit` and `PaginationKind`     | The grid           |
| All in the app's memory               | `Rows`, `PageSize`, `PageIndex` and `OnPageChange` | The app            |

A grid without `PageSize` shows all its `Rows` in one scrolling list. It builds
only the rows in view, so a long list does not need pages to be fast.

## Pages from a data source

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

The grid asks the source for a page when it needs one, in the background, and
shows the rows when they arrive. `PageLimit` is the number of rows per page. If
it is not set, `PageSize` counts, and without both a page has 100 rows.

To load the rows from your own server or database, write a source: see the Data
Source page.

### The page bar

A grid with a `DataSource` always shows the page bar. From the start of the bar:

| Part             | What it does                                                                     |
| ---------------- | -------------------------------------------------------------------------------- |
| ◀ ▶              | Load the page before and the page after. Off at the ends and while a page loads. |
| Loading... Error | Show while a page loads, and when it could not be loaded.                        |
| Retry            | Shows after an error. Loads the page again.                                      |
| Rows 51-100/120  | By position: the rows of this page and how many there are, `?` if not known.     |
| Page 2/3         | By cursor: the page and how many there are. Only `Page 2` if not known.          |
| Jump             | Goes to a row: loads its page, scrolls to the row and selects it.                |

While a page loads, and after an error, the grid keeps showing the rows of the
page before. `Rows 51-100/120` already belongs to the new page, `Page 2/3` still
to the rows shown.

Jump shows only for pages by position. It works while you type and needs two
things: the grid has an `OnSelectionChange`, and the source tells the total.

### By position or by cursor

`PaginationKind` picks how the grid asks for a page:

| `PaginationKind`       | The grid asks for                            | Good for                                                                                      |
| ---------------------- | -------------------------------------------- | --------------------------------------------------------------------------------------------- |
| `GridPaginationOffset` | Rows 50 to 99                                | Data that rarely changes while someone pages. Offers Jump.                                    |
| `GridPaginationCursor` | The 50 rows from the mark the last page gave | Data that grows while someone pages. A cursor that names a row neither repeats nor skips one. |

A source says which of the two it can do. If it cannot do the one you pick, the
grid takes the other one. If you pick none, the grid pages by position when the
source can.

With cursors, the grid does not know the positions of the rows, so it counts the
pages. Sometimes it cannot be sure of the page:

- the app opened the grid in the middle, with a `Cursor`
- the page size changed after the first page
- rows were added or deleted while the user paged
- the source returned fewer rows than a full page, and it was not the last one

Then the bar shows only the total, such as `Rows: 120`, or nothing if the total
is not known. Back on the first page, it counts again.

### What the app can do

- **Open on a page.** With pages by position, set `PageIndex`. It counts from 0
  and needs `PageSize`.
- **Go to a page.** Change `PageIndex`. The grid follows only a change: after
  the user pages with ▶, setting the same `PageIndex` again does nothing.
- **Change the page size.** Change `PageLimit`. The grid keeps its first row and
  loads the new number of rows from there.
- **Show other data.** Give the grid another `ID` together with the other
  source. A grid with the same `ID` does not notice a new `DataSource`: it keeps
  its rows until the next page loads.

A new search, filter or sort starts again at the first page.

The grid does not tell the app which page it shows: it does not call
`OnPageChange` for a data source. The bar cannot be hidden, and the page keys
below work only for rows the app holds.

`datagrid.GetSourceStats(w, gridID)` tells what the source is doing: `Loading`,
`RowCount`, `ReceivedCount`, `RequestCount` and `LoadError()`. `gridID` is the
effective ID of the grid: `orders`, or `detail:orders` in a container with the
ID `detail`.

## Pages of rows the app holds

```go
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
```

`PageIndex` is the page, from 0. The grid calls `OnPageChange` when the user
asks for another page, and the app stores it. Because the app has the page
number, its own buttons can change it too. Without `OnPageChange` the arrows and
Jump are off.

The bar shows the page and the rows, such as `Page 1/5` and `Rows 1-20/95`. It
shows only when there is more than one page. Jump needs `OnSelectionChange` too.

With the grid focused, these keys change the page:

| Key                          | Page                     |
| ---------------------------- | ------------------------ |
| Ctrl+Page Down, Ctrl+Page Up | The next, the one before |
| Alt+Home, Alt+End            | The first, the last      |

On macOS it is Cmd instead of Ctrl.

## Try it

On this page, switch **Slow source** on and press ▶ to see `Loading...`. Switch
**Next page fails to load** on and press ▶ to see `Error` and `Retry`; switch it
off and press `Retry` to load the page. With **Total not known**, the bar shows
`?` and Jump is off.
