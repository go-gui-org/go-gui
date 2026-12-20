Rows and columns that line up. Each column and row is a track: Fixed, Fit or
Fill. A cell can span more than one row or column. `Grid` has tracks of any
kind. `UniformGrid` makes every cell the same size.

## Usage

```go
gui.Grid(gui.GridCfg{
    ContainerCfg: gui.ContainerCfg{
        Sizing:  gui.FillFit,
        Spacing: gui.SpacingMedium,
        Content: []gui.View{
            gui.GridCell(gui.GridCellCfg{
                ColSpan: 2,
                Content: gui.Label("Contact", titleStyle),
            }),
            gui.Label("Name", labelStyle), nameInput, // row 1
            gui.Label("City", labelStyle), cityInput, // row 2
        },
    },
    Columns: []gui.GridTrack{gui.TrackFit(), gui.TrackFill()},
})
```

Children flow row by row into the next free cell. Wrap a view in `GridCell` to
choose its cell or to span cells. `GridCell` adds no layout node: the view stays
a direct child of the grid.

## Tracks

| Track           | Size                                                         |
| --------------- | ------------------------------------------------------------ |
| `TrackFixed(n)` | `n` pixels                                                   |
| `TrackFit()`    | The largest single-span cell in it (the default)             |
| `TrackFill()`   | A share of the space the other tracks leave; shares equalize |

A track is as large as its largest cell. A cell that spans tracks and needs more
than they give adds the excess to its Fit tracks, equally. With no Fit track it
adds it to the Fill tracks. A cell over Fixed tracks only overflows them.

`GridTrack.MinSize` and `GridTrack.MaxSize` clamp a Fit or Fill track (0 is no
clamp). Rows with no entry in `Rows` are Fit, so most grids set only `Columns`.

## Sizing rules

| Topic                  | Behavior                                                                 |
| ---------------------- | ------------------------------------------------------------------------ |
| Fit grid               | The sum of its tracks, gaps and padding. It works inside a Fit `Column`. |
| Fill grid              | Free space goes to the Fill tracks, which equalize like Fill children.   |
| Too little room        | Fill tracks shrink to their floors, then Fit tracks. Then it overflows.  |
| Track floor            | The largest minimum size of the cells in the track.                      |
| Fill track, Fit grid   | Acts as Fit: as large as its largest cell.                               |
| Fill cell              | Takes the whole of its tracks.                                           |
| Fit or Fixed cell      | Keeps its size. `HAlign` and `VAlign` place it in its tracks.            |
| Fit cell, narrow track | Shrinks to the track, but not below its own minimum.                     |
| `Spacing`              | The gap between columns, and between rows unless `RowSpacing` is set.    |
| RTL                    | Column 0 is at the right edge.                                           |
| `Float` child          | Takes no cell.                                                           |
| `Wrap`, `Overflow`     | Ignored. `gui.Debug` reports them.                                       |

## Placement

| `GridCell` field     | Meaning                                                                    |
| -------------------- | -------------------------------------------------------------------------- |
| `Row`, `Column`      | `gui.Some(n)`, 0-based. Unset is the next free cell.                       |
| `RowSpan`, `ColSpan` | Rows and columns covered. 0 is 1. A `ColSpan` is at most the column count. |

Set only `Row` to fix the row and let the column flow, or only `Column` to fix
the column. A cell outside the grid is moved into range. Two cells that share a
cell overlap. `gui.Debug(true)` reports both.

## UniformGrid

```go
gui.UniformGrid(gui.UniformGridCfg{
    ContainerCfg: gui.ContainerCfg{Sizing: gui.FitFit, Content: tiles},
    Columns:      4,
})
```

Every column is as wide as the widest child and every row as tall as the
tallest, so a Fit grid is `Columns x widest` by `Rows x tallest`, gaps included.
In a larger grid the free space is split evenly. In a smaller one all columns
shrink together to the widest minimum, and all rows to the tallest.

| Field         | Meaning                                                              |
| ------------- | -------------------------------------------------------------------- |
| `Columns`     | Column count. 0 is taken from `Rows` and the child count.            |
| `Rows`        | Row count. 0 is taken from `Columns` and the child count.            |
| both 0        | Square: `ceil(sqrt(n))` columns and as many rows.                    |
| `FirstColumn` | Blank cells before the first child. At or past the last column is 0. |
| `RowSpacing`  | The gap between rows. Unset, rows use `Spacing`.                     |

A `UniformGrid` has no spans and no `GridCell` placement. When `Rows` and
`Columns` are both set, children past the last cell are not shown.

## Grid or Row and Column

Use a `Row` or `Column` when children flow along one axis and do not need to
line up with the children of another row. Use a `Grid` when columns must share a
width across rows, as in a form, or when a cell spans rows or columns. For
tabular data with text columns, `Table` and `DataGrid` already size their
columns.

## Key Properties

| Property (`GridCfg`) | Type         | Description                                      |
| -------------------- | ------------ | ------------------------------------------------ |
| ContainerCfg         | ContainerCfg | Embedded. Sizing, Spacing, Padding, Content, ... |
| Columns              | []GridTrack  | Column tracks. Empty is one Fit column           |
| Rows                 | []GridTrack  | Row tracks. Missing rows are Fit                 |
| RowSpacing           | Spacing      | Gap between rows. Unset uses `Spacing`           |
