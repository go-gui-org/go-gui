package gui

import (
	"testing"

	"github.com/go-gui-org/go-glyph"
)

// --- renderLayout tree walking ---

func TestRenderLayoutColorFilterBracket(t *testing.T) {
	w := makeWindow()
	cf := &ColorFilter{}
	shape := &Shape{
		shapeType: shapeRectangle,
		Color:     RGB(100, 100, 100),
		Width:     50, Height: 50,
		fx: &shapeEffects{ColorFilter: cf},
	}
	layout := &Layout{Shape: shape}
	clip := makeClip(0, 0, 100, 100)

	renderLayout(layout, ColorTransparent, clip, w)

	if w.inFilter {
		t.Error("inFilter should be restored to false")
	}
	foundBegin := false
	foundEnd := false
	for _, r := range w.renderers {
		if r.Kind == RenderFilterBegin {
			foundBegin = true
		}
		if r.Kind == RenderFilterEnd {
			foundEnd = true
		}
	}
	if !foundBegin {
		t.Error("missing RenderFilterBegin")
	}
	if !foundEnd {
		t.Error("missing RenderFilterEnd")
	}
}

func TestRenderLayoutColorFilterNilFX(t *testing.T) {
	w := makeWindow()
	shape := &Shape{
		shapeType: shapeRectangle,
		Color:     RGB(100, 100, 100),
		Width:     50, Height: 50,
	}
	layout := &Layout{Shape: shape}
	clip := makeClip(0, 0, 100, 100)

	renderLayout(layout, ColorTransparent, clip, w)

	for _, r := range w.renderers {
		if r.Kind == RenderFilterBegin || r.Kind == RenderFilterEnd {
			t.Error("should not emit filter brackets with nil fx")
		}
	}
}

// A transparent container with only a shader must still emit.
// The early-out in renderShapeInner skips paintless shapes,
// so the shader counts as paint (issue #574).
func TestRenderLayoutShaderOnlyEmits(t *testing.T) {
	w := makeWindow()
	shape := &Shape{
		shapeType: shapeRectangle,
		Color:     ColorTransparent,
		Width:     50, Height: 50,
		fx: &shapeEffects{Shader: &Shader{
			Metal: "metal-body",
			GLSL:  "glsl-body",
		}},
	}
	layout := &Layout{Shape: shape}
	clip := makeClip(0, 0, 100, 100)

	renderLayout(layout, ColorTransparent, clip, w)

	for _, r := range w.renderers {
		if r.Kind == RenderCustomShader {
			return
		}
	}
	t.Error("missing RenderCustomShader for shader-only container")
}

// A transparent container with no paint must emit nothing.
func TestRenderLayoutEmptyTransparentEmitsNothing(t *testing.T) {
	w := makeWindow()
	shape := &Shape{
		shapeType: shapeRectangle,
		Color:     ColorTransparent,
		Width:     50, Height: 50,
	}
	layout := &Layout{Shape: shape}
	clip := makeClip(0, 0, 100, 100)

	renderLayout(layout, ColorTransparent, clip, w)

	if len(w.renderers) != 0 {
		t.Errorf("got %d commands, want 0", len(w.renderers))
	}
}

func TestRenderLayoutOverDrawVertical(t *testing.T) {
	w := makeWindow()
	parentClip := makeClip(0, 0, 200, 300)
	shape := &Shape{
		shapeType: shapeRectangle,
		Color:     RGB(100, 100, 100),
		X:         10, Y: 20,
		Width: 50, Height: 50,
		OverDraw:             true,
		scrollbarOrientation: ScrollbarVertical,
		shapeClip:            drawClip{X: 10, Y: 20, Width: 50, Height: 50},
	}
	layout := &Layout{Shape: shape}

	renderLayout(layout, ColorTransparent, parentClip, w)

	// Find the first RenderClip emitted for OverDraw.
	for _, r := range w.renderers {
		if r.Kind == RenderClip {
			// Vertical scrollbar: Y and Height come from parent clip.
			if r.Y != parentClip.Y {
				t.Errorf("clip Y = %f, want %f", r.Y, parentClip.Y)
			}
			if r.H != parentClip.Height {
				t.Errorf("clip H = %f, want %f", r.H, parentClip.Height)
			}
			return
		}
	}
	t.Error("no RenderClip emitted for OverDraw")
}

func TestRenderLayoutOverDrawHorizontal(t *testing.T) {
	w := makeWindow()
	parentClip := makeClip(0, 0, 200, 300)
	shape := &Shape{
		shapeType: shapeRectangle,
		Color:     RGB(100, 100, 100),
		X:         10, Y: 20,
		Width: 50, Height: 50,
		OverDraw:             true,
		scrollbarOrientation: ScrollbarHorizontal,
		shapeClip:            drawClip{X: 10, Y: 20, Width: 50, Height: 50},
	}
	layout := &Layout{Shape: shape}

	renderLayout(layout, ColorTransparent, parentClip, w)

	for _, r := range w.renderers {
		if r.Kind == RenderClip {
			if r.X != parentClip.X {
				t.Errorf("clip X = %f, want %f", r.X, parentClip.X)
			}
			if r.W != parentClip.Width {
				t.Errorf("clip W = %f, want %f", r.W, parentClip.Width)
			}
			return
		}
	}
	t.Error("no RenderClip emitted for OverDraw")
}

func TestRenderLayoutOverDrawDefault(t *testing.T) {
	w := makeWindow()
	parentClip := makeClip(0, 0, 200, 300)
	shapeClip := drawClip{X: 10, Y: 20, Width: 50, Height: 50}
	shape := &Shape{
		shapeType: shapeRectangle,
		Color:     RGB(100, 100, 100),
		X:         10, Y: 20,
		Width: 50, Height: 50,
		OverDraw:             true,
		scrollbarOrientation: ScrollbarNone,
		shapeClip:            shapeClip,
	}
	layout := &Layout{Shape: shape}

	renderLayout(layout, ColorTransparent, parentClip, w)

	for _, r := range w.renderers {
		if r.Kind == RenderClip {
			if r.X != shapeClip.X || r.Y != shapeClip.Y {
				t.Errorf("clip = (%f,%f), want (%f,%f)",
					r.X, r.Y, shapeClip.X, shapeClip.Y)
			}
			return
		}
	}
	t.Error("no RenderClip emitted for OverDraw")
}

func TestRenderLayoutClipRTLPadding(t *testing.T) {
	w := makeWindow()
	shape := &Shape{
		shapeType: shapeRectangle,
		Color:     RGB(100, 100, 100),
		X:         0, Y: 0,
		Width: 100, Height: 50,
		Clip:       true,
		TextDir:    TextDirRTL,
		Padding:    NewPadding(3, 10, 3, 5),
		SizeBorder: 2,
		shapeClip:  drawClip{X: 0, Y: 0, Width: 100, Height: 50},
	}
	layout := &Layout{Shape: shape}
	clip := makeClip(0, 0, 200, 200)

	renderLayout(layout, ColorTransparent, clip, w)

	for _, r := range w.renderers {
		if r.Kind == RenderClip {
			// RTL: padX = Padding.Right + SizeBorder = 10 + 2 = 12
			wantX := float32(12)
			if r.X != wantX {
				t.Errorf("clip X = %f, want %f (RTL)", r.X, wantX)
			}
			return
		}
	}
	t.Error("no RenderClip emitted for Clip+RTL")
}

func TestRenderLayoutRotationBracket(t *testing.T) {
	w := makeWindow()
	shape := &Shape{
		shapeType: shapeRectangle,
		Color:     RGB(100, 100, 100),
		X:         10, Y: 20,
		Width: 60, Height: 40,
		QuarterTurns: 1,
	}
	layout := &Layout{Shape: shape}
	clip := makeClip(0, 0, 200, 200)

	renderLayout(layout, ColorTransparent, clip, w)

	foundBegin := false
	foundEnd := false
	for _, r := range w.renderers {
		if r.Kind == RenderRotateBegin {
			foundBegin = true
			wantAngle := float32(90)
			if r.RotAngle != wantAngle {
				t.Errorf("angle = %f, want %f", r.RotAngle, wantAngle)
			}
			wantCX := float32(10) + 60/2
			wantCY := float32(20) + 40/2
			if r.RotCX != wantCX || r.RotCY != wantCY {
				t.Errorf("center = (%f,%f), want (%f,%f)",
					r.RotCX, r.RotCY, wantCX, wantCY)
			}
		}
		if r.Kind == RenderRotateEnd {
			foundEnd = true
		}
	}
	if !foundBegin {
		t.Error("missing RenderRotateBegin")
	}
	if !foundEnd {
		t.Error("missing RenderRotateEnd")
	}
}

func TestRenderLayoutRotationZeroNoOp(t *testing.T) {
	w := makeWindow()
	shape := &Shape{
		shapeType: shapeRectangle,
		Color:     RGB(100, 100, 100),
		X:         10, Y: 20,
		Width: 60, Height: 40,
		QuarterTurns: 0,
	}
	layout := &Layout{Shape: shape}
	clip := makeClip(0, 0, 200, 200)

	renderLayout(layout, ColorTransparent, clip, w)

	for _, r := range w.renderers {
		if r.Kind == RenderRotateBegin || r.Kind == RenderRotateEnd {
			t.Error("should not emit rotation cmds for QuarterTurns=0")
		}
	}
}

func TestRenderLayoutChildBgColorInheritance(t *testing.T) {
	w := makeWindow()
	parentColor := RGB(200, 100, 50)
	child := &Shape{
		shapeType: shapeRectangle,
		Color:     ColorTransparent,
		Width:     20, Height: 20,
	}
	parent := &Shape{
		shapeType: shapeRectangle,
		Color:     parentColor,
		Width:     100, Height: 100,
		Opacity: 1.0,
	}
	layout := &Layout{
		Shape:    parent,
		Children: []Layout{{Shape: child}},
	}
	clip := makeClip(0, 0, 200, 200)

	renderLayout(layout, ColorTransparent, clip, w)

	// Parent rect should be emitted. Child is transparent so
	// should not emit. No panic is the key assertion.
	foundParent := false
	for _, r := range w.renderers {
		if r.Kind == RenderRect && r.W == 100 && r.H == 100 {
			foundParent = true
		}
	}
	if !foundParent {
		t.Error("parent rect not found")
	}
}

func TestRenderLayoutStencilDepthClampsAt255(t *testing.T) {
	w := makeWindow()
	w.stencilDepth = 254
	shape := &Shape{
		shapeType: shapeRectangle,
		Color:     RGB(100, 100, 100),
		Width:     50, Height: 50,
		clipContents: true,
	}
	layout := &Layout{Shape: shape}
	clip := makeClip(0, 0, 200, 200)

	renderLayout(layout, ColorTransparent, clip, w)

	// Should increment to 255 and decrement back to 254.
	if w.stencilDepth != 254 {
		t.Errorf("stencilDepth = %d, want 254", w.stencilDepth)
	}

	// Verify the stencil bracket was emitted with depth 255.
	found := false
	for _, r := range w.renderers {
		if r.Kind == RenderStencilBegin && r.StencilDepth == 255 {
			found = true
		}
	}
	if !found {
		t.Error("expected RenderStencilBegin with depth 255")
	}
}

// --- renderText nil-safe fallbacks ---

func TestRenderTextEmptyFocusedEmitsCursor(t *testing.T) {
	w := makeWindowWithScratch()
	w.viewState.focusID.Store("f100")
	w.viewState.inputCursorOn.Store(true)
	style := defaultTextStyle
	shape := &Shape{
		shapeType: shapeText,
		Focusable: true, ID: "f100",
		Width: 100, Height: 20,
		Opacity: 1.0,
		TC: &ShapeTextConfig{
			Text:      "",
			TextStyle: &style,
		},
	}
	clip := makeClip(0, 0, 200, 200)

	renderText(shape, clip, w)

	found := false
	for _, r := range w.renderers {
		if r.Kind == RenderRect && r.Fill {
			found = true
		}
	}
	if !found {
		t.Error("cursor rect not emitted for empty focused text")
	}
}

func TestRenderTextEmptyUnfocusedNoOutput(t *testing.T) {
	w := makeWindowWithScratch()
	style := defaultTextStyle
	shape := &Shape{
		shapeType: shapeText,
		Focusable: true, ID: "f100",
		Width: 100, Height: 20,
		Opacity: 1.0,
		TC: &ShapeTextConfig{
			Text:      "",
			TextStyle: &style,
		},
	}
	clip := makeClip(0, 0, 200, 200)

	renderText(shape, clip, w)

	if len(w.renderers) != 0 {
		t.Errorf("got %d renderers, want 0 for empty unfocused text",
			len(w.renderers))
	}
}

func TestRenderTextOutsideClipSkips(t *testing.T) {
	w := makeWindowWithScratch()
	style := TextStyle{Color: RGB(255, 255, 255), Size: 16}
	shape := &Shape{
		shapeType: shapeText,
		X:         500, Y: 500,
		Width: 100, Height: 20,
		Opacity: 1.0,
		TC: &ShapeTextConfig{
			Text:      "hello",
			TextStyle: &style,
		},
	}
	clip := makeClip(0, 0, 100, 100)

	renderText(shape, clip, w)

	if len(w.renderers) != 0 {
		t.Errorf("got %d renderers, want 0 for out-of-clip text",
			len(w.renderers))
	}
}

func TestRenderTextZeroAlphaSkips(t *testing.T) {
	w := makeWindowWithScratch()
	style := TextStyle{Color: RGBA(255, 255, 255, 0), Size: 16}
	shape := &Shape{
		shapeType: shapeText,
		Width:     100, Height: 20,
		Opacity: 1.0,
		TC: &ShapeTextConfig{
			Text:      "invisible",
			TextStyle: &style,
		},
	}
	clip := makeClip(0, 0, 200, 200)

	renderText(shape, clip, w)

	if len(w.renderers) != 0 {
		t.Errorf("got %d renderers, want 0 for zero alpha text",
			len(w.renderers))
	}
}

func TestRenderTextPlaceholderCursor(t *testing.T) {
	w := makeWindowWithScratch()
	w.viewState.focusID.Store("f200")
	w.viewState.inputCursorOn.Store(true)
	style := TextStyle{Color: RGB(128, 128, 128), Size: 16}
	shape := &Shape{
		shapeType: shapeText,
		Focusable: true, ID: "f200",
		Width: 100, Height: 20,
		Opacity: 1.0,
		TC: &ShapeTextConfig{
			Text:              "Enter name",
			textIsPlaceholder: true,
			TextStyle:         &style,
		},
	}
	clip := makeClip(0, 0, 200, 200)

	renderText(shape, clip, w)

	// Should emit text + cursor. Cursor uses empty string for
	// positioning when placeholder.
	foundText := false
	foundCursor := false
	for _, r := range w.renderers {
		if r.Kind == RenderText {
			foundText = true
		}
		if r.Kind == RenderRect && r.Fill && r.W < 5 {
			foundCursor = true
		}
	}
	if !foundText {
		t.Error("placeholder text not emitted")
	}
	if !foundCursor {
		t.Error("cursor not emitted for focused placeholder")
	}
}

// --- renderInputCursor fallback ---

func TestRenderInputCursorNotFocusedSkips(t *testing.T) {
	w := makeWindow()
	w.viewState.focusID.Store("f999")
	style := defaultTextStyle
	shape := &Shape{
		Focusable: true, ID: "f100",
		TC: &ShapeTextConfig{TextStyle: &style},
	}

	renderInputCursor(shape, "hello", 0, 0, nil, false, w)

	if len(w.renderers) != 0 {
		t.Error("cursor should not render when not focused")
	}
}

func TestRenderInputCursorBlinkOffEmitsTransparent(t *testing.T) {
	w := makeWindow()
	w.viewState.focusID.Store("f100")
	w.viewState.inputCursorOn.Store(false)
	style := defaultTextStyle
	shape := &Shape{
		Focusable: true, ID: "f100", Opacity: 1,
		TC: &ShapeTextConfig{TextStyle: &style},
	}

	renderInputCursor(shape, "hello", 0, 0, nil, false, w)

	if len(w.renderers) != 1 {
		t.Fatalf("cursor should emit one transparent rect, got %d", len(w.renderers))
	}
	if w.renderers[0].Color != ColorTransparent {
		t.Error("cursor should be transparent when blink off")
	}
	if !w.caretCmd.ok {
		t.Error("blink-off caret must still be recorded for the in-place toggle")
	}
	if w.caretCmd.color != style.Color {
		t.Error("recorded color must be the caret color, not transparent")
	}
}

// A background window draws no caret, but still emits the rect so the
// render list keeps one shape across focus states (issue #404).
func TestRenderInputCursorWindowUnfocusedEmitsTransparent(t *testing.T) {
	w := makeWindow()
	w.focused = false
	w.viewState.focusID.Store("f100")
	w.viewState.inputCursorOn.Store(true)
	style := defaultTextStyle
	shape := &Shape{
		Focusable: true, ID: "f100",
		TC: &ShapeTextConfig{TextStyle: &style},
	}

	renderInputCursor(shape, "hello", 0, 0, nil, false, w)

	if len(w.renderers) != 1 {
		t.Fatalf("cursor should emit one transparent rect, got %d", len(w.renderers))
	}
	if w.renderers[0].Color != ColorTransparent {
		t.Error("cursor should be transparent while the window is unfocused")
	}
}

// The in-place blink toggle honours the same gate — a Pulsar keeps the
// blink animation alive in a background window.
func TestCommandToggleCaretBlinkWindowUnfocused(t *testing.T) {
	w := makeWindow()
	w.focused = false
	w.viewState.inputCursorOn.Store(true)
	w.caretCmd = caretCmdState{idx: 0, color: RGB(0, 255, 0), ok: true}
	w.renderers = []RenderCmd{{Kind: RenderRect, Color: RGB(1, 2, 3)}}

	commandToggleCaretBlink(w)

	if w.renderers[0].Color != ColorTransparent {
		t.Error("toggle must not paint the caret in an unfocused window")
	}
}

func TestRenderInputCursorFallbackPosition(t *testing.T) {
	w := makeWindow()
	w.viewState.focusID.Store("f100")
	w.viewState.inputCursorOn.Store(true)
	style := TextStyle{Color: RGB(0, 0, 0), Size: 14}
	shape := &Shape{
		Focusable: true, ID: "f100",
		TC: &ShapeTextConfig{TextStyle: &style},
	}
	setInputState(w, "f100", inputState{CursorPos: 3})

	renderInputCursor(shape, "hello", 10, 20, nil, false, w)

	if len(w.renderers) == 0 {
		t.Fatal("expected cursor rect via fallback")
	}
	r := w.renderers[0]
	// Fallback: X = baseX + runeCount("hel") * size * 0.6
	wantX := float32(10) + 3*14*0.6
	if !f32AreClose(r.X, wantX) {
		t.Errorf("cursor X = %f, want %f", r.X, wantX)
	}
	if r.Y != 20 {
		t.Errorf("cursor Y = %f, want 20", r.Y)
	}
}

// --- renderInputSelection fallback ---

func TestRenderInputSelectionEqualBegEndSkips(t *testing.T) {
	w := makeWindow()
	style := defaultTextStyle
	shape := &Shape{
		TC: &ShapeTextConfig{
			Text:       "hello",
			textSelBeg: 2,
			textSelEnd: 2,
			TextStyle:  &style,
		},
	}

	renderInputSelection(shape, "hello", 0, 0,
		nil, false, makeClip(0, 0, 800, 600), w)

	if len(w.renderers) != 0 {
		t.Error("no selection highlight for equal beg/end")
	}
}

func TestRenderInputSelectionFallbackEmitsRect(t *testing.T) {
	w := makeWindow()
	style := TextStyle{Color: RGB(0, 0, 0), Size: 14}
	shape := &Shape{
		TC: &ShapeTextConfig{
			Text:       "hello",
			textSelBeg: 1,
			textSelEnd: 3,
			TextStyle:  &style,
		},
	}

	renderInputSelection(shape, "hello", 10, 20,
		nil, false, makeClip(0, 0, 800, 600), w)

	if len(w.renderers) != 1 {
		t.Fatalf("got %d renderers, want 1 selection rect",
			len(w.renderers))
	}
	r := w.renderers[0]
	if r.Kind != RenderRect || !r.Fill {
		t.Error("expected filled rect for selection highlight")
	}
	// Fallback: width proportional to rune positions.
	x0 := float32(1) * 14 * 0.6
	x1 := float32(3) * 14 * 0.6
	wantW := x1 - x0
	if !f32AreClose(r.W, wantW) {
		t.Errorf("selection W = %f, want %f", r.W, wantW)
	}
}

// --- renderInputSelection: the highlight's vertical overhang ---

// TestRenderInputSelectionOverhang pins the browser-style overhang: the
// highlight grows beyond the line box, more above than below, so the
// affordance clears the ink the way a browser's selection looks. The
// top share is the larger one: the ink of ascender letters reaches
// nearly to the box top, while the descender ink stops short of the
// box bottom, so an even split reads as hugging the letters above.
// Both arms pad by the same shares of their own height, so the
// test-only fallback cannot disagree with the shaped path (the golden
// input_selection case pins the fallback arm end to end).
func TestRenderInputSelectionOverhang(t *testing.T) {
	const text = "hello world"
	clip := makeClip(0, 0, 800, 600)

	// Shaped arm: makeCharLayout's one line box is Y 0..20 and the
	// selection covers chars 2..6, x 20..70. The rect must pad 6% of
	// the box height above (1.2) and 3% below (0.6), and move
	// nowhere else.
	w := makeWindow()
	style := defaultTextStyle
	gl := makeCharLayout(text)
	blk := newTextBlockFromLayout(text, &gl, 0, style,
		TextModeSingleLine, w)
	shape := &Shape{TC: &ShapeTextConfig{
		Text: text, TextStyle: &style,
		textSelBeg: 2, textSelEnd: 7,
	}}
	renderInputSelection(shape, text, 10, 20, blk, true, clip, w)
	if len(w.renderers) != 1 {
		t.Fatalf("got %d renderers, want the one selection rect",
			len(w.renderers))
	}
	r := w.renderers[0]
	if !f32AreClose(r.X, 30) || !f32AreClose(r.W, 50) {
		t.Errorf("selection X/W = %v/%v, want 30/50: the overhang is "+
			"vertical only", r.X, r.W)
	}
	if !f32AreClose(r.Y, 18.8) {
		t.Errorf("selection Y = %v, want 18.8 (the 6%% top share "+
			"above the line box)", r.Y)
	}
	if !f32AreClose(r.H, 21.8) {
		t.Errorf("selection H = %v, want 21.8 (line box 20 + 6%% "+
			"above + 3%% below)", r.H)
	}

	// Fallback arm (nil measurer): the rect is the font-height
	// approximation, and it pads by the same shares of its height.
	w2 := makeWindow()
	szStyle := TextStyle{Color: RGB(0, 0, 0), Size: 14}
	shape2 := &Shape{TC: &ShapeTextConfig{
		Text: text, TextStyle: &szStyle,
		textSelBeg: 1, textSelEnd: 3,
	}}
	renderInputSelection(shape2, text, 10, 20, nil, false, clip, w2)
	if len(w2.renderers) != 1 {
		t.Fatalf("fallback got %d renderers, want 1", len(w2.renderers))
	}
	fh := fontHeight(szStyle, w2)
	padTop := fh * 0.06
	padBottom := fh * 0.03
	r2 := w2.renderers[0]
	if !f32AreClose(r2.Y, 20-padTop) {
		t.Errorf("fallback Y = %v, want %v (the top share above)",
			r2.Y, 20-padTop)
	}
	if !f32AreClose(r2.H, fh+padTop+padBottom) {
		t.Errorf("fallback H = %v, want %v (box %v + 6%% above + "+
			"3%% below)", r2.H, fh+padTop+padBottom, fh)
	}
}

// TestRenderInputSelectionNoOverlapOnAbuttingLines pins the seam rule
// (the #1591 review finding): with the line advance equal to the box
// height, two selected lines abut, and padding both rects would
// double-paint their shared boundary — a darker band at the selection
// color's alpha. The padded rects must instead hand off exactly at the
// seam, keeping the full overhang on the selection's outer edges only.
func TestRenderInputSelectionNoOverlapOnAbuttingLines(t *testing.T) {
	w := makeWindow()
	style := defaultTextStyle
	// Two lines of two chars; the line boxes abut at y 20.
	charRects := make([]glyph.CharRect, 0, 4)
	charRectByIndex := make(map[int]int, 4)
	for i := range 4 {
		lineY := float32(0)
		if i >= 2 {
			lineY = 20
		}
		charRects = append(charRects, glyph.CharRect{
			Rect: glyph.Rect{
				X: float32(i%2) * 10, Y: lineY, Width: 10, Height: 20,
			},
			Index: i,
		})
		charRectByIndex[i] = i
	}
	gl := glyph.Layout{
		Text:            "abcd",
		CharRects:       charRects,
		CharRectByIndex: charRectByIndex,
		Lines: []glyph.Line{
			{StartIndex: 0, Length: 2, Rect: glyph.Rect{Width: 20, Height: 20}},
			{StartIndex: 2, Length: 2, Rect: glyph.Rect{Y: 20, Width: 20, Height: 20}},
		},
		Width:  20,
		Height: 40,
	}
	blk := newTextBlockFromLayout("abcd", &gl, 0, style,
		TextModeSingleLine, w)
	shape := &Shape{TC: &ShapeTextConfig{
		Text: "abcd", TextStyle: &style,
		textSelBeg: 0, textSelEnd: 4,
	}}
	renderInputSelection(shape, "abcd", 0, 0, blk, true,
		makeClip(0, 0, 800, 600), w)
	if len(w.renderers) != 2 {
		t.Fatalf("got %d selection rects, want one per line",
			len(w.renderers))
	}
	top, bot := w.renderers[0], w.renderers[1]
	// The first line keeps the full overhang: box 20 + 6% above
	// (1.2) + 3% below (0.6).
	if !f32AreClose(top.Y, -1.2) || !f32AreClose(top.H, 21.8) {
		t.Errorf("top rect Y/H = %v/%v, want -1.2/21.8 (full pads)",
			top.Y, top.H)
	}
	// The second line hands off exactly at the first line's padded
	// bottom — the seam is painted once — and keeps its own outer
	// bottom pad.
	if !f32AreClose(bot.Y, top.Y+top.H) {
		t.Errorf("bottom rect Y = %v, want %v (the top rect's "+
			"padded bottom: no double-painted seam)",
			bot.Y, top.Y+top.H)
	}
	if !f32AreClose(bot.H, 20.0) {
		t.Errorf("bottom rect H = %v, want 20.0 (to the padded "+
			"outer bottom 40.6)", bot.H)
	}
}

// TestRenderInputSelectionMidLineStartSpans pins the partition rule
// (the #1591 review, round 2): a selection that starts halfway through
// its first line and covers the next leaves the next line's uncovered
// span the topmost painted thing there — it keeps its full top pad —
// while the span under the first line's rect hands off at the seam.
func TestRenderInputSelectionMidLineStartSpans(t *testing.T) {
	w := makeWindow()
	style := defaultTextStyle
	// Two lines of ten chars; the selection starts at byte 5, so the
	// first line's rect covers x 50..100 and the second line's covers
	// the full x 0..100.
	const text = "0123456789abcdefghij"
	charRects := make([]glyph.CharRect, 0, 20)
	charRectByIndex := make(map[int]int, 20)
	for i := range 20 {
		lineY := float32(0)
		if i >= 10 {
			lineY = 20
		}
		charRects = append(charRects, glyph.CharRect{
			Rect: glyph.Rect{
				X: float32(i%10) * 10, Y: lineY, Width: 10, Height: 20,
			},
			Index: i,
		})
		charRectByIndex[i] = i
	}
	gl := glyph.Layout{
		Text:            text,
		CharRects:       charRects,
		CharRectByIndex: charRectByIndex,
		Lines: []glyph.Line{
			{StartIndex: 0, Length: 10, Rect: glyph.Rect{Width: 100, Height: 20}},
			{StartIndex: 10, Length: 10, Rect: glyph.Rect{Y: 20, Width: 100, Height: 20}},
		},
		Width:  100,
		Height: 40,
	}
	blk := newTextBlockFromLayout(text, &gl, 0, style,
		TextModeSingleLine, w)
	shape := &Shape{TC: &ShapeTextConfig{
		Text: text, TextStyle: &style,
		textSelBeg: 5, textSelEnd: 20,
	}}
	renderInputSelection(shape, text, 0, 0, blk, true,
		makeClip(0, 0, 800, 600), w)
	if len(w.renderers) != 3 {
		t.Fatalf("got %d selection rects, want the line-1 rect plus "+
			"the line-2 rect split into its covered and uncovered "+
			"spans", len(w.renderers))
	}
	// Line 1, x 50..100: full pads, box 20 + 1.2 + 0.6.
	r1 := w.renderers[0]
	if !f32AreClose(r1.X, 50) || !f32AreClose(r1.W, 50) ||
		!f32AreClose(r1.Y, -1.2) || !f32AreClose(r1.H, 21.8) {
		t.Errorf("line-1 rect X/Y/W/H = %v/%v/%v/%v, want "+
			"50/-1.2/50/21.8", r1.X, r1.Y, r1.W, r1.H)
	}
	// Line 2, x 0..50: nothing painted above it, so it is the
	// topmost thing there — the full top pad applies.
	r2 := w.renderers[1]
	if !f32AreClose(r2.X, 0) || !f32AreClose(r2.W, 50) ||
		!f32AreClose(r2.Y, 18.8) || !f32AreClose(r2.H, 21.8) {
		t.Errorf("uncovered span X/Y/W/H = %v/%v/%v/%v, want "+
			"0/18.8/50/21.8 (full pads)", r2.X, r2.Y, r2.W, r2.H)
	}
	// Line 2, x 50..100: under line 1's rect, so it hands off at that
	// rect's padded bottom — no double-painted seam.
	r3 := w.renderers[2]
	if !f32AreClose(r3.X, 50) || !f32AreClose(r3.W, 50) ||
		!f32AreClose(r3.Y, r1.Y+r1.H) {
		t.Errorf("covered span X/Y/W = %v/%v/%v, want 50/%v/50 "+
			"(the line-1 rect's padded bottom)",
			r3.X, r3.Y, r3.W, r1.Y+r1.H)
	}
	if !f32AreClose(r3.H, 20.0) {
		t.Errorf("covered span H = %v, want 20.0 (to the padded "+
			"outer bottom 40.6)", r3.H)
	}
}

// --- renderRtf: RTFFlatText selection highlight ---

// makeCharLayout builds a glyph.Layout with CharRects for each byte of text
// (ASCII assumed: one byte per char). Each char is 10px wide, 20px tall.
// GetSelectionRects uses CharRects/Lines, not Items, so this is sufficient.
func makeCharLayout(text string) glyph.Layout {
	n := len(text)
	charRects := make([]glyph.CharRect, n)
	charRectByIndex := make(map[int]int, n)
	for i := range n {
		charRects[i] = glyph.CharRect{
			Rect:  glyph.Rect{X: float32(i) * 10, Y: 0, Width: 10, Height: 20},
			Index: i,
		}
		charRectByIndex[i] = i
	}
	return glyph.Layout{
		Text:            text,
		CharRects:       charRects,
		CharRectByIndex: charRectByIndex,
		Lines: []glyph.Line{{
			StartIndex: 0,
			Length:     n,
			Rect:       glyph.Rect{X: 0, Y: 0, Width: float32(n) * 10, Height: 20},
		}},
		Width:  float32(n) * 10,
		Height: 20,
	}
}

func TestRenderRtf_SelectionHighlight_Emitted(t *testing.T) {
	w := makeWindow()
	const text = "hello world"
	gl := makeCharLayout(text)
	style := defaultTextStyle
	shape := &Shape{
		shapeType: shapeRTF,
		Width:     float32(len(text)) * 10, Height: 20,
		Opacity: 1.0,
		TC: &ShapeTextConfig{
			textSelBeg: 2,
			textSelEnd: 7,
			TextStyle:  &style,
			rtf: &shapeRichText{
				rTFLayout:   &gl,
				rTFFlatText: text,
			},
		},
	}
	clip := makeClip(0, 0, 200, 200)
	renderRtf(shape, clip, w)

	found := false
	for _, r := range w.renderers {
		if r.Kind == RenderRect && r.Fill {
			found = true
		}
	}
	if !found {
		t.Error("expected selection highlight rect when RTFFlatText is set and selection is non-empty")
	}
}

func TestRenderRtf_EmptyRtfFlatText_NoSelectionHighlight(t *testing.T) {
	w := makeWindow()
	const text = "hello world"
	gl := makeCharLayout(text)
	style := defaultTextStyle
	shape := &Shape{
		shapeType: shapeRTF,
		Width:     float32(len(text)) * 10, Height: 20,
		Opacity: 1.0,
		TC: &ShapeTextConfig{
			textSelBeg: 2,
			textSelEnd: 7,
			TextStyle:  &style,
			rtf: &shapeRichText{
				rTFLayout:   &gl,
				rTFFlatText: "", // empty → renderInputSelection not called
			},
		},
	}
	clip := makeClip(0, 0, 200, 200)
	renderRtf(shape, clip, w)

	for _, r := range w.renderers {
		if r.Kind == RenderRect && r.Fill {
			t.Error("should not emit selection highlight when RTFFlatText is empty")
			return
		}
	}
}

// --- Utility functions ---

func TestTextStyleOrDefaultNilTC(t *testing.T) {
	shape := &Shape{}
	got := textStyleOrDefault(shape)
	if got != defaultTextStyle {
		t.Error("expected defaultTextStyle for nil TC")
	}
}

func TestTextStyleOrDefaultNilTextStyle(t *testing.T) {
	shape := &Shape{TC: &ShapeTextConfig{}}
	got := textStyleOrDefault(shape)
	if got != defaultTextStyle {
		t.Error("expected defaultTextStyle for nil TextStyle")
	}
}

func TestFontHeightFallbackZeroSize(t *testing.T) {
	w := makeWindow()
	style := TextStyle{Size: 0}
	got := fontHeight(style, w)
	if got != 16 {
		t.Errorf("fontHeight = %f, want 16", got)
	}
}

func TestFontHeightFallbackWithSize(t *testing.T) {
	w := makeWindow()
	style := TextStyle{Size: 14}
	got := fontHeight(style, w)
	// Shares fallbackLineHeight with view_text.go sizing, so the
	// headless box agrees between layout and optical centring.
	want := fallbackLineHeight(style)
	if !f32AreClose(got, want) {
		t.Errorf("fontHeight = %f, want %f", got, want)
	}
}

func TestTextWidthFallbackPasswordMask(t *testing.T) {
	w := makeWindow()
	style := TextStyle{Size: 14}
	tc := &ShapeTextConfig{textIsPassword: true}
	got := textWidthFallback("abc", 3, tc, style, w, false)
	// Password: 3 mask chars * size * 0.6
	want := float32(3) * 14 * 0.6
	if !f32AreClose(got, want) {
		t.Errorf("textWidthFallback = %f, want %f", got, want)
	}
	// textAlreadyMasked: the render path hands in text masked at the
	// top of the frame. The width is identical either way (a mask is
	// one bullet per rune, so masking bullets changes nothing), so
	// only the allocation distinguishes the two paths — assert that,
	// not the width, or the flag can be deleted with the test green.
	// The offset is a byte offset of the text as drawn: three bullets.
	masked := maskPassword("abc")
	if got = textWidthFallback(masked, len(masked), tc, style, w, true); !f32AreClose(got, want) {
		t.Errorf("pre-masked textWidthFallback = %f, want %f", got, want)
	}
	if n := testing.AllocsPerRun(100, func() {
		sinkWidth = textWidthFallback(masked, len(masked), tc, style, w, true)
	}); n != 0 {
		t.Errorf("pre-masked allocs = %v, want 0 (no second mask)", n)
	}
	if n := testing.AllocsPerRun(100, func() {
		sinkWidth = textWidthFallback(masked, 3, tc, style, w, false)
	}); n == 0 {
		t.Error("unmasked path must still allocate a mask; " +
			"if it does not, the flag is measuring nothing")
	}
}

var sinkWidth float32

// TestRenderLayoutPanicUnwindRestoresState drives a panic through a
// node holding every bracket (filter, clip, stencil, rotate): the
// panic must propagate, but window state must be restored and the
// emitted list must stay balanced.
func TestRenderLayoutPanicUnwindRestoresState(t *testing.T) {
	w := makeWindow()
	cf := &ColorFilter{}
	parent := &Layout{Shape: &Shape{
		shapeType: shapeRectangle,
		Color:     RGB(100, 100, 100),
		X:         10, Y: 10, Width: 50, Height: 50,
		Clip:         true,
		clipContents: true,
		QuarterTurns: 1,
		fx:           &shapeEffects{ColorFilter: cf},
	}}
	// Nil child shape panics on entry (framework-bug simulation).
	parent.Children = []Layout{{Shape: nil}}
	clip := makeClip(0, 0, 200, 200)

	func() {
		defer func() {
			if recover() == nil {
				t.Error("expected panic from nil child shape")
			}
		}()
		renderLayout(parent, ColorTransparent, clip, w)
	}()

	if w.inFilter {
		t.Error("inFilter leaked by panic unwind")
	}
	if w.stencilDepth != 0 {
		t.Errorf("stencilDepth = %d, want 0", w.stencilDepth)
	}
	if w.clipRadius != 0 {
		t.Errorf("clipRadius = %v, want 0", w.clipRadius)
	}
	counts := map[RenderKind]int{}
	for _, r := range w.renderers {
		counts[r.Kind]++
	}
	for _, tc := range []struct {
		begin, end RenderKind
		name       string
	}{
		{RenderFilterBegin, RenderFilterEnd, "filter"},
		{RenderStencilBegin, RenderStencilEnd, "stencil"},
		{RenderRotateBegin, RenderRotateEnd, "rotate"},
	} {
		if counts[tc.begin] != 1 || counts[tc.end] != 1 {
			t.Errorf("%s bracket unbalanced: begin=%d end=%d",
				tc.name, counts[tc.begin], counts[tc.end])
		}
	}
}
