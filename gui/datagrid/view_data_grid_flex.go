package datagrid

import (
	"maps"
	"math"

	gg "github.com/go-gui-org/go-gui/gui"
)

// Flex columns (#1457).
//
// A column with a Flex above 0 grows into the width the columns leave
// free in the grid. The grid builds its view before layout, so it reads
// that width from the scroll body of the last frame, as it reads its
// viewport height (dataGridViewport). A change asks for one more frame.
// A grid with no flex column builds as before: nothing is recorded and
// its widths are the base widths.

// dataGridFlexCache holds the widths of the last share, so a settled
// grid allocates nothing.
type dataGridFlexCache struct {
	widths map[string]float32
	sig    uint64
}

// dataGridFlexCol is one column that takes a share.
type dataGridFlexCol struct {
	id     string
	weight float32
	// room is how much the column can still grow before MaxWidth.
	room  float32
	share float32
	full  bool
}

// dataGridFlexRoom returns the width of the scroll body's rows on the
// last frame, and the AmendLayout hook that records it. It returns 0 and
// a nil hook for a grid with no visible flex column. A grid of Fit width
// measures its body too: the body gives its parent the width of the
// rows before flex (dataGridFitWidth), so the body is wider than that
// only when the toolbar, a pager or MinWidth make the grid wider.
func dataGridFlexRoom(w *gg.Window, cfg *DataGridCfg, columns []GridColumnCfg) (float32, func(gg.EventCtx)) {
	if !dataGridHasFlex(columns) {
		return 0, nil
	}
	rooms := gg.StateMap[string, float32](w, nsDgFlexRoom, capViewport)
	used := rooms.GetOr(cfg.ID, 0)
	count := dataGridFlexCountOf(w)
	count.add()
	gutter := dataGridScrollPadding(cfg).Right
	gridID := cfg.ID
	// The hook runs under the frame lock: InvalidateLayout only sets a
	// flag, so it is safe here.
	return used, func(ctx gg.EventCtx) {
		count.amended = true
		room := ctx.Layout.Shape.Width - gutter
		if !(room >= 0) || math.IsInf(float64(room), 0) {
			return
		}
		// With more flex grids in a pass than the cap, each frame would
		// evict another grid's entry and the frames would not end. A full
		// map with fewer grids holds grids no longer shown, and those go
		// first (see dataGridViewportAmend).
		crowded := count.grids > capViewport &&
			rooms.Len() >= capViewport && !rooms.Contains(gridID)
		rooms.Set(gridID, room)
		if !crowded && (room-used > dataGridDeadband || used-room > dataGridDeadband) {
			ctx.Window.InvalidateLayout()
		}
	}
}

// dataGridFlexCountOf returns the window's count of the grids in one
// view pass that read the flex room map. It works as
// dataGridViewportCountOf does.
func dataGridFlexCountOf(w *gg.Window) *dataGridViewportCount {
	sm := gg.StateMap[string, *dataGridViewportCount](w, nsDgFlexCount, 1)
	count, ok := sm.Get("")
	if !ok {
		count = &dataGridViewportCount{}
		sm.Set("", count)
	}
	return count
}

// dataGridFitWidth is the width a part of the grid that holds rows,
// with padding pad, gives a parent of Fit width: the rows before flex
// columns take their share. A share then never widens that parent, so
// it goes back when what made the parent wide shrinks. 0, for a grid
// with no flex column, counts the content.
func dataGridFitWidth(cfg *DataGridCfg, pad gg.Padding) float32 {
	if cfg.flexBase <= 0 {
		return 0
	}
	return cfg.flexBase + pad.Width()
}

// dataGridFlexWeight is the Flex the grid uses for col: 0 when Flex is
// not a finite number above 0. An Inf
// weight made the shares NaN. Read here, not written into col: the
// grid's Columns share their array with the app's (#1480).
func dataGridFlexWeight(col *GridColumnCfg) float32 {
	if !(col.Flex > 0) || math.IsInf(float64(col.Flex), 1) {
		return 0
	}
	return col.Flex
}

func dataGridHasFlex(columns []GridColumnCfg) bool {
	for i := range columns {
		if dataGridFlexWeight(&columns[i]) > 0 && columns[i].ID != "" {
			return true
		}
	}
	return false
}

// dataGridFlexWidths gives the flex columns their share of free, the
// width the rows leave free in the body. It reports false, and allocates
// nothing, when there is nothing to share. A column without an ID has
// no entry in the widths and takes no share.
func dataGridFlexWidths(gridID string, columns []GridColumnCfg, base map[string]float32,
	free float32, w *gg.Window) (map[string]float32, bool) {
	if !(free > dataGridDeadband) || math.IsInf(float64(free), 0) {
		return nil, false
	}
	stored, _ := gg.StateMap[string, dataGridColWidths](w, nsDgColWidths, capModerate).Get(gridID)
	sig := dataGridFlexSignature(columns, base, stored.Fixed, free)
	cache := gg.StateMap[string, dataGridFlexCache](w, nsDgFlexCache, capModerate)
	if c, ok := cache.Get(gridID); ok && c.sig == sig {
		return c.widths, c.widths != nil
	}
	widths := dataGridShareFlex(columns, base, stored.Fixed, free)
	cache.Set(gridID, dataGridFlexCache{widths: widths, sig: sig})
	return widths, widths != nil
}

// dataGridShareFlex splits free between the flex columns in proportion
// to their Flex. A column that reaches its MaxWidth stops there, and the
// others share what it could not take. The shares are whole pixels, so
// the cell borders after them stay sharp. Returns nil when no column
// can take a share.
func dataGridShareFlex(columns []GridColumnCfg, base map[string]float32,
	fixed map[string]bool, free float32) map[string]float32 {
	var flex []dataGridFlexCol
	for _, col := range columns {
		weight := dataGridFlexWeight(&col)
		if weight == 0 || col.ID == "" || fixed[col.ID] {
			continue
		}
		room := float32(math.MaxFloat32)
		if col.MaxWidth.IsSet() {
			// Whole pixels, so a column that fills takes a whole share.
			room = float32(math.Floor(float64(
				dataGridClampWidth(col, math.MaxFloat32) - dataGridColumnWidthFor(col, base))))
		}
		if room >= 1 {
			flex = append(flex, dataGridFlexCol{id: col.ID, weight: weight, room: room})
		}
	}
	if len(flex) == 0 {
		return nil
	}

	// Each pass fills the columns whose share would pass their room.
	// That only raises the shares of the rest, so a full column stays
	// full, and the passes end when none fills.
	left := free
	for {
		// float64: large weights keep their ratio, and no sum of
		// float32 weights overflows.
		var total float64
		for i := range flex {
			if !flex[i].full {
				total += float64(flex[i].weight)
			}
		}
		if total == 0 {
			break
		}
		filled := false
		for i := range flex {
			f := &flex[i]
			// weight/total first: a tiny weight times left would lose
			// its precision before the division.
			if !f.full && float32(float64(left)*(float64(f.weight)/total)) >= f.room {
				f.share, f.full, filled = f.room, true, true
				left -= f.room
			}
		}
		if filled {
			continue
		}
		// Round the running sum down, not each share: the shares then add
		// up to the free width less under a pixel. Never more: rows wider
		// than the body would scroll sideways.
		target := float32(math.Floor(float64(left)))
		var sum, given float32
		for i := range flex {
			f := &flex[i]
			if f.full {
				continue
			}
			sum += float32(float64(left) * (float64(f.weight) / total))
			share := min(min(float32(math.Floor(float64(sum))), target)-given, f.room)
			f.share = max(share, 0)
			given += f.share
		}
		// Float rounding can leave the sum just under a whole pixel, such
		// as 0.99999994 for three weights of 0.1. The last columns with
		// room take what is left.
		for i := len(flex) - 1; i >= 0 && given < target; i-- {
			f := &flex[i]
			if f.full {
				continue
			}
			add := min(target-given, f.room-f.share)
			f.share += add
			given += add
		}
		break
	}

	widths := make(map[string]float32, len(base))
	maps.Copy(widths, base)
	for _, f := range flex {
		widths[f.id] += f.share
	}
	return widths
}

// dataGridFlexSignature hashes what a share depends on (FNV-1a): every
// column's ID and base width, because the result holds them all, and the
// Flex, MaxWidth and hand-sized flag of the flex columns.
func dataGridFlexSignature(columns []GridColumnCfg, base map[string]float32,
	fixed map[string]bool, free float32) uint64 {
	h := uint64(14695981039346656037)
	word := func(v uint32) {
		for range 4 {
			h ^= uint64(v & 0xff)
			h *= 1099511628211
			v >>= 8
		}
	}
	word(math.Float32bits(free))
	for _, col := range columns {
		for i := range len(col.ID) {
			h ^= uint64(col.ID[i])
			h *= 1099511628211
		}
		word(math.Float32bits(dataGridColumnWidthFor(col, base)))
		weight := dataGridFlexWeight(&col)
		if weight == 0 {
			word(0)
			continue
		}
		word(math.Float32bits(weight))
		word(math.Float32bits(col.MaxWidth.Get(-1)))
		if fixed[col.ID] {
			word(1)
		} else {
			word(2)
		}
	}
	return h
}

// dataGridJoinAmend runs both hooks, either of which may be nil.
func dataGridJoinAmend(a, b func(gg.EventCtx)) func(gg.EventCtx) {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	}
	return func(ctx gg.EventCtx) {
		a(ctx)
		b(ctx)
	}
}
