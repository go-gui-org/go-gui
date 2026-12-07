//go:build js && wasm

package web

import (
	"math"

	"github.com/go-gui-org/go-gui/gui"
)

// shadowOffscreenPx is the shift used when the source's device bounds
// are not finite (a degenerate transform). Normally the shift is
// computed from the source's own device bounds (see sourceShiftPx).
const shadowOffscreenPx = -1e5

// shadowOffscreenMargin is the slack, in bitmap pixels, kept between the
// shadow source and the canvas edge by sourceShiftPx.
const shadowOffscreenMargin = 1e4

// maxBlurPx caps a blur in bitmap pixels. It mirrors soft.maxBlur. gui
// limits a filter's BlurRadius in logical pixels only, so dpiScale and a
// view zoom could still ask the browser for a very large, slow blur.
const maxBlurPx = 512

// blurBitmapPx maps a logical blur length to bitmap pixels, for canvas
// shadowBlur and filter blur(). Like the shadow offsets (#1334), both are
// in bitmap pixels and ignore the canvas transform, so the length is
// scaled by dpiScale and by the area scale of the view transform m,
// sqrt(|det|). That is the geometric mean of the axis scales, so it is
// exact for a uniform zoom or a rotation.
//
// The two properties read the number differently. Canvas shadow sigma is
// shadowBlur / 2, the same as the soft and Metal backends use for
// BlurRadius * dpiScale (#1421). The argument of filter blur() is sigma
// itself (#1422).
//
// A non-finite result falls back to blur * ds, and to 0 when that is
// non-finite too (a NaN or Inf blur): canvas ignores a non-finite
// assignment and would keep the stale value from an earlier draw. A
// negative result is 0 for the same reason. The result is at most
// maxBlurPx.
func blurBitmapPx(blur, ds float64, m affine) float64 {
	px := blur * ds * math.Sqrt(math.Abs(m[0]*m[3]-m[1]*m[2]))
	if math.IsNaN(px) || math.IsInf(px, 0) {
		px = blur * ds
		if math.IsNaN(px) || math.IsInf(px, 0) {
			return 0
		}
	}
	return min(max(px, 0), maxBlurPx)
}

// sourceShiftPx returns the device-x shift, in bitmap pixels, that puts
// all of a blurred shadow's source left of the canvas (right edge at
// x = -1). The canvas shadow offset brings the shadow back, so only the
// shadow shows. A fixed shift is not enough: a caster far from the
// origin (a panned Canvas child) would land back on the canvas. m is
// the canvas transform in bitmap pixels; the source is the caster
// inflated by spread, in logical units.
//
// The shift keeps shadowOffscreenMargin of slack. It covers an inherited
// canvas blur filter that spreads the opaque source past its corner
// bounds. The shift also adds twice the radius in bitmap pixels, a
// conservative reach for the rounded corners.
func sourceShiftPx(m affine, x, y, w, h, radius float64) float64 {
	maxX := math.Inf(-1)
	for _, c := range [4][2]float64{
		{x, y}, {x + w, y}, {x, y + h}, {x + w, y + h},
	} {
		maxX = math.Max(maxX, m[0]*c[0]+m[2]*c[1]+m[4])
	}
	if math.IsNaN(maxX) || math.IsInf(maxX, 0) {
		return shadowOffscreenPx
	}
	reach := 2 * math.Abs(radius) * (math.Abs(m[0]) + math.Abs(m[1]) +
		math.Abs(m[2]) + math.Abs(m[3]))
	// A NaN or Inf radius (roundedRectPath clamps it to 0) or a huge one
	// must not make the shift non-finite: canvas ignores a non-finite
	// transform, and the source would then paint under the caster.
	if math.IsNaN(reach) || math.IsInf(reach, 0) {
		reach = 0
	}
	reach = math.Min(reach, shadowOffscreenMargin*10)
	return -(maxX + 1 + shadowOffscreenMargin + reach)
}

// shadowClipExtent bounds the "whole canvas" rect of the caster cut-out,
// in bitmap pixels. It is drawn in device space, so it covers the canvas
// whatever the view transform: a pan or a zoom out cannot move it.
const shadowClipExtent = 1e5

// fitRadius is the radius roundedRectPath draws for a rect of w by h: it
// limits the radius to half the smaller side, as native roundRect does.
// sourceShiftPx uses it to size the reach of the source's corners. A NaN
// or infinite radius is returned unchanged: roundedRectPath clamps it to
// 0, and sourceShiftPx treats it as no reach.
func fitRadius(radius, w, h float32) float32 {
	if f := float64(radius); math.IsNaN(f) || math.IsInf(f, 0) {
		return radius
	}
	return min(radius, min(w, h)/2)
}

func (b *Backend) drawShadow(r *gui.RenderCmd) {
	// Match the GPU backends: draw the shadow only, never the
	// source, and cut the caster's own area out of it (#1419).
	// Fill-less casters (the focus ring on Radio, Toggle, Switch,
	// Tree rows and Slider) have no background to hide the source,
	// so an opaque fill there shows as a black box.
	//
	// Clip to "everything except the caster": a canvas-sized rect
	// plus the caster outline, with the even-odd rule. The rect is
	// added in device space (identity transform) so no pan or zoom of
	// a view transform can leave the caster outside it; the caster
	// outline is added under the real transform. A canvas path keeps
	// its points in device space, so the two can mix.
	ds0 := float64(b.snapScale())
	b.ctx2d.Call("save")
	b.ctx2d.Call("beginPath")
	b.ctx2d.Call("setTransform", 1, 0, 0, 1, 0, 0)
	b.ctx2d.Call("rect", -shadowClipExtent, -shadowClipExtent,
		2*shadowClipExtent, 2*shadowClipExtent)
	b.ctx2d.Call("setTransform", ds0*b.xfCur[0], ds0*b.xfCur[1],
		ds0*b.xfCur[2], ds0*b.xfCur[3], ds0*b.xfCur[4], ds0*b.xfCur[5])
	b.roundedRectPath(float64(r.X), float64(r.Y),
		float64(r.W), float64(r.H),
		float64(r.Radius))
	b.ctx2d.Call("clip", "evenodd")

	// Canvas has no native shadow spread; the source shape is
	// inflated by Spread instead, so its shadow grows beyond the
	// caster on every side.
	s := r.Spread
	if r.BlurRadius <= 0 {
		// Hard shadow: the offset, inflated rect in the shadow
		// colour, minus the caster (clip above).
		b.setFillColor(r.Color)
		x := r.X + r.OffsetX - s
		y := r.Y + r.OffsetY - s
		if r.Radius > 0 {
			b.fillRoundedRect(x, y, r.W+2*s, r.H+2*s, r.Radius+s)
		} else {
			b.ctx2d.Call("fillRect",
				float64(x), float64(y),
				float64(r.W+2*s), float64(r.H+2*s))
		}
		b.ctx2d.Call("restore")
		return
	}

	// Canvas shadow offsets are in bitmap pixels and ignore the whole
	// canvas transform, not only scale(dpiScale) (#1334). So the
	// requested offset is mapped through the linear part of xfCur and
	// scaled to bitmap pixels here.
	//
	// The source is moved off-screen by adding a device shift to the
	// translation of the canvas transform, set after the clip so the
	// clip stays in place. The shift is sized from the source's own
	// device bounds, so it lands fully off the canvas wherever the
	// caster is. The offset cancels the shift exactly, whatever xfCur
	// is. The geometry below stays in logical units.
	ds := float64(b.snapScale())
	m := b.xfCur
	dm := affine{ds * m[0], ds * m[1], ds * m[2], ds * m[3],
		ds * m[4], ds * m[5]}
	shift := sourceShiftPx(dm, float64(r.X-s), float64(r.Y-s),
		float64(r.W+2*s), float64(r.H+2*s),
		float64(fitRadius(r.Radius+s, r.W+2*s, r.H+2*s)))
	b.ctx2d.Call("setTransform", dm[0], dm[1], dm[2], dm[3],
		dm[4]+shift, dm[5])
	ox, oy := float64(r.OffsetX), float64(r.OffsetY)
	b.ctx2d.Set("shadowColor", b.cssColorCached(r.Color))
	b.ctx2d.Set("shadowBlur", blurBitmapPx(float64(r.BlurRadius), ds, m))
	b.ctx2d.Set("shadowOffsetX", ds*(m[0]*ox+m[2]*oy)-shift)
	b.ctx2d.Set("shadowOffsetY", ds*(m[1]*ox+m[3]*oy))
	// Opaque source so shadow opacity = shadowColor alpha alone,
	// not multiplied by fill alpha.
	b.ctx2d.Set("fillStyle", "#000")
	if r.Radius > 0 {
		b.fillRoundedRect(r.X-s, r.Y-s, r.W+2*s, r.H+2*s, r.Radius+s)
	} else {
		b.ctx2d.Call("fillRect",
			float64(r.X-s), float64(r.Y-s),
			float64(r.W+2*s), float64(r.H+2*s))
	}
	b.ctx2d.Call("restore")
}
