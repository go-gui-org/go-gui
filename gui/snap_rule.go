package gui

import "math"

// SnapRule says on which axes a shape is a line for device-pixel snapping
// (#1434, #1436). The zero value changes nothing.
//
// A rule makes equal lines look equal at a fractional scale such as 1.25. The
// layout gives a marked line a width that is a whole number of device pixels:
// the short side of a thin fill with no border, or the width of a border. At
// 1.25, a 1 px line is 0.8 logical px wide. Backends round the edges of all
// boxes in the same way, so a line then has one thickness at every position
// and its neighbors meet it with no gap and no overlap.
//
// If boxes overlap by a marked border (negative Spacing), the overlap must be
// the same snapped width: round(width*scale)/scale, at least one device pixel,
// where scale is [Window.BackingScale]. Table and data grid do this.
type SnapRule uint8

// SnapRule values. On a shape with a border, SnapRuleBoth and SnapRuleX do the
// same: a border has one width on all sides. They differ on a fill.
const (
	// SnapRuleNone is the zero value: no rule.
	SnapRuleNone SnapRule = iota
	// SnapRuleBoth is for a line in either direction, and for cells that
	// share their border with a neighbor.
	SnapRuleBoth
	// SnapRuleX is for the x axis only: on a fill, it snaps the width of
	// a vertical line and never a height.
	SnapRuleX
)

// snapLineWidth gives a line width that is a whole number of device pixels at
// scale, at least one. Edge rounding then gives the line this many pixels at
// every position: round(p*s+n)-round(p*s) is n. The width passes through when
// there is no line, or when the scale is not known yet (before the first
// frame) or broken.
func snapLineWidth(v, scale float32) float32 {
	if !(v > 0) || !(scale > 0) || !f32IsFinite(v) || !f32IsFinite(scale) {
		return v
	}
	n := max(1, float32(math.Floor(float64(v*scale)+0.5)))
	return n / scale
}

// snapRuleShape applies shape.snapAsRule to its geometry. It runs at layout
// generation, before any size pass, so the neighbors are placed from the
// snapped width. With a border, the rule is about the border lines. Without
// one, it is about the short side of the fill. A side with no size takes its
// minimum, but not on a Fill side, which the fill pass stretches. A side with
// neither is the long one.
func snapRuleShape(shape *Shape, scale float32) {
	if shape.snapAsRule == SnapRuleNone {
		return
	}
	if shape.SizeBorder > 0 {
		shape.SizeBorder = snapLineWidth(shape.SizeBorder, scale)
		return
	}
	w, h := shape.Width, shape.Height
	if !(w > 0) && shape.Sizing.Width != SizingFill {
		w = shape.MinWidth
	}
	if !(h > 0) && shape.Sizing.Height != SizingFill {
		h = shape.MinHeight
	}
	if w > 0 && (!(h > 0) || w <= h) {
		shape.Width = snapLineWidth(shape.Width, scale)
		shape.MinWidth = snapLineWidth(shape.MinWidth, scale)
		shape.MaxWidth = snapLineWidth(shape.MaxWidth, scale)
	}
	if shape.snapAsRule == SnapRuleBoth && h > 0 && (!(w > 0) || h <= w) {
		shape.Height = snapLineWidth(shape.Height, scale)
		shape.MinHeight = snapLineWidth(shape.MinHeight, scale)
		shape.MaxHeight = snapLineWidth(shape.MaxHeight, scale)
	}
}
