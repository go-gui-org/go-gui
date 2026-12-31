package gui

import (
	"testing"
	"time"
)

// The zero value has to stay the standard frame: every existing caller
// leaves WindowCfg.Decorations unset.
func TestWindowDecorationZeroValueIsDefault(t *testing.T) {
	t.Parallel()
	var cfg WindowCfg
	if cfg.Decorations != DecorationDefault {
		t.Errorf("zero Decorations = %d, want DecorationDefault", cfg.Decorations)
	}
}

// WindowEdge values are passed straight to X11 as _NET_WM_MOVERESIZE
// direction codes, so the order is protocol, not taste.
func TestWindowEdgeMatchesNetMoveResizeCodes(t *testing.T) {
	t.Parallel()
	want := []WindowEdge{
		EdgeTopLeft, EdgeTop, EdgeTopRight, EdgeRight,
		EdgeBottomRight, EdgeBottom, EdgeBottomLeft, EdgeLeft,
	}
	for i, edge := range want {
		if uint8(edge) != uint8(i) {
			t.Errorf("edge %d has value %d, want %d", i, edge, i)
		}
	}
}

func TestStartWindowDragNilPlatform(t *testing.T) {
	t.Parallel()
	w := NewTestWindow(t, WindowCfg{})
	w.StartWindowDrag()
	w.StartWindowResize(EdgeBottomRight)
}

func TestStartWindowGesturesReachPlatform(t *testing.T) {
	t.Parallel()
	np := &recordingGesturePlatform{}
	w := NewTestWindow(t, WindowCfg{})
	w.SetNativePlatform(np)

	w.StartWindowDrag()
	w.StartWindowResize(EdgeTopLeft)

	if np.drags != 1 {
		t.Errorf("drags = %d, want 1", np.drags)
	}
	if np.resizes != 1 || np.lastEdge != EdgeTopLeft {
		t.Errorf("resizes = %d edge = %d, want 1 and EdgeTopLeft",
			np.resizes, np.lastEdge)
	}
}

type recordingGesturePlatform struct {
	noopNativePlatform
	drags    int
	maxes    int
	restores int
	resizes  int
	lastEdge WindowEdge
	// x is the window's position, and dragBy what one drag adds to it: the
	// zero values are a window that a drag leaves in place.
	x, dragBy int
}

func (p *recordingGesturePlatform) WindowPosition() (int, int, bool) {
	return p.x, 0, true
}

func (p *recordingGesturePlatform) StartWindowDrag() {
	p.drags++
	p.x += p.dragBy
}

func (p *recordingGesturePlatform) MaximizeWindow() { p.maxes++ }

func (p *recordingGesturePlatform) RestoreWindow() { p.restores++ }

func (p *recordingGesturePlatform) StartWindowResize(edge WindowEdge) {
	p.resizes++
	p.lastEdge = edge
}

// titlebarWindow renders a title bar with a button at its left end. The
// button turns disabled after one click, like a Back button that runs out of
// history, so later presses on it fall through to the bar.
func titlebarWindow(t *testing.T, cfg WindowCfg) (*Window, *recordingGesturePlatform) {
	t.Helper()
	cfg.Width, cfg.Height = 300, 100
	w := NewTestWindow(t, cfg)
	np := &recordingGesturePlatform{}
	w.SetNativePlatform(np)
	used := false
	w.TestRender(func(*Window) View {
		return Row(ContainerCfg{
			ID: "bar", Sizing: FillFixed, Height: 40,
			Padding: PaddingNone, SizeBorder: NoBorder,
			OnMouseDown: TitlebarPress,
			Content: []View{Button(ButtonCfg{
				ID: "back", Width: 40, Height: 40, Sizing: FixedFixed,
				Disabled: used,
				OnClick: func(ctx EventCtx) {
					used = true
					ctx.Consume()
				},
			})},
		})
	})
	w.TestStep(0) // a manual clock, so the test decides what is "quick"
	return w, np
}

// Positions inside titlebarWindow: on the empty bar and on the button.
const (
	titlebarEmptyX  float32 = 200
	titlebarButtonX float32 = 20
)

// pressTitlebar sends one press and its release, and reports if the press was
// consumed. A live window gets no release after StartWindowDrag, and the
// release here changes nothing.
func pressTitlebar(w *Window, x float32, b MouseButton) bool {
	down := Event{Type: EventMouseDown, MouseButton: b, MouseX: x, MouseY: 20}
	w.EventFn(&down)
	w.EventFn(&Event{Type: EventMouseUp, MouseButton: b, MouseX: x, MouseY: 20})
	w.TestStep(10 * time.Millisecond)
	return down.IsHandled
}

func checkGestures(t *testing.T, np *recordingGesturePlatform, drags, maxes, restores int) {
	t.Helper()
	if np.drags != drags || np.maxes != maxes || np.restores != restores {
		t.Errorf("drags, maximizes, restores = %d, %d, %d, want %d, %d, %d",
			np.drags, np.maxes, np.restores, drags, maxes, restores)
	}
}

func TestTitlebarPress(t *testing.T) {
	const e = titlebarEmptyX
	for _, tc := range []struct {
		name                   string
		cfg                    WindowCfg
		maximized, fullscreen  bool
		presses                []float32
		drags, maxes, restores int
	}{
		{name: "single", presses: []float32{e}, drags: 1},
		{name: "double", presses: []float32{e, e}, drags: 1, maxes: 1},
		{name: "double when maximized", maximized: true,
			presses: []float32{e, e}, drags: 1, restores: 1},
		// The third press starts a new run, so it drags and toggles nothing.
		{name: "triple", presses: []float32{e, e, e}, drags: 2, maxes: 1},
		{name: "fixed size", cfg: WindowCfg{FixedSize: true},
			presses: []float32{e, e}, drags: 2},
		{name: "fullscreen", fullscreen: true,
			presses: []float32{e, e}, drags: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, np := titlebarWindow(t, tc.cfg)
			DispatchWindowState(w, tc.maximized, tc.fullscreen)
			for _, x := range tc.presses {
				if !pressTitlebar(w, x, MouseLeft) {
					t.Error("left press not consumed")
				}
			}
			checkGestures(t, np, tc.drags, tc.maxes, tc.restores)
		})
	}
}

func TestTitlebarPressSlowClicksOnlyDrag(t *testing.T) {
	w, np := titlebarWindow(t, WindowCfg{})
	pressTitlebar(w, titlebarEmptyX, MouseLeft)
	w.TestStep(time.Second)
	pressTitlebar(w, titlebarEmptyX, MouseLeft)
	checkGestures(t, np, 2, 0, 0)
}

// A press that shifts a pixel or two before its release can move the window
// that far. It is still a click, by the same radius as stampClickCount.
func TestTitlebarPressAfterSmallMoveStillToggles(t *testing.T) {
	for _, tc := range []struct{ dragBy, drags, maxes int }{
		{dragBy: int(clickRunRadius), drags: 1, maxes: 1},
		{dragBy: -2, drags: 1, maxes: 1},
		{dragBy: int(clickRunRadius) + 1, drags: 2},
	} {
		w, np := titlebarWindow(t, WindowCfg{})
		np.dragBy = tc.dragBy
		pressTitlebar(w, titlebarEmptyX, MouseLeft)
		pressTitlebar(w, titlebarEmptyX, MouseLeft)
		checkGestures(t, np, tc.drags, tc.maxes, 0)
	}
}

// A backend with no ClickCount of its own compares positions inside the
// window, which a drag leaves unchanged. So a quick drag and a new press must
// be told apart from a double-click by the window's own position.
func TestTitlebarPressAfterQuickDragOnlyDrags(t *testing.T) {
	w, np := titlebarWindow(t, WindowCfg{})
	np.dragBy = 50
	pressTitlebar(w, titlebarEmptyX, MouseLeft)
	pressTitlebar(w, titlebarEmptyX, MouseLeft)
	checkGestures(t, np, 2, 0, 0)
}

// Fast clicks on a child that turns disabled reach the bar with a ClickCount
// of 2 or more. Only presses that both hit the bar make a double-click.
func TestTitlebarPressAfterChildClickDoesNotToggle(t *testing.T) {
	w, np := titlebarWindow(t, WindowCfg{})
	pressTitlebar(w, titlebarButtonX, MouseLeft) // the button takes it
	pressTitlebar(w, titlebarButtonX, MouseLeft) // disabled now: the bar takes it
	checkGestures(t, np, 1, 0, 0)
}

func TestTitlebarPressChildClickBreaksDouble(t *testing.T) {
	w, np := titlebarWindow(t, WindowCfg{})
	// Both sides of the button's edge, within the double-click radius.
	pressTitlebar(w, 41, MouseLeft)
	pressTitlebar(w, 39, MouseLeft)
	pressTitlebar(w, 41, MouseLeft)
	checkGestures(t, np, 2, 0, 0)
}

func TestTitlebarPressIgnoresOtherButtons(t *testing.T) {
	w, np := titlebarWindow(t, WindowCfg{})
	for _, b := range []MouseButton{MouseRight, MouseRight, MouseMiddle} {
		if pressTitlebar(w, titlebarEmptyX, b) {
			t.Errorf("button %v consumed", b)
		}
	}
	checkGestures(t, np, 0, 0, 0)
}

func TestTitlebarPressNilPlatform(t *testing.T) {
	w, _ := titlebarWindow(t, WindowCfg{})
	w.SetNativePlatform(nil)
	pressTitlebar(w, titlebarEmptyX, MouseLeft)
	pressTitlebar(w, titlebarEmptyX, MouseLeft)
}

func TestTitlebarPressAllocs(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.SetNativePlatform(&recordingGesturePlatform{})
	e := Event{MouseButton: MouseLeft, ClickCount: 2}
	ctx := EventCtx{Window: w, Event: &e}
	n := testing.AllocsPerRun(100, func() {
		e.PressSeq++
		TitlebarPress(ctx) // alternates between the drag and the toggle
	})
	if n != 0 {
		t.Errorf("TitlebarPress allocates %v times per press", n)
	}
}
