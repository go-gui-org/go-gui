//go:build android

package backend

import (
	"errors"
	"fmt"

	"github.com/go-gui-org/go-gui/gui"
)

// Run is not supported on Android.
func Run(w *gui.Window) {
	panic("android: use android.SetWindow/Start/Render pattern")
}

// RunApp is not supported on Android.
func RunApp(app *gui.App, windows ...*gui.Window) {
	panic("android: use android.SetWindow/Start/Render pattern")
}

// RunE returns an error that wraps errors.ErrUnsupported.
// exportaudit:keep — error-returning entry point for app mains (#1706)
func RunE(*gui.Window) error { return errUnsupported() }

// RunAppE returns an error that wraps errors.ErrUnsupported.
// exportaudit:keep — error-returning entry point for app mains (#1706)
func RunAppE(*gui.App, ...*gui.Window) error { return errUnsupported() }

func errUnsupported() error {
	return fmt.Errorf("android: use android.SetWindow/Start/Render pattern: %w",
		errors.ErrUnsupported)
}
