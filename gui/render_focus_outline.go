package gui

// Drawing of the focus rings of Radio (outset) and Button (inset),
// see focusOutline (#1430).

// hasFocusOutline reports whether s carries a ring that would draw.
func hasFocusOutline(s *Shape) bool {
	return s != nil && s.fx != nil && s.fx.focusOutline.visible()
}

// hasInsetOutline reports whether s carries a ring inside its own bounds.
// Such a shape draws the ring itself, after its children. An outset ring
// is drawn by the parent instead, so that later siblings do not cover it.
func hasInsetOutline(s *Shape) bool {
	return hasFocusOutline(s) && s.fx.focusOutline.inset
}

// renderFocusOutline strokes a focused control's ring along the rect its
// border follows, with a radius concentric with that border. An outset
// ring is outside the control's bounds: a clip of an ancestor that the
// control touches cuts it. clip is the clip the control itself was drawn
// in.
func renderFocusOutline(shape *Shape, clip drawClip, w *Window) {
	if !hasFocusOutline(shape) {
		return
	}
	var dr drawClip
	var radius float32
	switch shape.shapeType {
	case shapeRectangle:
		dr, radius = containerBody(shape), shape.Radius
	case shapeCircle:
		dr, _, _, radius = circleRing(shape)
	default:
		return
	}
	o := shape.fx.focusOutline
	// The stroke lies inside its rect. Outset, the rect grows by the
	// gap and by the stroke's own width. Inset, it shrinks by the gap.
	out := o.reach()
	if o.inset {
		out = -o.gap
	}
	grown := drawClip{X: dr.X - out, Y: dr.Y - out,
		Width: dr.Width + 2*out, Height: dr.Height + 2*out}
	// A gap wider than the control leaves no ring to draw.
	if grown.Width <= 0 || grown.Height <= 0 || !rectsOverlap(grown, clip) {
		return
	}
	// A square corner stays square; a rounded one follows the rect.
	if radius > 0 {
		radius = f32Max(radius+out, 0)
	}
	emitRenderer(RenderCmd{
		Kind:      RenderStrokeRect,
		X:         grown.X,
		Y:         grown.Y,
		W:         grown.Width,
		H:         grown.Height,
		Color:     dimColor(o.color, shape.Opacity, shape.Disabled),
		Radius:    radius,
		Thickness: o.width,
	}, w)
}
