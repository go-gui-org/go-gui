package main

import (
	"math"
	"strconv"
	"time"

	"github.com/go-gui-org/go-gui/examples/mahjong/engine"
	"github.com/go-gui-org/go-gui/gui"
)

// The win celebration: fireworks over the empty board and a "You Win!"
// banner. The fireworks are a pure function of the time since the win
// (fireworkSparks), so the app keeps no particle state: each frame draws
// what the clock says, and a test can draw any instant.
const (
	animWin = "mahjong-win"

	// fireworksDuration is how long new rockets go up. The last one
	// still rises and bursts after it.
	fireworksDuration = 6 * time.Second
	// burstEvery is the time between two rockets.
	burstEvery = 320 * time.Millisecond
	// burstRise is a rocket's climb before it bursts.
	burstRise = 450 * time.Millisecond
	// burstLife is how long the sparks of one burst live.
	burstLife = 1500 * time.Millisecond
	// sparksPerBurst is the number of sparks in one burst.
	sparksPerBurst = 56
	// fireworksEnd is when the last burst has faded.
	fireworksEnd = fireworksDuration + burstRise + burstLife
	// bannerFadeIn is the banner's fade in after the last pair goes.
	bannerFadeIn = 400 * time.Millisecond
)

// fireworkColors are the burst colours, warm and cool in turn.
var fireworkColors = [...]gui.Color{
	gui.RGB(255, 214, 102),
	gui.RGB(255, 107, 107),
	gui.RGB(120, 200, 255),
	gui.RGB(170, 255, 140),
	gui.RGB(230, 150, 255),
	gui.RGB(255, 170, 90),
}

// startCelebration starts the fireworks for a won game. The animation
// only drives frames; it ends when the show is over or the win is
// undone.
func startCelebration(app *App, w *gui.Window) {
	app.WinStart = w.Now() // nil-safe: wall clock without a window
	if w == nil {
		return
	}
	w.AnimationAdd(&gui.Animate{
		AnimID: animWin,
		Delay:  frameDelay,
		Repeat: true,
		Callback: func(_ *gui.Animate, w *gui.Window) {
			app := state(w)
			done := w.Now().Sub(app.WinStart) >= fireworksEnd
			if done || app.Game.Status() != engine.StatusWon {
				w.AnimationRemove(animWin)
			}
		},
	})
}

// mix is the splitmix64 finaliser: a fixed pseudo-random value per
// input, so every burst looks the same each time it is drawn.
func mix(n uint64) uint64 {
	n += 0x9e3779b97f4a7c15
	n = (n ^ n>>30) * 0xbf58476d1ce4e5b9
	n = (n ^ n>>27) * 0x94d049bb133111eb
	return n ^ n>>31
}

// unit returns a fixed value in [0, 1) for burst b and slot k.
func unit(b, k int) float32 {
	return float32(mix(uint64(b)<<16|uint64(k))>>40) / (1 << 24)
}

// fade returns c with its alpha scaled by f in [0, 1].
func fade(c gui.Color, f float32) gui.Color {
	return gui.RGBA(c.R, c.G, c.B, uint8(float32(c.A)*min(1, max(0, f))))
}

// fireworkSparks draws the fireworks at elapsed time since the win on a
// canvas of size cw × ch, and returns how many sparks it drew. dc may
// be nil to only count them.
func fireworkSparks(elapsed time.Duration, cw, ch float32, dc *gui.DrawContext) int {
	size := min(cw, ch)
	gravity := size * 0.28 // px/s²
	count := 0
	for b := 0; ; b++ {
		launch := time.Duration(b) * burstEvery
		if launch > elapsed || launch >= fireworksDuration {
			break
		}
		cx := cw * (0.12 + 0.76*unit(b, 0))
		cy := ch * (0.10 + 0.40*unit(b, 1))
		color := fireworkColors[mix(uint64(b))%uint64(len(fireworkColors))]
		age := elapsed - launch

		if age < burstRise {
			// The rocket climbs from the bottom edge, slowing as it rises.
			p := float32(age) / float32(burstRise)
			p = 1 - (1-p)*(1-p)
			y := ch + (cy-ch)*p
			if dc != nil {
				dc.Line(cx, y+size*0.03, cx, y, fade(color, 0.5), 2)
				dc.FilledCircle(cx, y, 2.5, fade(gui.RGB(255, 245, 220), 1))
			}
			count++
			continue
		}
		age -= burstRise
		if age >= burstLife {
			continue
		}
		a := float32(age.Seconds())
		life := float32(burstLife.Seconds())
		alpha := 1 - a/life
		if dc != nil && a < 0.12 {
			// The flash at the burst.
			dc.FilledCircle(cx, cy, (0.12-a)*size*0.5, fade(gui.RGB(255, 250, 235), 0.8))
		}
		speed := size * (0.55 + 0.25*unit(b, 2))
		turn := unit(b, 3) * 2 * math.Pi
		for k := range sparksPerBurst {
			ang := float64(turn + 2*math.Pi*float32(k)/sparksPerBurst)
			v := speed * (0.7 + 0.3*unit(b, 16+k))
			dx, dy := float32(math.Cos(ang)), float32(math.Sin(ang))
			// Air drag: the spark slows as it flies out, then gravity
			// pulls it down.
			at := func(t float32) (float32, float32) {
				d := v * (1 - float32(math.Exp(float64(-2.2*t)))) / 2.2
				return cx + dx*d, cy + dy*d + 0.5*gravity*t*t
			}
			x, y := at(a)
			if dc != nil {
				px, py := at(max(0, a-0.09))
				dc.Line(px, py, x, y, fade(color, alpha*0.6), 2.2)
				dc.FilledCircle(x, y, 2.2+1.8*alpha, fade(color, alpha))
			}
			count++
		}
	}
	return count
}

// clearedIn is the line under a win: moves and time.
func clearedIn(app *App) string {
	n := app.Game.Moves()
	unit := " moves, "
	if n == 1 {
		unit = " move, "
	}
	return "Cleared in " + strconv.Itoa(n) + unit + clock(app.ElapsedSecs) + "."
}

// fireworksVersion is the fireworks canvas version at elapsed: one step
// per frame during the show, then fixed, so the empty canvas after the
// show is drawn once and then cached.
func fireworksVersion(elapsed time.Duration) uint64 {
	return uint64(min(elapsed, fireworksEnd)/frameDelay) + 1
}

// celebration returns the fireworks and the banner over a won board of
// size aw × ah, or nil while the game is not won.
func celebration(w *gui.Window, app *App, aw, ah float32) []gui.View {
	if app.Game.Status() != engine.StatusWon {
		return nil
	}
	elapsed := w.Now().Sub(app.WinStart)
	theme := gui.CurrentTheme()

	// The banner title is a celebration, not a label: it is drawn well
	// above the theme's largest text role.
	title := theme.TextStyleDisplay
	title.Size *= 2.4
	title.Color = gui.RGB(255, 214, 102)
	body := theme.TextStyleBodyLarge

	return []gui.View{
		gui.Column(gui.ContainerCfg{
			X:          0,
			Y:          0,
			Width:      aw,
			Height:     ah,
			Sizing:     gui.FixedFixed,
			Padding:    gui.NoPadding,
			SizeBorder: gui.NoBorder,
			Content: []gui.View{
				gui.DrawCanvas(gui.DrawCanvasCfg{
					ID:      "fireworks",
					Width:   aw,
					Height:  ah,
					Sizing:  gui.FixedFixed,
					Clip:    true,
					Version: fireworksVersion(elapsed),
					OnDraw: func(dc *gui.DrawContext) {
						fireworkSparks(elapsed, aw, ah, dc)
					},
				}),
			},
		}),
		// A full-size box centres the banner on the board.
		gui.Column(gui.ContainerCfg{
			X:          0,
			Y:          0,
			Width:      aw,
			Height:     ah,
			Sizing:     gui.FixedFixed,
			Padding:    gui.NoPadding,
			SizeBorder: gui.NoBorder,
			HAlign:     gui.HAlignCenter,
			VAlign:     gui.VAlignMiddle,
			Content: []gui.View{
				gui.Column(gui.ContainerCfg{
					ID:          "win-banner",
					Color:       gui.RGBA(10, 30, 22, 225),
					ColorBorder: gui.RGBA(255, 214, 102, 200),
					SizeBorder:  gui.BorderPx(2), // ergonomics-audit:spacing — gold frame of the win banner
					Radius:      gui.RadiusLarge,
					Padding:     gui.PadAll(28), // ergonomics-audit:spacing — banner room around the large title
					Spacing:     gui.SpacingMedium,
					HAlign:      gui.HAlignCenter,
					Opacity:     gui.SomeF(min(1, float32(elapsed)/float32(bannerFadeIn))),
					Shadow: &gui.BoxShadow{
						Color:      gui.RGBA(0, 0, 0, 140),
						OffsetY:    6,
						BlurRadius: 24,
					},
					Content: []gui.View{
						gui.Text(gui.TextCfg{Text: "You Win!", TextStyle: title}),
						gui.Text(gui.TextCfg{
							Text:      clearedIn(app),
							TextStyle: body,
						}),
						actionButton("play-again", "Play again", gui.ButtonPrimary, false, newGame),
					},
				}),
			},
		}),
	}
}
