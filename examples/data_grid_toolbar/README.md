# Data Grid Toolbar

> **Framework:** data **Description:** DataGrid with a toolbar the app builds
> itself from the grid's query and hidden columns.

<!-- explorer: tags=data category=data run=go -->

---

## Run

```sh
go run ./examples/data_grid_toolbar/
```

## What it demonstrates

- The grid is controlled: the app keeps `Query` and `HiddenColumnIDs` and gets
  each change from `OnQueryChange` and `OnHiddenColumnsChange`. Any control can
  change them, so the app can build its own toolbar instead of using the grid's
  `ShowQuickFilter` and `ShowColumnChooser`.
- The **Search** field sets `Query.QuickFilter`. A grid with local rows does not
  filter them itself: `applyQuery` keeps the rows that match. The filter row
  writes to the same query.
- One switch per column edits `HiddenColumnIDs`. The last shown column stays.
- **Fixed header** sets `FreezeHeader`. The header and the filter row stay at
  the top while the rows scroll. Unset, `FreezeHeader` is on; the example sets
  it with `new(app.FreezeHeader)`.

See `main.go` for the implementation.
