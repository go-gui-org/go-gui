//go:build js && wasm

package backend

import (
	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/web"
)

// Run starts the GUI event loop using the Canvas2D web backend.
func Run(w *gui.Window) { web.Run(w) }

// RunApp starts a multi-window event loop. On web, only the
// first window is used; additional windows are ignored.
func RunApp(app *gui.App, windows ...*gui.Window) {
	if len(windows) > 0 {
		web.Run(windows[0])
	}
}

// RunE is Run with the startup failure returned as a wrapped error instead of a
// panic. It blocks while the app runs.
// exportaudit:keep — error-returning entry point for app mains (#1706)
func RunE(w *gui.Window) error { return web.RunE(w) }

// RunAppE is RunE for the first window; additional windows are ignored, as in
// RunApp.
// exportaudit:keep — error-returning entry point for app mains (#1706)
func RunAppE(app *gui.App, windows ...*gui.Window) error {
	if len(windows) > 0 {
		return web.RunE(windows[0])
	}
	return nil
}
