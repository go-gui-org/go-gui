// This example demonstrates a complete Mahjong Solitaire game with SVG tile art, layouts, undo and hints.
// Mahjong example — single-player Mahjong Solitaire. Tiles come from one
// SVG atlas built from public-domain art. The board shape is data
// (engine.Layouts), the rules live in the GUI-free engine package, and
// this package only draws the game and turns clicks and keys into engine
// calls.
package main

import (
	"flag"
	"log"
	"math/rand/v2"
	"os"
	"time"

	"github.com/go-gui-org/go-gui/examples/mahjong/engine"
	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
	"github.com/go-gui-org/go-gui/gui/backend/soft"
)

// Animation ids.
const (
	animTimer = "mahjong-timer"
	animFade  = "mahjong-fade"
	animFlash = "mahjong-flash"
	animDeal  = "mahjong-deal"
)

// Timings. All are short and none blocks input: the engine removes a
// pair at once, and the fade only draws a ghost where it was.
const (
	fadeDuration  = 180 * time.Millisecond
	flashDuration = 450 * time.Millisecond
	frameDelay    = 16 * time.Millisecond
	// dealDuration is the whole build of a new board; each tile drops
	// for dropDuration, and the starts are spread over the rest.
	dealDuration = 1200 * time.Millisecond
	dropDuration = 240 * time.Millisecond
)

// ghost is a removed tile still fading out. It is drawn with no click
// handler, so it never takes a click meant for the tile below it.
type ghost struct {
	index int
	face  engine.Face
}

// App holds all mutable application state. Game rules are in Game; the
// rest is presentation: hint, feedback flash, fade and the clock.
type App struct {
	Layouts []*engine.Layout
	Game    *engine.Game

	// Message is the status line under the counters; MessageBad colours
	// it as an error.
	Message    string
	FadeStart  time.Time
	FlashStart time.Time
	DealStart  time.Time
	// WinStart is when the last pair went; the celebration runs from it.
	WinStart time.Time
	Ghosts   []ghost

	// HintPair is shown while HintOn. HintN steps through the available
	// pairs on repeated requests.
	HintPair [2]int
	HintN    int

	// Flash is the tile that just refused a click, or -1.
	Flash int

	LayoutIdx   int
	ElapsedSecs int

	HintOn     bool
	MessageBad bool
	ShowFree   bool
	// DealPending asks for the deal animation: set by the actions that
	// make a new board, and turned into a running animation by
	// startPendingDeal, which has the window. Dealing is true while it
	// runs.
	DealPending bool
	Dealing     bool
}

// state is the typed state accessor for this window.
func state(w *gui.Window) *App {
	return gui.State[App](w)
}

// newApp builds the start state: the first layout, dealt from seed.
func newApp(seed uint64) *App {
	app := &App{Layouts: engine.Layouts(), Flash: -1, ShowFree: true}
	app.Game = engine.NewGame(app.Layouts[0], seed)
	return app
}

func main() {
	screenshot := flag.String("screenshot", "", "write screenshot and exit")
	layout := flag.Int("layout", 0, "start layout: 0 Turtle, 1 Fortress, 2 Pyramid")
	seed := flag.Uint64("seed", 0, "deal seed (0 picks a random one)")
	atlas := flag.Bool("atlas", false, "show every atlas symbol instead of the game")
	flag.Parse()

	gui.SetTheme(gui.ThemeDark)
	s := *seed
	if s == 0 {
		s = rand.Uint64()
	}
	app := newApp(s)
	if *layout > 0 && *layout < len(app.Layouts) {
		app.LayoutIdx = *layout
		app.Game = engine.NewGame(app.Layouts[*layout], s)
	}

	// The first board builds in like every new game, except in a
	// screenshot, which shows the first frame and must show the board.
	app.DealPending = *screenshot == ""

	w := gui.NewWindow(gui.WindowCfg{
		State:     app,
		Title:     "Mahjong Solitaire",
		Width:     1180,
		Height:    780,
		MinWidth:  820,
		MinHeight: 560,
		OnInit: func(w *gui.Window) {
			if *atlas {
				w.SetView(atlasView)
				return
			}
			w.SetView(mainView)
			startPendingDeal(state(w), w)
			w.AnimationAdd(&gui.Animate{
				AnimID:   animTimer,
				Delay:    time.Second,
				Repeat:   true,
				Callback: tick,
			})
		},
		OnEvent: handleEvent,
	})

	if *screenshot != "" {
		if err := soft.RenderToPNG(w, 2, *screenshot); err != nil {
			log.Fatalf("screenshot: %v", err)
		}
		os.Exit(0)
	}
	backend.Run(w)
}

// tick advances the clock once a second while the game is in play. A
// won or stuck game keeps its time, and the deal, when the board takes
// no clicks, is not counted.
func tick(_ *gui.Animate, w *gui.Window) {
	app := state(w)
	if app.Dealing || app.Game.Status() != engine.StatusPlaying {
		return
	}
	app.ElapsedSecs++
}

// --- Actions ---
//
// Every action below is a thin wrapper over an engine call plus the
// presentation state it clears. Buttons and keys share them.

// clearFeedback drops the hint, flash and message.
func clearFeedback(app *App) {
	app.HintOn = false
	app.Flash = -1
	app.Message = ""
	app.MessageBad = false
}

// newGame deals a fresh board on the current layout.
func newGame(app *App) {
	app.Game = engine.NewGame(app.Layouts[app.LayoutIdx], rand.Uint64())
	resetPresentation(app)
	app.DealPending = true
}

// restartGame deals the same board again, at once: it also ends a deal
// animation that is still running, so the whole board shows and takes
// clicks.
func restartGame(app *App) {
	app.Game.Restart()
	resetPresentation(app)
	app.Dealing = false
	app.DealPending = false
}

// chooseLayout switches layout and deals a new game on it.
func chooseLayout(app *App, i int) {
	if i < 0 || i >= len(app.Layouts) {
		return
	}
	app.LayoutIdx = i
	newGame(app)
}

func resetPresentation(app *App) {
	clearFeedback(app)
	app.Ghosts = app.Ghosts[:0]
	app.ElapsedSecs = 0
	app.HintN = 0
}

// undo reverts the last move.
func undo(app *App) {
	clearFeedback(app)
	if !app.Game.Undo() {
		app.Message = "Nothing to undo."
		return
	}
	app.Ghosts = app.Ghosts[:0]
	app.Message = "Move undone."
}

// hint shows a free matching pair. Repeated requests step to the next.
func hint(app *App) {
	// The rules count tiles still to land, so a hint during the deal
	// could point at tiles not drawn yet.
	if app.Dealing {
		return
	}
	pair, ok := app.Game.Hint(app.HintN)
	clearFeedback(app)
	if !ok {
		app.Message = "No moves left. Shuffle, undo or start a new game."
		app.MessageBad = true
		return
	}
	app.HintN++
	app.HintPair = pair
	app.HintOn = true
	app.Game.Deselect()
}

// shuffle runs the shuffle assist. The engine refuses it unless the game
// is stuck, so it never changes a board that still has moves.
func shuffle(app *App) {
	clearFeedback(app)
	if err := app.Game.ShuffleRemaining(); err != nil {
		app.Message = "Shuffle is only for a board with no moves left."
		app.MessageBad = true
		return
	}
	app.Message = "Tiles shuffled. Undo puts them back."
}

// clickTile applies a tile click and starts the matching feedback.
func clickTile(app *App, w *gui.Window, i int) {
	sel := app.Game.Selected
	face := app.Game.Faces[i]
	r := app.Game.Select(i)
	if r != engine.ResultInvalid {
		app.HintOn = false
		app.Message = ""
		app.MessageBad = false
	}
	switch r {
	case engine.ResultMatched:
		app.HintN = 0
		startFade(app, w, ghost{sel, app.Game.Faces[sel]}, ghost{i, face})
		switch app.Game.Status() {
		case engine.StatusWon:
			app.Message = "Board cleared. You win!"
			startCelebration(app, w)
		case engine.StatusStuck:
			app.Message = "No moves left."
			app.MessageBad = true
		}
	case engine.ResultBlocked:
		app.Message = "That tile is blocked. A free tile has nothing on top and an open left or right side."
		app.MessageBad = true
		startFlash(app, w, i)
	case engine.ResultMismatch:
		app.Message = "Those tiles do not match."
		app.MessageBad = true
		startFlash(app, w, sel)
	}
}

// startFade draws the removed pair as fading ghosts for fadeDuration.
func startFade(app *App, w *gui.Window, gs ...ghost) {
	app.Ghosts = append(app.Ghosts[:0], gs...)
	app.FadeStart = w.Now() // nil-safe: wall clock without a window
	if w == nil {
		return
	}
	w.AnimationAdd(&gui.Animate{
		AnimID: animFade,
		Delay:  frameDelay,
		Repeat: true,
		Callback: func(_ *gui.Animate, w *gui.Window) {
			app := state(w)
			if w.Now().Sub(app.FadeStart) >= fadeDuration {
				app.Ghosts = app.Ghosts[:0]
				w.AnimationRemove(animFade)
			}
		},
	})
}

// startPendingDeal starts the deal animation if an action asked for one.
// The callers are the event entry points (buttons, keys, start-up), the
// places that hold the window.
func startPendingDeal(app *App, w *gui.Window) {
	if !app.DealPending {
		return
	}
	app.DealPending = false
	app.Dealing = true
	app.DealStart = w.Now()
	w.AnimationAdd(&gui.Animate{
		AnimID: animDeal,
		Delay:  frameDelay,
		Repeat: true,
		Callback: func(_ *gui.Animate, w *gui.Window) {
			app := state(w)
			// Restart ends a deal early by clearing Dealing.
			if !app.Dealing || w.Now().Sub(app.DealStart) >= dealDuration {
				app.Dealing = false
				w.AnimationRemove(animDeal)
			}
		},
	})
}

// startFlash marks tile i with the error colour for flashDuration.
func startFlash(app *App, w *gui.Window, i int) {
	app.Flash = i
	app.FlashStart = w.Now()
	if w == nil {
		return
	}
	// Check w.Now each frame, as the fade does, rather than a one-shot
	// Delay: a test that holds the window clock (TestStep) then decides
	// when the flash ends, not the machine's speed.
	w.AnimationAdd(&gui.Animate{
		AnimID: animFlash,
		Delay:  frameDelay,
		Repeat: true,
		Callback: func(_ *gui.Animate, w *gui.Window) {
			app := state(w)
			if w.Now().Sub(app.FlashStart) >= flashDuration {
				app.Flash = -1
				w.AnimationRemove(animFlash)
			}
		},
	})
}

// --- Keyboard ---

// handleEvent maps the keyboard shortcuts. Everything they do is also on
// a button.
func handleEvent(e *gui.Event, w *gui.Window) {
	if e.Type != gui.EventKeyDown {
		return
	}
	app := state(w)
	cmd := e.Modifiers.Has(gui.ModSuper) || e.Modifiers.Has(gui.ModCtrl)
	switch e.KeyCode {
	case gui.KeyZ:
		if !cmd {
			return
		}
		undo(app)
	case gui.KeyU:
		undo(app)
	case gui.KeyH:
		hint(app)
	case gui.KeyN:
		newGame(app)
	case gui.KeyR:
		restartGame(app)
	case gui.KeyS:
		shuffle(app)
	case gui.KeyF:
		app.ShowFree = !app.ShowFree
	case gui.KeyEscape:
		app.Game.Deselect()
		clearFeedback(app)
	case gui.Key1, gui.Key2, gui.Key3:
		chooseLayout(app, int(e.KeyCode-gui.Key1))
	default:
		return
	}
	startPendingDeal(app, w)
	e.IsHandled = true
}
