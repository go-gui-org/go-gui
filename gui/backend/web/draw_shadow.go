//go:build js && wasm

package web

import "github.com/go-gui-org/go-gui/gui"

// shadowOffscreenPx shifts a blurred shadow's source shape this far on
// the device x axis, in bitmap pixels, so it lands off the canvas. The
// canvas shadow offset brings the shadow back, so only the shadow
// shows. The shift is in device space so no view transform (a zoom out,
// say) can pull the source back onto the canvas.
const shadowOffscreenPx = -1e5

// shadowClipExtent bounds the "whole canvas" rect of the caster cut-out,
// in bitmap pixels. It is drawn in device space, so it covers the canvas
// whatever the view transform: a pan or a zoom out cannot move it.
const shadowClipExtent = 1e5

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
		float64(r.W), float64(r.H), float64(r.Radius))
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
	// The source is moved off-screen by adding shadowOffscreenPx to the
	// device translation of the canvas transform, set after the clip so
	// the clip stays in place. The offset cancels that move exactly,
	// whatever xfCur is. The geometry below stays in logical units.
	ds := float64(b.snapScale())
	m := b.xfCur
	b.ctx2d.Call("setTransform", ds*m[0], ds*m[1], ds*m[2], ds*m[3],
		ds*m[4]+shadowOffscreenPx, ds*m[5])
	ox, oy := float64(r.OffsetX), float64(r.OffsetY)
	b.ctx2d.Set("shadowColor", b.cssColorCached(r.Color))
	b.ctx2d.Set("shadowBlur", float64(r.BlurRadius))
	b.ctx2d.Set("shadowOffsetX", ds*(m[0]*ox+m[2]*oy)-shadowOffscreenPx)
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
