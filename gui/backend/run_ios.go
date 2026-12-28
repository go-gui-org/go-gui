//go:build ios

package backend

import (
	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/ios"
)

// Run starts the application event loop using the iOS backend.
func Run(w *gui.Window) { ios.Run(w) }

// RunApp starts a multi-window event loop. On iOS, only the
// first window is used; additional windows are ignored.
func RunApp(app *gui.App, windows ...*gui.Window) {
	if len(windows) > 0 {
		ios.Run(windows[0])
	}
}

// RunE is Run. UIApplicationMain never returns, so no error reaches the caller,
// and a renderer failure still panics in the UIKit callback.
// exportaudit:keep — error-returning entry point for app mains (#1706)
func RunE(w *gui.Window) error {
	ios.Run(w)
	return nil
}

// RunAppE is RunApp, with the same limits as RunE.
// exportaudit:keep — error-returning entry point for app mains (#1706)
func RunAppE(app *gui.App, windows ...*gui.Window) error {
	RunApp(app, windows...)
	return nil
}
