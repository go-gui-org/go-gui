//go:build linux && !js && !android

package gl

import (
	"slices"
	"testing"

	"github.com/jezek/xgb/xproto"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/ibus"
)

// With detectable autorepeat the server sends a held key's repeats as presses
// with no release between them. Such a key down carries KeyRepeat, as on the
// other backends.
func TestKeyPressAutoRepeat(t *testing.T) {
	var got []bool
	w := newBackendTestWindow(t, gui.WindowCfg{
		OnEvent: func(e *gui.Event, _ *gui.Window) {
			if e.Type == gui.EventKeyDown {
				got = append(got, e.KeyRepeat)
			}
		},
	})
	b := &Backend{}
	b.plat.w = w
	const key = 36
	press := func() { b.handleXEvent(xproto.KeyPressEvent{Detail: key}) }
	press()
	press()
	press()
	b.handleXEvent(xproto.KeyReleaseEvent{Detail: key})
	press()
	// A grab can eat the release, and its FocusOut is not a real focus change.
	b.handleXEvent(xproto.FocusOutEvent{Mode: xproto.NotifyModeGrab})
	press()
	want := []bool{false, true, true, false, false}
	if !slices.Equal(got, want) {
		t.Errorf("KeyRepeat per key down = %v, want %v", got, want)
	}
}

// A key an input method forwards back keeps the flag of its press, found by
// keycode (IBus) or, with none (fcitx), by the last press's keysym.
func TestForwardedKeyAutoRepeat(t *testing.T) {
	const (
		held, other = 36, 65 // X11 keycodes
		ret, space  = 0xff0d, 0x20
	)
	p := &platformState{lastPressSym: ret, lastPressRepeat: true}
	p.repeating[held] = true
	forward := func(sym, keycode uint32) ibus.Event {
		return ibus.Event{Kind: ibus.KindForwardKey, Keyval: sym, Keycode: keycode}
	}
	cases := []struct {
		name string
		in   ibus.Event
		want bool
	}{
		{"held keycode", forward(ret, held-x11KeycodeOffset), true},
		{"other keycode", forward(space, other-x11KeycodeOffset), false},
		{"no keycode, last keysym", forward(ret, 0), true},
		{"no keycode, other keysym", forward(space, 0), false},
	}
	for _, c := range cases {
		out := imeEvents(p, []ibus.Event{c.in}, nil)
		if len(out) == 0 || out[0].Type != gui.EventKeyDown {
			t.Fatalf("%s: no key down in %v", c.name, out)
		}
		if out[0].KeyRepeat != c.want {
			t.Errorf("%s: KeyRepeat %v, want %v", c.name, out[0].KeyRepeat, c.want)
		}
	}
}
