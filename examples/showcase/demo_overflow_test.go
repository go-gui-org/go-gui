package main

import (
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// TestOverflowPanelDemoOverflowsAtFullHD: at 1920×1080 the detail pane
// was wide enough for all eight items, so the panel hid nothing and the
// ⋮ trigger never showed (#1527). The demo must overflow at that size:
// some items laid out, the rest hidden (width 0) for the menu.
func TestOverflowPanelDemoOverflowsAtFullHD(t *testing.T) {
	app := newShowcaseApp()
	app.SelectedGroup = groupLayout
	app.SelectedComponent = "overflow_panel"
	w := gui.NewTestWindow(t, gui.WindowCfg{State: app, Width: 1920, Height: 1080})
	// The panel measures its items in one frame and hides the overflow in
	// the next, so render twice before reading the layout.
	w.TestRender(mainView)
	layout := w.TestRender(nil)

	visible, hidden := 0, 0
	var walk func(l *gui.Layout)
	walk = func(l *gui.Layout) {
		if l.Shape != nil && strings.Contains(l.Shape.ID, "demo_overflow_panel_") {
			if l.Shape.Width == 0 {
				hidden++
			} else {
				visible++
			}
			return
		}
		for i := range l.Children {
			walk(&l.Children[i])
		}
	}
	walk(layout)
	if visible == 0 || hidden == 0 {
		t.Fatalf("overflow demo at 1920 px: %d items visible, %d hidden; want both > 0",
			visible, hidden)
	}
}
