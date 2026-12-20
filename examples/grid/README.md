# Grid

> **Framework:** layout **Description:** Grid lines up rows and columns of
> Fixed, Fit and Fill tracks, with cells that span more than one. UniformGrid
> makes every cell the same size.

![Preview](screenshot.png)

<!-- explorer: tags=layout category=layout run=go -->

---

## Run

```sh
go run ./examples/grid/
```

## What it demonstrates

A `Row` or `Column` sizes each child alone, so the fields of two rows line up
only if their labels have the same width. `gui.Grid` sizes a whole column at
once.

- A track is a column or a row. `TrackFixed(px)` is a number of pixels,
  `TrackFit()` is as large as its largest cell, and `TrackFill()` takes the
  space the other tracks leave.
- The form has a Fit column for the labels and a Fill column for the fields. The
  labels set the width of the first column. The fields take the rest, and follow
  the window when it is resized.
- `gui.GridCell` places a view. The heading spans both columns with
  `ColSpan: 2`. `Row` and `Column` (both `gui.Opt[int]`) choose a cell. Without
  them, a view takes the next free cell, row by row.
- `gui.UniformGrid` makes every cell as wide as the widest child and as tall as
  the tallest. Children fill it row by row. `FirstColumn: 1` leaves the first
  cell blank.

## Rules

| Topic           | Behavior                                                                 |
| --------------- | ------------------------------------------------------------------------ |
| Gap             | `Spacing` is the column gap, and the row gap unless `RowSpacing` is set. |
| Spanning cell   | Adds what it needs beyond its tracks to its Fit tracks, equally.         |
| Too little room | Fill tracks shrink first, then Fit tracks, to their minimums.            |
| Fill cell       | Takes the whole of its tracks.                                           |
| Fixed cell      | Keeps its size. `HAlign` and `VAlign` place it in its tracks.            |
| Fit cell        | Keeps its size, or shrinks to its tracks, not below its own minimum.     |
| `Float` child   | Takes no cell.                                                           |

See `main.go` for the implementation, and the `Grid` page of the showcase for
the full rules.
