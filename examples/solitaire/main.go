// This example demonstrates Klondike solitaire with drag-and-drop card movement, scoring, and right-click auto-complete.
// Solitaire example — Klondike solitaire with a 1980s arcade
// landing page, drag-and-drop card movement, scoring, and
// right-click auto-complete.
package main

import (
	"context"
	"fmt"
	"time"

	"flag"
	"log"
	"os"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
	"github.com/go-gui-org/go-gui/gui/backend/soft"
)

// Screen identifies the active view.
type Screen uint8

const (
	ScreenLanding Screen = iota
	ScreenPlaying
)

// DragSource records the origin of a drag operation.
type DragSource struct {
	Type    SourceType
	ColIdx  int
	CardIdx int // index within tableau column (for stack drags)
}

// App holds all mutable application state.
type App struct {
	Game         *Game
	DragCards    []Card
	DragSource   DragSource
	LandingFrame int

	DragOffsetX float32
	DragOffsetY float32
	DragMouseX  float32
	DragMouseY  float32
	Screen      Screen

	// Drag state
	DragActive bool

	// Position that the solver last started on.
	solveGame *Game
	solveRev  uint64
	solveStop context.CancelFunc
}

// state is the typed state accessor for this window. Callbacks
// reach the app state through it instead of repeating
// gui.State[App](...) at every site.
func state(w *gui.Window) *App {
	return gui.State[App](w)
}

const blinkAnim = "solitaire-blink"

func main() {
	screenshot := flag.String("screenshot", "", "write screenshot and exit")
	flag.Parse()

	gui.SetTheme(gui.ThemeDark)

	w := gui.NewWindow(gui.WindowCfg{
		State: &App{
			Game: NewGame(DrawOne, nil),
		},
		Title:     "Solitaire",
		Width:     640,
		Height:    740,
		FixedSize: true,
		OnInit: func(w *gui.Window) {
			w.SetView(mainView)
			w.AnimationAdd(&gui.Animate{
				AnimID: blinkAnim,
				Delay:  500 * time.Millisecond,
				Repeat: true,
				Callback: func(_ *gui.Animate, w *gui.Window) {
					app := state(w)
					app.LandingFrame++
					// Auto-complete check.
					if app.Screen == ScreenPlaying &&
						app.Game.State == StatePlaying &&
						app.Game.AllFaceUp() {
						app.Game.AutoComplete()
					}
					app.analyze(w)
				},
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

// --- Winnable check ---

// analyze starts a search of a new position in the background. It
// runs on the main thread, from the animation tick, so one call site
// covers every way the position can change.
func (app *App) analyze(w *gui.Window) {
	g := app.Game
	if app.Screen != ScreenPlaying || g.State != StatePlaying ||
		(app.solveGame == g && app.solveRev == g.rev) {
		return
	}
	if app.solveStop != nil {
		app.solveStop() // The older position no longer matters.
	}
	ctx, cancel := context.WithCancel(context.Background())
	app.solveGame, app.solveRev, app.solveStop = g, g.rev, cancel
	// Copy the position here: the goroutine must not read g.
	p, draw, rev := newPosition(g), uint8(g.DrawMode), g.rev
	go func() {
		defer cancel()
		v := solvePosition(ctx, p, draw, solveLimit)
		if v != Unwinnable {
			return
		}
		w.QueueCommand(func(w *gui.Window) {
			applyVerdict(g, rev, v)
			w.InvalidateLayout()
		})
	}()
}

// applyVerdict ends the game if v proves that the current position
// is lost.
func applyVerdict(g *Game, rev uint64, v Verdict) {
	if v == Unwinnable && g.rev == rev && g.State == StatePlaying {
		g.State = StateLost
	}
}

// --- Event handling ---

func handleEvent(e *gui.Event, w *gui.Window) {
	if e.Type != gui.EventKeyDown {
		return
	}
	app := state(w)
	switch e.KeyCode {
	case gui.KeyN:
		if app.Screen == ScreenPlaying {
			app.Game.Reset(nil)
			app.DragActive = false // The held cards are gone.
			e.IsHandled = true
		}
	case gui.KeyEscape:
		if app.Screen == ScreenPlaying {
			app.Screen = ScreenLanding
			e.IsHandled = true
		}
	}
}

// --- View routing ---

func mainView(w *gui.Window) gui.View {
	app := state(w)
	// Allowlisted viewport use: both screens place cards, the status bar
	// and the win overlay at absolute pixel positions.
	ww, wh := w.WindowSize()
	if app.Screen == ScreenPlaying {
		return gameView(w, float32(ww), float32(wh))
	}
	return landingView(w, float32(ww), float32(wh))
}

// --- Color palette ---

var (
	colorBG         = gui.RGB(6, 10, 20)
	colorFelt       = gui.RGB(15, 60, 30)
	colorNeonGreen  = gui.RGB(57, 255, 20)
	colorNeonPink   = gui.RGB(255, 16, 240)
	colorNeonCyan   = gui.RGB(0, 255, 255)
	colorNeonYellow = gui.RGB(255, 255, 0)
	colorDimText    = gui.RGB(178, 191, 222)
	colorCardWhite  = gui.RGB(245, 245, 240)
	colorCardBorder = gui.RGB(140, 140, 130)
	colorCardBack   = gui.RGB(40, 12, 60)
	colorCardRed    = gui.RGB(210, 30, 30)
	colorCardBlack  = gui.RGB(30, 30, 30)
	colorSlotBorder = gui.RGB(50, 100, 55)
	colorGold       = gui.RGB(255, 215, 0)
)

// --- Card layout constants ---

const (
	cardW          float32 = 72
	cardH          float32 = 100
	colStride      float32 = 82 // cardW + 10 gap
	boardPadX      float32 = 20
	boardTopY      float32 = 15
	tableauTopY    float32 = 135
	overlapDown    float32 = 22
	overlapUp      float32 = 30
	wasteFanOffset float32 = 18
)

func colX(col int) float32 { return boardPadX + float32(col)*colStride }

// --- Landing page ---

func landingView(w *gui.Window, ww, wh float32) gui.View {
	app := state(w)
	theme := gui.CurrentTheme()
	blink := app.LandingFrame%2 == 0

	insertCoinColor := colorNeonYellow
	if !blink {
		insertCoinColor = colorNeonYellow.WithOpacity(0.2)
	}

	return gui.Column(gui.ContainerCfg{
		Width:      ww,
		Height:     wh,
		Sizing:     gui.FixedFixed,
		Color:      colorBG,
		HAlign:     gui.HAlignCenter,
		VAlign:     gui.VAlignMiddle,
		Spacing:    gui.SpacingMedium,
		SizeBorder: gui.NoBorder,
		Padding:    gui.PaddingLarge,
		Content: []gui.View{
			// Title
			gui.Text(gui.TextCfg{
				Text:      "SOLITAIRE",
				TextStyle: ts(theme.TextStyleDisplay, 48, colorNeonCyan),
			}),
			gui.Text(gui.TextCfg{
				Text:      "KLONDIKE",
				TextStyle: ts(theme.TextStyleTitle, 28, colorNeonPink),
			}),
			gui.Text(gui.TextCfg{
				Text:      "ARCADE SECTOR 1983",
				TextStyle: ts(theme.TextStyleCode, 14, colorNeonCyan.WithOpacity(0.6)),
			}),

			// Separator
			gui.Rectangle(gui.RectangleCfg{
				Width:  300,
				Height: 2,
				Sizing: gui.FixedFixed,
				Color:  colorNeonCyan.WithOpacity(0.3),
			}),

			// Mode buttons
			gui.Row(gui.ContainerCfg{
				HAlign:     gui.HAlignCenter,
				Spacing:    gui.SpacingMedium,
				SizeBorder: gui.NoBorder,
				Content: []gui.View{
					modeButton(w, "DRAW 1", DrawOne, colorNeonGreen),
					modeButton(w, "DRAW 3", DrawThree, colorNeonYellow),
				},
			}),

			// Decorative card fan
			gui.Row(gui.ContainerCfg{
				HAlign:     gui.HAlignCenter,
				Spacing:    gui.SpacingSmall,
				SizeBorder: gui.NoBorder,
				Content: []gui.View{
					miniCard("A", "♠", colorCardBlack),
					miniCard("K", "♥", colorCardRed),
					miniCard("Q", "♦", colorCardRed),
					miniCard("J", "♣", colorCardBlack),
				},
			}),

			// Insert coin
			gui.Text(gui.TextCfg{
				Text:      "INSERT COIN TO PLAY",
				TextStyle: ts(theme.TextStyleTitleSmall, 18, insertCoinColor),
			}),

			// Controls
			gui.Text(gui.TextCfg{
				Text:      "DRAG CARDS \u2022 CLICK STOCK TO DRAW",
				TextStyle: ts(theme.Mono(theme.TextStyleBodySmall), 12, colorDimText),
			}),
			gui.Text(gui.TextCfg{
				Text:      "RIGHT-CLICK: AUTO-MOVE \u2022 N: NEW \u2022 ESC: MENU",
				TextStyle: ts(theme.Mono(theme.TextStyleBodySmall), 12, colorDimText),
			}),
		},
	})
}

func modeButton(w *gui.Window, title string, mode DrawMode, color gui.Color) gui.View {
	theme := gui.CurrentTheme()
	return gui.Button(gui.ButtonCfg{
		// ScopeID composes a unique, frame-stable focus ID from the
		// distinct title at each call site.
		ID:         gui.ScopeID("sol_mode", title),
		MinWidth:   140,
		Color:      color.WithOpacity(0.12),
		Colors:     gui.ColorSet{Hover: color.WithOpacity(0.3), Click: color.WithOpacity(0.5), Border: color},
		SizeBorder: gui.BorderPx(2), // ergonomics-audit:spacing — emphasis border, heavier than the theme hairline
		Padding:    gui.NewPadding(gui.PadMedium, gui.PadLarge, gui.PadMedium, gui.PadLarge),
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      title,
				TextStyle: ts(theme.TextStyleTitleSmall, 18, color),
			}),
		},
		OnClick: func(ctx gui.EventCtx) {
			app := state(ctx.Window)
			app.Game = NewGame(mode, nil)
			app.Screen = ScreenPlaying
		},
	})
}

// miniCard renders a small decorative card for the landing page.
func miniCard(rank, suit string, color gui.Color) gui.View {
	theme := gui.CurrentTheme()
	return gui.Column(gui.ContainerCfg{
		Width:       36,
		Height:      52,
		Sizing:      gui.FixedFixed,
		Color:       colorCardWhite,
		ColorBorder: colorCardBorder,
		SizeBorder:  gui.BorderThin,
		Radius:      gui.RadiusSmall,
		Padding:     gui.NewPadding(2, 3, 2, 3), // ergonomics-audit:spacing — card-face corner geometry
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      rank + suit,
				TextStyle: ts(theme.TextStyleBodySmall.Bold(), 11, color),
			}),
		},
	})
}

// --- Game view ---

func gameView(w *gui.Window, ww, wh float32) gui.View {
	app := state(w)
	game := app.Game
	theme := gui.CurrentTheme()

	views := make([]gui.View, 0, 64)

	// --- Top row: stock, waste, foundations ---
	views = append(views, stockView(game))
	views = append(views, wasteViews(app)...)
	for s := Spades; s <= Clubs; s++ {
		views = append(views, foundationView(app, s))
	}

	// --- Tableau columns ---
	for col := range 7 {
		views = append(views, tableauViews(app, col)...)
	}

	// --- Drag ghost ---
	if app.DragActive {
		views = append(views, dragGhostView(app))
	}

	// --- Status bar ---
	views = append(views, statusBar(app, theme, ww, wh))

	// --- Win overlay ---
	if game.State == StateWon {
		views = append(views, endOverlay(theme, ww, wh,
			"YOU WIN!", "CONGRATULATIONS", colorNeonYellow, colorGold))
	}
	// --- Lose overlay ---
	if game.State == StateLost {
		views = append(views, endOverlay(theme, ww, wh,
			"YOU LOSE", "THIS GAME CAN NO LONGER BE WON", colorNeonPink, colorNeonCyan))
	}

	return gui.Canvas(gui.ContainerCfg{
		Width:      ww,
		Height:     wh,
		Sizing:     gui.FixedFixed,
		Color:      colorFelt,
		SizeBorder: gui.NoBorder,
		// Cards are placed with colX and the drop test compares
		// them with mouse positions. Padding would offset the two.
		Padding: gui.NoPadding,
		Content: views,
	})
}

// --- Stock pile ---

func stockView(game *Game) gui.View {
	x := colX(0)
	if len(game.Stock) > 0 {
		return cardBackView(x, boardTopY, func(ctx gui.EventCtx) {
			if ctx.Event.MouseButton != gui.MouseLeft {
				return
			}
			app := state(ctx.Window)
			app.Game.Draw()
			ctx.Consume()
		})
	}
	// Empty stock — click to recycle.
	return emptySlot(x, boardTopY, func(ctx gui.EventCtx) {
		if ctx.Event.MouseButton != gui.MouseLeft {
			return
		}
		app := state(ctx.Window)
		app.Game.Draw()
		ctx.Event.IsHandled = true
	})
}

// --- Waste pile ---

func wasteViews(app *App) []gui.View {
	game := app.Game
	visible := game.VisibleWaste()
	if len(visible) == 0 {
		return []gui.View{emptySlot(colX(1), boardTopY, nil)}
	}

	views := make([]gui.View, 0, len(visible))
	for i, c := range visible {
		x := colX(1) + float32(i)*wasteFanOffset
		isTop := i == len(visible)-1

		// Skip rendering dragged waste card.
		if app.DragActive && app.DragSource.Type == SourceWaste && isTop {
			continue
		}

		if isTop {
			views = append(views, cardFaceUpView(c, x, boardTopY,
				makeWasteClickHandler()))
		} else {
			views = append(views, cardFaceUpViewNoClick(c, x, boardTopY))
		}
	}
	return views
}

func makeWasteClickHandler() func(gui.EventCtx) {
	return func(ctx gui.EventCtx) {
		app := state(ctx.Window)
		game := app.Game
		tw := game.TopWaste()
		if tw == nil {
			return
		}

		// Right-click: auto-place to foundation or tableau.
		if ctx.Event.MouseButton == gui.MouseRight {
			if game.AutoMoveToFoundation(SourceWaste, 0) ||
				game.AutoMoveToTableau(SourceWaste) {
				ctx.Event.IsHandled = true
			}
			return
		}

		// Start drag.
		startDrag(app, ctx.Layout, ctx.Event, ctx.Window, DragSource{Type: SourceWaste},
			[]Card{*tw})
		ctx.Event.IsHandled = true
	}
}

// --- Foundation piles ---

func foundationView(app *App, suit Suit) gui.View {
	game := app.Game
	col := int(suit) + 3 // foundations at columns 3–6
	x := colX(col)
	pile := game.Foundation[suit]
	if len(pile) == 0 {
		return foundationSlot(x, boardTopY, suit)
	}
	// Skip the dragged card so the ghost is the only copy.
	if app.DragActive && app.DragSource.Type == SourceFoundation &&
		len(app.DragCards) == 1 && app.DragCards[0].Suit == suit {
		return foundationSlot(x, boardTopY, suit)
	}
	top := pile[len(pile)-1]
	return cardFaceUpView(top, x, boardTopY,
		makeFoundationClickHandler(suit))
}

func makeFoundationClickHandler(suit Suit) func(gui.EventCtx) {
	return func(ctx gui.EventCtx) {
		if ctx.Event.MouseButton != gui.MouseLeft {
			return
		}
		app := state(ctx.Window)
		pile := app.Game.Foundation[suit]
		if len(pile) == 0 {
			return
		}
		top := pile[len(pile)-1]
		startDrag(app, ctx.Layout, ctx.Event, ctx.Window, DragSource{
			Type: SourceFoundation,
		}, []Card{top})
		ctx.Event.IsHandled = true
	}
}

// foundationSlot renders an empty foundation with a dim suit hint.
func foundationSlot(x, y float32, suit Suit) gui.View {
	theme := gui.CurrentTheme()
	hintColor := gui.RGB(180, 180, 180).WithOpacity(0.2)
	if suit.IsRed() {
		hintColor = colorCardRed.WithOpacity(0.25)
	}
	return gui.Column(gui.ContainerCfg{
		X:           x,
		Y:           y,
		Width:       cardW,
		Height:      cardH,
		Sizing:      gui.FixedFixed,
		Color:       colorFelt,
		ColorBorder: colorSlotBorder,
		SizeBorder:  gui.BorderPx(1.5), // ergonomics-audit:spacing — emphasis border, heavier than the theme hairline
		Radius:      gui.RadiusMedium,
		HAlign:      gui.HAlignCenter,
		VAlign:      gui.VAlignMiddle,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      suit.Symbol(),
				TextStyle: ts(theme.TextStyleDisplay, 28, hintColor),
			}),
		},
	})
}

// --- Tableau columns ---

func tableauViews(app *App, col int) []gui.View {
	game := app.Game
	pile := game.Tableau[col]
	x := colX(col)

	if len(pile) == 0 {
		return []gui.View{emptySlot(x, tableauTopY, nil)}
	}

	views := make([]gui.View, 0, len(pile))
	y := tableauTopY
	for i, c := range pile {
		// Skip dragged cards.
		if app.DragActive && app.DragSource.Type == SourceTableau &&
			app.DragSource.ColIdx == col && i >= app.DragSource.CardIdx {
			break
		}

		if c.FaceUp {
			views = append(views, cardFaceUpView(c, x, y,
				makeTableauClickHandler(col, i)))
		} else {
			views = append(views, cardBackView(x, y, nil))
		}

		if c.FaceUp {
			y += overlapUp
		} else {
			y += overlapDown
		}
	}
	return views
}

func makeTableauClickHandler(col, cardIdx int) func(gui.EventCtx) {
	return func(ctx gui.EventCtx) {
		app := state(ctx.Window)
		game := app.Game

		// Right-click: auto-place top card to foundation.
		if ctx.Event.MouseButton == gui.MouseRight {
			isTopCard := cardIdx == len(game.Tableau[col])-1
			if isTopCard && game.AutoMoveToFoundation(SourceTableau, col) {
				ctx.Consume()
			}
			return
		}

		// Build card stack from cardIdx onward.
		pile := game.Tableau[col]
		cards := make([]Card, len(pile)-cardIdx)
		copy(cards, pile[cardIdx:])

		startDrag(app, ctx.Layout, ctx.Event, ctx.Window, DragSource{
			Type:    SourceTableau,
			ColIdx:  col,
			CardIdx: cardIdx,
		}, cards)
		ctx.Event.IsHandled = true
	}
}

// --- Card views ---

func cardFaceUpView(c Card, x, y float32, onClick func(gui.EventCtx)) gui.View {
	theme := gui.CurrentTheme()
	color := colorCardBlack
	if c.Suit.IsRed() {
		color = colorCardRed
	}
	label := c.RankString() + c.Suit.Symbol()
	return gui.Column(gui.ContainerCfg{
		X:           x,
		Y:           y,
		Width:       cardW,
		Height:      cardH,
		Sizing:      gui.FixedFixed,
		Color:       colorCardWhite,
		ColorBorder: colorCardBorder,
		SizeBorder:  gui.BorderThin,
		Radius:      gui.RadiusMedium,
		Padding:     gui.NewPadding(4, 5, 4, 5), // ergonomics-audit:spacing — card-face geometry
		Clip:        true,
		OnAnyClick:  onClick,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      label,
				TextStyle: ts(theme.TextStyleTitleSmall, 14, color),
			}),
			// Large centered suit.
			gui.Column(gui.ContainerCfg{
				Sizing:     gui.FillFill,
				HAlign:     gui.HAlignCenter,
				VAlign:     gui.VAlignMiddle,
				SizeBorder: gui.NoBorder,
				Content: []gui.View{
					gui.Text(gui.TextCfg{
						Text:      c.Suit.Symbol(),
						TextStyle: ts(theme.TextStyleDisplay, 32, color),
					}),
				},
			}),
		},
	})
}

func cardFaceUpViewNoClick(c Card, x, y float32) gui.View {
	return cardFaceUpView(c, x, y, nil)
}

func cardBackView(x, y float32, onClick func(gui.EventCtx)) gui.View {
	return gui.Column(gui.ContainerCfg{
		X:           x,
		Y:           y,
		Width:       cardW,
		Height:      cardH,
		Sizing:      gui.FixedFixed,
		Color:       colorCardBack,
		ColorBorder: colorNeonCyan,
		SizeBorder:  gui.BorderPx(2), // ergonomics-audit:spacing — emphasis border, heavier than the theme hairline
		Radius:      gui.RadiusMedium,
		OnAnyClick:  onClick,
	})
}

func emptySlot(x, y float32, onClick func(gui.EventCtx)) gui.View {
	return gui.Column(gui.ContainerCfg{
		X:           x,
		Y:           y,
		Width:       cardW,
		Height:      cardH,
		Sizing:      gui.FixedFixed,
		Color:       colorFelt,
		ColorBorder: colorSlotBorder,
		SizeBorder:  gui.BorderPx(1.5), // ergonomics-audit:spacing — emphasis border, heavier than the theme hairline
		Radius:      gui.RadiusMedium,
		OnClick:     onClick,
	})
}

// --- Drag-and-drop ---

func startDrag(app *App, layout *gui.Layout, e *gui.Event, w *gui.Window, src DragSource, cards []Card) {
	app.DragActive = true
	app.DragCards = cards
	app.DragSource = src
	app.DragMouseX = e.MouseX + layout.Shape.X
	app.DragMouseY = e.MouseY + layout.Shape.Y
	app.DragOffsetX = e.MouseX
	app.DragOffsetY = e.MouseY

	w.MouseLock(gui.MouseLockCfg{
		MouseMove: func(ctx gui.EventCtx) {
			a := state(ctx.Window)
			a.DragMouseX = ctx.Event.MouseX
			a.DragMouseY = ctx.Event.MouseY
		},
		MouseUp: func(ctx gui.EventCtx) {
			a := state(ctx.Window)
			ctx.Window.MouseUnlock()
			dropCards(a, ctx.Event.MouseX, ctx.Event.MouseY)
			a.DragActive = false
		},
	})
}

// dropCards moves the dragged cards to the pile under them. The
// position of the card decides the target, not the cursor, because
// the player can grab a card near any edge.
func dropCards(app *App, mx, my float32) {
	game := app.Game
	// The game can end, or a new deal can replace it, while the
	// mouse holds a card. A move then would reopen a lost game or
	// take cards from the new deal.
	if !app.DragActive || game.State != StatePlaying {
		return
	}
	// Top-left corner of the first dragged card.
	x := mx - app.DragOffsetX
	y := my - app.DragOffsetY

	// Foundation drop: the cursor or the card center is above the
	// tableau.
	if my < tableauTopY || y+cardH/2 < tableauTopY {
		for s := Spades; s <= Clubs; s++ {
			if overlapX(x, int(s)+3) > 0 && tryFoundationDrop(app, game, s) {
				return
			}
		}
	}

	// Tableau drop. A card is narrower than two columns plus the
	// gap, so it overlaps two columns at most. Try the column with
	// the larger overlap first.
	best, next := -1, -1
	for col := range 7 {
		switch o := overlapX(x, col); {
		case o <= 0:
		case best < 0:
			best = col
		case o > overlapX(x, best):
			best, next = col, best
		default:
			next = col
		}
	}
	for _, col := range [...]int{best, next} {
		if col >= 0 && tryTableauDrop(app, game, col) {
			return
		}
	}
}

// overlapX returns the width that a card with its left edge at x
// shares with column col. A value of zero or less means none.
func overlapX(x float32, col int) float32 {
	d := x - colX(col)
	return cardW - max(d, -d)
}

func tryFoundationDrop(app *App, game *Game, suit Suit) bool {
	if len(app.DragCards) != 1 {
		return false // Only single cards to foundation.
	}
	c := app.DragCards[0]
	if c.Suit != suit {
		return false
	}
	switch app.DragSource.Type {
	case SourceWaste:
		return game.MoveWasteToFoundation()
	case SourceTableau:
		return game.MoveTableauToFoundation(app.DragSource.ColIdx)
	}
	return false
}

func tryTableauDrop(app *App, game *Game, dstCol int) bool {
	switch app.DragSource.Type {
	case SourceWaste:
		return game.MoveWasteToTableau(dstCol)
	case SourceTableau:
		return game.MoveTableauToTableau(
			app.DragSource.ColIdx,
			app.DragSource.CardIdx,
			dstCol)
	case SourceFoundation:
		if len(app.DragCards) != 1 {
			return false
		}
		return game.MoveFoundationToTableau(
			app.DragCards[0].Suit, dstCol)
	}
	return false
}

func dragGhostView(app *App) gui.View {
	x := app.DragMouseX - app.DragOffsetX
	y := app.DragMouseY - app.DragOffsetY

	views := make([]gui.View, 0, len(app.DragCards))
	for i, c := range app.DragCards {
		views = append(views,
			cardFaceUpViewNoClick(c, 0, float32(i)*overlapUp))
	}
	return gui.Canvas(gui.ContainerCfg{
		X:          x,
		Y:          y,
		Width:      cardW,
		Height:     cardH + float32(len(app.DragCards)-1)*overlapUp,
		Sizing:     gui.FixedFixed,
		OverDraw:   true,
		SizeBorder: gui.NoBorder,
		Opacity:    gui.SomeF(0.85),
		Padding:    gui.NoPadding, // Keep the card at x, y.
		Content:    views,
	})
}

// --- Status bar ---

func statusBar(app *App, theme gui.Theme, ww, wh float32) gui.View {
	game := app.Game
	scoreText := fmt.Sprintf("SCORE: %d", game.Score)
	movesText := fmt.Sprintf("MOVES: %d", game.Moves)

	return gui.Row(gui.ContainerCfg{
		X:          0,
		Y:          wh - 30,
		Width:      ww,
		Height:     30,
		Sizing:     gui.FixedFixed,
		Color:      gui.RGBA(0, 0, 0, 160),
		SizeBorder: gui.NoBorder,
		Padding:    gui.NewPadding(gui.PadXSmall, gui.PadMedium, gui.PadXSmall, gui.PadMedium),
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      scoreText,
				TextStyle: ts(theme.TextStyleBodySmall.Bold(), 13, colorNeonGreen),
			}),
			gui.Column(gui.ContainerCfg{
				Sizing:     gui.FillFit,
				SizeBorder: gui.NoBorder,
			}),
			gui.Text(gui.TextCfg{
				Text:      movesText,
				TextStyle: ts(theme.TextStyleBodySmall.Bold(), 13, colorNeonCyan),
			}),
		},
	})
}

// --- End-of-game overlay ---

// endOverlay dims the board and shows the result of the game.
func endOverlay(theme gui.Theme, ww, wh float32,
	title, subtitle string, titleColor, subtitleColor gui.Color) gui.View {
	return gui.Column(gui.ContainerCfg{
		X:          0,
		Y:          0,
		Width:      ww,
		Height:     wh,
		Sizing:     gui.FixedFixed,
		Color:      gui.RGBA(0, 0, 0, 180),
		HAlign:     gui.HAlignCenter,
		VAlign:     gui.VAlignMiddle,
		Spacing:    gui.SpacingMedium,
		SizeBorder: gui.NoBorder,
		OverDraw:   true,
		// A lost board can still have moves. Stop clicks here.
		OnAnyClick: func(ctx gui.EventCtx) { ctx.Consume() },
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      title,
				TextStyle: ts(theme.TextStyleDisplay, 52, titleColor),
			}),
			gui.Text(gui.TextCfg{
				Text:      subtitle,
				TextStyle: ts(theme.TextStyleTitleSmall, 20, subtitleColor),
			}),
			gui.Text(gui.TextCfg{
				Text:      "PRESS N FOR NEW GAME \u2022 ESC FOR MENU",
				TextStyle: ts(theme.Mono(theme.TextStyleBodySmall), 14, colorDimText),
			}),
		},
	})
}

// --- Helpers ---

func ts(base gui.TextStyle, size float32, color gui.Color) gui.TextStyle {
	base.Size = size
	base.Color = color
	return base
}
