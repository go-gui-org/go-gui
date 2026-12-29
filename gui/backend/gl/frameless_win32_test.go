//go:build windows && !js

package gl

import (
	"bytes"
	"log"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/go-gui-org/go-glyph"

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

// TestSoftWin32FramelessActivateKeepsPixels: a focus change must leave the
// presented frame on screen (#1742). WS_THICKFRAME is in the style, so
// DefWindowProc's plain WM_NCACTIVATE paints a sizing frame over what is now
// client area, and it stays there until the next present.
func TestSoftWin32FramelessActivateKeepsPixels(t *testing.T) {
	cfg := softWin32Cfg()
	cfg.Decorations = gui.DecorationNone
	b, w := newSoftWin32Test(t, cfg)
	frame(b, w)
	want := renderReference(t, b, cfg)
	assertWindowShows(t, b, want, "after present")
	// No present between the messages and the read-back: one would cover
	// the frame and hide the fault.
	for _, c := range []struct {
		when   string
		active uintptr
	}{{"deactivated", 0}, {"activated", 1}} {
		pSendMessageW.Call(b.plat.hwnd, wmNcActivate, c.active, 0)
		assertWindowShows(t, b, want, c.when)
	}
}

// TestNcActivate: only a frameless window with an HWND answers WM_NCACTIVATE,
// before a run loop takes the window as well as after it.
func TestNcActivate(t *testing.T) {
	b, w := newSoftWin32Test(t, framelessCfg(framelessCases[0]))
	for _, run := range []*gui.Window{nil, w} {
		b.plat.w = run
		for _, active := range []uintptr{0, 1} {
			res, handled := b.routeMessage(wmNcActivate, active, 0)
			if !handled || res != 1 {
				t.Errorf("run loop %v, wparam %d: (%d, %v), want (1, true)",
					run != nil, active, res, handled)
			}
		}
	}

	decorated := &Backend{}
	decorated.plat.hwnd = b.plat.hwnd
	hidden := &Backend{}
	hidden.plat.hwnd = b.plat.hwnd
	hidden.plat.hiddenTitlebar = true
	noWindow := &Backend{}
	noWindow.plat.frameless = true
	for name, other := range map[string]*Backend{
		"decorated": decorated, "hidden title bar": hidden, "zero hwnd": noWindow,
	} {
		if _, handled := other.ncActivate(1); handled {
			t.Errorf("%s: handled, want fall-through to DefWindowProc", name)
		}
	}
}

// TestGLWin32OldIntelDropsThickFrame: on a driver that shifts the picture of a
// frameless window, the resizable one loses WS_THICKFRAME and still covers its
// whole window. Other drivers and decorated windows keep the style. The driver
// is faked, since CI has none that shifts.
func TestGLWin32OldIntelDropsThickFrame(t *testing.T) {
	for _, c := range []struct {
		name      string
		shifts    bool
		decorated bool
		wantThick bool
	}{
		{"old driver", true, false, false},
		{"other driver", false, false, true},
		{"old driver, decorated", true, true, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("GOGUI_RENDERER", "gl")
			prev := driverShiftsFramelessFunc
			driverShiftsFramelessFunc = func() bool { return c.shifts }
			t.Cleanup(func() { driverShiftsFramelessFunc = prev })
			size := framelessCases[0]
			cfg := framelessCfg(size)
			if c.decorated {
				cfg.Decorations = gui.DecorationDefault
			}
			w := newBackendTestWindow(t, cfg)
			b, err := New(w)
			if err != nil {
				softWin32Skip(t, "no GL window: %v", err)
			}
			t.Cleanup(b.Destroy)
			style, _, _ := pGetWindowLongPtrW.Call(b.plat.hwnd, gwlStyle)
			if got := style&wsThickFrame != 0; got != c.wantThick {
				t.Fatalf("WS_THICKFRAME %v, want %v", got, c.wantThick)
			}
			if !c.decorated {
				b.plat.w = w
				w.Config.OnInit(w)
				assertFramelessStart(t, b, size)
			}
		})
	}
}

// oldIntelMarker is in the log line a dropped WS_THICKFRAME gives.
const oldIntelMarker = "gl: old Intel driver:"

// lineHookWriter is an application's log writer that opens a window from the
// first write that carries oldIntelMarker.
type lineHookWriter struct {
	open  func()
	fired atomic.Bool
}

func (o *lineHookWriter) Write(p []byte) (int, error) {
	if bytes.Contains(p, []byte(oldIntelMarker)) && o.fired.CompareAndSwap(false, true) {
		o.open()
	}
	return len(p), nil
}

// TestGLWin32OldIntelLogAfterInit: the old-driver line is logged once the
// window's GL resources exist. A log writer is app code, and one that opens a
// window leaves that window's context current: logged any earlier, the first
// window would build its pipelines in the second window's context. The
// writer's window is one that drops the style too: a second line from it would
// block on the log mutex the writer is called under.
func TestGLWin32OldIntelLogAfterInit(t *testing.T) {
	t.Setenv("GOGUI_RENDERER", "gl")
	prevShifts := driverShiftsFramelessFunc
	driverShiftsFramelessFunc = func() bool { return true }
	prevLog := log.Writer()
	oldDriverLogged.Store(false)
	gui.DebugCategories(gui.DebugWindowDegraded)
	t.Cleanup(func() {
		driverShiftsFramelessFunc = prevShifts
		log.SetOutput(prevLog)
		gui.DebugCategories(0)
	})

	type result struct {
		firstErr, secondErr error
		opened, ownProgram  bool
	}
	done := make(chan result, 1)
	// New runs on its own goroutine, which also destroys both windows. If
	// the writer's New blocks, the goroutine never ends, so exitDeadlocked
	// ends the binary.
	go func() {
		var r result
		var second *Backend
		var secondWin *gui.Window
		log.SetOutput(&lineHookWriter{open: func() {
			r.opened = true
			secondWin = newBackendTestWindow(t, framelessCfg(framelessCases[0]))
			second, r.secondErr = New(secondWin)
		}})
		w := newBackendTestWindow(t, framelessCfg(framelessCases[0]))
		first, err := New(w)
		r.firstErr = err
		log.SetOutput(prevLog)
		if first != nil {
			first.plat.makeCurrent()
			r.ownProgram = glIsProgram(t, first.pipelines.solid.program)
			w.WindowCleanup()
			first.Destroy()
		}
		if second != nil {
			secondWin.WindowCleanup()
			second.Destroy()
		}
		done <- r
	}()
	var r result
	select {
	case r = <-done:
	case <-time.After(hookWindowTimeout):
		exitDeadlocked("TestGLWin32OldIntelLogAfterInit",
			"the window opened from the log writer during the first window's New")
	}

	if r.firstErr != nil {
		softWin32Skip(t, "no GL window: %v", r.firstErr)
	}
	if !r.opened {
		t.Fatalf("no %q line was logged", oldIntelMarker)
	}
	if r.secondErr != nil {
		t.Fatalf("New from the log writer: %v", r.secondErr)
	}
	if !r.ownProgram {
		t.Error("the first window's solid pipeline is not a program in its own " +
			"context: it was built in the writer's window")
	}
}

// glIsProgram reports whether id names a program in the current context.
func glIsProgram(t *testing.T, id uint32) bool {
	p := glProc("glIsProgram")
	if p == 0 {
		t.Error("no glIsProgram")
		return false
	}
	r, _, _ := syscall.SyscallN(p, uintptr(id))
	return byte(r) != 0
}

// TestGLWin32AttachAfterClearedContext: app code that runs while the GL
// resources are built (a log writer on a font warning) may change the current
// context. The attach makes the window's own current again, so its textures
// are not made somewhere else. The seam leaves no context current, where a GL
// call does nothing.
func TestGLWin32AttachAfterClearedContext(t *testing.T) {
	t.Setenv("GOGUI_RENDERER", "gl")
	prev := newTextSystemFunc
	newTextSystemFunc = func(d glyph.DrawBackend) (*glyph.TextSystem, error) {
		ts, err := prev(d)
		wglMakeCurrent(0, 0)
		return ts, err
	}
	t.Cleanup(func() { newTextSystemFunc = prev })
	w := newBackendTestWindow(t, fallbackCfg())
	b, err := New(w)
	if err != nil {
		softWin32Skip(t, "no GL window: %v", err)
	}
	t.Cleanup(b.Destroy)
	b.plat.makeCurrent()
	if !glIsTexture(t, b.transparentTex.id) {
		t.Errorf("transparent texture %d is not a texture in the window's context",
			b.transparentTex.id)
	}
}
