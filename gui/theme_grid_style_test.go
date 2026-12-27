package gui

import "testing"

// TestCurrentDataGridStyle checks the function that replaced the
// exported variable: it follows a theme change and a Themed subtree, and
// a write to its result reaches nothing.
func TestCurrentDataGridStyle(t *testing.T) {
	prev := currentDefaultTheme()
	t.Cleanup(func() { SetTheme(prev) })

	thick := ThemeDark.WithChanges(func(c *ThemeCfg) { c.SizeBorder = 3 })
	SetTheme(thick)
	got := CurrentDataGridStyle()
	if got.SizeBorder != 3 || got.SizeBorderFilter != 3 {
		t.Fatalf("borders = %v and %v, want 3", got.SizeBorder, got.SizeBorderFilter)
	}

	got.SizeBorder = 33
	if again := CurrentDataGridStyle(); again.SizeBorder != 3 {
		t.Errorf("a write to the result changed the style: %v", again.SizeBorder)
	}

	w := NewTestWindow(t, WindowCfg{Width: 100, Height: 100})
	var inside, outside float32
	thin := ThemeDark.WithChanges(func(c *ThemeCfg) { c.SizeBorder = 0 })
	w.TestRender(func(*Window) View {
		outside = CurrentDataGridStyle().SizeBorder
		return Themed(thin, func(*Window) View {
			inside = CurrentDataGridStyle().SizeBorder
			return Text(TextCfg{Text: "x"})
		})
	})
	if outside != 3 || inside != 0 {
		t.Errorf("outside %v, inside the Themed subtree %v, want 3 and 0", outside, inside)
	}
}
