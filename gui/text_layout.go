package gui

import (
	"math"
	"slices"
	"strings"
	"unsafe"

	"github.com/go-gui-org/go-glyph"
)

// fallbackLineHeight is the height of one line of text when no
// TextMeasurer is injected — the same 1.4em approximation the initial
// estimate in view_text.go uses. Shared so the estimate and the
// post-sizing fallback below cannot drift apart.
func fallbackLineHeight(style TextStyle) float32 {
	return style.Size * 1.4
}

// plainTextHeightNoMeasurer approximates the height of a text shape
// when w.textMeasurer is nil, i.e. in headless tests.
//
// Without this the shape keeps the single-line estimate assigned in
// view_text.go no matter how much text it holds, because the real
// wrap path (plainTextBlock) needs a measurer and bails.
// Wrapped text then reports one line, a scroll container around it
// never overflows, and TestScroll comes back ErrTestUnhandled for a
// reason that has nothing to do with the widget under test.
//
// Line count is derived from Window.TextWidth, which has its own
// no-measurer approximation (0.6em per rune). The result is an
// estimate of an estimate — right for "does this overflow", wrong for
// any pixel assertion, which is already the documented contract of a
// window built by NewTestWindow.
//
// Empty text reserves one line: the shape still holds a caret, and the
// single-line estimate in view_text.go sizes it the same way.
func plainTextHeightNoMeasurer(
	shape *Shape,
	tc *ShapeTextConfig,
	style TextStyle,
	w *Window,
) float32 {
	lineH := fallbackLineHeight(style)
	if style.LineSpacing != 0 {
		lineH += style.LineSpacing
	}
	// A single-line text shows its line breaks as spaces (#1452).
	if tc.TextMode == TextModeSingleLine {
		return lineH
	}
	wraps := tc.TextMode == TextModeWrap ||
		tc.TextMode == TextModeWrapKeepSpaces
	// Only wrap against a width that sizing has actually resolved; a
	// zero or negative width would divide every line into infinity.
	avail := shape.Width

	// Walk the hard lines with Cut rather than strings.Split: this runs
	// inside the layout walk, once per text shape, and Split would put
	// a slice on the heap for every one of them.
	lines := 0
	rest := tc.Text
	for {
		line, tail, more := strings.Cut(rest, "\n")
		rest = tail
		n := 1
		if wraps && avail > 0 {
			ln := w.TextWidth(line, style)
			// Ceiling division without math.Ceil: one line per full
			// avail, plus one for any remainder.
			n = int(ln / avail)
			if ln > float32(n)*avail {
				n++
			}
			n = max(n, 1)
		}
		lines += n
		if !more {
			break
		}
	}
	return float32(lines) * lineH
}

func plainTextNeedsGlyphLayout(
	shape *Shape,
	tc *ShapeTextConfig,
	style TextStyle,
) bool {
	if shape == nil || tc == nil {
		return false
	}
	// Past one chunk the text is drawn chunk by chunk: a single
	// RenderText command would hand the backend a string the shaper
	// refuses (#1190).
	return plainTextStyleNeedsGlyphLayout(tc, style) ||
		len(tc.Text) > textChunkBytes
}

// plainTextStyleNeedsGlyphLayout reports whether a text shape needs a
// glyph layout for its mode or style, whatever its length. A single-line
// text that needs one only for its length keeps the one-line box
// GenerateLayout gives it (layoutPlainText).
func plainTextStyleNeedsGlyphLayout(tc *ShapeTextConfig, style TextStyle) bool {
	return tc.TextMode != TextModeSingleLine ||
		style.Align != TextAlignLeft ||
		style.LineSpacing != 0 ||
		style.BgColor.A > 0 ||
		style.Features != nil ||
		style.Gradient != nil ||
		style.hasTextTransform() ||
		// A text animation that moves, reveals or shimmers paints
		// through a glyph layout: RenderText has no transform, no
		// per-glyph mask and no gradient. See textAnimRender.
		tc.anim.needsGlyphLayout()
}

func plainTextLayoutWidthArg(
	shape *Shape,
	tc *ShapeTextConfig,
	style TextStyle,
) float32 {
	if shape == nil || tc == nil || shape.Width <= 0 {
		return 0
	}
	if tc.TextMode == TextModeWrap ||
		tc.TextMode == TextModeWrapKeepSpaces {
		return shape.Width
	}
	if style.Align != TextAlignLeft {
		return -shape.Width
	}
	return 0
}

// anonTextBlockKey keys the block of a text shape with no identity
// (nsAnonTextBlock, #1389). Without it, an unchanged paragraph in a long
// non-virtualized column was shaped again on every scroll frame.
//
// A text of textChunkBytes or less is keyed by its content (text), so a
// view that builds the same string again each frame (fmt.Sprintf) still
// hits. The key shares the string's memory with the block's own text, so
// it copies nothing, and hashing even a full chunk costs far less than
// shaping it. A longer text is keyed by its backing memory (ptr, n), so
// a large label the app keeps across frames is not hashed in full on
// every lookup. That hit is content-checked by update, so a different
// text behind the same pointer only costs a re-chunk.
//
// The width, the mode and the shaping style are part of the key: two
// shapes showing one string at two widths or in two sizes would
// otherwise share a block, reset it to each other's every frame, and
// the first would draw what the second shaped.
type anonTextBlockKey struct {
	text      string
	ptr       uintptr
	n         int
	styleHash uint64
	widthBits uint32
	mode      TextMode
}

func makeAnonTextBlockKey(
	text string, widthArg float32, mode TextMode, style TextStyle,
) anonTextBlockKey {
	k := anonTextBlockKey{
		n:         len(text),
		styleHash: textStyleShapingHash(style),
		widthBits: math.Float32bits(widthArg),
		mode:      mode,
	}
	if len(text) <= textChunkBytes {
		k.text = text
	} else {
		k.ptr = uintptr(unsafe.Pointer(unsafe.StringData(text)))
	}
	return k
}

// plainTextBlock returns the chunked layout of a text shape's text at
// the shape's width: the block the frame already resolved for the
// shape, else the one cached under the shape's identity (an input's
// owner or a Text's ID), or for an anonymous text under its content or
// memory (anonTextBlockKey), brought up to date, else a new one.
func plainTextBlock(
	text string, shape *Shape, style TextStyle, w *Window,
) (*textBlock, bool) {
	if w == nil || w.textMeasurer == nil ||
		shape == nil || shape.TC == nil {
		return nil, false
	}
	tc := shape.TC
	widthArg := plainTextLayoutWidthArg(shape, tc, style)
	b := tc.block
	// One of blocks (an identity) or anonBlocks (no identity) is set when
	// the frame has not resolved the shape yet; neither when it has.
	key := ""
	var blocks *BoundedMap[string, *textBlock]
	var anonKey anonTextBlockKey
	var anonBlocks *BoundedMap[anonTextBlockKey, *textBlock]
	if b == nil {
		key = shape.focusKey()
		if key != "" {
			blocks = StateMap[string, *textBlock](w, nsTextBlock, capTextBlocks)
			b, _ = blocks.Get(key)
		} else {
			anonKey = makeAnonTextBlockKey(text, widthArg, tc.TextMode, style)
			anonBlocks = StateMap[anonTextBlockKey, *textBlock](
				w, nsAnonTextBlock, capAnonTextBlocks)
			b, _ = anonBlocks.Get(anonKey)
		}
	}

	sourceText := text
	singleLine := tc.TextMode == TextModeSingleLine
	p, s := -1, -1
	sourceLineBreaks := 0
	if singleLine {
		if b != nil && b.sourceTextSet && b.sourceText == sourceText {
			text = b.text
			sourceLineBreaks = b.sourceLineBreaks
		} else if b != nil && b.sourceTextSet {
			p = commonPrefixLen(b.sourceText, sourceText)
			s = commonSuffixLen(b.sourceText, sourceText, p)
			oldEnd := len(b.sourceText) - s
			newEnd := len(sourceText) - s
			sourceLineBreaks = b.sourceLineBreaks -
				lineBreakCount(b.sourceText[p:oldEnd]) +
				lineBreakCount(sourceText[p:newEnd])
			if sourceLineBreaks == 0 {
				text = sourceText
			} else {
				text = b.text[:p] +
					singleLineDisplayText(sourceText[p:newEnd]) +
					b.text[oldEnd:]
			}
		} else {
			text = singleLineDisplayText(sourceText)
			sourceLineBreaks = lineBreakCount(sourceText)
		}
	}
	if b != nil {
		b.updateKnownDelta(text, widthArg, style, tc.TextMode, w, p, s)
		if shape.focusOwner == "" && len(b.text) <= textBlockEagerBytes &&
			b.hasEstimates() {
			// A Text within the eager budget stays exact, as it was
			// when new: an update leaves what it re-chunked estimated,
			// and an estimated wrapped paragraph guesses the full width,
			// which keeps a shrink-wrapped box from its ink. An Input
			// is left to the renderer, so typing shapes only what shows.
			b.measureAll(w)
			b.settle()
		}
	} else {
		b = newTextBlock(text, widthArg, style, tc.TextMode, w)
		if blocks != nil {
			blocks.Set(key, b)
		} else if anonBlocks != nil {
			anonBlocks.Set(anonKey, b)
		}
	}
	b.sourceText, b.sourceTextSet, b.sourceLineBreaks = "", false, 0
	if singleLine {
		b.sourceText = sourceText
		b.sourceTextSet = true
		b.sourceLineBreaks = sourceLineBreaks
	}
	if blocks != nil || anonBlocks != nil {
		b.seen = w.viewPass
	}
	tc.block = b
	if b.failErr != nil {
		textBlockWarnRefused(shape, b, w)
	}
	if len(b.text) > glyph.MaxTextLength &&
		(style.Gradient != nil || (tc.anim != nil && tc.anim.shimmerOn)) {
		textBlockWarnGradientDropped(shape, b, w)
	}
	return b, true
}

// sweepTextBlocks drops the cached blocks that no layout resolved in this
// view pass or the one before: texts that left the tree. A block holds
// its whole text and up to textBlockLiveLayouts layouts, and the cache is
// bounded by count, so a large text that left would otherwise stay until
// capTextBlocks other identities pushed it out. Same rule as
// pruneContentTransitionStates. Called once per view pass, after layout.
func sweepTextBlocks(w *Window) {
	sweepTextBlockMap(StateMapRead[string, *textBlock](w, nsTextBlock),
		&w.scratch.textBlockStale, w.viewPass)
	sweepTextBlockMap(StateMapRead[anonTextBlockKey, *textBlock](w, nsAnonTextBlock),
		&w.scratch.anonTextBlockStale, w.viewPass)
}

// sweepTextBlockMap drops from m the blocks not seen in viewPass or the
// one before. stale is a scratch slice kept across passes, so the sweep
// allocates nothing once it has grown.
func sweepTextBlockMap[K comparable](
	m *BoundedMap[K, *textBlock], stale *[]K, viewPass uint64,
) {
	if m == nil || m.Len() == 0 {
		return
	}
	// Walk the entries in place: Range takes a closure, which would
	// escape and allocate on every pass.
	buf := (*stale)[:0]
	for k, e := range m.data {
		if b := e.val; b == nil || b.seen+1 < viewPass {
			buf = append(buf, k)
		}
	}
	for _, k := range buf {
		m.Delete(k)
	}
	// Clear so the scratch slice does not keep dropped texts alive.
	clear(buf)
	*stale = buf[:0]
}

// textBlockWarnRefused reports a chunk the shaper refused, once per
// identity: the caret, selection and grapheme delete lose precision in
// that chunk, and nothing else in the frame says why. Gated here as
// well as inside debugWarn: this runs every frame while the block holds
// a refusal, and the variadic args would allocate each time even with the
// check turned off.
func textBlockWarnRefused(shape *Shape, b *textBlock, w *Window) {
	if DebugCategory(debugMask.Load())&DebugGlyphLayoutFallback == 0 {
		return
	}
	w.debugWarn(debugCheckGlyphLayoutFallback, shape.idKey(),
		"glyph layout failed for %q (%d bytes): %v; "+
			"using approximate metrics with degraded caret, "+
			"selection and delete precision",
		shape.idKey(), b.failBytes, b.failErr)
}

// textBlockWarnGradientDropped reports a gradient or shimmer that
// renderTextBlock leaves out, once per identity. Gated here as well as
// inside debugWarn, for the same reason as textBlockWarnRefused.
func textBlockWarnGradientDropped(shape *Shape, b *textBlock, w *Window) {
	if DebugCategory(debugMask.Load())&DebugGlyphLayoutFallback == 0 {
		return
	}
	w.debugWarn(debugCheckTextGradientDropped, shape.idKey(),
		"text %q is %d bytes, past the %d one glyph layout can hold, so "+
			"it draws in its plain colour without its gradient or shimmer",
		shape.idKey(), len(b.text), glyph.MaxTextLength)
}

// longestLine returns the longest hard line of text, in bytes.
func longestLine(text string) string {
	longest := ""
	for {
		line, rest, more := strings.Cut(text, "\n")
		if len(line) > len(longest) {
			longest = line
		}
		if !more {
			return longest
		}
		text = rest
	}
}

// textWidthEstimate approximates the advance of a text that is not
// measured whole (see textView.GenerateLayout), from the average advance
// of a sample. The sizing pass replaces it with the chunked layout's
// width.
func textWidthEstimate(text string, style TextStyle, w *Window) float32 {
	avg := style.Size * 0.5
	if w != nil && w.textMeasurer != nil {
		if wd := w.textMeasurer.TextWidth(textBlockSample, style); wd > 0 &&
			f32IsFinite(wd) {
			avg = wd / float32(len(textBlockSample))
		}
	}
	return float32(utf8RuneCount(text)) * avg
}

// textLayoutStyleEqual reports whether two styles shape to the same
// glyph layout. It is == with what only the draw reads left out: the
// paint colours change the colour stamped on each item but no glyph
// position, and a gradient, a rotation and a transform apply at the
// draw. A view that builds its gradient each frame would otherwise
// re-shape the text on every rebuild. Whether a background or a stroke
// is present does change the layout (the item carries HasBgColor and
// HasStroke), and a gradient's presence decides the chunks
// (textBlockOneLayout), so presence still counts. Font features do
// shape, and are compared by value for the same reason.
func textLayoutStyleEqual(a, b TextStyle) bool {
	if (a.BgColor.A > 0) != (b.BgColor.A > 0) ||
		(a.StrokeColor.A > 0) != (b.StrokeColor.A > 0) ||
		(a.Gradient != nil) != (b.Gradient != nil) ||
		!fontFeaturesEqual(a.Features, b.Features) {
		return false
	}
	a.Color, b.Color = Color{}, Color{}
	a.BgColor, b.BgColor = Color{}, Color{}
	a.StrokeColor, b.StrokeColor = Color{}, Color{}
	a.Gradient, b.Gradient = nil, nil
	a.AffineTransform, b.AffineTransform = nil, nil
	a.RotationRadians, b.RotationRadians = 0, 0
	a.Features, b.Features = nil, nil
	return a == b
}

// fontFeaturesEqual reports whether two feature sets shape alike.
func fontFeaturesEqual(a, b *glyph.FontFeatures) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return slices.Equal(a.OpenTypeFeatures, b.OpenTypeFeatures) &&
		slices.Equal(a.VariationAxes, b.VariationAxes)
}

// textStyleShapingHash hashes what textLayoutStyleEqual compares, so two
// styles it calls equal hash alike, for the key of a block with no
// identity (anonTextBlockKey). TestTextStyleShapingHashCoversEquality
// fails when a field that shapes is left out.
func textStyleShapingHash(s TextStyle) uint64 {
	h := shapingHash(14695981039346656037) // FNV-1a offset basis
	h.str(s.Family)
	h.u64(uint64(s.Typeface))
	for _, f := range [...]float32{s.Size, s.LineSpacing, s.LetterSpacing,
		s.StrokeWidth, s.EmojiBoxWidth, s.CellWidth, s.CellHeight} {
		h.u64(uint64(math.Float32bits(f)))
	}
	h.u64(uint64(s.Align))
	var bits uint64
	for i, b := range [...]bool{s.Underline, s.NoBuiltinBoxGlyphs,
		s.Strikethrough, s.disabledRole, s.glyphRole, s.defaultedColor,
		s.BgColor.A > 0, s.StrokeColor.A > 0, s.Gradient != nil,
		s.Features != nil} {
		if b {
			bits |= 1 << i
		}
	}
	h.u64(bits)
	if f := s.Features; f != nil {
		h.u64(uint64(len(f.OpenTypeFeatures)))
		for _, ft := range f.OpenTypeFeatures {
			h.str(ft.Tag)
			h.u64(uint64(ft.Value))
		}
		h.u64(uint64(len(f.VariationAxes)))
		for _, ax := range f.VariationAxes {
			h.str(ax.Tag)
			h.u64(uint64(math.Float32bits(ax.Value)))
		}
	}
	return uint64(h)
}

// shapingHash is an FNV-1a hash, written out so that hashing a style
// allocates nothing.
type shapingHash uint64

func (h *shapingHash) byte(b byte) {
	*h = (*h ^ shapingHash(b)) * 1099511628211 // FNV-1a prime
}

func (h *shapingHash) u64(v uint64) {
	for range 8 {
		h.byte(byte(v))
		v >>= 8
	}
}

// str hashes s and its length, so "ab"+"c" and "a"+"bc" differ.
func (h *shapingHash) str(s string) {
	for i := 0; i < len(s); i++ {
		h.byte(s[i])
	}
	h.u64(uint64(len(s)))
}

// textPaintEqual reports whether two styles paint in the same colours.
func textPaintEqual(a, b TextStyle) bool {
	return a.Color == b.Color && a.BgColor == b.BgColor &&
		a.StrokeColor == b.StrokeColor
}

// recolorLayoutItems returns a copy of items painted in style's
// colours. The copy comes from the render-phase arena, so the cached
// layout keeps the colours it was shaped with and the next layout pass
// still hits. A plain text is shaped from one style, so every item takes
// the same colours; an emoji item keeps its own (UseOriginalColor).
func recolorLayoutItems(
	items []glyph.Item, style TextStyle, w *Window,
) []glyph.Item {
	out := w.scratch.takeTextItems(len(items))
	copy(out, items)
	fg := colorToGlyph(style.Color)
	bg := colorToGlyph(style.BgColor)
	stroke := colorToGlyph(style.StrokeColor)
	for i := range out {
		if !out[i].UseOriginalColor {
			out[i].Color = fg
		}
		if out[i].HasBgColor {
			out[i].BgColor = bg
		}
		if out[i].HasStroke {
			out[i].StrokeColor = stroke
		}
	}
	return out
}
