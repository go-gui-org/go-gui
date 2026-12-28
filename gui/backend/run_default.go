//go:build !darwin && !js && !android && !gl && !windows && !linux

// Package backend provides platform-specific backend initialization.
package backend

import (
	"errors"
	"fmt"
	"runtime"

	"github.com/go-gui-org/go-gui/gui"
)

// Run is not available on this platform.
func Run(w *gui.Window) {
	panic(fmt.Sprintf("backend.Run: unsupported platform %s/%s — no native backend available", runtime.GOOS, runtime.GOARCH))
}

// RunApp is not available on this platform.
func RunApp(app *gui.App, windows ...*gui.Window) {
	panic(fmt.Sprintf("backend.RunApp: unsupported platform %s/%s — no native backend available", runtime.GOOS, runtime.GOARCH))
}

// RunE returns an error that wraps errors.ErrUnsupported.
// exportaudit:keep — error-returning entry point for app mains (#1706)
func RunE(*gui.Window) error { return errUnsupported() }

// RunAppE returns an error that wraps errors.ErrUnsupported.
// exportaudit:keep — error-returning entry point for app mains (#1706)
func RunAppE(*gui.App, ...*gui.Window) error { return errUnsupported() }

func errUnsupported() error {
	return fmt.Errorf("backend: platform %s/%s has no native backend: %w",
		runtime.GOOS, runtime.GOARCH, errors.ErrUnsupported)
}
