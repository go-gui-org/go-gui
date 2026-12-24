package gui

import (
	"image"
	"testing"
)

// screenPlatform answers the two screen queries with fixed values.
type screenPlatform struct {
	noopNativePlatform
	screen Screen
	insets Insets
}

func (p *screenPlatform) WindowScreen() (Screen, bool)      { return p.screen, true }
func (p *screenPlatform) WindowFrameInsets() (Insets, bool) { return p.insets, true }

func TestScreenAndFrameInsetsPassThrough(t *testing.T) {
	t.Parallel()
	np := &screenPlatform{
		screen: Screen{
			Bounds:       image.Rect(-1920, 0, 0, 1080),
			WorkArea:     image.Rect(-1920, 0, 0, 1040),
			DesktopScale: 1.5,
			Primary:      true,
		},
		insets: Insets{Top: 31, Right: 8, Bottom: 8, Left: 8},
	}
	w := NewTestWindow(t, WindowCfg{})
	w.SetNativePlatform(np)

	if s, ok := w.Screen(); !ok || s != np.screen {
		t.Errorf("Screen() = %+v, %v, want %+v, true", s, ok, np.screen)
	}
	if in, ok := w.FrameInsets(); !ok || in != np.insets {
		t.Errorf("FrameInsets() = %+v, %v, want %+v, true", in, ok, np.insets)
	}
}

// Every guard Position has: nil, no platform, destroyed.
func TestScreenAndFrameInsetsGuards(t *testing.T) {
	t.Parallel()
	destroyed := NewTestWindow(t, WindowCfg{})
	destroyed.SetNativePlatform(&screenPlatform{})
	destroyed.destroyed.Store(true)

	for name, w := range map[string]*Window{
		"nil":         nil,
		"no platform": NewTestWindow(t, WindowCfg{}),
		"destroyed":   destroyed,
	} {
		if s, ok := w.Screen(); ok || s != (Screen{}) {
			t.Errorf("%s: Screen() = %+v, %v", name, s, ok)
		}
		if in, ok := w.FrameInsets(); ok || in != (Insets{}) {
			t.Errorf("%s: FrameInsets() = %+v, %v", name, in, ok)
		}
	}
}
