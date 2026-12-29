package gui

import (
	"math"
	"slices"
	"testing"

	"github.com/go-gui-org/go-glyph"
)

// iconProbeRune stands in for an icon face's glyph: a private-use
// codepoint, which is where icon fonts put their symbols.
const iconProbeRune = "\ue000"

// runInkMeasurer reports a different ink box per run. That is what makes
// the three bands distinguishable at all: with one box for every string
// the run, cap and figure bands agree, and a test asserting which one a
// widget took would pass whatever the widget did — which is exactly the
// hole the golden harness has, since it runs with no measurer.
type runInkMeasurer struct {
	stubTextMeasurer
	ink map[string]InkBounds
}

func (m *runInkMeasurer) TextInkBounds(text string, _ TextStyle) (
	InkBounds, bool,
) {
	b, ok := m.ink[text]
	return b, ok
}

// bandTestWindow returns a window whose face is 20 tall and whose bands
// disagree by construction:
//
//	"H" (the cap probe)  ink 2..14, centre  8 → cap offset   +2
//	"x" (the x probe)    ink 6..14, centre 10 → x offset      0
//	label band           midpoint of cap and x → label offset +1
//	"0" (the digit probe) ink 4..14, centre  9 → digit offset +1
//	an icon glyph         ink 6..16, centre 11 → run offset    0 (clamped)
//
// The icon is the case the marker exists for: its own ink already sits
// below the box centre, so the right correction for it is none, while
// the cap band would push it down by two.
func bandTestWindow() *Window {
	w := newTestWindow()
	w.SetTextMeasurer(&runInkMeasurer{
		stubTextMeasurer: stubTextMeasurer{charWidth: 10, fontHeight: 20},
		ink: map[string]InkBounds{
			opticalProbe:      {Y: 2, Height: 12, Width: 10},
			opticalXProbe:     {Y: 6, Height: 8, Width: 10},
			opticalDigitProbe: {Y: 4, Height: 10, Width: 10},
			"Save":            {Y: 2, Height: 12, Width: 40},
			iconProbeRune:     {Y: 6, Height: 10, Width: 10},
		},
	})
	return w
}

// bandTestFrame is a container holding one text child at a known Y, so a
// hook run can be read as a displacement.
func bandTestFrame(text string, style TextStyle) Layout {
	frame := Layout{Shape: &Shape{X: 0, Y: 0, Width: 100, Height: 20}}
	frame.Children = []Layout{{Shape: &Shape{
		shapeType: shapeText,
		X:         0, Y: 0, Width: 40, Height: 20,
		TC: &ShapeTextConfig{Text: text, TextStyle: &style},
	}}}
	return frame
}

// An icon glyph has no cap band to speak of, so a container correcting
// its children on the face's caps must leave the glyph on its own ink —
// the answer centerGlyphOnInk gives a checkbox's check. Without the
// style's glyph role there is no way to tell an arrow from a word:
// either can sit inside the cap band (issue #346).
func TestOpticalCapBandLeavesGlyphsOnTheirOwnInk(t *testing.T) {
	w := bandTestWindow()

	iconStyle := TextStyle{Size: 16, glyphRole: true}
	frame := bandTestFrame(iconProbeRune, iconStyle)
	opticalCenterChildren(EventCtx{&frame, nil, w}, opticalBandLabel)
	if got := frame.Children[0].Shape.Y; got != 0 {
		t.Errorf("icon glyph moved by %v, want 0 (its ink is already low)",
			got)
	}

	// The same container, same band, a label rather than a glyph: this
	// one takes the label band, or the test above would pass with the
	// correction switched off entirely.
	labelFrame := bandTestFrame("Save", TextStyle{Size: 16})
	opticalCenterChildren(EventCtx{&labelFrame, nil, w}, opticalBandLabel)
	if got := labelFrame.Children[0].Shape.Y; got != 1 {
		t.Errorf("label moved by %v, want the label offset 1", got)
	}
}

// A blank run keeps taking a content-free correction: an empty digit
// field still shows a caret, positioned from this shape, and declining
// to move it would step the caret as soon as a character arrived. The
// measured band is the one that declines — there the question is about
// ink, and a blank run has none.
func TestOpticalCenterBlankRunFollowsTheBand(t *testing.T) {
	w := bandTestWindow()

	frame := bandTestFrame(" ", TextStyle{Size: 16})
	opticalCenterChildren(EventCtx{&frame, nil, w}, opticalBandDigit)
	if got := frame.Children[0].Shape.Y; got != 1 {
		t.Errorf("blank run on the figure band moved by %v, want 1", got)
	}

	runFrame := bandTestFrame(" ", TextStyle{Size: 16})
	opticalCenterChildren(EventCtx{&runFrame, nil, w}, opticalBandRun)
	if got := runFrame.Children[0].Shape.Y; got != 0 {
		t.Errorf("blank run on the measured band moved by %v, want 0", got)
	}
}

// A button whose label is digits by construction takes the figure band:
// figures measure shorter than caps, so the cap band would land them as
// far low as an uncorrected label sits high.
func TestButtonDigitLabelTakesFigureBand(t *testing.T) {
	w := bandTestWindow()
	frame := bandTestFrame("0", TextStyle{Size: 16})
	frame.Shape.bc = &shapeButtonColors{opticalDigits: true}
	buttonAmendLayout(EventCtx{&frame, nil, w})
	if got := frame.Children[0].Shape.Y; got != 1 {
		t.Errorf("digit label moved by %v, want the figure offset 1", got)
	}

	// The same button without the flag reads the label band, which is
	// the default for every other label.
	capFrame := bandTestFrame("Save", TextStyle{Size: 16})
	capFrame.Shape.bc = &shapeButtonColors{}
	buttonAmendLayout(EventCtx{&capFrame, nil, w})
	if got := capFrame.Children[0].Shape.Y; got != 1 {
		t.Errorf("label moved by %v, want the label offset 1", got)
	}
}

// A non-finite size corrects nothing and memoizes nothing: NaN would
// miss the memo on every frame, +Inf would cache an infinite offset.
func TestOpticalOffsetNonFiniteSize(t *testing.T) {
	w := bandTestWindow()
	for _, size := range []float32{
		float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)),
	} {
		style := TextStyle{Size: size}
		if got := w.opticalCapOffset(style); got != 0 {
			t.Errorf("size %v offset = %v, want 0", size, got)
		}
		if got := w.opticalTextOffset(style, "Save"); got != 0 {
			t.Errorf("size %v run offset = %v, want 0", size, got)
		}
	}
	if m := StateMapRead[opticalKey, float32](w, nsOpticalOffset); m != nil &&
		m.Len() != 0 {
		t.Errorf("memo holds %d entries, want 0", m.Len())
	}
}

// featureInkMeasurer reports a shorter cap band when the style carries
// any OpenType feature, the way small caps shrink an 'H'.
type featureInkMeasurer struct {
	stubTextMeasurer
	calls int
}

func (m *featureInkMeasurer) TextInkBounds(_ string, style TextStyle) (
	InkBounds, bool,
) {
	m.calls++
	if style.Features != nil {
		return InkBounds{Y: 6, Height: 8, Width: 10}, true
	}
	return InkBounds{Y: 2, Height: 12, Width: 10}, true
}

// Features change the ink the offset is solved from, so they must key
// the memo. Two styles that differed only in Features shared one
// entry, and whichever was measured first set the offset for both.
func TestOpticalMemoKeysOnFeatures(t *testing.T) {
	w := newTestWindow()
	w.SetTextMeasurer(&featureInkMeasurer{
		stubTextMeasurer: stubTextMeasurer{fontHeight: 20},
	})
	plain := TextStyle{Size: 16}
	smcp := plain
	smcp.Features = &glyph.FontFeatures{
		OpenTypeFeatures: []glyph.FontFeature{{Tag: "smcp", Value: 1}},
	}
	// Plain: centre 8 against a box centre of 10 → 2. Small caps:
	// centre 10 → 0.
	if got := w.opticalCapOffset(plain); got != 2 {
		t.Errorf("plain offset = %v, want 2", got)
	}
	if got := w.opticalCapOffset(smcp); got != 0 {
		t.Errorf("small-caps offset = %v, want 0", got)
	}
}

// A new measurer invalidates the memo: offsets cached while there was
// none were fallback guesses, and nothing else would replace them.
func TestOpticalMemoClearedOnNewMeasurer(t *testing.T) {
	w := newTestWindow()
	style := TextStyle{Size: 16}
	fallback := w.opticalCapOffset(style)

	w.SetTextMeasurer(&featureInkMeasurer{
		stubTextMeasurer: stubTextMeasurer{fontHeight: 20},
	})
	if got := w.opticalCapOffset(style); got == fallback || got != 2 {
		t.Errorf("offset = %v after a new measurer, want the measured 2 "+
			"(fallback was %v)", got, fallback)
	}
}

// nanInkMeasurer reports an ink box with a NaN edge, as a corrupt face
// can.
type nanInkMeasurer struct{ stubTextMeasurer }

func (nanInkMeasurer) TextInkBounds(string, TextStyle) (InkBounds, bool) {
	return InkBounds{Y: float32(math.NaN()), Height: 12, Width: 10}, true
}

// A NaN ink box must not reach the memo or the shape: a text moved to
// NaN never paints again.
func TestOpticalOffsetRejectsNaNInk(t *testing.T) {
	w := newTestWindow()
	w.SetTextMeasurer(&nanInkMeasurer{
		stubTextMeasurer: stubTextMeasurer{fontHeight: 20},
	})
	style := TextStyle{Size: 16}
	if got := w.opticalCapOffset(style); !f32IsFinite(got) {
		t.Errorf("cap offset = %v, want finite", got)
	}
	if got := w.opticalTextOffset(style, "Save"); !f32IsFinite(got) {
		t.Errorf("run offset = %v, want finite", got)
	}
	if _, ok := w.textInkBounds("Save", style); ok {
		t.Error("textInkBounds accepted a NaN box")
	}
}

// A frame with more corrected labels than the old 100-entry memo held
// must still hit the memo on the next frame. First-in-first-out at 100
// missed every lookup and measured every label every frame.
func TestOpticalMemoHoldsManyLabels(t *testing.T) {
	w := newTestWindow()
	m := &featureInkMeasurer{
		stubTextMeasurer: stubTextMeasurer{fontHeight: 20},
	}
	w.SetTextMeasurer(m)
	style := TextStyle{Size: 16}
	labels := make([]string, 300)
	for i := range labels {
		labels[i] = ScopeIDN("", "n", i)
	}
	for _, l := range labels {
		w.opticalTextOffset(style, l)
	}
	before := m.calls
	for _, l := range labels {
		w.opticalTextOffset(style, l)
	}
	if m.calls != before {
		t.Errorf("second frame measured %d labels again, want 0",
			m.calls-before)
	}
}

// probeLogMeasurer is runInkMeasurer that records every run it is asked
// to measure, so a test can assert which probes a hook reached for.
type probeLogMeasurer struct {
	runInkMeasurer
	probed []string
}

func (m *probeLogMeasurer) TextInkBounds(text string, style TextStyle) (
	InkBounds, bool,
) {
	m.probed = append(m.probed, text)
	return m.runInkMeasurer.TextInkBounds(text, style)
}

// A glyph run must not be clamped by the face's cap band. An icon face
// has no "H", so measuring it makes the text stack load a system
// fallback font — about 30 MB on Fedora — for a bound that means nothing
// for an icon (issue #872). The glyph here sits high (own offset 6 vs
// cap offset 2), so the test also pins that the run keeps its full
// offset rather than the clamped one.
func TestOpticalGlyphRunSkipsCapProbe(t *testing.T) {
	w := newTestWindow()
	m := &probeLogMeasurer{runInkMeasurer: runInkMeasurer{
		stubTextMeasurer: stubTextMeasurer{charWidth: 10, fontHeight: 20},
		ink: map[string]InkBounds{
			opticalProbe:  {Y: 2, Height: 12, Width: 10},
			"Save":        {Y: 0, Height: 8, Width: 40},
			iconProbeRune: {Y: 0, Height: 8, Width: 10},
		},
	}}
	w.SetTextMeasurer(m)

	iconStyle := TextStyle{Size: 16, glyphRole: true}
	frame := bandTestFrame(iconProbeRune, iconStyle)
	opticalCenterChildren(EventCtx{&frame, nil, w}, opticalBandRun)
	if slices.Contains(m.probed, opticalProbe) {
		t.Fatalf("glyph run probed %q in the icon face", opticalProbe)
	}
	if got := frame.Children[0].Shape.Y; got != 6 {
		t.Errorf("glyph moved by %v, want its own ink offset 6", got)
	}

	// Control: a text label on the same band still takes the cap clamp,
	// or the test above would pass with the clamp removed for everyone.
	m.probed = nil
	labelFrame := bandTestFrame("Save", TextStyle{Size: 16})
	opticalCenterChildren(EventCtx{&labelFrame, nil, w}, opticalBandRun)
	if got := labelFrame.Children[0].Shape.Y; got != 2 {
		t.Errorf("label moved by %v, want the cap clamp 2", got)
	}
}

// A control label is centred halfway between the face's cap band and its
// x-height band. Caps alone left a mostly-lowercase label reading low: on
// a showcase button the caps were centred to the pixel while the
// lowercase sat 2.5 device pixels below centre.
//
// The x-height term must not be clamped on its own. On a real face the
// x band sits at or below the box centre, so its offset is zero or
// negative — and clamping it to zero first would turn the blend into
// half the cap offset no matter where the x band is.
func TestOpticalLabelBandBlendsCapAndXHeight(t *testing.T) {
	cases := []struct {
		name string
		x    InkBounds
		want float32
	}{
		// x centre 10 on a box centre of 10: (2 + 0) / 2.
		{"x on centre", InkBounds{Y: 6, Height: 8, Width: 10}, 1},
		// x centre 11, one below: (2 + -1) / 2.
		{"x below centre", InkBounds{Y: 7, Height: 8, Width: 10}, 0.5},
		// x centre 12: (2 + -2) / 2. The blend never moves text up.
		{"x far below", InkBounds{Y: 8, Height: 8, Width: 10}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newTestWindow()
			w.SetTextMeasurer(&runInkMeasurer{
				stubTextMeasurer: stubTextMeasurer{fontHeight: 20},
				ink: map[string]InkBounds{
					opticalProbe:  {Y: 2, Height: 12, Width: 10},
					opticalXProbe: tc.x,
				},
			})
			style := TextStyle{Size: 16}
			if got := w.opticalLabelOffset(style); got != tc.want {
				t.Errorf("label offset = %v, want %v", got, tc.want)
			}
			// The cap band itself is unchanged: editable fields with a
			// caps alphabet still centre on it.
			if got := w.opticalCapOffset(style); got != 2 {
				t.Errorf("cap offset = %v, want 2", got)
			}
		})
	}
}

// Without an ink box the label band falls back to a fixed fraction of
// the size, below the cap fallback: the blend moves labels less far
// down than caps-only centring did.
func TestOpticalLabelBandFallback(t *testing.T) {
	w := newTestWindow()
	style := TextStyle{Size: 20}
	got := w.opticalLabelOffset(style)
	if want := style.Size * fallbackLabelOffsetRatio; got != want {
		t.Errorf("fallback label offset = %v, want %v", got, want)
	}
	if got >= w.opticalCapOffset(style) {
		t.Errorf("label fallback %v not below cap fallback %v",
			got, w.opticalCapOffset(style))
	}
}

// Texts in one row keep one baseline under the exported label hook, with
// or without a descender: the band depends on the face and size only
// (#1749). OpticalCenterText gives the same row two baselines.
func TestOpticalCenterLabelTextSharesBaseline(t *testing.T) {
	newRow := func() Layout {
		row := bandTestFrame("Save", TextStyle{Size: 16})
		other := bandTestFrame("Typography", TextStyle{Size: 16})
		row.Children = append(row.Children, other.Children...)
		return row
	}
	w := bandTestWindow()

	row := newRow()
	OpticalCenterLabelText(EventCtx{&row, nil, w})
	for i := range row.Children {
		if got := row.Children[i].Shape.Y; got != 1 {
			t.Errorf("text %d moved by %v, want the label offset 1", i, got)
		}
	}

	// The control case: the measured hook splits the same row, so the
	// check above cannot pass for a hook that reads each run.
	measured := newRow()
	OpticalCenterText(EventCtx{&measured, nil, w})
	if a, b := measured.Children[0].Shape.Y, measured.Children[1].Shape.Y; a == b {
		t.Errorf("measured hook moved both texts by %v, want them to differ", a)
	}
}
