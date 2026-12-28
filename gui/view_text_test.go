package gui

import (
	"strings"
	"testing"

	"github.com/go-gui-org/go-glyph"
)

func TestTextGeneratesLayout(t *testing.T) {
	w := &Window{}
	v := Text(TextCfg{ID: "t1", Text: "Hello"})
	layout := generateViewLayout(v, w)
	if layout.Shape == nil {
		t.Fatal("expected shape")
	}
	if layout.Shape.ID != "t1" {
		t.Errorf("ID: got %s", layout.Shape.ID)
	}
	if layout.Shape.shapeType != shapeText {
		t.Errorf("type: got %d, want %d",
			layout.Shape.shapeType, shapeText)
	}
}

func TestTextDefaultSizing(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(
		Text(TextCfg{Text: "abc"}), w)
	if layout.Shape.Sizing != FitFit {
		t.Errorf("sizing: got %+v, want FitFit",
			layout.Shape.Sizing)
	}
	if layout.Shape.Width <= 0 {
		t.Error("expected positive width")
	}
	if layout.Shape.Height <= 0 {
		t.Error("expected positive height")
	}
}

func TestTextWrapModeSizing(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(
		Text(TextCfg{Text: "wrap me", Mode: TextModeWrap}), w)
	if layout.Shape.Sizing != FillFit {
		t.Errorf("wrap mode sizing: got %+v, want FillFit",
			layout.Shape.Sizing)
	}
}

func TestTextPasswordMode(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(
		Text(TextCfg{Text: "secret", IsPassword: true}), w)
	if layout.Shape.TC == nil {
		t.Fatal("expected TC")
	}
	if !layout.Shape.TC.textIsPassword {
		t.Error("expected password mode")
	}
}

func TestTextInvisible(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(
		Text(TextCfg{Text: "hidden", Invisible: true}), w)
	if !layout.Shape.Disabled || !layout.Shape.OverDraw {
		t.Error("invisible text should be disabled+overdraw")
	}
}

func TestTextA11Y(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(
		Text(TextCfg{Text: "label"}), w)
	if layout.Shape.A11YRole != AccessRoleStaticText {
		t.Errorf("a11y role: got %d", layout.Shape.A11YRole)
	}
}

// A Text's accessible name comes from its own prose. Building that name
// must not cost a heap allocation per frame: every label in an app is a
// Text, so the cost scales with the screen. The empty text builds no
// accessInfo at all, so it is the baseline.
func TestTextA11YInfoNoAlloc(t *testing.T) {
	w := newTestWindow()
	w.viewState.genDepth = 1
	empty := TextCfg{Text: ""}
	prose := TextCfg{Text: "Save changes", A11YCfg: A11YCfg{A11YDescription: "Writes the file"}}

	// Reset the view-phase arenas each run, as a frame does: the name
	// comes from one, and an arena never reset grows on every call.
	base := testing.AllocsPerRun(50, func() {
		w.scratch.resetViewPools()
		_ = Text(empty).GenerateLayout(w)
	})
	got := testing.AllocsPerRun(50, func() {
		w.scratch.resetViewPools()
		_ = Text(prose).GenerateLayout(w)
	})
	if got > base {
		t.Errorf("allocs = %v, want no more than the empty text's %v",
			got, base)
	}

	// The name and description still reach the shape.
	s := Text(prose).GenerateLayout(w).Shape
	if s.a11Y == nil || s.a11Y.Label != "Save changes" ||
		s.a11Y.Description != "Writes the file" {
		t.Fatalf("a11Y = %+v, want label and description from cfg", s.a11Y)
	}
}

// Ellipsis, on a single-line Text: the box may shrink below its content,
// so generation pins the measured width as the maximum and drops the
// minimum entirely (#1722).
func TestTextEllipsisSizing(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(Text(TextCfg{
		Text:     "a long single-line label",
		Ellipsis: true,
	}), w)
	if !layout.Shape.TC.ellipsis {
		t.Error("shape flag not set")
	}
	if layout.Shape.Sizing != FillFit {
		t.Errorf("sizing: got %+v, want FillFit", layout.Shape.Sizing)
	}
	if layout.Shape.MinWidth != 0 {
		t.Errorf("MinWidth = %v, want 0", layout.Shape.MinWidth)
	}
	// Width is still the measured width at generation, so the pin reads
	// as MaxWidth == Width.
	if layout.Shape.MaxWidth != layout.Shape.Width {
		t.Errorf("MaxWidth = %v, want the measured %v",
			layout.Shape.MaxWidth, layout.Shape.Width)
	}
}

// Ellipsis is a single-line behavior. The gate is where the Cfg crosses
// into the shape, so every reader of the shape flag (layoutWrapTextNode,
// layoutWidthsDepth) agrees without its own mode check.
func TestTextEllipsisIgnoredOffSingleLine(t *testing.T) {
	w := &Window{}
	for _, mode := range []TextMode{
		TextModeMultiline, TextModeWrap, TextModeWrapKeepSpaces,
	} {
		layout := generateViewLayout(Text(TextCfg{
			Text: "two\nlines", Mode: mode, Ellipsis: true,
		}), w)
		if layout.Shape.TC.ellipsis {
			t.Errorf("mode %d: shape flag set", mode)
		}
		if layout.Shape.MaxWidth != 0 {
			t.Errorf("mode %d: MaxWidth = %v, want 0",
				mode, layout.Shape.MaxWidth)
		}
	}
	// A password's box is measured on its masked bullets, so a cut on
	// the raw text would carry wrong offsets, and the mask replaces the
	// ellipsis rune with a bullet anyway — nothing to show. applyTextAnim
	// skips a reveal for the same reason.
	layout := generateViewLayout(Text(TextCfg{
		Text: "secret", IsPassword: true, Ellipsis: true,
	}), w)
	if layout.Shape.TC.ellipsis {
		t.Error("password: shape flag set")
	}
	if layout.Shape.MaxWidth != 0 {
		t.Errorf("password: MaxWidth = %v, want 0", layout.Shape.MaxWidth)
	}
}

// The frame a typewriter reveal runs in keeps the whole string: the
// reveal's byte offsets were computed from the full text at generation
// (applyTextAnim), and the render fallback slices the displayed string at
// them (renderText). The frame after the reveal completes cuts normally.
func TestTextEllipsisTypewriterDefers(t *testing.T) {
	const full = "Typewriters reveal this one rune at a time"
	w := newTestWindow()
	w.windowWidth, w.windowHeight = 300, 100
	view := func(*Window) View {
		return Row(ContainerCfg{
			Sizing:     FixedFit,
			Width:      80,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Content: []View{Text(TextCfg{
				ID:        "tw",
				Text:      full,
				Ellipsis:  true,
				TextStyle: TextStyle{Size: 10},
				Anim:      TextAnimCfg{Kind: TextAnimTypewriter},
			})},
		})
	}
	seedTextAnim(w, "tw", 0.5) // mid-reveal
	w.TestRender(view)
	tw, ok := w.layout.FindByID("tw")
	if !ok {
		t.Fatal("no text shape")
	}
	if got := tw.Shape.TC.Text; got != full {
		t.Errorf("revealing frame cut to %q, want the whole %q", got, full)
	}
	seedTextAnim(w, "tw", 1) // reveal complete
	w.TestRender(nil)
	tw, _ = w.layout.FindByID("tw")
	head, cut := strings.CutSuffix(tw.Shape.TC.Text, ellipsis)
	if !cut || !strings.HasPrefix(full, head) {
		t.Errorf("completed label %q", tw.Shape.TC.Text)
	}
}

// A single-line Text the layout narrows ends in an ellipsis, keeps the
// full text for the next cut, and its cut width fits the box (#1722).
func TestTextEllipsisCut(t *testing.T) {
	const full = "A long label that wants more room than the box"
	w := newTestWindow()
	w.windowWidth, w.windowHeight = 300, 100
	w.TestRender(func(*Window) View {
		return Row(ContainerCfg{
			ID:         "row",
			Sizing:     FixedFit,
			Width:      120,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Content: []View{Text(TextCfg{
				Text:      full,
				Ellipsis:  true,
				TextStyle: TextStyle{Size: 10}, // 6 px per rune, no measurer
			})},
		})
	})
	row, ok := w.layout.FindByID("row")
	if !ok {
		t.Fatal("no row")
	}
	label := tabText(row)
	if label == nil {
		t.Fatal("no text shape in the row")
	}
	got := label.TC.Text
	head, cut := strings.CutSuffix(got, ellipsis)
	if !cut || head == "" || !strings.HasPrefix(full, head) {
		t.Errorf("narrowed label %q", got)
	}
	if label.TC.whole != full {
		t.Errorf("whole = %q, want %q", label.TC.whole, full)
	}
	if label.MinWidth != 0 {
		t.Errorf("MinWidth = %v, want 0", label.MinWidth)
	}
	fullW := w.TextWidth(full, TextStyle{Size: 10})
	if label.MaxWidth != fullW {
		t.Errorf("MaxWidth = %v, want the measured %v",
			label.MaxWidth, fullW)
	}
	if got := w.TextWidth(got, *label.TC.TextStyle); got > label.Width+0.5 {
		t.Errorf("cut label %v wide, box %v", got, label.Width)
	}
}

// A frame with room does not cut, and a later narrow frame cuts again.
// The text config is rebuilt each frame from the Cfg, so one frame's cut
// never feeds the next (#1722).
func TestTextEllipsisRecutsEachFrame(t *testing.T) {
	const full = "Narrow rooms cut this down to size"
	w := newTestWindow()
	w.windowWidth, w.windowHeight = 300, 100
	// The view fn re-runs per frame, so the row width is read at render
	// time, not captured once. 34 runes measure 204 px at 6 px per rune:
	// roomy at 260, cut at 80.
	width := float32(260)
	w.TestRender(func(*Window) View {
		return Row(ContainerCfg{
			ID:         "row",
			Sizing:     FixedFit,
			Width:      width,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Content: []View{Text(TextCfg{
				Text:      full,
				Ellipsis:  true,
				TextStyle: TextStyle{Size: 10},
			})},
		})
	})
	row, _ := w.layout.FindByID("row")
	if got := tabText(row).TC.Text; got != full {
		t.Errorf("roomy label %q, want %q", got, full)
	}
	width = 80
	w.TestRender(nil)
	row, _ = w.layout.FindByID("row")
	label := tabText(row)
	head, cut := strings.CutSuffix(label.TC.Text, ellipsis)
	if !cut || !strings.HasPrefix(full, head) {
		t.Errorf("narrow label %q", label.TC.Text)
	}
	w.TestRender(nil)
	row, _ = w.layout.FindByID("row")
	if label = tabText(row); label.TC.whole != full {
		t.Errorf("whole = %q, want %q after two narrow frames",
			label.TC.whole, full)
	}
}

// The ellipsis cap is the measured content width, not the caller's
// MinWidth merged into it: a cap inflated by that floor cut a text that
// already fit its box (#1737 review). An app MinWidth is a request to
// the layout, not content.
func TestTextEllipsisMinWidthNotTheCap(t *testing.T) {
	w := &Window{}
	style := TextStyle{Size: 10}
	layout := generateViewLayout(Text(TextCfg{
		Text: "abc", MinWidth: 200, Ellipsis: true, TextStyle: style,
	}), w)
	if got := layout.Shape.MaxWidth; got != w.TextWidth("abc", style) {
		t.Errorf("MaxWidth = %v, want the measured %v",
			got, w.TextWidth("abc", style))
	}
}

// A text that fits its box keeps no ellipsis even when an app MinWidth
// sits above the box: the cut answers the box, not the floor.
func TestTextEllipsisMinWidthDoesNotCut(t *testing.T) {
	w := newTestWindow()
	w.windowWidth, w.windowHeight = 300, 100
	w.TestRender(func(*Window) View {
		return Row(ContainerCfg{
			ID:         "row",
			Sizing:     FixedFit,
			Width:      80,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Content: []View{Text(TextCfg{
				Text:      "abc",
				MinWidth:  200,
				Ellipsis:  true,
				TextStyle: TextStyle{Size: 10},
			})},
		})
	})
	row, _ := w.layout.FindByID("row")
	if got := tabText(row).TC.Text; got != "abc" {
		t.Errorf("label %q, want the uncut %q", got, "abc")
	}
}

// ellipsisBudgetMeasurer mirrors the real measurers' budget: go-glyph's
// TextWidth refuses a candidate past glyph.MaxTextLength and answers 0
// (TextSystem.TextWidth), which the fit check in the search reads as
// "fits" unless the search stays inside the budget.
type ellipsisBudgetMeasurer struct{ stubTextMeasurer }

func (m *ellipsisBudgetMeasurer) TextWidth(text string, s TextStyle) float32 {
	if len(text) > glyph.MaxTextLength {
		return 0
	}
	return m.stubTextMeasurer.TextWidth(text, s)
}

// A text past the shaper's budget does not come back whole with an
// ellipsis appended: the search domain stays inside what the measurer
// can measure (#1737 review).
func TestEllipsizeMeasurerBudget(t *testing.T) {
	w := &Window{windowBackend: windowBackend{
		textMeasurer: &ellipsisBudgetMeasurer{
			stubTextMeasurer: stubTextMeasurer{charWidth: 6, fontHeight: 12},
		},
	}}
	style := TextStyle{Size: 10}
	text := strings.Repeat("a", 21000)

	// A box wide enough for any candidate: the cut must stop at the
	// budget, not accept every oversize probe as fitting.
	got := ellipsize(text, style, 1e9, w)
	if !strings.HasSuffix(got, ellipsis) {
		t.Fatalf("no ellipsis: len %d", len(got))
	}
	if len(got) > glyph.MaxTextLength {
		t.Errorf("cut len %d, want at most the budget %d",
			len(got), glyph.MaxTextLength)
	}
	head, _ := strings.CutSuffix(got, ellipsis)
	if head != text[:len(head)] {
		t.Errorf("cut is not a prefix of the text: len %d", len(head))
	}

	// A narrow box on the same text cuts inside the budget normally. The
	// stub measures bytes, so the 3-byte ellipsis costs 18: 7 a's plus it
	// is the longest pair under 60.
	if got := ellipsize(text, style, 60, w); got != "aaaaaaa…" {
		t.Errorf("narrow cut %q", got)
	}

	// A single grapheme cluster larger than the budget has no boundary
	// inside it: the box shows the ellipsis alone, not an unmeasurable
	// whole cluster with an ellipsis appended (#1737 review).
	cluster := strings.Repeat("\u2764\ufe0f\u200d", 4000) + "\u2764\ufe0f"
	if got := ellipsize(cluster, style, 1e9, w); got != ellipsis {
		t.Errorf("giant cluster cut %q, want the ellipsis alone", got)
	}
}
