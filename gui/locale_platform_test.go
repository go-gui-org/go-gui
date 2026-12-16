package gui

import "testing"

// menuPlatform is a platform with a system menu, such as macOS.
type menuPlatform struct {
	noopNativePlatform
	seen []string
}

func (p *menuPlatform) LocaleChanged() { p.seen = append(p.seen, CurrentLocale().ID) }

// A change of locale reaches the system menu (#1567), on the main thread:
// in the frame after the change, not inside SetLocale. A platform with no
// such menu is left alone.
func TestSetLocaleTellsPlatform(t *testing.T) {
	restoreLocale(t)
	view := func(*Window) View { return Text(TextCfg{Text: "x"}) }
	w := NewTestWindow(t, WindowCfg{Width: 100, Height: 100})
	plain := NewTestWindow(t, WindowCfg{Width: 100, Height: 100})
	w.TestRender(view)
	plain.TestRender(view)
	p := &menuPlatform{}
	w.SetNativePlatform(p)
	plain.SetNativePlatform(&noopNativePlatform{})
	p.seen = nil

	SetLocale(LocaleDeDE)
	if len(p.seen) != 0 {
		t.Fatalf("SetLocale called the platform itself: %q", p.seen)
	}
	w.FrameFn()
	plain.FrameFn()
	if len(p.seen) != 1 || p.seen[0] != "de-DE" {
		t.Errorf("platform was told %q, want one call in de-DE", p.seen)
	}
}

// A system menu outlives the windows, so it misses a change of locale made
// while none is open. The next window brings it up to date.
func TestNewWindowTellsPlatformLocale(t *testing.T) {
	restoreLocale(t)
	SetLocale(LocaleDeDE)
	w := NewTestWindow(t, WindowCfg{Width: 100, Height: 100})
	p := &menuPlatform{}
	w.SetNativePlatform(p)
	if len(p.seen) != 1 || p.seen[0] != "de-DE" {
		t.Errorf("platform was told %q, want one call in de-DE", p.seen)
	}
}
