//go:build js && wasm

package web

import (
	"strings"
	"syscall/js"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// A canvas that already has a context of another type answers
// getContext("2d") with null. RunE must return that as an error: it promises
// no panic (#1706).
func TestRunENoCanvas2DContextReturnsError(t *testing.T) {
	object := js.Global().Get("Object")
	noContext := js.FuncOf(func(js.Value, []js.Value) any { return js.Null() })
	defer noContext.Release()
	canvas := object.New()
	canvas.Set("style", object.New())
	canvas.Set("getContext", noContext)

	byID := js.FuncOf(func(js.Value, []js.Value) any { return canvas })
	defer byID.Release()
	doc := object.New()
	doc.Set("getElementById", byID)

	alert := js.FuncOf(func(js.Value, []js.Value) any { return nil })
	defer alert.Release()

	for name, value := range map[string]any{
		"document": doc, "alert": alert, "innerWidth": 640, "innerHeight": 480,
	} {
		old := js.Global().Get(name)
		js.Global().Set(name, value)
		defer js.Global().Set(name, old)
	}

	err := RunE(gui.NewTestWindow(t, gui.WindowCfg{}))
	if err == nil || !strings.Contains(err.Error(), "2d context") {
		t.Fatalf("RunE = %v, want the 2d context error", err)
	}
}
