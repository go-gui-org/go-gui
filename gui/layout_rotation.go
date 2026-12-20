package gui

// layoutRotationSwap swaps dimensions of layouts with
// QuarterTurns 1 or 3 (90° or 270°). Processes bottom-up so
// nested rotations compose correctly.
//
// The swap runs after both fill passes, so a Fill sibling or a Fill
// descendant of a turned node still holds a size dealt from the
// un-rotated tree (#1641). Each swap records the node whose children
// need a new deal. The deal runs once every swap in the same frame is
// done, so no sibling is dealt while a later sibling still has its
// un-turned size.
//
// A frame is the tree root, or the subtree below one rotated node: a
// rotated node's children live in its un-rotated frame
// (layoutRotatedDims). A re-deal never crosses a rotated node. The
// re-deal of a frame runs when the walk leaves that frame: before the
// rotated node swaps (its frame is still un-rotated), or at the top
// level.
//
// w may be nil (tests). Then the pass has no scratch pools and does not
// wrap text again.
func layoutRotationSwap(layout *Layout, w *Window) {
	rw := rotationWalk{w: w}
	if w != nil {
		rw.roots = w.scratch.refillRoots.take(0)
	}
	layoutRotationSwapDepth(layout, &rw, 0)
	rw.refill(0)
	if w != nil {
		w.scratch.refillRoots.put(rw.roots)
	}
}

// rotationWalk carries the state of one layoutRotationSwap call.
type rotationWalk struct {
	w *Window
	// roots holds the nodes whose children need a new deal. A node
	// appends to it while the walk is inside its frame, and the frame's
	// re-deal truncates it again, so it holds one frame at a time per
	// nesting level.
	roots []*Layout
}

func layoutRotationSwapDepth(layout *Layout, rw *rotationWalk, depth int) {
	if overMaxDepth(depth) {
		return
	}
	start := len(rw.roots)
	for i := range layout.Children {
		layoutRotationSwapDepth(&layout.Children[i], rw, depth+1)
	}
	if !layout.Shape.quarterTurned() {
		return
	}
	// The children are final in this node's un-rotated frame, and the
	// node is not swapped yet: the frame is still the one they were
	// sized in.
	rw.refill(start)
	layout.Shape.Width, layout.Shape.Height =
		layout.Shape.Height, layout.Shape.Width
	layout.Shape.MinWidth, layout.Shape.MinHeight =
		layout.Shape.MinHeight, layout.Shape.MinWidth
	layout.Shape.MaxWidth, layout.Shape.MaxHeight =
		layout.Shape.MaxHeight, layout.Shape.MaxWidth
	// Fit ancestors take the new size now. Their children are dealt
	// again after every swap of this frame is done.
	if root := reaccumulateFrom(layout.Parent, nil, true); root != nil {
		rw.roots = append(rw.roots, root)
	}
}

// Values of Shape.refillState while a batch of roots is sorted.
const (
	refillRootPending uint8 = 1 + iota // a root of the batch, not dealt yet
	refillRootDone                     // a root of the batch, dealt
)

// refill deals the Fill sizes again below each root recorded since
// start, then drops them from the list. A root that repeats, or that
// sits below another root of the batch, is dealt once: the outer deal
// covers it.
//
// Roots are marked on their shapes, so the sort is one walk up the
// ancestors of each root, not a scan of every other root (N roots would
// cost N² checks).
func (rw *rotationWalk) refill(start int) {
	roots := rw.roots[start:]
	for _, r := range roots {
		r.Shape.refillState = refillRootPending
	}
	for _, r := range roots {
		if r.Shape.refillState == refillRootDone || refillCovered(r) {
			continue
		}
		refillSubtree(r, rw.w)
		r.Shape.refillState = refillRootDone
	}
	for _, r := range roots {
		r.Shape.refillState = 0
	}
	clear(roots)
	rw.roots = rw.roots[:start]
}

// refillCovered reports whether an ancestor of r in the same frame is a
// root of the batch.
func refillCovered(r *Layout) bool {
	for a := r.Parent; a != nil; a = a.Parent {
		if a.Shape.refillState != 0 {
			return true
		}
		// A rotated node is the root of a frame of its own.
		if a.Shape.quarterTurned() {
			break
		}
	}
	return false
}

// quarterTurned reports whether the shape is turned by 90° or 270°,
// so its width and height swap after the sizing passes.
func (s *Shape) quarterTurned() bool {
	return s != nil && (s.QuarterTurns == 1 || s.QuarterTurns == 3)
}

// refillSubtree deals the Fill sizes again below root, after a swap
// changed sizes that the first deal read.
//
// The fill passes are incremental: distributeSpace moves each Fill child
// by what is left over, and layoutFillCrossAxis sets a Fill child to the
// content box. Running them on a tree that already holds sizes corrects
// the sizes and does not double them. layoutWidths and layoutHeights are
// not like that (they add to a size that is set), so they do not run
// again. The Fit sizes came from recomputeFit* in the swap walk.
//
// A rotated node below root is frozen (fillBuffers.refill): it keeps the
// size the swap gave it, and the pass does not go into its frame.
//
// The order is the one layoutSizes uses: widths, then the text wrap
// (new widths mean new line breaks), then heights. A grid measures its
// cells again inside the fill passes (gridFillAxis calls gridIntrinsic),
// so its tracks follow the swapped cell sizes.
//
// Limits:
//   - layoutWrapContainers and layoutOverflow do not run again. Overflow
//     hides children for good (shapeNone, Width 0), so a second run cannot
//     show them, and a Wrap row cannot be built twice. Such a row below
//     root keeps the result of the first deal. A follow-up covers it.
//   - A Fit node, or a Fit grid track, counts the size a Fill child holds.
//     After a swap that makes the node smaller, a stale Fill child keeps
//     it as large as before: the fit size it had at the start is not kept.
//
// One round is enough for the Fit sizes. If the text wrap changes root's
// own Fit size, the ancestors above root take it, but the Fill children
// of those ancestors are not dealt a second time. That needs a text
// whose height depends on a width that depends on that text, which the
// first pass has the same limit on.
func refillSubtree(root *Layout, w *Window) {
	var local fillBuffers
	fb := &local
	if w != nil {
		p := &w.scratch
		// A new generation, so the sibling sums cached on the parents by
		// the first deal (Shape.siblingSumGen) are read as stale.
		p.beginFillPass()
		fb = &p.fillBufs
		fb.fillGen = p.fillGen
		fb.candidates = p.fillCandidates.take(0)
	}
	// The swap walk left root's own Fit size current. The text wrap below
	// can change it again, and then the ancestors need it too.
	rootW, rootH := root.Shape.Width, root.Shape.Height
	fb.refill = true
	layoutFillWidthsImplDepth(root, fb, 0)
	if w != nil {
		refillWrapText(root, root, w, 0)
	}
	layoutFillHeightsImplDepth(root, fb, 0)
	fb.refill = false
	if w != nil {
		w.scratch.fillCandidates.put(fb.candidates)
	}
	// Text height or a Fill size may have moved root's own Fit size.
	reaccumulateFrom(root, nil, true)
	// A rotated root is a frame of its own: its swap walks up from its
	// parent later.
	if (root.Shape.Width != rootW || root.Shape.Height != rootH) &&
		!root.Shape.quarterTurned() {
		reaccumulateFrom(root.Parent, nil, true)
	}
}

// refillWrapText wraps the text below layout again at the widths the
// re-deal gave it. A text whose height changed gives its Fit ancestors
// up to root their new height. A rotated node other than root is a frame
// of its own and is left out.
func refillWrapText(layout, root *Layout, w *Window, depth int) {
	if overMaxDepth(depth) {
		return
	}
	if layout != root && layout.Shape.quarterTurned() {
		return
	}
	if axisNoneMeasuresChildren(layout.Shape) {
		for i := range layout.Children {
			refillWrapText(&layout.Children[i], root, w, depth+1)
		}
	}
	if layout.Shape.TC == nil {
		return
	}
	// A plain text whose block was shaped at the width it has now needs no
	// new wrap. One whose width the re-deal changed is shaped again, so it
	// is shaped twice in a frame with a rotation: the first wrap could not
	// know the final width.
	if sh := layout.Shape; sh.shapeType == shapeText && sh.TC.block != nil &&
		sh.TC.block.widthArg == plainTextLayoutWidthArg(sh, sh.TC, textStyleOrDefault(sh)) {
		return
	}
	before := layout.Shape.Height
	layoutWrapTextNode(layout, w, true)
	// layoutHeights clamps after the first wrap. A Fixed-height text keeps
	// its one line here too.
	clampMinMax(layout.Shape, distributeVertical)
	if layout.Shape.Height != before && layout != root {
		reaccumulateFrom(layout.Parent, root, true)
	}
}

// reaccumulateAncestors re-computes Fit dimensions for
// ancestors after a rotation swap. Stops when a Fixed/Fill
// ancestor is reached or no change occurs.
//
// Every node it visits has a direct child whose size just changed, so
// each one also gets its contentW/contentH caches refreshed. The fill
// passes cached those from the un-swapped tree, and the position pass
// reads them after this one (applyContainerAlignment, the scroll clamp,
// scrollbar thumbs). The refresh runs before the stop check on purpose:
// a Fixed or Fill parent keeps its size but not its content extent, and
// a scrolling parent is exactly that case. The rotated node's own caches
// need no refresh: its children did not change, and layoutRotatedDims
// measures them in the un-rotated frame.
func reaccumulateAncestors(layout *Layout) {
	reaccumulateFrom(layout, nil, false)
}

// reaccumulateFrom is reaccumulateAncestors with two extra stops, and it
// returns the node where the walk stopped, or nil when it started at nil.
// That node is the highest one whose children are dealt by a size that
// may have changed: the first ancestor whose size did not change, or the
// last one visited.
//
// stop is the last node to visit, or nil. stopAtRotated ends the walk at
// a rotated ancestor: its own swap walks up from its parent later, and
// the ancestors above it live in another frame.
func reaccumulateFrom(layout, stop *Layout, stopAtRotated bool) *Layout {
	var last *Layout
	for layout != nil {
		last = layout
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
		if !changed || layout == stop ||
			(stopAtRotated && layout.Shape.quarterTurned()) {
			break
		}
		layout = layout.Parent
	}
	return last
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
