package gui

// Layout is a node in the UI tree. Each frame, the active [View] function
// returns a [View] whose GenerateLayout produces its Layout tree; the
// layout engine then sizes and positions nodes ([layoutArrange]), and the
// renderer walks the tree to produce a flat []RenderCmd ([renderLayout]).
//
// Parents are pointers; children are values. This avoids reference cycles
// while allowing upward traversal during event dispatch and layout queries.
// The [Shape] pointer holds all visual/render state (position, size, color,
// events). Layout provides the tree structure (parent, children) plus
// animation offsets (opacity, translation) that the renderer blends with
// Shape values.
//
// Users construct Layouts indirectly via widget factory functions
// ([Button], [Text], [Column], etc.), which return [View] interfaces.
// Widget factories build the Layout tree for their subtree at
// generation time.
type Layout struct {
	// Shape holds the visual state for this node: position, size, color,
	// event handlers, text, and effects. Set by widget factories;
	// mutated by the layout engine (X, Y, Width, Height) and renderer.
	Shape *Shape

	// Parent is the containing Layout, or nil for the root. Set by
	// GenerateViewLayout during tree construction.
	Parent *Layout

	// Children holds the child Layouts in display order. The layout
	// engine iterates children to measure content and arrange positions.
	Children []Layout
}

// Depth policy for the layout and render walks, stated once here and
// referred to from each guarded walk.
//
// The event and focus walks have capped their recursion since
// maxEventDepth was added (event_handlers.go): the breadth guard cannot
// see a chain of single-child layouts, which recurses until the stack
// gives out. The layout and render passes walk the same tree and were
// left uncapped, so a tree deep enough to matter was refused input while
// still being measured, positioned and drawn.
//
// Each walk below therefore takes the same budget. Past it the walk stops
// descending rather than panicking: a node beyond the cap is left at its
// zero state — unsized, unpositioned, unpainted — which degrades the
// frame instead of the process. The cap is deliberately maxEventDepth
// rather than a second constant, so the depth at which input stops and
// the depth at which layout stops cannot drift apart.
//
// This is consistency with an existing decision, not a fix for a live
// crash: the layout tree comes from application code, and real trees nest
// dozens deep at most.

// layoutParents sets the parent pointer of all nodes.
//
// A node past the depth cap keeps a nil Parent, the same state a detached
// subtree already has.
//
// The same walk stamps Shape.inheritedDir: the nearest ancestor's explicit
// TextDir (#1515). It rides this walk because the walk already runs on the
// main tree and on every injected layer, each frame, before any pass that
// reads the direction. A root gets Auto, so a re-walk clears a stale stamp.
func layoutParents(layout *Layout, parent *Layout) {
	layoutParentsDepth(layout, parent, TextDirAuto, 0)
}

func layoutParentsDepth(layout *Layout, parent *Layout, inherited TextDirection, depth int) {
	if overMaxDepth(depth) {
		return
	}
	layout.Parent = parent
	// The direction this node hands down: its own explicit TextDir wins
	// over the one it inherited, the same rule effectiveTextDir applies.
	down := inherited
	if layout.Shape != nil {
		layout.Shape.inheritedDir = inherited
		if layout.Shape.TextDir != TextDirAuto {
			down = layout.Shape.TextDir
		}
	}
	for i := range layout.Children {
		layoutParentsDepth(&layout.Children[i], layout, down, depth+1)
	}
}

// layoutDisables walks the Layout and disables children that
// have a disabled ancestor.
func layoutDisables(layout *Layout, disabled bool) {
	layoutDisablesDepth(layout, disabled, 0)
}

func layoutDisablesDepth(layout *Layout, disabled bool, depth int) {
	if overMaxDepth(depth) {
		return
	}
	isDisabled := disabled || layout.Shape.Disabled
	layout.Shape.Disabled = isDisabled
	// An explicit disabled fill replaces the resting one here, not in
	// the widget, because only this pass knows about a disabled
	// ancestor (#741). The hover and amend passes skip disabled
	// shapes, so nothing paints over it later in the frame.
	if isDisabled && layout.Shape.colorDisabled.IsSet() {
		layout.Shape.Color = layout.Shape.colorDisabled
	}
	for i := range layout.Children {
		layoutDisablesDepth(&layout.Children[i], isDisabled, depth+1)
	}
}

// ancestorDisabled reports whether any ancestor of layout is disabled.
// It reads the flags set in the Cfg, and also the flags layoutDisables
// already stamped on the main tree, so it works for a float at any
// nesting depth. Depth-capped like the other tree walks (see
// maxEventDepth).
func ancestorDisabled(layout *Layout) bool {
	depth := 0
	for p := layout.Parent; p != nil && !overMaxDepth(depth); p = p.Parent {
		if p.Shape != nil && p.Shape.Disabled {
			return true
		}
		depth++
	}
	return false
}

// layoutPlaceholder returns an empty placeholder Layout.
func layoutPlaceholder() Layout {
	return Layout{
		Shape: &Shape{shapeType: shapeNone},
	}
}

// skipLayoutChild reports whether a child should be excluded
// from spacing, content-size, and overflow calculations.
func skipLayoutChild(s *Shape) bool {
	if s == nil {
		return true
	}
	return s.Float || s.shapeType == shapeNone || s.OverDraw || s.outOfFlow
}

// spacing does the fence-post calculation for spacings.
func (layout *Layout) spacing() float32 {
	count := 0
	for i := range layout.Children {
		c := &layout.Children[i]
		if skipLayoutChild(c.Shape) {
			continue
		}
		count++
	}
	return float32(max(0, count-1)) * layout.Shape.Spacing
}

// remainingMainWidth subtracts in-flow child widths and fence-post
// spacing from the content width in a single child scan. It fuses the
// sum loop in layoutFillWidthsImplDepth with the count loop in
// spacing, halving child visits on wide rows.
func (layout *Layout) remainingMainWidth() float32 {
	return layout.remainingMain(true)
}

// remainingMainHeight subtracts in-flow child heights and fence-post
// spacing from the content height in a single child scan. It fuses the
// sum loop in layoutFillHeightsImplDepth with the count loop in
// spacing.
func (layout *Layout) remainingMainHeight() float32 {
	return layout.remainingMain(false)
}

// remainingMain is the shared core behind the width/height helpers:
// one child scan fuses the extent sum with the in-flow count that
// spacing needs for its fence-post term.
func (layout *Layout) remainingMain(horizontal bool) float32 {
	var remaining float32
	if horizontal {
		remaining = layout.Shape.Width - layout.Shape.paddingWidth()
	} else {
		remaining = layout.Shape.Height - layout.Shape.paddingHeight()
	}
	count := 0
	for i := range layout.Children {
		c := &layout.Children[i]
		if skipLayoutChild(c.Shape) {
			continue
		}
		if horizontal {
			remaining -= c.Shape.Width
		} else {
			remaining -= c.Shape.Height
		}
		count++
	}
	return remaining - float32(max(0, count-1))*layout.Shape.Spacing
}

// contentWidth returns total content width. Uses the fill-pass cache
// when available to avoid redundant child-tree summation. A container
// that states its extent (scroll_window.go) answers that instead.
func contentWidth(layout *Layout) float32 {
	if layout == nil || layout.Shape == nil {
		return 0
	}
	if extent, ok := layout.Shape.scrollExtent(); ok {
		return extent
	}
	if layout.Shape.fillGen != 0 {
		return layout.Shape.contentW
	}
	return computeContentWidth(layout)
}

// childExtentW is how far one child reaches on the X axis: its Width,
// or Shape.inkOverflowW where painted ink reaches further. Only text
// that cannot wrap sets that field (see Shape.inkOverflowW), so for
// every other child this is just Width. A non-finite overflow is
// ignored rather than poisoning the sum.
func childExtentW(s *Shape) float32 {
	ink := s.inkOverflowW
	if !f32IsFinite(ink) {
		return s.Width
	}
	return f32Max(s.Width, ink)
}

// computeContentWidth iterates children to calculate total content
// width. Called during the fill pass to populate the cache and as a
// fallback when no cached value exists. Each child's extent comes
// from childExtentW.
func computeContentWidth(layout *Layout) float32 {
	var width float32
	if layout == nil || layout.Shape == nil {
		return 0
	}
	// Both axes measure a child the same way; only the combining
	// operator differs. See childExtentW.

	if layout.Shape.Axis == axisGrid {
		if extent, ok := gridContentExtent(layout, distributeHorizontal); ok {
			return extent
		}
	}

	if layout.Shape.Axis == axisLeftToRight {
		width += layout.spacing()
		for i := range layout.Children {
			c := &layout.Children[i]
			if skipLayoutChild(c.Shape) {
				continue
			}
			width += childExtentW(c.Shape)
		}
	} else {
		// A column takes its widest child. An axisNone container (Canvas)
		// places each child at its own X, so the extent is X + width
		// (issue #584). The fill pass caches this before layoutPositions,
		// while X is still parent-relative.
		placed := layout.Shape.Axis == axisNone
		for i := range layout.Children {
			c := &layout.Children[i]
			if skipLayoutChild(c.Shape) {
				continue
			}
			ext := childExtentW(c.Shape)
			if placed {
				ext += c.Shape.X
				// A NaN or Inf X would poison the scroll range; skip it.
				if !f32IsFinite(ext) {
					continue
				}
			}
			width = f32Max(width, ext)
		}
	}
	return width
}

// contentHeight returns total content height. Uses the fill-pass cache
// when available to avoid redundant child-tree summation.
func contentHeight(layout *Layout) float32 {
	if layout == nil || layout.Shape == nil {
		return 0
	}
	if layout.Shape.fillGen != 0 {
		return layout.Shape.contentH
	}
	return computeContentHeight(layout)
}

// computeContentHeight iterates children to calculate total content
// height. Called during the fill pass to populate the cache and as a
// fallback when no cached value exists.
func computeContentHeight(layout *Layout) float32 {
	var height float32
	if layout == nil || layout.Shape == nil {
		return 0
	}
	if layout.Shape.Axis == axisGrid {
		if extent, ok := gridContentExtent(layout, distributeVertical); ok {
			return extent
		}
	}
	if layout.Shape.Axis == axisTopToBottom {
		height += layout.spacing()
		for i := range layout.Children {
			c := &layout.Children[i]
			if skipLayoutChild(c.Shape) {
				continue
			}
			height += c.Shape.Height
		}
	} else {
		// See computeContentWidth: an axisNone child counts Y + height.
		placed := layout.Shape.Axis == axisNone
		for i := range layout.Children {
			c := &layout.Children[i]
			if skipLayoutChild(c.Shape) {
				continue
			}
			ext := c.Shape.Height
			if placed {
				ext += c.Shape.Y
				if !f32IsFinite(ext) {
					continue
				}
			}
			height = f32Max(height, ext)
		}
	}
	return height
}
