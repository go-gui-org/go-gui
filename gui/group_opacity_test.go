package gui

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/go-gui-org/go-glyph"
)

// Opacity on a container fades everything in it (#1724). Each test below draws a
// tree twice, opaque and faded, and compares the two render lists command by
// command, so a render path that ignores the fade shows up whatever it draws.

const groupFade = 0.5

// bareWrapper is an app's own View with a hand-built Shape, which has no Opacity
// set.
type bareWrapper struct{ child View }

func (b bareWrapper) Content() []View { return []View{b.child} }

func (b bareWrapper) GenerateLayout(w *Window) Layout {
	l := Layout{Shape: &Shape{Width: 100, Height: 20}}
	appendChildViews(w, &l, b.Content())
	return l
}

// fadedRender draws content inside a container with the given opacity. The focus
// is on focusID, if set, and setup runs before the frame.
func fadedRender(
	t *testing.T, opacity float32, focusID string, setup func(*Window),
	content func() []View,
) []RenderCmd {
	t.Helper()
	w := NewTestWindow(t, WindowCfg{State: new(int), Width: 400, Height: 600})
	now := goldenInstant()
	w.setVirtualNow(&now)
	view := func(*Window) View {
		return Column(ContainerCfg{
			Sizing:     FillFill,
			SizeBorder: NoBorder,
			Content: []View{Column(ContainerCfg{
				ID:      "fade",
				Sizing:  FillFill,
				Opacity: SomeF(opacity),
				Color:   RGB(10, 20, 30),
				Content: content(),
			})},
		})
	}
	w.TestRender(view)
	if focusID != "" {
		w.SetFocus(focusID)
	}
	if setup != nil {
		setup(w)
	}
	// Not view again: SetView drops the state that setup stored.
	w.TestRender(nil)
	return w.renderers
}

// assertFaded reports every command of faded whose alpha is not groupFade times
// that of opaque.
func assertFaded(t *testing.T, opaque, faded []RenderCmd) {
	t.Helper()
	if len(opaque) != len(faded) {
		t.Fatalf("%d commands opaque, %d faded", len(opaque), len(faded))
	}
	for i := range opaque {
		a, b := &opaque[i], &faded[i]
		if a.Kind != b.Kind {
			t.Fatalf("command %d: kind %v opaque, %v faded", i, a.Kind, b.Kind)
		}
		check := func(what string, from, to Color) {
			t.Helper()
			want := float64(from.A) * groupFade
			if math.Abs(float64(to.A)-want) > 1 {
				t.Errorf("command %d kind %v %s: alpha %d, want %.0f",
					i, a.Kind, what, to.A, want)
			}
		}
		// A shader body computes its own color: the wrapper fades its
		// output, by the amount in the built-in block.
		if a.Kind == RenderCustomShader {
			got := b.ShaderBuiltinsAt(1)[shaderBuiltinFade]
			if got != 1-groupFade {
				t.Errorf("command %d: shader fade %v, want %v", i, got, 1-groupFade)
			}
			continue
		}
		check("color", a.Color, b.Color)
		if a.Kind == RenderImage {
			if math.Abs(float64(b.Opacity-a.Opacity*groupFade)) > 0.01 {
				t.Errorf("command %d image: opacity %v, want %v",
					i, b.Opacity, a.Opacity*groupFade)
			}
		}
		if a.Gradient != nil {
			for j := range a.Gradient.Stops {
				check("gradient", a.Gradient.Stops[j].Color, b.Gradient.Stops[j].Color)
			}
		}
		if a.TextStylePtr != nil {
			check("text", a.TextStylePtr.Color, b.TextStylePtr.Color)
			check("text background", a.TextStylePtr.BgColor, b.TextStylePtr.BgColor)
		}
		for j := range a.VertexColors {
			check("vertex", a.VertexColors[j], b.VertexColors[j])
		}
	}
}

func TestContainerOpacityFadesItsChildren(t *testing.T) {
	text := func() View { return Text(TextCfg{Text: "hello"}) }
	rect := func(s Sizing) View {
		return Column(ContainerCfg{
			Sizing: s, Width: 40, Height: 20, Color: RGB(200, 0, 0),
			ColorBorder: RGB(0, 200, 0), SizeBorder: BorderThin,
		})
	}
	selectInput := func(w *Window) {
		setInputState(w, w.ResolveID("in")[0],
			inputState{CursorPos: 3, selectBeg: 1, selectEnd: 3})
		w.InvalidateLayout()
	}
	cases := []struct {
		name    string
		focusID string
		setup   func(*Window)
		content func() []View
		// drawn, when set, reports the command the case is about, so that a
		// widget that stops emitting it cannot pass by drawing nothing.
		drawn func(*RenderCmd) bool
	}{
		{name: "no children", content: func() []View { return nil }},
		{name: "nil children", content: func() []View { return []View{nil, text(), nil} }},
		{name: "each sizing", content: func() []View {
			return []View{rect(FitFit), rect(FixedFixed), rect(FillFit),
				rect(FixedFill), rect(FillFill)}
		}},
		{name: "text", content: func() []View {
			return []View{text(), Text(TextCfg{Text: "bg", TextStyle: TextStyle{
				Color: White, BgColor: RGB(0, 0, 200), Size: 14}})}
		}},
		{name: "disabled", content: func() []View {
			return []View{Column(ContainerCfg{Disabled: true,
				Content: []View{text(), rect(FixedFixed)}})}
		}},
		{name: "gradient, shadow and shader", content: func() []View {
			grad := &GradientDef{Stops: []GradientStop{
				{Color: RGB(255, 0, 0)}, {Color: RGB(0, 0, 255), Pos: 1}}}
			return []View{
				Column(ContainerCfg{Sizing: FixedFixed, Width: 40, Height: 20,
					Gradient: grad}),
				Column(ContainerCfg{Sizing: FixedFixed, Width: 40, Height: 20,
					Color:  White,
					Shadow: &BoxShadow{Color: RGB(0, 0, 0), BlurRadius: 4}}),
				Column(ContainerCfg{Sizing: FixedFixed, Width: 40, Height: 20,
					Color: White, Shader: &Shader{
						GLSL: "vec4 frag_color = vec4(1.0);"}}),
			}
		}},
		{name: "image and canvas", drawn: func(r *RenderCmd) bool {
			return r.Kind == RenderImage
		}, content: func() []View {
			return []View{
				Image(ImageCfg{Src: "data:image/png;base64,AAAA",
					Width: 20, Height: 20}),
				DrawCanvas(DrawCanvasCfg{ID: "cv", Width: 40, Height: 20,
					OnDraw: func(dc *DrawContext) {
						dc.FilledRect(0, 0, 40, 20, RGB(0, 255, 0))
						dc.Text(1, 1, "c", TextStyle{Color: White, Size: 12})
					}}),
			}
		}},
		{name: "focus ring", focusID: "fade:btn", drawn: func(r *RenderCmd) bool {
			return r.Kind == RenderShadow
		}, content: func() []View {
			// A button with no OnClick shows no focus cue.
			return []View{Button(ButtonCfg{ID: "btn", Label: "go",
				OnClick: func(EventCtx) {}})}
		}},
		{name: "caret and selection", focusID: "fade:in", setup: selectInput,
			drawn: func(r *RenderCmd) bool {
				return r.Kind == RenderRect && r.Color.R == 51 && r.Color.G == 153
			},
			content: func() []View {
				return []View{Input(InputCfg{ID: "in", Text: "abcdef"})}
			}},
		{name: "spelling underline", focusID: "fade:in",
			setup: func(w *Window) {
				w.textMeasurer = blockStubMeasurer{}
				StateMap[string, spellCheckState](w, nsSpellCheck, capModerate).Set(
					w.ResolveID("in")[0], spellCheckState{Text: "abcdef",
						Ranges: []SpellRange{{StartByte: 0, LenBytes: 3}}})
				w.InvalidateLayout()
			},
			drawn: func(r *RenderCmd) bool {
				c := defaultInputStyle.colorSpellError
				return r.Kind == RenderRect && r.Color.R == c.R &&
					r.Color.G == c.G && r.Color.B == c.B
			},
			content: func() []View {
				return []View{Input(InputCfg{ID: "in", Text: "abcdef",
					SpellCheck: true})}
			}},
		{name: "titled box", drawn: func(r *RenderCmd) bool {
			return r.Kind == RenderRect && r.Color.R == 200 && r.Color.B == 200
		}, content: func() []View {
			return []View{Column(ContainerCfg{Title: "T", TitleBG: RGB(200, 0, 200),
				SizeBorder: BorderThin, Content: []View{text()}})}
		}},
		{name: "scrollbar", content: func() []View {
			rows := make([]View, 60)
			for i := range rows {
				rows[i] = text()
			}
			return []View{Column(ContainerCfg{ID: "sc", Scrollable: true,
				Sizing: FillFixed, Height: 60, Content: rows})}
		}},
		{name: "float", content: func() []View {
			return []View{Column(ContainerCfg{Float: true, Color: RGB(1, 2, 3),
				Content: []View{text(), Column(ContainerCfg{Float: true,
					Content: []View{text()}})}})}
		}},
		{name: "nested fade", content: func() []View {
			return []View{Column(ContainerCfg{Opacity: SomeF(0.5), Color: White,
				Content: []View{text()}})}
		}},
		{name: "wrap", content: func() []View {
			return []View{Wrap(ContainerCfg{Sizing: FillFit,
				Content: []View{text(), rect(FixedFixed)}})}
		}},
		{name: "bare wrapper", drawn: func(r *RenderCmd) bool {
			return r.Kind == RenderText
		}, content: func() []View {
			return []View{bareWrapper{child: text()}}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			opaque := fadedRender(t, 1, c.focusID, c.setup, c.content)
			faded := fadedRender(t, groupFade, c.focusID, c.setup, c.content)
			assertFaded(t, opaque, faded)
			if c.drawn != nil && !slices.ContainsFunc(faded,
				func(r RenderCmd) bool { return c.drawn(&r) }) {
				t.Error("the command this case is about was not drawn")
			}
		})
	}
}

// Rich text is pre-shaped, so the fade is applied to a copy of its runs. The
// shaped layout itself is cached and stays as it was.
func TestOpacityFadesRichText(t *testing.T) {
	shaped := &glyph.Layout{Items: []glyph.Item{{
		Color:   glyph.Color{R: 255, A: 200},
		BgColor: glyph.Color{G: 255, A: 100}, HasBgColor: true,
	}}}
	shape := &Shape{shapeType: shapeRTF, Width: 100, Height: 20, Opacity: groupFade,
		TC: &ShapeTextConfig{rtf: &shapeRichText{rTFLayout: shaped}}}
	w := newTestWindow()
	renderRtf(shape, drawClip{Width: 400, Height: 400}, w)
	if len(w.renderers) != 1 {
		t.Fatalf("%d commands, want 1", len(w.renderers))
	}
	got := w.renderers[0].LayoutPtr.Items[0]
	if got.Color.A != 100 || got.BgColor.A != 50 {
		t.Errorf("alpha %d and %d, want 100 and 50", got.Color.A, got.BgColor.A)
	}
	if shaped.Items[0].Color.A != 200 || shaped.Items[0].BgColor.A != 100 {
		t.Error("the cached layout was changed")
	}
}

// Both shader wrappers scale the body's alpha by what the fade leaves. The Go
// side only packs the amount, so the source is what can be checked.
func TestShaderWrappersApplyTheFade(t *testing.T) {
	const fade = "_frag_out.a *= 1.0 - _gg_builtins[2].z;"
	body := "vec4 frag_color = vec4(1.0);"
	// After the texture is added, so that it fades with the body.
	src := BuildGLSLFragment(body)
	sample := strings.Index(src, "texture(tex, uv)")
	if sample < 0 || strings.Count(src, fade) != 1 ||
		strings.Index(src, fade) < sample {
		t.Error("the GLSL wrapper does not fade the sampled texture")
	}
	if shaderBuiltinFade != 2*4+2 {
		t.Errorf("slot %d is not column 2, z", shaderBuiltinFade)
	}
}

// A NaN opacity fades nothing, here as on every other path.
func TestNaNOpacityDrawsAShaderInFull(t *testing.T) {
	shape := &Shape{shapeType: shapeRectangle, Width: 40, Height: 20,
		Color: White, Opacity: float32(math.NaN()),
		fx: &shapeEffects{Shader: &Shader{GLSL: "vec4 frag_color = vec4(1.0);"}}}
	w := newTestWindow()
	renderShape(shape, ColorTransparent, drawClip{Width: 400, Height: 400}, w)
	if len(w.renderers) != 1 || w.renderers[0].Kind != RenderCustomShader {
		t.Fatalf("commands = %v, want one shader", w.renderers)
	}
	if got := w.renderers[0].ShaderBuiltinsAt(1)[shaderBuiltinFade]; got != 0 {
		t.Errorf("fade = %v, want 0", got)
	}
}

// An SVG that fails to load at render time draws its placeholder as faded as the
// SVG would have been.
func TestRenderSvgPlaceholderFades(t *testing.T) {
	shape := &Shape{shapeType: shapeSVG, Width: 40, Height: 20,
		Resource: "<svg></svg>", Opacity: 0.5}
	w := newTestWindow()
	renderSvg(shape, drawClip{Width: 400, Height: 400}, w)
	n := 0
	for _, r := range w.renderers {
		if r.Kind == RenderRect || r.Kind == RenderStrokeRect {
			n++
			if r.Color.A != 127 {
				t.Errorf("placeholder alpha = %d, want 127", r.Color.A)
			}
		}
	}
	if n != 2 {
		t.Errorf("placeholder commands = %d, want 2", n)
	}
}

// The blink toggle restores the caret from the color saved with it, which is the
// faded one.
func TestFadedCaretStaysFadedAfterABlink(t *testing.T) {
	var w *Window
	fadedRender(t, 0.5, "fade:in", func(got *Window) {
		w = got
		w.viewState.inputCursorOn.Store(true)
		w.InvalidateLayout()
	}, func() []View {
		return []View{Input(InputCfg{ID: "in", Text: "abcdef"})}
	})
	if !w.caretCmd.ok {
		t.Fatal("no caret command")
	}
	caret := func() Color { return w.renderers[w.caretCmd.idx].Color }
	want := caret()
	if want.A == 0 || want.A == 255 {
		t.Fatalf("caret alpha = %d, want a faded one", want.A)
	}
	w.viewState.inputCursorOn.Store(false)
	commandToggleCaretBlink(w)
	w.viewState.inputCursorOn.Store(true)
	commandToggleCaretBlink(w)
	if got := caret(); got != want {
		t.Errorf("caret after a blink = %v, want %v", got, want)
	}
}
