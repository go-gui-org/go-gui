//go:build linux && !js && !android && (amd64 || arm64)

package gl

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/wl"
)

// TestActivateWithoutProtocol checks that activate does nothing without a
// display or without xdg-activation-v1 (weston, older compositors).
func TestActivateWithoutProtocol(_ *testing.T) {
	(&wlWindow{}).activate()
	(&wlWindow{d: &wlDisplay{wins: map[uintptr]*Backend{}}}).activate()
}

// TestWaylandShowWindowActivates runs ShowWindow against a compositor: the
// token request, its done event and the activate request must not raise a
// protocol error, also when a window closes before its token arrives.
// Whether the window really comes to the front is the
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

	(&nativePlatform{b: second}).ShowWindow()
	second.Destroy()
	closed = true
	roundtrips()
}

// TestWaylandPendingTokenFreed closes the only window while its token is on
// the way. The done event never comes, so closing must destroy the token,
// and a second Show must destroy the one it replaces.
func TestWaylandPendingTokenFreed(t *testing.T) {
	b := newWaylandTestBackend(t, gui.WindowCfg{Width: 200, Height: 150})
	closed := false
	defer func() {
		if !closed {
			b.Destroy()
		}
	}()
	settleWindow(t, b)
	if !b.plat.wl.d.activation.Valid() {
		t.Skip("compositor has no xdg_activation_v1")
	}
	live := -1
	wl.TestHookClose = func(n int) { live = n }
	defer func() { wl.TestHookClose = nil }()

	n := &nativePlatform{b: b}
	n.ShowWindow()
	n.ShowWindow()
	if !b.plat.wl.token.Valid() {
		t.Fatal("no pending token after Show")
	}
	b.Destroy()
	closed = true
	if live != 0 {
		t.Errorf("%d proxies with handlers left at disconnect, want 0", live)
	}
}
