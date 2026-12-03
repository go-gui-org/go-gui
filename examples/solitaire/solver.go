// Solver for Klondike positions. It decides whether the current
// position can still be won. It sees the face-down cards, because a
// loss cannot be proven without them.
package main

import (
	"context"
	"hash/maphash"
	"slices"
)

// Verdict is the result of a search.
type Verdict uint8

const (
	// Unknown means the search stopped before it had an answer.
	Unknown Verdict = iota
	// Winnable means a sequence of moves wins the game.
	Winnable
	// Unwinnable means every reachable position was searched and
	// none wins.
	Unwinnable
)

// solveLimit is the largest number of positions one search visits.
const solveLimit = 1_000_000

// maxSearchDepth is the longest line of moves the search follows.
// The search is recursive and each level holds several positions,
// so without a cap a long path can overflow the goroutine stack,
// which ends the process.
const maxSearchDepth = 10_000

const (
	columns = 7
	// maxPile is 6 face-down cards plus a run from king to ace.
	maxPile = 19
	// maxTalon is the stock size after the deal.
	maxTalon = 24
)

// card packs a Card into a byte: 1–52. Zero is an empty slot.
type card uint8

func pack(c Card) card     { return card(int(c.Suit)*13 + c.Rank) }
func (c card) suit() Suit  { return Suit((c - 1) / 13) }
func (c card) rank() uint8 { return uint8((c-1)%13) + 1 }

// fits reports whether c can go on top of dst in the tableau. A
// zero dst is an empty column.
func (c card) fits(dst card) bool {
	if dst == 0 {
		return c.rank() == 13
	}
	return c.suit().IsRed() != dst.suit().IsRed() && c.rank() == dst.rank()-1
}

type pile struct {
	cards [maxPile]card // unused slots stay zero, for hashing
	n     uint8
	down  uint8 // face-down cards at the start
}

func (p *pile) top() card {
	if p.n == 0 {
		return 0
	}
	return p.cards[p.n-1]
}

// cut removes the cards from index i and turns up the new top.
func (p *pile) cut(i uint8) {
	clear(p.cards[i:p.n])
	p.n = i
	if i > 0 {
		p.down = min(p.down, i-1)
	} else {
		p.down = 0
	}
}

func (p *pile) push(c card) {
	p.cards[p.n] = c
	p.n++
}

// position is a value type, so a move copies it and no search step
// allocates a position on the heap.
type position struct {
	tableau [columns]pile
	// talon holds the waste (bottom to top) and then the stock in
	// draw order. A draw or a recycle only moves waste, the number
	// of cards in the waste.
	talon       [maxTalon]card
	n, waste    uint8
	foundations [4]uint8 // top rank of each suit
}

func newPosition(g *Game) position {
	var p position
	for col, cards := range g.Tableau {
		t := &p.tableau[col]
		for _, c := range cards {
			if !c.FaceUp {
				t.down++
			}
			t.push(pack(c))
		}
	}
	for _, c := range g.Waste {
		p.talon[p.n] = pack(c)
		p.n++
	}
	p.waste = p.n
	for _, c := range slices.Backward(g.Stock) {
		p.talon[p.n] = pack(c)
		p.n++
	}
	for s, f := range g.Foundation {
		if len(f) > 0 {
			p.foundations[s] = uint8(f[len(f)-1].Rank)
		}
	}
	return p
}

// won reports whether the position is a certain win. With no stock,
// waste or face-down card, each column is a descending run, so the
// lowest card left is always free to move to its foundation.
func (p *position) won() bool {
	if p.n > 0 {
		return false
	}
	for i := range p.tableau {
		if p.tableau[i].down > 0 {
			return false
		}
	}
	return true
}

func (p *position) toFoundation(c card) bool {
	return p.foundations[c.suit()] == c.rank()-1
}

// safe reports whether c is never needed in the tableau: both cards
// that could go on it can go to their foundations instead.
func (p *position) safe(c card) bool {
	red := c.suit().IsRed()
	low := uint8(13)
	for s := Spades; s <= Clubs; s++ {
		if s.IsRed() != red {
			low = min(low, p.foundations[s])
		}
	}
	return c.rank() <= 2 || c.rank() <= low+1
}

// talonPlays returns a bit mask. Bit w is set if draws alone can
// make talon[w-1] the top waste card.
func (p *position) talonPlays(draw uint8) uint32 {
	var mask uint32
	if p.n == 0 {
		return 0
	}
	if draw == 1 {
		return (1<<p.n - 1) << 1
	}
	w := p.waste
	// Covers the rest of this pass, the recycle and one full pass.
	for range 2*int(p.n) + 2 {
		if w > 0 {
			mask |= 1 << w
		}
		if w == p.n {
			w = 0
		} else {
			w = min(w+draw, p.n)
		}
	}
	return mask
}

// takeTalon removes talon[w-1], which leaves w-1 cards in the waste.
func (p *position) takeTalon(w uint8) {
	copy(p.talon[w-1:p.n], p.talon[w:p.n])
	p.n--
	p.talon[p.n] = 0
	p.waste = w - 1
}

type solver struct {
	ctx      context.Context
	seen     map[uint64]struct{}
	seed     maphash.Seed
	limit    int
	depth    int // moves on the current path
	deepest  int
	maxDepth int
	draw     uint8
	stopped  bool // limit reached or canceled
	cut      bool // a path was longer than maxDepth
}

func newSolver(ctx context.Context, draw uint8, limit int) *solver {
	return &solver{
		ctx:      ctx,
		seen:     make(map[uint64]struct{}),
		seed:     maphash.MakeSeed(),
		limit:    limit,
		maxDepth: maxSearchDepth,
		draw:     draw,
	}
}

// visit records p and reports whether it is new. Columns are
// interchangeable, so their order does not change the key. Only a
// 64-bit hash is stored; at solveLimit entries the chance of any
// collision is below one in ten million.
func (s *solver) visit(p *position) bool {
	k := *p
	slices.SortFunc(k.tableau[:], func(a, b pile) int {
		return int(a.cards[0]) - int(b.cards[0])
	})
	if s.draw == 1 {
		k.waste = 0 // Every talon card is reachable from any point.
	}
	h := maphash.Comparable(s.seed, k)
	if _, ok := s.seen[h]; ok {
		return false
	}
	s.seen[h] = struct{}{}
	return true
}

// search reports whether p can be won. A false result is a proof
// only if s.stopped and s.cut are false.
func (s *solver) search(p position) bool {
	if s.depth >= s.maxDepth {
		// Skip this path only. Another one can still find a win.
		s.cut = true
		return false
	}
	s.depth++
	s.deepest = max(s.deepest, s.depth)
	won := s.expand(p)
	s.depth--
	return won
}

// expand is one level of search: it tries each move from p.
func (s *solver) expand(p position) bool {
	if p.won() {
		return true
	}
	if s.stopped || !s.visit(&p) {
		return false
	}
	if len(s.seen) > s.limit ||
		(len(s.seen)&1023 == 1 && s.ctx.Err() != nil) {
		s.stopped = true
		return false
	}

	// Tableau to foundation. A safe move is the only branch needed.
	for i := range p.tableau {
		c := p.tableau[i].top()
		if c != 0 && p.toFoundation(c) && p.safe(c) {
			return s.search(p.founded(i))
		}
	}
	for i := range p.tableau {
		if c := p.tableau[i].top(); c != 0 && p.toFoundation(c) {
			if s.search(p.founded(i)) {
				return true
			}
		}
	}

	// Moves that reveal a card come first, because they most often
	// lead to a win. The order changes speed only.
	if s.tableauMoves(&p, true) {
		return true
	}

	plays := p.talonPlays(s.draw)
	for w := uint8(1); w <= p.n; w++ {
		if plays&(1<<w) == 0 {
			continue
		}
		c := p.talon[w-1]
		if p.toFoundation(c) {
			n := p
			n.takeTalon(w)
			n.foundations[c.suit()]++
			if s.search(n) {
				return true
			}
		}
		for dst := range p.tableau {
			if c.fits(p.tableau[dst].top()) {
				n := p
				n.takeTalon(w)
				n.tableau[dst].push(c)
				if s.search(n) {
					return true
				}
			}
		}
	}

	if s.tableauMoves(&p, false) {
		return true
	}

	// Foundation back to tableau.
	for suit := Spades; suit <= Clubs; suit++ {
		r := p.foundations[suit]
		if r == 0 {
			continue
		}
		c := pack(Card{Suit: suit, Rank: int(r)})
		if p.safe(c) {
			continue
		}
		for dst := range p.tableau {
			if c.fits(p.tableau[dst].top()) {
				n := p
				n.foundations[suit]--
				n.tableau[dst].push(c)
				if s.search(n) {
					return true
				}
			}
		}
	}
	return false
}

// founded returns p after the top card of column i goes to its
// foundation.
func (p position) founded(i int) position {
	t := &p.tableau[i]
	p.foundations[t.top().suit()]++
	t.cut(t.n - 1)
	return p
}

// tableauMoves searches the moves between columns. With reveal true
// it takes the moves of a whole face-up run, else the other moves.
func (s *solver) tableauMoves(p *position, reveal bool) bool {
	for src := range p.tableau {
		from := &p.tableau[src]
		for i := from.down; i < from.n; i++ {
			if (i == from.down) != reveal {
				continue
			}
			c := from.cards[i]
			for dst := range p.tableau {
				to := &p.tableau[dst]
				if dst == src || !c.fits(to.top()) {
					continue
				}
				// A whole column to an empty column changes nothing.
				if i == 0 && to.n == 0 {
					continue
				}
				n := *p
				for _, m := range from.cards[i:from.n] {
					n.tableau[dst].push(m)
				}
				n.tableau[src].cut(i)
				if s.search(n) {
					return true
				}
			}
		}
	}
	return false
}

// Solve reports whether g can still be won. It visits at most limit
// positions and stops when ctx is canceled. g is only read before
// the search starts.
func Solve(ctx context.Context, g *Game, limit int) Verdict {
	return solvePosition(ctx, newPosition(g), uint8(g.DrawMode), limit)
}

func solvePosition(ctx context.Context, p position, draw uint8, limit int) Verdict {
	if ctx.Err() != nil {
		return Unknown
	}
	return newSolver(ctx, draw, limit).verdict(p)
}

// verdict runs the search from p.
func (s *solver) verdict(p position) Verdict {
	switch {
	case s.search(p):
		return Winnable
	case s.stopped || s.cut:
		return Unknown
	}
	return Unwinnable
}
