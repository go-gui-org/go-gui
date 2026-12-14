//go:build !js && !darwin

package gl

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// newBackendTestWindow builds a window for a backend test. It tears the
// window down when the test ends (#1529).
//
// It calls gui.NewWindow, not gui.NewTestWindow. These tests give the
// window to a backend or a renderer, and that code runs OnInit and reads
// the size from the cfg itself. NewTestWindow runs OnInit at once and sets
// a default size, so the test would no longer check what the backend does.
//
// A backend calls WindowCleanup only from its run loop. Most of these
// tests never run the loop, so without this cleanup the window stays in
// the live-window list for the rest of the test binary. WindowCleanup
// runs only once, so a run loop that also calls it is safe.
//
// The build constraint matches render_test.go, the widest file that uses
// this helper.
func newBackendTestWindow(tb testing.TB, cfg gui.WindowCfg) *gui.Window {
	tb.Helper()
	w := gui.NewWindow(cfg)
	tb.Cleanup(w.WindowCleanup)
	return w
}
