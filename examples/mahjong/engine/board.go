package engine

import "slices"

// Board holds the neighbour relations of a layout. They depend only on
// geometry, so they are computed once per layout. Free checks then walk
// short index lists and allocate nothing.
type Board struct {
	Layout *Layout

	// above[i] lists tiles on higher layers whose footprint overlaps
	// tile i. While any of them is on the board, tile i is covered.
	above [][]int
	// left[i] / right[i] list tiles on the same layer that touch tile i
	// on that side: their X is exactly 2 half units (one tile) away and
	// their rows overlap. A side is open when none of them is on the
	// board.
	left  [][]int
	right [][]int
	// drawOrder lists tile indices back to front for rendering.
	drawOrder []int
}

// NewBoard computes the neighbour lists of l.
func NewBoard(l *Layout) *Board {
	n := len(l.Positions)
	b := &Board{
		Layout: l,
		above:  make([][]int, n),
		left:   make([][]int, n),
		right:  make([][]int, n),
	}
	for i, p := range l.Positions {
		for j, q := range l.Positions {
			if i == j || !overlapsRows(p, q) {
				continue
			}
			switch {
			case q.Z > p.Z && overlaps(p, q):
				b.above[i] = append(b.above[i], j)
			case q.Z == p.Z && q.X == p.X-2:
				b.left[i] = append(b.left[i], j)
			case q.Z == p.Z && q.X == p.X+2:
				b.right[i] = append(b.right[i], j)
			}
		}
	}
	b.drawOrder = make([]int, n)
	for i := range b.drawOrder {
		b.drawOrder[i] = i
	}
	// Back to front: lower layers first. Within a layer, tiles are drawn
	// top row first and right column first, so the side and bottom edges
	// that give a tile its depth (drawn to the lower left) overlap the
	// neighbour below and to the left, never the other way.
	slices.SortStableFunc(b.drawOrder, func(i, j int) int {
		p, q := l.Positions[i], l.Positions[j]
		if p.Z != q.Z {
			return p.Z - q.Z
		}
		if p.Y != q.Y {
			return p.Y - q.Y
		}
		return q.X - p.X
	})
	return b
}

// overlapsRows reports whether the rows of a and b share a half-tile row.
func overlapsRows(a, b Position) bool {
	return a.Y < b.Y+2 && b.Y < a.Y+2
}

// DrawOrder returns tile indices from back to front. The slice is shared;
// do not change it.
func (b *Board) DrawOrder() []int { return b.drawOrder }

// anyLive reports whether any index in ids is on the board.
func anyLive(ids []int, live []bool) bool {
	for _, j := range ids {
		if live[j] {
			return true
		}
	}
	return false
}

// Covered reports whether a tile on a higher layer lies over tile i.
func (b *Board) Covered(i int, live []bool) bool {
	return anyLive(b.above[i], live)
}

// BlockedLeft reports whether tile i has a neighbour on its left.
func (b *Board) BlockedLeft(i int, live []bool) bool {
	return anyLive(b.left[i], live)
}

// BlockedRight reports whether tile i has a neighbour on its right.
func (b *Board) BlockedRight(i int, live []bool) bool {
	return anyLive(b.right[i], live)
}

// Free reports whether tile i can be selected: it is on the board, no
// tile covers it, and at least one of its left or right sides is open.
func (b *Board) Free(i int, live []bool) bool {
	return live[i] && !b.Covered(i, live) &&
		(!b.BlockedLeft(i, live) || !b.BlockedRight(i, live))
}

// AppendFree appends the indices of free tiles to dst and returns it.
func (b *Board) AppendFree(dst []int, live []bool) []int {
	for i := range live {
		if b.Free(i, live) {
			dst = append(dst, i)
		}
	}
	return dst
}
