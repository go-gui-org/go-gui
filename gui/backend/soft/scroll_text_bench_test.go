//go:build !wasm

// Real-shaper scroll benchmarks for issue #1389: a long non-virtualized
// column of anonymous wrapped Text, scrolled a few pixels each frame. Same
// wasm exclusion as input_keypress_bench_test.go: the shaper needs a DOM there.

package soft

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// scrollTextParagraph is a wrapped paragraph of roughly n bytes. Each row
// gets a distinct prefix so no two rows share content (and so a content key
// cannot collapse the whole column to one cache entry).
func scrollTextParagraph(row, n int) string {
	head := fmt.Sprintf("Row %d. ", row)
	body := strings.Repeat("The quick brown fox jumps over the lazy dog. ",
		n/45+1)
	return (head + body)[:n]
}

// scrollTextWindow builds a window whose view is one scroll column of rows
// anonymous Text paragraphs, each of textBytes bytes. When dynamic is true
// the view builds each string again every frame (fmt.Sprintf in a real
// app), so a key by string pointer misses every frame.
func scrollTextWindow(
	tb testing.TB, rows, textBytes int, dynamic bool,
) *gui.Window {
	tb.Helper()
	w := gui.NewTestWindow(tb, gui.WindowCfg{Width: 800, Height: 600})
	tm, err := prepare(w, 1)
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() { tm.textSys.Free() })
	w.SetTextMeasurer(tm)
	static := make([]string, rows)
	for i := range static {
		static[i] = scrollTextParagraph(i, textBytes)
	}
	w.SetView(func(*gui.Window) gui.View {
		content := make([]gui.View, rows)
		for i := range content {
			s := static[i]
			if dynamic {
				// A fresh backing array each frame, same content.
				s = strings.Clone(s)
			}
			content[i] = gui.Text(gui.TextCfg{
				Text:   s,
				Mode:   gui.TextModeWrap,
				Sizing: gui.FillFit,
			})
		}
		return gui.Column(gui.ContainerCfg{
			ID:         "scroll",
			Sizing:     gui.FillFill,
			Scrollable: true,
			Content:    content,
		})
	})
	w.Update()
	w.Update()
	return w
}

func benchmarkScrollText(b *testing.B, rows, textBytes int, dynamic bool) {
	b.Helper()
	w := scrollTextWindow(b, rows, textBytes, dynamic)
	delta := float32(-7)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		w.ScrollVerticalBy("scroll", delta)
		// Bounce at the ends so the offset stays inside the content.
		if off := w.ScrollVerticalOffset("scroll"); off < -2000 || off >= 0 {
			delta = -delta
		}
		w.Update()
	}
}

// BenchmarkScrollText scrolls a 400-row column. Sizes straddle the 256-byte
// content/pointer key boundary proposed in #1389 and stay under
// textChunkBytes (2048), the size below which an anonymous Text gets no
// cached block today.
func BenchmarkScrollText(b *testing.B) {
	for _, n := range []int{80, 600} {
		for _, dynamic := range []bool{false, true} {
			name := fmt.Sprintf("%dB/static", n)
			if dynamic {
				name = fmt.Sprintf("%dB/dynamic", n)
			}
			b.Run(name, func(b *testing.B) {
				benchmarkScrollText(b, 400, n, dynamic)
			})
		}
	}
}
