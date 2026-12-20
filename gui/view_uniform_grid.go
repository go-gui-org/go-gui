package gui

// UniformGridCfg configures a [UniformGrid].
//
// Spacing (from the embedded ContainerCfg) is the gap between columns, and
// between rows too when RowSpacing is unset. Wrap and Overflow mean nothing
// on a grid: they are ignored.
type UniformGridCfg struct {
	ContainerCfg

	// Columns is the number of columns. 0 takes it from Rows and the
	// number of children. When both are 0 the grid is square: the square
	// root of the child count, rounded up.
	Columns int
	// Rows is the number of rows. 0 takes it from Columns and the number
	// of children.
	Rows int
	// RowSpacing is the gap between rows. Unset, rows use Spacing.
	RowSpacing Spacing
	// FirstColumn is the number of blank cells before the first child.
	// A value at or past the last column is 0.
	FirstColumn int
}

// UniformGrid lays its content in equal cells, row by row.
//
// Every column is as wide as the widest child and every row as tall as
// the tallest, so a Fit grid is Columns x widest by Rows x tallest, gaps
// included. In a larger grid the free space is split evenly over the
// columns, and over the rows. In a smaller one all columns shrink
// together down to the widest child's minimum width, and all rows down to
// the tallest child's minimum height. Past that the grid overflows its
// box (clipped when Clip is set).
//
// A child takes its cell in order. There are no spans and no [GridCell]
// placement. When Rows and Columns are both set, children past the last
// cell are not shown. A Fill child takes the whole of its cell; any other
// child keeps its size and is aligned in the cell by HAlign and VAlign.
func UniformGrid(cfg UniformGridCfg) View {
	cfg.axis = axisGrid
	wrapOrOverflow := cfg.Wrap || cfg.Overflow
	cfg.Wrap, cfg.Overflow = false, false
	return &gridView{
		inner:          container(cfg.ContainerCfg),
		wrapOrOverflow: wrapOrOverflow,
		rowSpacing:     cfg.RowSpacing,
		uniform:        true,
		uCols:          cfg.Columns,
		uRows:          cfg.Rows,
		uFirst:         cfg.FirstColumn,
	}
}
