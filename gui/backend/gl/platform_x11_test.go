//go:build linux && !js && !android

package gl

import (
	"math"
	"os"
	"testing"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// The physical window side must stay inside what CreateWindow takes. A
// plain uint16 conversion wraps 9000 x 8 = 72000 to 6464, and 65536 to
// 0 (#984).
func TestX11ExtentClamps(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		logical int32
		scale   float32
		want    int32
	}{
		{"one", 800, 1, 800},
		{"two", 800, 2, 1600},
		{"fraction truncates", 101, 1.5, 151},
		{"past uint16 clamps", 9000, 8, x11MaxExtent},
		{"exact wrap to zero clamps", 8192, 8, x11MaxExtent},
		{"past int32 clamps", math.MaxInt32, 8, x11MaxExtent},
		{"tiny raises to one", 1, 0.25, 1},
		{"zero raises to one", 0, 2, 1},
		{"NaN raises to one", 800, float32(math.NaN()), 1},
	}
	for _, tt := range tests {
		if got := x11Extent(tt.logical, tt.scale); got != tt.want {
			t.Errorf("%s: x11Extent(%d, %v) = %d, want %d",
				tt.name, tt.logical, tt.scale, got, tt.want)
		}
	}
}

// createTestX11Window opens an X11 connection and creates a 1x1 InputOnly
// window for opt-in integration tests. Callers own destroying win and closing
// conn.
func createTestX11Window(t *testing.T) (*xgb.Conn, xproto.Window) {
	t.Helper()
	conn, err := xgb.NewConn()
	if err != nil {
		t.Skipf("x11 connect: %v", err)
	}
	root := xproto.Setup(conn).DefaultScreen(conn).Root
	wid, err := conn.NewId()
	if err != nil {
		conn.Close()
		t.Fatalf("new id: %v", err)
	}
	win := xproto.Window(wid)
	xproto.CreateWindow(conn, 0, win, root, 0, 0, 1, 1, 0,
		xproto.WindowClassInputOnly, 0, 0, nil)
	return conn, win
}

// openTestX11Window gates an X11 integration test on GOGUI_X11_IT=1 and
// DISPLAY, creates a scratch InputOnly window, and cleans both up on exit.
func openTestX11Window(t *testing.T) (*xgb.Conn, xproto.Window) {
	t.Helper()
	if os.Getenv("GOGUI_X11_IT") == "" {
		t.Skip("set GOGUI_X11_IT=1 to run X11 integration tests")
	}
	if os.Getenv("DISPLAY") == "" {
		t.Skip("no DISPLAY")
	}
	conn, win := createTestX11Window(t)
	t.Cleanup(func() {
		xproto.DestroyWindow(conn, win)
		conn.Close()
	})
	return conn, win
}
