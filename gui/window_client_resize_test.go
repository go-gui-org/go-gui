package gui

import "testing"

func TestClientResizeEdge(t *testing.T) {
	const w, h = 400, 300
	cases := []struct {
		name string
		x, y float32
		edge WindowEdge
		ok   bool
	}{
		{"left", 2, 150, EdgeLeft, true},
		{"right", 398, 150, EdgeRight, true},
		{"top", 200, 1, EdgeTop, true},
		{"bottom", 200, 299, EdgeBottom, true},
		{"top left", 3, 3, EdgeTopLeft, true},
		{"top right", 397, 2, EdgeTopRight, true},
		{"bottom left", 1, 298, EdgeBottomLeft, true},
		{"bottom right", 399, 299, EdgeBottomRight, true},
		{"last pixel of band", clientResizeBand - 0.5, 150, EdgeLeft, true},
		{"just inside", clientResizeBand, 150, 0, false},
		{"center", 200, 150, 0, false},
		{"outside the window", -1, 150, 0, false},
	}
	for _, c := range cases {
		edge, ok := clientResizeEdge(c.x, c.y, w, h)
		if ok != c.ok || (ok && edge != c.edge) {
			t.Errorf("%s: got (%d, %v), want (%d, %v)",
				c.name, edge, ok, c.edge, c.ok)
		}
	}
}

func TestClientResizeCursors(t *testing.T) {
	want := map[WindowEdge]MouseCursor{
		EdgeLeft: CursorResizeEW, EdgeRight: CursorResizeEW,
		EdgeTop: CursorResizeNS, EdgeBottom: CursorResizeNS,
		EdgeTopLeft: CursorResizeNWSE, EdgeBottomRight: CursorResizeNWSE,
		EdgeTopRight: CursorResizeNESW, EdgeBottomLeft: CursorResizeNESW,
	}
	for edge, c := range want {
		if got := clientResizeCursor(edge); got != c {
			t.Errorf("edge %d: cursor %d, want %d", edge, got, c)
		}
	}
}

// resizePlatform reports a titlebar strip through titlebarPlatform and
// records the edges StartWindowResize was asked for.
type resizePlatform struct {
	titlebarPlatform
	edges []WindowEdge
}

func (p *resizePlatform) StartWindowResize(e WindowEdge) {
	p.edges = append(p.edges, e)
}

func resizeWindow(area TitlebarArea) (*Window, *resizePlatform) {
	w := &Window{focused: true, Config: WindowCfg{Decorations: DecorationHiddenTitlebar}}
	w.windowWidth, w.windowHeight = 400, 300
	p := &resizePlatform{titlebarPlatform: titlebarPlatform{area: area}}
	w.SetNativePlatform(p)
	return w, p
}

func TestClientResizePressStartsResize(t *testing.T) {
	w, p := resizeWindow(TitlebarArea{Height: 32, ClientResize: true})
	e := &Event{Type: EventMouseDown, MouseButton: MouseLeft, MouseX: 2, MouseY: 150}
	w.EventFn(e)
	if len(p.edges) != 1 || p.edges[0] != EdgeLeft {
		t.Fatalf("edges = %v, want [EdgeLeft]", p.edges)
	}
	if !e.IsHandled {
		t.Error("press in the band was not consumed")
	}
}

func TestClientResizeHoverSetsCursor(t *testing.T) {
	w, _ := resizeWindow(TitlebarArea{Height: 32, ClientResize: true})
	w.EventFn(&Event{Type: EventMouseMove, MouseX: 399, MouseY: 150})
	if got := w.viewState.mouseCursor; got != CursorResizeEW {
		t.Errorf("cursor = %d, want CursorResizeEW", got)
	}
	// The consumed move still recorded the pointer, so the next frame
	// resolves hover against the band, not the widget it left.
	if w.viewState.mousePosX != 399 || w.viewState.pointerX != 399 {
		t.Error("the consumed move left the pointer bookkeeping stale")
	}
	// A stored cursor renders only when a frame runs, so the change
	// asks for one; a move along the same edge, whose cursor is already
	// set, must not.
	if !w.refreshPending() {
		t.Error("the cursor change requested no frame")
	}
	w.refresh.Store(0)
	w.EventFn(&Event{Type: EventMouseMove, MouseX: 398, MouseY: 150})
	if w.refreshPending() {
		t.Error("an unchanged cursor requested a frame anyway")
	}
}

// A locked drag owns the pointer for its whole gesture: a move into
// the band keeps feeding the drag, and a second button's press there
// is dropped by the lock (#1099), not turned into a resize.
func TestClientResizeYieldsToMouseLock(t *testing.T) {
	w, p := resizeWindow(TitlebarArea{Height: 32, ClientResize: true})
	moves := 0
	w.MouseLock(MouseLockCfg{MouseMove: func(EventCtx) { moves++ }})

	w.EventFn(&Event{Type: EventMouseMove, MouseX: 2, MouseY: 150})
	if moves != 1 {
		t.Errorf("locked move in the band: got %d, want 1", moves)
	}
	if got := w.viewState.mouseCursor; got != CursorArrow {
		t.Errorf("cursor = %d, want the arrow the move sets, not %d",
			got, CursorResizeEW)
	}

	// A left press, the only kind the hook takes: without the lock
	// guard it would start a resize mid-gesture.
	w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft,
		MouseX: 2, MouseY: 150})
	if len(p.edges) != 0 {
		t.Errorf("press during lock: edges = %v, want none", p.edges)
	}
}

// A shape reaching into the band must not win the cursor back: the
// arrange pass re-asserts the band's cursor after the shape's hover ran,
// so the cursor says what a press there does.
func TestClientResizeBandCursorSurvivesHover(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{
		Decorations: DecorationHiddenTitlebar, Width: 400, Height: 300,
	})
	w.windowWidth, w.windowHeight = 400, 300
	w.SetNativePlatform(&resizePlatform{
		titlebarPlatform: titlebarPlatform{
			area: TitlebarArea{Height: 32, ClientResize: true},
		},
	})
	w.TestRender(func(*Window) View {
		return Button(ButtonCfg{
			ID:      "big",
			Sizing:  FillFill,
			OnClick: func(EventCtx) {},
		})
	})

	// Into the top band, over the button: the hook consumes the move.
	w.EventFn(&Event{Type: EventMouseMove, MouseX: 200, MouseY: 3})
	if got := w.viewState.mouseCursor; got != CursorResizeNS {
		t.Fatalf("band move: cursor = %d, want CursorResizeNS", got)
	}
	// The frame that move requested. The button's hover runs in the
	// arrange pass; the band's cursor must still win.
	w.TestRender(nil)
	if got := w.viewState.mouseCursor; got != CursorResizeNS {
		t.Errorf("after arrange: cursor = %d, want the band's NS", got)
	}
	// A dispatched move out of the band hands the cursor back to hover.
	w.EventFn(&Event{Type: EventMouseMove, MouseX: 200, MouseY: 100})
	w.TestRender(nil)
	if got := w.viewState.mouseCursor; got != CursorPointingHand {
		t.Errorf("off band: cursor = %d, want the button's hand", got)
	}
}

func TestClientResizeIgnored(t *testing.T) {
	press := func(w *Window) {
		w.EventFn(&Event{Type: EventMouseDown,
			MouseButton: MouseLeft, MouseX: 2, MouseY: 150})
	}

	// The OS frame resizes: no client band.
	w, p := resizeWindow(TitlebarArea{Height: 32})
	press(w)
	if len(p.edges) != 0 {
		t.Errorf("ClientResize false: edges = %v", p.edges)
	}
	// Center of the window.
	w, p = resizeWindow(TitlebarArea{Height: 32, ClientResize: true})
	w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft,
		MouseX: 200, MouseY: 150})
	if len(p.edges) != 0 {
		t.Errorf("center press: edges = %v", p.edges)
	}
	// Right button.
	w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseRight,
		MouseX: 2, MouseY: 150})
	if len(p.edges) != 0 {
		t.Errorf("right button: edges = %v", p.edges)
	}
	// Maximized and fixed-size windows cannot be resized.
	w, p = resizeWindow(TitlebarArea{Height: 32, ClientResize: true})
	w.maximized.Store(true)
	press(w)
	w, p2 := resizeWindow(TitlebarArea{Height: 32, ClientResize: true})
	w.Config.FixedSize = true
	press(w)
	if len(p.edges)+len(p2.edges) != 0 {
		t.Errorf("maximized %v, fixed %v: want none", p.edges, p2.edges)
	}
}

// A header button that reaches into the band sets the hand cursor in its
// OnHover. The press there starts a resize, so the arrange pass puts the
// resize cursor back after the hover pass; outside the band the button
// keeps its hand.
func TestClientResizeCursorBeatsHoverCursor(t *testing.T) {
	t.Parallel()
	np := &controlsPlatform{area: TitlebarArea{Height: 32, ClientResize: true}}
	w := NewTestWindow(t, WindowCfg{
		Width: 400, Height: 300, Decorations: DecorationHiddenTitlebar,
	})
	w.SetNativePlatform(np)
	w.windowWidth, w.windowHeight = 400, 300
	view := func(*Window) View {
		return Button(ButtonCfg{
			ID: "wide", Sizing: FillFill, OnClick: func(EventCtx) {},
			Content: []View{Text(TextCfg{Text: "x"})},
		})
	}

	// In the top band, over the button.
	w.viewState.mousePosKnown = true
	w.viewState.mousePosX, w.viewState.mousePosY = 200, 2
	w.TestRender(view)
	if got := w.viewState.arrangedCursor; got != CursorResizeNS {
		t.Errorf("cursor in the band = %d, want CursorResizeNS", got)
	}

	// Past the band, over the same button.
	w.viewState.mousePosX, w.viewState.mousePosY = 200, 150
	w.TestRender(view)
	if got := w.viewState.arrangedCursor; got != CursorPointingHand {
		t.Errorf("cursor over the button = %d, want CursorPointingHand", got)
	}
}

// The resize cursor must not outlive the band. The arrange pass records
// it as the arranged cursor, so a move out of the band over content that
// reacts to nothing used to look idle and skip the rebuild that resets
// the cursor. This goes through the event path, where the skip lives.
func TestClientResizeCursorClearsLeavingBand(t *testing.T) {
	t.Parallel()
	np := &controlsPlatform{area: TitlebarArea{Height: 32, ClientResize: true}}
	w := NewTestWindow(t, WindowCfg{
		Width: 400, Height: 300, Decorations: DecorationHiddenTitlebar,
	})
	w.SetNativePlatform(np)
	w.windowWidth, w.windowHeight = 400, 300
	// A plain container: no hover, no events, nothing to react to.
	view := func(*Window) View {
		return Column(ContainerCfg{ID: "plain", Sizing: FillFill})
	}
	w.TestRender(view)

	w.EventFn(&Event{Type: EventMouseMove, MouseX: 200, MouseY: 2})
	w.TestRender(nil)
	if got := w.viewState.mouseCursor; got != CursorResizeNS {
		t.Fatalf("cursor in the band = %d, want CursorResizeNS", got)
	}

	w.refresh.Store(0)
	w.EventFn(&Event{Type: EventMouseMove, MouseX: 200, MouseY: 150})
	if !w.refreshPending() {
		t.Fatal("leaving the band skipped the rebuild as an idle move")
	}
	w.TestRender(nil)
	if got := w.viewState.mouseCursor; got == CursorResizeNS {
		t.Error("the resize cursor stayed on outside the band")
	}
}

// The band's cursor is re-derived from the current rules on every
// arrange, not latched from the last move. A frame no move caused (a
// timer opens a modal dialog) must not set the resize cursor over a band
// where a press now goes to the dialog. Arrange never resets a cursor
// that is already set: that waits for the next real move, as it does for
// a hover cursor, so the test resets it by hand as a move would.
func TestClientResizeCursorNotLatchedAcrossDialog(t *testing.T) {
	t.Parallel()
	np := &controlsPlatform{area: TitlebarArea{Height: 32, ClientResize: true}}
	w := NewTestWindow(t, WindowCfg{
		Width: 400, Height: 300, Decorations: DecorationHiddenTitlebar,
	})
	w.SetNativePlatform(np)
	w.windowWidth, w.windowHeight = 400, 300
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{ID: "plain", Sizing: FillFill})
	})

	w.EventFn(&Event{Type: EventMouseMove, MouseX: 200, MouseY: 2})
	w.TestRender(nil)
	if got := w.viewState.mouseCursor; got != CursorResizeNS {
		t.Fatalf("cursor in the band = %d, want CursorResizeNS", got)
	}

	// A real move resets the cursor to the arrow before arrange picks
	// again; do the same by hand, then open the dialog with no move.
	w.setMouseCursor(CursorArrow)
	w.dialogCfg.visible = true
	w.TestRender(nil)
	if got := w.viewState.mouseCursor; got == CursorResizeNS {
		t.Error("a dialog opened over the band, but arrange set the resize cursor")
	}
}

// Before the pointer has entered the window the stored position is the
// zero value, which lies in the top-left corner of the band. Arrange must
// not read that as a pointer resting there.
func TestClientResizeCursorNeedsKnownPointer(t *testing.T) {
	t.Parallel()
	np := &controlsPlatform{area: TitlebarArea{Height: 32, ClientResize: true}}
	w := NewTestWindow(t, WindowCfg{
		Width: 400, Height: 300, Decorations: DecorationHiddenTitlebar,
	})
	w.SetNativePlatform(np)
	w.windowWidth, w.windowHeight = 400, 300
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{ID: "plain", Sizing: FillFill})
	})
	// A touch puts the pointer in the window without moving the mouse:
	// mousePosX/Y stays at its zero value, the band's corner.
	w.pointerAt(150, 150)
	w.TestRender(nil)
	if got := w.viewState.mouseCursor; got == CursorResizeNWSE {
		t.Error("arrange set a corner resize cursor though the mouse never moved")
	}
}

// A press on the resize band never reaches the press walk. It is still a
// press, so it hides the focus ring (#1720).
func TestClientResizePressHidesFocusCue(t *testing.T) {
	w, _ := resizeWindow(TitlebarArea{ClientResize: true})
	w.refresh.Store(0)
	w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft,
		MouseX: 2, MouseY: 150})
	if !w.viewState.pointerInput {
		t.Fatal("a resize-band press did not count as pointer input")
	}
	if !w.refreshPending() {
		t.Fatal("no frame requested, so the ring stays painted")
	}
}
