package gui

import (
	"math"
	"strings"
	"testing"
)

// Markdown copy buttons and the scroll viewport (#1655). The buttons were
// floats, so arrange lifted them into window-level layers: they were drawn
// and clickable over whatever sat above and below the viewport.

const (
	mdClipDocBtn  = "scroll:md:copy-doc:copy"
	mdClipCodeBtn = "scroll:md:code:1:copy"
	// mdClipGap is the space above the document inside the viewport.
	mdClipGap = 150
)

// mdClipSource has one paragraph and one code block with a long line.
var mdClipSource = "intro\n\n```\n" + strings.Repeat("x", 300) + "\n```\n"

// mdClipWindow renders a Markdown view in a 100 px scroll viewport below
// a 100 px header. wrap, when not nil, wraps the document.
func mdClipWindow(t *testing.T, wrap func(View) View) *Window {
	t.Helper()
	w := NewTestWindow(t, WindowCfg{Width: 600, Height: 700, State: new(int)})
	w.TestRender(func(vw *Window) View {
		md := View(vw.Markdown(MarkdownCfg{ID: "md", Source: mdClipSource}))
		if wrap != nil {
			md = wrap(md)
		}
		return Column(ContainerCfg{Sizing: FillFill, Content: []View{
			Rectangle(RectangleCfg{Width: 300, Height: 100, Sizing: FixedFixed}),
			Column(ContainerCfg{
				ID: "scroll", Scrollable: true,
				Width: 400, Height: 100, Sizing: FixedFixed,
				Padding: PaddingNone, Spacing: NoSpacing,
				Content: []View{
					Rectangle(RectangleCfg{Width: 10, Height: mdClipGap, Sizing: FixedFixed}),
					md,
					Rectangle(RectangleCfg{Width: 10, Height: 600, Sizing: FixedFixed}),
				},
			}),
		}})
	})
	return w
}

// mdClipLayout returns the arranged node with the effective ID id.
func mdClipLayout(t *testing.T, w *Window, id string) *Layout {
	t.Helper()
	ly, ok := w.layout.FindByID(id)
	if !ok {
		t.Fatalf("setup: %q not found", id)
	}
	return ly
}

// mdClipScrollOut scrolls the button id just past one edge of the
// viewport, and returns the viewport's top and bottom.
func mdClipScrollOut(t *testing.T, w *Window, id string, above bool) (top, bottom float32) {
	t.Helper()
	view := mdClipLayout(t, w, "scroll").Shape
	top, bottom = view.Y, view.Y+view.Height
	btn := mdClipLayout(t, w, id).Shape
	offset := -(btn.Y - bottom - 2)
	if above {
		offset = -(btn.Y + btn.Height - top + 2)
	}
	w.ScrollVerticalTo("scroll", offset)
	w.TestRender(nil)
	return top, bottom
}

func TestMarkdownCopyButtonsClipToScrollViewport(t *testing.T) {
	for _, id := range []string{mdClipDocBtn, mdClipCodeBtn} {
		for _, above := range []bool{true, false} {
			w := mdClipWindow(t, nil)
			top, bottom := mdClipScrollOut(t, w, id, above)
			for i, c := range w.renderers {
				if !isText(IconFile)(c) {
					continue
				}
				clip := clipAt(w, w.renderers, i)
				if clip.Y < top-0.5 || clip.Y+clip.Height > bottom+0.5 {
					t.Errorf("%s above=%v: icon at y=%v under clip %v..%v, outside viewport %v..%v",
						id, above, c.Y, clip.Y, clip.Y+clip.Height, top, bottom)
				}
			}
		}
	}
}

func TestMarkdownScrolledOutCopyButtonIsNotClickable(t *testing.T) {
	for _, id := range []string{mdClipDocBtn, mdClipCodeBtn} {
		for _, above := range []bool{true, false} {
			w := mdClipWindow(t, nil)
			copied := false
			w.SetClipboardFn(func(string) { copied = true })
			mdClipScrollOut(t, w, id, above)
			s := mdClipLayout(t, w, id).Shape
			x, y := s.X+s.Width/2, s.Y+s.Height/2
			w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft, MouseX: x, MouseY: y})
			w.settle()
			w.EventFn(&Event{Type: EventMouseUp, MouseButton: MouseLeft, MouseX: x, MouseY: y})
			w.settle()
			if copied {
				t.Errorf("%s above=%v: a click outside the viewport copied", id, above)
			}
		}
	}
}

func TestMarkdownVisibleCopyButtonCopies(t *testing.T) {
	for _, tc := range []struct{ id, want string }{
		{mdClipDocBtn, mdClipSource},
		{mdClipCodeBtn, strings.Repeat("x", 300)},
	} {
		w := mdClipWindow(t, nil)
		var got string
		w.SetClipboardFn(func(s string) { got = s })
		s := mdClipLayout(t, w, tc.id).Shape
		view := mdClipLayout(t, w, "scroll").Shape
		w.ScrollVerticalTo("scroll", -(s.Y - view.Y - 10))
		w.TestRender(nil)
		if err := w.TestClick(tc.id); err != nil {
			t.Fatalf("TestClick(%s): %v", tc.id, err)
		}
		if strings.TrimSpace(got) != strings.TrimSpace(tc.want) {
			t.Errorf("%s copied %q, want %q", tc.id, got, tc.want)
		}
	}
}

// The buttons rest mdCopyButtonInset in from the right edge of the
// document and of the code block, mirrored in a right-to-left one, and
// also when the whole document is disabled.
func TestMarkdownCopyButtonRestingPosition(t *testing.T) {
	for _, tc := range []struct {
		name string
		cfg  ContainerCfg
		rtl  bool
	}{
		{"ltr", ContainerCfg{}, false},
		{"rtl", ContainerCfg{TextDir: TextDirRTL}, true},
		{"disabled", ContainerCfg{Disabled: true}, false},
		{"disabled rtl", ContainerCfg{Disabled: true, TextDir: TextDirRTL}, true},
	} {
		w := mdClipWindow(t, func(v View) View {
			cfg := tc.cfg
			cfg.Sizing, cfg.Padding, cfg.SizeBorder = FillFit, PaddingNone, NoBorder
			cfg.Content = []View{v}
			return Column(cfg)
		})
		// The wrapper has no ID, so the button IDs are unchanged.
		for _, id := range []string{mdClipDocBtn, mdClipCodeBtn} {
			btn := mdClipLayout(t, w, id)
			if btn.Parent == nil {
				t.Fatalf("%s %s: no parent", tc.name, id)
			}
			s, p := btn.Shape, btn.Parent.Shape
			wantX := p.X + p.Width - s.Width - mdCopyButtonInset
			if tc.rtl {
				wantX = p.X + mdCopyButtonInset
			}
			// The height is TestMarkdownCopyIconAlignsWithFirstLineTop's.
			if !f32AreClose(s.X, wantX) {
				t.Errorf("%s %s: at x=%v, want %v", tc.name, id, s.X, wantX)
			}
			// The icon moved with its button.
			icon := mdFirstChild(t, btn).Shape
			if icon.X < s.X || icon.X+icon.Width > s.X+s.Width+0.5 {
				t.Errorf("%s %s: icon x=%v left behind, button %v..%v",
					tc.name, id, icon.X, s.X, s.X+s.Width)
			}
		}
	}
}

// The code block button sits in the block's padding, so the block's clip
// must not cut it. A long code line is still cut at the content edge.
func TestMarkdownCodeBlockClip(t *testing.T) {
	w := mdClipWindow(t, nil)
	view := mdClipLayout(t, w, "scroll").Shape
	btn := mdClipLayout(t, w, mdClipCodeBtn)
	w.ScrollVerticalTo("scroll", -(btn.Shape.Y - view.Y - 10))
	w.TestRender(nil)
	btn = mdClipLayout(t, w, mdClipCodeBtn)
	s, block := btn.Shape, btn.Parent

	// The second icon drawn is the code block's: the document button is
	// the last child of the document, so it draws after the block.
	i := cmdIndex(w.renderers, isText(IconFile))
	if i < 0 {
		t.Fatal("setup: no copy icon drawn")
	}
	clip := clipAt(w, w.renderers, i)
	if s.X < clip.X-0.5 || s.Y < clip.Y-0.5 ||
		s.X+s.Width > clip.X+clip.Width+0.5 || s.Y+s.Height > clip.Y+clip.Height+0.5 {
		t.Errorf("code copy button %v,%v %vx%v cut by clip %+v", s.X, s.Y, s.Width, s.Height, clip)
	}

	code := mdFirstChild(t, block).Shape
	right := block.Shape.X + block.Shape.Width - block.Shape.Padding.Right
	if !code.Clip || code.X+code.Width > right+0.5 {
		t.Errorf("code column: clip=%v right=%v, want clipped at %v",
			code.Clip, code.X+code.Width, right)
	}
}

// The top of a copy icon is level with the top of the capitals on the
// first line of text beside it. Without a measurer that reads ink, the top
// of the button is level with the top of that line.
func TestMarkdownCopyIconAlignsWithFirstLineTop(t *testing.T) {
	// The capitals start 5 below the line box, the icon's ink 1 below
	// its own.
	const capTop, iconTop = 5, 1
	ink := map[string]InkBounds{
		opticalProbe: {Y: capTop, Width: 8, Height: 9},
		IconFile:     {Y: iconTop, Width: 8, Height: 12},
	}
	long := strings.Repeat("word ", 80)
	for _, tc := range []struct{ name, source, id string }{
		{"paragraph", long, "md:copy-doc:copy"},
		{"heading", "# Title\n\ntext", "md:copy-doc:copy"},
		{"list", "- item", "md:copy-doc:copy"},
		{"quote", "> quoted", "md:copy-doc:copy"},
		{"quoted heading", "> # Title", "md:copy-doc:copy"},
		{"code first", "```\ncode\n```", "md:copy-doc:copy"},
		{"code button", "```\ncode\n```", "md:code:0:copy"},
	} {
		for _, measured := range []bool{true, false} {
			w := NewTestWindow(t, WindowCfg{Width: 400, Height: 400, State: new(int)})
			if measured {
				w.SetTextMeasurer(&runInkMeasurer{
					stubTextMeasurer: stubTextMeasurer{charWidth: 8, fontHeight: 20},
					ink:              ink,
				})
			}
			w.TestRender(func(vw *Window) View {
				return vw.Markdown(MarkdownCfg{ID: "md", Source: tc.source})
			})
			btn := mdClipLayout(t, w, tc.id)
			// The document: a heading has a margin row above it.
			text, _, ok := mdFirstText(btn.Parent, 0)
			if !ok {
				t.Fatalf("%s: setup: no text beside the button", tc.name)
			}
			line := text.Y + text.PaddingTop()
			got, want := btn.Shape.Y, line
			if measured {
				got, want = mdFirstChild(t, btn).Shape.Y+iconTop, line+capTop
			}
			if !f32AreClose(got, want) {
				t.Errorf("%s measured=%v: top y=%v, want %v", tc.name, measured, got, want)
			}
		}
	}
}

// A button with no text beside it keeps the fixed inset: it does not move
// down to text that follows an image or a rule.
func TestMarkdownCopyButtonWithNoTextBeside(t *testing.T) {
	for _, source := range []string{"", "---\n\ntext"} {
		w := NewTestWindow(t, WindowCfg{Width: 400, Height: 400, State: new(int)})
		w.TestRender(func(vw *Window) View {
			return vw.Markdown(MarkdownCfg{ID: "md", Source: source})
		})
		btn := mdClipLayout(t, w, "md:copy-doc:copy")
		if got, want := btn.Shape.Y, btn.Parent.Shape.Y+mdCopyButtonInset; !f32AreClose(got, want) {
			t.Errorf("%q: button y=%v, want %v", source, got, want)
		}
	}
}

// The button is not a float, so its parent's box bounds where it can be
// clicked. A document or code block shorter than the button grows to hold
// it.
func TestMarkdownCopyButtonClickableInShortDocument(t *testing.T) {
	tiny := DefaultMarkdownStyle()
	tiny.Code.Size = 4
	tiny.CodeBlockPadding = PaddingNone
	for _, tc := range []struct {
		name, source, id string
		style            MarkdownStyle
	}{
		{name: "empty", id: "md:copy-doc:copy"},
		{name: "rule", source: "---", id: "md:copy-doc:copy"},
		{name: "tiny code", source: "```\nx\n```", id: "md:code:0:copy", style: tiny},
	} {
		w := NewTestWindow(t, WindowCfg{Width: 400, Height: 400, State: new(int)})
		copied := false
		w.SetClipboardFn(func(string) { copied = true })
		w.TestRender(func(vw *Window) View {
			// A fixed width, so that only the height is short.
			return Column(ContainerCfg{Sizing: FixedFit, Width: 300, Content: []View{
				vw.Markdown(MarkdownCfg{
					ID: "md", Source: tc.source, Padding: NoPadding, Style: tc.style,
				})}})
		})
		btn := mdClipLayout(t, w, tc.id)
		s, p := btn.Shape, btn.Parent.Shape
		if s.Y+s.Height > p.Y+p.Height+0.5 {
			t.Errorf("%s: button bottom %v below its container's %v",
				tc.name, s.Y+s.Height, p.Y+p.Height)
		}
		// The bottom row of the button is the part a short parent cuts.
		x, y := s.X+s.Width/2, s.Y+s.Height-1
		w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft, MouseX: x, MouseY: y})
		w.settle()
		w.EventFn(&Event{Type: EventMouseUp, MouseButton: MouseLeft, MouseX: x, MouseY: y})
		w.settle()
		// An empty source copies an empty string: the handler still ran.
		if !copied {
			t.Errorf("%s: a click on the button's bottom row did nothing", tc.name)
		}
	}
}

// A level-1 heading has a margin row above it. The room for the button is
// reserved on the heading, not on that row, so a long title wraps clear.
func TestMarkdownDocCopyButtonDoesNotOverlapHeading(t *testing.T) {
	long := strings.Repeat("title ", 30)
	for _, source := range []string{"# " + long, "> # " + long} {
		w := NewTestWindow(t, WindowCfg{Width: 400, Height: 400, State: new(int)})
		w.TestRender(func(vw *Window) View {
			return Column(ContainerCfg{Sizing: FixedFit, Width: 300, Content: []View{
				vw.Markdown(MarkdownCfg{ID: "md", Source: source}),
			}})
		})
		btn := mdClipLayout(t, w, "md:copy-doc:copy").Shape
		var heading *Shape
		var find func(*Layout)
		find = func(l *Layout) {
			if strings.HasPrefix(l.Shape.idKey(), "md:h:") {
				heading = l.Shape
			}
			for i := range l.Children {
				find(&l.Children[i])
			}
		}
		find(&w.layout)
		if heading == nil {
			t.Fatalf("%q: setup: heading not found", source[:4])
		}
		if right := heading.X + heading.Width; right > btn.X {
			t.Errorf("%q: heading right edge %v runs under the button at x=%v",
				source[:4], right, btn.X)
		}
	}
}

// countingInkMeasurer gives the check mark a lower ink top than the file
// icon, and counts the measurements.
type countingInkMeasurer struct {
	stubTextMeasurer
	calls int
}

func (m *countingInkMeasurer) TextInkBounds(text string, _ TextStyle) (
	InkBounds, bool,
) {
	m.calls++
	if text == IconCheck {
		return InkBounds{Y: 6, Width: 8, Height: 8}, true
	}
	return InkBounds{Y: 2, Width: 8, Height: 12}, true
}

// The button keeps its place while it shows the check mark, and the ink
// is measured once, not on every arrange pass.
func TestMarkdownCopyButtonStaysPutAndMeasuresOnce(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 400, State: new(int)})
	m := &countingInkMeasurer{stubTextMeasurer: stubTextMeasurer{charWidth: 8, fontHeight: 20}}
	w.SetTextMeasurer(m)
	w.SetClipboardFn(func(string) {})
	w.TestRender(func(vw *Window) View {
		return vw.Markdown(MarkdownCfg{ID: "md", Source: "some text"})
	})
	before := mdClipLayout(t, w, "md:copy-doc:copy").Shape.Y
	calls := m.calls
	w.TestRender(nil)
	if m.calls != calls {
		t.Errorf("a second frame measured ink %d more times", m.calls-calls)
	}
	if err := w.TestClick("md:copy-doc:copy"); err != nil {
		t.Fatalf("TestClick: %v", err)
	}
	btn := mdClipLayout(t, w, "md:copy-doc:copy")
	if mdFirstChild(t, btn).Shape.TC.Text != IconCheck {
		t.Fatal("setup: the check mark is not shown")
	}
	if btn.Shape.Y != before {
		t.Errorf("button moved from y=%v to %v on copy", before, btn.Shape.Y)
	}
}

// A click on a copy button copies and leaves focus where it was. The button
// stays in the Tab order, so the keyboard can still press it.
func TestMarkdownCopyButtonFocusByKeyboardOnly(t *testing.T) {
	for _, id := range []string{"md:copy-doc:copy", "md:code:0:copy"} {
		copies := 0
		w := NewTestWindow(t, WindowCfg{Width: 400, Height: 400, State: new(int)})
		w.SetClipboardFn(func(string) { copies++ })
		w.TestRender(func(vw *Window) View {
			return Column(ContainerCfg{Content: []View{
				Input(InputCfg{ID: "in"}),
				vw.Markdown(MarkdownCfg{ID: "md", Source: "```\ncode\n```"}),
			}})
		})
		w.SetFocus("in")
		if err := w.TestClick(id); err != nil {
			t.Fatalf("TestClick(%s): %v", id, err)
		}
		if copies != 1 {
			t.Errorf("click on %s copied %d times, want 1", id, copies)
		}
		if !w.IsFocus("in") {
			t.Errorf("a click on %s moved focus off the input", id)
		}
		seen := false
		for range 5 {
			got, err := w.TestTab(TabForward)
			if err != nil {
				t.Fatalf("TestTab: %v", err)
			}
			if got == id {
				seen = true
				break
			}
		}
		if !seen {
			t.Fatalf("Tab never reached %s", id)
		}
		for i, key := range []KeyCode{KeyEnter, KeySpace} {
			if err := w.TestKey(id, key, ModNone); err != nil {
				t.Fatalf("TestKey(%s): %v", id, err)
			}
			if copies != i+2 {
				t.Errorf("key %v on %s: %d copies, want %d", key, id, copies, i+2)
			}
		}
	}
}

// Text far below the top of the first block (a caption under a figure from a
// RenderBlock hook) is not a first line: the button keeps the corner, inside
// the document.
func TestMarkdownCopyButtonIgnoresTextFarBelowBlockTop(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 400, State: new(int)})
	w.TestRender(func(vw *Window) View {
		return vw.Markdown(MarkdownCfg{
			ID:     "md",
			Source: "figure",
			RenderBlock: func(_ *Window, _ MarkdownElement) (View, bool) {
				return Column(ContainerCfg{Content: []View{
					Rectangle(RectangleCfg{Sizing: FixedFixed, Width: 100, Height: 120}),
					Text(TextCfg{Text: "caption"}),
				}}), true
			},
		})
	})
	btn := mdClipLayout(t, w, "md:copy-doc:copy")
	want := btn.Parent.Shape.Y + mdCopyButtonInset
	if !f32AreClose(btn.Shape.Y, want) {
		t.Errorf("button y=%v, want %v", btn.Shape.Y, want)
	}
}

// The debug check reads the same press rule as dispatch: a press that does not
// focus a shape is not reported as taking focus.
func TestStealsFocusOnFollowsNoPressFocus(t *testing.T) {
	s := &Shape{
		ID: "b", Focusable: true,
		shapeClip: drawClip{Width: 10, Height: 10},
		events:    &eventHandlers{},
	}
	e := &Event{MouseX: 1, MouseY: 1, MouseButton: MouseLeft}
	if !s.stealsFocusOn(e) {
		t.Fatal("setup: a focusable shape takes focus on a press")
	}
	s.events.noPressFocus = true
	if s.stealsFocusOn(e) {
		t.Error("a noPressFocus shape was reported as taking focus")
	}
}

// The buttons are icon-only and Tab reaches them, so each one has a name for
// assistive technology, also while it shows the check mark.
func TestMarkdownCopyButtonsHaveAccessibleName(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 400, State: new(int)})
	w.SetClipboardFn(func(string) {})
	w.TestRender(func(vw *Window) View {
		return vw.Markdown(MarkdownCfg{ID: "md", Source: "```\ncode\n```"})
	})
	for _, id := range []string{"md:copy-doc:copy", "md:code:0:copy"} {
		for _, state := range []string{"idle", "copied"} {
			btn := mdClipLayout(t, w, id)
			// The click before the second pass must have shown the check
			// mark, or both passes would test the idle button.
			copied := mdFirstChild(t, btn).Shape.TC.Text == IconCheck
			if copied != (state == "copied") {
				t.Fatalf("%s: setup: check mark shown=%v in the %s pass",
					id, copied, state)
			}
			shape := btn.Shape
			if shape.a11Y == nil || shape.a11Y.Label != CurrentLocale().StrCopy {
				t.Errorf("%s %s: no accessible name", id, state)
			}
			if err := w.TestClick(id); err != nil {
				t.Fatalf("TestClick(%s): %v", id, err)
			}
		}
	}
}

// mdFirstChild returns l's first child, and stops the test when l has none.
func mdFirstChild(t *testing.T, l *Layout) *Layout {
	t.Helper()
	if len(l.Children) == 0 {
		t.Fatalf("layout %q has no children", l.Shape.idKey())
	}
	return &l.Children[0]
}

// A caller's text size that is not finite never reaches the memo: a NaN key
// never equals itself, so it would miss every pass and could not be evicted.
func TestMarkdownInkTopSkipsNonFiniteSize(t *testing.T) {
	w := &Window{}
	w.SetTextMeasurer(&stubTextMeasurer{})
	nan := float32(math.NaN())
	for _, size := range []float32{nan, float32(math.Inf(1)), 0, -1} {
		for range 3 {
			if _, ok := w.inkTop(opticalProbe, TextStyle{Size: size}); ok {
				t.Errorf("size %v reported ink", size)
			}
		}
	}
	cache := StateMap[opticalKey, inkTopEntry](w, nsInkTop, capOptical)
	if n := cache.Len(); n != 0 {
		t.Errorf("memo holds %d entries, want 0", n)
	}
}

// glyphProbeMeasurer counts capital probes measured in an icon face.
type glyphProbeMeasurer struct {
	stubTextMeasurer
	glyphProbes int
}

func (m *glyphProbeMeasurer) TextInkBounds(text string, style TextStyle) (
	InkBounds, bool,
) {
	if text == opticalProbe && style.glyphRole {
		m.glyphProbes++
	}
	return InkBounds{Y: 2, Width: 8, Height: 12}, true
}

// An icon before the first line (a task box, a blocked image's picture)
// is not that line: an icon face has no capitals, and probing it loads a
// fallback font (#872).
func TestMarkdownCopyButtonSkipsIconGlyphs(t *testing.T) {
	for _, source := range []string{
		"- [x] done", "- [ ] todo", "![tracking pixel](http://example.com/p.png)",
	} {
		w := NewTestWindow(t, WindowCfg{Width: 400, Height: 400, State: new(int)})
		m := &glyphProbeMeasurer{stubTextMeasurer: stubTextMeasurer{charWidth: 8, fontHeight: 20}}
		w.SetTextMeasurer(m)
		w.TestRender(func(vw *Window) View {
			return vw.Markdown(MarkdownCfg{ID: "md", Source: source})
		})
		if m.glyphProbes != 0 {
			t.Errorf("%q: capitals probed %d times in an icon face", source, m.glyphProbes)
		}
		btn := mdClipLayout(t, w, "md:copy-doc:copy")
		text, style, ok := mdFirstText(btn.Parent, 0)
		if !ok || style.glyphRole {
			t.Errorf("%q: levelled with an icon (%v)", source, text)
		}
	}
}
