//go:build linux

package atspi

import (
	"testing"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/sessionbus/sessionbustest"
)

// Accessibility setup must never hold up the caller, which is the main thread
// before the first present (#1664).

// atOnce is far below every D-Bus timeout: a call that waits for the bus
// cannot pass it.
const atOnce = 500 * time.Millisecond

func TestInitSilentBusReturnsAtOnce(t *testing.T) {
	sessionbustest.Silent(t)
	b := &Bridge{}
	sessionbustest.Within(t, atOnce, "Init", func() { b.Init(nil) })
	sessionbustest.Within(t, atOnce, "Sync", func() {
		b.Sync([]gui.A11yNode{{ParentIdx: -1}}, 1, 0)
		b.Announce("hello")
		b.Destroy()
	})
}

// Destroy ends a setup that waits for the bus, and closes its connection.
func TestDestroyDuringConnectClosesConnection(t *testing.T) {
	bus := sessionbustest.Silent(t)
	b := &Bridge{}
	sessionbustest.Within(t, atOnce, "Init", func() { b.Init(nil) })
	c := bus.Accept(t)
	sessionbustest.Within(t, atOnce, "Destroy", b.Destroy)
	sessionbustest.ExpectClosed(t, c)
}

// fakeBus connects to the private bus and takes name.
func fakeBus(t *testing.T, addr, name string) *dbus.Conn {
	t.Helper()
	conn, err := dbus.Connect(addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	reply, err := conn.RequestName(name, dbus.NameFlagDoNotQueue)
	if err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
		t.Fatalf("RequestName %s: %v %v", name, reply, err)
	}
	return conn
}

// hang is closed when the test ends, to release handlers that never answered.
func hang(t *testing.T) chan struct{} {
	t.Helper()
	ch := make(chan struct{})
	t.Cleanup(func() { close(ch) })
	return ch
}

func TestInitHungA11yBusReturnsAtOnce(t *testing.T) {
	addr := sessionbustest.Daemon(t)
	conn := fakeBus(t, addr, busName)
	release := hang(t)
	if err := conn.ExportMethodTable(map[string]any{
		"GetAddress": func() (string, *dbus.Error) {
			<-release
			return "", nil
		},
	}, busPath, busIface); err != nil {
		t.Fatal(err)
	}
	b := &Bridge{}
	sessionbustest.Within(t, atOnce, "Init", func() { b.Init(nil) })
	sessionbustest.Within(t, atOnce, "Destroy", b.Destroy)
}

// Nodes synced while the bridge still connects are served once it is
// registered. A static window syncs no second time on its own.
func TestNodesSyncedBeforeConnectAreServed(t *testing.T) {
	addr := sessionbustest.Daemon(t)
	bus := fakeBus(t, addr, busName)
	if err := bus.ExportMethodTable(map[string]any{
		"GetAddress": func() (string, *dbus.Error) { return addr, nil },
	}, busPath, busIface); err != nil {
		t.Fatal(err)
	}
	registry := fakeBus(t, addr, registryBus)
	embed := make(chan string, 1)
	release := make(chan struct{})
	if err := registry.ExportMethodTable(map[string]any{
		"Embed": func(plug objRef) (objRef, *dbus.Error) {
			embed <- plug.Name
			<-release
			return objRef{registryBus, rootPath}, nil
		},
	}, rootPath, socketIface); err != nil {
		t.Fatal(err)
	}
	b := &Bridge{}
	t.Cleanup(b.Destroy)
	sessionbustest.Within(t, atOnce, "Init", func() { b.Init(nil) })

	var app string
	select {
	case app = <-embed:
	case <-time.After(5 * time.Second):
		t.Fatal("the bridge did not register")
	}
	sessionbustest.Within(t, atOnce, "Sync", func() {
		b.Sync([]gui.A11yNode{button}, 1, 0)
	})
	close(release)

	var v dbus.Variant
	deadline := time.Now().Add(5 * time.Second)
	for {
		err := bus.Object(app, "/org/gui/a11y/0_1").
			Call(ifaceProperties+".Get", 0, ifaceAccessible, "Name").Store(&v)
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the synced node was never exported: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if v.Value() != "save" {
		t.Errorf("Name = %v, want save", v)
	}
}

var button = gui.A11yNode{Role: gui.AccessRoleButton, ParentIdx: -1, Label: "save"}

// A method call that the registry's peer had in flight can run after a failed
// setup dropped the snapshot. It must find no nodes, not index a nil slice.
func TestHandlerAfterFailedSetup(t *testing.T) {
	sessionbustest.Silent(t)
	b := &Bridge{}
	b.Init(nil)
	b.Sync([]gui.A11yNode{button}, 1, 0)
	b.cancel() // fails the setup, as a refused registration does

	deadline := time.Now().Add(5 * time.Second)
	for {
		b.mu.Lock()
		failed := b.failed
		b.mu.Unlock()
		if failed {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the cancelled setup did not fail")
		}
		time.Sleep(time.Millisecond)
	}

	// Nothing sends what a failed bridge would keep, so it keeps nothing.
	b.mu.Lock()
	b.exported = map[int]bool{} // as after a refused Embed
	b.mu.Unlock()
	b.SetTitle("changed")
	b.mu.Lock()
	kept := len(b.pending)
	b.mu.Unlock()
	if kept != 0 {
		t.Errorf("a failed bridge queued %d events", kept)
	}

	o := obj{b: b, id: int(gui.AccessRoleButton)}
	if name := o.read().name; name != "" {
		t.Errorf("name = %q, want empty", name)
	}
	if kids, _ := (accessible{obj{b: b, id: idFrame}}).GetChildren(); len(kids) != 0 {
		t.Errorf("frame children = %v, want none", kids)
	}
}
