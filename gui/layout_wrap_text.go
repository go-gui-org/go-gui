package gui

import "slices"

// layoutWrapTextNode wraps one text or RTF shape. It does not go into
// the children. refill is set for the wrap after a rotation re-deal.
func layoutWrapTextNode(layout *Layout, w *Window, refill bool) {
	shape := layout.Shape
	tc := shape.TC
	if tc == nil {
		return
	}
	switch shape.shapeType {
	case shapeRTF:
		if tc.TextMode != TextModeWrap &&
			tc.TextMode != TextModeWrapKeepSpaces {
			return
		}
		// Non-finite width is rejected with the non-positive case:
		// normFloat32Bits folds NaN to 0, which is the very key the
		// non-wrap path in view_rtf.go uses, so a NaN width would
		// collide across the two paths in the shared layout cache.
		if !f32IsFinite(shape.Width) || shape.Width <= 0 {
			return
		}
		layoutWrapRTF(shape, tc, w)
	case shapeText:
		if tc.ellipsis {
			ellipsizeText(shape, tc, w)
		}
		style := textStyleOrDefault(shape)
		if !plainTextNeedsGlyphLayout(shape, tc, style) {
			return
		}
		if layoutPlainText(
			shape, tc, style, wrapParentHAlign(layout), w,
		) {
			// The box gave width back, so the parent's contentW cache
			// — taken in the fill pass, before the glyph layout existed
			// — is now too wide. Every reader of that cache is a scroll
			// one (the clamp in layoutAdjustScrollOffsets, the
			// scrollbar thumb), so only a viewport needs the refresh;
			// recomputing for every wrapped child of a plain column
			// would be quadratic in the child count for a number
			// nothing reads. Only the immediate parent changes: every
			// ancestor above it reads the parent's Width, which the
			// shrink leaves alone.
			if p := layout.Parent; p != nil && p.Shape != nil &&
				(p.Shape.Scrollable || p.Shape.Clip) {
				p.Shape.contentW = computeContentWidth(p)
			}
		}
		if shape.inkOverflowW > 0 {
			propagateInkOverflow(layout)
		}
		// A single-line text keeps a one-line box whatever its chunks
		// measure (layoutPlainText), so it has nothing to anchor.
		if tc.block != nil && plainTextStyleNeedsGlyphLayout(tc, style) &&
			tc.block.hasEstimates() {
			// The first wrap may have queued this text already. A re-wrap
			// after a rotation (#1641) must not queue it a second time.
			if !refill || !textAnchorQueued(layout, w) {
				queueTextAnchor(layout, w)
			}
		}
	}
}

// textAnchorQueued reports whether layout is already in the anchor queue.
// Only the re-wrap after a rotation asks: it is rare, and a scan on every
// wrap would be quadratic in the number of texts.
func textAnchorQueued(layout *Layout, w *Window) bool {
	return slices.Contains(w.scratch.textAnchors, layout)
}
