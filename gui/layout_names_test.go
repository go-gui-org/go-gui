package gui

import "testing"

// Issue #1508 renamed three layout containers so every container that adds behavior
// around its content is named <Word>Panel, and every factory takes only its Cfg. These
// tests pin the new names, and pin that each deprecated old name still builds the
// same layout for one release.

func TestDockPanelBuildsDock(t *testing.T) {
	w := &Window{}
	root := DockPanelGroup("g", []string{"p1"}, "p1")
	layout := generateViewLayout(DockPanel(DockPanelCfg{
		ID:     "dock",
		Root:   root,
		Panels: []DockPanelDef{{ID: "p1", Label: "One"}},
	}), w)
	if layout.Shape.ID != "dock" {
		t.Errorf("ID = %q, want dock", layout.Shape.ID)
	}
}

func TestSidePanelTakesOnlyCfg(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(SidePanel(SidePanelCfg{
		ID:    "sp",
		Open:  true,
		Width: 180,
	}), w)
	if layout.Shape.Width != 180 {
		t.Errorf("width = %f, want 180", layout.Shape.Width)
	}
}

func TestOverflowPanelTakesOnlyCfg(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(OverflowPanel(OverflowPanelCfg{ID: "op"}), w)
	if layout.Shape.ID != "op" {
		t.Errorf("ID = %q, want op", layout.Shape.ID)
	}
}

// The deprecated names must build the same widget as the new names until they are
// removed in the next minor release. Each alias is checked against absolute values,
// not only against its new name, so a defect both names share still fails here.
func TestLayoutNamesDeprecatedAliases(t *testing.T) {
	w := &Window{}

	rot := generateViewLayout(RotatedBox(RotatedBoxCfg{
		QuarterTurns: 3,
		Content:      Row(ContainerCfg{Width: 30, Height: 10, Sizing: FixedFixed}),
	}), w)
	if rot.Shape.QuarterTurns != 3 {
		t.Errorf("RotatedBox QuarterTurns = %d, want 3", rot.Shape.QuarterTurns)
	}
	if len(rot.Children) != 1 {
		t.Errorf("RotatedBox children = %d, want 1 (the content)", len(rot.Children))
	}

	// The dock must keep its ID and its Panels: the tab strip labels its one tab
	// from the panel def, so a dropped Panels slice loses the "One" label.
	dock := generateViewLayout(DockLayout(DockLayoutCfg{
		ID:     "d1",
		Root:   DockPanelGroup("g", []string{"p1"}, "p1"),
		Panels: []DockPanelDef{{ID: "p1", Label: "One"}},
	}), w)
	if dock.Shape.ID != "d1" {
		t.Errorf("DockLayout ID = %q, want d1", dock.Shape.ID)
	}
	if !layoutHasText(&dock, "One") {
		t.Error("DockLayout lost its panel label: Root or Panels was dropped")
	}

	side := generateViewLayout(w.Sidebar(SidebarCfg{
		ID: "s1", Open: true, Width: 120,
	}), w)
	if side.Shape.ID != "s1" {
		t.Errorf("Sidebar ID = %q, want s1", side.Shape.ID)
	}
	if side.Shape.Width != 120 {
		t.Errorf("Sidebar width = %f, want 120", side.Shape.Width)
	}
}

// layoutHasText reports whether any text shape in the tree shows s.
func layoutHasText(l *Layout, s string) bool {
	if l.Shape != nil && l.Shape.TC != nil && l.Shape.TC.Text == s {
		return true
	}
	for i := range l.Children {
		if layoutHasText(&l.Children[i], s) {
			return true
		}
	}
	return false
}
