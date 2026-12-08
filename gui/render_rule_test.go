package gui

import (
	"math"
	"testing"
)

// A marked line is a whole number of device pixels wide, so edge rounding
// gives it one thickness at every position and its neighbors meet it
// (#1434, #1436). A plain rectangle of the same size keeps its size.
func TestSnapRuleLineWidths(t *testing.T) {
	line, plain := RGB(1, 2, 3), RGB(4, 5, 6)
	w := &Window{windowWidth: 200, windowHeight: 200, BackingScale: 1.25}
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill,
			Content: []View{
				Separator(SeparatorCfg{Color: line, Size: 1}),
				Separator(SeparatorCfg{Color: line, Size: 1, Vertical: true, Length: 20}),
				tableSeparator(&TableCfg{Colors: ColorSet{Border: line}}, 1, 50),
				Rectangle(RectangleCfg{Color: plain, Height: 1, Sizing: FillFixed}),
			},
		})
	})
	var lines, plains int
	for _, c := range w.renderers {
		switch {
		case c.Kind != RenderRect:
		case c.Color == line:
			lines++
			if got := min(c.W, c.H); got != 0.8 {
				t.Errorf("line at y=%v: thickness %v, want 0.8", c.Y, got)
			}
		case c.Color == plain:
			plains++
			if c.H != 1 {
				t.Errorf("plain rectangle height %v, want 1", c.H)
			}
		}
	}
	if lines != 3 || plains != 1 {
		t.Fatalf("got %d lines and %d plain fills, want 3 and 1", lines, plains)
	}
}

// Table cells overlap by their border width. The border and the overlap must
// both be the snapped width, or the two copies of a line do not meet.
func TestSnapRuleTableBorders(t *testing.T) {
	line := RGB(7, 8, 9)
	w := &Window{windowWidth: 400, windowHeight: 300, BackingScale: 1.25}
	w.TestRender(func(w *Window) View {
		cfg := TableCfgFromData([][]string{{"a", "b"}, {"c", "d"}})
		cfg.BorderStyle = TableBorderAll
		cfg.SizeBorder = 1
		cfg.Colors.Border = line
		return w.Table(cfg)
	})
	var cells []RenderCmd
	for _, c := range w.renderers {
		if c.Kind == RenderStrokeRect && c.Color == line {
			cells = append(cells, c)
		}
	}
	if len(cells) != 4 {
		t.Fatalf("got %d cell borders, want 4", len(cells))
	}
	for _, c := range cells {
		if c.Thickness != 0.8 {
			t.Errorf("border thickness %v, want 0.8", c.Thickness)
		}
	}
	overlap := cells[0].X + cells[0].W - cells[1].X
	if math.Abs(float64(overlap-0.8)) > 1e-4 {
		t.Errorf("cells overlap by %v, want 0.8", overlap)
	}
}

// No line, no known scale and broken values pass through.
func TestSnapLineWidth(t *testing.T) {
	nan, inf := float32(math.NaN()), float32(math.Inf(1))
	for _, c := range []struct{ v, s, want float32 }{
		{1, 1.25, 0.8},
		{1, 1.5, 2 / 1.5},
		{1, 2, 1},
		{0.25, 1, 1}, // a hairline stays visible
		{0, 1.25, 0},
		{-1, 1.25, -1},
		{1, 0, 1},
		{1, -2, 1},
		{1, nan, 1},
		{1, inf, 1},
		{inf, 1.25, inf},
	} {
		if got := snapLineWidth(c.v, c.s); got != c.want {
			t.Errorf("snapLineWidth(%v, %v) = %v, want %v", c.v, c.s, got, c.want)
		}
	}
	if got := snapLineWidth(nan, 1.25); got == got {
		t.Errorf("NaN width gave %v, want NaN", got)
	}
}

// A border is one width on all sides, so both rules snap it and leave the box
// alone. On a fill, SnapRuleX snaps a width and its limits, never a height.
func TestSnapRuleShapeAxes(t *testing.T) {
	for _, rule := range []SnapRule{SnapRuleBoth, SnapRuleX} {
		box := Shape{snapAsRule: rule, Width: 10, Height: 1, SizeBorder: 1}
		snapRuleShape(&box, 1.25)
		if box.SizeBorder != 0.8 || box.Width != 10 || box.Height != 1 {
			t.Errorf("rule %d: border %v, size %vx%v, want 0.8 and 10x1",
				rule, box.SizeBorder, box.Width, box.Height)
		}
	}
	flat := Shape{snapAsRule: SnapRuleX, Width: 50, Height: 1}
	snapRuleShape(&flat, 1.25)
	if flat.Width != 50 || flat.Height != 1 {
		t.Errorf("SnapRuleX on a horizontal fill: %vx%v, want 50x1",
			flat.Width, flat.Height)
	}
	upright := Shape{snapAsRule: SnapRuleX, Width: 1, MinWidth: 1, MaxWidth: 1}
	snapRuleShape(&upright, 1.25)
	if upright.Width != 0.8 || upright.MinWidth != 0.8 || upright.MaxWidth != 0.8 {
		t.Errorf("limits %v/%v/%v, want 0.8 for all",
			upright.Width, upright.MinWidth, upright.MaxWidth)
	}
}

// A line whose thickness comes from a minimum, with the size left to Fit, is a
// line too (#1436).
func TestSnapRuleShapeThicknessFromMinimum(t *testing.T) {
	flat := Shape{snapAsRule: SnapRuleBoth, MinHeight: 1}
	snapRuleShape(&flat, 1.25)
	if flat.MinHeight != 0.8 || flat.Height != 0 {
		t.Errorf("height %v, min %v, want 0 and 0.8", flat.Height, flat.MinHeight)
	}
	upright := Shape{snapAsRule: SnapRuleBoth, MinWidth: 1, MinHeight: 20}
	snapRuleShape(&upright, 1.25)
	if upright.MinWidth != 0.8 || upright.MinHeight != 20 {
		t.Errorf("minimums %v x %v, want 0.8 x 20", upright.MinWidth, upright.MinHeight)
	}
}

// The minimum of a Fill side is not its thickness: the fill pass stretches it.
func TestSnapRuleShapeFillMinimumIsNotThickness(t *testing.T) {
	flat := Shape{snapAsRule: SnapRuleBoth, Sizing: FillFixed, Height: 1, MinWidth: 0.5}
	snapRuleShape(&flat, 1.25)
	if flat.Height != 0.8 || flat.MinWidth != 0.5 {
		t.Errorf("height %v, min width %v, want 0.8 and 0.5", flat.Height, flat.MinWidth)
	}
	upright := Shape{snapAsRule: SnapRuleBoth, Sizing: FixedFill, Width: 1, MinHeight: 0.5}
	snapRuleShape(&upright, 1.25)
	if upright.Width != 0.8 || upright.MinHeight != 0.5 {
		t.Errorf("width %v, min height %v, want 0.8 and 0.5", upright.Width, upright.MinHeight)
	}
}
