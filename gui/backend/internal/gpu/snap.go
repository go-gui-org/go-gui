package gpu

import (
	"math"

	"github.com/go-gui-org/go-gui/gui"
)

// SnapRect scales a logical rect by s and rounds each device edge to a
// whole pixel (#1334). Edges round, not the size, so boxes that share
// a logical edge share a device edge. A positive size that rounds to
// zero keeps one pixel, so a hairline does not vanish. NaN and Inf
// pass through for the caller's own guards.
func SnapRect(x, y, w, h, s float32) (dx, dy, dw, dh float32) {
	dx, dw = snapSpan(x, w, s)
	dy, dh = snapSpan(y, h, s)
	return dx, dy, dw, dh
}

func snapSpan(p, size, s float32) (dp, dsize float32) {
	dp = round32(p * s)
	dsize = round32((p+size)*s) - dp
	if size > 0 && dsize == 0 {
		dsize = 1
	}
	return dp, dsize
}

// SnapFill snaps a filled rect. With SnapRuleNone it is SnapRect, so fills that
// share a logical edge share a device edge, however thin they are.
//
// rule marks a line (gui.RenderCmd.SnapAsRule: separator, table rule,
// divider).
// Edge rounding would give a 1 px line 1 or 2 device pixels (2 or 3 at scale
// 2.6) by position (#1434). The short axis of a rule takes the thickness of
// SnapThickness, as a border does. A square rule is fixed on both axes.
// SnapRuleX does this for a vertical line only.
//
// The far edge of a rule stays where SnapRect puts it, and the near edge
// moves, by one pixel at most. The next box is drawn later and starts at the
// far edge, so it cannot paint over the line. The near side belongs to a box
// that is already drawn: the line covers one pixel of it, or leaves one pixel
// of the parent visible. This is why only marked lines use it: boxes that
// must tile would show those pixels.
func SnapFill(x, y, w, h, s float32, rule gui.SnapRule) (dx, dy, dw, dh float32) {
	dx, dw = fillSpan(x, w, s, rule != gui.SnapRuleNone && w <= h)
	dy, dh = fillSpan(y, h, s, rule == gui.SnapRuleBoth && h <= w)
	return dx, dy, dw, dh
}

// fillSpan snaps one axis; across says it is the short axis of a rule.
func fillSpan(p, size, s float32, across bool) (dp, dsize float32) {
	if across && size > 0 {
		dsize = SnapThickness(size, s)
		return round32((p+size)*s) - dsize, dsize
	}
	return snapSpan(p, size, s)
}

// strokeTieBias moves an exact half pixel up in SnapStroke. Two neighbours
// reach their shared line by different float32 sums, which can differ in the
// last bit and would then round to different pixels at a tie.
const strokeTieBias = 1.0 / 256

// SnapStroke snaps the box of a border. With SnapRuleNone, a radius or no
// thickness, it is SnapRect.
//
// rule (gui.RenderCmd.SnapAsRule) is for boxes that overlap by their border
// width, so that two boxes draw one line. SnapRect places that line from the
// right (bottom) edge of one box and from the left (top) edge of the next,
// which can be different pixels: the line then looks 2 px wide (#1434). Here
// the left band, and with SnapRuleBoth the top band, snaps as a rule, from its
// far side, so both boxes name the same pixels. The right and bottom edges
// stay. A moved edge moves by one pixel at most.
//
// SnapRuleX leaves the y axis to SnapRect. Boxes that only touch there keep
// their two borders together.
func SnapStroke(x, y, w, h, th, radius, s float32, rule gui.SnapRule) (dx, dy, dw, dh float32) {
	return SnapStrokeWidth(x, y, w, h, th, SnapThickness(th, s), radius, s, rule)
}

// SnapStrokeWidth is SnapStroke for a backend that draws the line wider than
// SnapThickness(th, s): the web backend strokes at least 1 logical px. th is
// the logical width by which neighbours overlap, and t the device width drawn.
// Both places must use t, or the two copies of a line do not meet.
func SnapStrokeWidth(
	x, y, w, h, th, t, radius, s float32, rule gui.SnapRule,
) (dx, dy, dw, dh float32) {
	if rule == gui.SnapRuleNone || radius > 0 || !(th > 0) {
		return SnapRect(x, y, w, h, s)
	}
	dx, dw = strokeSpan(x, w, th, t, s)
	if rule == gui.SnapRuleBoth {
		dy, dh = strokeSpan(y, h, th, t, s)
	} else {
		dy, dh = snapSpan(y, h, s)
	}
	return dx, dy, dw, dh
}

// strokeSpan snaps one axis of a shared border; th is its logical width and t
// its device width.
func strokeSpan(p, size, th, t, s float32) (dp, dsize float32) {
	if !(size > 0) {
		return snapSpan(p, size, s)
	}
	dp = round32((p+th)*s+strokeTieBias) - t
	dsize = max(1, round32((p+size)*s+strokeTieBias)-dp)
	return dp, dsize
}

// SnapThickness scales a stroke thickness by s and rounds it to whole
// device pixels, at least one. Zero (a fill) and NaN pass through.
func SnapThickness(th, s float32) float32 {
	if !(th > 0) {
		return th
	}
	return max(1, round32(th*s))
}

// Strip is a device-space rect.
type Strip struct{ X, Y, W, H float32 }

// SnapBorderStrips snaps the box and the thickness once, then cuts the
// four border strips (top, bottom, left, right, the order of
// gui.GradientBorderRects) from those device values. Snapping each
// strip on its own lets opposite edges round to different widths at a
// fractional scale. A strip never extends past the snapped box. A
// non-positive box or thickness gives zero strips.
func SnapBorderStrips(x, y, w, h, th, s float32) [4]Strip {
	dx, dy, dw, dh := SnapRect(x, y, w, h, s)
	t := SnapThickness(th, s)
	if !(dw > 0 && dh > 0 && t > 0) {
		return [4]Strip{}
	}
	th2, tv := min(t, dh), min(t, dw)
	return [4]Strip{
		{dx, dy, dw, th2},
		{dx, dy + dh - th2, dw, th2},
		{dx, dy, tv, dh},
		{dx + dw - tv, dy, tv, dh},
	}
}

// round32 rounds halves up, not away from zero, so a box keeps its
// device size as it scrolls across the origin.
func round32(v float32) float32 {
	return float32(math.Floor(float64(v) + 0.5))
}
