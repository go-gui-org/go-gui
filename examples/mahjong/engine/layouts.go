package engine

// Built-in layouts. Each one is data only: a list of row runs in
// half-tile units (see Run). To add a layout, append an entry to
// layoutDefs; tests check every entry with Layout.Validate.
//
// Coordinates below are written as 2*tile so the tile grid is easy to
// read: Run{Z, 2*row, 2*col, count}.

var layoutDefs = []struct {
	name string
	runs []Run
}{
	{name: "Turtle", runs: turtleRuns},
	{name: "Fortress", runs: fortressRuns},
	{name: "Pyramid", runs: pyramidRuns},
}

// turtleRuns is the classic 144-tile turtle: an 87-tile base with three
// end tiles set half a row down, then 6×6, 4×4 and 2×2 layers, and one
// tile on top that sits across the centre of the 2×2.
var turtleRuns = []Run{
	// Layer 0: rows of 12, 8, 10, 12, 12, 10, 8, 12 tiles.
	{0, 2 * 0, 2 * 1, 12},
	{0, 2 * 1, 2 * 3, 8},
	{0, 2 * 2, 2 * 2, 10},
	{0, 2 * 3, 2 * 1, 12},
	{0, 2 * 4, 2 * 1, 12},
	{0, 2 * 5, 2 * 2, 10},
	{0, 2 * 6, 2 * 3, 8},
	{0, 2 * 7, 2 * 1, 12},
	// The end tiles sit half a row between rows 3 and 4: one on the
	// left, two on the right.
	{0, 7, 2 * 0, 1},
	{0, 7, 2 * 13, 2},
	// Layer 1: 6×6.
	{1, 2 * 1, 2 * 4, 6},
	{1, 2 * 2, 2 * 4, 6},
	{1, 2 * 3, 2 * 4, 6},
	{1, 2 * 4, 2 * 4, 6},
	{1, 2 * 5, 2 * 4, 6},
	{1, 2 * 6, 2 * 4, 6},
	// Layer 2: 4×4.
	{2, 2 * 2, 2 * 5, 4},
	{2, 2 * 3, 2 * 5, 4},
	{2, 2 * 4, 2 * 5, 4},
	{2, 2 * 5, 2 * 5, 4},
	// Layer 3: 2×2.
	{3, 2 * 3, 2 * 6, 2},
	{3, 2 * 4, 2 * 6, 2},
	// Layer 4: the cap, centred over the 2×2.
	{4, 7, 13, 1},
}

// fortressRuns is a simple rectangle: a 12×8 base (96 tiles) with an 8×6
// keep (48 tiles) in the middle.
var fortressRuns = func() []Run {
	runs := make([]Run, 0, 8+6)
	for row := range 8 {
		runs = append(runs, Run{0, 2 * row, 0, 12})
	}
	for row := range 6 {
		runs = append(runs, Run{1, 2 * (row + 1), 2 * 2, 8})
	}
	return runs
}()

// pyramidRuns is a stepped pyramid: 9×8, 7×6, 5×4 and 3×2 layers (140
// tiles) with a 2×2 cap (4 tiles) set half a tile in on the 3-wide top.
var pyramidRuns = func() []Run {
	runs := make([]Run, 0, 8+6+4+2+2)
	steps := []struct{ w, h int }{{9, 8}, {7, 6}, {5, 4}, {3, 2}}
	for z, s := range steps {
		for row := range s.h {
			runs = append(runs, Run{z, 2 * (row + z), 2 * z, s.w})
		}
	}
	// Cap: 2 wide over the 3-wide layer, so it sits at column 3.5.
	runs = append(runs, Run{4, 2 * 3, 7, 2}, Run{4, 2 * 4, 7, 2})
	return runs
}()

// Layouts returns the built-in layouts in menu order. Each call builds
// fresh values, so a caller may keep or change them.
func Layouts() []*Layout {
	out := make([]*Layout, len(layoutDefs))
	for i, d := range layoutDefs {
		out[i] = NewLayout(d.name, d.runs)
	}
	return out
}
