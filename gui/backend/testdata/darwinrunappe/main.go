// Command darwinrunappe calls only backend.RunAppE, so that the test in
// run_darwin_build_test.go can see that this entry point alone stops the
// darwin/amd64 link (#1706).
package main

import (
	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
)

func main() {
	_ = backend.RunAppE(gui.NewApp(), gui.NewWindow(gui.WindowCfg{}))
}
