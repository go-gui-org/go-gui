//go:build linux && !js && !android && (amd64 || arm64)

package gl

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// TestActivateWithoutProtocol checks that activate does nothing without a
// display or without xdg-activation-v1 (weston, older compositors).
func TestActivateWithoutProtocol(_ *testing.T) {
	(&wlWindow{}).activate()
	(&wlWindow{d: &wlDisplay{wins: map[uintptr]*Backend{}}}).activate()
}

// TestWaylandShowWindowActivates runs ShowWindow against a compositor: the
// token request, its done event and the activate request must not raise a
// protocol error, and a window that closes before its token arrives must
// not be activated. Whether the window really comes to the front is the
// compositor's decision, so the test does not check it.
func TestWaylandShowWindowActivates(t *testing.T) {
	first := newWaylandTestBackend(t, gui.WindowCfg{Width: 200, Height: 150})
	defer first.Destroy()
	second := newWaylandTestBackend(t, gui.WindowCfg{Width: 200, Height: 150})
	closed := false
	defer func() {
		if !closed {
			second.Destroy()
		}
	}()
	settleWindow(t, first)
	d := first.plat.wl.d
	if !d.activation.Valid() {
		t.Skip("compositor has no xdg_activation_v1")
	}
	roundtrips := func() {
		t.Helper()
		// The first answers the token request, the second the activate.
		for range 2 {
			if err := d.conn.Roundtrip(); err != nil {
				t.Fatal(err)
			}
		}
	}

	(&nativePlatform{b: first}).ShowWindow()
	roundtrips()

	ww := second.plat.wl
	if !ww.open() {
		t.Fatal("open window reported closed")
	}
	(&nativePlatform{b: second}).ShowWindow()
	second.Destroy()
	closed = true
	if ww.open() {
		t.Error("closed window reported open")
	}
	roundtrips()
}
