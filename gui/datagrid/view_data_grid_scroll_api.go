package datagrid

import gg "github.com/go-gui-org/go-gui/gui"

// --- Scroll API (#1404) ---
//
// The index scroll APIs of gg.Window count display rows: the rows of the
// scroll body, which include group headers and expanded detail rows, and
// do not include other pages or frozen top rows. An app holds data row
// indices. The functions here translate between the two.

// ScrollID returns the effective ID of the scroll body of a grid. gridID
// is the effective ID of the grid. Use the result with the scroll APIs of
// gg.Window, for example ScrollToEnd. The index in those APIs counts
// display rows. For a data row index, use [ScrollRowIntoView] or
// [ScrollToRowAt].
//
// exportaudit:keep — the address of the grid for the window scroll APIs
func ScrollID(gridID string) string {
	return gg.ScopeID(gridID, "scroll")
}

// ScrollToRowAt scrolls a grid so that data row rowIdx is at frac of the
// viewport: 0 is the top, 0.5 is the middle, 1 is the bottom. gridID is
// the effective ID of the grid. Call it on the main goroutine.
//
// rowIdx is an index into DataGridCfg.Rows. For a grid with a
// DataSource, it is an index into the rows of the current fetch. For a
// grid with a CRUD toolbar and unsaved changes, it is an index into the
// working rows that the grid shows.
//
// It returns false and does not scroll when the row was not in the scroll
// body at the last build of the grid: the index is out of range, the row
// is on another page, the row is frozen at the top, or the grid was not
// built yet. For a row on another page, change PageIndex first and call
// again after the next frame.
//
// exportaudit:keep — the data-row form of Window.ScrollToIndexAt
func ScrollToRowAt(w *gg.Window, gridID string, rowIdx int, frac float32) bool {
	displayIdx, ok := dataGridDisplayIndex(w, gridID, rowIdx)
	if ok {
		w.ScrollToIndexAt(ScrollID(gridID), displayIdx, frac)
	}
	return ok
}

// ScrollRowIntoView scrolls a grid by the smallest distance that makes
// data row rowIdx fully visible. It does not move the grid when the row
// is visible already. The parameters and the result are the same as for
// [ScrollToRowAt].
//
// exportaudit:keep — the data-row form of Window.ScrollIndexIntoView
func ScrollRowIntoView(w *gg.Window, gridID string, rowIdx int) bool {
	displayIdx, ok := dataGridDisplayIndex(w, gridID, rowIdx)
	if ok {
		w.ScrollIndexIntoView(ScrollID(gridID), displayIdx)
	}
	return ok
}

// dataGridRegisterHeights gives the index scroll APIs the heights of
// the scroll body. The rows are display rows, the same rows that the
// spacers count. RowHeight is the step from one row to the next, and
// Overlap the border the rows overlap by (#1450).
func dataGridRegisterHeights(w *gg.Window, scrollID string, rowCount int,
	geom dataGridRowGeom, staticTop float32) {
	gg.RegisterListHeights(w, scrollID, gg.ListHeights{
		Count:     rowCount,
		RowHeight: geom.rowHeight,
		StaticTop: staticTop,
		TallAt:    geom.details,
		TallExtra: geom.extra,
		Overlap:   geom.overlap,
	})
}

// dataGridDisplayIndex finds the display row of a data row in the
// presentation of the last frame.
func dataGridDisplayIndex(w *gg.Window, gridID string, rowIdx int) (int, bool) {
	if w == nil {
		return 0, false
	}
	// Read only: a call for an unknown grid must not create state. Its
	// zero value holds a nil map, which has no rows.
	cached := gg.StateReadOr(w, nsDgPresentation, gridID, dataGridPresentationCache{})
	displayIdx, ok := cached.DataToDisplay[rowIdx]
	return displayIdx, ok
}
