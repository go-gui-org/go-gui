//go:build linux

package sessionbus

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui/backend/internal/sessionbus/sessionbustest"
)

func TestOpenSilentBusTimesOut(t *testing.T) {
	bus := sessionbustest.Silent(t)
	var err error
	sessionbustest.Within(t, 2*time.Second, "Open", func() {
		_, err = Open(context.Background(), 200*time.Millisecond)
	})
	if err == nil {
		t.Fatal("Open on a silent bus returned no error")
	}
	sessionbustest.ExpectClosed(t, bus.Accept(t))
}

func TestDialCancelled(t *testing.T) {
	bus := sessionbustest.Silent(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := Dial(ctx, bus.Addr, time.Minute)
		done <- err
	}()
	c := bus.Accept(t)
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Dial: %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Dial did not return after the cancel")
	}
	sessionbustest.ExpectClosed(t, c)
}

// The connect's context must not reach the connection it returns.
func TestOpenOutlivesContext(t *testing.T) {
	sessionbustest.Daemon(t)
	ctx, cancel := context.WithCancel(context.Background())
	conn, err := Open(ctx, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	cancel()
	if err = conn.BusObject().Call("org.freedesktop.DBus.GetId", 0).Err; err != nil {
		t.Fatalf("call after cancel: %v", err)
	}
}
