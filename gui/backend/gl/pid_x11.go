//go:build linux && !js && !android

package gl

import (
	"encoding/binary"
	"math"
	"os"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// netWMPIDProp is the EWMH property that publishes the owning process ID
// on a top-level X11 window.
const netWMPIDProp = "_NET_WM_PID"

// encodePID formats pid as a single 32-bit CARDINAL in the wire byte order
// xgb negotiates (it always sends the LSBFirst setup request, so property
// data is little-endian regardless of the client's native order). It reports
// ok false when pid does not fit in a positive uint32.
func encodePID(pid int) ([4]byte, bool) {
	var buf [4]byte
	if pid <= 0 || uint64(pid) > math.MaxUint32 {
		return buf, false
	}
	binary.LittleEndian.PutUint32(buf[:], uint32(pid))
	return buf, true
}

// setWindowPID publishes WM_CLIENT_MACHINE and _NET_WM_PID on win so window
// managers, wmctrl, and other desktop tools can identify the owning host and
// process.
func setWindowPID(conn *xgb.Conn, win xproto.Window) {
	if conn == nil || win == 0 {
		return
	}
	host, err := os.Hostname()
	if err != nil || host == "" {
		return
	}
	pidBuf, ok := encodePID(os.Getpid())
	if !ok {
		return
	}
	setWindowPIDAndHost(conn, win, internAtom(conn, netWMPIDProp), pidBuf[:], host)
}

func setWindowPIDAndHost(conn *xgb.Conn, win xproto.Window, pidAtom xproto.Atom, pidBuf []byte, host string) {
	if pidAtom == 0 || len(pidBuf) != 4 || host == "" {
		return
	}
	// EWMH requires WM_CLIENT_MACHINE whenever _NET_WM_PID is set, so write
	// it first and a window manager never mistakes a remote client's PID for
	// a local one.
	// The host write is checked: if the server rejects it, skip the PID so
	// the pair never appears half-written.
	if err := xproto.ChangePropertyChecked(conn, xproto.PropModeReplace, win,
		xproto.AtomWmClientMachine, xproto.AtomString, 8, uint32(len(host)), []byte(host)).Check(); err != nil {
		return
	}
	xproto.ChangeProperty(conn, xproto.PropModeReplace, win,
		pidAtom, xproto.AtomCardinal, 32, 1, pidBuf)
}
