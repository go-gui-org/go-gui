package gui

import "math"

// Grid layout engine (issue #1579, docs/specs/grid-layout.md).
//
// A grid container has Axis == axisGrid and Shape.fx.grid set. The sizing
// passes call into this file for it:
//
//	layoutWidths       -> gridMeasureAxis (horizontal)  after the children
//	layoutFillWidths   -> gridFillAxis    (horizontal)  sets cell widths
//	layoutHeights      -> gridMeasureAxis (vertical)    after the children
//	layoutFillHeights  -> gridFillAxis    (vertical)    sets cell heights
//	layoutPositions    -> layoutGridPositions
//
// Track sizes are kept per axis in gridInfo.ax: base is the size a track
// asks for, floor is the least it can shrink to, size is the final size.
// Both fill passes rebuild base and floor from the children's current
// sizes before they use them, so they never read a value an earlier pass
// left stale.

// maxGridRows bounds the implicit rows and the row span of one cell. A
// span from a caller is not trusted: it sizes the occupancy table.
const maxGridRows = 4096

type gridTrackKind uint8

const (
	// gridTrackFit is the zero value: an unset GridTrack reads as Fit.
	gridTrackFit gridTrackKind = iota
	gridTrackFixed
	gridTrackFill
)

// GridTrack sizes one row or column of a [Grid]. Build one with
// [TrackFixed], [TrackFit] or [TrackFill]. The zero value is [TrackFit].
//
// MinSize and MaxSize clamp a Fit or Fill track. 0 means no clamp. A
// Fixed track ignores them.
type GridTrack struct {
	kind gridTrackKind
	px   float32

	// MinSize is the least size of a Fit or Fill track, in pixels.
	MinSize float32
	// MaxSize is the most a Fit or Fill track grows to, in pixels.
	MaxSize float32
}

// TrackFixed is a track of px pixels.
func TrackFixed(px float32) GridTrack {
	return GridTrack{kind: gridTrackFixed, px: px}
}

// TrackFit is a track as large as its largest single-span cell.
func TrackFit() GridTrack { return GridTrack{kind: gridTrackFit} }

// TrackFill is a track that takes a share of the space the Fixed and Fit
// tracks leave. Fill tracks equalize, as Fill children of a Row do.
func TrackFill() GridTrack { return GridTrack{kind: gridTrackFill} }

// gridCellPlace is the placement a GridCell stamps on its content.
type gridCellPlace struct {
	// row and col are 0-based. -1 means the next free cell in flow order.
	row, col int32
	// rowSpan and colSpan are at least 1.
	rowSpan, colSpan int32
	set              bool
	// clamped is true when the factory moved a stated row, column or span
	// into range, so gui.Debug can report the repair.
	clamped bool
}

// gridState returns the grid state of s, or nil.
func (s *Shape) gridState() *gridInfo {
	if s == nil || s.fx == nil {
		return nil
	}
	return s.fx.grid
}

// setGridState gives s its grid state. The effects struct comes from the
// frame arena when s has none.
func (s *Shape) setGridState(w *Window, gi *gridInfo) {
	if s.fx == nil {
		s.fx = w.allocEffects(shapeEffects{})
	}
	s.fx.grid = gi
}

// gridPos is where one child sits after placement.
type gridPos struct {
	row, col, rowSpan, colSpan int32
	// ok is false for a child that takes no cell: out of flow, or hidden
	// by a UniformGrid that has no room for it.
	ok bool
}

// along returns the start track and the span of p on axis ax.
func (p gridPos) along(ax distributeAxis) (idx, span int) {
	if ax == distributeHorizontal {
		return int(p.col), int(p.colSpan)
	}
	return int(p.row), int(p.rowSpan)
}

// gridAxis holds the track sizes of one axis. The three slices share one
// backing array (gridInfo.buf).
type gridAxis struct {
	base, floor, size []float32
}

// gridInfo is the state a grid container and a grid cell hang off
// Shape.fx.grid. A container sets cols/rows (or uniform); a view wrapped in
// GridCell sets cell. A Grid used as a cell sets both.
type gridInfo struct {
	cols, rows []GridTrack
	// rowGap is the resolved gap between rows.
	rowGap float32

	// uniform marks a UniformGrid: every track in an axis has the same
	// size, and cols/rows are not used.
	uniform bool
	// uCols and uRows are the UniformGrid counts as the caller gave them
	// (0 = infer). uFirst is the number of blank cells before the first
	// child.
	uCols, uRows, uFirst int

	cell gridCellPlace

	// Frame state, rebuilt by the sizing passes.
	nCols, nRows int
	// Set by placement, read by the debug check: a cell was moved into
	// range, two cells share a track cell, a UniformGrid child has no cell,
	// a UniformGrid has a GridCell child.
	clamped, overlap, cellInUniform bool
	hidden                          int
	pos                             []gridPos
	occ                             []bool
	buf                             []float32
	ax                              [2]gridAxis
}

// track returns the definition of track i on axis ax. A track with no
// definition is Fit.
func (gi *gridInfo) track(ax distributeAxis, i int) GridTrack {
	defs := gi.cols
	if ax == distributeVertical {
		defs = gi.rows
	}
	if i >= 0 && i < len(defs) {
		return defs[i]
	}
	return GridTrack{}
}

// gap is the space between two tracks on axis ax.
func (gi *gridInfo) gap(s *Shape, ax distributeAxis) float32 {
	if ax == distributeVertical {
		return gi.rowGap
	}
	return s.Spacing
}

// ensureBufs sizes the per-axis track slices to nCols and nRows.
func (gi *gridInfo) ensureBufs() {
	need := 3 * (gi.nCols + gi.nRows)
	if cap(gi.buf) < need {
		gi.buf = make([]float32, need)
	} else {
		gi.buf = gi.buf[:need]
		clear(gi.buf)
	}
	off := 0
	for ax := range gi.ax {
		n := gi.nCols
		if distributeAxis(ax) == distributeVertical {
			n = gi.nRows
		}
		a := &gi.ax[ax]
		a.base = gi.buf[off : off+n : off+n]
		off += n
		a.floor = gi.buf[off : off+n : off+n]
		off += n
		a.size = gi.buf[off : off+n : off+n]
		off += n
	}
}

// gridPlaceChildren decides each child's cell. Children flow row-major
// into the next free cell, skipping cells an earlier span covers (the CSS
// auto-placement rule with dense packing off). A child inside GridCell
// may state its row, its column, or both.
func gridPlaceChildren(layout *Layout, gi *gridInfo) {
	n := len(layout.Children)
	if cap(gi.pos) < n {
		gi.pos = make([]gridPos, n)
	} else {
		gi.pos = gi.pos[:n]
		clear(gi.pos)
	}
	if gi.uniform {
		gridPlaceUniform(layout, gi)
		gi.ensureBufs()
		return
	}

	nCols := max(len(gi.cols), 1)
	needOcc := gridNeedsOccupancy(layout)
	gi.occ = gi.occ[:0]
	gi.clamped, gi.overlap = false, false

	curR, curC := 0, 0
	maxRow := 0
	for i := range layout.Children {
		s := layout.Children[i].Shape
		if skipLayoutChild(s) {
			continue
		}
		cp := gridCellPlace{row: -1, col: -1, rowSpan: 1, colSpan: 1}
		if s.gridState() != nil && s.gridState().cell.set {
			cp = s.gridState().cell
		}
		cs := min(max(int(cp.colSpan), 1), nCols)
		rs := min(max(int(cp.rowSpan), 1), maxGridRows)
		r, c := gi.findCell(cp, rs, cs, nCols, curR, curC)
		if cp.row < 0 && cp.col < 0 {
			curR, curC = r, c+cs
		}
		if cp.clamped || int(cp.colSpan) > nCols || (cp.col >= 0 && int(cp.col) > nCols-cs) ||
			r > maxGridRows-rs {
			gi.clamped = true
		}
		r = min(r, maxGridRows-rs)
		if needOcc {
			if gi.occupied(r, c, rs, cs, nCols) {
				gi.overlap = true
			}
			gi.mark(r, c, rs, cs, nCols)
		}
		gi.pos[i] = gridPos{
			row: int32(r), col: int32(c),
			rowSpan: int32(rs), colSpan: int32(cs), ok: true,
		}
		maxRow = max(maxRow, r+rs)
	}
	gi.nCols = nCols
	gi.nRows = min(max(maxRow, len(gi.rows)), maxGridRows)
	gi.ensureBufs()
}

// gridNeedsOccupancy reports whether a child states a cell or a span. The
// occupancy table is only needed then: without one, every child is one
// cell and the cursor alone finds the next.
func gridNeedsOccupancy(layout *Layout) bool {
	for i := range layout.Children {
		s := layout.Children[i].Shape
		if skipLayoutChild(s) || s.gridState() == nil {
			continue
		}
		c := s.gridState().cell
		if c.set && (c.rowSpan > 1 || c.colSpan > 1 || c.row >= 0 || c.col >= 0) {
			return true
		}
	}
	return false
}

// findCell returns the cell for a child that wants rs x cs cells, given
// the auto-placement cursor (curR, curC). A stated row and column are
// taken as they are. A stated column alone searches down for a free row,
// a stated row alone searches along for a free column, and no statement
// takes the next free cell from the cursor.
func (gi *gridInfo) findCell(cp gridCellPlace, rs, cs, nCols, curR, curC int) (r, c int) {
	switch {
	case cp.row >= 0 && cp.col >= 0:
		return int(cp.row), min(int(cp.col), nCols-cs)
	case cp.col >= 0:
		c = min(int(cp.col), nCols-cs)
		r = curR
		for r < maxGridRows-rs && gi.occupied(r, c, rs, cs, nCols) {
			r++
		}
		return r, c
	case cp.row >= 0:
		r = int(cp.row)
		for c = 0; c+cs <= nCols && gi.occupied(r, c, rs, cs, nCols); c++ {
		}
		if c+cs > nCols {
			c = 0 // the row is full; gui.Debug reports the overlap
		}
		return r, c
	}
	r, c = curR, curC
	for r < maxGridRows-rs {
		if c+cs > nCols {
			r++
			c = 0
			continue
		}
		if !gi.occupied(r, c, rs, cs, nCols) {
			break
		}
		c++
	}
	// An exhausted search (r at the row limit) can leave c past the last
	// column; keep it where a cell of width cs fits, so mark never indexes
	// outside the table.
	return r, min(c, nCols-cs)
}

// occupied reports whether any cell of the rows x cols rectangle at (r, c)
// is taken. Cells past the end of the table are free.
func (gi *gridInfo) occupied(r, c, rows, cols, nCols int) bool {
	for rr := r; rr < r+rows; rr++ {
		for cc := c; cc < c+cols; cc++ {
			i := rr*nCols + cc
			if i < len(gi.occ) && gi.occ[i] {
				return true
			}
		}
	}
	return false
}

// mark takes the rows x cols rectangle at (r, c).
func (gi *gridInfo) mark(r, c, rows, cols, nCols int) {
	need := (r + rows) * nCols
	for len(gi.occ) < need {
		gi.occ = append(gi.occ, false)
	}
	for rr := r; rr < r+rows; rr++ {
		for cc := c; cc < c+cols; cc++ {
			gi.occ[rr*nCols+cc] = true
		}
	}
}

// gridPlaceUniform places UniformGrid children row-major, one per cell,
// after uFirst blank cells. A child past the last cell is hidden
// (shapeNone), as Overflow hides trailing row children.
func gridPlaceUniform(layout *Layout, gi *gridInfo) {
	count := 0
	gi.hidden, gi.cellInUniform = 0, false
	for i := range layout.Children {
		s := layout.Children[i].Shape
		if skipLayoutChild(s) {
			continue
		}
		count++
		if g := s.gridState(); g != nil && g.cell.set {
			gi.cellInUniform = true
		}
	}
	cols, rows, first := gridUniformCounts(count, gi.uFirst, gi.uCols, gi.uRows)
	idx := first
	for i := range layout.Children {
		s := layout.Children[i].Shape
		if skipLayoutChild(s) {
			continue
		}
		r := idx / cols
		if r >= rows {
			hideOverflowChild(&layout.Children[i])
			gi.hidden++
			continue
		}
		gi.pos[i] = gridPos{
			row: int32(r), col: int32(idx % cols),
			rowSpan: 1, colSpan: 1, ok: true,
		}
		idx++
	}
	gi.nCols, gi.nRows = cols, rows
}

// gridUniformCounts resolves the column and row counts of a UniformGrid
// the way WPF does. A count of 0 is inferred: from the other count and
// the number of children, or from both when neither is set (the square
// root, rounded up). first is the blank cells before the first child; one
// at or past the last column is dropped.
func gridUniformCounts(count, first, cols, rows int) (c, r, f int) {
	cols, rows, first = max(cols, 0), max(rows, 0), max(first, 0)
	// A first column past the last known column is dropped before the row
	// count is inferred, so it cannot add a row of blank cells.
	if cols > 0 && first >= cols {
		first = 0
	}
	n := count + first
	switch {
	case cols > 0 && rows > 0:
	case cols > 0:
		rows = (n + cols - 1) / cols
	case rows > 0:
		cols = (n + rows - 1) / rows
	default:
		cols = int(math.Ceil(math.Sqrt(float64(n))))
		rows = cols
	}
	cols = min(max(cols, 1), maxGridRows)
	rows = min(max(rows, 1), maxGridRows)
	if first >= cols {
		first = 0
	}
	return cols, rows, first
}
