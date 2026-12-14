//go:build !wasm

package soft

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// newBackendTestWindow builds a window for a soft renderer test. It tears
// the window down when the test ends (#1529).
//
// It calls gui.NewWindow, not gui.NewTestWindow. RenderToImage runs the
// window's OnInit on the first render, as a backend does, and these tests
// check that path. Some tests also run OnInit by hand before NewRenderer.
// NewTestWindow runs OnInit at once, so OnInit would run twice.
func newBackendTestWindow(tb testing.TB, cfg gui.WindowCfg) *gui.Window {
	tb.Helper()
	w := gui.NewWindow(cfg)
	tb.Cleanup(w.WindowCleanup)
	return w
}
