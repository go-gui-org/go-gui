package gui

import (
	"math"
	"testing"
)

// Culling of a scroll container's offscreen children (#1389). The
// viewport is the top 200 px of a 400x400 window; each card is 40 px
// tall, so card 10 starts at y=400, 200 px under the viewport and well
// past cullMargin.

const (
	cullCards   = 50
	cullViewH   = 200
	cullCardH   = 40
	cullProbeAt = 10 // index of the probe card, at y = 400
)

// cullProbeColor marks the probe card's fill, so a test can tell if it
// drew. No other card uses blue 200.
var cullProbeColor = RGB(1, 2, 200)

// cullView builds a scroll column of clipped cards. probe, when set,
// replaces card cullProbeAt.
func cullView(probe func() View) func(*Window) View {
	return func(*Window) View {
		content := make([]View, cullCards)
		for i := range content {
			if i == cullProbeAt && probe != nil {
				content[i] = probe()
				continue
			}
			content[i] = Row(ContainerCfg{
				Sizing:     FillFixed,
				Height:     cullCardH,
				Clip:       true,
				SizeBorder: NoBorder,
				Color:      RGB(10, 20, uint8(i)),
			})
		}
		return Column(ContainerCfg{
			Sizing:  FillFill,
			Padding: PaddingNone,
			Content: []View{Column(ContainerCfg{
				ID:         "scroll",
				Sizing:     FillFixed,
				Height:     cullViewH,
				Scrollable: true,
				Padding:    PaddingNone,
				Spacing:    SpacingPx(0),
				SizeBorder: NoBorder,
				Content:    content,
			})},
		})
	}
}

func cullWindow(t *testing.T) *Window {
	t.Helper()
	return NewTestWindow(t, WindowCfg{Width: 400, Height: 400})
}

func countKind(w *Window, k RenderKind) int {
	n := 0
	for _, c := range w.renderers {
		if c.Kind == k {
			n++
		}
	}
	return n
}

func drewColor(w *Window, k RenderKind, c Color) bool {
	for _, r := range w.renderers {
		if r.Kind == k && r.Color == c {
			return true
		}
	}
	return false
}

// Offscreen clipped cards emit nothing: before the cull each one pushed
// and popped a Clip that cut to nothing.
func TestScrollCullSkipsOffscreenChildren(t *testing.T) {
	w := cullWindow(t)
	w.TestRender(cullView(nil))
	visible := cullViewH / cullCardH
	// Each drawn card emits a Clip pair; the scroll container its own
	// pair, the cards near the edge within cullMargin a pair each.
	maxClips := 2*(visible+int(cullMargin)/cullCardH+2) + 4
	if got := countKind(w, RenderClip); got > maxClips {
		t.Fatalf("emitted %d Clip commands for %d visible cards, want at most %d",
			got, visible, maxClips)
	}
	// Every visible card still draws.
	for i := range visible {
		if !drewColor(w, RenderRect, RGB(10, 20, uint8(i))) {
			t.Errorf("visible card %d did not draw", i)
		}
	}
}

// Scrolling moves the cull window with the content.
func TestScrollCullFollowsScroll(t *testing.T) {
	w := cullWindow(t)
	w.TestRender(cullView(nil))
	w.ScrollVerticalTo("scroll", -800) // cards 20..24 in view
	w.TestRender(nil)
	if drewColor(w, RenderRect, RGB(10, 20, 0)) {
		t.Error("card 0, scrolled out, still drew")
	}
	if !drewColor(w, RenderRect, RGB(10, 20, 22)) {
		t.Error("card 22, scrolled in, did not draw")
	}
}

// A child outside the viewport whose own paint reaches into it is kept:
// a shadow cast into view, a transform that moves it into view, a float
// placed into view.
func TestScrollCullKeepsChildrenThatPaintIntoView(t *testing.T) {
	shadowColor := RGB(1, 2, 201)
	cases := []struct {
		name  string
		probe func() View
		kind  RenderKind
		color Color
	}{
		{"shadow", func() View {
			return Row(ContainerCfg{
				Sizing: FillFixed, Height: cullCardH, SizeBorder: NoBorder,
				Color:  cullProbeColor,
				Shadow: &BoxShadow{Color: shadowColor, OffsetY: -300, BlurRadius: 4},
			})
		}, RenderShadow, shadowColor},
		{"transform", func() View {
			return Row(ContainerCfg{
				Sizing: FillFixed, Height: cullCardH, SizeBorder: NoBorder,
				Color:     cullProbeColor,
				Transform: Translate(0, -300),
			})
		}, RenderRect, cullProbeColor},
		{"float", func() View {
			return Row(ContainerCfg{
				Sizing: FillFixed, Height: cullCardH, Clip: true, SizeBorder: NoBorder,
				Content: []View{Row(ContainerCfg{
					Float: true, FloatOffsetY: -300,
					Sizing: FixedFixed, Width: 50, Height: 20, SizeBorder: NoBorder,
					Color: cullProbeColor,
				})},
			})
		}, RenderRect, cullProbeColor},
		// The same effects one level down, inside a Row that does not clip.
		{"nested shadow", func() View {
			return Row(ContainerCfg{
				Sizing: FillFixed, Height: cullCardH, SizeBorder: NoBorder,
				Content: []View{Row(ContainerCfg{
					Sizing: FillFixed, Height: 10, SizeBorder: NoBorder,
					Shadow: &BoxShadow{Color: shadowColor, OffsetY: -300, BlurRadius: 4},
				})},
			})
		}, RenderShadow, shadowColor},
		// A Row of fixed height that does not clip, holding a taller child
		// that reaches up into view.
		{"tall descendant", func() View {
			return Row(ContainerCfg{
				Sizing: FillFixed, Height: 10, SizeBorder: NoBorder,
				Content: []View{Column(ContainerCfg{
					Sizing: FixedFixed, Width: 50, Height: 10, SizeBorder: NoBorder,
					Content: []View{Row(ContainerCfg{
						Sizing: FixedFixed, Width: 40, Height: 400,
						SizeBorder: NoBorder, Color: cullProbeColor,
						AmendLayout: func(ctx EventCtx) { ctx.Layout.Shape.Y -= 380 },
					})},
				})},
			})
		}, RenderRect, cullProbeColor},
		// A filter blur on the card spreads every child's paint.
		{"filter blur", func() View {
			return Row(ContainerCfg{
				Sizing: FillFixed, Height: 10, SizeBorder: NoBorder,
				ColorFilter: &colorFilterIdentity, BlurRadius: 40,
				// The child sits 20 px past cullMargin under the view; only
				// the blur halo reaches into it. Its own rect is cut by the
				// viewport clip, so the test looks for the filter bracket.
				Content: []View{Row(ContainerCfg{
					Sizing: FixedFixed, Width: 40, Height: 20,
					SizeBorder: NoBorder, Color: cullProbeColor,
					AmendLayout: func(ctx EventCtx) {
						ctx.Layout.Shape.Y = cullViewH + cullMargin + 20
					},
				})},
			})
		}, RenderFilterBegin, Color{}},
		{"nested transform", func() View {
			return Row(ContainerCfg{
				Sizing: FillFixed, Height: cullCardH, Clip: true, SizeBorder: NoBorder,
				Content: []View{Row(ContainerCfg{
					Sizing: FixedFixed, Width: 50, Height: 20, SizeBorder: NoBorder,
					Color: cullProbeColor, Transform: Translate(0, -300),
				})},
			})
		}, RenderRect, cullProbeColor},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := cullWindow(t)
			w.TestRender(cullView(c.probe))
			if !drewColor(w, c.kind, c.color) {
				t.Fatalf("%s painted into view was culled", c.name)
			}
		})
	}
}

// A render-only frame does not cull. Its amendOnRender hook runs after
// the cull test would, and may move a child into view; a culled child
// would skip its hook too.
func TestScrollCullOffOnRenderOnlyFrame(t *testing.T) {
	moveIn := false
	w := cullWindow(t)
	w.TestRender(cullView(func() View {
		return Row(ContainerCfg{
			Sizing: FillFixed, Height: cullCardH, SizeBorder: NoBorder,
			Color:         cullProbeColor,
			amendOnRender: true,
			AmendLayout: func(ctx EventCtx) {
				if moveIn {
					ctx.Layout.Shape.Y = 10
				}
			},
		})
	}))
	if drewColor(w, RenderRect, cullProbeColor) {
		t.Fatal("probe at y=400 drew before the move")
	}
	moveIn = true
	w.updateRenderOnly()
	if !drewColor(w, RenderRect, cullProbeColor) {
		t.Fatal("render-only frame culled a child its hook moved into view")
	}
}

func TestChildClippedOut(t *testing.T) {
	clip := drawClip{X: 0, Y: 0, Width: 100, Height: 100}
	nan := float32(math.NaN())
	box := func(y float32) *Shape { return &Shape{X: 0, Y: y, Width: 100, Height: 20} }
	cases := []struct {
		name  string
		shape *Shape
		want  bool
	}{
		{"nil", nil, false},
		{"inside", box(10), false},
		{"far below", box(300), true},
		{"far above", box(-300), true},
		{"below within margin", box(100 + cullMargin - 1), false},
		{"below past margin", box(100 + cullMargin + 1), true},
		{"nan y", box(nan), false},
		{"overdraw", &Shape{Y: 300, Width: 10, Height: 10, OverDraw: true}, false},
		{"float", &Shape{Y: 300, Width: 10, Height: 10, Float: true}, false},
		{"quarter turn", &Shape{Y: 300, Width: 10, Height: 10, QuarterTurns: 1}, false},
		{"ink overflow reaches in", &Shape{X: -300, Width: 10, Height: 10,
			inkOverflowW: 400}, false},
		{"shadow reaches in", &Shape{Y: 300, Width: 10, Height: 10,
			fx: &shapeEffects{Shadow: &BoxShadow{OffsetY: -250}}}, false},
		{"focus ring under own shadow reaches in", &Shape{Y: 300, Width: 10, Height: 10,
			fx: &shapeEffects{Shadow: &BoxShadow{BlurRadius: 1},
				focusRing: &BoxShadow{Spread: 250}}}, false},
		{"nan shadow", &Shape{Y: 300, Width: 10, Height: 10,
			fx: &shapeEffects{Shadow: &BoxShadow{BlurRadius: nan}}}, false},
		{"blur reaches in", &Shape{Y: 100 + cullMargin + 30, Width: 10, Height: 10,
			fx: &shapeEffects{BlurRadius: 20}}, false},
		{"color filter", &Shape{Y: 300, Width: 10, Height: 10,
			fx: &shapeEffects{ColorFilter: &colorFilterIdentity, BlurRadius: 70}}, false},
		{"wide group title reaches in", &Shape{X: -400, Width: 20, Height: 10,
			fx: &shapeEffects{groupTitle: &Shape{Width: 600, Height: 10}}}, false},
		// RTL: the title runs left from the right edge, and the ink
		// overflow on the right must not shrink that reach.
		{"rtl group title with ink reaches in", &Shape{X: 300, Width: 20, Height: 10,
			TextDir: TextDirRTL, inkOverflowW: 200,
			fx: &shapeEffects{groupTitle: &Shape{Width: 300, Height: 10}}}, false},
		{"short group title", &Shape{X: -400, Width: 20, Height: 10,
			fx: &shapeEffects{groupTitle: &Shape{Width: 10, Height: 10}}}, true},
		{"blur short of view", &Shape{Y: 100 + cullMargin + 30, Width: 10, Height: 10,
			fx: &shapeEffects{BlurRadius: 5}}, true},
	}
	for _, c := range cases {
		if got := childClippedOut(c.shape, clip); got != c.want {
			t.Errorf("%s: childClippedOut = %v, want %v", c.name, got, c.want)
		}
	}
}
