package backend_test

import (
	"errors"
	"log"
	"os"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
)

// doc:snippet-begin backend-rune
// docs/deployment.md quotes this region. The examples test in showcase keeps
// the two equal.

func start(w *gui.Window) {
	err := backend.RunE(w)
	if errors.Is(err, backend.ErrNoGPUContext) {
		log.Printf("no GPU context: %v", err)
		os.Exit(2)
	}
	if err != nil {
		log.Fatalf("start: %v", err)
	}
}

// doc:snippet-end backend-rune

// Compile-only: it has no output comment, so go test does not run it.
func Example_startupFailure() {
	var w *gui.Window // a real app makes it with gui.NewWindow
	start(w)
}
