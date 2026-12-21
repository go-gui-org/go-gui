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

// resizePlatform records StartWindowResize and reports a titlebar area.
type resizePlatform struct {
	noopNativePlatform
	area  TitlebarArea
	edges []WindowEdge
}

func (p *resizePlatform) TitlebarArea() TitlebarArea { return p.area }
func (p *resizePlatform) StartWindowResize(e WindowEdge) {
	p.edges = append(p.edges, e)
}

func resizeWindow(area TitlebarArea) (*Window, *resizePlatform) {
	w := &Window{focused: true, Config: WindowCfg{Decorations: DecorationHiddenTitlebar}}
	w.windowWidth, w.windowHeight = 400, 300
	p := &resizePlatform{area: area}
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
