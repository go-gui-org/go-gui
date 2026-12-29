package gui

import (
	"strings"
	"unicode"

	"github.com/rivo/uniseg"

	"github.com/go-gui-org/go-glyph"
)

const ellipsis = "…"

// maxEllipsizeCut bounds the cut candidate inside the shaper's budget:
// the candidate measured is text[:cut] plus the 3-byte ellipsis, and
// go-glyph's TextWidth answers 0 for a candidate past MaxTextLength —
// a refusal, not a measurement.
const maxEllipsizeCut = glyph.MaxTextLength - len(ellipsis)

// ellipsizeText cuts a single-line text that the layout made narrower than
// its content, and ends it with an ellipsis (TextCfg.Ellipsis, #1472). It
// runs after the widths are final. The text config is rebuilt each frame, so
// the full text is not lost.
func ellipsizeText(shape *Shape, tc *ShapeTextConfig, w *Window) {
	// MaxWidth is the width of the whole text (textView.GenerateLayout).
	if tc.whole != "" {
		tc.Text, tc.shown, tc.whole = tc.whole, "", ""
	}
	if tc.TextStyle == nil || shape.Width >= shape.MaxWidth-f32Tolerance {
		return
	}
	tc.whole = tc.Text
	tc.Text = ellipsize(
		singleLineDisplayText(tc.Text), *tc.TextStyle, shape.Width, w)
	tc.shown = ""
}

// ellipsisKeyCopy is inputKeyCopy for a cut text. The selection was made on
// the text as shown, but the clipboard gets the bytes of the full text that
// it stands for. The rules of inputKeyCopy are kept: a password is not
// copied, and the key is consumed even when there is nothing to copy.
func ellipsisKeyCopy(tc *ShapeTextConfig, id string, e *Event, w *Window) bool {
	if !isShortcut(e.Modifiers) {
		return false
	}
	is := inputStateOrDefault(id, w).in(tc.Text)
	// A selection made in a wider box can reach past the shown text. It has
	// no highlight then (renderInputSelection), and a copy must not take
	// text that the user does not see as selected.
	if int(max(is.selectBeg, is.selectEnd)) > len(tc.Text) {
		return true
	}
	is = ellipsisSelection(is, tc.Text, len(tc.whole))
	if copied, ok := editSelectedText(tc.whole, is, tc.textIsPassword); ok {
		w.SetClipboard(copied)
	}
	return true
}

// ellipsisSelection maps a selection in the cut text shown to the full text,
// which is wholeLen bytes. An offset in the kept head is the same in both,
// because the cut and singleLineDisplayText keep the bytes before it. The
// ellipsis stands for the hidden tail: an end past the head moves to the end
// of the full text, and a start past the head moves to the end of the head.
func ellipsisSelection(is inputState, shown string, wholeLen int) inputState {
	head := uint32(max(0, len(shown)-len(ellipsis)))
	beg, end := u32Sort(is.selectBeg, is.selectEnd)
	if beg == end {
		return is
	}
	if end > head {
		end = uint32(wholeLen)
	}
	is.selectBeg, is.selectEnd = min(beg, head), end
	return is
}

// ellipsize returns the longest start of text that fits in width together
// with an ellipsis, or the ellipsis alone. The search stays inside the
// shaper's budget: a refusal (width 0, see maxEllipsizeCut) reads as
// "fits" to the check below, so an uncapped search on a text past the
// budget returned the whole text with an ellipsis appended (#1737
// review). A box wider than the budget cuts at the budget.
func ellipsize(text string, style TextStyle, width float32, w *Window) string {
	// lo is a cluster boundary that fits, hi the longest length that may.
	lo, hi := 0, len(text)
	// No boundary inside the budget — a single cluster larger than it —
	// leaves no candidate the measurer can answer for, so the box shows
	// the ellipsis alone (the function's degenerate answer) rather than
	// returning an oversize string the shaper would refuse anyway
	// (#1737 review).
	if hi > maxEllipsizeCut {
		before, _ := clusterAround(text, maxEllipsizeCut)
		if before <= lo {
			return ellipsis
		}
		hi = before
	}
	for lo < hi {
		mid := (lo + hi + 1) / 2
		cut, next := clusterAround(text, mid)
		if cut <= lo {
			// No boundary in (lo, mid]: look above mid.
			cut = next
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

// clusterAround returns the last grapheme boundary at or before byte i and
// the first one at or after it. It segments from the start, so a cluster of
// any length stays whole, and it allocates nothing: this runs in each frame.
func clusterAround(text string, i int) (before, after int) {
	rest, state := text, -1
	for len(rest) > 0 && after < i {
		var cluster string
		cluster, rest, _, state = uniseg.FirstGraphemeClusterInString(rest, state)
		before, after = after, after+len(cluster)
	}
	if after == i {
		before = i
	}
	return before, after
}
