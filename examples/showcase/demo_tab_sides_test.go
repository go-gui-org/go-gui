package main

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// The side buttons of the Leading and Trailing demo act: + adds a tab and
// selects it, and Home selects the first tab.
func TestTabSidesDemoButtons(t *testing.T) {
	app := newShowcaseApp()
	app.SelectedGroup = groupAll
	app.SelectedComponent = "tab_bar"
	w := gui.NewTestWindow(t, gui.WindowCfg{State: app, Width: 950, Height: 2400})
	w.TestRender(mainView)
	w.TestRender(nil)

	before := len(app.SideTabs)
	if err := w.TestClick(gui.ScopeID("detail", "tab-sides-new")); err != nil {
		t.Fatal(err)
	}
	if len(app.SideTabs) != before+1 ||
		app.SideTabSelected != app.SideTabs[before].ID {
		t.Fatalf("+ left %d tabs, selected %q", len(app.SideTabs),
			app.SideTabSelected)
	}
	w.TestRender(nil)
	if err := w.TestClick(gui.ScopeID("detail", "tab-sides-home")); err != nil {
		t.Fatal(err)
	}
	if app.SideTabSelected != app.SideTabs[0].ID {
		t.Errorf("Home selected %q", app.SideTabSelected)
	}
}
