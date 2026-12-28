package gui

import (
	"math"
	"testing"
	"time"
)

// clickCountWindow is a window on the manual clock.
func clickCountWindow(t *testing.T) *Window {
	t.Helper()
	w := NewTestWindow(t, WindowCfg{})
	w.TestStep(0)
	return w
}

// sendPress presses and releases btn at x, y and returns the count of the
// press and of the release.
func sendPress(w *Window, btn MouseButton, x, y float32) (down, up int) {
	d := &Event{Type: EventMouseDown, MouseButton: btn, MouseX: x, MouseY: y}
	w.EventFn(d)
	u := &Event{Type: EventMouseUp, MouseButton: btn, MouseX: x, MouseY: y}
	w.EventFn(u)
	return d.ClickCount, u.ClickCount
}

func TestClickCountRun(t *testing.T) {
	nan := float32(math.NaN())
	tests := []struct {
		name string
		gap  time.Duration
		btn  MouseButton
		x, y float32
		want int
	}{
		{"same point", 100 * time.Millisecond, MouseLeft, 10, 10, 2},
		{"at the time limit", clickRunInterval, MouseLeft, 10, 10, 2},
		{"at the distance limit", 0, MouseLeft, 14, 10, 2},
		{"too slow", clickRunInterval + 1, MouseLeft, 10, 10, 1},
		{"too far", 0, MouseLeft, 13, 13, 1},
		{"other button", 0, MouseRight, 10, 10, 1},
		{"NaN position", 0, MouseLeft, nan, 10, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := clickCountWindow(t)
			if down, up := sendPress(w, MouseLeft, 10, 10); down != 1 || up != 0 {
				t.Fatalf("first press: %d/%d, want 1/0", down, up)
			}
			w.TestStep(tc.gap)
			if down, _ := sendPress(w, tc.btn, tc.x, tc.y); down != tc.want {
				t.Fatalf("second press: %d, want %d", down, tc.want)
			}
		})
	}
}

func TestClickCountKeepsCounting(t *testing.T) {
	w := clickCountWindow(t)
	for want := 1; want <= 4; want++ {
		if got, _ := sendPress(w, MouseLeft, 10, 10); got != want {
			t.Fatalf("press %d: count %d", want, got)
		}
		w.TestStep(400 * time.Millisecond)
	}
}

func TestClickCountBackendWins(t *testing.T) {
	w := clickCountWindow(t)
	// The system allows a slower double-click than the gui rule does.
	sendPress(w, MouseLeft, 10, 10)
	w.TestStep(time.Second)
	e := &Event{Type: EventMouseDown, MouseButton: MouseLeft,
		MouseX: 10, MouseY: 10, ClickCount: 2}
	w.EventFn(e)
	if e.ClickCount != 2 {
		t.Fatalf("backend count: %d, want 2", e.ClickCount)
	}
	// The run goes on from the backend's number.
	w.EventFn(&Event{Type: EventMouseUp, MouseButton: MouseLeft})
	if got, _ := sendPress(w, MouseLeft, 10, 10); got != 3 {
		t.Fatalf("after backend count: %d, want 3", got)
	}
}

// Every press that reaches dispatch gets the next number, so two numbers in a
// row mean that nothing came between.
func TestPressSeq(t *testing.T) {
	w := clickCountWindow(t)
	press := func(e *Event) uint64 {
		w.EventFn(e)
		seq := e.PressSeq
		up := &Event{Type: EventMouseUp, MouseButton: e.MouseButton}
		w.EventFn(up)
		if up.PressSeq != 0 {
			t.Fatalf("release: PressSeq %d, want 0", up.PressSeq)
		}
		return seq
	}
	first := &Event{Type: EventMouseDown, MouseButton: MouseLeft}
	if got := press(first); got != 1 {
		t.Fatalf("first press: %d, want 1", got)
	}
	// Another button, far away, much later: still the next number.
	w.TestStep(time.Minute)
	if got := press(&Event{Type: EventMouseDown, MouseButton: MouseRight,
		MouseX: 90, MouseY: 90}); got != 2 {
		t.Fatalf("second press: %d, want 2", got)
	}
	// A reused Event is numbered again.
	if got := press(first); got != 3 {
		t.Fatalf("reused event: %d, want 3", got)
	}
}

// A press the mouse lock drops reaches no widget, so it leaves the run alone.
func TestClickCountDroppedPress(t *testing.T) {
	w := clickCountWindow(t)
	w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft,
		MouseX: 10, MouseY: 10})
	w.MouseLock(MouseLockCfg{MouseUp: func(ctx EventCtx) {
		ctx.Window.MouseUnlock()
	}})
	if got, _ := sendPress(w, MouseRight, 200, 200); got != 0 {
		t.Fatalf("dropped press: count %d, want 0", got)
	}
	w.EventFn(&Event{Type: EventMouseUp, MouseButton: MouseLeft,
		MouseX: 10, MouseY: 10})
	if got, _ := sendPress(w, MouseLeft, 10, 10); got != 2 {
		t.Fatalf("after dropped press: count %d, want 2", got)
	}
}

func TestClickCountTouchDoubleTap(t *testing.T) {
	w := clickCountWindow(t)
	root := &w.layout
	tap := func(x float32) int {
		synthMouse(EventMouseDown, x, 10, MouseLeft, root, w)
		n := w.scratch.gestureEvent.ClickCount
		synthMouse(EventMouseUp, x, 10, MouseLeft, root, w)
		return n
	}
	tap(10)
	w.TestStep(100 * time.Millisecond)
	// 20 px apart: too far for a mouse, close enough for a finger.
	if got := tap(30); got != 2 {
		t.Fatalf("second tap: count %d, want 2", got)
	}
}

func TestClickCountActivationIsZero(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 200, Height: 100})
	counts := []int{}
	l := Layout{Shape: &Shape{events: &eventHandlers{OnClick: func(ctx EventCtx) {
		counts = append(counts, ctx.Event.ClickCount)
	}}}}
	// Assistive technology: the press it synthesizes has no pointer.
	w.layout = l
	w.layout.Shape.A11YRole = AccessRoleButton
	var live []liveNode
	a11yCollect(&w.layout, -1, &w.a11y.nodes, "", &live)
	a11yActionCallback(w, A11yActionPress, 0)

	// Keyboard.
	w = NewTestWindow(t, WindowCfg{Width: 200, Height: 100})
	w.TestRender(func(*Window) View {
		return Button(ButtonCfg{ID: "b", OnClick: l.Shape.events.OnClick})
	})
	if err := w.TestKey("b", KeySpace, 0); err != nil {
		t.Fatal(err)
	}
	if len(counts) != 2 || counts[0] != 0 || counts[1] != 0 {
		t.Fatalf("activation: counts %v, want [0 0]", counts)
	}
}

// A DragScroll container replays a tap from its release. The replay keeps the
// count of the press, and does not count it a second time.
func TestClickCountDragPanReplay(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 200, Height: 100})
	w.TestStep(0)
	counts := []int{}
	seqs := []uint64{}
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			ID: "pan", Scrollable: true, DragScroll: true,
			Sizing: FillFill, SizeBorder: NoBorder, Padding: NoPadding,
			Content: []View{Column(ContainerCfg{
				ID: "child", Width: 100, Height: 400, Sizing: FixedFixed,
				OnClick: func(ctx EventCtx) {
					counts = append(counts, ctx.Event.ClickCount)
					seqs = append(seqs, ctx.Event.PressSeq)
					ctx.Consume()
				},
			})},
		})
	})
	sendPress(w, MouseLeft, 10, 10)
	sendPress(w, MouseLeft, 10, 10)
	if len(counts) != 2 || counts[0] != 1 || counts[1] != 2 {
		t.Fatalf("replayed counts %v, want [1 2]", counts)
	}
	if seqs[0] != 1 || seqs[1] != 2 {
		t.Fatalf("replayed numbers %v, want [1 2]", seqs)
	}
}

func TestClickCountNoAlloc(t *testing.T) {
	w := clickCountWindow(t)
	e := Event{Type: EventMouseDown, MouseButton: MouseLeft}
	if n := testing.AllocsPerRun(100, func() {
		e.ClickCount = 0
		w.stampClickCount(&e)
	}); n != 0 {
		t.Fatalf("stampClickCount allocates %v", n)
	}
}
