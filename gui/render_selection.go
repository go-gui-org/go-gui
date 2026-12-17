package gui

// Selection highlight rendering: the overhang a selection paints
// beyond its line box, and the seam rule that keeps abutting line
// boxes from painting their shared boundary twice. Split from
// render_text.go to keep both files under the 800-line gate.

import "github.com/go-gui-org/go-glyph"

// selectionPadTopRatio and selectionPadBottomRatio are the shares of
// its own height a selection highlight pads beyond the line box,
// above and below. The top share is the larger one because the box's
// own clearance is uneven: the ink of ascender letters reaches nearly
// to the box top, while the descender ink stops short of the box
// bottom, so an even split reads as hugging the letters above. A
// browser paints selection over the line's half-leading; the line box
// the shaper hands the renderer is the tightened typo metrics
// (go-glyph's linespacing, issue #195 there), so the paint adds the
// missing clearance back, scaling with the font. The caret keeps the
// exact line box — a browser's caret hugs the text too
// (renderInputCursor), and the spell-check and IME underlines anchor
// on the unpadded rects (selectionRectsVisible).
const (
	selectionPadTopRatio    = float32(0.06)
	selectionPadBottomRatio = float32(0.03)
)

// selectionOverhang returns the vertical padding a selection rect of
// height h paints beyond its line box. Both arms of the painter share
// it, so the shaped path and the test-only fallback cannot drift.
func selectionOverhang(h float32) (top, bot float32) {
	return h * selectionPadTopRatio, h * selectionPadBottomRatio
}

// selSpan is one already-painted horizontal range of a selection: a
// later rect whose top pad reaches into it hands off at bottom rather
// than double-paint the share.
type selSpan struct {
	x0, x1, bottom float32
}

// emitSelectionRects paints the selection's highlight rects, each
// padded beyond its line box (selectionOverhang), with the full
// overhang kept on the selection's outer edges. Adjacent line boxes
// abut — the line advance equals the box height — so two padded rects
// would double-paint their shared seam, a darker band at the
// selection color's alpha. The hand-off is per horizontal span, not
// per rect: pieces of one line share Y and box height and form a
// group with one padded bottom, and a rect of the next line clamps
// only the spans that group actually covers. A selection that starts
// mid-line leaves the next line's uncovered span the topmost painted
// thing there, and that span keeps its full top overhang (the #1591
// review rounds).
func emitSelectionRects(rects []glyph.Rect, baseX, baseY float32,
	selColor Color, w *Window) {
	// Two scratch groups, swapped at each new line. A group holds a
	// handful of spans; growth past the buffer is rare and the swap
	// keeps the common path allocation-free.
	var bufA, bufB [4]selSpan
	prevGroup := bufA[:0]
	group := bufB[:0]
	lastY := float32(0)
	haveLastY := false
	for _, r := range rects {
		if haveLastY && r.Y != lastY {
			// The group just painted becomes the coverage the next
			// line clamps against, in X order for the walk below.
			for i := 1; i < len(group); i++ {
				for j := i; j > 0 && group[j].x0 < group[j-1].x0; j-- {
					group[j], group[j-1] = group[j-1], group[j]
				}
			}
			prevGroup, group = group, prevGroup[:0]
		}
		lastY, haveLastY = r.Y, true
		padTop, padBot := selectionOverhang(r.Height)
		y0 := r.Y - padTop
		y1 := r.Y + r.Height + padBot
		end := r.X + r.Width
		cur := r.X
		for _, s := range prevGroup {
			if s.x1 <= cur || s.x0 >= end || s.bottom <= y0 {
				continue
			}
			if s.x0 > cur {
				// The uncovered run before this span is the topmost
				// painted thing there: full pads.
				emitRenderer(RenderCmd{
					Kind:  RenderRect,
					X:     baseX + cur,
					Y:     baseY + y0,
					W:     s.x0 - cur,
					H:     y1 - y0,
					Color: selColor,
					Fill:  true,
				}, w)
				cur = s.x0
			}
			// The covered span hands off at the seam: no second
			// coat over the group's padded bottom.
			clamped := max(y0, s.bottom)
			spanEnd := min(s.x1, end)
			emitRenderer(RenderCmd{
				Kind:  RenderRect,
				X:     baseX + cur,
				Y:     baseY + clamped,
				W:     spanEnd - cur,
				H:     y1 - clamped,
				Color: selColor,
				Fill:  true,
			}, w)
			cur = spanEnd
			if cur >= end {
				break
			}
		}
		if cur < end {
			emitRenderer(RenderCmd{
				Kind:  RenderRect,
				X:     baseX + cur,
				Y:     baseY + y0,
				W:     end - cur,
				H:     y1 - y0,
				Color: selColor,
				Fill:  true,
			}, w)
		}
		group = append(group, selSpan{x0: r.X, x1: end, bottom: y1})
	}
}
