package gui

import (
	"strings"
	"testing"
)

// A text's block persists across frames under its identity, so a frame
// that changes nothing shapes nothing. These cover the shapes that lost
// their block every frame.

// shapesPerRebuild renders view once, then counts the layouts shaped
// over five more frames that change nothing.
func shapesPerRebuild(t *testing.T, view func(*Window) View) int {
	t.Helper()
	w := newBlockTestWindow(t)
	m := &probeCountingBlockMeasurer{}
	w.textMeasurer = m
	w.TestRender(view)
	before := m.full + m.probes
	for range 5 {
		w.TestRender(nil)
	}
	return m.full + m.probes - before
}

// One large string shown by two anonymous Texts of different widths:
// each keeps its own block. Keyed by the string alone, they shared one
// and reset it to each other's width every frame.
func TestAnonymousTextBlockPerWidth(t *testing.T) {
	text := strings.Repeat("lorem ipsum dolor sit amet ", 160)
	box := func(width float32) View {
		return Column(ContainerCfg{Sizing: FixedFit, Width: width,
			SizeBorder: NoBorder, Content: []View{
				Text(TextCfg{Text: text, Mode: TextModeWrap}),
			}})
	}
	n := shapesPerRebuild(t, func(*Window) View {
		return Row(ContainerCfg{Sizing: FillFill, Content: []View{
			box(300), box(200),
		}})
	})
	if n != 0 {
		t.Fatalf("five unchanged frames shaped %d layouts, want 0", n)
	}
}

// A wrapped Text in a centred column shrinks to its longest line, and
// the block adopts that width so the render pass reuses it. The next
// frame asks for the column's width again: the block must take that as
// the same shaping, or it is rebuilt every frame.
func TestShrinkWrappedTextBlockKeepsItsChunks(t *testing.T) {
	// 20-letter words: one per line, 200 px of the 370 the column gives.
	text := strings.Repeat("abcdefghijklmnopqrst ", 450) // ~9 KB
	n := shapesPerRebuild(t, func(*Window) View {
		return Column(ContainerCfg{Sizing: FillFill, HAlign: HAlignCenter,
			Content: []View{
				Text(TextCfg{ID: "t", Text: text, Mode: TextModeWrap}),
			}})
	})
	if n != 0 {
		t.Fatalf("five unchanged frames shaped %d layouts, want 0", n)
	}
}

// After a shrink, an edit re-chunks a paragraph, and it is shaped at the
// width the column gives, not the narrower one the box adopted. A line of
// 300 px fits the 370 px column: shaped at the box's old 200 px it would
// wrap, and the box would stay at 200 px.
func TestShrinkWrappedTextEditShapesAtColumnWidth(t *testing.T) {
	w := newBlockTestWindow(t)
	text := strings.Repeat("abcdefghijklmnopqrst ", 450)
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{Sizing: FillFill, HAlign: HAlignCenter,
			Content: []View{
				Text(TextCfg{ID: "t", Text: text, Mode: TextModeWrap}),
			}})
	})
	// At the top, so the frame draws and shapes it.
	text = strings.Repeat("ab ", 10) + "\n" + text
	w.TestRender(nil)
	w.TestRender(nil)
	ly, ok := w.layout.FindByID("t")
	if !ok {
		t.Fatal("text not found")
	}
	if got := ly.Shape.Width; !f32AreClose(got, 300) {
		t.Fatalf("box width after the edit = %v, want 300", got)
	}
}

// One large string shown by two anonymous Texts at one width in two
// sizes: each keeps its own block. Keyed without the style, they shared
// one, reset it to each other's style every frame, and the first drew
// the glyphs the second shaped.
func TestAnonymousTextBlockPerStyle(t *testing.T) {
	text := strings.Repeat("lorem ipsum dolor sit amet ", 160)
	box := func(size float32) View {
		return Column(ContainerCfg{Sizing: FixedFit, Width: 300,
			SizeBorder: NoBorder, Content: []View{
				Text(TextCfg{Text: text, Mode: TextModeWrap,
					TextStyle: TextStyle{Size: size, Color: RGB(255, 255, 255)}}),
			}})
	}
	n := shapesPerRebuild(t, func(*Window) View {
		return Row(ContainerCfg{Sizing: FillFill, Content: []View{
			box(14), box(20),
		}})
	})
	if n != 0 {
		t.Fatalf("five unchanged frames shaped %d layouts, want 0", n)
	}
}

// A short anonymous wrapped Text keeps its block across frames (#1389).
// Before, a text of textChunkBytes or less got a new block each frame,
// so an unchanged paragraph was shaped again on every scroll frame.
func TestAnonymousShortTextBlockPersists(t *testing.T) {
	n := shapesPerRebuild(t, func(*Window) View {
		return Column(ContainerCfg{Sizing: FillFill, Content: []View{
			Text(TextCfg{Text: "lorem ipsum dolor sit amet", Mode: TextModeWrap}),
			Text(TextCfg{Text: "consectetur adipiscing elit"}),
		}})
	})
	if n != 0 {
		t.Fatalf("five unchanged frames shaped %d layouts, want 0", n)
	}
}

// A view that builds its string again each frame (fmt.Sprintf in an app)
// gives the same content at a new address. A short text is keyed by
// content, so it still hits (#1389).
func TestAnonymousRebuiltTextBlockHits(t *testing.T) {
	for _, size := range []int{80, 600, textChunkBytes} {
		src := strings.Repeat("x", size)
		n := shapesPerRebuild(t, func(*Window) View {
			return Column(ContainerCfg{Sizing: FillFill, Content: []View{
				Text(TextCfg{Text: strings.Clone(src), Mode: TextModeWrap}),
			}})
		})
		if n != 0 {
			t.Errorf("%d B: five rebuilt frames shaped %d layouts, want 0", size, n)
		}
	}
}

// Two anonymous Texts with one string in two modes keep a block each:
// the mode is part of the key.
func TestAnonymousTextBlockPerMode(t *testing.T) {
	n := shapesPerRebuild(t, func(*Window) View {
		return Column(ContainerCfg{Sizing: FillFill, Content: []View{
			Text(TextCfg{Text: "lorem ipsum dolor", Mode: TextModeWrap}),
			Text(TextCfg{Text: "lorem ipsum dolor", Mode: TextModeSingleLine}),
		}})
	})
	if n != 0 {
		t.Fatalf("five unchanged frames shaped %d layouts, want 0", n)
	}
}

// Two anonymous Texts with one key share one block in a frame. Each
// still lays out to the same box, and neither reshapes on a later frame.
func TestAnonymousTextBlockSharedByTwin(t *testing.T) {
	view := func(*Window) View {
		return Column(ContainerCfg{Sizing: FillFill, Content: []View{
			Text(TextCfg{ID: "a", Text: "twin text here", Mode: TextModeWrap}),
			Text(TextCfg{Text: "twin text here", Mode: TextModeWrap}),
			Text(TextCfg{Text: "twin text here", Mode: TextModeWrap}),
		}})
	}
	if n := shapesPerRebuild(t, view); n != 0 {
		t.Fatalf("five unchanged frames shaped %d layouts, want 0", n)
	}
	w := newBlockTestWindow(t)
	w.TestRender(view)
	kids := w.layout.Children[0].Children
	if len(kids) != 3 {
		t.Fatalf("got %d children, want 3", len(kids))
	}
	for i := 1; i < 3; i++ {
		a, b := kids[0].Shape, kids[i].Shape
		if a.Width != b.Width || a.Height != b.Height {
			t.Errorf("twin %d is %vx%v, want %vx%v", i, b.Width, b.Height, a.Width, a.Height)
		}
	}
	if kids[1].Shape.TC.block != kids[2].Shape.TC.block {
		t.Error("two anonymous twins do not share one block")
	}
}

// A changed anonymous text, width or style misses the cache and shapes
// again.
func TestAnonymousTextBlockMissesOnChange(t *testing.T) {
	w := newBlockTestWindow(t)
	m := &probeCountingBlockMeasurer{}
	w.textMeasurer = m
	text, width, size := "lorem ipsum dolor", float32(300), float32(14)
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{Sizing: FixedFit, Width: width,
			SizeBorder: NoBorder, Content: []View{
				Text(TextCfg{Text: text, Mode: TextModeWrap,
					TextStyle: TextStyle{Size: size, Color: RGB(255, 255, 255)}}),
			}})
	})
	for _, change := range []struct {
		name string
		do   func()
	}{
		{"text", func() { text = "sit amet consectetur" }},
		{"width", func() { width = 200 }},
		{"style", func() { size = 20 }},
	} {
		change.do()
		before := m.full + m.probes
		w.TestRender(nil)
		if m.full+m.probes == before {
			t.Errorf("a %s change shaped nothing", change.name)
		}
	}
}

// An anonymous text that leaves the tree drops its block within two view
// passes; one that stays keeps it.
func TestAnonymousTextBlockCacheDropsTextsThatLeft(t *testing.T) {
	w := newBlockTestWindow(t)
	show := true
	w.TestRender(func(*Window) View {
		content := []View{Text(TextCfg{Text: "stays", Mode: TextModeWrap})}
		if show {
			content = append(content, Text(TextCfg{Text: "leaves", Mode: TextModeWrap}))
		}
		return Column(ContainerCfg{Sizing: FillFill, Content: content})
	})
	held := func() map[string]*textBlock {
		out := map[string]*textBlock{}
		if m := StateMapRead[anonTextBlockKey, *textBlock](w, nsAnonTextBlock); m != nil {
			m.Range(func(_ anonTextBlockKey, b *textBlock) bool {
				out[b.text] = b
				return true
			})
		}
		return out
	}
	first := held()
	if first["stays"] == nil || first["leaves"] == nil {
		t.Fatalf("cache holds %v, want both texts", first)
	}
	show = false
	for range 2 {
		w.TestRender(nil)
	}
	after := held()
	if after["leaves"] != nil {
		t.Error("a text that left the tree still holds its block")
	}
	if after["stays"] != first["stays"] {
		t.Error("a text that stayed lost its block")
	}
}
