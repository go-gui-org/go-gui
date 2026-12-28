package gui

import (
	"testing"
	"time"
)

// Two quick clicks on two different words are two single clicks (#1708). The
// widgets used to time presses without looking at where they were, so the
// second click selected a word.

// leftClick presses and releases the left button at x, y.
func leftClick(w *Window, x, y float32) {
	w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft, MouseX: x, MouseY: y})
	w.settle()
	w.EventFn(&Event{Type: EventMouseUp, MouseButton: MouseLeft, MouseX: x, MouseY: y})
	w.settle()
}

// expectCaret asserts a caret at pos with nothing selected. The position pins
// that the second click landed: a state no click reached has no selection too.
func expectCaret(t *testing.T, is inputState, pos int) {
	t.Helper()
	if is.CursorPos != pos || is.selectBeg != uint32(pos) || is.selectEnd != uint32(pos) {
		t.Fatalf("cursor %d, selection [%d,%d), want a cursor at %d",
			is.CursorPos, is.selectBeg, is.selectEnd, pos)
	}
}

func TestInputClicksOnTwoWordsSelectNothing(t *testing.T) {
	w, ly := newInputSelWindow(t, InputCfg{ID: "fdc", Text: "hello world"})
	w.SetFocus("fdc")
	txt := inputTextShape(t, ly)
	x0, y0 := inputRunePoint(txt, 2)
	x1, y1 := inputRunePoint(txt, 8)
	leftClick(w, x0, y0)
	leftClick(w, x1, y1)
	expectCaret(t, getInputState(w, "fdc"), 8)
}

func TestTextClicksOnTwoWordsSelectNothing(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 300, Height: 100})
	w.TestRender(func(*Window) View {
		return Text(TextCfg{Text: "hello world", Focusable: true, ID: "txt"})
	})
	ly, ok := w.layout.FindByID("txt")
	if !ok {
		t.Fatal("no text shape")
	}
	x, y := ly.Shape.X+textSelCharW*1.5, ly.Shape.Y+1
	leftClick(w, x, y)
	leftClick(w, x+textSelCharW*7, y)
	// x is 1.5 + 7 character widths along.
	expectCaret(t, getInputState(w, "txt"), 8)
}

func TestRtfClicksOnTwoWordsSelectNothing(t *testing.T) {
	h := newRtfSelectHarness(t, rtfHelloWorld())
	for _, r := range []int{1, 9} {
		x, y := rtfRunePoint(h.shape(t), r)
		h.press(x, y)
		h.release(x, y)
	}
	expectRtfSel(t, h, 9, 9)
}

func TestMarkdownClicksOnTwoWordsSelectNothing(t *testing.T) {
	h := newMdSelectHarness(t)
	p := h.blockByText(t, "First paragraph text")
	for _, r := range []int{1, 9} {
		x, y := runePoint(p, r)
		h.press(x, y)
		h.release(x, y)
	}
	want := p.StartRune + 9
	if st := h.selState(); st.SelBeg != want || st.SelEnd != want {
		t.Fatalf("selected [%d,%d), want a cursor at %d", st.SelBeg, st.SelEnd, want)
	}
}

// A file browser row is opened by a double-click as the window counts it, so
// two clicks a second apart only move the cursor.
func TestFileBrowserSlowClicksDoNotOpen(t *testing.T) {
	w := fileBrowserTestWindow(t)
	nativeOpenDialogImpl(w, NativeOpenDialogCfg{StartDir: fbRoot}, false)
	w.TestRender(nil)
	w.TestStep(0)
	for range 2 {
		if err := w.TestClick(fileBrowserRowID(1)); err != nil {
			t.Fatal(err)
		}
		w.TestStep(time.Second)
	}
	if d := w.fileBrowser.dir; d != fbRoot {
		t.Fatalf("dir = %q after two slow clicks", d)
	}
}
