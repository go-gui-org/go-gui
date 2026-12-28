package backend

import "github.com/go-gui-org/go-gui/gui"

// The signatures are the same on every target, so one app source compiles for
// all of them (#1706). This file has no build tag: each target's run_*.go must
// declare both functions.
var (
	_ func(*gui.Window) error              = RunE
	_ func(*gui.App, ...*gui.Window) error = RunAppE
	_ error                                = ErrNoGPUContext
)
