package gui

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const ellipsis = "…"

// ellipsizeText cuts a single-line text that the layout made narrower than
// its content, and ends it with an ellipsis (TextCfg.ellipsis, #1472). It
// runs after the widths are final. The text config is rebuilt each frame, so
// the full text is not lost.
func ellipsizeText(shape *Shape, tc *ShapeTextConfig, w *Window) {
	// MaxWidth is the width of the whole text (textView.GenerateLayout).
	if tc.TextStyle == nil || shape.Width >= shape.MaxWidth-f32Tolerance {
		return
	}
	tc.Text = ellipsize(
		singleLineDisplayText(tc.Text), *tc.TextStyle, shape.Width, w)
	tc.shown = ""
}

// ellipsize returns the longest start of text that fits in width together
// with an ellipsis, or the ellipsis alone.
func ellipsize(text string, style TextStyle, width float32, w *Window) string {
	// lo is a byte length that fits, hi the longest that may.
	lo, hi := 0, len(text)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		cut := cutBefore(text, mid)
		if cut <= lo {
			// No boundary in (lo, mid]: look above mid.
			cut = cutAfter(text, mid)
			if cut > hi {
				break
			}
		}
		if w.TextWidth(text[:cut]+ellipsis, style) <= width+f32Tolerance {
			lo = cut
		} else {
			hi = cut - 1
		}
	}
	return strings.TrimRightFunc(text[:lo], unicode.IsSpace) + ellipsis
}

// isCut reports whether text may be cut at byte i: at the start of a rune
// that does not join the one before it. This keeps accents on their letters
// and joined emoji whole.
func isCut(text string, i int) bool {
	if i <= 0 || i >= len(text) {
		return true
	}
	if !utf8.RuneStart(text[i]) {
		return false
	}
	r, _ := utf8.DecodeRuneInString(text[i:])
	prev, _ := utf8.DecodeLastRuneInString(text[:i])
	const joiner = '‍'
	return !unicode.Is(unicode.M, r) && r != joiner && prev != joiner
}

func cutBefore(text string, i int) int {
	for !isCut(text, i) {
		i--
	}
	return i
}

func cutAfter(text string, i int) int {
	for !isCut(text, i) {
		i++
	}
	return i
}
