package gui

import "testing"

func TestTextSelectAllAndCopy(t *testing.T) {
	w := newTestWindow()
	v := Text(TextCfg{Text: "hello world", Focusable: true, ID: "f42"})
	layout := generateViewLayout(v, w)
	w.SetFocus("f42")

	// Ctrl+A selects all.
	e := &Event{KeyCode: KeyA, Modifiers: ModCtrl}
	layout.Shape.events.OnKeyDown(EventCtx{&layout, e, w})

	is := getInputState(w, "f42")
	if is.selectBeg != 0 || is.selectEnd != 11 {
		t.Fatalf("select-all: got %d-%d, want 0-11",
			is.selectBeg, is.selectEnd)
	}
	if !e.IsHandled {
		t.Fatal("event not marked handled")
	}

	// Ctrl+C copies selected text.
	var clipboard string
	w.SetClipboardFn(func(s string) { clipboard = s })
	e = &Event{KeyCode: KeyC, Modifiers: ModCtrl}
	layout.Shape.events.OnKeyDown(EventCtx{&layout, e, w})

	if clipboard != "hello world" {
		t.Fatalf("copy: got %q, want %q",
			clipboard, "hello world")
	}
}

func TestTextDoubleClickWordSelect(t *testing.T) {
	w := newTestWindow()
	v := Text(TextCfg{Text: "hello world", Focusable: true, ID: "f42"})
	layout := generateViewLayout(v, w)

	// charWidth = defaultTextStyle.Size * 0.6 in the test fallback.
	charWidth := textSelCharW
	clickX := layout.Shape.X + charWidth*6 + charWidth*0.5
	clickY := layout.Shape.Y + 1

	// First click: cursor at rune 6.
	e1 := &Event{MouseX: clickX, MouseY: clickY, ClickCount: 1, PressSeq: 1}
	layout.Shape.events.OnClick(EventCtx{&layout, e1, w})

	is := getInputState(w, "f42")
	if is.CursorPos != 6 {
		t.Fatalf("single click: cursor %d, want 6",
			is.CursorPos)
	}

	// Second click of the run: selects "world".
	e2 := &Event{MouseX: clickX, MouseY: clickY, ClickCount: 2, PressSeq: 2}
	layout.Shape.events.OnClick(EventCtx{&layout, e2, w})

	is = getInputState(w, "f42")
	beg, end := u32Sort(is.selectBeg, is.selectEnd)
	if beg != 6 || end != 11 {
		t.Fatalf("double click: got %d-%d, want 6-11",
			beg, end)
	}
}

func TestTextShiftArrowSelection(t *testing.T) {
	w := newTestWindow()
	v := Text(TextCfg{Text: "abcdef", Focusable: true, ID: "f42"})
	layout := generateViewLayout(v, w)
	w.SetFocus("f42")

	// Place cursor at position 2.
	setInputState(w, "f42", inputState{CursorPos: 2})

	// Shift+Right x3 → select positions 2-5.
	for range 3 {
		e := &Event{
			KeyCode:   KeyRight,
			Modifiers: ModShift,
		}
		layout.Shape.events.OnKeyDown(EventCtx{&layout, e, w})
	}

	is := getInputState(w, "f42")
	beg, end := u32Sort(is.selectBeg, is.selectEnd)
	if beg != 2 || end != 5 {
		t.Fatalf("shift-right: got %d-%d, want 2-5",
			beg, end)
	}
}

func TestTextNoHandlersWithoutFocus(t *testing.T) {
	w := newTestWindow()
	v := Text(TextCfg{Text: "no focus"})
	layout := generateViewLayout(v, w)

	if layout.Shape.events != nil {
		t.Fatal("events should be nil when IDFocus == 0")
	}
}

func TestTextAmendLayout(t *testing.T) {
	w := newTestWindow()
	v := Text(TextCfg{Text: "test text", Focusable: true, ID: "f42"})
	layout := generateViewLayout(v, w)

	// Set selection in input state.
	setInputState(w, "f42", inputState{
		CursorPos: 9,
		selectBeg: 5,
		selectEnd: 9,
	})

	// AmendLayout should copy to shape.TC.
	layout.Shape.events.AmendLayout(EventCtx{&layout, nil, w})

	if layout.Shape.TC.textSelBeg != 5 ||
		layout.Shape.TC.textSelEnd != 9 {
		t.Fatalf("amend: got %d-%d, want 5-9",
			layout.Shape.TC.textSelBeg,
			layout.Shape.TC.textSelEnd)
	}
}

func TestTextEscapeClearsSelection(t *testing.T) {
	w := newTestWindow()
	v := Text(TextCfg{Text: "hello", Focusable: true, ID: "f42"})
	layout := generateViewLayout(v, w)
	w.SetFocus("f42")

	setInputState(w, "f42", inputState{
		CursorPos: 5,
		selectBeg: 0,
		selectEnd: 5,
	})

	e := &Event{KeyCode: KeyEscape}
	layout.Shape.events.OnKeyDown(EventCtx{&layout, e, w})

	is := getInputState(w, "f42")
	if is.selectBeg != 0 || is.selectEnd != 0 {
		t.Fatalf("escape: selection %d-%d, want 0-0",
			is.selectBeg, is.selectEnd)
	}
}

// --- Issue #281: capture-loss cancel zeroes the partial drag selection ---

// textSelCharW is the fallback char width the text click/drag paths use
// with no glyph backend: style.Size * 0.6. Derived from the installed
// default so a change to the body size (visual-refresh §2.1) moves the
// click calibration with it instead of stranding it at the old rung.
var textSelCharW = defaultTextStyle.Size * 0.6

// newTextSelWindow renders a focusable text widget and returns the
// window plus its layout.
func newTextSelWindow(t *testing.T, cfg TextCfg) (*Window, *Layout) {
	t.Helper()
	w := NewTestWindow(t, WindowCfg{})
	t.Cleanup(w.WindowCleanup)
	w.TestRender(func(win *Window) View { return Text(cfg) })
	ly, ok := w.layout.FindByID(cfg.ID)
	// An unnamed text (the no-ID hover case) is the root view: FindByID
	// has no leaf to match, so the root layout is the text itself.
	if !ok && cfg.ID == "" {
		return w, &w.layout
	}
	if !ok {
		t.Fatalf("no text with effective ID %s", cfg.ID)
	}
	return w, ly
}

// textRunePoint returns the window-absolute center of localRune — valid
// for the click path (shape-relative after callRelative) and the
// MouseLock drag path (window-absolute; the drag subtracts shape.X).
func textRunePoint(shp *Shape, localRune int) (float32, float32) {
	return shp.X + float32(localRune)*textSelCharW + textSelCharW/2,
		shp.Y + 1
}

// TestTextDragCancelZeroesSelection pins issue #281: capture loss
// mid-drag (MouseCancel — no release will ever arrive) must zero the
// partial selection, not leave a stuck highlight.
func TestTextDragCancelZeroesSelection(t *testing.T) {
	w, ly := newTextSelWindow(t, TextCfg{
		Text: "hello world", Focusable: true, ID: "f281",
	})

	x0, y0 := textRunePoint(ly.Shape, 2)
	x1, y1 := textRunePoint(ly.Shape, 8)
	w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft,
		MouseX: x0, MouseY: y0})
	w.settle()
	if !w.mouseIsLocked() {
		t.Fatal("press on the text did not lock the mouse")
	}
	w.EventFn(&Event{Type: EventMouseMove, MouseButton: MouseInvalid,
		MouseX: x1, MouseY: y1})
	w.settle()
	is := getInputState(w, "f281")
	if is.selectBeg != 2 || is.selectEnd != 8 {
		t.Fatalf("drag selected [%d,%d), want [2,8)",
			is.selectBeg, is.selectEnd)
	}

	w.MouseCancel()
	w.settle()
	if w.mouseIsLocked() {
		t.Error("mouse still locked after MouseCancel")
	}
	is = getInputState(w, "f281")
	if is.selectBeg != 0 || is.selectEnd != 0 {
		t.Errorf("selection after cancel = [%d,%d), want [0,0)",
			is.selectBeg, is.selectEnd)
	}
}

// TestTextDragCancelScopedToOwnState asserts the Text Cancel hook
// zeroes only the dragged widget's nsInput entry: another widget's
// state written after the drag started survives the cancel.
func TestTextDragCancelScopedToOwnState(t *testing.T) {
	w, ly := newTextSelWindow(t, TextCfg{
		Text: "hello world", Focusable: true, ID: "f281",
	})

	x0, y0 := textRunePoint(ly.Shape, 2)
	x1, y1 := textRunePoint(ly.Shape, 8)
	w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft,
		MouseX: x0, MouseY: y0})
	w.settle()
	w.EventFn(&Event{Type: EventMouseMove, MouseButton: MouseInvalid,
		MouseX: x1, MouseY: y1})
	w.settle()

	setInputState(w, "other", inputState{CursorPos: 3, selectBeg: 1, selectEnd: 3})
	w.MouseCancel()
	w.settle()
	if is := getInputState(w, "f281"); is.selectBeg != 0 || is.selectEnd != 0 {
		t.Errorf("dragged text selection = [%d,%d), want [0,0)",
			is.selectBeg, is.selectEnd)
	}
	if is := getInputState(w, "other"); is.selectBeg != 1 || is.selectEnd != 3 {
		t.Errorf("unrelated widget selection = [%d,%d), want [1,3)",
			is.selectBeg, is.selectEnd)
	}
}

// TestTextReleaseOutsideCommitsSelection pins the asymmetry: a normal
// MouseUp — even at a point far outside the widget — COMMITS the drag
// selection. The lock delivers the release anywhere; only capture loss
// goes through the Cancel hook.
func TestTextReleaseOutsideCommitsSelection(t *testing.T) {
	w, ly := newTextSelWindow(t, TextCfg{
		Text: "hello world", Focusable: true, ID: "f281",
	})

	x0, y0 := textRunePoint(ly.Shape, 2)
	x1, y1 := textRunePoint(ly.Shape, 8)
	w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft,
		MouseX: x0, MouseY: y0})
	w.settle()
	w.EventFn(&Event{Type: EventMouseMove, MouseButton: MouseInvalid,
		MouseX: x1, MouseY: y1})
	w.settle()
	if is := getInputState(w, "f281"); is.selectBeg != 2 || is.selectEnd != 8 {
		t.Fatalf("drag selected [%d,%d), want [2,8)",
			is.selectBeg, is.selectEnd)
	}

	w.EventFn(&Event{Type: EventMouseUp, MouseButton: MouseLeft,
		MouseX: 700, MouseY: 700})
	w.settle()
	if w.mouseIsLocked() {
		t.Error("mouse still locked after release")
	}
	is := getInputState(w, "f281")
	if is.selectBeg != 2 || is.selectEnd != 8 {
		t.Errorf("selection after outside release = [%d,%d), want [2,8)",
			is.selectBeg, is.selectEnd)
	}
}

// TestTextDragCancelCollapsedSelectionHarmless asserts the guard: a
// cancel when no selection is in progress (the press only collapsed to
// a caret) leaves the state clean — no corruption, no stuck lock.
func TestTextDragCancelCollapsedSelectionHarmless(t *testing.T) {
	w, ly := newTextSelWindow(t, TextCfg{
		Text: "hello world", Focusable: true, ID: "f281",
	})

	x, y := textRunePoint(ly.Shape, 2)
	w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft,
		MouseX: x, MouseY: y})
	w.settle()
	if !w.mouseIsLocked() {
		t.Fatal("press on the text did not lock the mouse")
	}
	if is := getInputState(w, "f281"); is.selectBeg != 2 || is.selectEnd != 2 {
		t.Fatalf("press left selection [%d,%d), want caret at 2",
			is.selectBeg, is.selectEnd)
	}

	w.MouseCancel()
	w.settle()
	if w.mouseIsLocked() {
		t.Error("mouse still locked after MouseCancel")
	}
	is := getInputState(w, "f281")
	if is.selectBeg != 0 || is.selectEnd != 0 {
		t.Errorf("selection after cancel = [%d,%d), want [0,0)",
			is.selectBeg, is.selectEnd)
	}
	if is.CursorPos != 2 {
		t.Errorf("cursor = %d, want 2", is.CursorPos)
	}
}

// --- Issue #1581: non-left presses are not selection gestures ---

// TestTextNonLeftPressDoesNotDisturbSelection pins the guard: a right or
// middle press on a selectable Text collapses no selection and arms no
// drag. RTF and markdown decline the non-left presses the same way
// (view_rtf_select.go, markdown_select.go), Input made the same call
// (view_input_click.go), and no platform selects on either button.
// A middle press still focuses the text and consumes the press doing it
// (pressFocuses, the same as for any control), so the table asserts
// neither: focus and consumption belong to the dispatch layer, not this
// handler. Right is pinned by the test below.
func TestTextNonLeftPressDoesNotDisturbSelection(t *testing.T) {
	for _, tc := range []struct {
		name string
		btn  MouseButton
	}{
		{"right", MouseRight},
		{"middle", MouseMiddle},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, ly := newTextSelWindow(t, TextCfg{
				Text: "hello world", Focusable: true, ID: "f281",
			})

			// Nothing focused yet.
			x, y := textRunePoint(ly.Shape, 4)
			e := Event{Type: EventMouseDown, MouseButton: tc.btn,
				MouseX: x, MouseY: y}
			w.EventFn(&e)
			w.settle()
			if w.mouseIsLocked() {
				t.Errorf("%s press armed the selection drag", tc.name)
			}

			// A standing selection survives the press inside it.
			x0, y0 := textRunePoint(ly.Shape, 2)
			x1, y1 := textRunePoint(ly.Shape, 8)
			w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft,
				MouseX: x0, MouseY: y0})
			w.settle()
			w.EventFn(&Event{Type: EventMouseMove, MouseButton: MouseInvalid,
				MouseX: x1, MouseY: y1})
			w.settle()
			w.EventFn(&Event{Type: EventMouseUp, MouseButton: MouseLeft,
				MouseX: x1, MouseY: y1})
			w.settle()
			if is := getInputState(w, "f281"); is.selectBeg != 2 || is.selectEnd != 8 {
				t.Fatalf("drag selected [%d,%d), want [2,8)",
					is.selectBeg, is.selectEnd)
			}

			e = Event{Type: EventMouseDown, MouseButton: tc.btn,
				MouseX: x, MouseY: y}
			w.EventFn(&e)
			w.settle()
			if w.mouseIsLocked() {
				t.Errorf("%s press armed the selection drag", tc.name)
			}
			if is := getInputState(w, "f281"); is.selectBeg != 2 || is.selectEnd != 8 {
				t.Errorf("%s press collapsed the selection to [%d,%d), want [2,8)",
					tc.name, is.selectBeg, is.selectEnd)
			}
		})
	}
}

// TestTextRightPressTakesNoFocus pins the right-only half: a right press
// skips the generic click-to-focus path too (pressFocuses), so it does
// nothing at all to a selectable text — no focus, no consumption, and the
// event stays free for a context menu. A middle press focuses the text
// the way it focuses any control; that belongs to the dispatch layer.
func TestTextRightPressTakesNoFocus(t *testing.T) {
	w, ly := newTextSelWindow(t, TextCfg{
		Text: "hello world", Focusable: true, ID: "f281",
	})
	x, y := textRunePoint(ly.Shape, 4)
	e := Event{Type: EventMouseDown, MouseButton: MouseRight,
		MouseX: x, MouseY: y}
	w.EventFn(&e)
	w.settle()
	if w.IsFocus("f281") {
		t.Error("right press took focus")
	}
	if e.IsHandled {
		t.Error("right press was consumed")
	}
}

// --- Issue #1581: the I-beam over selectable text ---

// TestTextHoverSetsIBeamCursor asserts the affordance: a selectable
// Text shows the text cursor while the pointer is over it, keeps it for
// a move within the shape (an idle move — no rebuild), and the arrow
// comes back once the pointer leaves.
func TestTextHoverSetsIBeamCursor(t *testing.T) {
	w, ly := newTextSelWindow(t, TextCfg{
		Text: "hello world", Focusable: true, ID: "f281",
	})

	x, y := textRunePoint(ly.Shape, 4)
	w.EventFn(&Event{Type: EventMouseMove, MouseX: x, MouseY: y})
	w.settle()
	if w.viewState.mouseCursor != CursorIBeam {
		t.Fatalf("cursor over selectable text = %v, want CursorIBeam",
			w.viewState.mouseCursor)
	}

	// A move inside the shape is idle (hoverStatic) and must keep the
	// I-beam: the skip path writes the pointer position and nothing else.
	// The counter pins the "asks for no rebuild" half: without
	// hoverStatic the move runs a full frame for the same cursor.
	skipped := w.idleMovesSkipped
	w.EventFn(&Event{Type: EventMouseMove,
		MouseX: x + textSelCharW, MouseY: y})
	w.settle()
	if w.viewState.mouseCursor != CursorIBeam {
		t.Fatalf("cursor inside = %v, want CursorIBeam",
			w.viewState.mouseCursor)
	}
	if got := w.idleMovesSkipped - skipped; got != 1 {
		t.Fatalf("idleMovesSkipped grew by %d, want 1", got)
	}

	// Leaving the text restores the arrow.
	w.EventFn(&Event{Type: EventMouseMove,
		MouseX: x, MouseY: ly.Shape.Y - 20})
	w.settle()
	if w.viewState.mouseCursor != CursorArrow {
		t.Fatalf("cursor after leaving = %v, want CursorArrow",
			w.viewState.mouseCursor)
	}
}

// TestTextHoverNoIBeamWhenNotSelectable asserts the affordance follows
// selection: plain and disabled text never show the text cursor.
func TestTextHoverNoIBeamWhenNotSelectable(t *testing.T) {
	cases := []struct {
		name string
		cfg  TextCfg
	}{
		{"plain", TextCfg{Text: "hello world", ID: "f281"}},
		{"disabled", TextCfg{
			Text: "hello world", ID: "f281",
			Focusable: true, Disabled: true,
		}},
		// Focusable with no ID: the click and key handlers are silent
		// no-ops on it (canTakeFocus refuses the empty ID), so the
		// I-beam must not promise selection either.
		{"no id", TextCfg{Text: "hello world", Focusable: true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w, ly := newTextSelWindow(t, tc.cfg)
			x, y := textRunePoint(ly.Shape, 4)
			w.EventFn(&Event{Type: EventMouseMove,
				MouseX: x, MouseY: y})
			w.settle()
			if w.viewState.mouseCursor == CursorIBeam {
				t.Fatalf("cursor over %s text = CursorIBeam, want none",
					tc.name)
			}
		})
	}
}

// TestTextUnnamedKeepsParentHover pins the fix for the review finding on
// #1587: an unnamed focusable Text attaches no handlers, so the hover walk
// falls through to the parent — a parent Hover cursor must keep applying
// over the text's area. With the set attached, the text's OnHover claimed
// the walk and no-op'd, leaving the parent's cursor unpainted.
func TestTextUnnamedKeepsParentHover(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	t.Cleanup(w.WindowCleanup)
	w.TestRender(func(win *Window) View {
		return Row(ContainerCfg{
			ID:      "panel",
			Padding: NoPadding,
			Hover:   HoverStyle{Cursor: CursorPointingHand},
			Content: []View{
				// Deliberate: the test's subject is the degenerate
				// Focusable-with-no-ID config, so the requiredid
				// finding is waived here.
				Text(TextCfg{Text: "unnamed", Focusable: true}), //requiredid:ignore
			},
		})
	})
	ly, ok := w.layout.FindByID("panel")
	if !ok {
		t.Fatal("no panel with effective ID panel")
	}
	if len(ly.Children) != 1 {
		t.Fatalf("panel has %d children, want the one text", len(ly.Children))
	}
	txt := &ly.Children[0]
	x := txt.Shape.X + txt.Shape.Width/2
	y := txt.Shape.Y + 2

	w.EventFn(&Event{Type: EventMouseMove, MouseX: x, MouseY: y})
	w.settle()
	if w.viewState.mouseCursor != CursorPointingHand {
		t.Fatalf("cursor over unnamed text = %v, want the parent's pointing hand",
			w.viewState.mouseCursor)
	}
}

// TestTextKeyVerticalSnapsToGrapheme is the regression test for
// vertical motion in a selectable multiline Text parking the caret
// inside a grapheme cluster. Without a shaped layout (glOK false) the
// fallback carries a rune column to the next line, and a column that
// lands between a base rune and its combining mark must snap to a
// cluster boundary — the same guarantee inputKeyVertical gives an Input.
func TestTextKeyVerticalSnapsToGrapheme(t *testing.T) {
	// Line 0 "ab"; line 1 "e" + U+0301 (one cluster, three bytes) + "cd".
	// Moving down from column 1 targets byte 4, before the combining
	// mark — inside the cluster.
	text := "ab\ne\u0301cd"
	imap := NewBoundedMap[string, inputState](8)
	is := inputState{CursorPos: 1}
	imap.Set("t", is)

	raw := moveCursorDown(text, 1)
	if nearestGraphemeBoundary(text, raw) == raw {
		t.Fatalf("test text no longer exercises the snap: "+
			"moveCursorDown gave %d, already a stop", raw)
	}

	if !textKeyVertical(imap, "t", is, text, 1, false, -1, false,
		TextModeMultiline, nil, false) {
		t.Fatal("multiline vertical motion must report handled")
	}
	got, _ := imap.Get("t")
	if nearestGraphemeBoundary(text, got.CursorPos) != got.CursorPos {
		t.Errorf("cursor = %d, not a grapheme boundary", got.CursorPos)
	}
}

// A cut text copies what it holds, not what it shows: the offsets of the
// selection are those of the cut text, and the ellipsis stands for the
// hidden tail (#1737 review).
func TestTextEllipsisCopyGivesFullText(t *testing.T) {
	const full = "hello wonderful\nworld"
	w := newTestWindow()
	w.textMeasurer = &stubTextMeasurer{charWidth: 8, fontHeight: 16}
	w.viewGenerator = func(*Window) View {
		return Column(ContainerCfg{
			Sizing: FixedFit, Width: 80,
			Padding: NoPadding, SizeBorder: NoBorder,
			Content: []View{Text(TextCfg{
				ID: "cut", Text: full, Focusable: true, Ellipsis: true,
			})},
		})
	}
	w.markLayoutRefresh(refreshTest)
	w.FrameFn()
	ly, ok := w.layout.FindByID("cut")
	if !ok {
		t.Fatal("text not found")
	}
	// 8 px a byte and a 3-byte ellipsis: 7 bytes of the text stay.
	const head = 7
	shown := ly.Shape.TC.Text
	if shown != full[:head]+ellipsis {
		t.Fatalf("cut text = %q", shown)
	}
	w.SetFocus("cut")
	var clipboard string
	w.SetClipboardFn(func(s string) { clipboard = s })

	for _, tc := range []struct {
		name     string
		beg, end int
		want     string
	}{
		{"select all", 0, len(shown), full},
		{"inside the head", 1, 4, full[1:4]},
		{"ellipsis alone", head, len(shown), full[head:]},
		{"head and ellipsis, reversed", len(shown), 2, full[2:]},
		{"nothing", len(shown), len(shown), ""},
		// Offsets past the shown text are left from a wider box. Nothing
		// is highlighted, so nothing is copied.
		{"stale, past the shown text", 10, 12, ""},
		{"stale, starts in the head", 2, 15, ""},
	} {
		clipboard = ""
		setInputState(w, "cut", inputState{
			selectBeg: uint32(tc.beg), selectEnd: uint32(tc.end),
		})
		e := &Event{KeyCode: KeyC, Modifiers: ModCtrl}
		ly.Shape.events.OnKeyDown(EventCtx{ly, e, w})
		if clipboard != tc.want {
			t.Errorf("%s: copied %q, want %q", tc.name, clipboard, tc.want)
		}
		if !e.IsHandled {
			t.Errorf("%s: key not consumed", tc.name)
		}
	}
}
