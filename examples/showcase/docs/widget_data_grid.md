Full-featured data grid with sorting, filtering, pagination, virtualized
scrolling, column chooser, grouping, aggregation, inline editing, row selection,
and CRUD toolbar support.

## Usage

```go
datagrid.New(w, datagrid.DataGridCfg{
    ID:       "grid",
    PageSize: 10,
    Columns: []datagrid.GridColumnCfg{
        {ID: "name", Title: "Name", Sortable: true, Filterable: true},
        {ID: "age",  Title: "Age",  Sortable: true, Align: gui.HAlignEnd},
    },
    Rows: []datagrid.GridRow{
        {ID: "1", Cells: map[string]string{"name": "Alice", "age": "30"}},
        {ID: "2", Cells: map[string]string{"name": "Bob",   "age": "25"}},
    },
    ShowQuickFilter:  true,
    ShowColumnChooser: true,
})
```

## With DataSource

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

The Data Source page tells how to write a source, and the Data Grid Paging page
how the grid pages one.

## Stdlib Data Binding

Use `RowsData []map[string]string` for key-value data. When `Columns` is empty,
columns are auto-generated from the first row's keys:

```go
datagrid.New(w, datagrid.DataGridCfg{
    ID: "simple-grid",
    RowsData: []map[string]string{
        {"name": "Alice", "age": "30"},
        {"name": "Bob",   "age": "25"},
    },
})
```

When `RowsData` is set, `Rows` is ignored. `DataSource` still wins over
`RowsData`.

## Virtualization

The grid builds only the rows that its scroll body shows. It measures the
arranged body. For a grid with `Height` or `MaxHeight`, that value is at most
the window height, or the largest of `Height`, `MaxHeight`, and `MinHeight` if
that is more. A grid with `Fit` height measures `Height` or `MaxHeight` instead,
so set one of them on it.

A `Fill` grid with neither `Height` nor `MaxHeight` builds every row on its
first frame and virtualizes from the second frame. A grid with `Height` or
`MaxHeight`, in a parent that has no height of its own, can show unbuilt rows if
the parent scrolls past the cap.

Scroll state is keyed by the widget ID + `":scroll"` suffix.

```go
datagrid.New(w, datagrid.DataGridCfg{
    ID:        "grid",
    MaxHeight: 300,
    // Virtualization is automatic.
})
```

## Scroll to a Row

`datagrid.ScrollRowIntoView(w, gridID, rowIdx)` makes a row visible.
`datagrid.ScrollToRowAt(w, gridID, rowIdx, frac)` puts a row at a position in
the viewport: 0 is the top, 1 is the bottom. `rowIdx` is an index into `Rows`,
and `gridID` is the effective ID of the grid. Both functions return `false` for
a row on another page or a row that is frozen at the top.

For the scroll APIs of `Window`, `datagrid.ScrollID(gridID)` gives the ID of the
scroll body. For example, `w.ScrollToEnd(datagrid.ScrollID(gridID))` goes to the
last row. The index in `w.ScrollToIndex` counts display rows, which include
group headers and detail rows.

## Wide Grids

A grid takes the width its `Sizing` gives it; the default is `FillFill`. When
its columns are wider, it scrolls sideways and shows a horizontal scrollbar. The
header, the filter row and the frozen top rows stay at the top but move sideways
with the rows, so each header stays above its column. Set
`FreezeHeader: new(false)` to let the header and the filter row scroll away with
the rows instead. The toolbar does not move. A wheel or trackpad scroll over the
header scrolls the rows; one over the toolbar does not. A `Fit` width grows the
grid to its columns instead, so it never scrolls sideways.

## Flex Columns

A column with `Flex` above 0 grows into the width the columns leave free, so a
wide grid shows no empty space after its last column. Flex columns share that
width in proportion to their `Flex`: a column with `Flex: 2` gets twice the
share of one with `Flex: 1`. `Width` is the narrowest a flex column gets, so the
grid scrolls sideways only when the widths do not fit. A flex column has no
upper limit unless `MaxWidth` sets one; a double-click auto-fit still stops at
600, as for other columns. When the user resizes a flex column by hand, it keeps
that width and stops growing. A `Fit` grid, or a grid inside a container of
`Fit` width, shares the width its toolbar, a pager, `MinWidth` or a wider
neighbour give it past its columns; the shares do not make it any wider. In the
showcase demo, the Email column takes the free width on a wide page.

## Toolbar

`ShowQuickFilter`, `ShowColumnChooser` and `ShowCRUDToolbar` put their controls
in one toolbar line above the header: the search field and its Clear button, the
Columns button, then the create, delete, save and cancel buttons. When they do
not fit, the CRUD buttons move to a second line. The Columns button opens a
popup with one switch per column, in the theme's popover look; it scrolls when
the switches do not fit. Up and Down move in it, Space and Enter flip a switch,
Escape or a click outside closes it, and Tab closes it and moves on.

The grid is controlled, so an app can build its own toolbar from `Query` and
`HiddenColumnIDs` instead: see `examples/data_grid_toolbar/`.

## Key Properties

| Property               | Type                | Description                                                                            |
| ---------------------- | ------------------- | -------------------------------------------------------------------------------------- |
| Columns                | []GridColumnCfg     | Column definitions                                                                     |
| ColumnOrder            | []string            | Column display order by ID                                                             |
| RowsData               | []map[string]string | Key-value row data (alt. to Rows)                                                      |
| Rows                   | []GridRow           | Static row data                                                                        |
| DataSource             | DataGridDataSource  | Loads the rows page by page; wins over Rows                                            |
| PaginationKind         | GridPaginationKind  | How a data source pages: by position (offset) or by cursor                             |
| PageSize               | int                 | Rows per page of Rows (0: all on one page)                                             |
| PageLimit              | int                 | Rows per page of a data source (0: PageSize, else 100)                                 |
| PageIndex              | int                 | The page shown, from 0                                                                 |
| RowCount               | *int                | Total rows for the pager of Rows the app holds only part of; not for a data source     |
| Cursor                 | string              | Initial cursor for cursor paging; changing it resets pagination                        |
| Query                  | GridQueryState      | Active sorts, filters, search                                                          |
| Selection              | GridSelection       | Current row selection state                                                            |
| GroupBy                | []string            | Column IDs for row grouping                                                            |
| Aggregates             | []GridAggregateCfg  | Column aggregate definitions                                                           |
| ShowQuickFilter        | bool                | Show the search field in the toolbar                                                   |
| ShowFilterRow          | bool                | Show per-column filters                                                                |
| ShowColumnChooser      | bool                | Show the Columns button and its popup                                                  |
| ColumnChooserMaxHeight | float32             | Tallest the Columns popup grows before it scrolls (0: 320)                             |
| ShowCRUDToolbar        | bool                | Show the Add, Delete, Save and Cancel buttons                                          |
| AllowCreate            | *bool               | Toolbar Add button works (default true)                                                |
| AllowDelete            | *bool               | Toolbar delete button and row delete work (default true)                               |
| Loading                | bool                | Show the loading band (a data source sets this itself)                                 |
| LoadError              | string              | Load-error band text with retry (a data source replaces it)                            |
| FreezeHeader           | *bool               | Header and filter row stay on top (default true), scroll sideways with the rows        |
| MultiSort              | *bool               | Allow multi-column sort                                                                |
| MultiSelect            | *bool               | Allow multi-row selection                                                              |
| RangeSelect            | *bool               | Allow shift-click range select                                                         |
| ShowHeader             | *bool               | Show/hide header row (default true)                                                    |
| ShowPager              | *bool               | Show/hide the page bar; paging still works (default true)                              |
| ShowGroupCounts        | *bool               | Row count in group headers (default true)                                              |
| HiddenColumnIDs        | map[string]bool     | Columns hidden by ID                                                                   |
| FrozenTopRowIDs        | []string            | Row IDs pinned to top                                                                  |
| DetailExpandedRowIDs   | map[string]bool     | Expanded detail row IDs                                                                |
| QuickFilterPlaceholder | string              | Quick filter placeholder text                                                          |
| QuickFilterDebounce    | time.Duration       | Quick filter debounce delay (200ms with DataSource, 0 otherwise. Negative = immediate) |
| RowHeight              | float32             | Row height in pixels (unset: 30); grows when the text needs more                       |
| HeaderHeight           | float32             | Header height in pixels (unset: 34); grows when the text needs more                    |
| FocusDisabled          | bool                | Opt out of focus; focus also needs the required ID                                     |
| Sound                  | SoundCue            | Sound cue for the grid's controls (zero: theme's, per role)                            |
| SoundDisabled          | bool                | Silence every grid control's sound                                                     |
| Disabled               | bool                | Disable interaction                                                                    |
| Invisible              | bool                | Hide without removing from layout                                                      |
| Sizing                 | Sizing              | Axis sizing, default FillFill                                                          |
| Width                  | float32             | Fixed width                                                                            |
| Height                 | float32             | Fixed height                                                                           |
| MinWidth               | float32             | Minimum width                                                                          |
| MaxWidth               | float32             | Maximum width                                                                          |
| MinHeight              | float32             | Minimum height                                                                         |
| MaxHeight              | float32             | Maximum height                                                                         |

## GridColumnCfg

| Property         | Type               | Description                                                    |
| ---------------- | ------------------ | -------------------------------------------------------------- |
| ID               | string             | Column identifier                                              |
| Title            | string             | Header text                                                    |
| Width            | Opt[float32]       | Starting width (unset: 120, clamped)                           |
| MinWidth         | Opt[float32]       | Narrowest the column gets (unset: 60)                          |
| MaxWidth         | Opt[float32]       | Widest the column gets (unset: 600; a Flex column is uncapped) |
| Flex             | float32            | Share of the width the columns leave free (0: none)            |
| TextStyle        | *TextStyle         | Text style of the column's cells (nil: the grid's)             |
| Sortable         | bool               | Opt in: header click sorts (off unless set)                    |
| Filterable       | bool               | Opt in: filter input enabled (also needs OnQueryChange)        |
| Editable         | bool               | Opt in: cells open Editor on edit                              |
| Editor           | GridCellEditorKind | Editor for the column's cells (see Editors below)              |
| EditorOptions    | []string           | Choices of a select editor                                     |
| EditorTrueValue  | string             | What a checkbox editor writes when checked ("true")            |
| EditorFalseValue | string             | What a checkbox editor writes when unchecked ("false")         |
| DefaultValue     | string             | The column's value in a row the toolbar's Add button adds      |
| Resizable        | bool               | Opt in: drag-resize handle                                     |
| Reorderable      | bool               | Opt in: drag-reorder (also needs OnColumnOrderChange)          |
| Pin              | GridColumnPin      | Stay left or right                                             |
| Align            | HorizontalAlign    | Cell alignment                                                 |

## Pinned Columns

A column with `Pin: datagrid.GridColumnPinLeft` stays at the start of the grid
while the others scroll sideways, and one with `GridColumnPinRight` stays at its
end. Under RTL the start is the right edge. The header, the filter row, the
frozen top rows and the data rows keep their pinned cells, and a group header
stays in view. The row-delete button of a CRUD grid stays with the right-pinned
columns. Pinning every column pins none, because nothing is left to scroll. A
grid too narrow for its pinned columns scrolls them away first, so every column
can be reached.

Set `OnColumnPinChange` to show a pin button in the header of a hovered column.
The app stores the new value and sets it as `Pin` on the next frame.

## Appearance

| Property         | Type              | Description                                         |
| ---------------- | ----------------- | --------------------------------------------------- |
| ColorBackground  | Color             | Grid background                                     |
| ColorsHeader     | ColorSet          | Header: Base fill, Hover on buttons                 |
| ColorFilter      | Color             | Filter row background                               |
| ColorQuickFilter | Color             | Search input fill                                   |
| ColorsRow        | ColorSet          | Rows: Hover, Selected wash, Border                  |
| ColorRowAlt      | Color             | Alternating row background                          |
| ColorsResize     | ColorSet          | Resize strip: Base, Click on drag; default none     |
| PaddingCell      | Padding           | Cell padding                                        |
| PaddingHeader    | Padding           | Header cell padding                                 |
| PaddingFilter    | Padding           | Filter row padding                                  |
| TextStyle        | TextStyle         | Body cell text style                                |
| TextStyleHeader  | TextStyle         | Header text style                                   |
| TextStyleFilter  | TextStyle         | Filter text style                                   |
| Radius           | Radius            | Corner radius                                       |
| SizeBorder       | Border            | Border width                                        |
| SizeBorderFilter | Border            | Filter row input border; NoBorder shows plain cells |
| Scrollbar        | ScrollbarOverflow | Scrollbar overflow mode                             |

## Events

| Callback               | Signature                                                         | Fired when                                           |
| ---------------------- | ----------------------------------------------------------------- | ---------------------------------------------------- |
| OnQueryChange          | func(GridQueryState, EventCtx)                                    | Sort/filter/search changes                           |
| OnSelectionChange      | func(GridSelection, EventCtx)                                     | Row selection changes                                |
| OnColumnOrderChange    | func([]string, EventCtx)                                          | Column reorder                                       |
| OnColumnPinChange      | func(string, GridColumnPin, EventCtx)                             | Column pin changes                                   |
| OnHiddenColumnsChange  | func(map[string]bool, EventCtx)                                   | Column visibility changes                            |
| OnPageChange           | func(int, EventCtx)                                               | Page change (Rows, or a data source by position)     |
| OnCursorChange         | func(string, EventCtx)                                            | Page change of a data source that pages by cursor    |
| OnDetailExpandedChange | func(map[string]bool, EventCtx)                                   | Detail row expand/collapse                           |
| OnCellEdit             | func(GridCellEdit, EventCtx)                                      | Inline cell edit committed                           |
| OnRowsChange           | func([]GridRow, EventCtx)                                         | Toolbar save commits; receives the full updated rows |
| OnCRUDError            | func(string, EventCtx)                                            | Toolbar save failed; receives the error message      |
| OnLoadError            | func(string, EventCtx)                                            | A source page failed; once per failed fetch          |
| CellFormat             | func(GridRow, int, GridColumnCfg, string, *Window) GridCellFormat | Custom cell formatting                               |
| DetailRowView          | func(GridRow, *Window) View                                       | Render detail row content                            |
| OnCopyRows             | func([]GridRow, EventCtx) (string, bool)                          | Copy selected rows                                   |
| OnRowActivate          | func(GridRow, EventCtx)                                           | Enter on the active row                              |

## Inline Editing

A row with an `Editable` column goes into edit mode on a double-click on an
editable cell, or on F2, which puts the cursor in the first editable cell of the
selected row. The CRUD toolbar's Add button and the Insert key add a row in edit
mode. Each change is written as it is made, to `OnCellEdit` or to the CRUD
working copy. An editor looks like the cell it replaces: it uses the font and
size of the cell's text and its padding, and fits the column. A right-aligned
column is edited from the left.

| Key or action           | What happens                                                     |
| ----------------------- | ---------------------------------------------------------------- |
| Enter                   | Keep what was entered and end the edit (a select opens its list) |
| Escape                  | Put back the cell's value from the start of the edit, and end it |
| Escape in an open popup | Close the list or calendar; the edit stays                       |
| Focus leaves the row    | End the edit and keep the changes                                |

Escape takes back only the cell it is pressed in. To drop every unsaved change
of a CRUD grid, use its Cancel button. `datagrid.GetCRUDStats` tells your app
what is not saved yet, also for a grid with `Rows`: "State of the save" on the
Data Source page lists its values.

In a CRUD grid with a `DataSource`, unsaved changes stay when the user goes to
another page, searches or sorts, and when a save fails. Cells, buttons and keys
are off for changes the source cannot save. The Data Source page explains how
the changes get into your database.

## Editors

`Editor` picks the editor an `Editable` column opens on its cells. Every editor
reads the cell's stored value and writes a string back.

| Editor                         | What the user gets           | Reads                                    | Writes                                  |
| ------------------------------ | ---------------------------- | ---------------------------------------- | --------------------------------------- |
| `GridCellEditorText` (default) | A text field                 | The cell's text                          | The text as typed                       |
| `GridCellEditorSelect`         | A list of `EditorOptions`    | The cell's value, selected in the list   | The option picked                       |
| `GridCellEditorDate`           | A date field with a calendar | `M/D/YYYY`, `YYYY-MM-DD` or RFC 3339     | `M/D/YYYY`                              |
| `GridCellEditorCheckbox`       | A checkbox                   | Checked for `EditorTrueValue`, see below | `EditorTrueValue` or `EditorFalseValue` |

A select with no `EditorOptions` lists only the cell's current value. The date
field shows the locale's short date with leading zeros, `03/04/2023` in English
and `04.03.2023` in German.

A checkbox writes `true` and `false` unless `EditorTrueValue` and
`EditorFalseValue` say otherwise. A cell shows checked when it holds
`EditorTrueValue`, unchecked when it holds `EditorFalseValue`, ignoring case and
surrounding spaces. Any other value shows checked when it is `1`, `true`, `yes`,
`y` or `on`.

### Date columns

A column with `Editor: GridCellEditorDate` is a date column, also when it is not
`Editable`. Its date editor writes `M/D/YYYY`, and the grid shows each date in
the locale's short date: `3/4/2023` in English, `4.3.2023` in German. Group
headers and the double-click auto-fit use the shown date too. Rows group by day,
so one date stored in two spellings, such as `3/4/2023` and `2023-03-04`, or
with a time, is one group. A value that is not a date shows as stored. Every
date column and its editor use the active locale's short date: a column has no
date format of its own.

With an `InMemoryDataSource`, the grid's filter and sort treat the column as
dates:

- **Filter.** The filter row and the quick filter find a date by its stored
  value or by its shown date, with or without leading zeros. In German, `04.03`
  and `4.3` both find `3/4/2023`. It is a text match, so `4.3` also finds
  `14.3.2023`. A `GridFilter` with `Op: "equals"` whose text is a shown date
  finds that day only, however the cell stores it. In French, `3/4/2023` then
  finds April 3, not March 4 stored as `3/4/2023`.
- **Sort.** Dates sort by day. Values that are not dates, empty cells included,
  come after all dates. Descending reverses the whole order.

The grid never changes the stored value: `CellFormat`, copy and export see it as
stored, such as `2023-03-04`. An edit sends `OnCellEdit` the editor's
`M/D/YYYY`. A grid given plain `Rows` leaves filtering and sorting to the app.
To match what the cells show, take `loc := gui.CurrentLocale()` and format a
date with `loc.FormatDate(t, loc.Date.ShortDate)`. The ORM data source filters
and sorts as the database stores the dates.

## Upper and lower case

The quick filter and the filter row of an `InMemoryDataSource` ignore case, for
every alphabet: `äp` finds `Äpfel`. Accents count, so `ap` does not. With a
`GridOrmDataSource`, a column with `CaseInsensitive` sends the text in lower
case and compares it with `lower(column)` in the database. What that does to a
letter outside A–Z depends on the database: SQLite's own `lower` changes only
A–Z, so there a search for `äp` misses `Äpfel`.

## Groups and totals

`GroupBy` puts a header row above each group, with the number of its rows.
`Aggregates` adds totals to that header:

```go
GroupBy: []string{"brand"},
Aggregates: []datagrid.GridAggregateCfg{
    {Op: datagrid.GridAggregateSum, ColID: "price", Label: "Total"},
    {Op: datagrid.GridAggregateCount, Label: "Cars"},
},
```

A total with no `Label` is named after what it computes and the column's title,
such as `sum Price`, in the app's language.

Totals follow the locale, as all counts of the grid do: `1,234.5` in English,
`1.234,5` in German. They show up to 4 decimals. The grouping applies to every
total, so the lowest value of a year column shows as `2,019`.

Cells show the text you supply. The grid only adds up plain numbers such as
`1234.5`: a cell text with a thousands separator or a decimal comma does not
count.

## Detail rows

Set `DetailRowView` to add an expandable row below a data row. The detail row
takes the height of the view that you return, and `RowHeight` at least. To set a
height, give that view a fixed `Height`. Keep the expanded IDs in
`DetailExpandedRowIDs` and update them in `OnDetailExpandedChange`.

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
