package gpu

import "math"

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

// SnapFill snaps a filled rect. Without rule it is SnapRect, so fills that
// share a logical edge share a device edge, however thin they are.
//
// rule marks a line (gui.RenderCmd.Rule: separator, table rule, divider).
// Edge rounding would give a 1 px line 1 or 2 device pixels (2 or 3 at scale
// 2.6) by position (#1434). The short axis of a rule takes the thickness of
// SnapThickness, as a border does. A square rule is fixed on both axes.
//
// The far edge of a rule stays where SnapRect puts it, and the near edge
// moves, by one pixel at most. The next box is drawn later and starts at the
// far edge, so it cannot paint over the line. The near side belongs to a box
// that is already drawn: the line covers one pixel of it, or leaves one pixel
// of the parent visible. This is why only marked lines use it: boxes that
// must tile would show those pixels.
func SnapFill(x, y, w, h, s float32, rule bool) (dx, dy, dw, dh float32) {
	dx, dw = fillSpan(x, w, s, rule && w <= h)
	dy, dh = fillSpan(y, h, s, rule && h <= w)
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
