package gui

import "testing"

// Widgets that draw a line mark its fill, so backends give it one device
// thickness at a fractional scale (#1434). A plain rectangle of the same
// size is not marked: thin fills must tile.
func TestRenderRuleMarksLines(t *testing.T) {
	line := RGB(1, 2, 3)
	plain := RGB(4, 5, 6)
	w := &Window{windowWidth: 200, windowHeight: 200}
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill,
			Content: []View{
				Separator(SeparatorCfg{Color: line}),
				tableSeparator(&TableCfg{Colors: ColorSet{Border: line}}, 1, 50),
				Rectangle(RectangleCfg{Color: plain, Height: 1, Sizing: FillFixed}),
			},
		})
	})
	var rules, plains int
	for _, c := range w.renderers {
		switch {
		case c.Kind != RenderRect:
		case c.Color == line:
			if !c.Rule {
				t.Errorf("line at y=%v is not marked as a rule", c.Y)
			}
			rules++
		case c.Color == plain:
			if c.Rule {
				t.Errorf("plain rectangle at y=%v is marked as a rule", c.Y)
			}
			plains++
		}
	}
	if rules != 2 || plains != 1 {
		t.Fatalf("got %d lines and %d plain fills, want 2 and 1", rules, plains)
	}
}
