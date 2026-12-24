//go:build linux

// Package sessionbus opens D-Bus connections that cannot hang their caller.
//
// godbus takes no deadline for the connect itself: Auth and Hello block for
// as long as a bus that accepted the socket stays silent (#1664). Both run
// here in a goroutine that the timeout abandons and that closing the
// connection ends. Method calls on the returned connection are not bounded;
// callers give each one a context of its own.
package sessionbus

import (
	"context"
	"fmt"
	"time"

	"github.com/godbus/dbus/v5"
)

// Open returns a private connection to the session bus. It does not start a
// bus that is not running. The connect fails when it takes longer than
// timeout or when ctx is cancelled. Neither one affects a connection that
// Open has returned; the caller closes that.
func Open(ctx context.Context, timeout time.Duration) (*dbus.Conn, error) {
	return connect(ctx, timeout, dbus.SessionBusPrivateNoAutoStartup)
}

// Dial is Open for the bus or peer at addr.
func Dial(ctx context.Context, addr string, timeout time.Duration) (*dbus.Conn, error) {
	return connect(ctx, timeout,
		func(opts ...dbus.ConnOption) (*dbus.Conn, error) {
			return dbus.Dial(addr, opts...)
		})
}

type dialer func(...dbus.ConnOption) (*dbus.Conn, error)

func connect(ctx context.Context, timeout time.Duration, dial dialer) (*dbus.Conn, error) {
	// The connection is bound to a context of its own, not to ctx: godbus
	// closes a connection when its context ends, and the caller's deadline
	// is for the connect only.
	cctx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	type result struct {
		conn *dbus.Conn
		err  error
	}
	done := make(chan result, 1)
	go func() {
		c, err := hello(cctx, dial)
		done <- result{c, err}
	}()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case r := <-done:
		if r.err != nil {
			cancel()
			return nil, r.err
		}
		// Release cctx when the connection closes.
		context.AfterFunc(r.conn.Context(), cancel)
		return r.conn, nil
	case <-timer.C:
		// Cancelling closes the connection, which ends a blocked Auth or
		// Hello, and closes one that arrives after this.
		cancel()
		return nil, fmt.Errorf("D-Bus did not answer within %v", timeout)
	case <-ctx.Done():
		cancel()
		return nil, ctx.Err()
	}
}

// hello connects, authenticates and says Hello.
func hello(ctx context.Context, dial dialer) (*dbus.Conn, error) {
	conn, err := dial(dbus.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("no D-Bus connection: %w", err)
	}
	if err = conn.Auth(nil); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("D-Bus auth: %w", err)
	}
	if err = conn.Hello(); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("D-Bus hello: %w", err)
	}
	return conn, nil
}
