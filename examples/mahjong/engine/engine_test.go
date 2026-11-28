package engine

import (
	"errors"
	"slices"
	"testing"
)

// gameWith builds a game on layout l with faces placed exactly as given,
// so a test controls which tiles match.
func gameWith(t *testing.T, l *Layout, faces ...Face) *Game {
	t.Helper()
	if len(faces) != len(l.Positions) {
		t.Fatalf("gameWith: %d faces for %d positions", len(faces), len(l.Positions))
	}
	g := &Game{
		Board:    NewBoard(l),
		Faces:    faces,
		Live:     make([]bool, len(faces)),
		Selected: -1,
		left:     len(faces),
		rng:      newRand(1),
	}
	for i := range g.Live {
		g.Live[i] = true
	}
	return g
}

// row returns a layout of n tiles side by side on layer 0.
func row(n int) *Layout { return NewLayout("row", []Run{{0, 0, 0, n}}) }

func TestMatches(t *testing.T) {
	t.Parallel()
	cases := []struct {
		a, b Face
		want bool
	}{
		{Man1, Man1, true},
		{Man1, Man2, false},
		{Man1, Pin1, false},
		{Sou9, Sou9, true},
		{WindEast, WindEast, true},
		{WindEast, WindWest, false},
		{DragonRed, DragonRed, true},
		{DragonRed, DragonGreen, false},
		{FlowerPlum, FlowerOrchid, true},
		{FlowerBamboo, FlowerChrysanthemum, true},
		{SeasonSpring, SeasonWinter, true},
		{SeasonSummer, SeasonSummer, true},
		{FlowerPlum, SeasonSpring, false},
		{FlowerBamboo, Sou1, false},
		{SeasonAutumn, Man1, false},
	}
	for _, c := range cases {
		if got := Matches(c.a, c.b); got != c.want {
			t.Errorf("Matches(%s, %s) = %v, want %v", c.a.ID(), c.b.ID(), got, c.want)
		}
		if got := Matches(c.b, c.a); got != c.want {
			t.Errorf("Matches(%s, %s) = %v, want %v (not symmetric)", c.b.ID(), c.a.ID(), got, c.want)
		}
	}
}

func TestDeckComposition(t *testing.T) {
	t.Parallel()
	deck := Deck()
	if len(deck) != DeckSize {
		t.Fatalf("len(Deck()) = %d, want %d", len(deck), DeckSize)
	}
	var count [FaceCount]int
	for _, f := range deck {
		count[f]++
	}
	for f := range FaceCount {
		want := 4
		if f.IsBonus() {
			want = 1
		}
		if count[f] != want {
			t.Errorf("%s: %d copies, want %d", f.ID(), count[f], want)
		}
	}
}

func TestDeckPairsAllMatch(t *testing.T) {
	t.Parallel()
	pairs := deckPairs(Deck())
	if len(pairs) != DeckSize/2 {
		t.Fatalf("%d pairs, want %d", len(pairs), DeckSize/2)
	}
	for _, p := range pairs {
		if !Matches(p[0], p[1]) {
			t.Errorf("pair %s/%s does not match", p[0].ID(), p[1].ID())
		}
	}
}

func TestFaceIDsStableAndUnique(t *testing.T) {
	t.Parallel()
	seen := map[string]Face{}
	for f := range FaceCount {
		id := f.ID()
		if id == "" || f.Name() == "" {
			t.Errorf("face %d has empty id or name", f)
		}
		if prev, dup := seen[id]; dup {
			t.Errorf("id %q used by %d and %d", id, prev, f)
		}
		seen[id] = f
	}
	// Spot-check the published ids; the atlas depends on them.
	for f, want := range map[Face]string{
		Man1: "man-1", Pin5: "pin-5", Sou9: "sou-9", WindNorth: "wind-north",
		DragonWhite: "dragon-white", FlowerOrchid: "flower-orchid",
		SeasonWinter: "season-winter",
	} {
		if f.ID() != want {
			t.Errorf("Face %d ID = %q, want %q", f, f.ID(), want)
		}
	}
	if FaceCount.ID() != "" {
		t.Errorf("out-of-range face has an id")
	}
}

func TestCoveredTile(t *testing.T) {
	t.Parallel()
	// A tile with one tile directly on top of it.
	l := NewLayout("stack", []Run{{0, 0, 0, 1}, {1, 0, 0, 1}})
	g := gameWith(t, l, Man1, Man2)
	if !g.Board.Covered(0, g.Live) {
		t.Fatal("bottom tile is not covered")
	}
	if g.Free(0) {
		t.Fatal("covered tile is free")
	}
	if !g.Free(1) {
		t.Fatal("top tile is not free")
	}
	g.Live[1] = false
	if g.Board.Covered(0, g.Live) || !g.Free(0) {
		t.Fatal("bottom tile still covered after the top tile went")
	}
}

func TestHalfOffsetTileCoversAll(t *testing.T) {
	t.Parallel()
	// A cap set across the centre of a 2×2, as on the turtle: it covers
	// all four tiles under it.
	l := NewLayout("cap", []Run{{0, 0, 0, 2}, {0, 2, 0, 2}, {1, 1, 1, 1}})
	b := NewBoard(l)
	live := []bool{true, true, true, true, true}
	for i := range 4 {
		if !b.Covered(i, live) {
			t.Errorf("tile %d not covered by the cap", i)
		}
	}
}

func TestLeftRightBlocking(t *testing.T) {
	t.Parallel()
	g := gameWith(t, row(3), Man1, Man2, Man3)
	if g.Board.BlockedLeft(0, g.Live) || !g.Board.BlockedRight(0, g.Live) {
		t.Error("left end: want open left, blocked right")
	}
	if !g.Board.BlockedLeft(1, g.Live) || !g.Board.BlockedRight(1, g.Live) {
		t.Error("middle: want blocked on both sides")
	}
	if g.Free(1) {
		t.Error("middle tile is free while blocked on both sides")
	}
	if !g.Free(0) || !g.Free(2) {
		t.Error("end tiles are not free")
	}
	g.Live[0] = false
	if !g.Free(1) {
		t.Error("middle tile not free after its left neighbour went")
	}
}

func TestHalfRowNeighbourBlocks(t *testing.T) {
	t.Parallel()
	// Two rows of two tiles, and an end tile on the left set half a row
	// down, touching both rows (the turtle's left end).
	l := NewLayout("end", []Run{{0, 0, 2, 2}, {0, 2, 2, 2}, {0, 1, 0, 1}})
	b := NewBoard(l)
	live := []bool{true, true, true, true, true}
	for _, i := range []int{0, 2} {
		if !b.BlockedLeft(i, live) {
			t.Errorf("tile %d: half-row end tile does not block its left", i)
		}
	}
	if b.BlockedRight(4, live) != true {
		t.Error("end tile: rows on its right do not block it")
	}
}

func TestStackedTileDoesNotBlockSides(t *testing.T) {
	t.Parallel()
	// A tile on a higher layer beside a lower tile is not a side
	// neighbour: blocking is per layer.
	l := NewLayout("side", []Run{{0, 0, 0, 3}, {1, 0, 2, 1}})
	b := NewBoard(l)
	live := []bool{true, true, true, true}
	if b.BlockedRight(0, live) != true || b.BlockedLeft(0, live) {
		t.Error("tile 0 sides wrong")
	}
	live[1] = false
	if b.BlockedRight(0, live) {
		t.Error("tile on layer 1 blocks a layer-0 side")
	}
}

func TestFreeTiles(t *testing.T) {
	t.Parallel()
	// Row of 4 with a tile on top of index 0.
	l := NewLayout("free", []Run{{0, 0, 0, 4}, {1, 0, 0, 1}})
	g := gameWith(t, l, Man1, Man2, Man3, Man4, Man5)
	got := g.FreeTiles()
	want := []int{3, 4} // 0 covered, 1 and 2 blocked both sides
	if !slices.Equal(got, want) {
		t.Fatalf("FreeTiles = %v, want %v", got, want)
	}
}

func TestPairs(t *testing.T) {
	t.Parallel()
	// Four separate columns (gaps between them) so every tile is free.
	l := NewLayout("open", []Run{{0, 0, 0, 1}, {0, 0, 4, 1}, {0, 0, 8, 1}, {0, 0, 12, 1}, {0, 0, 16, 1}})
	g := gameWith(t, l, FlowerPlum, Man1, FlowerBamboo, Man1, SeasonSpring)
	got := g.Pairs()
	want := [][2]int{{1, 3}, {0, 2}}
	slices.SortFunc(got, func(a, b [2]int) int { return a[0] - b[0] })
	slices.SortFunc(want, func(a, b [2]int) int { return a[0] - b[0] })
	if !slices.Equal(got, want) {
		t.Fatalf("Pairs = %v, want %v", got, want)
	}
	if m := g.MatchesFor(0); !slices.Equal(m, []int{2}) {
		t.Errorf("MatchesFor(0) = %v, want [2]", m)
	}
	if _, ok := g.Hint(0); !ok {
		t.Error("Hint found nothing")
	}
	p0, _ := g.Hint(0)
	p1, _ := g.Hint(1)
	p2, _ := g.Hint(2)
	if p0 == p1 || p0 != p2 {
		t.Errorf("Hint does not cycle: %v %v %v", p0, p1, p2)
	}
}

func TestPairsIgnoreBlockedTiles(t *testing.T) {
	t.Parallel()
	// Man1 in the middle of a row cannot pair with the Man1 at an end.
	g := gameWith(t, row(3), Man1, Man1, Man2)
	if p := g.Pairs(); len(p) != 0 {
		t.Fatalf("Pairs = %v, want none (middle tile blocked)", p)
	}
}

func TestSelectFlow(t *testing.T) {
	t.Parallel()
	g := gameWith(t, row(4), Man1, Man2, Man3, Man1)

	if r := g.Select(1); r != ResultBlocked || g.Selected != -1 {
		t.Fatalf("Select blocked = %v sel %d", r, g.Selected)
	}
	if r := g.Select(0); r != ResultSelected || g.Selected != 0 {
		t.Fatalf("Select free = %v sel %d", r, g.Selected)
	}
	if r := g.Select(0); r != ResultDeselected || g.Selected != -1 {
		t.Fatalf("Select again = %v sel %d", r, g.Selected)
	}
	g.Select(0)
	if r := g.Select(1); r != ResultBlocked || g.Selected != 0 {
		t.Fatalf("blocked click changed the selection: %v sel %d", r, g.Selected)
	}
	if r := g.Select(3); r != ResultMatched {
		t.Fatalf("Select match = %v", r)
	}
	if g.Live[0] || g.Live[3] || g.TilesLeft() != 2 || g.Moves() != 1 || g.Selected != -1 {
		t.Fatalf("after match: live %v left %d moves %d sel %d",
			g.Live, g.TilesLeft(), g.Moves(), g.Selected)
	}
	// Now 1 and 2 are free and do not match.
	g.Select(1)
	if r := g.Select(2); r != ResultMismatch || g.Selected != -1 {
		t.Fatalf("mismatch = %v sel %d", r, g.Selected)
	}
	if r := g.Select(0); r != ResultInvalid {
		t.Fatalf("removed tile = %v", r)
	}
	if r := g.Select(99); r != ResultInvalid {
		t.Fatalf("out of range = %v", r)
	}
}

func TestRemoveErrors(t *testing.T) {
	t.Parallel()
	g := gameWith(t, row(4), Man1, Man1, Man2, Man3)
	cases := []struct {
		a, b int
		want error
	}{
		{0, 0, ErrSameTile},
		{-1, 0, ErrOutOfRange},
		{0, 9, ErrOutOfRange},
		{0, 1, ErrNotFree}, // 1 is blocked
		{0, 3, ErrNoMatch},
	}
	for _, c := range cases {
		if err := g.Remove(c.a, c.b); !errors.Is(err, c.want) {
			t.Errorf("Remove(%d,%d) = %v, want %v", c.a, c.b, err, c.want)
		}
	}
	if g.TilesLeft() != 4 || g.Moves() != 0 {
		t.Fatal("a failed Remove changed the board")
	}
}

func TestUndo(t *testing.T) {
	t.Parallel()
	g := gameWith(t, row(4), Man1, Man2, Man2, Man1)
	if g.Undo() {
		t.Fatal("Undo with empty history reported true")
	}
	if err := g.Remove(0, 3); err != nil {
		t.Fatal(err)
	}
	if err := g.Remove(1, 2); err != nil {
		t.Fatal(err)
	}
	if !g.Undo() {
		t.Fatal("Undo failed")
	}
	if !g.Live[1] || !g.Live[2] || g.Live[0] || g.TilesLeft() != 2 || g.Moves() != 1 {
		t.Fatalf("after one undo: live %v left %d moves %d", g.Live, g.TilesLeft(), g.Moves())
	}
	g.Undo()
	if g.TilesLeft() != 4 || g.Moves() != 0 || len(g.History) != 0 {
		t.Fatalf("after two undos: left %d moves %d history %d", g.TilesLeft(), g.Moves(), len(g.History))
	}
	if g.Faces[1] != Man2 || g.Faces[0] != Man1 {
		t.Fatal("undo changed faces")
	}
}

func TestWinDetection(t *testing.T) {
	t.Parallel()
	g := gameWith(t, row(2), SeasonSpring, SeasonAutumn)
	if g.Status() != StatusPlaying {
		t.Fatalf("status = %v, want playing", g.Status())
	}
	g.Select(0)
	g.Select(1)
	if g.Status() != StatusWon {
		t.Fatalf("status = %v, want won", g.Status())
	}
	g.Undo()
	if g.Status() != StatusPlaying {
		t.Fatalf("status after undo = %v, want playing", g.Status())
	}
}

func TestNoMovesDetection(t *testing.T) {
	t.Parallel()
	// Free ends are Man1 and Man2: no legal pair, board not empty.
	g := gameWith(t, row(4), Man1, Man2, Man1, Man2)
	if g.Status() != StatusStuck {
		t.Fatalf("status = %v, want stuck", g.Status())
	}
	// A pair buried under its twin is stuck too.
	g = gameWith(t, NewLayout("stack", []Run{{0, 0, 0, 1}, {1, 0, 0, 1}}), Pin3, Pin3)
	if g.Status() != StatusStuck {
		t.Fatalf("stacked twins: status = %v, want stuck", g.Status())
	}
}

func TestShuffleRemaining(t *testing.T) {
	t.Parallel()
	g := gameWith(t, row(4), Man1, Man2, Man1, Man2)
	before := slices.Clone(g.Faces)
	if err := g.ShuffleRemaining(); err != nil {
		t.Fatal(err)
	}
	if g.Status() != StatusPlaying {
		t.Fatalf("after shuffle status = %v, want playing", g.Status())
	}
	if g.Shuffles != 1 || g.Moves() != 0 {
		t.Fatalf("shuffles %d moves %d", g.Shuffles, g.Moves())
	}
	// The same multiset of faces is on the board.
	a, b := slices.Clone(before), slices.Clone(g.Faces)
	slices.Sort(a)
	slices.Sort(b)
	if !slices.Equal(a, b) {
		t.Fatalf("shuffle changed the tile set: %v -> %v", before, g.Faces)
	}
	if !g.Undo() || !slices.Equal(g.Faces, before) || g.Shuffles != 0 {
		t.Fatalf("undo of shuffle: faces %v shuffles %d", g.Faces, g.Shuffles)
	}
}

func TestShuffleOnlyWhenStuck(t *testing.T) {
	t.Parallel()
	g := gameWith(t, row(2), Man1, Man1)
	if err := g.ShuffleRemaining(); !errors.Is(err, ErrNotStuck) {
		t.Fatalf("ShuffleRemaining while playing = %v, want ErrNotStuck", err)
	}
	if len(g.History) != 0 {
		t.Fatal("refused shuffle wrote history")
	}
}

func TestLayoutsValid(t *testing.T) {
	t.Parallel()
	ls := Layouts()
	if len(ls) < 3 {
		t.Fatalf("%d layouts, want at least 3", len(ls))
	}
	names := map[string]bool{}
	for _, l := range ls {
		if names[l.Name] {
			t.Errorf("duplicate layout name %q", l.Name)
		}
		names[l.Name] = true
		if err := l.Validate(); err != nil {
			t.Errorf("%v", err)
		}
		// The deal needs free tiles at the start.
		g := NewGame(l, 1)
		if len(g.FreeTiles()) < 2 {
			t.Errorf("%s: fewer than 2 free tiles at the start", l.Name)
		}
	}
}

func TestValidateRejectsBadLayouts(t *testing.T) {
	t.Parallel()
	full := Layouts()[0]
	short := &Layout{Name: "short", Positions: full.Positions[:10]}
	if short.Validate() == nil {
		t.Error("short layout passed")
	}
	overlap := &Layout{Name: "overlap", Positions: slices.Clone(full.Positions)}
	overlap.Positions[1] = Position{X: overlap.Positions[0].X + 1, Y: overlap.Positions[0].Y}
	if overlap.Validate() == nil {
		t.Error("overlapping layout passed")
	}
	floating := &Layout{Name: "floating", Positions: slices.Clone(full.Positions)}
	floating.Positions[0] = Position{X: 100, Y: 100, Z: 1}
	if floating.Validate() == nil {
		t.Error("floating tile passed")
	}
}

// TestDealsAreSolvable replays the recorded solution of many deals on
// every layout. Each step must be a legal Remove, and the board must end
// empty.
func TestDealsAreSolvable(t *testing.T) {
	t.Parallel()
	for _, l := range Layouts() {
		for seed := uint64(1); seed <= 100; seed++ {
			g := NewGame(l, seed)
			if g.solution == nil {
				t.Fatalf("%s seed %d: solvable deal fell back to random", l.Name, seed)
			}
			for _, mv := range g.solution {
				if err := g.Remove(mv[0], mv[1]); err != nil {
					t.Fatalf("%s seed %d: Remove%v: %v", l.Name, seed, mv, err)
				}
			}
			if g.Status() != StatusWon {
				t.Fatalf("%s seed %d: status %v after the solution", l.Name, seed, g.Status())
			}
		}
	}
}

func TestDealUsesFullDeck(t *testing.T) {
	t.Parallel()
	g := NewGame(Layouts()[0], 7)
	a := slices.Clone(g.Faces)
	b := Deck()
	slices.Sort(a)
	slices.Sort(b)
	if !slices.Equal(a, b) {
		t.Fatal("dealt faces are not the full deck")
	}
}

func TestRestartRepeatsDeal(t *testing.T) {
	t.Parallel()
	l := Layouts()[0]
	g := NewGame(l, 42)
	first := slices.Clone(g.Faces)
	p, _ := g.Hint(0)
	if err := g.Remove(p[0], p[1]); err != nil {
		t.Fatal(err)
	}
	g.Restart()
	if !slices.Equal(first, g.Faces) || g.TilesLeft() != DeckSize || g.Moves() != 0 {
		t.Fatal("Restart did not restore the same deal")
	}
	if slices.Equal(first, NewGame(l, 43).Faces) {
		t.Fatal("different seeds gave the same deal")
	}
}

func TestDrawOrderBackToFront(t *testing.T) {
	t.Parallel()
	b := NewBoard(Layouts()[0])
	order := b.DrawOrder()
	if len(order) != DeckSize {
		t.Fatalf("draw order has %d entries", len(order))
	}
	pos := b.Layout.Positions
	for k := 1; k < len(order); k++ {
		if pos[order[k-1]].Z > pos[order[k]].Z {
			t.Fatalf("draw order puts layer %d before layer %d",
				pos[order[k-1]].Z, pos[order[k]].Z)
		}
	}
}

// A layout must hold whole pairs and no more tiles than the deck: an odd
// count would leave one tile that can never be cleared.
func TestNewGameRejectsUnpairableLayouts(t *testing.T) {
	t.Parallel()
	for _, n := range []int{1, 3, DeckSize + 2} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("NewGame on %d positions did not panic", n)
				}
			}()
			NewGame(row(n), 1)
		}()
	}
	for _, n := range []int{2, 4} {
		if g := NewGame(row(n), 1); g.TilesLeft() != n {
			t.Errorf("NewGame on %d positions: %d tiles left", n, g.TilesLeft())
		}
	}
}
