package gui

import (
	"testing"
)

// Tests for #1452: a width measured for a single-line text is the width
// of the line it shows, its line breaks as spaces. The measurer breaks a
// line at CR and LF and returns the widest line, which would leave the
// shown line too wide for its box.

const (
	sizingBreaks = "ab\ncd\r\nef"
	sizingShown  = "ab cd  ef"
)

func TestTableColumnFitsShownLine(t *testing.T) {
	cfg := TableCfg{Data: []TableRowCfg{{Cells: []TableCellCfg{{Value: sizingBreaks}}}}}
	got := tableMeasureWidths(&cfg, newLineBreakMeasurer())
	if want := float32(len(sizingShown)) * 8; got[0] != want {
		t.Errorf("column width = %v, want the shown line, %v", got[0], want)
	}
}

func TestComboboxWidestLabelIsShownLine(t *testing.T) {
	w := newTestWindow()
	w.textMeasurer = newLineBreakMeasurer()
	got := comboboxWidestLabel([]listCoreItem{{Label: sizingBreaks}}, TextStyle{}, w)
	if want := float32(len(sizingShown)) * 8; got != want {
		t.Errorf("widest label = %v, want the shown line, %v", got, want)
	}
}

func TestPulsarWidthIsShownLine(t *testing.T) {
	w := newTestWindow()
	w.textMeasurer = newLineBreakMeasurer()
	layout := generateViewLayout(Pulsar(PulsarCfg{ID: "p", Text1: sizingBreaks, Text2: "x"}, w), w)
	if want := float32(len(sizingShown)) * 8; layout.Shape.MinWidth != want {
		t.Errorf("pulsar width = %v, want the shown line, %v", layout.Shape.MinWidth, want)
	}
}

// Without a text measurer, a single-line text that takes the glyph layout
// path (here for its alignment) is still one line high.
func TestSingleLineTextFallbackHeightIsOneLine(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{State: new(int), Width: 400, Height: 200})
	style := TextStyle{Size: 16, Align: TextAlignCenter}
	layout := w.TestRender(func(*Window) View {
		return Column(ContainerCfg{Sizing: FillFill, Content: []View{
			Text(TextCfg{ID: "t", Text: sizingBreaks, Sizing: FillFit, TextStyle: style}),
		}})
	})
	sh := breaksShape(t, layout, "t")
	if want := fallbackLineHeight(style); sh.Height != want {
		t.Errorf("height = %v, want one line, %v", sh.Height, want)
	}
}

// A group-box title breaks a line at a lone CR as the measurer does: it is
// measured as two lines, so it is drawn as two.
func TestGroupBoxTitleLoneCRIsALineBreak(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{ID: "box", Title: "First\rSecond",
			Content: []View{Text(TextCfg{Text: "body"})}})
	})
	box, ok := w.layout.FindByID("box")
	if !ok {
		t.Fatal("no box")
	}
	title := box.Shape.fx.groupTitle
	if title.Height != 32 {
		t.Errorf("title height = %v, want two lines, 32", title.Height)
	}
	if title.TC.TextMode != TextModeMultiline {
		t.Errorf("title mode = %v, want TextModeMultiline", title.TC.TextMode)
	}
}

// When the mode changes with the text, each side of a transition keeps
// the mode it is shown in.
func TestTransitionKeepsEachSidesMode(t *testing.T) {
	for _, tc := range []struct {
		name             string
		fromMode, toMode TextMode
		wantFrom, wantTo string
	}{
		{"multi to single", TextModeMultiline, TextModeSingleLine, "old\nvalue", "new value"},
		{"single to multi", TextModeSingleLine, TextModeMultiline, "old value", "new\nvalue"},
	} {
		w := NewTestWindow(t, WindowCfg{State: new(int), Width: 200, Height: 100})
		w.textMeasurer = &stubTextMeasurer{charWidth: 8, fontHeight: 16}
		text, mode := "old\nvalue", tc.fromMode
		w.viewGenerator = func(*Window) View {
			return Column(ContainerCfg{Sizing: FillFill, Content: []View{Text(TextCfg{
				ID: "n", Text: text, Mode: mode,
				Transition: ContentTransition{Kind: ContentTransitionFade},
			})}})
		}
		w.markLayoutRefresh(refreshTest)
		w.FrameFn()
		text, mode = "new\nvalue", tc.toMode
		w.markLayoutRefresh(refreshTest)
		w.FrameFn()
		w.stopAnimationLoop()
		st, ok := contentTransitionStates(w).Get("n")
		if !ok || st.slot == nil || st.slot.run == nil {
			t.Fatalf("%s: no run", tc.name)
		}
		if run := st.slot.run; run.from != tc.wantFrom || run.to != tc.wantTo {
			t.Errorf("%s: run from %q to %q, want %q to %q",
				tc.name, run.from, run.to, tc.wantFrom, tc.wantTo)
		}
	}
}

// A change of mode alone, while a transition runs, ends the run: the text
// shows in its new mode at once, not as the run planned it in the old one.
func TestTransitionModeChangeEndsRun(t *testing.T) {
	w := newContentTransitionWindow(t, ContentTransition{Kind: ContentTransitionFade},
		"old\nvalue", "new\nvalue", nil)
	mode := TextModeMultiline
	w.viewGenerator = func(*Window) View {
		return Column(ContainerCfg{Sizing: FillFill, Content: []View{Text(TextCfg{
			ID: "n", Text: "new\nvalue", Mode: mode,
			Transition: ContentTransition{Kind: ContentTransitionFade},
		})}})
	}
	w.markLayoutRefresh(refreshTest)
	w.FrameFn()
	drawn := false
	for _, c := range renderContentTransitionAt(t, w, 0.5) {
		if c.Kind != RenderText && c.Kind != RenderLayout {
			continue
		}
		switch c.Text {
		case "new value":
			t.Fatalf("the multiline text is drawn as the single-line run planned it: %q", c.Text)
		case "new\nvalue":
			drawn = true
		}
	}
	if !drawn {
		t.Error("the multiline text is not drawn")
	}
	if st, ok := contentTransitionStates(w).Get("n"); !ok || st.slot == nil || st.slot.run != nil {
		t.Error("the run planned in the old mode is still there")
	}
}
