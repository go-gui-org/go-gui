package gui

import "math"

// Flex columns (#1744).
//
// TableCfg.ColumnFlex shares the width the columns leave free in the
// table, as GridColumnCfg.Flex does in DataGrid (#1457). The table
// builds its view before layout, so it reads its width from the last
// frame. A change asks for one more frame. A table with no flex weight
// records nothing and builds as before.

// tableMaxFlex bounds one weight, so a sum of weights stays finite.
const tableMaxFlex = float32(1e6)

// tableFlexDeadband is the growth that is not worth a new share.
// tableFlexNoise is the float noise under which a shrink is none. A real
// shrink always counts: shared rows would stay wider than the table and
// keep a horizontal scrollbar.
const (
	tableFlexDeadband = float32(0.5)
	tableFlexNoise    = float32(0.01)
)

// tableFlexMoved reports whether a size changed enough for a new share.
// shrink is the change that leaves less room for the columns.
func tableFlexMoved(shrink float32) bool {
	return shrink > tableFlexNoise || -shrink > tableFlexDeadband
}

// tableFlexState is one table's flex state. The hook holds the pointer,
// and a settled table allocates nothing for its share.
type tableFlexState struct {
	// widths are the shared widths of the last share.
	widths []float32
	sig    uint64
	// width and inset are the arranged width of the table on the last
	// frame, and the part of it that its border and padding take.
	width, inset float32
}

// tableFlexCount counts the flex tables of a window in one view pass.
// All views of a pass are generated before the first AmendLayout runs, so
// a read after an amend starts the count of the next pass.
type tableFlexCount struct {
	tables  int
	amended bool
}

func tableFlexCountOf(w *Window) *tableFlexCount {
	sm := StateMap[string, *tableFlexCount](w, nsTableFlexCount, 1)
	count, ok := sm.Get("")
	if !ok {
		count = &tableFlexCount{}
		sm.Set("", count)
	}
	if count.amended {
		*count = tableFlexCount{}
	}
	count.tables++
	return count
}

// tableFlexWeight is weight when it is a finite number above 0, else 0,
// and at most tableMaxFlex.
func tableFlexWeight(weight float32) float32 {
	if !(weight > 0) || math.IsInf(float64(weight), 1) {
		return 0
	}
	return min(weight, tableMaxFlex)
}

func tableHasFlex(cfg *TableCfg, numCols int) bool {
	for i := range min(len(cfg.ColumnFlex), numCols) {
		if tableFlexWeight(cfg.ColumnFlex[i]) > 0 {
			return true
		}
	}
	return false
}

// tableFlex returns the column widths with the free width shared, and
// the AmendLayout hook that records the table's size. base holds the measured widths and is not changed: it is the
// width cache's slice. taken is the room beside the rows that the hook
// does not see: the scrollbar gutter of the frozen-header body, and the
// frozen edge line.
//
// A table of Fit width grows to its columns, so its arranged width
// includes its own shares and cannot be read back: only MinWidth gives
// it room.
func tableFlex(
	cfg *TableCfg, w *Window, base []float32, cellBorder float32,
	rh tableRowHeader, taken float32,
) ([]float32, func(EventCtx)) {
	states := StateMap[string, *tableFlexState](w, nsTableFlex, capScroll)
	st, ok := states.Get(cfg.ID)
	if !ok {
		st = &tableFlexState{}
		states.Set(cfg.ID, st)
	}

	count := tableFlexCountOf(w)
	fit := cfg.Sizing.Width == SizingFit
	// The hook runs under the frame lock: InvalidateLayout only sets a
	// flag, so it is safe here.
	amend := func(ctx EventCtx) {
		count.amended = true
		width := ctx.Layout.Shape.Width
		inset := ctx.Layout.Shape.paddingWidth()
		if !f32IsFinite(width) || !f32IsFinite(inset) {
			return
		}
		// A wider inset leaves less room, as a narrower table does.
		changed := tableFlexMoved(inset-st.inset) ||
			(!fit && tableFlexMoved(st.width-width))
		st.width, st.inset = width, inset
		// With more tables in a pass than the map holds, each frame would
		// evict another table's state and the requests would not end.
		if changed && count.tables <= capScroll {
			ctx.Window.InvalidateLayout()
		}
	}

	room := st.width
	if fit {
		// As layout does it: a smaller MaxWidth wins.
		room = effectiveMinSize(cfg.MinWidth, cfg.MaxWidth)
	}
	free := room - st.inset - taken - tableRowWidth(base, cellBorder, rh)
	if !(free >= 1) || !f32IsFinite(free) {
		return base, amend
	}

	h := fnvU64(Fnv64Offset, uint64(normFloat32Bits(free)))
	for i, bw := range base {
		var weight float32
		if i < len(cfg.ColumnFlex) {
			weight = tableFlexWeight(cfg.ColumnFlex[i])
		}
		h = fnvU64(h, uint64(normFloat32Bits(bw)))
		h = fnvU64(h, uint64(normFloat32Bits(weight)))
	}
	if st.sig != h || len(st.widths) != len(base) {
		st.widths = tableShareFlex(base, cfg.ColumnFlex, free)
		st.sig = h
	}
	return st.widths, amend
}

// tableShareFlex splits free between the columns in proportion to their
// weights. The shares are whole pixels, so the cell borders after them
// stay sharp, and they never add up to more than free: rows wider than
// the table would scroll sideways.
func tableShareFlex(base, flex []float32, free float32) []float32 {
	widths := make([]float32, len(base))
	copy(widths, base)
	n := min(len(flex), len(base))
	var total float32
	for i := range n {
		total += tableFlexWeight(flex[i])
	}
	if total == 0 {
		return widths
	}
	// Round the running sum down, not each share, so the shares add up to
	// free less under a pixel.
	target := float32(math.Floor(float64(free)))
	var sum, given float32
	last := 0
	for i := range n {
		if tableFlexWeight(flex[i]) > 0 {
			last = i
		}
		// weight/total first: a tiny weight times free would lose its
		// precision before the division.
		sum += free * (tableFlexWeight(flex[i]) / total)
		share := max(min(float32(math.Floor(float64(sum))), target)-given, 0)
		widths[i] += share
		given += share
	}
	// Float rounding can leave the sum just under a whole pixel, such as
	// 0.99999994 for three weights of 0.1. The last flex column takes it.
	widths[last] += target - given
	return widths
}

// tableJoinAmend runs both hooks, either of which may be nil.
func tableJoinAmend(a, b func(EventCtx)) func(EventCtx) {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	}
	return func(ctx EventCtx) {
		a(ctx)
		b(ctx)
	}
}
