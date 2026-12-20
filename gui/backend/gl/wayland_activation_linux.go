//go:build linux && !js && !android && (amd64 || arm64)

package gl

import "github.com/go-gui-org/go-gui/gui/backend/internal/wl"

// Bringing a window to the front on Wayland, through xdg-activation-v1.
// A Wayland client cannot raise or focus its own window: it asks the
// compositor for an activation token, naming the input event that
// prompted it, then hands the token back with the surface to activate.
// The compositor grants focus when the event is recent and came to a
// surface that had focus (Mutter, KWin, sway), so Window.Show called
// from a click in another window of the process brings this one up, and
// out of the minimized state too.
//
// Without the protocol (weston, older compositors) Show does nothing on
// Wayland, as before.

// activate asks the compositor to focus ww. Main thread.
func (ww *wlWindow) activate() {
	d := ww.d
	if d == nil || !d.activation.Valid() || !ww.surface.Valid() {
		return
	}
	// A second Show replaces the request still waiting for its token.
	ww.dropToken()
	tok := d.activation.GetActivationToken()
	if s := d.seat; s != nil {
		if s.serial != 0 {
			tok.SetSerial(s.serial, s.seat)
		}
		// The surface that got the event: the one with keyboard focus.
		if f := s.kbFocus; f != nil && f.plat.wl != nil && f.plat.wl.surface.Valid() {
			tok.SetSurface(f.plat.wl.surface)
		}
	}
	ww.token = tok
	tok.SetHandlers(wl.XdgActivationTokenV1Handlers{
		Done: func(token string) {
			// ww is open: closing it destroys the token (dropToken).
			d.activation.Activate(token, ww.surface)
			ww.dropToken()
		},
	})
	tok.Commit()
}

// dropToken destroys the token still waiting for its done event, if any.
func (ww *wlWindow) dropToken() {
	if ww.token.Valid() {
		ww.token.Destroy()
		ww.token = wl.XdgActivationTokenV1{}
	}
}
