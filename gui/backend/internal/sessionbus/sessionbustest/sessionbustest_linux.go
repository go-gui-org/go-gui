//go:build linux

// Package sessionbustest builds the broken and the private D-Bus buses that
// tests of the backend's D-Bus clients need.
package sessionbustest

import (
	"bufio"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// waitLimit bounds every wait of a test on the other side.
const waitLimit = 5 * time.Second

// SilentBus is a socket that accepts connections and never says a word, like
// a bus that hangs (#1664).
type SilentBus struct {
	// Addr is the D-Bus address of the socket.
	Addr     string
	accepted chan net.Conn
}

// Silent starts a SilentBus and makes it the session bus of the test.
func Silent(t *testing.T) *SilentBus {
	t.Helper()
	sock := filepath.Join(t.TempDir(), "bus")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	b := &SilentBus{Addr: "unix:path=" + sock, accepted: make(chan net.Conn, 16)}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			c, acceptErr := ln.Accept()
			if acceptErr != nil {
				return
			}
			select {
			case b.accepted <- c:
			default:
				_ = c.Close()
			}
		}
	}()
	t.Cleanup(func() {
		_ = ln.Close()
		<-done
		for {
			select {
			case c := <-b.accepted:
				_ = c.Close()
			default:
				return
			}
		}
	})
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", b.Addr)
	return b
}

// Accept returns the server end of the next connection.
func (b *SilentBus) Accept(t *testing.T) net.Conn {
	t.Helper()
	select {
	case c := <-b.accepted:
		t.Cleanup(func() { _ = c.Close() })
		return c
	case <-time.After(waitLimit):
		t.Fatal("no client connected to the silent bus")
		return nil
	}
}

// ExpectClosed fails the test unless the client closes c. The server end
// reads what the client sent, then EOF; a read that times out means the
// client still holds the connection open.
func ExpectClosed(t *testing.T, c net.Conn) {
	t.Helper()
	_ = c.SetReadDeadline(time.Now().Add(waitLimit))
	buf := make([]byte, 256)
	for {
		if _, err := c.Read(buf); err != nil {
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				t.Error("the client left the silent connection open")
			}
			return
		}
	}
}

// Daemon starts a dbus-daemon of the test's own, makes it the session bus and
// returns its address. It skips the test where dbus-daemon is missing.
func Daemon(t *testing.T) string {
	t.Helper()
	addr, _ := DaemonProcess(t)
	return addr
}

// DaemonProcess is Daemon, and also returns the daemon's process, which a test
// can stop to get a bus that hangs after the connect.
func DaemonProcess(t *testing.T) (string, *os.Process) {
	t.Helper()
	bin, err := exec.LookPath("dbus-daemon")
	if err != nil {
		t.Skip("dbus-daemon not installed")
	}
	// #nosec G204 -- bin is where LookPath found the constant name "dbus-daemon".
	cmd := exec.Command(bin, "--session", "--nofork", "--print-address")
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
	return addr, cmd.Process
}

// Within runs f and fails the test if it has not returned after limit.
func Within(t *testing.T, limit time.Duration, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(limit):
		t.Fatalf("%s did not return within %v", what, limit)
	}
}
