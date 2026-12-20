package gui

import "strconv"

// GridCfg configures a [Grid].
//
// Spacing (from the embedded ContainerCfg) is the gap between columns, and
// between rows too when RowSpacing is unset. Wrap and Overflow mean nothing
// on a grid: they are ignored.
type GridCfg struct {
	ContainerCfg

	// Columns sizes the columns. Its length is the column count. An empty
	// slice is one Fit column.
	Columns []GridTrack
	// Rows sizes the rows. A row with no entry is Fit, so a grid needs
	// this only to fix or fill a row.
	Rows []GridTrack
	// RowSpacing is the gap between rows. Unset, rows use Spacing.
	RowSpacing Spacing
}

// Grid lays its content in rows and columns that line up.
//
// Content flows row-major into the next free cell. Wrap a view in
// [GridCell] to give it a cell, or to make it span more than one row or
// column. Each column and row is a [TrackFixed], [TrackFit] or
// [TrackFill]:
//
//   - Fixed is its pixel size.
//   - Fit is the size of its largest cell. A cell that spans tracks adds
//     what it needs beyond them to its Fit tracks, equally.
//   - Fill takes a share of the space the others leave, and equalizes
//     as Fill children of a Row do. When nothing gives it space it is
//     as large as its largest cell.
//
// A Fit grid is the sum of its tracks, so it works inside a Fit Column.
// When a Fill or Fixed grid is too small, Fill tracks shrink first, then
// Fit tracks, each down to the largest minimum size of its cells. Past
// that the grid overflows its box (clipped when Clip is set).
//
// A Fill cell takes the whole of its tracks. A Fit or Fixed cell keeps
// its size and sits in its tracks as HAlign and VAlign say. A Float or
// other out-of-flow child takes no cell.
func Grid(cfg GridCfg) View {
	cfg.axis = axisGrid
	wrapOrOverflow := cfg.Wrap || cfg.Overflow
	cfg.Wrap, cfg.Overflow = false, false
	return &gridView{
		inner:          container(cfg.ContainerCfg),
		wrapOrOverflow: wrapOrOverflow,
		cols:           cfg.Columns,
		rows:           cfg.Rows,
		rowSpacing:     cfg.RowSpacing,
	}
}

// gridView builds the container for a Grid or UniformGrid and attaches the
// grid state to its shape.
type gridView struct {
	inner      View
	cols, rows []GridTrack
	rowSpacing Spacing

	// wrapOrOverflow records that the caller set Wrap or Overflow, which
	// the factory cleared, for the debug check.
	wrapOrOverflow       bool
	uniform              bool
	uCols, uRows, uFirst int
}

// GenerateLayout builds the container, then gives its shape the state the
// sizing passes read. The state is built per frame, with the shape.
func (v *gridView) GenerateLayout(w *Window) Layout {
	layout := v.inner.GenerateLayout(w)
	s := layout.Shape
	if s == nil || s.Axis != axisGrid {
		return layout // an invisible container has no layout
	}
	gi := &gridInfo{
		cols:    v.cols,
		rows:    v.rows,
		rowGap:  v.rowSpacing.Or(s.Spacing),
		uniform: v.uniform,
		uCols:   v.uCols,
		uRows:   v.uRows,
		uFirst:  v.uFirst,
	}
	s.setGridState(w, gi)
	if DebugCategory(debugMask.Load())&DebugSizing != 0 {
		v.debugCheck(w, &layout, gi)
	}
	return layout
}

// debugCheck reports what the layout repairs without saying so (#1579).
// It places the children early, so it runs only with DebugSizing on.
func (v *gridView) debugCheck(w *Window, layout *Layout, gi *gridInfo) {
	s := layout.Shape
	key := s.idKey()
	warn := func(kind, msg string) {
		w.debugWarn(debugCheckGridConfig, key+":"+kind,
			"grid %q: %s (issue #1579)", key, msg)
	}
	if v.wrapOrOverflow {
		warn("wrap", "Wrap and Overflow have no meaning on a grid and are ignored")
	}
	if !v.uniform && len(v.cols) == 0 {
		warn("columns", "Columns is empty, so the grid has one Fit column")
	}
	gridPlaceChildren(layout, gi)
	if gi.cellInUniform {
		warn("cell", "GridCell has no effect in a UniformGrid; the child "+
			"is placed in row-major order")
	}
	if gi.hidden > 0 {
		warn("hidden", strconv.Itoa(gi.hidden)+" child(ren) past Rows x "+
			"Columns have no cell and are not shown")
	}
	if gi.clamped {
		warn("clamped", "a GridCell column, column span or row is outside "+
			"the grid and was moved into range")
	}
	if gi.overlap {
		warn("overlap", "two GridCell placements share a cell")
	}
}

// GridCellCfg places one view in a [Grid].
type GridCellCfg struct {
	// Row and Column are the 0-based cell. Unset is the next free cell in
	// row-major order. Set only one to fix that axis and let the other
	// flow. The zero value of an Opt is unset, because row 0 is a cell.
	Row, Column Opt[int]
	// RowSpan and ColSpan are the number of rows and columns the cell
	// covers. 0 is 1. A column span is limited to the column count.
	RowSpan, ColSpan int

	// Content is the view to place.
	Content View
}

// GridCell places a view in a [Grid] cell. It adds no layout node: the
// placement goes on the content's own shape, so the content is a direct
// child of the grid. Outside a Grid it has no effect.
func GridCell(cfg GridCellCfg) View {
	return &gridCellView{cfg: cfg}
}

type gridCellView struct {
	cfg GridCellCfg
}

// GenerateLayout generates the content and stamps the placement on it.
func (v *gridCellView) GenerateLayout(w *Window) Layout {
	if v.cfg.Content == nil {
		return Layout{}
	}
	layout := generateViewLayout(v.cfg.Content, w)
	if layout.Shape == nil {
		return layout
	}
	cell := gridCellPlace{
		row:     -1,
		col:     -1,
		rowSpan: int32(min(max(v.cfg.RowSpan, 1), maxGridRows)),
		colSpan: int32(min(max(v.cfg.ColSpan, 1), maxGridRows)),
		set:     true,
	}
	if r, ok := v.cfg.Row.Value(); ok {
		cell.row = int32(min(max(r, 0), maxGridRows-1))
		cell.clamped = cell.clamped || int(cell.row) != r
	}
	if c, ok := v.cfg.Column.Value(); ok {
		cell.col = int32(min(max(c, 0), maxGridRows-1))
		cell.clamped = cell.clamped || int(cell.col) != c
	}
	gi := layout.Shape.gridState()
	if gi == nil {
		gi = &gridInfo{}
		layout.Shape.setGridState(w, gi)
	}
	gi.cell = cell
	return layout
}
