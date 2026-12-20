package gui

// layoutRotationSwap sizes each turned node (QuarterTurns 1 or 3) as a
// frame of its own, then swaps its width and height, so the passes that
// size the frame above see the size the node keeps (#1643).
//
// A turned node's children live in its un-turned frame
// (layoutRotatedDims), and the node is Fit on both axes, so nothing in the
// frame above can change that frame. The walk goes bottom-up and runs the
// sizing passes (layoutFrameSizes) on the subtree of each turned node, so a
// turned node inside another turned node is a frame done before the one
// around it. A turned node then has its size, min and max swapped and is
// marked rigid: every sizing pass in the frame above takes it as a leaf of
// that size. It takes no Fill space, no Fit track shrinks it, and no
// Wrap, Overflow or text wrap runs in it a second time.
//
// A layoutSizer subtree is left out. It has no sizes until sizeChildren
// gives them, and layoutSizes runs on each of its panes then.
//
// w may be nil (tests). Then the frame is only swapped: the sizes in it
// are the ones the test built.
func layoutRotationSwap(layout *Layout, w *Window) {
	layoutRotationSwapDepth(layout, w, 0)
}

func layoutRotationSwapDepth(layout *Layout, w *Window, depth int) {
	if overMaxDepth(depth) {
		return
	}
	if axisNoneMeasuresChildren(layout.Shape) {
		for i := range layout.Children {
			layoutRotationSwapDepth(&layout.Children[i], w, depth+1)
		}
	}
	s := layout.Shape
	// A rigid node is done already: the same tree went through this pass
	// before, and a second swap would turn it back.
	if !s.quarterTurned() || s.rigid {
		return
	}
	if w != nil {
		layoutFrameSizes(layout, w)
	}
	s.Width, s.Height = s.Height, s.Width
	s.MinWidth, s.MinHeight = s.MinHeight, s.MinWidth
	s.MaxWidth, s.MaxHeight = s.MaxHeight, s.MaxWidth
	s.rigid = true
}

// quarterTurned reports whether the shape is turned by 90° or 270°,
// so its width and height swap after the sizing passes.
func (s *Shape) quarterTurned() bool {
	return s != nil && (s.QuarterTurns == 1 || s.QuarterTurns == 3)
}

// reaccumulateAncestors re-computes Fit dimensions for the node and its
// ancestors after a child changed size. It stops when no size changes. It
// also stops at a turned node, the root of its frame: the ancestors above
// it live in another frame and are not sized yet when a frame is sized
// (#1643).
//
// Every node it visits has a direct child whose size just changed, so
// each one also gets its contentW/contentH caches refreshed. The fill
// passes cached those before the change, and the position pass reads them
// after this one (applyContainerAlignment, the scroll clamp, scrollbar
// thumbs). The refresh runs before the stop check on purpose: a Fixed or
// Fill parent keeps its size but not its content extent, and a scrolling
// parent is exactly that case.
func reaccumulateAncestors(layout *Layout) {
	for layout != nil {
		// Children are final here; refresh before Width/Height move so
		// the recompute below and the caches read the same child sizes.
		layout.Shape.contentW = computeContentWidth(layout)
		layout.Shape.contentH = computeContentHeight(layout)
		changed := false
		if reaccumulateFits(layout, distributeHorizontal) {
			old := layout.Shape.Width
			layout.Shape.Width = recomputeFitWidth(layout)
			if layout.Shape.Width != old {
				changed = true
			}
		}
		if reaccumulateFits(layout, distributeVertical) {
			old := layout.Shape.Height
			layout.Shape.Height = recomputeFitHeight(layout)
			if layout.Shape.Height != old {
				changed = true
			}
		}
		if !changed || layout.Shape.quarterTurned() {
			break
		}
		layout = layout.Parent
	}
}

// reaccumulateFits reports whether layout takes its size on axis from its
// children, so a child that changed size changes it. That is a Fit axis,
// and the Fill axis of a Canvas inside a Canvas, which the Canvas above
// gives no space (axisNoneFitsContent, #1216).
func reaccumulateFits(layout *Layout, axis distributeAxis) bool {
	if getSizing(layout.Shape, axis) == SizingFit {
		return true
	}
	return layout.Shape.Axis == axisNone && axisNoneFitsContent(layout, axis)
}

// recomputeFitWidth mirrors layoutWidths accumulation for a
// single Fit node from its direct children.
func recomputeFitWidth(layout *Layout) float32 {
	padding := layout.Shape.paddingWidth()
	var w float32
	switch layout.Shape.Axis {
	case axisLeftToRight:
		sp := layout.spacing()
		for i := range layout.Children {
			if skipLayoutChild(layout.Children[i].Shape) {
				continue
			}
			w += fitMeasureW(layout.Children[i].Shape)
		}
		w += padding + sp
	case axisTopToBottom, axisStack:
		// A Stack fits width as a column does: the widest child
		// (layoutWidthsDepth).
		for i := range layout.Children {
			if skipLayoutChild(layout.Children[i].Shape) {
				continue
			}
			w = f32Max(w, fitMeasureW(layout.Children[i].Shape)+padding)
		}
	case axisGrid:
		w = gridFitSize(layout, distributeHorizontal)
	default:
		// axisNone places each child at its own X, so the fit encloses
		// X + extent, the same rule as fitAxisNoneWidth (issue #584). X
		// is still parent-relative: this pass runs before layoutPositions.
		if extent, _, found := axisNoneExtentW(layout); found {
			w = extent + padding
		} else {
			// Nothing in flow to enclose: keep the current width, as
			// fitAxisNoneWidth does, rather than collapsing to 0.
			w = layout.Shape.Width
		}
	}
	// Max wins over a larger Min, the rule every sizing site shares.
	return clampSize(w, layout.Shape.MinWidth, layout.Shape.MaxWidth)
}

// recomputeFitHeight mirrors layoutHeights accumulation for a
// single Fit node from its direct children.
func recomputeFitHeight(layout *Layout) float32 {
	padding := layout.Shape.paddingHeight()
	var h float32
	switch layout.Shape.Axis {
	case axisTopToBottom:
		sp := layout.spacing()
		for i := range layout.Children {
			if skipLayoutChild(layout.Children[i].Shape) {
				continue
			}
			h += layout.Children[i].Shape.Height
		}
		h += padding + sp
	case axisLeftToRight, axisStack:
		// A Stack fits height as a row does: the tallest child
		// (layoutHeightsDepth).
		for i := range layout.Children {
			if skipLayoutChild(layout.Children[i].Shape) {
				continue
			}
			h = f32Max(h, layout.Children[i].Shape.Height+padding)
		}
	case axisGrid:
		h = gridFitSize(layout, distributeVertical)
	default:
		// See recomputeFitWidth: enclose Y + height, as
		// fitAxisNoneHeight does.
		if extent, _, found := axisNoneExtentH(layout); found {
			h = extent + padding
		} else {
			// See recomputeFitWidth: keep the current height.
			h = layout.Shape.Height
		}
	}
	return clampSize(h, layout.Shape.MinHeight, layout.Shape.MaxHeight)
}
