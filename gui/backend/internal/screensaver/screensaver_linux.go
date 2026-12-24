//go:build linux && !android

// Package screensaver keeps the display on through the freedesktop
// ScreenSaver D-Bus service (issue #1172). GNOME offers it through
// gsd-screensaver-proxy, KDE and Xfce offer it themselves. sway and
// Hyprland do not. On Wayland the GL backend uses the idle-inhibit
// protocol where the compositor offers it (issue #1287); this package is
// the X11 path and the fallback.
//
// The request lives on a private session-bus connection that stays open
// while the request is held. The service ends a request whose caller
// left the bus, so a crash ends it too.
package screensaver

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/go-gui-org/go-gui/gui/backend/internal/sessionbus"
)

// ScreenSaver D-Bus names.
const (
	dest  = "org.freedesktop.ScreenSaver"
	path  = dbus.ObjectPath("/org/freedesktop/ScreenSaver")
	iface = "org.freedesktop.ScreenSaver"
)

// callTimeout bounds connecting and each call. They run on the UI
// thread, so a bus or service that does not answer must not hang the
// app. A variable so a test can shorten it.
var callTimeout = 2 * time.Second

// held is the request of the process, nil while none is held.
var held struct {
	mu   sync.Mutex
	conn *dbus.Conn
	// cookie is what Inhibit returned, for UnInhibit.
	cookie uint32
}

// Set begins the request when on is true and ends it when on is false.
// A call that asks for the state already held does nothing. app and
// reason name the request to the desktop; they must not be empty, or
// gnome-session refuses it.
func Set(on bool, app, reason string) error {
	held.mu.Lock()
	defer held.mu.Unlock()
	if !on {
		if held.conn == nil {
			return nil
		}
		end(held.conn, held.cookie)
		held.conn = nil
		return nil
	}
	if held.conn != nil {
		return nil
	}
	conn, cookie, err := begin(app, reason)
	if err != nil {
		return err
	}
	held.conn, held.cookie = conn, cookie
	return nil
}

// begin opens a private connection and asks the service to inhibit
// idle. Nothing stays open when it fails.
func begin(app, reason string) (*dbus.Conn, uint32, error) {
	conn, err := sessionbus.Open(context.Background(), callTimeout)
	if err != nil {
		return nil, 0, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
	defer cancel()
	var cookie uint32
	err = conn.Object(dest, path).
		CallWithContext(ctx, iface+".Inhibit", 0, app, reason).Store(&cookie)
	if err != nil {
		_ = conn.Close()
		return nil, 0, fmt.Errorf("%s.Inhibit: %w", iface, err)
	}
	return conn, cookie, nil
}

// end asks the service to end the request, then closes the connection.
// Closing alone would end it too, since the service watches its caller
// leave the bus, so a failed UnInhibit is not reported.
func end(conn *dbus.Conn, cookie uint32) {
	ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
	defer cancel()
	_ = conn.Object(dest, path).
		CallWithContext(ctx, iface+".UnInhibit", 0, cookie).Err
	_ = conn.Close()
}
