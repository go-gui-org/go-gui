package gui

import (
	"math"
	"testing"
)

// titlebarPlatform is a fake backend that reports a fixed titlebar
// strip, so the tests can check what Window.TitlebarArea passes on.
type titlebarPlatform struct {
	noopNativePlatform
	area TitlebarArea
}

func (p *titlebarPlatform) TitlebarArea() TitlebarArea { return p.area }

func hiddenWindow(area TitlebarArea) *Window {
	w := &Window{Config: WindowCfg{Decorations: DecorationHiddenTitlebar}}
	w.SetNativePlatform(&titlebarPlatform{area: area})
	return w
}

func TestTitlebarAreaZeroCases(t *testing.T) {
	area := TitlebarArea{Height: 28, LeadingInset: 70, NativeControls: true}

	// A backend with no hook (web, iOS, Android, soft) gives zero.
	noHook := &Window{Config: WindowCfg{Decorations: DecorationHiddenTitlebar}}
	noHook.SetNativePlatform(&noopNativePlatform{})
	if got := noHook.TitlebarArea(); got != (TitlebarArea{}) {
		t.Errorf("no hook: got %+v, want zero", got)
	}

	// No native platform at all (tests, headless).
	bare := &Window{Config: WindowCfg{Decorations: DecorationHiddenTitlebar}}
	if got := bare.TitlebarArea(); got != (TitlebarArea{}) {
		t.Errorf("no platform: got %+v, want zero", got)
	}

	// Other decorations never ask the backend.
	for _, d := range []WindowDecoration{DecorationDefault, DecorationNone} {
		w := &Window{Config: WindowCfg{Decorations: d}}
		w.SetNativePlatform(&titlebarPlatform{area: area})
		if got := w.TitlebarArea(); got != (TitlebarArea{}) {
			t.Errorf("decoration %d: got %+v, want zero", d, got)
		}
	}

	// Fullscreen has no titlebar.
	fs := hiddenWindow(area)
	fs.fullscreen.Store(true)
	if got := fs.TitlebarArea(); got != (TitlebarArea{}) {
		t.Errorf("fullscreen: got %+v, want zero", got)
	}

	var nilWin *Window
	if got := nilWin.TitlebarArea(); got != (TitlebarArea{}) {
		t.Errorf("nil window: got %+v, want zero", got)
	}
}

func TestTitlebarAreaFromBackend(t *testing.T) {
	want := TitlebarArea{Height: 28, LeadingInset: 70, NativeControls: true}
	if got := hiddenWindow(want).TitlebarArea(); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestTitlebarAreaDefaultHeight(t *testing.T) {
	// A backend with no native metric leaves Height zero; gui fills in
	// the 32 px default.
	w := hiddenWindow(TitlebarArea{ClientResize: true})
	got := w.TitlebarArea()
	if got.Height != defaultTitlebarHeight || !got.ClientResize {
		t.Errorf("got %+v, want Height %v and ClientResize", got,
			defaultTitlebarHeight)
	}
}

// A NaN height is not a positive number, so it takes the default too,
// not a place in app layout math.
func TestTitlebarAreaNaNHeightTakesDefault(t *testing.T) {
	w := hiddenWindow(TitlebarArea{Height: float32(math.NaN())})
	if got := w.TitlebarArea(); got.Height != defaultTitlebarHeight {
		t.Errorf("height = %v, want the default %v", got.Height,
			defaultTitlebarHeight)
	}
}

func TestTitlebarHeightFromConfig(t *testing.T) {
	backend := TitlebarArea{Height: 28, LeadingInset: 70, NativeControls: true}
	for _, c := range []struct{ set, want float32 }{
		{44, 44},
		{0, 28},
		{-1, 28},
		{float32(math.NaN()), 28},
		{float32(math.Inf(1)), 28},
	} {
		w := hiddenWindow(backend)
		w.Config.TitlebarHeight = c.set
		want := backend
		want.Height = c.want
		if got := w.TitlebarArea(); got != want {
			t.Errorf("TitlebarHeight %v: got %+v, want %+v", c.set, got, want)
		}
	}

	// A backend with no native height (Windows, X11, Wayland) reports the
	// set one, not the default.
	noHeight := hiddenWindow(TitlebarArea{ClientResize: true})
	noHeight.Config.TitlebarHeight = 44
	if got := noHeight.TitlebarArea(); got.Height != 44 || !got.ClientResize {
		t.Errorf("no native height: got %+v, want Height 44", got)
	}

	// It makes no strip where there is none.
	w := hiddenWindow(backend)
	w.Config.TitlebarHeight = 44
	w.fullscreen.Store(true)
	if got := w.TitlebarArea(); got != (TitlebarArea{}) {
		t.Errorf("fullscreen: got %+v, want zero", got)
	}
	w = hiddenWindow(backend)
	w.Config.TitlebarHeight = 44
	w.Config.Decorations = DecorationNone
	if got := w.TitlebarArea(); got != (TitlebarArea{}) {
		t.Errorf("DecorationNone: got %+v, want zero", got)
	}
}

func TestWindowControlsNativeRendersNothing(t *testing.T) {
	w := hiddenWindow(TitlebarArea{Height: 28, NativeControls: true})
	layout := generateViewLayout(WindowControls(w), w)
	if len(layout.Children) != 0 {
		t.Errorf("native controls: got %d children, want 0",
			len(layout.Children))
	}
}

func TestWindowControlsDefaultDecorationRendersNothing(t *testing.T) {
	// No titlebar area means the OS frame is in place: gui draws no
	// second set of controls.
	w := &Window{}
	layout := generateViewLayout(WindowControls(w), w)
	if len(layout.Children) != 0 {
		t.Errorf("got %d children, want 0", len(layout.Children))
	}
}

// controlButton finds one of WindowControls' buttons by part in a
// generated layout. The part IDs are absolute, so identity equals the
// leaf at any depth.
func controlButton(t *testing.T, l Layout, part string) *Layout {
	t.Helper()
	b := findLayoutByID(&l, ScopeID(windowControlsID, part))
	if b == nil {
		t.Fatalf("no button %q", part)
	}
	return b
}

func TestWindowControlsDrawnThreeButtons(t *testing.T) {
	w := hiddenWindow(TitlebarArea{Height: 32})
	layout := generateViewLayout(WindowControls(w), w)
	if len(layout.Children) != 3 {
		t.Fatalf("got %d buttons, want 3", len(layout.Children))
	}
	labels := map[string]string{
		"minimize": "Minimize window",
		"maximize": "Maximize window",
		"close":    "Close window",
	}
	for part, want := range labels {
		b := controlButton(t, layout, part)
		if got := b.Shape.a11Y.Label; got != want {
			t.Errorf("%s label: got %q, want %q", part, got, want)
		}
	}
}

func TestWindowControlsMaximizeLabelFollowsState(t *testing.T) {
	w := hiddenWindow(TitlebarArea{Height: 32})
	w.maximized.Store(true)
	layout := generateViewLayout(WindowControls(w), w)
	b := controlButton(t, layout, "maximize")
	if got := b.Shape.a11Y.Label; got != "Restore window" {
		t.Errorf("label: got %q, want Restore window", got)
	}
}

// controlsPlatform reports a strip, so WindowControls draws its buttons,
// and records the window verbs the clicks reach.
type controlsPlatform struct {
	placementRecorder
	area TitlebarArea
}

func (p *controlsPlatform) TitlebarArea() TitlebarArea { return p.area }

// Each button reaches its own window verb. The maximize button reads
// the state at click time, so a window the OS just maximized restores
// even while the built view still carries the Maximize label.
func TestWindowControlsActionsReachWindow(t *testing.T) {
	t.Parallel()
	np := &controlsPlatform{area: TitlebarArea{Height: 32}}
	w := NewTestWindow(t, WindowCfg{Decorations: DecorationHiddenTitlebar})
	w.SetNativePlatform(np)
	w.TestRender(WindowControls)

	click := func(id string) {
		t.Helper()
		b := findLayoutByID(&w.layout, id)
		if b == nil {
			t.Fatalf("no button %q", id)
		}
		clickAt(w, MouseLeft, b.Shape.X+b.Shape.Width/2,
			b.Shape.Y+b.Shape.Height/2)
	}

	click(ScopeID(windowControlsID, "minimize"))
	assertCalls(t, np.calls, "minimize")

	click(ScopeID(windowControlsID, "maximize"))
	assertCalls(t, np.calls, "minimize", "maximize")

	DispatchWindowState(w, true, false)
	click(ScopeID(windowControlsID, "maximize"))
	assertCalls(t, np.calls, "minimize", "maximize", "restore")

	click(ScopeID(windowControlsID, "close"))
	if !w.closeReq.Load() {
		t.Error("the close button left the window open")
	}
}

// The drawn close button goes through DispatchCloseRequest, like the
// native one, so an app's OnCloseRequest can veto it. A return to a
// bare w.Close() would skip the hook and set closeReq.
func TestWindowControlsCloseHonorsOnCloseRequest(t *testing.T) {
	t.Parallel()
	np := &controlsPlatform{area: TitlebarArea{Height: 32}}
	asked := 0
	w := NewTestWindow(t, WindowCfg{
		Decorations:    DecorationHiddenTitlebar,
		OnCloseRequest: func(*Window) { asked++ }, // veto: never closes
	})
	w.SetNativePlatform(np)
	w.TestRender(WindowControls)

	id := ScopeID(windowControlsID, "close")
	b := findLayoutByID(&w.layout, id)
	if b == nil {
		t.Fatalf("no button %q", id)
	}
	clickAt(w, MouseLeft, b.Shape.X+b.Shape.Width/2,
		b.Shape.Y+b.Shape.Height/2)

	if asked != 1 {
		t.Errorf("OnCloseRequest ran %d times, want 1", asked)
	}
	if w.closeReq.Load() {
		t.Error("the close button closed the window past a veto")
	}
}
