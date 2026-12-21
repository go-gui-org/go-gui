package gui

import "testing"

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

func findControlButton(t *testing.T, l Layout, id string) *Layout {
	t.Helper()
	for i := range l.Children {
		if l.Children[i].Shape.ID == id {
			return &l.Children[i]
		}
	}
	t.Fatalf("no button %q", id)
	return nil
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
		b := findControlButton(t, layout, ScopeID(windowControlsID, part))
		if got := b.Shape.a11Y.Label; got != want {
			t.Errorf("%s label: got %q, want %q", part, got, want)
		}
	}
}

func TestWindowControlsMaximizeLabelFollowsState(t *testing.T) {
	w := hiddenWindow(TitlebarArea{Height: 32})
	w.maximized.Store(true)
	layout := generateViewLayout(WindowControls(w), w)
	b := findControlButton(t, layout,
		ScopeID(windowControlsID, "maximize"))
	if got := b.Shape.a11Y.Label; got != "Restore window" {
		t.Errorf("label: got %q, want Restore window", got)
	}
}
