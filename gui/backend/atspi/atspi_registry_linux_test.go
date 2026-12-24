//go:build linux

package atspi

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/go-gui-org/go-gui/gui/backend/internal/sessionbus/sessionbustest"
)

const launcherPath = "/usr/libexec/at-spi-bus-launcher"

// The bridge registers with at-spi2-core's own registry, which rejects a call
// of the wrong signature (#1677). CI sets GOGUI_REQUIRE_ATSPI, so that a
// missing package fails there instead of skipping.
func TestRealRegistry(t *testing.T) {
	missing := func(what string, err error) {
		if os.Getenv("GOGUI_REQUIRE_ATSPI") != "" {
			t.Fatalf("%s is not installed: %v", what, err)
		}
		t.Skipf("%s is not installed", what)
	}
	if _, err := os.Stat(launcherPath); err != nil {
		missing("at-spi2-core", err)
	}
	xvfb, err := exec.LookPath("Xvfb")
	if err != nil {
		missing("Xvfb", err)
	}
	addr := sessionbustest.Daemon(t)
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	// The registry exits without a display, and the test's own keeps the
	// launcher from publishing the test's bus on the developer's.
	startXvfb(t, xvfb)
	launcher := exec.Command(launcherPath, "--launch-immediately")
	if err := launcher.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = launcher.Process.Signal(syscall.SIGTERM)
		_ = launcher.Wait()
	})
	session, err := dbus.Connect(addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	var a11yAddr string
	wait(t, "the accessibility bus", func() bool {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		return session.Object(busName, busPath).CallWithContext(ctx,
			busIface+".GetAddress", 0).Store(&a11yAddr) == nil && a11yAddr != ""
	})

	b := &Bridge{}
	t.Cleanup(b.Destroy)
	b.Sync(form(), len(form()), -1)
	b.Init(nil)
	var name string
	wait(t, "the registration", func() bool {
		b.mu.Lock()
		defer b.mu.Unlock()
		if b.failed {
			t.Fatal("the bridge did not register")
		}
		name = b.busName
		return b.conn != nil
	})

	client, err := dbus.Connect(a11yAddr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	wait(t, "the application on the desktop", func() bool {
		var apps []wireRef
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		err = client.Object(registryBus, wireRoot).CallWithContext(ctx,
			wireAcc+".GetChildren", 0).Store(&apps)
		for _, app := range apps {
			if app.Name == name {
				return true
			}
		}
		return false
	})
	wait(t, "the application Id", func() bool {
		b.mu.Lock()
		defer b.mu.Unlock()
		return b.appID >= 0 // the first application is number 0
	})
}

// startXvfb starts an X server on a free display and makes it DISPLAY.
func startXvfb(t *testing.T, bin string) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	// #nosec G204 -- bin is where LookPath found the constant name "Xvfb".
	cmd := exec.Command(bin, "-displayfd", "3", "-nolisten", "tcp")
	cmd.ExtraFiles = []*os.File{w}
	err = cmd.Start()
	_ = w.Close()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Signal(os.Interrupt)
		_ = cmd.Wait()
	})
	_ = r.SetReadDeadline(time.Now().Add(10 * time.Second))
	num, err := bufio.NewReader(r).ReadString('\n')
	if err != nil {
		t.Fatalf("Xvfb gave no display number: %v", err)
	}
	t.Setenv("DISPLAY", ":"+strings.TrimSpace(num))
}

func wait(t *testing.T, what string, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !done() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
