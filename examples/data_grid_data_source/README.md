# Data Grid Data Source

> **Framework:** data, performance **Description:** Data grid with 50,000 rows
> that loads them page by page from a data source. Shows paging by cursor and by
> position, search, and editing.

![Preview](screenshot.png)

<!-- explorer: tags=data,performance category=data run=go -->

---

## Run

```sh
go run ./examples/data_grid_data_source/
```

## What it demonstrates

- The grid asks its `DataSource` for 220 rows at a time (`PageLimit`). The bar
  below the rows goes through the pages.
- **Use offset pagination** changes the grid's `PaginationKind`: from pages by
  cursor to pages by position. By position, the bar also has a **Jump** field
  that goes to a row when you press Enter.
- **Simulate latency** lets the source wait before it answers, as a server
  would. `demoSource` wraps the `InMemoryDataSource` for this.
- The search field looks through all 50,000 rows, not only the page shown.
- The toolbar adds, deletes and saves rows. The app keeps one source all the
  time, because the source holds the saved rows.
- The line above the grid shows `datagrid.GetSourceStats`: how many pages the
  grid asked for, and whether one is loading.

The showcase pages Data Grid Paging and Data Source explain each part.

See `main.go` for the implementation.
