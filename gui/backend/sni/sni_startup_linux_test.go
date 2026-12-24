//go:build linux

package sni

import (
	"context"
	"syscall"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/sessionbus"
	"github.com/go-gui-org/go-gui/gui/backend/internal/sessionbus/sessionbustest"
)

// A bus that never answers must not hang tray creation (#1664).
func TestCreateSilentBus(t *testing.T) {
	bus := sessionbustest.Silent(t)
	var err error
	sessionbustest.Within(t, 5*time.Second, "Create", func() {
		_, err = (&Tray{}).Create(gui.SystemTrayCfg{}, nil)
	})
	if err == nil {
		t.Fatal("Create on a silent bus returned no error")
	}
	sessionbustest.ExpectClosed(t, bus.Accept(t))
}

// A bus that hangs after the icon exists must not hang its removal.
func TestRemoveHungBus(t *testing.T) {
	_, daemon := sessionbustest.DaemonProcess(t)
	conn, err := sessionbus.Open(context.Background(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	tray := &Tray{entries: map[int]*entry{1: {conn: conn, busName: "a.b"}}}
	if err = daemon.Signal(syscall.SIGSTOP); err != nil {
		t.Fatal(err)
	}
	sessionbustest.Within(t, 2*time.Second, "Remove", func() { tray.Remove(1) })
}
