package gui

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/go-gui-org/go-glyph"
)

type rtfStubTextMeasurer struct {
	layout glyph.Layout
}

func (m *rtfStubTextMeasurer) TextWidth(text string, style TextStyle) float32 {
	return float32(len(text)) * style.Size * 0.5
}

func (m *rtfStubTextMeasurer) TextHeight(_ string, style TextStyle) float32 {
	return style.Size * 1.2
}

func (m *rtfStubTextMeasurer) FontAscent(style TextStyle) float32 {
	return style.Size * 0.8
}

func (m *rtfStubTextMeasurer) FontHeight(style TextStyle) float32 {
	return style.Size * 1.2
}

func (m *rtfStubTextMeasurer) LayoutText(
	_ string, style TextStyle, _ float32,
) (glyph.Layout, error) {
	return glyph.Layout{Height: style.Size * 1.2}, nil
}

func (m *rtfStubTextMeasurer) LayoutRichText(
	_ glyph.RichText, _ glyph.TextConfig,
) (glyph.Layout, error) {
	return m.layout, nil
}

// rtfCaptureMeasurer records the TextConfig passed to LayoutRichText
// so tests can assert on the derived glyph BlockStyle.
type rtfCaptureMeasurer struct {
	rtfStubTextMeasurer
	gotConfig glyph.TextConfig
}

func (m *rtfCaptureMeasurer) LayoutRichText(
	_ glyph.RichText, cfg glyph.TextConfig,
) (glyph.Layout, error) {
	m.gotConfig = cfg
	return m.layout, nil
}

// TestLayoutWrapRTFLineSpacing verifies the gui base-style LineSpacing
// reaches glyph's BlockStyle — it lives on BlockStyle, not TextStyle,
// so ToGlyphStyle drops it and it must be carried via RTFLineSpacing.
func TestLayoutWrapRTFLineSpacing(t *testing.T) {
	m := &rtfCaptureMeasurer{
		rtfStubTextMeasurer: rtfStubTextMeasurer{
			layout: glyph.Layout{Width: 80, Height: 24},
		},
	}
	w := &Window{windowBackend: windowBackend{textMeasurer: m}}

	rt := RichText{Runs: []RichTextRun{{Text: "hi", Style: TextStyle{Size: 12}}}}
	shape := &Shape{
		shapeType: shapeRTF,
		Width:     100,
		TC: &ShapeTextConfig{
			TextMode: TextModeWrap,
			rtf: &shapeRichText{
				rTFBaseStyle:   glyph.TextStyle{Size: 12},
				rTFLineSpacing: 3,
				rTFRuns:        &rt,
			},
		},
	}

	layoutWrapRTF(shape, shape.TC, w)

	if got := m.gotConfig.Block.LineSpacing; got != 3 {
		t.Fatalf("Block.LineSpacing = %v, want 3", got)
	}
}

func TestRtfHitTestLogic(t *testing.T) {
	item := glyph.Item{
		X: 10, Y: 20, Width: 50,
		Ascent: 12, Descent: 4,
	}
	r := rtfRunRect(item)
	if r.X != 10 || r.Width != 50 {
		t.Fatalf("rect X/W: got %v/%v", r.X, r.Width)
	}
	// Y = run.Y - Ascent = 20 - 12 = 8.
	if r.Y != 8 {
		t.Fatalf("rect Y: expected 8, got %v", r.Y)
	}
	// Height = Ascent + Descent = 16.
	if r.Height != 16 {
		t.Fatalf("rect Height: expected 16, got %v", r.Height)
	}

	// Point inside.
	if !rtfHitTest(item, 30, 15) {
		t.Error("expected hit at (30,15)")
	}
	// Point outside.
	if rtfHitTest(item, 5, 5) {
		t.Error("expected miss at (5,5)")
	}
}

// --- RTF tooltip tests ---

func makeRtfTooltipLayout() (*Layout, *Window) {
	w := &Window{}
	rt := RichText{
		Runs: []RichTextRun{
			{Text: "hello", Tooltip: "tip text"},
		},
	}
	glyphLayout := glyph.Layout{
		Width:  100,
		Height: 20,
		Items: []glyph.Item{
			{
				X: 10, Y: 12, Width: 40,
				Ascent: 12, Descent: 4,
				StartIndex: 0,
			},
		},
	}
	l := &Layout{
		Shape: &Shape{
			shapeType: shapeRTF,
			X:         100,
			Y:         200,
			Width:     100,
			Height:    20,
			TC: &ShapeTextConfig{
				rtf: &shapeRichText{
					rTFLayout: &glyphLayout,
					rTFRuns:   &rt,
				},
			},
		},
	}
	return l, w
}

func TestRtfMouseMoveSetTooltipState(t *testing.T) {
	l, w := makeRtfTooltipLayout()
	e := &Event{MouseX: 20, MouseY: 5}
	rtfMouseMove(EventCtx{l, e, w})

	ts := &w.viewState.tooltip
	if ts.hoverID != "tip text" {
		t.Errorf("hoverID = %q, want 'tip text'", ts.hoverID)
	}
	if ts.text != "tip text" {
		t.Errorf("text = %q, want 'tip text'", ts.text)
	}
	if ts.bounds == (drawClip{}) {
		t.Error("bounds should be set")
	}
	if ts.floatOffsetX == 0 {
		t.Error("floatOffsetX should be set")
	}
	if ts.blockKey == 0 {
		t.Error("blockKey should be set")
	}
	if !e.IsHandled {
		t.Error("expected event handled")
	}
}

func TestRtfMouseMoveClearsOnNonTooltipRun(t *testing.T) {
	w := &Window{}
	w.viewState.tooltip.hoverID = "old"
	w.viewState.tooltip.text = "old text"
	w.viewState.tooltip.id = "old"

	rt := RichText{
		Runs: []RichTextRun{
			{Text: "plain"},
		},
	}
	glyphLayout := glyph.Layout{
		Width:  100,
		Height: 20,
		Items: []glyph.Item{
			{
				X: 10, Y: 12, Width: 40,
				Ascent: 12, Descent: 4,
				StartIndex: 0,
			},
		},
	}
	l := &Layout{
		Shape: &Shape{
			shapeType: shapeRTF,
			X:         0,
			Y:         0,
			Width:     100,
			Height:    20,
			TC: &ShapeTextConfig{
				rtf: &shapeRichText{
					rTFLayout: &glyphLayout,
					rTFRuns:   &rt,
				},
			},
		},
	}
	e := &Event{MouseX: 20, MouseY: 5}
	rtfMouseMove(EventCtx{l, e, w})

	ts := &w.viewState.tooltip
	if ts.text != "" {
		t.Errorf("text = %q, want empty", ts.text)
	}
	if ts.hoverID != "" {
		t.Errorf("hoverID = %q, want empty", ts.hoverID)
	}
}

func TestRtfMouseMoveUnderlineWithoutLinkDoesNotSetPointingHand(t *testing.T) {
	w := &Window{}
	rt := RichText{
		Runs: []RichTextRun{
			{Text: "underlined", Style: TextStyle{Underline: true}},
		},
	}
	glyphLayout := glyph.Layout{
		Width:  100,
		Height: 20,
		Items: []glyph.Item{
			{
				X: 10, Y: 12, Width: 60,
				Ascent: 12, Descent: 4,
				StartIndex:   0,
				HasUnderline: true,
			},
		},
	}
	l := &Layout{
		Shape: &Shape{
			shapeType: shapeRTF,
			Width:     100,
			Height:    20,
			TC: &ShapeTextConfig{
				rtf: &shapeRichText{
					rTFLayout: &glyphLayout,
					rTFRuns:   &rt,
				},
			},
		},
	}
	e := &Event{MouseX: 20, MouseY: 5}

	rtfMouseMove(EventCtx{l, e, w})

	if got := w.MouseCursorState(); got == CursorPointingHand {
		t.Fatalf("cursor = %v, want non-link cursor", got)
	}
	if e.IsHandled {
		t.Fatal("expected underline-only hover not to consume event")
	}
}

func TestRtfMouseMoveLinkSetsPointingHand(t *testing.T) {
	w := &Window{}
	rt := RichText{
		Runs: []RichTextRun{
			{
				Text:  "link",
				Link:  "https://example.com",
				Style: TextStyle{Underline: true},
			},
		},
	}
	glyphLayout := glyph.Layout{
		Width:  100,
		Height: 20,
		Items: []glyph.Item{
			{
				X: 10, Y: 12, Width: 30,
				Ascent: 12, Descent: 4,
				StartIndex:   0,
				HasUnderline: true,
			},
		},
	}
	l := &Layout{
		Shape: &Shape{
			shapeType: shapeRTF,
			Width:     100,
			Height:    20,
			TC: &ShapeTextConfig{
				rtf: &shapeRichText{
					rTFLayout: &glyphLayout,
					rTFRuns:   &rt,
				},
			},
		},
	}
	e := &Event{MouseX: 20, MouseY: 5}

	rtfMouseMove(EventCtx{l, e, w})

	if got := w.MouseCursorState(); got != CursorPointingHand {
		t.Fatalf("cursor = %v, want %v", got, CursorPointingHand)
	}
	if !e.IsHandled {
		t.Fatal("expected link hover to consume event")
	}
}

// TestRtfMouseMoveUnsafeLinkNoPointingHand pins the hover/click
// agreement: a link the click path rejects (outside the opener
// allowlist) must not offer the pointing hand either.
func TestRtfMouseMoveUnsafeLinkNoPointingHand(t *testing.T) {
	w := &Window{}
	rt := RichText{
		Runs: []RichTextRun{
			{
				Text:  "evil",
				Link:  "javascript:alert(1)",
				Style: TextStyle{Underline: true},
			},
		},
	}
	glyphLayout := glyph.Layout{
		Width:  100,
		Height: 20,
		Items: []glyph.Item{
			{
				X: 10, Y: 12, Width: 30,
				Ascent: 12, Descent: 4,
				StartIndex:   0,
				HasUnderline: true,
			},
		},
	}
	l := &Layout{
		Shape: &Shape{
			shapeType: shapeRTF,
			Width:     100,
			Height:    20,
			TC: &ShapeTextConfig{
				rtf: &shapeRichText{
					rTFLayout: &glyphLayout,
					rTFRuns:   &rt,
				},
			},
		},
	}
	e := &Event{MouseX: 20, MouseY: 5}

	rtfMouseMove(EventCtx{l, e, w})

	if got := w.MouseCursorState(); got == CursorPointingHand {
		t.Fatalf("cursor = %v, want non-link cursor", got)
	}
	if e.IsHandled {
		t.Fatal("expected unsafe-link hover not to consume event")
	}
}

// --- Issue #1588: the I-beam over selectable rich text ---

// TestRtfSelOnHoverCursor drives the selectable-block hover hook
// directly. The walk (layoutHoverDepth) has already claimed the pointer
// for the block by the time the hook runs, so a decline must leave the
// cursor exactly as the event-time pass left it — the pre column — and
// the hook's own decision is the want column. Hit geometry: one run
// covering shape-local x 10..70, hit rect y 0..16.
func TestRtfSelOnHoverCursor(t *testing.T) {
	runItem := glyph.Item{
		X: 10, Y: 12, Width: 60, Ascent: 12, Descent: 4, StartIndex: 0,
	}
	glyphLayout := glyph.Layout{
		Width:  100,
		Height: 20,
		Items:  []glyph.Item{runItem},
	}
	// One object run over the same hit zone: the pointer lands on an
	// object, not on a text run. Each layout takes its own Items slice
	// — a bare layout copy would share the backing array and flip both
	// items with one write.
	objItem := runItem
	objItem.IsObject = true
	objectLayout := glyph.Layout{
		Width:  100,
		Height: 20,
		Items:  []glyph.Item{objItem},
	}
	cases := []struct {
		name       string
		run        RichTextRun
		ptX, ptY   float32
		shapeX     float32
		shapeY     float32
		id         string
		focusable  bool
		disabled   bool
		markdownID string
		noRTF      bool
		nilEvent   bool
		object     bool
		pre        MouseCursor
		want       MouseCursor
	}{
		{
			name:      "selectable rtf",
			run:       RichTextRun{Text: "hello"},
			ptX:       20,
			ptY:       5,
			id:        "f288",
			focusable: true,
			pre:       CursorArrow,
			want:      CursorIBeam,
		},
		{
			// A link owns the pointer at event time — rtfMouseMove
			// set the hand — so the hook declines and the hand
			// survives the arrange pass.
			name: "link keeps the hand",
			run: RichTextRun{
				Text: "link", Link: "https://example.com",
			},
			ptX:       20,
			ptY:       5,
			id:        "f288",
			focusable: true,
			pre:       CursorPointingHand,
			want:      CursorPointingHand,
		},
		{
			// A tooltip run owns the pointer the same way; the
			// plain arrow is what the move reset left.
			name: "tooltip keeps the arrow",
			run: RichTextRun{
				Text: "tip", Tooltip: "a tip",
			},
			ptX:       20,
			ptY:       5,
			id:        "f288",
			focusable: true,
			pre:       CursorArrow,
			want:      CursorArrow,
		},
		{
			// An unsafe link gets no hand — rtfClickLink would
			// refuse it — so it reads as plain text and the I-beam
			// applies.
			name: "unsafe link reads as text",
			run: RichTextRun{
				Text: "evil", Link: "javascript:alert(1)",
			},
			ptX:       20,
			ptY:       5,
			id:        "f288",
			focusable: true,
			pre:       CursorArrow,
			want:      CursorIBeam,
		},
		{
			// Off every run, still inside the block: a click there
			// still places a caret, so the I-beam applies.
			name:      "gap inside the block",
			run:       RichTextRun{Text: "hello"},
			ptX:       90,
			ptY:       5,
			id:        "f288",
			focusable: true,
			pre:       CursorArrow,
			want:      CursorIBeam,
		},
		{
			// The scratch hover event carries window coordinates;
			// the run rects are shape-local, the same shift
			// dispatch applies (callRelative). The row sits over a
			// LINK run at a nonzero shape offset, where the shift is
			// load-bearing: translated, a window point (50, 45) over
			// a shape at (30, 40) is the local (20, 5) hit of the
			// run, and the hook declines, keeping the hand.
			// Untranslated the hit test misses, and a miss paints
			// the I-beam — so a deleted shift fails here. That miss
			// is exactly the scrolled-container case: the hand the
			// move handler set must survive the arrange pass.
			name: "pointer translated to shape-local",
			run: RichTextRun{
				Text: "link", Link: "https://example.com",
			},
			ptX:       50,
			ptY:       45,
			shapeX:    30,
			shapeY:    40,
			id:        "f288",
			focusable: true,
			pre:       CursorPointingHand,
			want:      CursorPointingHand,
		},
		{
			// rtfSelectOnClick refuses an unnamed shape, and the
			// wiring attaches no hook there; the arm keeps direct
			// calls honest.
			name:      "unnamed rtf",
			run:       RichTextRun{Text: "hello"},
			ptX:       20,
			ptY:       5,
			focusable: true,
			pre:       CursorArrow,
			want:      CursorArrow,
		},
		{
			name:      "disabled rtf",
			run:       RichTextRun{Text: "hello"},
			ptX:       20,
			ptY:       5,
			id:        "f288",
			focusable: true,
			disabled:  true,
			pre:       CursorArrow,
			want:      CursorArrow,
		},
		{
			// A markdown block is not Focusable itself: selection
			// runs through the document's markdownID, the key
			// markdownBlockOnClick refuses when empty.
			name:       "markdown block",
			run:        RichTextRun{Text: "hello"},
			ptX:        20,
			ptY:        5,
			markdownID: "md",
			pre:        CursorArrow,
			want:       CursorIBeam,
		},
		{
			// A focusable document with an empty ID stamps empty
			// markdownIDs (markdownBuildContent), and the click
			// handler refuses them.
			name: "markdown block of unnamed document",
			run:  RichTextRun{Text: "hello"},
			ptX:  20,
			ptY:  5,
			pre:  CursorArrow,
			want: CursorArrow,
		},
		{
			// No rich-text config at all: the hook refuses on the
			// hasRtfLayout line before the markdownID read. The
			// row is deliberately NOT focusable, so a read hoisted
			// above the guard nil-panics here.
			name:  "no rich-text config refuses",
			run:   RichTextRun{Text: "hello"},
			ptX:   20,
			ptY:   5,
			noRTF: true,
			pre:   CursorArrow,
			want:  CursorArrow,
		},
		{
			// The walk always passes the scratch event; the guard
			// keeps a direct call honest. A distinctive pre pins
			// that a nil event writes nothing at all.
			name:      "nil event refuses",
			run:       RichTextRun{Text: "hello"},
			ptX:       20,
			ptY:       5,
			id:        "f288",
			focusable: true,
			nilEvent:  true,
			pre:       CursorPointingHand,
			want:      CursorPointingHand,
		},
		{
			// An inline object (math, an image) is skipped the way
			// rtfMouseMove skips it — the pointer sits on no text
			// run — and a click there still places a caret, so the
			// I-beam applies. A decline here would leave the plain
			// arrow over selectable content.
			name:      "object run keeps the I-beam",
			run:       RichTextRun{Text: "hello"},
			ptX:       20,
			ptY:       5,
			id:        "f288",
			focusable: true,
			object:    true,
			pre:       CursorArrow,
			want:      CursorIBeam,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := &Window{}
			rt := RichText{Runs: []RichTextRun{tc.run}}
			var tcCfg *ShapeTextConfig
			if tc.noRTF {
				tcCfg = &ShapeTextConfig{}
			} else {
				layout := &glyphLayout
				if tc.object {
					layout = &objectLayout
				}
				tcCfg = &ShapeTextConfig{rtf: &shapeRichText{
					rTFLayout:  layout,
					rTFRuns:    &rt,
					markdownID: tc.markdownID,
				}}
			}
			l := &Layout{Shape: &Shape{
				shapeType: shapeRTF,
				ID:        tc.id,
				X:         tc.shapeX,
				Y:         tc.shapeY,
				Focusable: tc.focusable,
				Disabled:  tc.disabled,
				TC:        tcCfg,
			}}
			w.setMouseCursor(tc.pre)
			// Nil on the nilEvent row, where the guard must refuse
			// before any read.
			var e *Event
			if !tc.nilEvent {
				e = &Event{MouseX: tc.ptX, MouseY: tc.ptY}
			}
			rtfSelOnHover(EventCtx{l, e, w})
			if got := w.MouseCursorState(); got != tc.want {
				t.Fatalf("cursor = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRtfGenerateLayoutSuppressesInlineObjectGlyphs(t *testing.T) {
	w := &Window{windowBackend: windowBackend{
		textMeasurer: &rtfStubTextMeasurer{
			layout: glyph.Layout{
				Width:  120,
				Height: 20,
				Items: []glyph.Item{
					{IsObject: true, ObjectID: "math_1", GlyphStart: 4, GlyphCount: 1},
					{GlyphStart: 0, GlyphCount: 4},
				},
			},
		},
	}}

	layout := generateViewLayout(RTF(RTFCfg{
		RichText: RichText{
			Runs: []RichTextRun{{
				MathID:    "math_1",
				MathLatex: "x^2",
				Style:     TextStyle{Size: 12},
			}},
		},
	}), w)

	items := layout.Shape.TC.rtf.rTFLayout.Items
	if got := items[0].GlyphCount; got != 0 {
		t.Fatalf("object GlyphCount = %d, want 0", got)
	}
	if got := items[1].GlyphCount; got != 4 {
		t.Fatalf("text GlyphCount = %d, want 4", got)
	}
}

func TestLayoutWrapRTFSuppressesInlineObjectGlyphs(t *testing.T) {
	w := &Window{windowBackend: windowBackend{
		textMeasurer: &rtfStubTextMeasurer{
			layout: glyph.Layout{
				Width:  80,
				Height: 24,
				Items: []glyph.Item{
					{IsObject: true, ObjectID: "math_2", GlyphStart: 2, GlyphCount: 1},
				},
			},
		},
	}}

	baseStyle := glyph.TextStyle{Size: 12}
	rt := RichText{
		Runs: []RichTextRun{{
			MathID:    "math_2",
			MathLatex: "y^2",
			Style:     TextStyle{Size: 12},
		}},
	}
	shape := &Shape{
		shapeType: shapeRTF,
		Width:     100,
		TC: &ShapeTextConfig{
			TextMode: TextModeWrap,
			rtf: &shapeRichText{
				rTFBaseStyle: baseStyle,
				rTFRuns:      &rt,
			},
		},
	}

	layoutWrapRTF(shape, shape.TC, w)

	if shape.TC.rtf.rTFLayout == nil {
		t.Fatal("expected wrapped RTF layout")
	}
	if got := shape.TC.rtf.rTFLayout.Items[0].GlyphCount; got != 0 {
		t.Fatalf("wrapped object GlyphCount = %d, want 0", got)
	}
}

func TestRtfAmendTooltipClearsOutsideBounds(t *testing.T) {
	w := &Window{}
	w.viewState.tooltip = tooltipState{
		bounds:  drawClip{X: 100, Y: 200, Width: 40, Height: 16},
		id:      "tip",
		hoverID: "tip",
		text:    "tip text",
	}
	// Mouse outside bounds.
	w.viewState.mousePosX = 300
	w.viewState.mousePosY = 300

	l := &Layout{Shape: &Shape{}}
	rtfAmendTooltip(EventCtx{l, nil, w})

	ts := &w.viewState.tooltip
	if ts.text != "" {
		t.Errorf("text = %q, want empty", ts.text)
	}
	if ts.id != "" {
		t.Errorf("id = %q, want empty", ts.id)
	}
}

func TestRtfAmendTooltipNopWhenNoText(t *testing.T) {
	w := &Window{}
	w.viewState.tooltip = tooltipState{
		hoverID: "widget-tip",
		id:      "widget-tip",
	}
	w.viewState.mousePosX = 300
	w.viewState.mousePosY = 300

	l := &Layout{Shape: &Shape{}}
	rtfAmendTooltip(EventCtx{l, nil, w})

	// WithTooltip state should be preserved.
	ts := &w.viewState.tooltip
	if ts.hoverID != "widget-tip" {
		t.Errorf("hoverID = %q, want 'widget-tip'",
			ts.hoverID)
	}
	if ts.id != "widget-tip" {
		t.Errorf("id = %q, want 'widget-tip'", ts.id)
	}
}

func TestClearTextGuardsNonRtfTooltips(t *testing.T) {
	ts := &tooltipState{
		hoverID:    "widget",
		hoverStart: time.Now(),
		id:         "widget",
		text:       "",
	}
	ts.clearText()

	if ts.hoverID != "widget" {
		t.Errorf("hoverID = %q, want 'widget'", ts.hoverID)
	}
	if ts.id != "widget" {
		t.Errorf("id = %q, want 'widget'", ts.id)
	}
}

func TestRtfRunsKeyStable(t *testing.T) {
	rt := RichText{Runs: []RichTextRun{
		{Text: "hello"},
		{Text: "world"},
	}}
	k1 := rtfRunsKey(&rt)
	k2 := rtfRunsKey(&rt)
	if k1 != k2 {
		t.Error("same content should produce same key")
	}
	if k1 == 0 {
		t.Error("key should be non-zero")
	}
	rt2 := RichText{Runs: []RichTextRun{
		{Text: "different"},
	}}
	if rtfRunsKey(&rt2) == k1 {
		t.Error("different content should produce different key")
	}
}

func TestRtfRunsKeyRunStyleChange(t *testing.T) {
	// A run style change with identical text must move the key:
	// the cross-frame layout cache guards shaped output, and the
	// same text in another size shapes differently.
	base := RichText{Runs: []RichTextRun{
		{Text: "hello", Style: TextStyle{Size: 14}},
	}}
	k1 := rtfRunsKey(&base)
	resized := RichText{Runs: []RichTextRun{
		{Text: "hello", Style: TextStyle{Size: 16}},
	}}
	if rtfRunsKey(&resized) == k1 {
		t.Error("changed run size should produce different key")
	}
	refonted := RichText{Runs: []RichTextRun{
		{Text: "hello", Style: TextStyle{Size: 14, Family: "Arial"}},
	}}
	if rtfRunsKey(&refonted) == k1 {
		t.Error("changed run family should produce different key")
	}
	if rtfRunsKey(nil) != Fnv64Offset {
		t.Error("nil runs should hash to the offset basis")
	}
}

// --- rtfMathStateKey tests ---

func TestRtfMathStateKey_NilInputs_ReturnFnvOffset(t *testing.T) {
	// Nil rt or nil cache returns the FNV-1a offset basis,
	// matching the no-math-runs case so toggling cache nilness
	// doesn't shift the layout cache key for non-math content.
	want := Fnv64Offset
	if got := rtfMathStateKey(nil, nil); got != want {
		t.Fatalf("nil rt+cache: got %d, want %d", got, want)
	}
	rt := RichText{Runs: []RichTextRun{{MathID: "x"}}}
	if got := rtfMathStateKey(&rt, nil); got != want {
		t.Fatalf("nil cache: got %d, want %d", got, want)
	}
	cache := newBoundedDiagramCache(4)
	if got := rtfMathStateKey(nil, cache); got != want {
		t.Fatalf("nil rt: got %d, want %d", got, want)
	}
}

func TestRtfMathStateKey_NoMathRuns_StableKey(t *testing.T) {
	cache := newBoundedDiagramCache(4)
	rt := RichText{Runs: []RichTextRun{
		{Text: "alpha"}, {Text: "beta"},
	}}
	k1 := rtfMathStateKey(&rt, cache)
	k2 := rtfMathStateKey(&rt, cache)
	if k1 != k2 {
		t.Fatalf("non-math runs should yield stable key")
	}
}

func TestRtfMathStateKey_LoadingVsReady_KeyDiffers(t *testing.T) {
	cache := newBoundedDiagramCache(4)
	rt := RichText{Runs: []RichTextRun{
		{MathID: "math_1", MathLatex: "a+b"},
	}}
	hash := diagramCacheHash("math_1")

	cache.Set(hash, diagramCacheEntry{State: diagramLoading})
	loadingKey := rtfMathStateKey(&rt, cache)

	cache.Set(hash, diagramCacheEntry{
		State: diagramReady, Width: 80, Height: 24, dPI: 200,
	})
	readyKey := rtfMathStateKey(&rt, cache)

	if loadingKey == readyKey {
		t.Fatal("Loading→Ready transition must change key")
	}
}

func TestRtfMathStateKey_DifferentDimensions_KeyDiffers(t *testing.T) {
	cache := newBoundedDiagramCache(4)
	rt := RichText{Runs: []RichTextRun{{MathID: "m"}}}
	hash := diagramCacheHash("m")

	cache.Set(hash, diagramCacheEntry{
		State: diagramReady, Width: 80, Height: 24, dPI: 200,
	})
	k1 := rtfMathStateKey(&rt, cache)

	cache.Set(hash, diagramCacheEntry{
		State: diagramReady, Width: 90, Height: 24, dPI: 200,
	})
	if k2 := rtfMathStateKey(&rt, cache); k1 == k2 {
		t.Fatal("Width change must change key")
	}

	cache.Set(hash, diagramCacheEntry{
		State: diagramReady, Width: 80, Height: 30, dPI: 200,
	})
	if k3 := rtfMathStateKey(&rt, cache); k1 == k3 {
		t.Fatal("Height change must change key")
	}

	cache.Set(hash, diagramCacheEntry{
		State: diagramReady, Width: 80, Height: 24, dPI: 150,
	})
	if k4 := rtfMathStateKey(&rt, cache); k1 == k4 {
		t.Fatal("DPI change must change key")
	}
}

func TestRtfMathStateKey_CacheMissVsHit_KeyDiffers(t *testing.T) {
	cache := newBoundedDiagramCache(4)
	rt := RichText{Runs: []RichTextRun{{MathID: "m"}}}
	missKey := rtfMathStateKey(&rt, cache)

	cache.Set(diagramCacheHash("m"), diagramCacheEntry{
		State: diagramReady, Width: 10, Height: 10, dPI: 100,
	})
	hitKey := rtfMathStateKey(&rt, cache)

	if missKey == hitKey {
		t.Fatal("cache miss vs hit should produce different keys")
	}
}

func TestRtfMathStateKey_NaNDimensions_NoPanic(t *testing.T) {
	cache := newBoundedDiagramCache(4)
	rt := RichText{Runs: []RichTextRun{{MathID: "m"}}}
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	cache.Set(diagramCacheHash("m"), diagramCacheEntry{
		State: diagramReady, Width: nan, Height: inf, dPI: nan,
	})
	// Must not panic; key is well-defined.
	_ = rtfMathStateKey(&rt, cache)
}

// --- layoutWrapRTF cache invalidation across math state transition ---

func TestLayoutWrapRTF_MathReadyInvalidatesLoadingLayout(t *testing.T) {
	w := &Window{windowBackend: windowBackend{
		textMeasurer: &rtfStubTextMeasurer{
			layout: glyph.Layout{
				Width:  80,
				Height: 24,
				Items: []glyph.Item{
					{IsObject: true, ObjectID: "math_1",
						GlyphStart: 0, GlyphCount: 1},
				},
			},
		},
	}}
	cache := newBoundedDiagramCache(4)
	w.viewState.diagramCache = cache
	mathID := "math_1"
	hash := diagramCacheHash(mathID)
	cache.Set(hash, diagramCacheEntry{State: diagramLoading})

	rt := RichText{Runs: []RichTextRun{{
		MathID:    mathID,
		MathLatex: "a+b",
		Style:     TextStyle{Size: 12},
	}}}
	baseStyle := glyph.TextStyle{Size: 12}
	mkShape := func() *Shape {
		return &Shape{
			shapeType: shapeRTF,
			Width:     200,
			TC: &ShapeTextConfig{
				TextMode: TextModeWrap,
				rtf: &shapeRichText{
					rTFBaseStyle: baseStyle,
					rTFRuns:      &rt,
				},
			},
		}
	}

	s1 := mkShape()
	layoutWrapRTF(s1, s1.TC, w)
	if n := rtfLayoutCacheLen(w); n != 1 {
		t.Fatalf("expected 1 cached layout after Loading, got %d", n)
	}

	cache.Set(hash, diagramCacheEntry{
		State:  diagramReady,
		Width:  80,
		Height: 24,
		dPI:    200,
	})

	s2 := mkShape()
	layoutWrapRTF(s2, s2.TC, w)
	if n := rtfLayoutCacheLen(w); n != 2 {
		t.Fatalf("Ready transition must store new layout entry, "+
			"got %d", n)
	}
}

func rtfLayoutCacheLen(w *Window) int {
	return len(w.viewState.rtfLayoutCache)
}

// --- RTF link context menu tests ---

func TestShowLinkContextMenuSetsState(t *testing.T) {
	w := newTestWindow()
	showLinkContextMenu(w, "https://example.com", 50, 100, 42, "")

	st := StateReadOr(
		w, nsRtfLinkMenu, nsRtfLinkMenu, rtfLinkMenuState{})
	if !st.Open {
		t.Fatal("expected Open=true")
	}
	if st.Link != "https://example.com" {
		t.Fatalf("expected link=%q got %q",
			"https://example.com", st.Link)
	}
	if st.X != 50 || st.Y != 100 {
		t.Fatalf("expected pos=(50,100) got (%g,%g)",
			st.X, st.Y)
	}
	if st.BlockKey != 42 {
		t.Fatalf("expected BlockKey=42 got %d", st.BlockKey)
	}
	if w.FocusID() != rtfLinkMenuFocusID {
		t.Fatalf("expected focus=%q got %q",
			rtfLinkMenuFocusID, w.FocusID())
	}
}

func TestRtfLinkMenuDismissClearsState(t *testing.T) {
	w := newTestWindow()
	showLinkContextMenu(w, "https://example.com", 50, 100, 0, "")
	rtfLinkMenuDismiss(w)

	st := StateReadOr(
		w, nsRtfLinkMenu, nsRtfLinkMenu, rtfLinkMenuState{})
	if st.Open {
		t.Fatal("expected Open=false after dismiss")
	}
	if w.FocusID() != "" {
		t.Fatalf("expected empty focus got %q", w.FocusID())
	}
}

func TestRtfOnClickRightClickShowsMenu(t *testing.T) {
	w := newTestWindow()
	rt := RichText{
		Runs: []RichTextRun{
			{Text: "click me", Link: "https://safe.example.com"},
		},
	}
	glyphLayout := glyph.Layout{
		Width: 100, Height: 20,
		Items: []glyph.Item{
			{
				X: 10, Y: 12, Width: 60,
				Ascent: 12, Descent: 4,
				StartIndex: 0,
			},
		},
	}
	l := &Layout{
		Shape: &Shape{
			shapeType: shapeRTF,
			X:         100, Y: 200,
			Width: 100, Height: 20,
			TC: &ShapeTextConfig{
				rtf: &shapeRichText{
					rTFLayout: &glyphLayout,
					rTFRuns:   &rt,
				},
			},
		},
	}
	e := &Event{
		MouseX:      20,
		MouseY:      5,
		MouseButton: MouseRight,
	}
	rtfOnClick(EventCtx{l, e, w})

	if !e.IsHandled {
		t.Fatal("expected IsHandled=true")
	}
	st := StateReadOr(
		w, nsRtfLinkMenu, nsRtfLinkMenu, rtfLinkMenuState{})
	if !st.Open {
		t.Fatal("expected context menu Open=true")
	}
	if st.Link != "https://safe.example.com" {
		t.Fatalf("expected link=%q got %q",
			"https://safe.example.com", st.Link)
	}
}

func TestRtfAmendTooltipDismissesMenuOnFocusLoss(t *testing.T) {
	w := newTestWindow()
	showLinkContextMenu(w, "https://example.com", 50, 100, 0, "")
	// Simulate focus moving away.
	w.ClearFocus()

	l := &Layout{Shape: &Shape{}}
	rtfAmendTooltip(EventCtx{l, nil, w})

	st := StateReadOr(
		w, nsRtfLinkMenu, nsRtfLinkMenu, rtfLinkMenuState{})
	if st.Open {
		t.Fatal("expected menu dismissed on focus loss")
	}
}

func TestRtfGenerateLayoutAddsTooltipChild(t *testing.T) {
	rt := RichText{Runs: []RichTextRun{
		{Text: "abbr", Tooltip: "abbreviation"},
	}}
	w := &Window{}
	w.viewState.tooltip = tooltipState{
		id:           "abbreviation",
		hoverID:      "abbreviation",
		text:         "abbreviation",
		blockKey:     rtfRunsKey(&rt),
		floatOffsetX: 30,
		floatOffsetY: -3,
	}
	v := &rtfView{
		RTFCfg: RTFCfg{RichText: rt},
		sizing: FitFit,
	}
	layout := v.GenerateLayout(w)
	if len(layout.Children) != 1 {
		t.Fatalf("expected 1 child (popup), got %d",
			len(layout.Children))
	}
	child := layout.Children[0]
	if !child.Shape.Float {
		t.Error("popup child should be floating")
	}
}

func TestRtfGenerateLayoutEmptyRichText(t *testing.T) {
	w := &Window{windowBackend: windowBackend{
		textMeasurer: &rtfStubTextMeasurer{
			layout: glyph.Layout{},
		},
	}}
	layout := generateViewLayout(RTF(RTFCfg{
		RichText: RichText{},
	}), w)
	if layout.Shape == nil {
		t.Fatal("expected non-nil shape")
	}
	if layout.Shape.shapeType != shapeRTF {
		t.Fatalf("type = %v, want shapeRTF",
			layout.Shape.shapeType)
	}
}

type rtfErrorMeasurer struct{ rtfStubTextMeasurer }

func (m *rtfErrorMeasurer) LayoutRichText(
	_ glyph.RichText, _ glyph.TextConfig,
) (glyph.Layout, error) {
	return glyph.Layout{}, errors.New("test error")
}

func TestRtfGenerateLayoutHandlesError(t *testing.T) {
	w := &Window{windowBackend: windowBackend{textMeasurer: &rtfErrorMeasurer{}}}
	layout := generateViewLayout(RTF(RTFCfg{
		RichText: RichText{
			Runs: []RichTextRun{{Text: "hello"}},
		},
	}), w)
	if layout.Shape == nil {
		t.Fatal("expected non-nil shape")
	}
	// Layout should still produce a shape but with no
	// usable glyph layout dimensions.
	if layout.Shape.Width != 0 || layout.Shape.Height != 0 {
		t.Fatalf("expected zero size, got %gx%g",
			layout.Shape.Width, layout.Shape.Height)
	}
}

// rtfCountingMeasurer counts LayoutRichText calls so cache tests
// can tell a reshape from a cache hit.
type rtfCountingMeasurer struct {
	rtfStubTextMeasurer
	calls int
}

func (m *rtfCountingMeasurer) LayoutRichText(
	rt glyph.RichText, cfg glyph.TextConfig,
) (glyph.Layout, error) {
	m.calls++
	return m.rtfStubTextMeasurer.LayoutRichText(rt, cfg)
}

// TestRtfGenerateLayoutNonWrapCachesAcrossFrames pins the
// cross-frame cache for single-line RTF: two identical frames shape
// once, and the second shape still carries the cached dimensions.
func TestRtfGenerateLayoutNonWrapCachesAcrossFrames(t *testing.T) {
	m := &rtfCountingMeasurer{rtfStubTextMeasurer: rtfStubTextMeasurer{
		layout: glyph.Layout{Width: 120, Height: 20},
	}}
	w := &Window{windowBackend: windowBackend{textMeasurer: m}}
	mkView := func() View {
		return RTF(RTFCfg{
			RichText: RichText{Runs: []RichTextRun{
				{Text: "hello", Style: TextStyle{Size: 12}},
			}},
		})
	}
	first := generateViewLayout(mkView(), w)
	second := generateViewLayout(mkView(), w)
	if m.calls != 1 {
		t.Fatalf("shaping calls = %d, want 1 across frames", m.calls)
	}
	if second.Shape.Width != 120 || second.Shape.Height != 20 {
		t.Fatalf("cached size = %gx%g, want 120x20",
			second.Shape.Width, second.Shape.Height)
	}
	if first.Shape.TC.rtf.rTFFlatText != "hello" ||
		second.Shape.TC.rtf.rTFFlatText != "hello" {
		t.Error("flat text lost across the cache hit")
	}
}

// TestRtfGenerateLayoutNonWrapMathReadyReshapes pins cache
// invalidation for single-line RTF: a math Loading→Ready transition
// flips the key, so the second frame reshapes and its flat text
// carries the object placeholder.
func TestRtfGenerateLayoutNonWrapMathReadyReshapes(t *testing.T) {
	m := &rtfCountingMeasurer{rtfStubTextMeasurer: rtfStubTextMeasurer{
		layout: glyph.Layout{Width: 120, Height: 20},
	}}
	w := &Window{windowBackend: windowBackend{textMeasurer: m}}
	w.viewState.diagramCache = newBoundedDiagramCache(4)
	mkView := func() View {
		return RTF(RTFCfg{
			RichText: RichText{Runs: []RichTextRun{
				{MathID: "m", MathLatex: "a+b",
					Style: TextStyle{Size: 12}},
			}},
		})
	}
	first := generateViewLayout(mkView(), w)
	if got := first.Shape.TC.rtf.rTFFlatText; got != "a+b" {
		t.Fatalf("loading flat text = %q, want the fallback", got)
	}
	w.viewState.diagramCache.Set(diagramCacheHash("m"),
		diagramCacheEntry{
			State:  diagramReady,
			Width:  80,
			Height: 24,
			dPI:    200,
		})
	second := generateViewLayout(mkView(), w)
	if m.calls != 2 {
		t.Fatalf("shaping calls = %d, want a reshape", m.calls)
	}
	if got := second.Shape.TC.rtf.rTFFlatText; got != "\uFFFC" {
		t.Fatalf("ready flat text = %q, want the placeholder", got)
	}
}

func TestRtfOnClickIgnoresUnsafeLink(t *testing.T) {
	w := newTestWindow()
	rt := RichText{
		Runs: []RichTextRun{
			{Text: "evil", Link: "javascript:alert(1)"},
		},
	}
	glyphLayout := glyph.Layout{
		Width: 100, Height: 20,
		Items: []glyph.Item{
			{
				X: 10, Y: 12, Width: 30,
				Ascent: 12, Descent: 4,
				StartIndex: 0,
			},
		},
	}
	l := &Layout{
		Shape: &Shape{
			shapeType: shapeRTF,
			Width:     100, Height: 20,
			TC: &ShapeTextConfig{
				rtf: &shapeRichText{
					rTFLayout: &glyphLayout,
					rTFRuns:   &rt,
				},
			},
		},
	}
	e := &Event{MouseX: 20, MouseY: 5}
	rtfOnClick(EventCtx{l, e, w})
	if e.IsHandled {
		t.Fatal("unsafe link should not be handled")
	}
}

func TestRtfRunsKeyIncludesLinkAndTooltip(t *testing.T) {
	rt1 := RichText{Runs: []RichTextRun{
		{Text: "same", Link: "https://a.com"},
	}}
	rt2 := RichText{Runs: []RichTextRun{
		{Text: "same", Link: "https://b.com"},
	}}
	if rtfRunsKey(&rt1) == rtfRunsKey(&rt2) {
		t.Error("different links should produce different keys")
	}

	rt3 := RichText{Runs: []RichTextRun{
		{Text: "same", Tooltip: "tip A"},
	}}
	rt4 := RichText{Runs: []RichTextRun{
		{Text: "same", Tooltip: "tip B"},
	}}
	if rtfRunsKey(&rt3) == rtfRunsKey(&rt4) {
		t.Error("different tooltips should produce different keys")
	}
}

// --- rtfFlatTextFromRuns ---

func TestRtfFlatTextFromRuns_Nil(t *testing.T) {
	got, n := rtfFlatTextFromRuns(nil, nil)
	if got != "" || n != 0 {
		t.Errorf("got %q,%d, want empty,0", got, n)
	}
}

func TestRtfFlatTextFromRuns_EmptyRuns(t *testing.T) {
	got, n := rtfFlatTextFromRuns(&RichText{}, nil)
	if got != "" || n != 0 {
		t.Errorf("got %q,%d, want empty,0", got, n)
	}
}

func TestRtfFlatTextFromRuns_SingleRun(t *testing.T) {
	rt := &RichText{Runs: []RichTextRun{{Text: "hello"}}}
	got, n := rtfFlatTextFromRuns(rt, nil)
	if got != "hello" || n != 5 {
		t.Errorf("got %q,%d, want %q,5", got, n, "hello")
	}
}

func TestRtfFlatTextFromRuns_MultipleRuns_Concatenated(t *testing.T) {
	rt := &RichText{Runs: []RichTextRun{
		{Text: "foo"},
		{Text: "bar"},
		{Text: "baz"},
	}}
	got, n := rtfFlatTextFromRuns(rt, nil)
	want := "foobarbaz"
	if got != want || n != 9 {
		t.Errorf("got %q,%d, want %q,9", got, n, want)
	}
}

func TestRtfFlatTextFromRuns_MultibyteUTF8(t *testing.T) {
	rt := &RichText{Runs: []RichTextRun{
		{Text: "héllo"},
		{Text: " wörld"},
	}}
	got, n := rtfFlatTextFromRuns(rt, nil)
	want := "héllo wörld"
	if got != want || n != 11 {
		t.Errorf("got %q,%d, want %q,11", got, n, want)
	}
}

// TestRtfFlatTextFromRuns_MathReadyPlaceholder pins the shaped
// domain: a ready math run contributes the single-rune object
// placeholder, so selection offsets past it match the glyph layout.
func TestRtfFlatTextFromRuns_MathReadyPlaceholder(t *testing.T) {
	cache := newBoundedDiagramCache(4)
	cache.Set(diagramCacheHash("m"), diagramCacheEntry{
		State: diagramReady, Width: 80, Height: 24, dPI: 200,
	})
	rt := &RichText{Runs: []RichTextRun{
		{Text: "a"},
		{MathID: "m", MathLatex: "a+b",
			Style: TextStyle{Size: 12}},
		{Text: "b"},
	}}
	got, n := rtfFlatTextFromRuns(rt, cache)
	want := "a\uFFFCb"
	if got != want || n != 3 {
		t.Errorf("got %q,%d, want %q,3", got, n, want)
	}
}

// TestRtfFlatTextFromRuns_MathFallbackLatex pins the other shaped
// length: without a ready entry the math run contributes its LaTeX
// source, matching what toGlyphRichTextWithMath shapes.
func TestRtfFlatTextFromRuns_MathFallbackLatex(t *testing.T) {
	rt := &RichText{Runs: []RichTextRun{
		{Text: "a"},
		{MathID: "m", MathLatex: "a+b",
			Style: TextStyle{Size: 12}},
		{Text: "b"},
	}}
	got, n := rtfFlatTextFromRuns(rt, nil)
	want := "aa+bb"
	if got != want || n != 5 {
		t.Errorf("got %q,%d, want %q,5", got, n, want)
	}
}

// TestRtfFlatTextFromRuns_ZeroSizeMathFallsBack pins the degenerate
// guard: a ready entry with an unset run size shapes no object, so
// the flat text carries the LaTeX fallback in agreement.
func TestRtfFlatTextFromRuns_ZeroSizeMathFallsBack(t *testing.T) {
	cache := newBoundedDiagramCache(4)
	cache.Set(diagramCacheHash("m"), diagramCacheEntry{
		State: diagramReady, Width: 80, Height: 24, dPI: 200,
	})
	rt := &RichText{Runs: []RichTextRun{
		{MathID: "m", MathLatex: "a+b", Style: TextStyle{}},
	}}
	got, _ := rtfFlatTextFromRuns(rt, cache)
	if got != "a+b" {
		t.Errorf("got %q, want the LaTeX fallback", got)
	}
}
