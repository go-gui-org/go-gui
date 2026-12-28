//go:build js && wasm

package web

import (
	"strings"
	"syscall/js"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// fakePage replaces the browser globals that newBackend reads before it fails:
// a document whose getElementById answers canvas, and an alert that counts.
func fakePage(t *testing.T, canvas js.Value) (alerts *int) {
	t.Helper()
	object := js.Global().Get("Object")
	byID := js.FuncOf(func(js.Value, []js.Value) any { return canvas })
	doc := object.New()
	doc.Set("getElementById", byID)

	alerts = new(int)
	alert := js.FuncOf(func(js.Value, []js.Value) any { *alerts++; return nil })
	t.Cleanup(func() { byID.Release(); alert.Release() })

	for name, value := range map[string]any{
		"document": doc, "alert": alert, "innerWidth": 640, "innerHeight": 480,
	} {
		old := js.Global().Get(name)
		js.Global().Set(name, value)
		t.Cleanup(func() { js.Global().Set(name, old) })
	}
	return alerts
}

// A startup failure comes back from RunE with no panic and no alert: the
// caller reports it (#1706). A canvas that already has a context of another
// type answers getContext("2d") with null.
func TestRunEStartupFailureReturnsErrorWithoutAlert(t *testing.T) {
	object := js.Global().Get("Object")
	noContext := js.FuncOf(func(js.Value, []js.Value) any { return js.Null() })
	defer noContext.Release()
	canvas := object.New()
	canvas.Set("style", object.New())
	canvas.Set("getContext", noContext)

	for name, tc := range map[string]struct {
		canvas js.Value
		want   string
	}{
		"no canvas":  {js.Null(), "not found"},
		"no context": {canvas, "2d context"},
	} {
		t.Run(name, func(t *testing.T) {
			alerts := fakePage(t, tc.canvas)
			err := RunE(gui.NewTestWindow(t, gui.WindowCfg{}))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("RunE = %v, want %q", err, tc.want)
			}
			if *alerts != 0 {
				t.Errorf("RunE opened %d alerts", *alerts)
			}
		})
	}
}

// Run has no error to return, so it still alerts before it panics.
func TestRunStartupFailureAlerts(t *testing.T) {
	alerts := fakePage(t, js.Null())
	defer func() {
		if recover() == nil {
			t.Error("Run did not panic")
		}
		if *alerts != 1 {
			t.Errorf("Run opened %d alerts, want 1", *alerts)
		}
	}()
	Run(gui.NewTestWindow(t, gui.WindowCfg{}))
}
