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
			if c.SnapAsRule != SnapRuleBoth {
				t.Errorf("line at y=%v is not marked as a rule", c.Y)
			}
			rules++
		case c.Color == plain:
			if c.SnapAsRule != SnapRuleNone {
				t.Errorf("plain rectangle at y=%v is marked as a rule", c.Y)
			}
			plains++
		}
	}
	if rules != 2 || plains != 1 {
		t.Fatalf("got %d lines and %d plain fills, want 2 and 1", rules, plains)
	}
}

// A bordered shape with SnapAsRule marks its border, not its fill: the fill
// is a normal box, and the rule snapping would change its height (#1434).
func TestRenderSnapAsRuleBorder(t *testing.T) {
	fill, border := RGB(1, 2, 3), RGB(4, 5, 6)
	w := &Window{windowWidth: 200, windowHeight: 200}
	w.TestRender(func(*Window) View {
		return Rectangle(RectangleCfg{
			Width: 80, Height: 20, Color: fill, ColorBorder: border,
			SizeBorder: 1, Sizing: FixedFixed, SnapAsRule: SnapRuleBoth,
		})
	})
	var fills, strokes int
	for _, c := range w.renderers {
		switch {
		case c.Kind == RenderRect && c.Color == fill:
			fills++
			if c.SnapAsRule != SnapRuleNone {
				t.Error("fill of a bordered shape is marked")
			}
		case c.Kind == RenderStrokeRect && c.Color == border:
			strokes++
			if c.SnapAsRule != SnapRuleBoth {
				t.Error("border is not marked")
			}
		}
	}
	if fills != 1 || strokes != 1 {
		t.Fatalf("got %d fills and %d strokes, want 1 and 1", fills, strokes)
	}
}

// Table cells overlap by their border width, so each marks its border.
func TestTableCellBordersSnapAsRule(t *testing.T) {
	line := RGB(7, 8, 9)
	w := &Window{windowWidth: 400, windowHeight: 300}
	w.TestRender(func(w *Window) View {
		cfg := TableCfgFromData([][]string{{"a", "b"}, {"c", "d"}})
		cfg.BorderStyle = TableBorderAll
		cfg.SizeBorder = 1
		cfg.Colors.Border = line
		return w.Table(cfg)
	})
	strokes := 0
	for _, c := range w.renderers {
		if c.Kind == RenderStrokeRect && c.Color == line {
			strokes++
			if c.SnapAsRule != SnapRuleBoth {
				t.Errorf("cell border at %v,%v is not marked", c.X, c.Y)
			}
		}
	}
	if strokes != 4 {
		t.Fatalf("got %d cell borders, want 4", strokes)
	}
}
