//go:build linux

package ibus

import (
	"os"
	"os/exec"
	"sync/atomic"
	"testing"
	"time"
)

// Integration tests against the input method actually running on this
// machine. Gated like the X11 and clipboard tests: a build machine has
// no ibus-daemon, and a developer machine's engine list is unknown.
func requireIBus(t *testing.T) *Client {
	t.Helper()
	if os.Getenv("GOGUI_IBUS_IT") != "1" {
		t.Skip("set GOGUI_IBUS_IT=1 to run the live input-method tests")
	}
	c := New("go-gui-test", nil)
	if c == nil {
		t.Fatal("New: no input method reachable")
	}
	t.Cleanup(c.Close)
	return c
}

func TestLiveConnect(t *testing.T) {
	c := requireIBus(t)
	if c.lost() {
		t.Fatal("client latched off during setup")
	}
}

// A round trip through the daemon: focus the context, offer a key, and
// confirm the transport survived. Whether the key is consumed depends
// on the engine the user has active, so only the transport is asserted.
func TestLiveProcessKey(t *testing.T) {
	c := requireIBus(t)
	c.FocusIn()
	c.SetCursorLocation(100, 200, 2, 20)

	const xkA, evdevA = 0x61, 30
	consumed := c.ProcessKey(xkA, evdevA, 0, 0)
	c.ProcessKeyRelease(xkA, evdevA, 0, 0)
	t.Logf("engine consumed 'a': %v", consumed)

	if c.lost() {
		t.Fatal("client latched off: the daemon rejected a call")
	}
	c.FocusOut()
	if c.lost() {
		t.Fatal("client latched off during FocusOut")
	}
}

// Signals have to reach the queue and fire the wake callback. Only runs
// meaningfully with a composing engine selected; with a latin engine
// nothing is produced and the test reports that rather than failing.
func TestLiveSignals(t *testing.T) {
	if os.Getenv("GOGUI_IBUS_IT") != "1" {
		t.Skip("set GOGUI_IBUS_IT=1 to run the live input-method tests")
	}
	var wakes atomic.Int32
	c := New("go-gui-test", func() { wakes.Add(1) })
	if c == nil {
		t.Fatal("New: no input method reachable")
	}
	defer c.Close()

	c.FocusIn()
	// "nihon" on a kana engine composes; on a latin engine it does not.
	for _, k := range []struct{ keyval, code uint32 }{
		{'n', 49}, {'i', 23}, {'h', 35}, {'o', 24}, {'n', 49},
	} {
		c.ProcessKey(k.keyval, k.code, 0, 0)
		c.ProcessKeyRelease(k.keyval, k.code, 0, 0)
	}
	time.Sleep(200 * time.Millisecond)

	evs := c.Drain(nil)
	if len(evs) == 0 {
		t.Skip("no composition: the active engine is not a composing one")
	}
	for _, e := range evs {
		t.Logf("kind=%d text=%q cursor=%d", e.Kind, e.Text, e.Cursor)
	}
	if wakes.Load() == 0 {
		t.Error("events were queued but wake was never called")
	}
	c.FocusOut()
}

// The #1560 scenario against the real daemon: restart it under a live
// client and confirm the client comes back. It restarts the input method
// the developer is typing with, so it needs its own opt-in on top of
// GOGUI_IBUS_IT.
func TestLiveReconnectAfterRestart(t *testing.T) {
	if os.Getenv("GOGUI_IBUS_RESTART_IT") != "1" {
		t.Skip("set GOGUI_IBUS_RESTART_IT=1 to restart ibus-daemon under a live client")
	}
	c := requireIBus(t)
	if _, err := exec.LookPath("ibus"); err != nil {
		t.Skip("no ibus command to restart the daemon with")
	}
	c.FocusIn()
	c.SetCursorLocation(100, 200, 2, 20)
	old := c.sess

	if out, err := exec.Command("ibus", "restart").CombinedOutput(); err != nil {
		t.Fatalf("ibus restart: %v: %s", err, out)
	}
	// On the private socket the old reader sees the connection close. On
	// the session bus nothing closes, and only a press's reply (a
	// context-gone error) shows the loss: FocusIn and the release are
	// fire-and-forget. So each pass presses a key, as typing in the app
	// would, and FocusIn redials once the daemon is back.
	const xkA, evdevA = 0x61, 30
	deadline := time.Now().Add(20 * time.Second)
	for c.sess == old || c.lost() {
		if time.Now().After(deadline) {
			t.Fatal("client did not reconnect after ibus restart")
		}
		time.Sleep(100 * time.Millisecond)
		c.ProcessKey(xkA, evdevA, 0, 0)
		c.ProcessKeyRelease(xkA, evdevA, 0, 0)
		c.FocusIn()
		c.Drain(nil)
	}
	t.Logf("engine consumed 'a' after reconnect: %v", c.ProcessKey(xkA, evdevA, 0, 0))
	c.ProcessKeyRelease(xkA, evdevA, 0, 0)
	if c.lost() {
		t.Fatal("reconnected session lost on its first key")
	}
	c.FocusOut()
}

// The #1570 scenario against the real daemon: stop it, create the client
// with nothing reachable, start it again and confirm input works. It
// stops the input method the developer is typing with, so it needs the
// same opt-in as the restart test above; the daemon is started again on
// the way out, even on failure.
func TestLivePickupAfterStart(t *testing.T) {
	if os.Getenv("GOGUI_IBUS_RESTART_IT") != "1" {
		t.Skip("set GOGUI_IBUS_RESTART_IT=1 to stop ibus-daemon with no client yet")
	}
	if _, err := exec.LookPath("ibus"); err != nil {
		t.Skip("no ibus command to stop the daemon with")
	}
	if _, err := exec.LookPath("ibus-daemon"); err != nil {
		t.Skip("no ibus-daemon command to start the daemon with")
	}
	// A failure here only means there was nothing to stop — which is the
	// state the test wants — so log it and continue. If a daemon is in
	// fact still running, New below returns a live client and the test
	// skips instead of testing nothing.
	if out, err := exec.Command("ibus", "exit").CombinedOutput(); err != nil {
		t.Logf("ibus exit: %v: %s", err, out)
	}
	t.Cleanup(func() {
		if out, err := exec.Command("ibus-daemon", "--daemonize", "--replace").CombinedOutput(); err != nil {
			t.Logf("ibus-daemon start on cleanup: %v: %s", err, out)
		}
	})

	c := New("go-gui-test", nil)
	if c == nil {
		t.Fatal("New with the daemon stopped gave nil; want a lost client that redials")
	}
	t.Cleanup(c.Close)
	if !c.lost() {
		t.Skip("the daemon respawned before New ran: nothing to pick up")
	}

	if out, err := exec.Command("ibus-daemon", "--daemonize", "--replace").CombinedOutput(); err != nil {
		t.Fatalf("ibus-daemon start: %v: %s", err, out)
	}
	// Each pass presses a key, as typing in the app would, and FocusIn
	// redials until the daemon answers.
	const xkA, evdevA = 0x61, 30
	deadline := time.Now().Add(20 * time.Second)
	for c.lost() {
		if time.Now().After(deadline) {
			t.Fatal("client did not pick up the started daemon")
		}
		time.Sleep(100 * time.Millisecond)
		c.FocusIn()
		c.ProcessKey(xkA, evdevA, 0, 0)
		c.ProcessKeyRelease(xkA, evdevA, 0, 0)
		c.Drain(nil)
	}
	t.Logf("engine consumed 'a' after pickup: %v", c.ProcessKey(xkA, evdevA, 0, 0))
	c.ProcessKeyRelease(xkA, evdevA, 0, 0)
	if c.lost() {
		t.Fatal("picked-up session lost on its first key")
	}
	c.FocusOut()
}
