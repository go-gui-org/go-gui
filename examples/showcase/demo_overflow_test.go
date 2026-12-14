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

// TestOverflowPanelDemoCaptionWraps: a single-line caption takes the
// width of its whole line as its minimum. The demo's column passes that
// minimum up, so on a detail pane narrower than the sentence the panel
// cannot shrink and the ⋮ trigger can end up out of view (#1528 review).
// The caption must wrap and carry no minimum width.
func TestOverflowPanelDemoCaptionWraps(t *testing.T) {
	w := gui.NewTestWindow(t, gui.WindowCfg{State: newShowcaseApp()})
	layout := gui.GenerateViewLayout(demoOverflowPanel(w), w)

	var caption *gui.Layout
	var find func(l *gui.Layout)
	find = func(l *gui.Layout) {
		if caption != nil {
			return
		}
		if l.Shape != nil && l.Shape.TC != nil &&
			strings.HasPrefix(l.Shape.TC.Text, "Width capped") {
			caption = l
			return
		}
		for i := range l.Children {
			find(&l.Children[i])
		}
	}
	find(&layout)
	if caption == nil {
		t.Fatal("overflow demo caption not found")
	}
	if caption.Shape.TC.TextMode != gui.TextModeWrap {
		t.Errorf("caption TextMode = %v, want TextModeWrap", caption.Shape.TC.TextMode)
	}
	if caption.Shape.MinWidth != 0 {
		t.Errorf("caption MinWidth = %v, want 0 (no full-line minimum)",
			caption.Shape.MinWidth)
	}
}
