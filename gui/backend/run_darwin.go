//go:build darwin && arm64 && !ios

// Package backend provides platform-specific backend initialization.
package backend

import (
	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/metal"
)

// Run starts the GUI event loop.
func Run(w *gui.Window) { metal.Run(w) }

// RunApp starts a multi-window event loop.
func RunApp(app *gui.App, windows ...*gui.Window) {
	metal.RunApp(app, windows...)
}

// RunE is Run with the startup failure returned as a wrapped error. It is
// not printed, and nothing exits or panics. It returns nil after a normal close.
// exportaudit:keep — error-returning entry point for app mains (#1706)
func RunE(w *gui.Window) error { return metal.RunE(w) }

// RunAppE is RunApp with the startup failure returned as a wrapped error. When
// a later initial window fails, the windows already open are closed; their
// OnInit has run, so this is not a retry API. It returns nil after a normal
// close.
// exportaudit:keep — error-returning entry point for app mains (#1706)
func RunAppE(app *gui.App, windows ...*gui.Window) error {
	return metal.RunAppE(app, windows...)
}
