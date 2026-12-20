package gui

import "math"

// Track sizing and positioning for the grid layout (layout_grid.go has the
// types and the placement).

// gridChildSize is the size of child s on axis ax that a Fit track asks
// for.
func gridChildSize(s *Shape, ax distributeAxis) float32 {
	if ax == distributeHorizontal {
		return fitMeasureW(s)
	}
	return s.Height
}

// gridSum adds the sizes and the gaps between them.
func gridSum(vals []float32, gap float32) float32 {
	var sum float32
	for _, v := range vals {
		sum += v
	}
	return sum + gap*float32(max(len(vals)-1, 0))
}

// gridSpan is the size of the span [idx, idx+span) of sizes.
func gridSpan(sizes []float32, gap float32, idx, span int) float32 {
	idx = min(max(idx, 0), len(sizes))
	end := min(idx+max(span, 0), len(sizes))
	return gridSum(sizes[idx:end], gap)
}

// gridOffset is the distance from the start of the grid content to track
// idx.
func gridOffset(sizes []float32, gap float32, idx int) float32 {
	idx = min(max(idx, 0), len(sizes))
	var off float32
	for i := 0; i < idx; i++ {
		off += sizes[i] + gap
	}
	return off
}

// gridSpread adds excess to the tracks of [idx, idx+span) in vals: to the
// Fit tracks, or to the Fill tracks when none is Fit. Fixed tracks never
// grow, so a cell over only Fixed tracks overflows them.
func gridSpread(gi *gridInfo, ax distributeAxis, vals []float32, idx, span int, excess float32) {
	for _, kind := range [2]gridTrackKind{gridTrackFit, gridTrackFill} {
		count := 0
		for i := idx; i < idx+span; i++ {
			if gi.track(ax, i).kind == kind {
				count++
			}
		}
		if count == 0 {
			continue
		}
		share := excess / float32(count)
		for i := idx; i < idx+span; i++ {
			if gi.track(ax, i).kind == kind {
				vals[i] += share
			}
		}
		return
	}
}

// gridClamp applies MinSize and MaxSize to the Fit and Fill tracks, and
// keeps each floor between 0 and its base.
func gridClamp(gi *gridInfo, ax distributeAxis) {
	a := &gi.ax[ax]
	for i := range a.base {
		t := gi.track(ax, i)
		if t.kind == gridTrackFixed {
			continue
		}
		b := a.base[i]
		if t.MinSize > 0 {
			b = f32Max(b, t.MinSize)
		}
		if t.MaxSize > 0 {
			b = f32Min(b, t.MaxSize) // a stated max wins over a min
		}
		a.base[i] = b
		a.floor[i] = f32Min(f32Max(a.floor[i], t.MinSize), b)
	}
}

// gridIntrinsic sets base and floor of every track on axis ax from the
// current sizes of the cells.
//
//   - Fixed: its px, for both.
//   - Fit and Fill: base is the largest single-span cell, floor is the
//     largest minimum of those cells. A Fill track thus sizes like Fit
//     when nothing gives it space (a Fill row in a Fit-height grid).
//   - A cell that spans more tracks than its size covers adds the excess
//     to the Fit tracks it spans, else to its Fill tracks.
func gridIntrinsic(layout *Layout, gi *gridInfo, ax distributeAxis) {
	a := &gi.ax[ax]
	gap := gi.gap(layout.Shape, ax)
	if gi.uniform {
		var m, fm float32
		for ci := range layout.Children {
			if !gi.pos[ci].ok {
				continue
			}
			s := layout.Children[ci].Shape
			m = f32Max(m, gridChildSize(s, ax))
			fm = f32Max(fm, getMinSize(s, ax))
		}
		fm = f32Min(fm, m)
		for i := range a.base {
			a.base[i], a.floor[i] = m, fm
		}
		return
	}

	for i := range a.base {
		a.base[i], a.floor[i] = 0, 0
		if t := gi.track(ax, i); t.kind == gridTrackFixed {
			v := f32Max(t.px, 0)
			a.base[i], a.floor[i] = v, v
		}
	}
	for ci := range layout.Children {
		p := gi.pos[ci]
		if !p.ok {
			continue
		}
		idx, span := p.along(ax)
		if span != 1 || gi.track(ax, idx).kind == gridTrackFixed {
			continue
		}
		s := layout.Children[ci].Shape
		a.base[idx] = f32Max(a.base[idx], gridChildSize(s, ax))
		a.floor[idx] = f32Max(a.floor[idx], getMinSize(s, ax))
	}
	gridClamp(gi, ax)

	spans := false
	for ci := range layout.Children {
		p := gi.pos[ci]
		if !p.ok {
			continue
		}
		idx, span := p.along(ax)
		if span <= 1 {
			continue
		}
		spans = true
		s := layout.Children[ci].Shape
		have := gridSpan(a.base, gap, idx, span)
		if need := gridChildSize(s, ax); need > have+f32Tolerance {
			gridSpread(gi, ax, a.base, idx, span, need-have)
		}
		haveMin := gridSpan(a.floor, gap, idx, span)
		if need := getMinSize(s, ax); need > haveMin+f32Tolerance {
			gridSpread(gi, ax, a.floor, idx, span, need-haveMin)
		}
	}
	if spans {
		gridClamp(gi, ax)
	}
}

// gridMeasureAxis is the bottom-up pass for a grid on axis ax. It runs
// after the children are measured. A grid whose size is Fixed and set
// keeps it; any other takes the sum of its tracks, gaps and padding, and
// a floor of the sum of the track floors.
func gridMeasureAxis(layout *Layout, ax distributeAxis) {
	s := layout.Shape
	gi := s.gridState()
	if gi == nil {
		return
	}
	if ax == distributeHorizontal || len(gi.pos) != len(layout.Children) {
		gridPlaceChildren(layout, gi)
	}
	gridIntrinsic(layout, gi, ax)
	if getSizing(s, ax) == SizingFixed && getSize(s, ax) > 0 {
		return
	}
	padding := getPadding(s, ax)
	if !hasLayoutContent(layout) {
		padding = 0 // an empty container collapses, as a Column does
	}
	a := &gi.ax[ax]
	gap := gi.gap(s, ax)
	size := gridSum(a.base, gap) + padding
	minSize := gridSum(a.floor, gap) + padding
	if sizingClips(s, ax) {
		// A clipping container may be cut below its content.
		minSize = padding
	}
	// A stated minimum is border-box, as for Row and Column (#385).
	minSize = f32Max(minSize, getMinSize(s, ax))
	maxSize := getMaxSize(s, ax)
	minSize = effectiveMinSize(minSize, maxSize)
	size = clampSize(size, minSize, maxSize)
	setSize(s, ax, size)
	if ax == distributeHorizontal {
		s.MinWidth = minSize
	} else {
		s.MinHeight = minSize
	}
	scrollFillResetMin(s, ax)
}

// gridCanMove reports whether track i can still change in the given
// direction: below its MaxSize to grow, above its floor to shrink.
func gridCanMove(gi *gridInfo, ax distributeAxis, i int, grow bool) bool {
	a := &gi.ax[ax]
	if grow {
		limit := gi.track(ax, i).MaxSize
		return limit <= 0 || a.size[i] < limit-f32Tolerance
	}
	return a.size[i] > a.floor[i]+f32Tolerance
}

// gridWaterFill moves amount between the tracks of one kind the way
// distributeSpace does for Fill children: growing raises the smallest
// first, shrinking lowers the largest first, each stopping at its cap or
// floor. It returns what it could not place.
func gridWaterFill(gi *gridInfo, ax distributeAxis, kind gridTrackKind, grow bool, amount float32) float32 {
	a := &gi.ax[ax]
	n := len(a.size)
	for iter := 0; iter < 2*n+2 && amount > f32Tolerance; iter++ {
		var level float32
		found := false
		for i := range n {
			if gi.track(ax, i).kind != kind || !gridCanMove(gi, ax, i, grow) {
				continue
			}
			v := a.size[i]
			if !found || (grow && v < level) || (!grow && v > level) {
				level, found = v, true
			}
		}
		if !found {
			break
		}
		count := 0
		limit := float32(math.MaxFloat32)
		for i := range n {
			if gi.track(ax, i).kind != kind || !gridCanMove(gi, ax, i, grow) {
				continue
			}
			v := a.size[i]
			switch d := v - level; {
			case f32Abs(d) <= f32Tolerance:
				count++
				if grow {
					if mx := gi.track(ax, i).MaxSize; mx > 0 {
						limit = f32Min(limit, mx-v)
					}
				} else {
					limit = f32Min(limit, v-a.floor[i])
				}
			case grow && d > 0:
				limit = f32Min(limit, d)
			case !grow && d < 0:
				limit = f32Min(limit, -d)
			}
		}
		step := f32Min(amount/float32(count), limit)
		if step <= 0 {
			break
		}
		for i := range n {
			if gi.track(ax, i).kind != kind || !gridCanMove(gi, ax, i, grow) ||
				f32Abs(a.size[i]-level) > f32Tolerance {
				continue
			}
			if grow {
				a.size[i] += step
			} else {
				a.size[i] -= step
			}
		}
		amount -= step * float32(count)
	}
	return amount
}

// gridFillAxis is the top-down pass for a grid on axis ax. The grid has
// its final size here. It deals the free space to the Fill tracks (or
// takes the shortfall from them, then from the Fit tracks, down to their
// floors), then gives each cell its size: a Fill cell takes its whole
// span, a Fit cell wider than its span shrinks to it but not below its
// own minimum, and a Fixed cell keeps its size. refill is the re-deal after a
// rotation swap: a rotated cell is left as it is.
func gridFillAxis(layout *Layout, ax distributeAxis, refill bool) {
	s := layout.Shape
	gi := s.gridState()
	if gi == nil {
		return
	}
	if len(gi.pos) != len(layout.Children) {
		gridPlaceChildren(layout, gi)
	}
	gridIntrinsic(layout, gi, ax)
	a := &gi.ax[ax]
	n := len(a.size)
	if n == 0 {
		return
	}
	copy(a.size, a.base)
	gap := gi.gap(s, ax)

	padding := getPadding(s, ax)
	if !hasLayoutContent(layout) {
		padding = 0
	}
	rem := getSize(s, ax) - padding - gridSum(a.size, gap)
	if !f32IsFinite(rem) {
		rem = 0
	}
	switch {
	case gi.uniform:
		// Every track takes the same share, never below the largest floor.
		v := f32Max(a.base[0]+rem/float32(n), a.floor[0])
		for i := range a.size {
			a.size[i] = v
		}
	case rem > f32Tolerance:
		gridWaterFill(gi, ax, gridTrackFill, true, rem)
	case rem < -f32Tolerance:
		left := gridWaterFill(gi, ax, gridTrackFill, false, -rem)
		if left > f32Tolerance {
			gridWaterFill(gi, ax, gridTrackFit, false, left)
		}
	}

	for ci := range layout.Children {
		p := gi.pos[ci]
		if !p.ok {
			continue
		}
		idx, span := p.along(ax)
		cell := layout.Children[ci].Shape
		// On a re-deal a rotated cell keeps the size its swap gave it: its
		// children were sized in the un-rotated frame (#1641).
		if refill && cell.quarterTurned() {
			continue
		}
		sz := gridSpan(a.size, gap, idx, span)
		switch getSizing(cell, ax) {
		case SizingFill:
			setSize(cell, ax, clampSize(sz, getMinSize(cell, ax), getMaxSize(cell, ax)))
		case SizingFit:
			if getSize(cell, ax) > sz+f32Tolerance {
				setSize(cell, ax, f32Max(sz, getMinSize(cell, ax)))
			}
		}
	}
}

// gridContentExtent is the content size of a grid on axis ax once its
// tracks are sized. ok is false before that.
func gridContentExtent(layout *Layout, ax distributeAxis) (float32, bool) {
	gi := layout.Shape.gridState()
	if gi == nil {
		return 0, false
	}
	a := &gi.ax[ax]
	n := gi.nCols
	if ax == distributeVertical {
		n = gi.nRows
	}
	if n == 0 || len(a.size) != n || len(gi.pos) != len(layout.Children) {
		return 0, false
	}
	gap := gi.gap(layout.Shape, ax)
	extent := gridSum(a.size, gap)
	// A child larger than its tracks (a Fixed cell never shrinks) sticks out
	// past the last track. Scroll ranges must count it, as a Row does.
	for i := range layout.Children {
		c := &layout.Children[i]
		if skipLayoutChild(c.Shape) || !gi.pos[i].ok {
			continue
		}
		idx, _ := gi.pos[i].along(ax)
		end := gridOffset(a.size, gap, idx) + getSize(c.Shape, ax)
		if f32IsFinite(end) {
			extent = f32Max(extent, end)
		}
	}
	return extent, true
}

// gridFitSize is the Fit size of a grid on axis ax from its cells' current
// sizes. recomputeFitWidth and recomputeFitHeight use it after a rotation
// changed a cell.
func gridFitSize(layout *Layout, ax distributeAxis) float32 {
	s := layout.Shape
	gi := s.gridState()
	if gi == nil {
		return getSize(s, ax)
	}
	if len(gi.pos) != len(layout.Children) {
		gridPlaceChildren(layout, gi)
	}
	gridIntrinsic(layout, gi, ax)
	padding := getPadding(s, ax)
	if !hasLayoutContent(layout) {
		padding = 0
	}
	return gridSum(gi.ax[ax].base, gi.gap(s, ax)) + padding
}

// layoutGridPositions places the children of a grid. Each cell is a box
// of its tracks; a child smaller than its box is aligned in it by the
// grid's HAlign and VAlign. An RTL grid mirrors the columns: column 0 is
// at the right edge.
func layoutGridPositions(layout *Layout, w *Window, depth int, isRTL bool) {
	s := layout.Shape
	gi := s.gridState()

	// An RTL grid starts at the right edge, as an RTL row does.
	startAxis := axisTopToBottom
	if isRTL {
		startAxis = axisLeftToRight
	}
	x, y := layoutChildStartPos(layout, isRTL, startAxis, w)
	layoutRotatedDims(layout, isRTL, &x, &y)
	hAlign := resolveHAlign(s.HAlign, isRTL)

	sized := gi != nil && len(gi.pos) == len(layout.Children) &&
		len(gi.ax[0].size) == gi.nCols && len(gi.ax[1].size) == gi.nRows
	for i := range layout.Children {
		child := &layout.Children[i]
		if !sized || !gi.pos[i].ok {
			// Out of flow, or no cell: stay at the content origin.
			if isRTL {
				layoutPositionsDepth(child, x-child.Shape.Width, y, w, depth+1)
			} else {
				layoutPositionsDepth(child, x, y, w, depth+1)
			}
			continue
		}
		p := gi.pos[i]
		cols, rows := &gi.ax[distributeHorizontal], &gi.ax[distributeVertical]
		colGap, rowGap := gi.gap(s, distributeHorizontal), gi.gap(s, distributeVertical)
		boxW := gridSpan(cols.size, colGap, int(p.col), int(p.colSpan))
		boxH := gridSpan(rows.size, rowGap, int(p.row), int(p.rowSpan))
		colOff := gridOffset(cols.size, colGap, int(p.col))
		bx := x + colOff
		if isRTL {
			bx = x - colOff - boxW
		}
		by := y + gridOffset(rows.size, rowGap, int(p.row))

		var xa, ya float32
		rem := boxW - child.Shape.Width
		switch {
		case rem > 0 && hAlign == HAlignCenter:
			xa = rem / 2
		case rem > 0 && hAlign == HAlignRight:
			xa = rem
		case rem < 0 && isRTL:
			// An oversized child stays pinned at the start edge, as in a
			// Row (applyContainerAlignment). In an RTL grid that is the
			// right edge of the cell, so the overflow goes left, where
			// mirrored scrolling can reach it. In LTR xa stays 0.
			xa = rem
		}
		if remH := boxH - child.Shape.Height; remH > 0 {
			switch s.VAlign {
			case VAlignTop:
			case VAlignMiddle:
				ya = remH / 2
			default:
				ya = remH
			}
		}
		layoutPositionsDepth(child, bx+xa, by+ya, w, depth+1)
	}
}
