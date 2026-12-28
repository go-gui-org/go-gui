//go:build windows && !js

package gl

import (
	"errors"
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// failWGLContextFrom makes WGL context creation fail from call number n on.
// Named GL: auto-pick would answer with the CPU renderer.
func failWGLContextFrom(t *testing.T, n int) {
	t.Helper()
	t.Setenv("GOGUI_RENDERER", "gl")
	old := createContextFunc
	t.Cleanup(func() { createContextFunc = old })
	calls := 0
	createContextFunc = func(hdc uintptr) (uintptr, error) {
		calls++
		if calls >= n {
			return 0, errors.New("wglCreateContext: failed")
		}
		return old(hdc)
	}
}

// skipNoWin32Window skips on a runner that cannot create a window.
func skipNoWin32Window(t *testing.T, err error) {
	t.Helper()
	if err != nil && (strings.Contains(err.Error(), "CreateWindowExW") ||
		strings.Contains(err.Error(), "GetDC")) {
		t.Skipf("no window, seam not reached: %v", err)
	}
}

func TestRunEReportsNoGPUContext(t *testing.T) {
	failWGLContextFrom(t, 1)
	err := RunE(newBackendTestWindow(t, gui.WindowCfg{}))
	skipNoWin32Window(t, err)
	if !errors.Is(err, ErrNoGPUContext) {
		t.Fatalf("RunE = %v, want ErrNoGPUContext", err)
	}
	err = RunAppE(gui.NewApp(), newBackendTestWindow(t, gui.WindowCfg{}))
	skipNoWin32Window(t, err)
	if !errors.Is(err, ErrNoGPUContext) {
		t.Fatalf("RunAppE = %v, want ErrNoGPUContext", err)
	}
}

// A later window that fails must not leave the open ones half alive: OnInit
// has run for them, and RunAppE now returns to the caller (#1706).
func TestWin32RunAppELaterWindowFailureClosesOpenWindows(t *testing.T) {
	failWGLContextFrom(t, 2)
	app := gui.NewApp()
	w1 := newBackendTestWindow(t, gui.WindowCfg{})
	inited := false
	w1.Config.OnInit = func(*gui.Window) { inited = true }
	err := RunAppE(app, w1, newBackendTestWindow(t, gui.WindowCfg{}))
	skipNoWin32Window(t, err)
	if !inited {
		softWin32Skip(t, "first window did not open: %v", err)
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
func TestWin32RunAppEMainCloseClosesOtherWindows(t *testing.T) {
	t.Setenv("GOGUI_RENDERER", "gl")
	app := gui.NewApp()
	app.ExitMode = gui.ExitOnMainClose
	w1 := newBackendTestWindow(t, gui.WindowCfg{})
	w2 := newBackendTestWindow(t, gui.WindowCfg{})
	inited := false
	// The second OnInit asks the first window to close, before the loop runs.
	w2.Config.OnInit = func(*gui.Window) { inited = true; w1.Close() }
	err := RunAppE(app, w1, w2)
	if !inited {
		softWin32Skip(t, "windows did not open: %v", err)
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
