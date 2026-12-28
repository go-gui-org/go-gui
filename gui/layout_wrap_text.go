package gui

// layoutWrapTextNode wraps one text or RTF shape. It does not go into
// the children.
func layoutWrapTextNode(layout *Layout, w *Window) {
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
		// A typewriter reveal counts the full text's bytes at generation
		// (applyTextAnim), and the render fallback slices the displayed
		// string at those offsets (renderText). The frame the reveal runs
		// in therefore keeps the whole string; the frame the reveal
		// completes in cuts normally.
		if tc.ellipsis && (tc.anim == nil || !tc.anim.revealOn) {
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
			queueTextAnchor(layout, w)
		}
	}
}
