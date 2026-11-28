package main

import (
	"strconv"
	"strings"
	"time"

	"github.com/go-gui-org/go-gui/examples/mahjong/engine"
	"github.com/go-gui-org/go-gui/gui"
)

// --- Palette ---
//
// Tile colours are part of the game's look, not theme roles: a mahjong
// tile is ivory with a bone side in both light and dark themes.
var (
	colorTileFree  = gui.RGB(250, 246, 234) // flat face colour (atlas view)
	colorTileEdge  = gui.RGB(206, 194, 166)
	colorFlashRing = gui.RGB(200, 48, 40)
	colorHintRing  = gui.RGB(36, 150, 72)
)

// The board and the tiles are drawn with gradients so they read as
// objects under one light from the top left: the felt is lit at the
// centre, each face is bright at the top and warmer at the bottom, and
// the side slabs step from cream to tan. Each gradient is built once and
// shared, so a frame allocates none of them.
var (
	feltGradient = vertical(gui.RGB(34, 98, 68), gui.RGB(12, 46, 33), gui.GradientRadial)

	faceFree     = vertical(gui.RGB(255, 253, 246), gui.RGB(236, 228, 207), gui.GradientLinear)
	faceBlocked  = vertical(gui.RGB(236, 230, 214), gui.RGB(214, 205, 182), gui.GradientLinear)
	faceSelected = vertical(gui.RGB(255, 246, 204), gui.RGB(246, 220, 140), gui.GradientLinear)
	faceHint     = vertical(gui.RGB(232, 250, 228), gui.RGB(192, 230, 186), gui.GradientLinear)
	faceFlash    = vertical(gui.RGB(255, 226, 220), gui.RGB(244, 184, 176), gui.GradientLinear)

	// The slab under the face is the tile's thickness: a cream layer
	// next to the face over a darker tan base.
	sideNear = vertical(gui.RGB(240, 230, 204), gui.RGB(214, 200, 166), gui.GradientLinear)
	sideFar  = vertical(gui.RGB(196, 178, 136), gui.RGB(160, 140, 98), gui.GradientLinear)
)

// vertical returns a two-stop gradient from top (or centre, for a radial
// one) to bottom (or edge).
func vertical(from, to gui.Color, kind gui.GradientType) *gui.GradientDef {
	return &gui.GradientDef{
		Type:      kind,
		Direction: gui.GradientToBottom,
		Stops:     []gui.GradientStop{{Pos: 0, Color: from}, {Pos: 1, Color: to}},
	}
}

const (
	sidebarWidth float32 = 280
	// tileAspect is the face height over its width (the art is 300×400).
	tileAspect float32 = 4.0 / 3.0
	// depthRatio is the side slab thickness as a fraction of the tile
	// width. Each layer up moves a tile by one depth to the upper right,
	// so stacks read as height.
	depthRatio float32 = 0.14
	// faceInset is the margin between the tile edge and its art.
	faceInset float32 = 0.1
)

// boardMetrics converts layout half-tile units to pixels for one frame.
type boardMetrics struct {
	tileW, tileH, depth float32
	width, height       float32
	layers              int
	// shadow is the soft drop shadow under each tile. It scales with the
	// tile, so it is built once per frame here and shared by every tile.
	shadow *gui.BoxShadow
}

// measureBoard fits a layout into aw × ah pixels.
func measureBoard(l *engine.Layout, aw, ah float32) boardMetrics {
	bw, bh, layers := l.Bounds()
	cols := float32(bw) / 2
	rows := float32(bh) / 2
	extra := depthRatio * float32(layers+1)
	tw := min(aw/(cols+extra), ah/(rows*tileAspect+extra))
	tw = max(tw, 8)
	d := tw * depthRatio
	return boardMetrics{
		tileW:  tw,
		tileH:  tw * tileAspect,
		depth:  d,
		width:  cols*tw + float32(layers+1)*d,
		height: rows*tw*tileAspect + float32(layers+1)*d,
		layers: layers,
		shadow: &gui.BoxShadow{
			Color:      gui.RGBA(0, 0, 0, 150),
			OffsetX:    -d * 0.4,
			OffsetY:    d * 0.6,
			BlurRadius: d * 1.2,
		},
	}
}

// tileOrigin returns the top-left of the tile's outer box (slab
// included): the slab sits one depth to the left and one below the face.
func (m boardMetrics) tileOrigin(p engine.Position) (x, y float32) {
	faceX := float32(p.X)/2*m.tileW + float32(p.Z+1)*m.depth
	faceY := float32(p.Y)/2*m.tileH + float32(m.layers-1-p.Z)*m.depth
	return faceX - m.depth, faceY
}

// --- View ---

func mainView(w *gui.Window) gui.View {
	app := state(w)
	theme := gui.CurrentTheme()
	// Allowlisted viewport use: the board scales its tiles to the space
	// left beside the sidebar.
	ww, wh := w.WindowSize()
	return gui.Row(gui.ContainerCfg{
		ID:      "mahjong",
		Width:   float32(ww),
		Height:  float32(wh),
		Sizing:  gui.FixedFixed,
		Color:   theme.ColorBackground,
		Padding: gui.NoPadding,
		Spacing: gui.NoSpacing,
		Content: []gui.View{
			boardPanel(w, app, float32(ww)-sidebarWidth, float32(wh)),
			sidebar(app, theme),
		},
	})
}

// boardPanel centres the board in the space left of the sidebar.
func boardPanel(w *gui.Window, app *App, aw, ah float32) gui.View {
	const margin float32 = 24
	m := measureBoard(app.Game.Layout(), aw-2*margin, ah-2*margin)
	// A Canvas, so the win celebration can lie over the board.
	content := make([]gui.View, 0, 3)
	content = append(content, gui.Canvas(gui.ContainerCfg{
		ID:         "board",
		X:          (aw - m.width) / 2,
		Y:          (ah - m.height) / 2,
		Width:      m.width,
		Height:     m.height,
		Sizing:     gui.FixedFixed,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content:    boardTiles(w, app, m),
	}))
	content = append(content, celebration(w, app, aw, ah)...)
	return gui.Canvas(gui.ContainerCfg{
		Width:      aw,
		Height:     ah,
		Sizing:     gui.FixedFixed,
		Gradient:   feltGradient,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content:    content,
	})
}

// boardTiles returns every live tile, back to front, then the fading
// ghosts of the last removed pair.
func boardTiles(w *gui.Window, app *App, m boardMetrics) []gui.View {
	g := app.Game
	views := make([]gui.View, 0, g.TilesLeft()+len(app.Ghosts))
	// During the deal, tiles land in draw order (bottom layer first,
	// back to front), each fading in as it drops from above its place.
	// Every tile is a ghost until the deal ends: it takes no clicks. The
	// rules count tiles still to land, so a landed tile can be blocked by
	// one not drawn yet, and a click on it would be refused for no
	// visible reason.
	// A tile's slot is its index in the draw order over every position,
	// live or not, so a pair matched mid-deal moves no other tile's start.
	order := g.Board.DrawOrder()
	var dealt, stagger time.Duration
	if app.Dealing {
		dealt = w.Now().Sub(app.DealStart)
		stagger = (dealDuration - dropDuration) / time.Duration(max(1, len(order)))
	}
	for k, i := range order {
		if !g.Live[i] {
			continue
		}
		if !app.Dealing {
			views = append(views, tileView(app, m, i, 1, 0, false))
			continue
		}
		local := dealt - time.Duration(k)*stagger
		if local <= 0 {
			continue
		}
		t := min(1, float32(local)/float32(dropDuration))
		// Ease out: fast at first, settling into place.
		rest := (1 - t) * (1 - t) * (1 - t)
		views = append(views, tileView(app, m, i, t, rest*m.tileH*0.5, true))
	}
	if len(app.Ghosts) > 0 {
		t := float32(w.Now().Sub(app.FadeStart)) / float32(fadeDuration)
		alpha := max(0, 1-t)
		for _, gh := range app.Ghosts {
			views = append(views, tileView(app, m, gh.index, alpha, 0, true))
		}
	}
	return views
}

// tileView draws one tile: a side slab, then the face with its art.
// alpha is its opacity and lift raises it above its place, for the deal
// animation. A ghost (a removed tile fading out, or one still falling in
// the deal) has no ID and takes no clicks. It is a flag, not alpha < 1:
// a fade's first frame has alpha 1 and must still take no clicks.
func tileView(app *App, m boardMetrics, i int, alpha, lift float32, ghost bool) gui.View {
	g := app.Game
	p := g.Layout().Positions[i]
	x, y := m.tileOrigin(p)
	y -= lift
	face := g.Faces[i]

	fill := faceFree
	if app.ShowFree && !ghost && !g.Free(i) {
		fill = faceBlocked
	}
	// ring is the colour of the heavy outline for a flash, a selection or
	// a hint; unset means no outline.
	var ring gui.Color
	switch {
	case ghost:
	case app.Flash == i:
		fill, ring = faceFlash, colorFlashRing
	case g.Selected == i:
		fill, ring = faceSelected, gui.CurrentTheme().ColorAccent
	case app.HintOn && (app.HintPair[0] == i || app.HintPair[1] == i):
		fill, ring = faceHint, colorHintRing
	}

	radius := gui.RadiusPx(m.tileW * 0.11)
	inset := m.tileW * faceInset
	cfg := gui.ContainerCfg{
		ID:         gui.ScopeIDN("tile", "", i),
		X:          x,
		Y:          y,
		Width:      m.tileW + m.depth,
		Height:     m.tileH + m.depth,
		Sizing:     gui.FixedFixed,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			// Thickness, offset down-left: a tan base that casts the
			// tile's shadow, then a cream layer next to the face.
			gui.Column(gui.ContainerCfg{
				X:          0,
				Y:          m.depth,
				Width:      m.tileW,
				Height:     m.tileH,
				Sizing:     gui.FixedFixed,
				Gradient:   sideFar,
				Shadow:     m.shadow,
				Radius:     radius,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
			}),
			gui.Column(gui.ContainerCfg{
				X:          m.depth * 0.5,
				Y:          m.depth * 0.5,
				Width:      m.tileW,
				Height:     m.tileH,
				Sizing:     gui.FixedFixed,
				Gradient:   sideNear,
				Radius:     radius,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
			}),
			// Face.
			gui.Column(gui.ContainerCfg{
				X:           m.depth,
				Y:           0,
				Width:       m.tileW,
				Height:      m.tileH,
				Sizing:      gui.FixedFixed,
				Gradient:    fill,
				ColorBorder: colorTileEdge,
				SizeBorder:  gui.BorderThin,
				Radius:      radius,
				Padding:     gui.PadAll(inset),
				HAlign:      gui.HAlignCenter,
				VAlign:      gui.VAlignMiddle,
				Content: []gui.View{
					gui.Svg(gui.SvgCfg{
						SvgData: faceSVG[face],
						Width:   m.tileW - 2*inset,
						Height:  m.tileH - 2*inset,
						Padding: gui.NoPadding,
					}),
				},
			}),
		},
	}
	if ring.IsSet() {
		// The ring is its own box over the face, not the face's border. A
		// border takes room inside its box, so a thick one on the face
		// would shrink the face's content area and push the art off
		// centre (TestSelectionRingKeepsFaceArtInPlace).
		cfg.Content = append(cfg.Content, gui.Column(gui.ContainerCfg{
			X:           m.depth,
			Y:           0,
			Width:       m.tileW,
			Height:      m.tileH,
			Sizing:      gui.FixedFixed,
			Color:       gui.ColorTransparent,
			ColorBorder: ring,
			SizeBorder:  gui.BorderPx(3), // ergonomics-audit:spacing — feedback ring, heavier than the theme hairline
			Radius:      radius,
			Padding:     gui.NoPadding,
		}))
	}
	cfg.A11YLabel = face.Name()
	if ghost {
		cfg.ID = ""
		cfg.Opacity = gui.SomeF(alpha)
		return gui.Canvas(cfg)
	}
	cfg.OnClick = tileOnClick
	return gui.Canvas(cfg)
}

// tileIDPrefix is the leaf prefix of every tile ID ("tile:12").
const tileIDPrefix = "tile:"

// tileOnClick is the OnClick of every tile. It is one plain func, not a
// closure per tile, so drawing 144 tiles allocates no click handlers. The
// tile index is read back from the shape's ID, which tileView sets with
// gui.ScopeIDN("tile", "", i).
func tileOnClick(ctx gui.EventCtx) {
	if ctx.Layout == nil || ctx.Layout.Shape == nil {
		return
	}
	n, ok := strings.CutPrefix(ctx.Layout.Shape.ID, tileIDPrefix)
	if !ok {
		return
	}
	i, err := strconv.Atoi(n)
	app := state(ctx.Window)
	if err != nil || i < 0 || i >= len(app.Game.Live) {
		return
	}
	clickTile(app, ctx.Window, i)
	ctx.Consume()
}

// --- Sidebar ---

func sidebar(app *App, theme gui.Theme) gui.View {
	g := app.Game
	status := g.Status()
	content := []gui.View{
		gui.Text(gui.TextCfg{Text: "Mahjong Solitaire", TextStyle: theme.TextStyleTitle}),
		sectionLabel(theme, "Layout"),
		layoutPicker(app),
		sectionLabel(theme, "Game"),
		stat(theme, "Layout", g.Layout().Name),
		stat(theme, "Tiles left", strconv.Itoa(g.TilesLeft())),
		stat(theme, "Moves", strconv.Itoa(g.Moves())),
		stat(theme, "Time", clock(app.ElapsedSecs)),
		stat(theme, "Pairs available", strconv.Itoa(len(g.Pairs()))),
	}
	if g.Shuffles > 0 {
		content = append(content, stat(theme, "Shuffles used", strconv.Itoa(g.Shuffles)))
	}
	if b := statusBanner(app, theme, status); b != nil {
		content = append(content, b)
	}
	content = append(content,
		sectionLabel(theme, "Actions"),
		gui.Row(gui.ContainerCfg{
			Padding:    gui.NoPadding,
			SizeBorder: gui.NoBorder,
			Spacing:    gui.SpacingSmall,
			Content: []gui.View{
				actionButton("new", "New", gui.ButtonPrimary, false, func(a *App) { newGame(a) }),
				actionButton("restart", "Restart", gui.ButtonSecondary, false, restartGame),
				actionButton("undo", "Undo", gui.ButtonSecondary, len(g.History) == 0, undo),
			},
		}),
		gui.Row(gui.ContainerCfg{
			Padding:    gui.NoPadding,
			SizeBorder: gui.NoBorder,
			Spacing:    gui.SpacingSmall,
			Content: []gui.View{
				actionButton("hint", "Hint", gui.ButtonSecondary, status != engine.StatusPlaying || app.Dealing, hint),
				actionButton("shuffle", "Shuffle", gui.ButtonSecondary, status != engine.StatusStuck, shuffle),
			},
		}),
		gui.Switch(gui.SwitchCfg{
			ID:       "show-free",
			Label:    "Shade blocked tiles",
			Selected: app.ShowFree,
			OnClick: func(ctx gui.EventCtx) {
				a := state(ctx.Window)
				a.ShowFree = !a.ShowFree
				ctx.Consume()
			},
		}),
	)
	if app.Message != "" {
		style := theme.TextStyleBody
		if app.MessageBad {
			style = theme.TextStyleError
		}
		content = append(content, gui.Text(gui.TextCfg{
			ID:        "message",
			Text:      app.Message,
			TextStyle: style,
			Mode:      gui.TextModeWrap,
		}))
	}
	content = append(content, sectionLabel(theme, "Keys"))
	for _, k := range shortcuts {
		content = append(content, stat(theme, k[1], k[0]))
	}
	return gui.Column(gui.ContainerCfg{
		ID:         "sidebar",
		Width:      sidebarWidth,
		Sizing:     gui.FixedFill,
		Color:      theme.ColorPanel,
		Padding:    gui.PaddingLarge,
		Spacing:    gui.SpacingMedium,
		SizeBorder: gui.NoBorder,
		Content:    content,
	})
}

// shortcuts lists the keys handleEvent maps, as (keys, action).
var shortcuts = [][2]string{
	{"H", "Hint"},
	{"U · ⌘Z · Ctrl+Z", "Undo"},
	{"N", "New game"},
	{"R", "Restart"},
	{"S", "Shuffle (no moves left)"},
	{"F", "Shade blocked tiles"},
	{"Esc", "Deselect"},
	{"1 · 2 · 3", "Layout"},
}

func sectionLabel(theme gui.Theme, s string) gui.View {
	return gui.Text(gui.TextCfg{Text: s, TextStyle: theme.TextStyleLabel})
}

// stat is one "name … value" line.
func stat(theme gui.Theme, name, value string) gui.View {
	return gui.Row(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			gui.Text(gui.TextCfg{Text: name, TextStyle: theme.TextStyleSecondary}),
			gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding, SizeBorder: gui.NoBorder}),
			gui.Text(gui.TextCfg{Text: value, TextStyle: theme.TextStyleBody}),
		},
	})
}

// clock formats seconds as m:ss.
func clock(secs int) string {
	s := secs % 60
	pad := ""
	if s < 10 {
		pad = "0"
	}
	return strconv.Itoa(secs/60) + ":" + pad + strconv.Itoa(s)
}

// layoutPicker is one button per layout; the current one is primary.
func layoutPicker(app *App) gui.View {
	buttons := make([]gui.View, len(app.Layouts))
	for i, l := range app.Layouts {
		v := gui.ButtonSecondary
		if i == app.LayoutIdx {
			v = gui.ButtonPrimary
		}
		buttons[i] = gui.Button(gui.ButtonCfg{
			ID:      gui.ScopeIDN("layout", "", i),
			Label:   l.Name,
			Variant: v,
			OnClick: func(ctx gui.EventCtx) {
				app := state(ctx.Window)
				chooseLayout(app, i)
				startPendingDeal(app, ctx.Window)
				ctx.Consume()
			},
		})
	}
	return gui.Row(gui.ContainerCfg{
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Spacing:    gui.SpacingSmall,
		Content:    buttons,
	})
}

func actionButton(id, label string, v gui.ButtonVariant, disabled bool, act func(*App)) gui.View {
	return gui.Button(gui.ButtonCfg{
		ID:       id,
		Label:    label,
		Variant:  v,
		Disabled: disabled,
		OnClick: func(ctx gui.EventCtx) {
			app := state(ctx.Window)
			act(app)
			startPendingDeal(app, ctx.Window)
			ctx.Consume()
		},
	})
}

// statusBanner shows the end of a game, or nil while it is in play.
func statusBanner(app *App, theme gui.Theme, s engine.Status) gui.View {
	var title, body string
	var color gui.Color
	switch s {
	case engine.StatusWon:
		title = "You win!"
		body = clearedIn(app)
		color = theme.ColorSuccessSubtle
	case engine.StatusStuck:
		title = "No moves left"
		body = "Undo, shuffle the remaining tiles, or start a new game."
		color = theme.ColorErrorSubtle
	default:
		return nil
	}
	return gui.Column(gui.ContainerCfg{
		ID:         "banner",
		Sizing:     gui.FillFit,
		Color:      color,
		Radius:     gui.RadiusMedium,
		Padding:    gui.PaddingMedium,
		SizeBorder: gui.NoBorder,
		Spacing:    gui.SpacingSmall,
		Content: []gui.View{
			gui.Text(gui.TextCfg{Text: title, TextStyle: theme.TextStyleTitleSmall}),
			gui.Text(gui.TextCfg{Text: body, TextStyle: theme.TextStyleBody, Mode: gui.TextModeWrap}),
		},
	})
}
