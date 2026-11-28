package engine

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

// Status is the state of a game.
type Status uint8

// Game statuses.
const (
	// StatusPlaying means tiles remain and at least one pair is free.
	StatusPlaying Status = iota
	// StatusWon means every tile has been removed.
	StatusWon
	// StatusStuck means tiles remain but no free pair matches.
	StatusStuck
)

// String returns a short label for s.
func (s Status) String() string {
	switch s {
	case StatusWon:
		return "won"
	case StatusStuck:
		return "stuck"
	}
	return "playing"
}

// Result reports what a Select call did.
type Result uint8

// Select results.
const (
	// ResultInvalid: the index is out of range or the tile is gone.
	ResultInvalid Result = iota
	// ResultBlocked: the tile is covered or blocked on both sides. The
	// selection does not change.
	ResultBlocked
	// ResultSelected: the tile is now the selection.
	ResultSelected
	// ResultDeselected: the tile was the selection and is now cleared.
	ResultDeselected
	// ResultMatched: the tile matched the selection; both are removed.
	ResultMatched
	// ResultMismatch: the tile does not match the selection. Both are
	// deselected, so the player starts the next pair from nothing.
	ResultMismatch
)

// Move is one history entry: either a removed pair (A, B) or, when
// Shuffle is non-nil, a shuffle assist. Shuffle then holds the faces as
// they were before the shuffle, so Undo can put them back.
type Move struct {
	A, B    int
	Shuffle []Face
}

// Errors returned by Remove.
var (
	ErrNotFree    = errors.New("tile is not free")
	ErrNoMatch    = errors.New("tiles do not match")
	ErrSameTile   = errors.New("a tile cannot pair with itself")
	ErrOutOfRange = errors.New("tile index out of range")
	ErrNotStuck   = errors.New("shuffle is allowed only when no moves remain")
)

// Game is the full state of one Mahjong Solitaire game. It has no GUI
// state: the view reads it and calls its methods.
type Game struct {
	Board *Board
	// Faces[i] is the face of the tile at layout position i. It keeps its
	// value after the tile is removed, so Undo needs no extra storage.
	Faces []Face
	// Live[i] reports whether the tile at position i is on the board.
	Live []bool
	// Selected is the selected tile, or -1.
	Selected int
	// History lists moves in play order.
	History []Move
	// Seed is the deal seed. Restart deals the same board again.
	Seed uint64
	// Shuffles counts shuffle assists used in this game.
	Shuffles int

	moves int
	left  int
	// solution is a removal order that clears the deal, recorded by the
	// solvable deal. Tests replay it; nil after a random fallback.
	solution [][2]int
	// rng drives the shuffle assist. Deals use a fresh source from Seed.
	rng RandSource
}

// NewGame deals a new game on l from seed. The deal is solvable: some
// order of moves clears the board.
//
// l must hold an even number of positions, at most DeckSize; NewGame
// panics otherwise. An odd count would leave a tile that can never be
// cleared, and the deck has only DeckSize faces. Layouts are program
// data, so this is a programming error, like a bad regexp.MustCompile.
func NewGame(l *Layout, seed uint64) *Game {
	if n := len(l.Positions); n%2 != 0 || n > DeckSize {
		panic(fmt.Sprintf("engine: layout %q has %d positions; want an even count up to %d",
			l.Name, n, DeckSize))
	}
	g := &Game{Board: NewBoard(l), Seed: seed}
	g.deal()
	return g
}

// newRand returns the deterministic source for a seed.
func newRand(seed uint64) *rand.Rand {
	return rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
}

// deal resets the game and places a fresh solvable deal from g.Seed.
func (g *Game) deal() {
	n := len(g.Board.Layout.Positions)
	g.Faces = make([]Face, n)
	g.Live = make([]bool, n)
	for i := range g.Live {
		g.Live[i] = true
	}
	g.Selected = -1
	g.History = g.History[:0]
	g.Shuffles = 0
	g.moves = 0
	g.left = n
	rng := newRand(g.Seed)
	g.rng = rng
	deck := Deck()
	if n < len(deck) {
		// A small layout (tests, or a custom board) gets the deck's first
		// faces. NewGame has checked that n is even.
		deck = deck[:n]
	}
	var ok bool
	g.solution, ok = dealSolvable(g.Board, g.Live, deck, g.Faces, rng)
	if !ok {
		// The random fallback covers a layout the solvable deal cannot
		// clear. The game is still playable; it may be stuck early.
		dealRandom(g.Live, deck, g.Faces, rng)
	}
}

// Restart deals the same board again from the same seed.
func (g *Game) Restart() { g.deal() }

// Layout returns the game's layout.
func (g *Game) Layout() *Layout { return g.Board.Layout }

// TilesLeft returns the number of tiles on the board.
func (g *Game) TilesLeft() int { return g.left }

// Moves returns the number of pairs removed (shuffles do not count).
func (g *Game) Moves() int { return g.moves }

// Free reports whether tile i can be selected.
func (g *Game) Free(i int) bool {
	return i >= 0 && i < len(g.Live) && g.Board.Free(i, g.Live)
}

// FreeTiles returns the indices of all free tiles.
func (g *Game) FreeTiles() []int {
	return g.Board.AppendFree(nil, g.Live)
}

// MatchesFor returns the free tiles that match tile i, not counting i.
func (g *Game) MatchesFor(i int) []int {
	if i < 0 || i >= len(g.Live) || !g.Live[i] {
		return nil
	}
	var out []int
	for _, j := range g.FreeTiles() {
		if j != i && Matches(g.Faces[i], g.Faces[j]) {
			out = append(out, j)
		}
	}
	return out
}

// Pairs returns every legal move: each unordered pair of free tiles that
// match, with A < B. Tiles are bucketed by match class first, so the cost
// is linear in the free tiles plus the pairs found.
func (g *Game) Pairs() [][2]int {
	var buckets [FaceCount][]int
	for _, i := range g.FreeTiles() {
		k := matchKey(g.Faces[i])
		buckets[k] = append(buckets[k], i)
	}
	var out [][2]int
	for _, b := range buckets {
		for x := range b {
			for y := x + 1; y < len(b); y++ {
				out = append(out, [2]int{b[x], b[y]})
			}
		}
	}
	return out
}

// Hint returns the n-th legal move, wrapping around, so repeated hint
// requests step through all available pairs. ok is false when there is
// none.
func (g *Game) Hint(n int) (pair [2]int, ok bool) {
	pairs := g.Pairs()
	if len(pairs) == 0 {
		return pair, false
	}
	n %= len(pairs)
	if n < 0 {
		n += len(pairs)
	}
	return pairs[n], true
}

// Status reports whether the game is won, stuck or still in play.
func (g *Game) Status() Status {
	if g.left == 0 {
		return StatusWon
	}
	if len(g.Pairs()) == 0 {
		return StatusStuck
	}
	return StatusPlaying
}

// Select applies a click on tile i. See Result for the outcomes. Blocked
// and removed tiles never become selected.
func (g *Game) Select(i int) Result {
	if i < 0 || i >= len(g.Live) || !g.Live[i] {
		return ResultInvalid
	}
	if !g.Board.Free(i, g.Live) {
		return ResultBlocked
	}
	switch {
	case g.Selected == i:
		g.Selected = -1
		return ResultDeselected
	case g.Selected < 0:
		g.Selected = i
		return ResultSelected
	case Matches(g.Faces[g.Selected], g.Faces[i]):
		// Both tiles were checked free, so Remove cannot fail here.
		_ = g.Remove(g.Selected, i)
		return ResultMatched
	default:
		g.Selected = -1
		return ResultMismatch
	}
}

// Deselect clears the selection.
func (g *Game) Deselect() { g.Selected = -1 }

// Remove takes a matching pair of free tiles off the board.
func (g *Game) Remove(a, b int) error {
	switch {
	case a < 0 || b < 0 || a >= len(g.Live) || b >= len(g.Live):
		return ErrOutOfRange
	case a == b:
		return ErrSameTile
	case !g.Board.Free(a, g.Live) || !g.Board.Free(b, g.Live):
		return ErrNotFree
	case !Matches(g.Faces[a], g.Faces[b]):
		return ErrNoMatch
	}
	g.Live[a], g.Live[b] = false, false
	g.left -= 2
	g.moves++
	g.History = append(g.History, Move{A: a, B: b})
	if g.Selected == a || g.Selected == b {
		g.Selected = -1
	}
	return nil
}

// Undo reverts the last move or shuffle. It reports false when there is
// nothing to undo. The selection is cleared.
func (g *Game) Undo() bool {
	if len(g.History) == 0 {
		return false
	}
	m := g.History[len(g.History)-1]
	g.History = g.History[:len(g.History)-1]
	g.Selected = -1
	if m.Shuffle != nil {
		copy(g.Faces, m.Shuffle)
		g.Shuffles--
		return true
	}
	g.Live[m.A], g.Live[m.B] = true, true
	g.left += 2
	g.moves--
	return true
}

// ShuffleRemaining is the shuffle assist. When the game is stuck it
// re-deals the faces of the tiles still on the board over the same
// positions, solvably when possible. It is a deliberate player action,
// recorded in History (so Undo reverts it) and counted in Shuffles. It
// returns ErrNotStuck in any other state, so the board never changes
// behind the player's back.
func (g *Game) ShuffleRemaining() error {
	if g.Status() != StatusStuck {
		return ErrNotStuck
	}
	before := append([]Face(nil), g.Faces...)
	faces := make([]Face, 0, g.left)
	for i, live := range g.Live {
		if live {
			faces = append(faces, g.Faces[i])
		}
	}
	if _, ok := dealSolvable(g.Board, g.Live, faces, g.Faces, g.rng); !ok {
		dealRandom(g.Live, faces, g.Faces, g.rng)
	}
	g.Selected = -1
	g.Shuffles++
	g.History = append(g.History, Move{Shuffle: before})
	return nil
}
