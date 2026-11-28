package main

import (
	"os"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/examples/mahjong/engine"
	"github.com/go-gui-org/go-gui/gui"
)

// TestMain sets the theme once. gui.SetTheme writes package state, so a call
// inside parallel tests races with the layout that reads it.
func TestMain(m *testing.M) {
	gui.SetTheme(gui.ThemeDark)
	os.Exit(m.Run())
}

// testWindow renders the game for a fixed deal.
func testWindow(t *testing.T) (*gui.Window, *App) {
	t.Helper()
	app := newApp(7)
	w := gui.NewTestWindow(t, gui.WindowCfg{State: app, Width: 1180, Height: 780})
	// Hold the window clock: the fade and the flash then last until a
	// test steps it, however slow the machine is.
	w.TestStep(0)
	w.TestRender(mainView)
	return w, app
}

// click clicks the widget whose leaf ID is leaf and re-renders.
func click(t *testing.T, w *gui.Window, leaf string) {
	t.Helper()
	ids := w.ResolveID(leaf)
	if len(ids) != 1 {
		t.Fatalf("ResolveID(%q) = %v, want one", leaf, ids)
	}
	if err := w.TestClick(ids[0]); err != nil {
		t.Fatalf("TestClick(%q): %v", ids[0], err)
	}
	w.TestRender(mainView)
}

func tileID(i int) string { return gui.ScopeIDN("tile", "", i) }

func TestClickMatchingPairRemovesIt(t *testing.T) {
	t.Parallel()
	w, app := testWindow(t)
	pair, ok := app.Game.Hint(0)
	if !ok {
		t.Fatal("fresh deal has no moves")
	}
	click(t, w, tileID(pair[0]))
	if app.Game.Selected != pair[0] {
		t.Fatalf("Selected = %d, want %d", app.Game.Selected, pair[0])
	}
	click(t, w, tileID(pair[1]))
	if app.Game.Moves() != 1 || app.Game.TilesLeft() != engine.DeckSize-2 {
		t.Fatalf("moves %d, left %d after a match", app.Game.Moves(), app.Game.TilesLeft())
	}
	if len(app.Ghosts) != 2 {
		t.Fatalf("%d fading ghosts, want 2", len(app.Ghosts))
	}

	w.TestStep(fadeDuration)
	if len(app.Ghosts) != 0 {
		t.Fatalf("%d ghosts after the fade time", len(app.Ghosts))
	}

	click(t, w, "undo")
	if app.Game.Moves() != 0 || app.Game.TilesLeft() != engine.DeckSize {
		t.Fatalf("undo: moves %d, left %d", app.Game.Moves(), app.Game.TilesLeft())
	}
}

func TestClickBlockedTileIsRefused(t *testing.T) {
	t.Parallel()
	w, app := testWindow(t)
	// A covered tile is hidden from the pointer, so pick one with nothing
	// on top that is blocked on both sides.
	blocked := -1
	for i := range app.Game.Live {
		if !app.Game.Free(i) && !app.Game.Board.Covered(i, app.Game.Live) {
			blocked = i
			break
		}
	}
	click(t, w, tileID(blocked))
	if app.Game.Selected != -1 {
		t.Fatalf("blocked tile %d became selected", blocked)
	}
	if app.Flash != blocked || !app.MessageBad {
		t.Fatalf("no feedback: flash %d bad %v", app.Flash, app.MessageBad)
	}
	w.TestStep(flashDuration)
	if app.Flash != -1 {
		t.Fatalf("flash %d still on after the flash time", app.Flash)
	}
}

func TestHintButtonMarksAPair(t *testing.T) {
	t.Parallel()
	w, app := testWindow(t)
	click(t, w, "hint")
	if !app.HintOn {
		t.Fatal("hint not shown")
	}
	a, b := app.HintPair[0], app.HintPair[1]
	if !app.Game.Free(a) || !app.Game.Free(b) ||
		!engine.Matches(app.Game.Faces[a], app.Game.Faces[b]) {
		t.Fatalf("hint %v is not a legal pair", app.HintPair)
	}
}

func TestLayoutButtonsSwitchLayout(t *testing.T) {
	t.Parallel()
	w, app := testWindow(t)
	for i, l := range app.Layouts {
		click(t, w, gui.ScopeIDN("layout", "", i))
		if app.LayoutIdx != i || app.Game.Layout().Name != l.Name {
			t.Fatalf("layout button %d: got %q", i, app.Game.Layout().Name)
		}
		if app.Game.TilesLeft() != engine.DeckSize {
			t.Fatalf("%s: %d tiles", l.Name, app.Game.TilesLeft())
		}
	}
}

func TestRestartKeepsDeal(t *testing.T) {
	t.Parallel()
	w, app := testWindow(t)
	before := append([]engine.Face(nil), app.Game.Faces...)
	pair, _ := app.Game.Hint(0)
	click(t, w, tileID(pair[0]))
	click(t, w, tileID(pair[1]))
	click(t, w, "restart")
	if app.Game.TilesLeft() != engine.DeckSize {
		t.Fatal("restart did not restore the board")
	}
	for i := range before {
		if before[i] != app.Game.Faces[i] {
			t.Fatal("restart changed the deal")
		}
	}
}

func TestKeyboardShortcuts(t *testing.T) {
	t.Parallel()
	app := newApp(7)
	w := gui.NewTestWindow(t, gui.WindowCfg{State: app, Width: 1180, Height: 780})
	key := func(k gui.KeyCode, mods gui.Modifier) {
		handleEvent(&gui.Event{Type: gui.EventKeyDown, KeyCode: k, Modifiers: mods}, w)
	}
	key(gui.KeyH, 0)
	if !app.HintOn {
		t.Fatal("H: no hint")
	}
	pair := app.HintPair
	app.Game.Select(pair[0])
	app.Game.Select(pair[1])
	key(gui.KeyZ, 0) // plain Z is not undo
	if app.Game.Moves() != 1 {
		t.Fatal("plain Z undid a move")
	}
	key(gui.KeyZ, gui.ModSuper)
	if app.Game.Moves() != 0 {
		t.Fatal("Cmd+Z did not undo")
	}
	key(gui.Key3, 0)
	if app.LayoutIdx != 2 {
		t.Fatalf("3: layout %d", app.LayoutIdx)
	}
	key(gui.KeyF, 0)
	if app.ShowFree {
		t.Fatal("F did not toggle shading")
	}
	key(gui.KeyS, 0) // not stuck: refused with a message
	if app.Game.Shuffles != 0 || !app.MessageBad {
		t.Fatal("S shuffled a board that has moves")
	}
}

func TestStuckBannerAndShuffle(t *testing.T) {
	t.Parallel()
	w, app := testWindow(t)
	// Play the hint until stuck or won; a solvable deal played greedily
	// often ends stuck. Then the shuffle button must be enabled and work.
	for app.Game.Status() == engine.StatusPlaying {
		p, _ := app.Game.Hint(0)
		app.Game.Select(p[0])
		app.Game.Select(p[1])
	}
	w.TestRender(mainView)
	if app.Game.Status() == engine.StatusWon {
		t.Fatal("greedy play won deal 7; pick a seed that ends stuck")
	}
	if len(w.ResolveID("banner")) != 1 {
		t.Fatal("no stuck banner")
	}
	click(t, w, "shuffle")
	if app.Game.Shuffles != 1 {
		t.Fatal("shuffle button did nothing")
	}
}

func TestAtlasViewRenders(t *testing.T) {
	t.Parallel()
	w := gui.NewTestWindow(t, gui.WindowCfg{State: newApp(1), Width: 900, Height: 700})
	w.TestRender(atlasView)
}

// At the minimum window size the atlas grid is taller than the window,
// so the view scrolls vertically to reach every row.
func TestAtlasViewScrolls(t *testing.T) {
	t.Parallel()
	w := gui.NewTestWindow(t, gui.WindowCfg{State: newApp(1), Width: 820, Height: 560})
	l := findTile(w.TestRender(atlasView), "atlas")
	if l == nil {
		t.Fatal("no atlas scroll container")
	}
	if l.Shape.ScrollMode != gui.ScrollVerticalOnly {
		t.Fatalf("atlas ScrollMode = %v, want vertical only", l.Shape.ScrollMode)
	}
	// Children[0] is the wrapped grid; the scroll container adds its
	// scrollbars after it.
	if len(l.Children) == 0 {
		t.Fatal("atlas has no grid")
	}
	if grid, box := l.Children[0].Shape.Height, l.Shape.Height; grid <= box {
		t.Fatalf("grid %v px fits the %v px window; the test no longer shows the overflow", grid, box)
	}
}

func TestClock(t *testing.T) {
	t.Parallel()
	for secs, want := range map[int]string{0: "0:00", 9: "0:09", 61: "1:01", 600: "10:00"} {
		if got := clock(secs); got != want {
			t.Errorf("clock(%d) = %q, want %q", secs, got, want)
		}
	}
}

// findTile returns the arranged layout of the tile with leaf ID id.
func findTile(l *gui.Layout, id string) *gui.Layout {
	if l.Shape != nil && l.Shape.ID == id {
		return l
	}
	for k := range l.Children {
		if found := findTile(&l.Children[k], id); found != nil {
			return found
		}
	}
	return nil
}

// The selection ring is drawn over the face, so it must not move or
// shrink the face art. A thick border on the face box itself shrank its
// content box while the SVG kept its fixed size, and the art slid right.
func TestSelectionRingKeepsFaceArtInPlace(t *testing.T) {
	t.Parallel()
	w, app := testWindow(t)
	pair, ok := app.Game.Hint(0)
	if !ok {
		t.Fatal("fresh deal has no moves")
	}
	id := tileID(pair[0])
	art := func() gui.Shape {
		tile := findTile(w.TestRender(mainView), id)
		if tile == nil {
			t.Fatalf("no tile %s in the layout", id)
		}
		face := tile.Children[2] // back slab, side slab, face
		return *face.Children[0].Shape
	}
	before := art()
	click(t, w, id)
	if app.Game.Selected != pair[0] {
		t.Fatalf("Selected = %d, want %d", app.Game.Selected, pair[0])
	}
	after := art()
	if before.X != after.X || before.Y != after.Y ||
		before.Width != after.Width || before.Height != after.Height {
		t.Fatalf("face art moved on select: %v,%v %vx%v -> %v,%v %vx%v",
			before.X, before.Y, before.Width, before.Height,
			after.X, after.Y, after.Width, after.Height)
	}
}

// clickableTiles counts the tiles that take clicks in the last frame.
func clickableTiles(w *gui.Window, n int) int {
	count := 0
	for i := range n {
		if len(w.ResolveID(tileID(i))) == 1 {
			count++
		}
	}
	return count
}

// A new game builds the board tile by tile. Tiles and hints wait until
// every tile has landed, when the deal time is over.
func TestNewGameDealsTilesIn(t *testing.T) {
	t.Parallel()
	w, app := testWindow(t)
	n := len(app.Game.Live)
	click(t, w, "new")
	if !app.Dealing {
		t.Fatal("New did not start the deal animation")
	}
	if got := clickableTiles(w, n); got != 0 {
		t.Fatalf("%d tiles clickable at the deal start, want 0", got)
	}
	w.TestStep(dealDuration / 2)
	w.TestRender(mainView)
	// The rules count tiles not drawn yet, so a landed tile can be
	// blocked by one still to come: the board takes no clicks until the
	// whole deal has landed.
	if got := clickableTiles(w, n); got != 0 {
		t.Fatalf("%d of %d tiles clickable mid-deal, want 0", got, n)
	}
	handleEvent(&gui.Event{Type: gui.EventKeyDown, KeyCode: gui.KeyH}, w)
	if app.HintOn || app.HintN != 0 {
		t.Fatal("H showed a hint mid-deal, on tiles that may not be drawn yet")
	}
	w.TestStep(dealDuration / 2)
	w.TestRender(mainView)
	if app.Dealing {
		t.Fatal("deal still running after dealDuration")
	}
	if got := clickableTiles(w, n); got != n {
		t.Fatalf("%d of %d tiles clickable after the deal", got, n)
	}
}

// Restart replays the same deal in place: no animation.
func TestRestartDoesNotAnimate(t *testing.T) {
	t.Parallel()
	w, app := testWindow(t)
	click(t, w, "restart")
	if app.Dealing {
		t.Fatal("Restart started the deal animation")
	}
}

// Restart during a deal ends it: the whole board shows and takes clicks
// at once, instead of staying hidden until the old deal's end.
func TestRestartMidDealShowsBoard(t *testing.T) {
	t.Parallel()
	w, app := testWindow(t)
	n := len(app.Game.Live)
	click(t, w, "new")
	w.TestStep(dealDuration / 2)
	w.TestRender(mainView)
	click(t, w, "restart")
	if app.Dealing {
		t.Fatal("Restart left the deal running")
	}
	if got := clickableTiles(w, n); got != n {
		t.Fatalf("%d of %d tiles clickable after Restart mid-deal", got, n)
	}
}

// Every path that makes a new board starts the deal: the N key, the
// layout keys and the layout picker, as well as the New button.
func TestEveryNewBoardPathDeals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		act  func(*testing.T, *gui.Window)
	}{
		{"key N", func(_ *testing.T, w *gui.Window) {
			handleEvent(&gui.Event{Type: gui.EventKeyDown, KeyCode: gui.KeyN}, w)
		}},
		{"key 2", func(_ *testing.T, w *gui.Window) {
			handleEvent(&gui.Event{Type: gui.EventKeyDown, KeyCode: gui.Key2}, w)
		}},
		{"layout picker", func(t *testing.T, w *gui.Window) {
			click(t, w, gui.ScopeIDN("layout", "", 1))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w, app := testWindow(t)
			tc.act(t, w)
			if !app.Dealing {
				t.Fatalf("%s did not start the deal animation", tc.name)
			}
		})
	}
}

// A removed pair fades out as ghosts that take no clicks, from the fade's
// first frame on. That frame has alpha 1, and a ghost was once told apart
// by alpha < 1, so the removed tiles kept their IDs for one frame.
func TestRemovedPairTakesNoClicks(t *testing.T) {
	t.Parallel()
	w, app := testWindow(t)
	pair, ok := app.Game.Hint(0)
	if !ok {
		t.Fatal("fresh deal has no moves")
	}
	click(t, w, tileID(pair[0]))
	click(t, w, tileID(pair[1]))
	if len(app.Ghosts) != 2 {
		t.Fatalf("%d ghosts, want 2", len(app.Ghosts))
	}
	for _, i := range pair {
		if ids := w.ResolveID(tileID(i)); len(ids) != 0 {
			t.Fatalf("removed tile %d still takes clicks: %v", i, ids)
		}
	}
}

// The clock does not run during the deal: the board takes no clicks
// then, so that time is not the player's.
func TestClockWaitsForDeal(t *testing.T) {
	t.Parallel()
	w, app := testWindow(t)
	app.Dealing = true
	tick(nil, w)
	if app.ElapsedSecs != 0 {
		t.Fatalf("clock = %d s during the deal, want 0", app.ElapsedSecs)
	}
	app.Dealing = false
	tick(nil, w)
	if app.ElapsedSecs != 1 {
		t.Fatalf("clock = %d s after the deal, want 1", app.ElapsedSecs)
	}
}

// winWindow renders a two-tile board with a matching pair, so two
// clicks win the game.
func winWindow(t *testing.T) (*gui.Window, *App) {
	t.Helper()
	w, app := testWindow(t)
	l := engine.NewLayout("Pair", []engine.Run{{Z: 0, Y: 0, X: 0, N: 2}})
	app.Game = engine.NewGame(l, 1)
	app.Game.Faces[0], app.Game.Faces[1] = engine.Man1, engine.Man1
	w.TestRender(mainView)
	return w, app
}

// Winning shows the "You Win!" banner over the board and fires
// fireworks for fireworksDuration. The banner stays until a new game;
// Play again deals one.
func TestWinCelebrates(t *testing.T) {
	t.Parallel()
	w, app := winWindow(t)
	click(t, w, tileID(0))
	click(t, w, tileID(1))
	if app.Game.Status() != engine.StatusWon {
		t.Fatalf("status = %v, want won", app.Game.Status())
	}
	for _, id := range []string{"win-banner", "fireworks", "play-again"} {
		if len(w.ResolveID(id)) != 1 {
			t.Fatalf("no %s after the win", id)
		}
	}
	if !w.HasAnimation(animWin) {
		t.Fatal("no fireworks animation after the win")
	}
	w.TestStep(fireworksDuration + burstRise + burstLife)
	w.TestRender(mainView)
	if w.HasAnimation(animWin) {
		t.Fatal("fireworks still running after their time")
	}
	if len(w.ResolveID("win-banner")) != 1 {
		t.Fatal("banner gone after the fireworks; it stays until a new game")
	}
	click(t, w, "play-again")
	if app.Game.Status() != engine.StatusPlaying || !app.Dealing {
		t.Fatalf("Play again: status %v dealing %v", app.Game.Status(), app.Dealing)
	}
	if len(w.ResolveID("win-banner")) != 0 {
		t.Fatal("banner still shown in the new game")
	}
}

// Undo after a win takes the celebration away with the win.
func TestUndoAfterWinEndsCelebration(t *testing.T) {
	t.Parallel()
	w, app := winWindow(t)
	click(t, w, tileID(0))
	click(t, w, tileID(1))
	click(t, w, "undo")
	// An Animate fires once more than its Delay has passed, so step two
	// frames for the fireworks to see the undo and stop.
	w.TestStep(2 * frameDelay)
	w.TestRender(mainView)
	if app.Game.Status() != engine.StatusPlaying {
		t.Fatalf("status = %v after undo", app.Game.Status())
	}
	if len(w.ResolveID("win-banner")) != 0 {
		t.Fatal("banner still shown after undoing the win")
	}
	if w.HasAnimation(animWin) {
		t.Fatal("fireworks animation still running after undoing the win")
	}
}

// The fireworks are a pure function of the time since the win, so a
// frame can be drawn at any instant. They show sparks while bursting
// and nothing once done.
func TestFireworksSparks(t *testing.T) {
	t.Parallel()
	if n := fireworkSparks(burstRise+burstLife/3, 800, 600, nil); n == 0 {
		t.Fatal("no sparks during the first burst")
	}
	if n := fireworkSparks(fireworksDuration+burstRise+burstLife, 800, 600, nil); n != 0 {
		t.Fatalf("%d sparks after the show", n)
	}
}

// Once the show is over the fireworks canvas keeps one version, so later
// frames (a hover, the clock) reuse it instead of drawing an empty
// canvas again.
func TestFireworksVersionStopsAfterShow(t *testing.T) {
	t.Parallel()
	if fireworksVersion(0) == fireworksVersion(fireworksEnd/2) {
		t.Fatal("version does not move during the show")
	}
	if a, b := fireworksVersion(fireworksEnd), fireworksVersion(fireworksEnd+time.Minute); a != b {
		t.Fatalf("version moves after the show: %d then %d", a, b)
	}
}
