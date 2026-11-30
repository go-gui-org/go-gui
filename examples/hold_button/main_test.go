package main

import (
	"slices"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
)

const step = time.Second / 60

func newHoldWindow(t *testing.T) (*gui.Window, *App) {
	t.Helper()
	app := newApp()
	w := gui.NewTestWindow(t, gui.WindowCfg{State: app, Width: 420, Height: 360})
	w.TestRender(mainView)
	w.TestStep(0) // switch to the manual clock before a hold starts
	return w, app
}

// holdOn presses the item's button with the left mouse button and
// leaves it down.
func holdOn(t *testing.T, w *gui.Window, name string) {
	t.Helper()
	ly, ok := w.TestRender(nil).FindByID(itemID(name))
	if !ok {
		t.Fatalf("no button for %q", name)
	}
	sh := ly.Shape
	w.EventFn(&gui.Event{
		Type: gui.EventMouseDown, MouseButton: gui.MouseLeft,
		MouseX: sh.X + sh.Width/2, MouseY: sh.Y + sh.Height/2,
	})
}

func stepFor(w *gui.Window, d time.Duration) {
	for range int(d/step) + 1 {
		w.TestStep(step)
	}
}

// Holding the button for the full time removes the item.
func TestHoldDeletesItem(t *testing.T) {
	w, app := newHoldWindow(t)
	holdOn(t, w, "Old backups")
	stepFor(w, holdToDelete)
	if slices.Contains(app.Items, "Old backups") {
		t.Fatalf("item still listed: %v", app.Items)
	}
	if len(app.Items) != 4 {
		t.Fatalf("items = %v, want the other four", app.Items)
	}
}

// Releasing early keeps the item.
func TestEarlyReleaseKeepsItem(t *testing.T) {
	w, app := newHoldWindow(t)
	holdOn(t, w, "Old backups")
	stepFor(w, holdToDelete/2)
	w.EventFn(&gui.Event{Type: gui.EventMouseUp, MouseButton: gui.MouseLeft})
	stepFor(w, 2*holdToDelete)
	if len(app.Items) != 5 {
		t.Fatalf("items = %v, want all five", app.Items)
	}
}
