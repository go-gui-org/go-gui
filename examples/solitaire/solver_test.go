package main

import (
	"context"
	"fmt"
	"math/rand/v2"
	"runtime/debug"
	"slices"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
)

func up(s Suit, r int) Card   { return Card{Suit: s, Rank: r, FaceUp: true} }
func down(s Suit, r int) Card { return Card{Suit: s, Rank: r} }

// deadGame returns a position with no useful move: every column holds a
// black 9 on a hidden card, and stock and waste are empty.
func deadGame() *Game {
	g := &Game{DrawMode: DrawOne}
	for col := range 7 {
		g.Tableau[col] = []Card{down(Hearts, 2), up(Spades, 9)}
	}
	return g
}

// shuffleGame is dead, but a red 8 can move between the black 9s
// forever.
func shuffleGame() *Game {
	g := deadGame()
	g.Tableau[0] = []Card{down(Hearts, 2), up(Spades, 9), up(Hearts, 8)}
	return g
}

func TestSolve(t *testing.T) {
	won := &Game{DrawMode: DrawOne}
	won.Tableau[0] = []Card{down(Spades, 2), up(Spades, 1)}
	won.Stock = []Card{down(Spades, 3)}

	// Draw three never brings the ace to the top.
	buried := &Game{DrawMode: DrawThree}
	buried.Stock = []Card{down(Clubs, 4), down(Clubs, 5), down(Spades, 1)}
	buried.Tableau[0] = []Card{down(Spades, 2), up(Hearts, 9)}

	cases := []struct {
		name  string
		g     *Game
		limit int
		want  Verdict
	}{
		{"no moves", deadGame(), solveLimit, Unwinnable},
		{"moves remain but dead", shuffleGame(), solveLimit, Unwinnable},
		{"winnable", won, solveLimit, Winnable},
		{"draw three buries the ace", buried, solveLimit, Unwinnable},
		{"limit reached", NewGame(DrawOne, &fixedRNG{vals: []int{0}}), 1, Unknown},
	}
	for _, tc := range cases {
		if got := Solve(context.Background(), tc.g, tc.limit); got != tc.want {
			t.Errorf("%s: verdict = %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestSolveCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := Solve(ctx, NewGame(DrawOne, nil), solveLimit); got != Unknown {
		t.Errorf("verdict = %d, want Unknown", got)
	}
}

// bruteWinnable searches with the Game move methods only, with no
// shortcut or pruning. It is the reference for Solve.
func bruteWinnable(g *Game, total int, seen map[string]bool) bool {
	if g.TotalFoundationCards() == total {
		return true
	}
	key := fmt.Sprint(g.Tableau, g.Foundation, g.Stock, g.Waste)
	if seen[key] {
		return false
	}
	seen[key] = true
	try := func(move func(n *Game) bool) bool {
		n := cloneGame(g)
		return move(n) && bruteWinnable(n, total, seen)
	}
	if try(func(n *Game) bool { n.Draw(); return true }) ||
		try((*Game).MoveWasteToFoundation) {
		return true
	}
	for a := range 7 {
		if try(func(n *Game) bool { return n.MoveWasteToTableau(a) }) ||
			try(func(n *Game) bool { return n.MoveTableauToFoundation(a) }) {
			return true
		}
		for i := range g.Tableau[a] {
			for b := range 7 {
				if a != b && try(func(n *Game) bool {
					return n.MoveTableauToTableau(a, i, b)
				}) {
					return true
				}
			}
		}
		for s := Spades; s <= Clubs; s++ {
			if try(func(n *Game) bool { return n.MoveFoundationToTableau(s, a) }) {
				return true
			}
		}
	}
	return false
}

func cloneGame(g *Game) *Game {
	n := *g
	for i := range n.Tableau {
		n.Tableau[i] = slices.Clone(g.Tableau[i])
	}
	for i := range n.Foundation {
		n.Foundation[i] = slices.Clone(g.Foundation[i])
	}
	n.Stock, n.Waste = slices.Clone(g.Stock), slices.Clone(g.Waste)
	return &n
}

// Small deals (A to 4) make a complete reference search possible.
func TestSolveMatchesBruteForce(t *testing.T) {
	const ranks = 4
	rng := rand.New(rand.NewPCG(1, 2))
	counts := map[Verdict]int{}
	for deal := range 120 {
		var deck []Card
		for s := Spades; s <= Clubs; s++ {
			for r := 1; r <= ranks; r++ {
				deck = append(deck, Card{Suit: s, Rank: r})
			}
		}
		rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
		g := &Game{DrawMode: DrawOne}
		if deal%2 == 1 {
			g.DrawMode = DrawThree
		}
		// Three columns of three cards; the rest is the stock.
		for col := range 3 {
			g.Tableau[col] = slices.Clone(deck[col*3 : col*3+3])
			g.Tableau[col][2].FaceUp = true
		}
		g.Stock = slices.Clone(deck[9:])
		want := Unwinnable
		if bruteWinnable(cloneGame(g), len(deck), map[string]bool{}) {
			want = Winnable
		}
		counts[want]++
		if got := Solve(context.Background(), g, solveLimit); got != want {
			t.Fatalf("deal %d: verdict = %d, want %d: %+v", deal, got, want, g)
		}
	}
	// Both verdicts must occur, or the comparison proves little.
	if counts[Winnable] == 0 || counts[Unwinnable] == 0 {
		t.Fatalf("verdict counts = %v", counts)
	}
	t.Log(counts)
}

// analyzeAndWait runs one check and applies its result.
func analyzeAndWait(t *testing.T, app *App) *gui.Window {
	t.Helper()
	w := gui.NewTestWindow(t, gui.WindowCfg{State: app, Width: 640, Height: 740})
	w.TestRender(mainView)
	app.analyze(w)
	for deadline := time.Now().Add(5 * time.Second); app.Game.State == StatePlaying; {
		if time.Now().After(deadline) {
			t.Fatal("no verdict")
		}
		w.TestStep(time.Millisecond)
	}
	return w
}

func TestAnalyzeShowsLoss(t *testing.T) {
	app := &App{Game: shuffleGame(), Screen: ScreenPlaying}
	analyzeAndWait(t, app)
	if app.Game.State != StateLost {
		t.Errorf("state = %d, want StateLost", app.Game.State)
	}
}

// A verdict for an old position must not end the current one.
func TestStaleVerdictIgnored(t *testing.T) {
	g := shuffleGame()
	g.Stock = []Card{down(Clubs, 4)}
	rev := g.rev
	g.Draw()
	applyVerdict(g, rev, Unwinnable)
	if g.State != StatePlaying {
		t.Errorf("state = %d, want StatePlaying", g.State)
	}
}

// The overlay covers a board that can still have moves, so it must
// stop clicks.
func TestLoseOverlayBlocksClicks(t *testing.T) {
	g := shuffleGame()
	g.Stock = []Card{down(Clubs, 4)}
	g.State = StateLost
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State:  &App{Game: g, Screen: ScreenPlaying},
		Width:  640,
		Height: 740,
	})
	w.TestRender(mainView)
	w.EventFn(&gui.Event{
		Type:        gui.EventMouseDown,
		MouseButton: gui.MouseLeft,
		MouseX:      colX(0) + 10,
		MouseY:      boardTopY + 10,
	})
	if len(g.Stock) != 1 {
		t.Error("click reached the stock under the overlay")
	}
}

// Each level of the search holds several positions on the stack, so
// a path with no cap can overflow it and end the process.
func TestSolveDepthCap(t *testing.T) {
	// The dead red 8 shuffle needs more than three levels to search.
	p := newPosition(shuffleGame())
	s := newSolver(context.Background(), 1, solveLimit)
	s.maxDepth = 3
	if got := s.verdict(p); got != Unknown {
		t.Errorf("verdict = %d, want Unknown", got)
	}
	if s.deepest > s.maxDepth {
		t.Errorf("depth = %d, cap = %d", s.deepest, s.maxDepth)
	}
}

// Real deals build long paths. The search must stay under the cap
// and inside a stack far below the Go limit.
func TestSolveStackBounded(t *testing.T) {
	defer debug.SetMaxStack(debug.SetMaxStack(64 << 20))
	for seed := range 3 {
		g := NewGame(DrawThree, rand.New(rand.NewPCG(uint64(seed), 9)))
		s := newSolver(context.Background(), 3, 100_000)
		s.verdict(newPosition(g))
		if s.deepest > maxSearchDepth {
			t.Errorf("seed %d: depth = %d", seed, s.deepest)
		}
	}
}

// A draw with no card to draw leaves the position as it was. A new
// rev would discard its verdict and start the same search again.
func TestEmptyDrawKeepsPosition(t *testing.T) {
	g := shuffleGame()
	rev := g.rev
	g.Draw()
	if g.rev != rev {
		t.Errorf("rev = %d, want %d", g.rev, rev)
	}
}
