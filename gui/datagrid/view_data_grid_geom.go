package datagrid

import (
	"math"
	"sort"

	gg "github.com/go-gui-org/go-gui/gui"
)

// --- Row geometry ---
//
// Every display row is RowHeight high, except an expanded detail row,
// which is as high as its content (#1403). Only those few rows vary, so
// the model stores their extra height and leaves the rest to arithmetic.
//
// Rows overlap by one border width, so the line between two rows is one
// border thick (#1450). A row therefore starts RowHeight less that overlap below
// the row before it: the model's rowHeight is that step, not RowHeight.
// Both rows still paint their own line there, as two cells side by side
// do. With a see-through line color the shared line is drawn twice on the
// same pixels and looks a little stronger than the outer border; it
// matches the lines between columns.

// dataGridDeadband is the smallest height change that asks for a
// new frame. It keeps float rounding from keeping a settled grid busy.
const dataGridDeadband = float32(0.5)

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
	cum []float32
	// rowHeight is the step from one row to the next: RowHeight less
	// overlap.
	rowHeight float32
	// overlap is how far a row reaches over the one above it: the
	// border width (dataGridRowOverlap).
	overlap float32
}

// newDataGridRowGeom builds the model from the measured heights. A
// detail row that was never measured counts as one RowHeight. rowHeight
// is the full RowHeight; the model steps by it less the overlap.
func newDataGridRowGeom(cfg *DataGridCfg, pres dataGridPresentation,
	heights map[string]float32, rowHeight float32) dataGridRowGeom {
	overlap := dataGridRowOverlap(cfg, rowHeight)
	g := dataGridRowGeom{rowHeight: rowHeight - overlap, overlap: overlap}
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

// spacer is the height of the empty box that stands in for the display
// rows from up to, but not with, to, in a virtualized body. It is one
// overlap more than their span: the rows on its other side overlap it
// as they would overlap the row it replaces.
func (g dataGridRowGeom) spacer(from, to int) float32 {
	return g.span(from, to, g.rowHeight) + g.overlap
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

// dataGridViewport returns the viewport to build this frame with, and
// the AmendLayout hook for the scroll body. fallback is the figure from
// Height or MaxHeight. The arranged body of the last frame replaces it,
// because a Fill grid does not take its height from Height (#1406). It
// needs no chrome subtracted: the chrome bands are siblings of the body.
//
// A Fit grid is left out and gets a nil hook. Its body follows its
// content, so it does not measure the room the grid has.
//
// In a parent with no height of its own, a Fill grid is as high as all
// of its rows. A grid with Height or MaxHeight was virtualized there, so
// its viewport gets a cap: the window height, or the largest height the
// Cfg names if that is more. A grid that its Cfg makes taller than the
// window is thus built in full. Rows that a parent scrolls past the cap
// are not built. A window with no size has nothing to cap with, so such
// a grid keeps fallback. A grid without either field gets no cap: it
// builds every row there, and a parent can scroll to all of them.
func dataGridViewport(w *gg.Window, cfg *DataGridCfg,
	fallback, rowHeight float32) (float32, func(gg.EventCtx)) {
	if cfg.Sizing.Height == gg.SizingFit {
		return fallback, nil
	}
	var capMin float32 // 0 means no cap
	if dataGridHeight(cfg) > 0 {
		if _, winH := w.WindowSize(); winH <= 0 {
			return fallback, nil
		}
		capMin = max(cfg.Height, cfg.MaxHeight, cfg.MinHeight)
	}
	viewports := gg.StateMap[string, float32](w, nsDgViewport, capViewport)
	used := viewports.GetOr(cfg.ID, fallback)
	count := dataGridViewportCountOf(w)
	count.add()
	return used, dataGridViewportAmend(viewports, count, cfg.ID, used,
		dataGridBodyStrip(cfg), rowHeight, capMin)
}

// dataGridViewportCount counts the grids of a window that read the
// viewport map in one view pass. All views of a pass are generated
// before the first AmendLayout runs, so a read after an amend starts the
// count of the next pass.
type dataGridViewportCount struct {
	grids   int
	amended bool
}

func (p *dataGridViewportCount) add() {
	if p.amended {
		*p = dataGridViewportCount{}
	}
	p.grids++
}

// dataGridViewportCountOf returns the grid counter of the window.
func dataGridViewportCountOf(w *gg.Window) *dataGridViewportCount {
	sm := gg.StateMap[string, *dataGridViewportCount](w, nsDgViewportCount, 1)
	count, ok := sm.Get("")
	if !ok {
		count = &dataGridViewportCount{}
		sm.Set("", count)
	}
	return count
}

// dataGridViewportAmend records the arranged viewport of the scroll
// body: its height less the strip for the horizontal scrollbar. used is
// the viewport this frame was built with. A different arranged value
// asks for one more frame. A capMin above 0 limits the value to the
// window height or capMin, whichever is more (see dataGridViewport).
//
// When a pass has more grids than capViewport, a grid with no entry in
// the full map gets no new frame. Each frame evicts the entry of another
// grid there, so the requests would not end. Such a grid takes the value
// on the next frame that something else asks for. With fewer grids, a
// full map holds entries of grids no longer shown, those go first, and a
// new grid gets its frame.
//
// The value stays at minViewport or more: 0 means "no known viewport"
// and would turn virtualization off. The hook runs under the frame lock:
// InvalidateLayout only sets a flag, so it is safe here.
func dataGridViewportAmend(viewports *gg.BoundedMap[string, float32],
	count *dataGridViewportCount, gridID string,
	used, strip, minViewport, capMin float32) func(gg.EventCtx) {
	return func(ctx gg.EventCtx) {
		count.amended = true
		h := ctx.Layout.Shape.Height - strip
		if capMin > 0 {
			_, winH := ctx.Window.WindowSize()
			h = min(h, max(float32(winH), capMin))
		}
		h = max(h, minViewport)
		// min and max pass NaN on, and +Inf passes without a cap.
		if v := float64(h); math.IsNaN(v) || math.IsInf(v, 0) {
			return
		}
		crowded := count.grids > capViewport &&
			viewports.Len() >= capViewport && !viewports.Contains(gridID)
		viewports.Set(gridID, h)
		if crowded {
			return
		}
		if h-used > dataGridDeadband || used-h > dataGridDeadband {
			ctx.Window.InvalidateLayout()
		}
	}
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
		if h-old > dataGridDeadband || old-h > dataGridDeadband {
			ctx.Window.InvalidateLayout()
		}
	}
}
