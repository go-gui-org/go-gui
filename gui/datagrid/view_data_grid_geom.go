package datagrid

import (
	"sort"

	gg "github.com/go-gui-org/go-gui/gui"
)

// --- Row geometry ---
//
// Every display row is RowHeight high, except an expanded detail row,
// which is as high as its content (#1403). Only those few rows vary, so
// the model stores their extra height and leaves the rest to arithmetic.

// dataGridDetailDeadband is the smallest height change that asks for a
// new frame. It keeps float rounding from keeping a settled grid busy.
const dataGridDetailDeadband = float32(0.5)

// dataGridRowGeom places the rows of the scroll body. With no expanded
// detail row, details and cum are nil and every method is arithmetic.
type dataGridRowGeom struct {
	// details holds the display indices of the detail rows, ascending.
	// It is shared with the presentation cache: do not write it.
	details []int
	// extra[k] is the height of detail row k above rowHeight. It shares
	// one allocation with cum.
	extra []float32
	// cum[k] is the extra height of the first k detail rows, so
	// len(cum) is len(details)+1.
	cum       []float32
	rowHeight float32
}

// newDataGridRowGeom builds the model from the measured heights. A
// detail row that was never measured counts as one RowHeight.
func newDataGridRowGeom(cfg *DataGridCfg, pres dataGridPresentation,
	heights map[string]float32, rowHeight float32) dataGridRowGeom {
	g := dataGridRowGeom{rowHeight: rowHeight}
	if len(pres.Details) == 0 {
		return g
	}
	g.details = pres.Details
	buf := make([]float32, 2*len(g.details)+1)
	g.cum, g.extra = buf[:len(g.details)+1], buf[len(g.details)+1:]
	for k, displayIdx := range g.details {
		dataIdx := pres.Rows[displayIdx].DataRowIdx
		var extra float32
		if dataIdx >= 0 && dataIdx < len(cfg.Rows) {
			extra = dataGridDetailExtra(heights,
				dataGridRowID(cfg.Rows[dataIdx], dataIdx), rowHeight)
		}
		g.extra[k] = extra
		g.cum[k+1] = g.cum[k] + extra
	}
	return g
}

// top is the Y of display row i, measured from the first row.
func (g dataGridRowGeom) top(i int) float32 {
	y := float32(i) * g.rowHeight
	if len(g.details) > 0 {
		y += g.cum[sort.SearchInts(g.details, i)]
	}
	return y
}

// span is the height of display rows from up to, but not with, to. It
// takes rowHeight so that a zero model still gives uniform rows.
func (g dataGridRowGeom) span(from, to int, rowHeight float32) float32 {
	h := float32(to-from) * rowHeight
	if len(g.details) > 0 {
		h += g.cum[sort.SearchInts(g.details, to)] -
			g.cum[sort.SearchInts(g.details, from)]
	}
	return h
}

// indexAt is the display row that covers y, kept inside 0..rowCount-1.
func (g dataGridRowGeom) indexAt(y float32, rowCount int) int {
	i := sort.Search(rowCount, func(i int) bool { return g.top(i+1) > y })
	return max(0, min(i, rowCount-1))
}

// dataGridDetailExtra is the height a detail row takes above rowHeight.
func dataGridDetailExtra(heights map[string]float32, rowID string, rowHeight float32) float32 {
	return f32Max(0, heights[rowID]-rowHeight)
}

// dataGridFrozenTopExtra sums the extra height of the expanded detail
// rows among the frozen top rows.
func dataGridFrozenTopExtra(cfg *DataGridCfg, frozenTopIndices []int,
	heights map[string]float32, rowHeight float32) float32 {
	if len(heights) == 0 || cfg.DetailRowView == nil {
		return 0
	}
	var extra float32
	for _, rowIdx := range frozenTopIndices {
		if rowIdx < 0 || rowIdx >= len(cfg.Rows) {
			continue
		}
		rowID := dataGridRowID(cfg.Rows[rowIdx], rowIdx)
		if dataGridDetailRowExpanded(cfg, rowID) {
			extra += dataGridDetailExtra(heights, rowID, rowHeight)
		}
	}
	return extra
}

// dataGridDetailHeights returns the grid's measured detail heights by
// row ID, or nil when no row is expanded.
//
// One map per grid, not one StateMap entry per row: a bounded map that
// evicted a visible row would make it measure again on every frame. The
// map stays bounded by DetailExpandedRowIDs, which the app owns.
func dataGridDetailHeights(cfg *DataGridCfg, w *gg.Window) map[string]float32 {
	if cfg.DetailRowView == nil || len(cfg.DetailExpandedRowIDs) == 0 {
		return nil
	}
	sm := gg.StateMap[string, map[string]float32](w, nsDgDetailHeight, capModerate)
	heights, ok := sm.Get(cfg.ID)
	if !ok {
		heights = make(map[string]float32)
		sm.Set(cfg.ID, heights)
	}
	if len(heights) > len(cfg.DetailExpandedRowIDs) {
		for rowID := range heights {
			if _, keep := cfg.DetailExpandedRowIDs[rowID]; !keep {
				delete(heights, rowID)
			}
		}
	}
	return heights
}

// dataGridDetailAmend records the arranged height of a detail row. The
// scroll math of this frame used the old value, so a change asks for one
// more frame. The hook runs under the frame lock: InvalidateLayout only
// sets a flag, so it is safe here.
func dataGridDetailAmend(heights map[string]float32, rowID string, rowHeight float32) func(gg.EventCtx) {
	return func(ctx gg.EventCtx) {
		h := ctx.Layout.Shape.Height
		old, ok := heights[rowID]
		if !ok {
			old = rowHeight
		}
		heights[rowID] = h
		if h-old > dataGridDetailDeadband || old-h > dataGridDetailDeadband {
			ctx.Window.InvalidateLayout()
		}
	}
}
