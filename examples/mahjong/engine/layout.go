package engine

import (
	"errors"
	"fmt"
)

// Position is one tile slot on the board. X and Y are in half-tile units:
// a tile at (X, Y) covers the cells [X, X+2) × [Y, Y+2). Half units let a
// layout place a tile between two rows or columns (the turtle's end tiles
// and its top tile) with plain integers. Z is the layer, 0 at the bottom.
type Position struct {
	X, Y, Z int
}

// Run is a horizontal row of N tiles on layer Z, starting at (X, Y) in
// half-tile units. Each next tile is 2 half units (one tile) to the right.
type Run struct {
	Z, Y, X, N int
}

// Layout is a named board shape. It holds only geometry; which tiles are
// free is computed by Board from the positions.
type Layout struct {
	Name      string
	Positions []Position
}

// NewLayout builds a layout from row runs. Most shapes are rows of tiles,
// so a few runs describe a whole board. Single tiles are runs with N = 1.
func NewLayout(name string, runs []Run) *Layout {
	n := 0
	for _, r := range runs {
		n += r.N
	}
	l := &Layout{Name: name, Positions: make([]Position, 0, n)}
	for _, r := range runs {
		for i := range r.N {
			l.Positions = append(l.Positions, Position{X: r.X + 2*i, Y: r.Y, Z: r.Z})
		}
	}
	return l
}

// Bounds returns the board extent in half-tile units: the largest X+2 and
// Y+2 over all positions, and the highest layer. Positions start at 0.
func (l *Layout) Bounds() (w, h, layers int) {
	for _, p := range l.Positions {
		w = max(w, p.X+2)
		h = max(h, p.Y+2)
		layers = max(layers, p.Z+1)
	}
	return w, h, layers
}

// overlaps reports whether the footprints of a and b share any cell,
// ignoring layers.
func overlaps(a, b Position) bool {
	return a.X < b.X+2 && b.X < a.X+2 && a.Y < b.Y+2 && b.Y < a.Y+2
}

// Validate checks that a layout can hold a full deck and that every tile
// rests on the layer below it:
//
//   - exactly DeckSize positions (the count must also be even for pairs);
//   - no negative coordinates;
//   - no two tiles on the same layer overlap;
//   - every cell under a tile on layer Z > 0 is covered by a tile on Z-1,
//     so no tile floats over a gap.
func (l *Layout) Validate() error {
	if len(l.Positions) != DeckSize {
		return fmt.Errorf("layout %q: %d positions, want %d",
			l.Name, len(l.Positions), DeckSize)
	}
	var errs []error
	for i, p := range l.Positions {
		if p.X < 0 || p.Y < 0 || p.Z < 0 {
			errs = append(errs, fmt.Errorf("layout %q: position %d %+v is negative",
				l.Name, i, p))
		}
		for j := i + 1; j < len(l.Positions); j++ {
			q := l.Positions[j]
			if p.Z == q.Z && overlaps(p, q) {
				errs = append(errs, fmt.Errorf("layout %q: positions %d %+v and %d %+v overlap",
					l.Name, i, p, j, q))
			}
		}
		if p.Z == 0 {
			continue
		}
		// Check each of the four half-tile cells under the tile.
		for dy := range 2 {
			for dx := range 2 {
				if !l.cellCovered(p.X+dx, p.Y+dy, p.Z-1) {
					errs = append(errs, fmt.Errorf("layout %q: position %d %+v has no support at cell (%d,%d)",
						l.Name, i, p, p.X+dx, p.Y+dy))
				}
			}
		}
	}
	return errors.Join(errs...)
}

// cellCovered reports whether some tile on layer z covers cell (x, y).
func (l *Layout) cellCovered(x, y, z int) bool {
	for _, q := range l.Positions {
		if q.Z == z && x >= q.X && x < q.X+2 && y >= q.Y && y < q.Y+2 {
			return true
		}
	}
	return false
}
