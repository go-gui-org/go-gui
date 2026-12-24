//go:build linux

package ibus

// How an input method is found. Split out of ibus_linux.go, which holds the
// client and its input-context calls.

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/godbus/dbus/v5"

	"github.com/go-gui-org/go-gui/gui/backend/internal/sessionbus"
)

// connect finds an input method and returns a private connection to it
// along with the bus name to address and the protocol it speaks. The
// connection is always private so Close cannot disturb the shared session
// bus used by atspi and sni.
//
// IBus is tried first. fcitx's own interfaces come last, for fcitx 4, which
// owns no IBus name: the portal one (#1646), then the classic one for a fcitx 4
// without the portal module (#1661).
func connect() (*dbus.Conn, string, protocol) {
	if addr := os.Getenv("IBUS_ADDRESS"); addr != "" {
		if conn := dialPrivate(addr); conn != nil {
			return conn, nameDirect, protoIBus
		}
	}
	if addr := socketAddress(); addr != "" {
		if conn := dialPrivate(addr); conn != nil {
			return conn, nameDirect, protoIBus
		}
	}
	// fcitx5 owns org.freedesktop.IBus on the session bus; the portal
	// name is what a sandboxed session sees.
	conn, err := sessionbus.Open(context.Background(), setupTimeout)
	if err != nil {
		return nil, "", protoIBus
	}
	// One deadline for all the name lookups.
	ctx, cancel := context.WithTimeout(context.Background(), setupTimeout)
	defer cancel()
	for _, name := range []string{nameDirect, namePortal} {
		var has bool
		if e := conn.BusObject().CallWithContext(ctx,
			"org.freedesktop.DBus.NameHasOwner", 0, name,
		).Store(&has); e == nil && has {
			return conn, name, protoIBus
		}
	}
	// fcitx is addressed by the owner's unique name, not the well-known one.
	// fcitx 4 broadcasts its signals and restarts its context numbers at
	// each start. With the unique name, the match rule rejects a new
	// daemon's signals on the reused path, and calls fail with
	// ServiceUnknown, which redials.
	if owner := nameOwner(ctx, conn, nameFcitx); owner != "" {
		return conn, owner, protoFcitx
	}
	// The name of this display's daemon first: the plain name belongs to
	// whichever daemon on the bus started first.
	for _, name := range []string{
		nameFcitxClassic + "-" + strconv.Itoa(displayNumber()),
		nameFcitxClassic,
	} {
		if owner := nameOwner(ctx, conn, name); owner != "" {
			return conn, owner, protoFcitxClassic
		}
	}
	_ = conn.Close()
	return nil, "", protoIBus
}

// nameOwner returns the unique name of the connection that owns name, or "".
func nameOwner(ctx context.Context, conn *dbus.Conn, name string) string {
	var owner string
	if err := conn.BusObject().CallWithContext(ctx,
		"org.freedesktop.DBus.GetNameOwner", 0, name,
	).Store(&owner); err != nil {
		return ""
	}
	return owner
}

// displayNumber returns the X display number in DISPLAY, or 0, the way fcitx
// reads it for its own bus name.
func displayNumber() int {
	disp := os.Getenv("DISPLAY")
	// The first colon, as fcitx does.
	_, rest, found := strings.Cut(disp, ":")
	if !found {
		return 0
	}
	num, _, _ := strings.Cut(rest, ".")
	n, err := strconv.Atoi(num)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func dialPrivate(addr string) *dbus.Conn {
	conn, err := sessionbus.Dial(context.Background(), addr, setupTimeout)
	if err != nil {
		return nil
	}
	return conn
}

// socketAddress reads the address ibus-daemon publishes under the user
// config directory. The file outlives the daemon, so the recorded pid
// is checked before its address is trusted.
func socketAddress() string {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(home, ".config")
	}
	dir = filepath.Join(dir, "ibus", "bus")

	id := machineID()
	if id == "" {
		return ""
	}
	// The exact name encodes the display, which is reconstructed the
	// same way ibus does it. Globbing covers the cases where that
	// reconstruction disagrees (a renamed host, IBUS_DISPLAY set for
	// the daemon but not for us).
	// These are ibus socket filenames, not widget IDs.
	names := []string{id + "-" + displaySuffix()} // ergonomics-audit:not-an-id
	pattern := id + "-*"                          // ergonomics-audit:not-an-id
	if matches, err := filepath.Glob(filepath.Join(dir, pattern)); err == nil {
		for _, m := range matches {
			names = append(names, filepath.Base(m))
		}
	}
	for _, name := range names {
		if addr := readSocketFile(filepath.Join(dir, name)); addr != "" {
			return addr
		}
	}
	return ""
}

func readSocketFile(path string) string {
	// #nosec G304 — path is the caller's own ibus config dir joined with
	// a name that came from globbing that same dir; no external input.
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var addr string
	alive := false
	for line := range strings.SplitSeq(string(data), "\n") {
		switch key, val, _ := strings.Cut(strings.TrimSpace(line), "="); key {
		case "IBUS_ADDRESS":
			addr = val
		case "IBUS_DAEMON_PID":
			pid, err2 := strconv.Atoi(val)
			alive = err2 == nil && pid > 0 && syscall.Kill(pid, 0) == nil
		}
	}
	if !alive {
		return ""
	}
	return addr
}

func machineID() string {
	for _, p := range []string{"/etc/machine-id", "/var/lib/dbus/machine-id"} {
		// #nosec G304 — p iterates two compile-time constants.
		if data, err := os.ReadFile(p); err == nil {
			if id := strings.TrimSpace(string(data)); id != "" {
				return id
			}
		}
	}
	return ""
}

// displaySuffix rebuilds the "<host>-<number>" part of the socket file
// name from DISPLAY, matching ibus_get_socket_path.
func displaySuffix() string {
	disp := os.Getenv("IBUS_DISPLAY")
	if disp == "" {
		disp = os.Getenv("DISPLAY")
	}
	host, rest, found := strings.Cut(disp, ":")
	if !found {
		return "unix-0"
	}
	if host == "" {
		host = "unix"
	}
	num, _, _ := strings.Cut(rest, ".")
	if num == "" {
		num = "0"
	}
	return host + "-" + num
}
