//go:build darwin && arm64 && !ios

package metal

import (
	"errors"
	"fmt"

	"github.com/go-gui-org/go-gui/gui"
)

// runAppEFailureTest opens a first window, fails the second, and checks that
// the first is closed in full (#1706). Main-thread only: runMainThreadTests
// calls it.
func runAppEFailureTest() {
	cause := errors.New("no second window")
	old := createWindowStateFunc
	defer func() { createWindowStateFunc = old }()
	calls := 0
	createWindowStateFunc = func(w *gui.Window) (*windowState, error) {
		if calls++; calls > 1 {
			return nil, cause
		}
		return old(w)
	}

	app := gui.NewApp()
	w1 := gui.NewWindow(gui.WindowCfg{State: new(int), Width: 200, Height: 200})
	w2 := gui.NewWindow(gui.WindowCfg{State: new(int), Width: 200, Height: 200})
	defer w2.WindowCleanup()

	err := RunAppE(app, w1, w2)
	if !errors.Is(err, cause) {
		panic(fmt.Sprintf("RunAppE = %v, want the window error", err))
	}
	if w1.Ctx().Err() == nil {
		panic("RunAppE failure: first window's context is not cancelled")
	}
	if n := len(app.Windows()); n != 0 {
		panic(fmt.Sprintf("RunAppE failure: app still has %d windows", n))
	}
}
