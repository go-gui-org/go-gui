# Spec: Grid and UniformGrid layout

Issue #1579 (parent #1415, item 42). Status: **implemented** (unreleased).

## Problem

Go-Gui has no way to lay out views in rows and columns that line up. `Row` and
`Column` place children along one axis. A form with labels and inputs needs the
columns to share a width across rows. Table does this, but it measures text at
generation time, so it works only for text. Cells that span more than one row or
column are not possible.

## Pipeline today

- Sizing runs in fixed passes (`layoutSizes`, `gui/layout_pipeline.go`):
  `layoutWidths`, `layoutFillWidths`, wrap/overflow, `layoutWrapText`,
  `layoutHeights`, `layoutFillHeights`. Then `layoutSizeChildren`, then
  `layoutPositions`.
- Each pass switches on `Shape.Axis` (`gui/alignment.go`). `axisStack` is the
  latest precedent of a new axis added to every pass.
- `layoutSizer` (`gui/layout_sizer.go`) lets a container (Splitter, DockPanel)
  pin its children after the sizing passes. The container's own size must
  already be final, so it cannot be `Fit`.

## Candidate designs

| Design                                                                                       | Fit grid / Fit tracks                                                                             | Spans                                              | Alloc cost                                                                 | Exported surface                                     | Sibling migration | How misuse fails                                                                |
| -------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- | -------------------------------------------------- | -------------------------------------------------------------------------- | ---------------------------------------------------- | ----------------- | ------------------------------------------------------------------------------- |
| **A. New `axisGrid` in the sizing passes**                                                   | Yes. Grid Fit size is the sum of its tracks, fed to its parent like a Row.                        | Row and column spans, any view as a cell.          | One frame-scoped track buffer per grid from `w.scratch`. No node per cell. | `Grid`, `GridCfg`, `GridTrack` + 3 ctors, `GridCell` | None (additive)   | Bad placement is clamped and reported by `gui.Debug`. Never a panic.            |
| **B. `layoutSizer` Grid** (Splitter model: axisNone Canvas, `sizeChildren` pins cells)       | Fit tracks yes. **Grid itself cannot be Fit**: the sizer runs after its parent's sizes are final. | Yes.                                               | Cells measured twice unless the sizer caches.                              | Same as A                                            | None              | A Fit grid collapses to 0x0 or its stated min. Silent (the #1216 class of bug). |
| **C. Composition** (factory builds `Column` of `Row`s with Fixed widths found at generation) | Only for text cells. Other views have no size at generation time.                                 | Column span only. Row span impossible across Rows. | Extra Row node per grid row. Generation-time measuring like Table.         | `Grid`, `GridCfg`                                    | None              | Non-text Fit cells get width 0 or a guess.                                      |

## Pick: A

A new `axisGrid` in the sizing passes. It is the only design where a Fit grid
works inside a Fit Column (dialogs, forms: the common case) and where Fit tracks
work for any view. The pass order already matches what grid track sizing needs:
column widths are final before text wraps, and row heights are found after it.
`axisStack` showed that adding an axis to every pass is a bounded, testable
change.

## Rejected approaches

- **B (layoutSizer).** A Fit grid is the main use. A sizer cannot be Fit, so B
  would need a "Grid must be Fill or Fixed" rule that fails silently.
- **C (composition).** No row spans, and Fit tracks only for text. Table already
  covers the text-only case.
- **CSS grid template strings and named areas** (`"a a b"`). A string DSL the
  compiler cannot check. Integer positions are enough.
- **Fill weights (`fr` units) in v1.** Go-Gui Fill distributes by equalizing
  (`distributeSpace`, grow smallest first), not by weight. A weighted track
  would make Grid Fill mean something different from Row Fill. It can be added
  later as `TrackFillWeight` without breaking v1.
- **A placement field on `ContainerCfg`** (`GridRow`, `GridColumn`, ...). It
  makes every container view a bigger size class (the reason given at
  `setLayoutSizer`, `gui/layout_sizer.go`).
- **Auto-repeat and auto-fill columns** (`repeat(auto-fill, minmax(...))`).
  `Wrap` covers responsive flow. Out of scope.

## API

```go
// Track constructors. A zero GridTrack is unset and reads as TrackFit.
func TrackFixed(px float32) GridTrack
func TrackFit() GridTrack
func TrackFill() GridTrack
// GridTrack has MinSize/MaxSize clamps (plain float32; 0 = none).

// GridCfg embeds ContainerCfg. ContainerCfg.Spacing is the column gap, and
// the row gap when RowSpacing is unset. Fields with no meaning on a grid
// (Wrap, Overflow) are ignored and reported by gui.Debug, as Wrap+Overflow
// is today (#380).
type GridCfg struct {
    ContainerCfg
    Columns    []GridTrack // required; len = column count
    Rows       []GridTrack // optional; missing rows are TrackFit (implicit rows)
    RowSpacing Spacing     // gap between rows; unset = ContainerCfg.Spacing
}

func Grid(cfg GridCfg) View

// GridCell places one view at an explicit cell and/or span. It adds no
// layout node: it stamps the placement on its content's shape.
// Opt[int] because row 0 / column 0 is a real cell. Unset = the next free
// cell in row-major flow.
type GridCellCfg struct {
    Row, Column      Opt[int] // 0-based
    RowSpan, ColSpan int      // 0 = 1
    Content          View
}

func GridCell(cfg GridCellCfg) View
```

Placement: children without `GridCell` flow row-major into the next free cell,
skipping cells a span already covers (the CSS auto-placement rule, dense off).

### UniformGrid (WPF `UniformGrid` model)

A second factory on the same `axisGrid` engine. The grid state carries a
`uniform` flag and the counts. No `[]GridTrack` slice is built, so there is no
per-frame track allocation.

```go
type UniformGridCfg struct {
    ContainerCfg              // embedded, as GridCfg
    Columns     int           // 0 = from Rows and the child count; both 0 = ceil(sqrt(n)) (WPF)
    Rows        int           // 0 = from Columns and the child count
    RowSpacing  Spacing       // as GridCfg
    FirstColumn int           // blank cells before the first child (WPF FirstColumn)
}

func UniformGrid(cfg UniformGridCfg) View
```

Rules (these differ from Grid only in track sizing):

1. Measure: every column takes the widest child, every row the tallest. A Fit
   `UniformGrid` is `Columns x widest + gaps` by `Rows x tallest + gaps`.
2. Fill: free space is split exactly evenly over the columns (rows). Floors are
   ignored for the split.
3. Shrink: all columns (rows) shrink together down to the largest child minimum.
   Past that the grid overflows (clipped when `Clip`). This differs from WPF,
   which shrinks below the minimum and clips each child. The rule here matches
   Row and Column.
4. Placement is row-major only. No spans and no `GridCell`. A `GridCell` child
   is placed as a plain child and reported by `gui.Debug`. Children past
   `Rows x Columns` (both set) are not shown and are reported, as in WPF.

## Track sizing rules

Widths, in the existing passes:

1. **`layoutWidths` (bottom-up).** For each column: Fixed = its px. Fit = max
   width of single-span cells in it. Fill = max width of single-span cells (its
   start size, kept in a Fit grid). Its floor is the max **MinWidth** of those
   cells. Then each spanning cell: if its width exceeds the spanned tracks plus
   gaps, the excess goes to the spanned Fit tracks equally (to Fill tracks if
   none are Fit; to nothing if all are Fixed, so the cell overflows). Grid Fit
   width = sum of tracks + gaps + padding. Grid MinWidth = sum of track floors +
   gaps + padding. Clamped by the grid's Min/MaxWidth like any container.
2. **`layoutFillWidths` (top-down).** Space left in a Fixed or Fill grid goes to
   Fill tracks by the same equalizing rule as `distributeSpace`. Too little
   space shrinks Fill tracks down to their floors, then Fit tracks to their
   floors. Past that the grid overflows (clipped if `Clip`). Each cell then gets
   width = spanned tracks + gaps. A Fill cell takes all of it. A Fixed cell
   keeps its width. A Fit cell keeps its width, but shrinks to the track down to
   its own minimum. Both are aligned by `HAlign`.
3. **`layoutWrapText`** runs unchanged: cell widths are final.

Heights: steps 1 and 2 again on rows, in `layoutHeights` and
`layoutFillHeights`. A Fill row in a Fit-height grid acts as Fit (as CSS does).

Positions: `layoutPositions` gets an `axisGrid` case that places each cell at
its column and row offset. RTL mirrors columns (column 0 at the right). Scroll
offsets apply as for any container.

Row and Column: to its parent, a Grid is one container with a normal Sizing.
Nothing in Row or Column changes. Out-of-flow children (`Float`, `OverDraw`,
`shapeNone`, `skipLayoutChild`) take no cell.

Storage: `Shape.fx.grid *gridInfo`, in the effects side struct beside
`imageSurface` and `groupTitle`. `Shape` is already at the 320-byte class
(`TestShapeFitsSizeClass`), so a new field on it moved every shape to the next
class. The effects struct comes from the frame arena. `gridInfo` holds the track
definitions, the placement and one `[]float32` buffer for the track sizes. A
10x10 grid costs 4 heap allocations a frame, whatever the cell count
(`TestGridFrameAllocs`). A `GridCell` view reuses the same struct for its cell.
Nil for every other shape.

## Implementation notes

Details settled while building, where the rules above leave a choice:

- Both fill passes rebuild the track base sizes and floors from the cells'
  current sizes, so no pass reads a value an earlier pass left stale.
- A Fit cell wider than its tracks shrinks to them, but not below its own
  minimum, so wrapped text follows a narrow track. A Fixed cell never shrinks.
- A Fill track starts at its largest cell, as a Fill child of a Row starts at
  its content size. In a Fit grid it stays there.
- `UniformGrid` with both counts 0 has as many rows as columns (WPF), so five
  children make 3 x 3. Children past the last cell get `shapeType = shapeNone`,
  the way `Overflow` hides row children.
- A rotation that changes a cell of a Grid recomputes the Fit size of the grid
  and its ancestors, as for a Row or Column. It does not deal the tracks again.
  Every track keeps its size from before the rotation, so the rotated cell can
  overlap the next column, and a Fit grid can show an empty strip at its end.
  Row and Column read child sizes directly and do not have this (#1641).
- `gui.Debug` reports the repairs under `DebugSizing`: `Wrap` or `Overflow` set,
  no columns, a cell moved into range, cells that share a cell, a `GridCell` in
  a `UniformGrid`, a child with no cell.
- A span is capped at 4096 rows and the implicit rows at 4096, so a stated span
  cannot size the occupancy table.

## Decisions (2026-12-20)

1. `GridCfg` and `UniformGridCfg` embed `ContainerCfg`.
2. Placement is `GridCell{Row, Column Opt[int]; RowSpan, ColSpan int}`. Unset
   position = row-major auto flow.
3. No Fill weights in v1. Fill tracks equalize as in Row and Column.
4. `UniformGrid` with both counts 0: ceil(sqrt(n)) columns, as WPF.
5. `UniformGrid` is added beside `Grid`.
6. Row gap: `ContainerCfg.Spacing` for both axes, plus an optional
   `RowSpacing Spacing` override.

## Implementation steps

1. This spec.
2. Tests first: `gui/layout_grid_test.go`. Fixed, Fit and Fill columns, spans,
   implicit rows, Fit grid inside Fit Column, Fill grid in window, shrink to
   floors, RTL, empty and nil children, grid in grid (copy
   `TestCanvasChildKindsAreMeasured`, see the "Container children" table in
   `gui/CLAUDE.md`).
3. `axisGrid`, `gridState` and track math in `gui/layout_grid.go`. Hook into
   `layoutWidthsDepth`, `layoutFillWidthsImplDepth`, `layoutHeightsDepth`,
   `layoutFillHeightsImplDepth`, `layoutPositionsDepth`. Audit the other `Axis`
   switches (`layout_rotation.go`, `inspector_props.go`, `layout_wrap.go`
   constraint walk, `layout_invariants.go`).
4. `Grid`, `GridCfg`, `GridTrack`, `GridCell` factories in `gui/view_grid.go`.
   `gui.Debug` finding for out-of-range or overlapping placement.
5. `UniformGrid` and `UniformGridCfg` in `gui/view_uniform_grid.go`. The uniform
   track rule goes in `gui/layout_grid.go`. Tests in
   `gui/layout_uniform_grid_test.go`: Fit = largest child, even Fill split,
   shrink-together floor, `FirstColumn`, overflow past `Rows x Columns`, count
   inference. `gui.Debug` findings for `GridCell` in a `UniformGrid` and for
   hidden overflow children.
6. Fuzz: add grids and uniform grids to `layout_fuzz_test.go`.
7. Goldens: a Grid case and a UniformGrid case in `gui/golden_test.go`, both
   themes.
8. Alloc bench: a 10x10 Grid frame and a 10x10 UniformGrid frame. Gate
   steady-state allocs.
9. Docs: `examples/grid/` (`main.go`, `main_test.go`, `README.md`, both
   factories), `examples/showcase/docs/widget_grid.md`, top-level `README.md`
   entry, `CHANGELOG.md` `### Added`, wiki page.

## Verification

- `go test ./gui/ -run 'Grid|Layout|Golden'` and a short run of the fuzz
  targets.
- `GOGUI_DEBUG=1 go run ./examples/grid`: no findings. Resize the window and
  check that Fill tracks grow and shrink.
- `make export-audit`, then `make prepush`.
