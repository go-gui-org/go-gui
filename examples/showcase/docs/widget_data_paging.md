When a grid has many rows, you can split them into pages. A bar below the rows
then lets the user move from page to page.

You may not need pages at all. If you give the grid all its `Rows`, it shows
them in one scrolling list, and it only builds the rows that are in view. Even a
long list stays fast that way.

There are two ways to show pages. Which one you need depends on where your rows
are:

| Where are the rows?          | What you set                                       | Who remembers the page? |
| ---------------------------- | -------------------------------------------------- | ----------------------- |
| In a database or on a server | `DataSource`, `PageLimit` and `PaginationKind`     | The grid                |
| All in your app's memory     | `Rows`, `PageSize`, `PageIndex` and `OnPageChange` | Your app                |

## Pages from a data source

Use a data source when you do not want to load all rows at once. The grid then
asks for one page at a time.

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

This example uses `InMemoryDataSource`, which is built in and good for trying
things out. To load rows from your own database or server, see the Data Source
page.

`PageLimit` is the number of rows per page. If you leave it out, the grid uses
`PageSize`, and if that is missing too, 100 rows.

Pages load in the background, so the window does not freeze.

### The page bar

A grid with a `DataSource` has a page bar under the rows. To show buttons of
your own instead, hide it, as "Your own page bar" below explains. This is what
the user sees in the bar, from left to right:

| In the bar        | What it means                                                                        |
| ----------------- | ------------------------------------------------------------------------------------ |
| ◀ ▶               | Go one page back or forward. Greyed out at the ends, and while a page loads.         |
| `Loading...`      | A page is on its way.                                                                |
| `Error`           | The page could not be loaded. `Retry` tries again.                                   |
| `Rows 51-100/120` | Paging by position: the rows on this page, and the total. `?` if it is not known.    |
| `Page 2/3`        | Paging by cursor: this page, and how many there are. Only `Page 2` if not known.     |
| Jump              | Paging by position: type a row number and press Enter, and the grid selects the row. |

Until a new page has arrived, the old rows stay on the screen. They also stay if
the page cannot be loaded. The bar shows the numbers of the rows on the screen,
and ◀ and ▶ count from them. `Retry` loads the page that failed.

Jump opens the page that has the row. With 25 rows per page, row 55 is on the
page `Rows 51-75/200`. The grid scrolls to row 55 there and selects it.

Jump needs two things from you: the grid must have an `OnSelectionChange`, and
the source must tell the total number of rows. Otherwise it is greyed out.

### By position or by cursor

`PaginationKind` sets how the grid asks for a page. Say the user has seen the
first 50 rows and presses ▶:

- By position (`GridPaginationOffset`), the grid says: "Skip 50 rows and give me
  the next 50."
- By cursor (`GridPaginationCursor`), the grid says: "Give me 50 rows, starting
  at this marker." Your source made the marker when it returned the page before.

By position is simpler, and the user can jump to a row. But if someone adds or
deletes rows in the meantime, all rows after them move. The user may then see a
row twice or miss one.

By cursor, this does not happen as long as the marker names a row, for example
by its ID. It is the better choice for data that changes often and for very
large tables.

Not every source can do both. If yours cannot do what you picked, the grid uses
the other way. If you pick nothing, the grid pages by position if the source can
do it.

### When the page number is missing

By cursor, the grid does not know where in the list it is. It counts the pages
as the user moves through them. Sometimes it cannot tell the page for sure:

- Your app opened the grid somewhere in the middle, with a `Cursor`.
- The page size changed after the first page.
- Someone added or deleted rows while the user was paging.
- The source returned a page that was not full, and it was not the last one.

The bar then shows only the total, such as `Rows: 120`, or nothing if the total
is not known either. As soon as the user is back on the first page, the grid
counts again.

### What your app can do

- **Open the grid on a certain page.** Set `PageIndex`. Pages count from 0, so 2
  is the third page, and have as many rows as `PageLimit` says. By cursor, set
  `Cursor` to a marker of your source instead.
- **Follow the page.** The grid tells your app each page it goes to. By
  position, `OnPageChange` gets the page. By cursor, `OnCursorChange` gets the
  marker, `""` for the first page. Store it and give it back in `PageIndex` or
  `Cursor`, as in the example below.
- **Go to another page.** Change `PageIndex` or `Cursor`. The grid goes there
  when the value changes. The value the grid told you, given back, does not move
  it. If your app does not store what the grid tells it, its value can be one
  the grid has moved away from, and setting it again does nothing.
- **Change the page size.** Change `PageLimit`. The page still starts with the
  same row.
- **Show other data.** Give the grid another `DataSource`. The grid starts over
  on the first page, and drops unsaved changes and the selection. Keep the
  source as a pointer: the grid notices a new source only if Go can compare it
  with the old one.

When the user searches, filters or sorts, the grid goes back to the first page,
and tells your app.

If the user can edit the grid, unsaved changes stay when the page changes. One
Save stores the changes of all pages. "Saving changes" on the Data Source page
explains it.

You can ask what the source is doing with `datagrid.GetSourceStats(w, gridID)`.
It tells you whether a page is loading, how many rows there are and why a page
could not be loaded. The Data Source page lists all values.

### Following the page

Your app keeps the page in its own state:

```go
// shopApp keeps the page of its orders grid, so a button of its own
// can show it or change it.
type shopApp struct {
	Orders datagrid.DataGridDataSource
	Page   int // the page shown, from 0
}

func shopOrders(w *gui.Window) gui.View {
	app := gui.State[shopApp](w)
	return datagrid.New(w, datagrid.DataGridCfg{
		ID:             "orders",
		Sizing:         gui.FillFill,
		Columns:        []datagrid.GridColumnCfg{{ID: "number", Title: "Order"}},
		DataSource:     app.Orders,
		PaginationKind: datagrid.GridPaginationOffset,
		PageLimit:      50,
		// The grid tells each page it goes to. Change Page, and the
		// grid goes there.
		PageIndex: app.Page,
		OnPageChange: func(page int, ctx gui.EventCtx) {
			gui.State[shopApp](ctx.Window).Page = page
		},
	})
}
```

When the user presses ▶, the grid loads the next page and calls `OnPageChange`
with its number. Your app stores it in `Page`. A button of your app that sets
`Page` to 0 takes the grid back to the first page. By cursor, it works the same
way with `Cursor` and `OnCursorChange`.

### Your own page bar

`ShowPager: new(false)` hides the grid's page bar. The grid still pages: the
keys work, and it goes where `PageIndex` or `Cursor` says. The rows get the
height of the bar.

Your app then shows what the bar showed. `datagrid.SourceNextPage` and
`datagrid.SourcePrevPage` do what ▶ and ◀ do, and `datagrid.RetrySource` what
`Retry` does. `datagrid.GetSourceStats` tells your app whether a page is loading
or failed, and in `CanNext` and `CanPrev` whether ▶ and ◀ would move now. These
buttons go under the grid of the example above:

```go
// shopButtons are the shop's own page buttons, for an orders grid
// with ShowPager: new(false).
func shopButtons(w *gui.Window) gui.View {
	stats := datagrid.GetSourceStats(w, "orders")
	buttons := []gui.View{
		gui.Button(gui.ButtonCfg{
			ID:       "orders-next",
			Label:    "Next page",
			Disabled: !stats.CanNext,
			OnClick: func(ctx gui.EventCtx) {
				// As ▶ of the grid's bar: the grid tells
				// OnPageChange the new page.
				datagrid.SourceNextPage(ctx.Window, "orders")
				ctx.Consume()
			},
		}),
		// The rows on the screen, as the grid's bar counts them.
		gui.Text(gui.TextCfg{Text: fmt.Sprintf("%d - %d", stats.FirstRow, stats.LastRow)}),
	}
	if stats.LoadError() != "" {
		buttons = append(buttons, gui.Button(gui.ButtonCfg{
			ID:    "orders-retry",
			Label: "Try again",
			OnClick: func(ctx gui.EventCtx) {
				datagrid.RetrySource(ctx.Window, "orders")
				ctx.Consume()
			},
		}))
	}
	return gui.Row(gui.ContainerCfg{SizeBorder: gui.NoBorder, Content: buttons})
}
```

Like ▶, `SourceNextPage` starts right after the rows on the screen, by position
or by cursor, and the grid then tells your app the new page as usual. So it is
right also where your app's page number is not: after a new page size, when the
page need not start where a page of that size starts, and after a page that
failed, when `Page` is the page asked for. While a page loads it does nothing,
so a double click moves one page.

To show where the user is, read the numbers of the grid's bar from the stats. By
position, `stats.FirstRow` and `stats.LastRow` are the rows on the screen,
counted from 1, and `stats.RowCount` is the total: `176 - 225 / 300` in your own
words. By cursor, `stats.Page` and `stats.PageCount` are what the bar shows as
`Page 2/8`; each is 0 when the grid does not know it. They stay those of the
rows on the screen while a page loads and after one that failed.

Call `RetrySource` when the user asks for it. A view that calls it whenever
there is an error asks again after each failure, without end, and so does an
`OnLoadError` that calls it. `OnLoadError` is for a log or a notice: it runs
once for each page that fails to load.

## Pages of rows in your app's memory

If your app has all the rows anyway, you do not need a data source. Give the
grid the rows and a `PageSize`, and store the page number in your app:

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

When the user presses ▶, the grid calls `OnPageChange` with the new page. Your
app stores it and gives it back in `PageIndex`. Pages count from 0. Without
`OnPageChange`, the user cannot change the page.

Because your app has the page number, your own buttons can change it too, like
the "Last page" button in the example.

The bar shows both the page and the rows, such as `Page 1/5` and `Rows 1-20/95`.
If everything fits on one page, there is no bar. Jump needs an
`OnSelectionChange` here too. `ShowPager: new(false)` hides the bar, as with a
data source.

The user can also change the page with the keyboard while the grid has the
focus:

| Key            | Goes to the |
| -------------- | ----------- |
| Ctrl+Page Down | next page   |
| Ctrl+Page Up   | page before |
| Alt+Home       | first page  |
| Alt+End        | last page   |

On macOS, use Cmd instead of Ctrl. The keys work with a data source too. By
cursor, and by position when the source sends no total, Alt+End does nothing:
the grid does not know where the last page is.

## Try it

Play with the first grid on this page:

- Switch **Slow source** on and press ▶. The bar shows `Loading...`.
- Switch **Next page fails to load** on and press ▶. The bar shows `Error` and
  `Retry`, and the rows and numbers of the page before stay. The line under the
  grid counts the calls of `OnLoadError`; each `Retry` that fails adds one.
  Switch it off again and press `Retry`: the page loads.
- Switch **Your own page bar** on. The grid's bar goes away, and the buttons
  under the grid page it, by position and by cursor. Beside them the app shows
  the rows on the screen in its own words, `26 - 50 / 200` or `page 2 of 8`.
  With **Next page fails to load**, they show `Try again`.
- Switch **Total not known** on. This makes a new source, so the grid starts
  over on the first page. The bar shows `?` instead of the total, and Jump is
  greyed out.
