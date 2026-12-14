package main

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// dragged returns an app that holds one waste card, grabbed at
// (offX, offY) inside the card.
func dragged(g *Game, offX, offY float32) *App {
	return &App{
		Game:        g,
		DragActive:  true,
		DragSource:  DragSource{Type: SourceWaste},
		DragCards:   []Card{g.Waste[len(g.Waste)-1]},
		DragOffsetX: offX,
		DragOffsetY: offY,
	}
}

// drop releases the drag with the card's top-left corner at (x, y).
func drop(app *App, x, y float32) {
	dropCards(app, x+app.DragOffsetX, y+app.DragOffsetY)
}

func TestDropByCardPosition(t *testing.T) {
	cases := []struct {
		name       string
		offX       float32
		x          float32
		valid      []int // columns that accept the card
		wantColumn int   // -1: the card stays in the waste
	}{
		{"cursor left of column", 2, colX(2) - 30, []int{2}, 2},
		{"cursor right of column", 70, colX(2) + 30, []int{2}, 2},
		{"larger overlap wins", 2, colX(2) + 60, []int{2, 3}, 3},
		{"falls back to the other column", 36, colX(2) + 60, []int{2}, 2},
		{"no overlap with a valid column", 36, colX(4), []int{2}, -1},
	}
	for _, tc := range cases {
		g := &Game{DrawMode: DrawOne}
		g.Waste = []Card{up(Hearts, 8)}
		for _, col := range tc.valid {
			g.Tableau[col] = []Card{up(Spades, 9)}
		}
		drop(dragged(g, tc.offX, 10), tc.x, tableauTopY+40)
		got := -1
		for col := range 7 {
			if n := len(g.Tableau[col]); n > 0 && g.Tableau[col][n-1].Rank == 8 {
				got = col
			}
		}
		if got != tc.wantColumn {
			t.Errorf("%s: column = %d, want %d", tc.name, got, tc.wantColumn)
		}
	}
}

func TestDropOnFoundationByCardPosition(t *testing.T) {
	x := colX(int(Hearts) + 3)
	cases := []struct {
		name       string
		offX, offY float32
		x, y       float32
	}{
		{"cursor beside the slot", 2, 10, x - 30, boardTopY},
		{"cursor below the top row", 36, 95, x, boardTopY + 40},
	}
	for _, tc := range cases {
		g := &Game{DrawMode: DrawOne, Waste: []Card{up(Hearts, 1)}}
		drop(dragged(g, tc.offX, tc.offY), tc.x, tc.y)
		if len(g.Foundation[Hearts]) != 1 {
			t.Errorf("%s: ace not on the foundation", tc.name)
		}
	}
}

// Drop targets use colX in window coordinates, so the board must
// draw its cards there.
func TestBoardUsesWindowCoordinates(t *testing.T) {
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State:  &App{Game: deadGame(), Screen: ScreenPlaying},
		Width:  640,
		Height: 740,
	})
	root := w.TestRender(mainView)
	var found bool
	var walk func(l *gui.Layout)
	walk = func(l *gui.Layout) {
		s := l.Shape
		if s.Width == cardW && s.X == colX(0) && s.Y == tableauTopY {
			found = true
		}
		for i := range l.Children {
			walk(&l.Children[i])
		}
	}
	walk(root)
	if !found {
		t.Errorf("no card at (%v, %v)", colX(0), tableauTopY)
	}
}

// The drop test reads the card position from the mouse and the grab
// offset, so the ghost must draw its card exactly there.
func TestDragGhostDrawsAtDropPosition(t *testing.T) {
	g := deadGame()
	g.Waste = []Card{up(Hearts, 8)}
	app := dragged(g, 10, 20)
	app.Screen = ScreenPlaying
	app.DragMouseX, app.DragMouseY = 410, 520
	w := gui.NewTestWindow(t, gui.WindowCfg{State: app, Width: 640, Height: 740})
	root := w.TestRender(mainView)
	var found bool
	var walk func(l *gui.Layout)
	walk = func(l *gui.Layout) {
		s := l.Shape
		// The color separates the card face from the ghost wrapper,
		// which has the same size.
		if s.Color == colorCardWhite && s.X == 400 && s.Y == 500 {
			found = true
		}
		for i := range l.Children {
			walk(&l.Children[i])
		}
	}
	walk(root)
	if !found {
		t.Error("no ghost card at (400, 500)")
	}
}

// A verdict or a new deal can arrive while the mouse holds a card.
// The release must then move nothing.
func TestDropAfterDragEnded(t *testing.T) {
	cases := []struct {
		name  string
		end   func(app *App)
		state GameState
	}{
		{"lost", func(app *App) { app.Game.State = StateLost }, StateLost},
		{"canceled", func(app *App) { app.DragActive = false }, StatePlaying},
	}
	for _, tc := range cases {
		g := &Game{DrawMode: DrawOne, Waste: []Card{up(Hearts, 8)}}
		g.Tableau[2] = []Card{up(Spades, 9)}
		app := dragged(g, 10, 10)
		tc.end(app)
		drop(app, colX(2), tableauTopY)
		if len(g.Waste) != 1 || g.State != tc.state {
			t.Errorf("%s: waste = %d, state = %d, want 1, %d",
				tc.name, len(g.Waste), g.State, tc.state)
		}
	}
}

// N deals a new game, so the held cards no longer exist.
func TestNewGameCancelsDrag(t *testing.T) {
	app := &App{Game: NewGame(DrawOne, nil), Screen: ScreenPlaying, DragActive: true}
	w := gui.NewTestWindow(t, gui.WindowCfg{State: app})
	handleEvent(&gui.Event{Type: gui.EventKeyDown, KeyCode: gui.KeyN}, w)
	if app.DragActive {
		t.Error("drag still active after a new deal")
	}
}
