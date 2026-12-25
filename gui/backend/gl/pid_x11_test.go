//go:build linux && !js && !android

package gl

import (
	"encoding/binary"
	"math"
	"os"
	"testing"

	"github.com/jezek/xgb/xproto"
)

func TestEncodePID(t *testing.T) {
	t.Parallel()

	for _, bad := range []int{0, -1, -42} {
		if _, ok := encodePID(bad); ok {
			t.Errorf("encodePID(%d) succeeded, want rejection", bad)
		}
	}
	tooLarge64 := uint64(math.MaxUint32) + 1
	if uint64(math.MaxInt) > math.MaxUint32 {
		tooLarge := int(tooLarge64)
		if _, ok := encodePID(tooLarge); ok {
			t.Errorf("encodePID(%d) succeeded, want rejection", tooLarge)
		}
	}

	for _, pid := range []int{1, 12345, os.Getpid()} {
		buf, ok := encodePID(pid)
		if !ok {
			t.Fatalf("encodePID(%d) failed", pid)
		}
		if got := binary.LittleEndian.Uint32(buf[:]); got != uint32(pid) {
			t.Errorf("encodePID(%d) decoded to %d, want %d", pid, got, pid)
		}
	}

	// The wire bytes must be little-endian regardless of host order.
	wire, ok := encodePID(12345)
	if !ok || wire != [4]byte{0x39, 0x30, 0x00, 0x00} {
		t.Errorf("encodePID(12345) = % x, %v; want 39 30 00 00, true", wire, ok)
	}
}

func TestSetWindowPIDGuards(t *testing.T) {
	t.Parallel()
	setWindowPID(nil, 1)
	setWindowPID(nil, 0)
	setWindowPIDAndHost(nil, 1, 0, []byte{1, 0, 0, 0}, "host")
	setWindowPIDAndHost(nil, 1, 1, []byte{1, 0}, "host")
	setWindowPIDAndHost(nil, 1, 1, []byte{1, 0, 0, 0}, "")
}

// TestSetWindowPID writes _NET_WM_PID and WM_CLIENT_MACHINE onto a test window
// and reads both properties back. Opt-in for the same reason as
// TestSetWindowTitleUTF8 (extra X connections alongside the GL smoke test can
// trip a Mesa/Xlib crash). Run with:
//
//	GOGUI_X11_IT=1 go test -run TestSetWindowPID ./gui/backend/gl/
func TestSetWindowPID(t *testing.T) {
	conn, win := openTestX11Window(t)

	setWindowPID(conn, win)

	pidAtom := internAtom(conn, netWMPIDProp)
	if pidAtom == 0 {
		t.Fatalf("internAtom(%q) = 0", netWMPIDProp)
	}
	pidReply, err := xproto.GetProperty(conn, false, win, pidAtom,
		xproto.GetPropertyTypeAny, 0, 4).Reply()
	if err != nil {
		t.Fatalf("%s: get property: %v", netWMPIDProp, err)
	}
	if pidReply.Type != xproto.AtomCardinal || pidReply.Format != 32 || len(pidReply.Value) != 4 {
		t.Fatalf("%s: type=%d format=%d len=%d, want CARDINAL(%d)/32/4",
			netWMPIDProp, pidReply.Type, pidReply.Format, len(pidReply.Value), xproto.AtomCardinal)
	}
	wantPID := uint32(os.Getpid())
	if gotPID := binary.LittleEndian.Uint32(pidReply.Value); gotPID != wantPID {
		t.Errorf("%s = %d, want %d", netWMPIDProp, gotPID, wantPID)
	}

	wantHost, err := os.Hostname()
	if err != nil || wantHost == "" {
		t.Skipf("no hostname: %v", err)
	}
	hostReply, err := xproto.GetProperty(conn, false, win, xproto.AtomWmClientMachine,
		xproto.GetPropertyTypeAny, 0, 1024).Reply()
	if err != nil {
		t.Fatalf("WM_CLIENT_MACHINE: get property: %v", err)
	}
	if hostReply.Type != xproto.AtomString || hostReply.Format != 8 {
		t.Fatalf("WM_CLIENT_MACHINE: type=%d format=%d, want STRING(%d)/8",
			hostReply.Type, hostReply.Format, xproto.AtomString)
	}
	if gotHost := string(hostReply.Value); gotHost != wantHost {
		t.Errorf("WM_CLIENT_MACHINE = %q, want %q", gotHost, wantHost)
	}
}
