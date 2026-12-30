package gui_test

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// doc:snippet-begin badge-border
// The badge guide quotes this function. A test in examples/showcase fails
// when the two differ.

func paidBadge() gui.View {
	return gui.Badge(gui.BadgeCfg{
		Label:      "Paid",
		Variant:    gui.BadgeSuccess,
		Fill:       gui.BadgeFillTinted,
		SizeBorder: gui.BorderThin,
	})
}

// doc:snippet-end badge-border

// The quoted code must draw the border that the guide describes, not only
// compile.
func TestBadgeGuideSnippet(t *testing.T) {
	w := &gui.Window{}
	theme := gui.CurrentTheme()
	if theme.SizeBorder <= 0 {
		t.Fatal("the theme needs a border for this test")
	}
	shape := paidBadge().GenerateLayout(w).Shape
	if shape.SizeBorder != theme.SizeBorder {
		t.Errorf("border width = %v, want %v", shape.SizeBorder, theme.SizeBorder)
	}
	if !shape.ColorBorder.IsSet() {
		t.Error("border color is not set")
	}
	if !shape.Color.Eq(theme.ColorSuccessSubtle.Over(theme.ColorPanel)) {
		t.Errorf("fill = %v, want the success tint", shape.Color)
	}
}
