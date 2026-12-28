//go:build linux && !js && !android

package gl

import (
	"errors"
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// failEGLDisplayFrom makes EGL display init fail from call number n on. Named
// GL and X11: auto-pick would answer with the CPU renderer, and a Wayland
// session would not reach the X11 loop.
func failEGLDisplayFrom(t *testing.T, n int) {
	t.Helper()
	t.Setenv("GOGUI_RENDERER", "gl")
	t.Setenv("GOGUI_WAYLAND", "0")
	old := eglInitDisplayNFunc
	t.Cleanup(func() { eglInitDisplayNFunc = old })
	calls := 0
	eglInitDisplayNFunc = func() (uintptr, []eglConfigVisual, error) {
		calls++
		if calls >= n {
			return 0, nil, errors.New("eglInitialize failed")
		}
		return old()
	}
}

// skipNoX11 skips on a machine with no X display. The seam fails on the first
// call, so nothing else can keep it from being reached.
func skipNoX11(t *testing.T, err error) {
	t.Helper()
	if err != nil && strings.Contains(err.Error(), "x11 connect") {
		t.Skipf("no X display: %v", err)
	}
}

func TestRunEReportsNoGPUContext(t *testing.T) {
	failEGLDisplayFrom(t, 1)
	err := RunE(newBackendTestWindow(t, gui.WindowCfg{}))
	skipNoX11(t, err)
	if !errors.Is(err, ErrNoGPUContext) {
		t.Fatalf("RunE = %v, want ErrNoGPUContext", err)
	}
	err = RunAppE(gui.NewApp(), newBackendTestWindow(t, gui.WindowCfg{}))
	skipNoX11(t, err)
	if !errors.Is(err, ErrNoGPUContext) {
		t.Fatalf("RunAppE = %v, want ErrNoGPUContext", err)
	}
}

// A later window that fails must not leave the open ones half alive: OnInit
// has run for them, and RunAppE now returns to the caller (#1706).
func TestX11RunAppELaterWindowFailureClosesOpenWindows(t *testing.T) {
	failEGLDisplayFrom(t, 2)
	app := gui.NewApp()
	w1 := newBackendTestWindow(t, gui.WindowCfg{})
	inited := false
	w1.Config.OnInit = func(*gui.Window) { inited = true }
	err := RunAppE(app, w1, newBackendTestWindow(t, gui.WindowCfg{}))
	// A first window that did not open means the failure under test did not
	// happen: no X display, or no usable EGL or GL.
	if !inited {
		softSkip(t, "first window did not open: %v", err)
	}
	if !errors.Is(err, ErrNoGPUContext) {
		t.Fatalf("RunAppE = %v, want ErrNoGPUContext", err)
	}
	if w1.Ctx().Err() == nil {
		t.Error("first window's context is not cancelled")
	}
	if n := len(app.Windows()); n != 0 {
		t.Errorf("app still has %d windows", n)
	}
}

// Closing the main window ends the loop under ExitOnMainClose. The other
// windows are still open, and RunAppE returns to a caller that keeps running,
// so they need the full close too (#1706).
func TestX11RunAppEMainCloseClosesOtherWindows(t *testing.T) {
	t.Setenv("GOGUI_RENDERER", "gl")
	t.Setenv("GOGUI_WAYLAND", "0")
	app := gui.NewApp()
	app.ExitMode = gui.ExitOnMainClose
	w1 := newBackendTestWindow(t, gui.WindowCfg{})
	w2 := newBackendTestWindow(t, gui.WindowCfg{})
	inited := false
	// The second OnInit asks the first window to close, before the loop runs.
	w2.Config.OnInit = func(*gui.Window) { inited = true; w1.Close() }
	err := RunAppE(app, w1, w2)
	if !inited {
		softSkip(t, "windows did not open: %v", err)
	}
	if err != nil {
		t.Fatalf("RunAppE = %v, want nil", err)
	}
	if w2.Ctx().Err() == nil {
		t.Error("second window's context is not cancelled")
	}
	if n := len(app.Windows()); n != 0 {
		t.Errorf("app still has %d windows", n)
	}
}
