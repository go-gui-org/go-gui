package gui

// SnapRule says on which axes a shape is a line for device-pixel snapping
// (#1434). The zero value changes nothing: edges round, so fills tile.
//
// A rule makes equal lines look equal at a fractional scale such as 1.25.
// On a shape with no border, the short side of a thin fill takes one whole
// thickness at every position. On a shape with a border and no radius, the
// border lines up with the border of a neighbor that overlaps it by the
// border width.
//
// Set a rule only on the axes where that overlap exists. On a bordered box
// that touches a neighbor without overlap, and on thin fills that must
// tile, a rule can open 1 px gaps.
type SnapRule uint8

// SnapRule values.
const (
	// SnapRuleNone is the zero value: no rule.
	SnapRuleNone SnapRule = iota
	// SnapRuleBoth is for a line in either direction, and for cells that
	// overlap their neighbors on both axes, as table cells do.
	SnapRuleBoth
	// SnapRuleX is for the x axis only: a vertical line, or cells that
	// overlap side by side while their rows only touch, as data grid
	// cells do.
	SnapRuleX
)
