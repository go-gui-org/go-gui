//go:build windows && !js

package gl

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// Live tests of the size an opaque frameless window starts with (#1424). Its
// first WM_NCCALCSIZE comes inside CreateWindowExW, where DefWindowProc gives
// a WS_THICKFRAME window its resize border. Without the frame fit the window
// started as client plus border, and the first frame change (a maximize, a
// minimize) made the client area the whole window.

// framelessCase is one window to open. roundTrip also checks the size after a
// maximize and restore. The narrow window skips that: the restore goes through
// WM_WINDOWPOSCHANGING, where the system holds a WS_THICKFRAME window to its
// minimum track size.
type framelessCase struct {
	name          string
	fixed         bool
	width, height int
	roundTrip     bool
}

var framelessCases = []framelessCase{
	{"resizable", false, 240, 160, true},
	{"fixed", true, 240, 160, true},
	{"narrow", false, 8, 80, false},
}

func framelessCfg(c framelessCase) gui.WindowCfg {
	return gui.WindowCfg{Width: c.width, Height: c.height,
		Decorations: gui.DecorationNone, FixedSize: c.fixed,
		OnInit: func(w *gui.Window) { w.SetView(softWin32View) }}
}

// assertFramelessStart checks b as New left it: the client area is the whole
// window, at the size asked for, and the backend holds that size. Then, for a
// roundTrip case, a maximize and restore must not change it.
func assertFramelessStart(t *testing.T, b *Backend, c framelessCase) {
	t.Helper()
	ew, eh := clientExtent(c.width, b.dpiScale), clientExtent(c.height, b.dpiScale)
	check := func(when string) {
		t.Helper()
		ww, wh, cw, ch := windowAndClient(b.plat.hwnd)
		if ww != ew || wh != eh || cw != ew || ch != eh {
			t.Fatalf("%s: window %dx%d, client %dx%d; want both %dx%d",
				when, ww, wh, cw, ch, ew, eh)
		}
	}
	check("at start")
	if b.physW != ew || b.physH != eh {
		t.Fatalf("backend size %dx%d, want %dx%d", b.physW, b.physH, ew, eh)
	}
	if !c.roundTrip {
		return
	}
	pShowWindow.Call(b.plat.hwnd, swMaximize)
	if ww, wh, cw, ch := windowAndClient(b.plat.hwnd); ww != cw || wh != ch {
		t.Fatalf("maximized: window %dx%d, client %dx%d; want equal", ww, wh, cw, ch)
	}
	pShowWindow.Call(b.plat.hwnd, swRestore)
	check("restored")
}

// TestRouteMessageBeforeRun: before a run loop takes the window, only a
// frameless window's full WM_NCCALCSIZE is answered. The frame fit in
// openWin32Window depends on it, for a layered window and every other
// frameless one. It needs no window, so it runs without a desktop session.
func TestRouteMessageBeforeRun(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name        string
		frameless   bool
		msg, wparam uintptr
		handled     bool
	}{
		{"frameless", true, wmNcCalcSize, 1, true},
		{"frameless, rect only", true, wmNcCalcSize, 0, false},
		{"frameless, other message", true, wmGetMinMaxInfo, 1, false},
		{"decorated", false, wmNcCalcSize, 1, false},
	} {
		b := &Backend{}
		b.plat.frameless = c.frameless
		res, handled := b.routeMessage(c.msg, c.wparam, 0)
		if handled != c.handled || res != 0 {
			t.Errorf("%s: (%d, %v), want (0, %v)", c.name, res, handled, c.handled)
		}
	}
}

// TestSoftWin32FramelessStartSize: an opaque frameless soft window.
func TestSoftWin32FramelessStartSize(t *testing.T) {
	for _, c := range framelessCases {
		t.Run(c.name, func(t *testing.T) {
			b, _ := newSoftWin32Test(t, framelessCfg(c))
			if b.plat.layered {
				t.Fatal("an opaque window is layered")
			}
			assertFramelessStart(t, b, c)
		})
	}
}

// TestGLWin32FramelessStartSize: the same on GL, which routes the early
// messages the same way. It is the window of the report.
func TestGLWin32FramelessStartSize(t *testing.T) {
	for _, c := range framelessCases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("GOGUI_RENDERER", "gl")
			w := newBackendTestWindow(t, framelessCfg(c))
			b, err := New(w)
			if err != nil {
				// No GL context on this runner: a skip, which
				// glrendertest turns into a failure.
				softWin32Skip(t, "no GL window: %v", err)
			}
			t.Cleanup(b.Destroy)
			if b.plat.softMode {
				t.Fatal("GOGUI_RENDERER=gl opened a soft window")
			}
			b.plat.w = w
			w.Config.OnInit(w)
			assertFramelessStart(t, b, c)
		})
	}
}
