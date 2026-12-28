//go:build !darwin && !js && !android && gl

// Package backend provides platform-specific backend initialization.
package backend

import (
	"github.com/go-gui-org/go-gui/gui"
	glbackend "github.com/go-gui-org/go-gui/gui/backend/gl"
)

// Run starts the application event loop using the OpenGL backend.
func Run(w *gui.Window) { glbackend.Run(w) }

// RunApp starts a multi-window event loop using the OpenGL backend.
func RunApp(app *gui.App, windows ...*gui.Window) {
	glbackend.RunApp(app, windows...)
}

// RunE is Run with the startup failure returned as a wrapped error. It is
// not printed, and nothing exits or panics. It returns nil after a normal close.
// exportaudit:keep — error-returning entry point for app mains (#1706)
func RunE(w *gui.Window) error { return glbackend.RunE(w) }

// RunAppE is RunApp with the startup failure returned as a wrapped error. When
// a later initial window fails, the windows already open are closed; their
// OnInit has run, so this is not a retry API. It returns nil after a normal
// close. On Linux it can also
// return a Wayland connection loss after startup, which RunE only logs.
// exportaudit:keep — error-returning entry point for app mains (#1706)
func RunAppE(app *gui.App, windows ...*gui.Window) error {
	return glbackend.RunAppE(app, windows...)
}
