//go:build linux

package ibus

import (
	"bufio"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// Tests of discovery and reconnect against a fake input method on a private
// dbus-daemon. They cover what a fake BusObject cannot: name ownership, the
// match rule and the wire types.

// privateBus starts a session bus of its own and points discovery at it, away
// from any input method the developer runs.
func privateBus(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("dbus-daemon"); err != nil {
		t.Skip("dbus-daemon not installed")
	}
	cmd := exec.Command("dbus-daemon", "--session", "--nofork", "--print-address")
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	addr := strings.TrimSpace(line)
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", addr)
	t.Setenv("IBUS_ADDRESS", "")
	t.Setenv("DISPLAY", ":0")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	return addr
}

const (
	fakeFcitxPath = dbus.ObjectPath("/org/freedesktop/portal/inputcontext/0")
	fakeIBusPath  = dbus.ObjectPath("/org/freedesktop/IBus/InputContext_1")
)

type fakeProp struct{ Name, Value string }

// ownName connects to the bus and takes name.
func ownName(t *testing.T, addr, name string) *dbus.Conn {
	t.Helper()
	conn := dialPrivate(addr)
	if conn == nil {
		t.Fatal("fake daemon cannot reach the bus")
	}
	t.Cleanup(func() { _ = conn.Close() })
	reply, err := conn.RequestName(name, dbus.NameFlagDoNotQueue)
	if err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
		t.Fatalf("RequestName %s: %v %v", name, reply, err)
	}
	return conn
}

func export(t *testing.T, conn *dbus.Conn, path dbus.ObjectPath, iface string, methods map[string]any) {
	t.Helper()
	if err := conn.ExportMethodTable(methods, path, iface); err != nil {
		t.Fatal(err)
	}
}

// startFcitx serves the parts of the fcitx portal the client calls.
func startFcitx(t *testing.T, addr string) *dbus.Conn {
	t.Helper()
	conn := ownName(t, addr, nameFcitx)
	export(t, conn, pathFcitx, ifaceFcitx, map[string]any{
		"CreateInputContext": func([]fakeProp) (dbus.ObjectPath, []byte, *dbus.Error) {
			return fakeFcitxPath, make([]byte, 16), nil
		},
	})
	ok := func() *dbus.Error { return nil }
	export(t, conn, fakeFcitxPath, fcitxContext, map[string]any{
		"SetCapability": func(uint64) *dbus.Error { return nil },
		"ProcessKeyEvent": func(_, _, _ uint32, _ bool, _ uint32) (bool, *dbus.Error) {
			return true, nil
		},
		"SetCursorRect": func(_, _, _, _ int32) *dbus.Error { return nil },
		"FocusIn":       ok,
		"FocusOut":      ok,
		"Reset":         ok,
		"DestroyIC":     ok,
	})
	return conn
}

func startIBus(t *testing.T, addr string) {
	t.Helper()
	conn := ownName(t, addr, nameDirect)
	export(t, conn, pathBus, ifaceBus, map[string]any{
		"CreateInputContext": func(string) (dbus.ObjectPath, *dbus.Error) {
			return fakeIBusPath, nil
		},
	})
	export(t, conn, fakeIBusPath, ifaceContext, map[string]any{
		"SetCapabilities": func(uint32) *dbus.Error { return nil },
	})
}

func emit(t *testing.T, conn *dbus.Conn, name string, args ...any) {
	t.Helper()
	if err := conn.Emit(fakeFcitxPath, fcitxContext+"."+name, args...); err != nil {
		t.Fatal(err)
	}
}

// newReady is New with the startup dial finished and adopted.
func newReady(t *testing.T) *Client {
	t.Helper()
	c := New("go-gui-test", nil)
	waitDial(t, c)
	c.adoptPending()
	return c
}

func TestBusFcitxAlone(t *testing.T) {
	addr := privateBus(t)
	daemon := startFcitx(t, addr)

	c := newReady(t)
	if c.lost() {
		t.Fatal("no session with fcitx on the bus")
	}
	defer c.Close()
	if c.sess.proto != protoFcitx {
		t.Fatalf("proto = %d, want fcitx", c.sess.proto)
	}
	c.FocusIn()
	if !c.ProcessKey('a', 30, 0, 0) {
		t.Error("press not consumed")
	}
	type seg struct {
		Text  string
		Flags int32
	}
	emit(t, daemon, "UpdateFormattedPreedit", []seg{{"中", 8}, {"文", 1 << 4}}, int32(6))
	got := waitEvents(t, c, 1)
	if got[0].Text != "中文" || got[0].Cursor != 1 || got[0].SelLen != 1 {
		t.Errorf("preedit = %+v", got[0])
	}
	emit(t, daemon, "CommitString", "中文")
	got = waitEvents(t, c, 2)
	if got[0].Kind != KindPreedit || got[0].Text != "" ||
		got[1].Kind != KindCommit || got[1].Text != "中文" {
		t.Errorf("events = %+v, want a clear and the commit", got)
	}
}

func TestBusIBusWins(t *testing.T) {
	addr := privateBus(t)
	startFcitx(t, addr)
	startIBus(t, addr)

	c := newReady(t)
	if c.lost() {
		t.Fatal("no session")
	}
	defer c.Close()
	if c.sess.proto != protoIBus {
		t.Errorf("proto = %d, want IBus", c.sess.proto)
	}
}

const fakeClassicPath = dbus.ObjectPath("/inputcontext_1")

// startClassic serves the parts of fcitx 4's classic interface the client calls,
// under each of names (#1661).
func startClassic(t *testing.T, addr string, names ...string) *dbus.Conn {
	t.Helper()
	conn := ownName(t, addr, names[0])
	for _, name := range names[1:] {
		if _, err := conn.RequestName(name, dbus.NameFlagDoNotQueue); err != nil {
			t.Fatal(err)
		}
	}
	export(t, conn, pathFcitxClassic, fcitxClassicIM, map[string]any{
		"CreateICv3": func(string, int32) (
			int32, bool, uint32, uint32, uint32, uint32, *dbus.Error,
		) {
			return 1, false, 0, 0, 0, 0, nil
		},
	})
	ok := func() *dbus.Error { return nil }
	export(t, conn, fakeClassicPath, fcitxClassicContext, map[string]any{
		"SetCapacity": func(uint32) *dbus.Error { return nil },
		"ProcessKeyEvent": func(_, _, _ uint32, _ int32, _ uint32) (int32, *dbus.Error) {
			return 1, nil
		},
		"SetCursorRect": func(_, _, _, _ int32) *dbus.Error { return nil },
		"FocusIn":       ok,
		"FocusOut":      ok,
		"Reset":         ok,
		"DestroyIC":     ok,
	})
	return conn
}

func emitClassic(t *testing.T, conn *dbus.Conn, name string, args ...any) {
	t.Helper()
	if err := conn.Emit(fakeClassicPath, fcitxClassicContext+"."+name, args...); err != nil {
		t.Fatal(err)
	}
}

// newBusClient connects through discovery and checks the protocol it chose.
func newBusClient(t *testing.T, want protocol) *Client {
	t.Helper()
	c := newReady(t)
	if c.lost() {
		t.Fatal("no session")
	}
	t.Cleanup(c.Close)
	if c.sess.proto != want {
		t.Fatalf("proto = %d, want %d", c.sess.proto, want)
	}
	return c
}

func TestBusFcitxClassicAlone(t *testing.T) {
	addr := privateBus(t)
	daemon := startClassic(t, addr, nameFcitxClassic+"-0")

	c := newBusClient(t, protoFcitxClassic)
	c.FocusIn()
	if !c.ProcessKey('a', 30, 0, 0) {
		t.Error("press not consumed")
	}
	emitClassic(t, daemon, "CommitString", "中文")
	got := waitEvents(t, c, 2)
	if got[1].Kind != KindCommit || got[1].Text != "中文" {
		t.Errorf("events = %+v, want a clear and the commit", got)
	}
}

// A daemon that has only the plain name is still found.
func TestBusFcitxClassicPlainName(t *testing.T) {
	addr := privateBus(t)
	startClassic(t, addr, nameFcitxClassic)
	newBusClient(t, protoFcitxClassic)
}

func TestBusFcitxPortalWinsOverClassic(t *testing.T) {
	addr := privateBus(t)
	startClassic(t, addr, nameFcitxClassic+"-0", nameFcitxClassic)
	startFcitx(t, addr)
	newBusClient(t, protoFcitx)
}

// With two displays, the plain name belongs to the daemon that started first.
func TestBusFcitxClassicOwnDisplay(t *testing.T) {
	addr := privateBus(t)
	startClassic(t, addr, nameFcitxClassic+"-0", nameFcitxClassic)
	ours := startClassic(t, addr, nameFcitxClassic+"-1")
	t.Setenv("DISPLAY", ":1")

	c := newBusClient(t, protoFcitxClassic)
	obj, ok := c.sess.ctx.(*dbus.Object)
	if !ok || obj.Destination() != ours.Names()[0] {
		t.Errorf("destination = %v, want %s", c.sess.ctx, ours.Names()[0])
	}
}

// fcitx 4 restarts its context numbers, so a new daemon reuses the old path.
// Its signals must not reach the old session, and the next key must redial.
func TestBusFcitxRestart(t *testing.T) {
	t.Run("portal", func(t *testing.T) {
		testFcitxRestart(t, nameFcitx, startFcitx, emit)
	})
	t.Run("classic", func(t *testing.T) {
		testFcitxRestart(t, nameFcitxClassic+"-0", func(t *testing.T, addr string) *dbus.Conn {
			return startClassic(t, addr, nameFcitxClassic+"-0")
		}, emitClassic)
	})
}

func testFcitxRestart(
	t *testing.T, name string,
	start func(*testing.T, string) *dbus.Conn,
	send func(*testing.T, *dbus.Conn, string, ...any),
) {
	addr := privateBus(t)
	first := start(t, addr)

	c := newReady(t)
	if c.lost() {
		t.Fatal("no session")
	}
	defer c.Close()
	c.FocusIn()
	old := c.sess
	_ = first.Close()
	// The bus drops the name after it sees the close.
	deadline := time.Now().Add(5 * time.Second)
	probe := dialPrivate(addr)
	defer func() { _ = probe.Close() }()
	for {
		var has bool
		if err := probe.BusObject().Call("org.freedesktop.DBus.NameHasOwner", 0,
			name).Store(&has); err == nil && !has {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("old daemon kept its name")
		}
		time.Sleep(10 * time.Millisecond)
	}
	second := start(t, addr)

	send(t, second, "CommitString", "stray")
	time.Sleep(200 * time.Millisecond)
	if got := c.Drain(nil); len(got) != 0 {
		t.Errorf("new daemon's signal reached the old session: %+v", got)
	}

	c.ProcessKey('a', 30, 0, 0)
	if !old.lost.Load() {
		t.Fatal("a key after the restart did not lose the session")
	}
	for c.sess == old || c.lost() {
		if time.Now().After(deadline) {
			t.Fatal("client did not reconnect")
		}
		c.ProcessKey('a', 30, 0, 0)
		time.Sleep(20 * time.Millisecond)
	}
	if !c.ProcessKey('a', 30, 0, 0) {
		t.Error("press on the new session not consumed")
	}
}
