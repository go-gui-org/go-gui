package gui

// layoutPositions sets positions and handles alignment.
func layoutPositions(layout *Layout, offsetX, offsetY float32, w *Window) {
	layoutPositionsDepth(layout, offsetX, offsetY, w, 0)
}

func layoutPositionsDepth(layout *Layout, offsetX, offsetY float32, w *Window, depth int) {
	if overMaxDepth(depth) {
		return
	}
	layout.Shape.X += offsetX
	layout.Shape.Y += offsetY

	axis := layout.Shape.Axis
	spacing := layout.Shape.Spacing

	if layout.Shape.Scrollable {
		layout.Shape.Clip = true
	}

	isRTL := effectiveTextDir(layout.Shape) == TextDirRTL

	if axis == axisGrid {
		layoutGridPositions(layout, w, depth, isRTL)
		return
	}

	x, y := layoutChildStartPos(layout, isRTL, axis, w)
	layoutW, layoutH := layoutRotatedDims(layout, isRTL && axis == axisLeftToRight, &x, &y)
	hAlign := resolveHAlign(layout.Shape.HAlign, isRTL)
	x, y = applyContainerAlignment(layout, hAlign, axis, isRTL, x, y, layoutW, layoutH)

	for i := range layout.Children {
		child := &layout.Children[i]
		var xAlign, yAlign float32
		switch axis {
		case axisLeftToRight:
			yAlign = childCrossAxisVAlign(child, layout.Shape, layoutH)
		case axisStack:
			// Both axes are a cross axis in a Stack, so each child is
			// aligned on both.
			xAlign = childCrossAxisHAlign(child, layout.Shape, hAlign, isRTL, layoutW)
			yAlign = childCrossAxisVAlign(child, layout.Shape, layoutH)
		case axisNone:
			// A Canvas child sits at its own X/Y and is not aligned. The
			// shift added each child's own share of the free space, so
			// children of different widths moved apart, and under RTL the
			// default alignment did it with no HAlign set. Neither the
			// scroll range nor the Fit size counted the shift (#1358).
		default:
			xAlign = childCrossAxisHAlign(child, layout.Shape, hAlign, isRTL, layoutW)
		}

		if isRTL && axis == axisLeftToRight {
			layoutPositionsDepth(child, x-child.Shape.Width+xAlign, y+yAlign, w, depth+1)
		} else {
			layoutPositionsDepth(child, x+xAlign, y+yAlign, w, depth+1)
		}

		// Advance past in-flow children only, the set sizing counted
		// (skipLayoutChild). A Float left in the tree must not push its
		// siblings along. A Stack does not advance: every child starts at
		// the same origin, so Spacing has no effect.
		if !skipLayoutChild(child.Shape) {
			switch axis {
			case axisLeftToRight:
				if isRTL {
					x -= child.Shape.Width + spacing
				} else {
					x += child.Shape.Width + spacing
				}
			case axisTopToBottom:
				y += child.Shape.Height + spacing
			}
		}
	}
}

// layoutChildStartPos returns the starting x,y for child positioning,
// adjusted for text direction, scroll offset, and padding.
func layoutChildStartPos(
	layout *Layout, isRTL bool, axis Axis, w *Window,
) (x, y float32) {
	if isRTL && axis == axisLeftToRight {
		x = layout.Shape.X + layout.Shape.Width - layout.Shape.PaddingLeft() +
			scrollWindowInset(layout.Shape)
	} else if isRTL && axis != axisNone {
		// A column or stack mirrors its padding: Padding.Left is the
		// start inset, on the right, so the left inset is Padding.Right.
		// A Canvas uses left-to-right coordinates in either direction, as
		// its scroll offset does (scrollMirrorsX), so it takes the LTR
		// start below (#1358).
		x = layout.Shape.X + layout.Shape.Padding.Right +
			layout.Shape.SizeBorder
	} else {
		x = layout.Shape.X + layout.Shape.PaddingLeft() -
			scrollWindowInset(layout.Shape)
	}
	y = layout.Shape.Y + layout.Shape.PaddingTop()

	if layout.Shape.Scrollable {
		sx := w.scrollX()
		sy := w.scrollY()
		id := layout.Shape.idKey()
		if v, ok := sx.Get(id); ok {
			// Rows with frozen columns stay in place (scroll_window.go).
			v = scrollOwnX(v, scrollLead(layout.Shape))
			// An RTL container starts its content at the right edge, so
			// what does not fit is off the left, and the offset — a
			// distance from that start edge — moves the children back to
			// the right (scrollMirrorsX). Adding it here pushed the
			// overflow further off the left, where nothing could reach it.
			if scrollMirrorsX(layout.Shape) {
				x -= v
			} else {
				x += v
			}
		}
		if v, ok := sy.Get(id); ok {
			y += v
		}
	} else if dx, ok := scrollLinkedX(layout.Shape, w); ok {
		// Follows another container's X offset (scroll_link.go), the
		// same way that container moves its own children.
		x += dx
	}
	return x, y
}

// layoutRotatedDims handles quarter-turn dimension swapping and
// adjusts x,y to center children in the internal coordinate space.
// rtlRow is set when x starts at the right edge (an RTL row), where the
// unrotated frame's right edge is left of the display box's right edge,
// so the correction is subtracted instead of added.
func layoutRotatedDims(layout *Layout, rtlRow bool, x, y *float32) (w, h float32) {
	w = layout.Shape.Width
	h = layout.Shape.Height
	turns := layout.Shape.QuarterTurns
	if turns == 1 || turns == 3 {
		contentW := h // swapped back
		contentH := w
		if rtlRow {
			*x -= (w - contentW) / 2
		} else {
			*x += (w - contentW) / 2
		}
		*y += (h - contentH) / 2
		w = contentW
		h = contentH
	}
	return w, h
}

// resolveHAlign maps logical start/end alignment to physical
// left/right based on text direction.
func resolveHAlign(hAlign HorizontalAlign, isRTL bool) HorizontalAlign {
	switch hAlign {
	case HAlignStart:
		if isRTL {
			return HAlignRight
		}
		return HAlignLeft
	case HAlignEnd:
		if isRTL {
			return HAlignLeft
		}
		return HAlignRight
	default:
		return hAlign
	}
}

// applyContainerAlignment adjusts the start position based on
// horizontal or vertical alignment within the container. Uses the
// fill-pass content dimension cache to avoid redundant child-tree
// summation.
func applyContainerAlignment(
	layout *Layout, hAlign HorizontalAlign, axis Axis, isRTL bool,
	x, y, layoutW, layoutH float32,
) (float32, float32) {
	switch axis {
	case axisLeftToRight:
		var remaining float32
		if isRTL && hAlign != HAlignRight ||
			!isRTL && hAlign != HAlignLeft {
			remaining = layoutW - layout.Shape.paddingWidth() -
				contentWidth(layout)
			if hAlign == HAlignCenter {
				remaining /= 2
			}
			// Overflow leaves no space to align in: pin at the
			// start edge, as the cross-axis helpers do.
			remaining = f32Max(0, remaining)
		}
		if isRTL {
			x -= remaining
		} else {
			x += remaining
		}
	case axisTopToBottom:
		if layout.Shape.VAlign != VAlignTop {
			remaining := layoutH - layout.Shape.paddingHeight() -
				contentHeight(layout)
			if layout.Shape.VAlign == VAlignMiddle {
				remaining /= 2
			}
			y += f32Max(0, remaining)
		}
	}
	return x, y
}

// childCrossAxisVAlign computes the vertical offset to center or
// bottom-align a child within a horizontal layout (AxisLeftToRight).
func childCrossAxisVAlign(
	child *Layout, parent *Shape, layoutH float32,
) (yAlign float32) {
	remaining := layoutH - child.Shape.Height -
		parent.paddingHeight()
	if remaining > 0 {
		switch parent.VAlign {
		case VAlignTop:
		case VAlignMiddle:
			yAlign = remaining / 2
		default:
			yAlign = remaining
		}
	}
	return yAlign
}

// childCrossAxisHAlign computes the horizontal offset to center or
// right-align a child within a vertical layout (AxisTopToBottom).
//
// A child wider than the layout has no room to align in, so it is
// pinned at the start edge: the left one, or under RTL the right one,
// with the rest sticking out past the end edge as a browser does with
// dir="rtl". That is also where an RTL scroll container's offset 0 is
// (scrollMirrorsX), so the unscrolled view shows the child's start
// (#1345). A Canvas (axisNone) never calls this: its children carry an X.
//
// A parent with overflowToAlign aligns an over-wide child by hAlign
// instead, in either direction: a sliding end-side SidePanel keeps its
// content at its outer edge that way (#1513). The rule is gated, not
// general, because every end or center aligned container with over-wide
// content would move with it.
func childCrossAxisHAlign(
	child *Layout, parent *Shape,
	hAlign HorizontalAlign, isRTL bool, layoutW float32,
) (xAlign float32) {
	remaining := layoutW - child.Shape.Width -
		parent.paddingWidth()
	if remaining < 0 && parent.overflowToAlign {
		switch hAlign {
		case HAlignLeft:
			return 0
		case HAlignCenter:
			return remaining / 2
		default:
			return remaining
		}
	}
	if remaining < 0 && isRTL {
		return remaining
	}
	if remaining > 0 {
		switch hAlign {
		case HAlignLeft:
		case HAlignCenter:
			xAlign = remaining / 2
		default:
			xAlign = remaining
		}
	}
	return xAlign
}

// layoutSetShapeClips sets each shape's clip rect. Hit testing reads
// it directly, and renderLayout derives the scissor it emits from it,
// so the two passes agree only while this walk applies the same insets
// the renderer does.
func layoutSetShapeClips(layout *Layout, clip drawClip) {
	layoutSetShapeClipsDepth(layout, clip, 0)
}

func layoutSetShapeClipsDepth(layout *Layout, clip drawClip, depth int) {
	if layout == nil || overMaxDepth(depth) {
		return
	}
	if layout.Shape == nil {
		// A hand-built mid-tree node carries no Shape and clips
		// nothing, but the walk still descends into its children so
		// a valid subtree below stays reachable, matching
		// findLayoutDepth.
		for i := range layout.Children {
			layoutSetShapeClipsDepth(&layout.Children[i], clip, depth+1)
		}
		return
	}
	// A transformed view is drawn, and hit tested, in its own frame.
	// The clip its ancestors pass is in the parent's frame, and under a
	// turn, a skew or perspective no rect in the view's frame holds it.
	// So the view keeps it (xf.outer), the pointer is tested against it
	// before it is mapped in (xfCoordsInverse), and inside the view the
	// clips start unbounded. They also then do not depend on the
	// matrix, which a render-only frame can change.
	if xf := layout.Shape.xf; xf != nil {
		xf.outer = clip
		clip = xfUnboundedClip
	}
	shapeClip := shapeBounds(layout.Shape)
	if r, ok := rectIntersection(shapeClip, clip); ok {
		layout.Shape.shapeClip = r
	} else {
		layout.Shape.shapeClip = drawClip{}
	}
	childClip := layout.Shape.shapeClip
	// OverDraw children (scrollbars) sit in the padding band at the
	// container's edge, so they keep the uninset rect. Read from the
	// shape, not from childClip, which the inset below rebinds.
	overClip := layout.Shape.shapeClip
	// A clipping container scissors its children to its content box,
	// so hit testing and a child's own clip must use the same rect the
	// renderer emits — not the container's full bounds. Without this a
	// clipped child (a Markdown code block) scrolled past the scroll
	// viewport's padding edge re-derives its clip from an uninset rect
	// and paints above the viewport.
	if layout.Shape.Clip {
		childClip = clipContentBox(layout.Shape)
	}
	// For rotated containers, children live in the internal
	// (unrotated) coordinate space which may be larger than
	// the display rect in the swapped dimension. Under a half turn
	// the frame is the same box, but the clip is mirrored.
	if layout.Shape.QuarterTurns > 0 {
		rotated := rotateClipToUnrotated(shapeBounds(layout.Shape), layout.Shape)
		// The unrotated frame still sits inside every ancestor clip,
		// and inside the content box when this container clips. Without
		// the intersection, children scrolled out of a viewport stay
		// hit-testable there. The bound lives in the screen frame,
		// so it is carried into the unrotated frame before the
		// intersection: a quarter turn about the box center swaps
		// the rectangle's width and height around that same center
		// (issue #976). Intersecting across frames kept only the
		// square where the two frames overlap.
		bound := clip
		if layout.Shape.Clip {
			bound = childClip
		}
		bound = rotateClipToUnrotated(bound, layout.Shape)
		if r, ok := rectIntersection(rotated, bound); ok {
			childClip = r
		} else {
			childClip = drawClip{}
		}
		overClip = childClip
	}
	for i := range layout.Children {
		cc := childClip
		childShape := layout.Children[i].Shape
		if childShape != nil && childShape.OverDraw {
			cc = overClip
		}
		layoutSetShapeClipsDepth(&layout.Children[i], cc, depth+1)
	}
}

// rotateClipToUnrotated maps a screen-frame clip rect into the
// unrotated frame of a quarter-turned shape, rotating about the
// shape center: rotateCoordsInverse applied to two opposite corners.
// A quarter turn maps a rect to a rect, so the result is exact. Under
// 90° and 270° the dimensions swap; under 180° the rect is mirrored
// about the center, so a clip that cuts off one end of the drawn box
// cuts off the other end of the unturned frame.
func rotateClipToUnrotated(bound drawClip, shape *Shape) drawClip {
	if shape == nil || shape.QuarterTurns == 0 {
		return bound
	}
	if bound.Width <= 0 || bound.Height <= 0 {
		return drawClip{}
	}
	ax, ay := rotateCoordsInverse(shape, bound.X, bound.Y)
	bx, by := rotateCoordsInverse(shape, bound.X+bound.Width, bound.Y+bound.Height)
	return drawClip{
		X: min(ax, bx), Y: min(ay, by),
		Width: f32Abs(bx - ax), Height: f32Abs(by - ay),
	}
}

// layoutAdjustScrollOffsets ensures scroll offsets are in range.
func layoutAdjustScrollOffsets(layout *Layout, w *Window) {
	layoutAdjustScrollOffsetsDepth(layout, w, 0)
}

func layoutAdjustScrollOffsetsDepth(layout *Layout, w *Window, depth int) {
	if overMaxDepth(depth) {
		return
	}
	id := layout.Shape.idKey()
	if layout.Shape.Scrollable && id != "" {
		if w.scratch.scrollLive != nil {
			w.scratch.scrollLive[id] = scrollLiveOf(layout.Shape)
		}
		sx := w.scrollX()
		sy := w.scrollY()
		maxOffsetX := f32Min(0, layout.Shape.Width-layout.Shape.paddingWidth()-contentWidth(layout))
		// A non-finite offset resets to the start. f32Clamp passes NaN
		// through, and layoutChildStartPos adds the offset to every child
		// position, so one bad write would otherwise stick for good.
		if offsetX, ok := sx.Get(id); ok && f32IsFinite(offsetX) {
			sx.Set(id, f32Clamp(offsetX, maxOffsetX, 0))
		} else {
			sx.Set(id, f32Clamp(0, maxOffsetX, 0))
		}
		maxOffsetY := f32Min(0, layout.Shape.Height-layout.Shape.paddingHeight()-contentHeight(layout))
		if offsetY, ok := sy.Get(id); ok && f32IsFinite(offsetY) {
			sy.Set(id, f32Clamp(offsetY, maxOffsetY, 0))
		} else {
			sy.Set(id, f32Clamp(0, maxOffsetY, 0))
		}
	}
	for i := range layout.Children {
		layoutAdjustScrollOffsetsDepth(&layout.Children[i], w, depth+1)
	}
}
