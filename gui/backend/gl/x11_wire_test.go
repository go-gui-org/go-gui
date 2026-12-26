//go:build linux && !js && !android

package gl

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/jezek/xgb/xproto"
)

func TestEncodeCardinals(t *testing.T) {
	t.Parallel()

	if got := encodeCardinals(nil); len(got) != 0 {
		t.Errorf("encodeCardinals(nil) = % x, want empty", got)
	}
	if got := encodeCardinals([]uint32{0x01020304, 0xAABBCCDD}); !bytes.Equal(got, []byte{
		0x04, 0x03, 0x02, 0x01,
		0xDD, 0xCC, 0xBB, 0xAA,
	}) {
		t.Errorf("encodeCardinals = % x, want little-endian 04 03 02 01 dd cc bb aa", got)
	}
}

// TestX11PropertyWireBytes writes the three properties to a real window and
// checks the raw bytes the server stores, so the encoding is verified without
// a big-endian host. Opt-in like the other X11 integration tests:
//
//	GOGUI_X11_IT=1 go test -run TestX11PropertyWireBytes ./gui/backend/gl/
func TestX11PropertyWireBytes(t *testing.T) {
	conn, win := openTestX11Window(t)

	setWindowIcon(conn, win, gui.WindowCfg{})
	setNetWMWindowOpacity(conn, win, internAtom(conn, netWMOpacityProp), 0.5)
	setWindowDecorations(conn, win, gui.DecorationNone)

	read := func(name string) []byte {
		t.Helper()
		atom := internAtom(conn, name)
		if atom == 0 {
			t.Fatalf("internAtom(%q) = 0", name)
		}
		r, err := xproto.GetProperty(conn, false, win, atom,
			xproto.GetPropertyTypeAny, 0, 1<<20).Reply()
		if err != nil {
			t.Fatalf("%s: get property: %v", name, err)
		}
		if r.Format != 32 {
			t.Fatalf("%s: format = %d, want 32", name, r.Format)
		}
		return r.Value
	}

	icon := read("_NET_WM_ICON")
	if len(icon) < 8 || binary.LittleEndian.Uint32(icon[0:4]) == 0 {
		t.Errorf("_NET_WM_ICON = % x, want a little-endian width word followed by pixels", icon[:min(len(icon), 16)])
	}
	opacity := read(netWMOpacityProp)
	if got := binary.LittleEndian.Uint32(opacity); got != 0x80000000 {
		t.Errorf("%s = %08x, want 80000000", netWMOpacityProp, got)
	}
	hints := read("_MOTIF_WM_HINTS")
	want := []byte{2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	if !bytes.Equal(hints, want) {
		t.Errorf("_MOTIF_WM_HINTS = % x, want % x", hints, want)
	}
}
