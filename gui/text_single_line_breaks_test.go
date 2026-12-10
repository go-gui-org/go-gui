package gui

import (
	"strings"
	"testing"

	"github.com/go-gui-org/go-glyph"
)

// Tests for #1452: a single-line text shows a line break as a space, as
// Input does, so what it draws fits the one-line box it measures.

const (
	breaksText  = "first line\nsecond line\r\nthird line"
	breaksShown = "first line second line  third line"
)

// lineBreakMeasurer measures as the shaper does: a line break starts a
// new line, so a text is as wide as its widest line and as high as its
// line count. Every byte is 8 px and every line 16 px.
type lineBreakMeasurer struct{ stubTextMeasurer }

func newLineBreakMeasurer() *lineBreakMeasurer {
	return &lineBreakMeasurer{stubTextMeasurer{charWidth: 8, fontHeight: 16}}
}

func (m *lineBreakMeasurer) lines(text string) []string {
	return strings.FieldsFunc(strings.ReplaceAll(text, "\r\n", "\n"),
		func(r rune) bool { return r == '\n' || r == '\r' })
}

func (m *lineBreakMeasurer) TextWidth(text string, _ TextStyle) float32 {
	var widest int
	for _, l := range m.lines(text) {
		widest = max(widest, len(l))
	}
	return float32(widest) * m.charWidth
}

func (m *lineBreakMeasurer) TextHeight(text string, _ TextStyle) float32 {
	return float32(max(1, len(m.lines(text)))) * m.fontHeight
}

func (m *lineBreakMeasurer) LayoutText(text string, s TextStyle, wrap float32) (glyph.Layout, error) {
	l, err := m.stubTextMeasurer.LayoutText(text, s, wrap)
	l.Width = m.TextWidth(text, s)
	l.Height = m.TextHeight(text, s)
	return l, err
}

// breaksWindow renders the issue's column: a text with line breaks
// above another text.
func breaksWindow(t *testing.T, cfg TextCfg) (*Window, *Layout) {
	t.Helper()
	w := NewTestWindow(t, WindowCfg{State: new(int), Width: 600, Height: 200})
	w.textMeasurer = newLineBreakMeasurer()
	cfg.ID = "breaks"
	cfg.Text = breaksText
	layout := w.TestRender(func(*Window) View {
		return Column(ContainerCfg{Content: []View{
			Text(cfg),
			Text(TextCfg{ID: "next", Text: "NEXT TEXT"}),
		}})
	})
	return w, layout
}

func breaksShape(t *testing.T, layout *Layout, id string) *Shape {
	t.Helper()
	ly, ok := layout.FindByID(id)
	if !ok {
		t.Fatalf("no layout %q", id)
	}
	return ly.Shape
}

// The issue's case: the text is one line, as wide as all of it, and
// draws that one line.
func TestSingleLineTextShowsBreaksAsSpaces(t *testing.T) {
	w, layout := breaksWindow(t, TextCfg{})
	sh := breaksShape(t, layout, "breaks")
	if sh.Height != 16 {
		t.Errorf("height = %v, want one line, 16", sh.Height)
	}
	if want := float32(len(breaksShown)) * 8; sh.Width != want {
		t.Errorf("width = %v, want the whole text on one line, %v", sh.Width, want)
	}
	if next := breaksShape(t, layout, "next"); next.Y < sh.Y+sh.Height {
		t.Errorf("next text at y=%v, inside the first one (y=%v h=%v)",
			next.Y, sh.Y, sh.Height)
	}
	var drawn []string
	for _, c := range w.renderers {
		if c.Kind == RenderText {
			drawn = append(drawn, c.Text)
		}
	}
	if len(drawn) == 0 || drawn[0] != breaksShown {
		t.Errorf("drawn texts = %q, want %q first", drawn, breaksShown)
	}
}

// A text drawn through a glyph layout, here for its alignment, takes the
// same one line: its block holds the shown text, and its box stays one
// line high.
func TestSingleLineTextBreaksThroughGlyphLayout(t *testing.T) {
	_, layout := breaksWindow(t, TextCfg{
		Sizing:    FillFit,
		TextStyle: TextStyle{Size: 16, Align: TextAlignCenter},
	})
	sh := breaksShape(t, layout, "breaks")
	if sh.TC.block == nil {
		t.Fatal("a centered text has no block")
	}
	if got := sh.TC.block.text; got != breaksShown {
		t.Errorf("block text = %q, want %q", got, breaksShown)
	}
	if sh.Height != 16 {
		t.Errorf("height = %v, want one line, 16", sh.Height)
	}
}

// The other modes keep their line breaks.
func TestMultilineTextKeepsBreaks(t *testing.T) {
	_, layout := breaksWindow(t, TextCfg{Mode: TextModeMultiline})
	sh := breaksShape(t, layout, "breaks")
	if sh.Height != 48 {
		t.Errorf("height = %v, want three lines, 48", sh.Height)
	}
	if sh.TC.block == nil || sh.TC.block.text != breaksText {
		t.Errorf("multiline block does not hold the text as given")
	}
}

// Only what is shown changes. Select all and copy give the text as
// given, line breaks included.
func TestSingleLineTextCopiesBreaks(t *testing.T) {
	w := newTestWindow()
	v := Text(TextCfg{Text: breaksText, Focusable: true, ID: "f"})
	layout := generateViewLayout(v, w)
	w.SetFocus("f")
	layout.Shape.events.OnKeyDown(EventCtx{&layout,
		&Event{KeyCode: KeyA, Modifiers: ModCtrl}, w})
	var clipboard string
	w.SetClipboardFn(func(s string) { clipboard = s })
	layout.Shape.events.OnKeyDown(EventCtx{&layout,
		&Event{KeyCode: KeyC, Modifiers: ModCtrl}, w})
	if clipboard != breaksText {
		t.Errorf("copy = %q, want %q", clipboard, breaksText)
	}
}

// A content transition draws the old and the new text itself; both show
// their breaks as spaces, in every kind.
func TestSingleLineTransitionShowsBreaksAsSpaces(t *testing.T) {
	for _, kind := range []ContentTransitionKind{
		ContentTransitionFade, ContentTransitionNumeric, ContentTransitionReplace,
	} {
		w := newContentTransitionWindow(t, ContentTransition{Kind: kind},
			"old\nvalue", "new\nvalue", nil)
		for _, c := range renderContentTransitionAt(t, w, 0.5) {
			if c.Kind == RenderText && strings.ContainsAny(c.Text, "\r\n") {
				t.Errorf("kind %v draws %q", kind, c.Text)
			}
		}
		st, ok := contentTransitionStates(w).Get("n")
		if !ok || st.slot == nil || st.slot.run == nil {
			t.Fatalf("kind %v: no run", kind)
		}
		if run := st.slot.run; run.from != "old value" || run.to != "new value" {
			t.Errorf("kind %v: run from %q to %q, want the shown texts",
				kind, run.from, run.to)
		}
	}
}

// A render-only frame draws a text with a line break as cheaply as one
// without: the shown text is built once, when the view is laid out.
func TestSingleLineTextBreaksRenderWithoutAllocating(t *testing.T) {
	allocs := func(password bool, text string) float64 {
		w := NewTestWindow(t, WindowCfg{State: new(int), Width: 400, Height: 100})
		w.TestRender(func(*Window) View {
			return Column(ContainerCfg{Content: []View{
				Text(TextCfg{ID: "t", Text: text, IsPassword: password}),
			}})
		})
		return testing.AllocsPerRun(20, w.renderOnlyLocked)
	}
	plain, broken := allocs(false, "first line second line"), allocs(false, "first line\nsecond line")
	if broken > plain {
		t.Errorf("a render-only frame allocates %v times with a line break, %v without",
			broken, plain)
	}
	// A password is masked on every frame; the break adds nothing.
	plain, broken = allocs(true, "first line second line"), allocs(true, "first line\nsecond line")
	if broken > plain {
		t.Errorf("a password text allocates %v times per frame with a line break, %v without",
			broken, plain)
	}
}

// A text written into the layout after generation (an input's echo of a
// keystroke) is not drawn from the shown form of the old text.
func TestSingleLineTextShownFollowsLayoutWrite(t *testing.T) {
	w := newTestWindow()
	layout := generateViewLayout(Input(InputCfg{ID: "in", Text: "old\ntext"}), w)
	inputSetTextInLayout(&layout, "new\ntext")
	sh := inputTextShapeFromLayout(&layout)
	if sh == nil {
		t.Fatal("no text shape")
	}
	if got := textRenderDisplay(sh.TC.Text, sh, nil, false, true); got != "new text" {
		t.Errorf("drawn %q, want %q", got, "new text")
	}
}
