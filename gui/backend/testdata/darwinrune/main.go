// Command darwinrune calls only backend.RunE, so that the test in
// run_darwin_build_test.go can see that this entry point alone stops the
// darwin/amd64 link (#1706).
package main

import (
	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
)

func main() {
	_ = backend.RunE(gui.NewWindow(gui.WindowCfg{}))
}
