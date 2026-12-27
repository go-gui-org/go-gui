//go:build linux && !js && !android

package gl

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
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

	img := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	img.SetNRGBA(0, 0, color.NRGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xFF})
	img.SetNRGBA(1, 0, color.NRGBA{R: 0x44, G: 0x55, B: 0x66, A: 0xFF})
	var iconPNG bytes.Buffer
	if err := png.Encode(&iconPNG, img); err != nil {
		t.Fatalf("encode test icon: %v", err)
	}

	setWindowIcon(conn, win, gui.WindowCfg{IconPNG: iconPNG.Bytes()})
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
	wantIcon := []byte{
		0x02, 0x00, 0x00, 0x00, // width = 2
		0x01, 0x00, 0x00, 0x00, // height = 1
		0x33, 0x22, 0x11, 0xFF, // (0,0): ARGB 0xFF112233
		0x66, 0x55, 0x44, 0xFF, // (1,0): ARGB 0xFF445566
	}
	if !bytes.Equal(icon, wantIcon) {
		t.Errorf("_NET_WM_ICON = % x, want % x", icon, wantIcon)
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
