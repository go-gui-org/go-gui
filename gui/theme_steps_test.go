package gui

import (
	"math"
	"testing"
)

// The steps of every built-in theme, as they were when each theme
// stated them one by one.
func TestBuiltInThemeSteps(t *testing.T) {
	radii := map[string][3]float32{
		"windows": {2, 4, 8}, "windows-dark": {2, 4, 8}, "graphite": {4, 8, 12}}
	for _, name := range ThemeRegisteredNames() {
		th, _ := ThemeGet(name)
		if th.PaddingSmall != PadAll(6) || th.PaddingMedium != PadAll(14) || th.PaddingLarge != PadAll(22) {
			t.Errorf("%s: padding %v %v %v", name, th.PaddingSmall, th.PaddingMedium, th.PaddingLarge)
		}
		want, ok := radii[name]
		if !ok {
			want = [3]float32{4, 6, 12}
		}
		if got := [3]float32{th.RadiusSmall, th.RadiusMedium, th.RadiusLarge}; got != want {
			t.Errorf("%s: radii = %v, want %v", name, got, want)
		}
		if got := [4]float32{th.SpacingTight, th.SpacingSmall, th.SpacingMedium, th.SpacingLarge}; got != [4]float32{2, 6, 14, 28} {
			t.Errorf("%s: gaps = %v", name, got)
		}
	}
}

// One value turns a size off, for all of its steps and in every theme.
// Buttons and fields keep their own padding.
func TestZeroBaseClearsAllSteps(t *testing.T) {
	for _, name := range ThemeRegisteredNames() {
		base, _ := ThemeGet(name)
		th := base.WithChanges(func(c *ThemeCfg) { c.Padding, c.Radius, c.Spacing = PaddingNone, 0, 0 })
		if th.PaddingSmall != PaddingNone || th.PaddingMedium != PaddingNone || th.PaddingLarge != PaddingNone ||
			th.RadiusSmall != 0 || th.RadiusMedium != 0 || th.RadiusLarge != 0 ||
			th.SpacingTight != 0 || th.SpacingSmall != 0 || th.SpacingMedium != 0 || th.SpacingLarge != 0 {
			t.Errorf("%s: a step is left over", name)
		}
		if th.PaddingButton != base.PaddingButton || th.PaddingField != base.PaddingField {
			t.Errorf("%s: button or field padding moved", name)
		}
	}
}

// A theme can state its own proportions. They stay when the base
// changes later, and one step can change alone.
func TestOwnSteps(t *testing.T) {
	th := ThemeDark.WithChanges(func(c *ThemeCfg) {
		c.PaddingSteps = Steps{Small: 0.5, Large: 3}
		c.RadiusSteps.Large = 1
		c.SpacingSteps.Tight = 0.5
		c.TextSteps.XLarge = 20
	}).WithChanges(func(c *ThemeCfg) {
		c.Padding, c.Radius, c.Spacing = NewPadding(10, 20, 10, 20), 9, 10
		c.TextStyleDef.Size = 16
	})
	if th.PaddingSmall != NewPadding(5, 10, 5, 10) || th.PaddingLarge != NewPadding(30, 60, 30, 60) {
		t.Errorf("padding steps = %v, %v", th.PaddingSmall, th.PaddingLarge)
	}
	if th.RadiusSmall != 6 || th.RadiusLarge != 9 {
		t.Errorf("radius steps = %v, %v, want 6, 9", th.RadiusSmall, th.RadiusLarge)
	}
	if th.SpacingTight != 5 || th.SpacingSmall != 4 || th.SpacingLarge != 20 {
		t.Errorf("gaps = %v, %v, %v, want 5, 4, 20", th.SpacingTight, th.SpacingSmall, th.SpacingLarge)
	}
	if th.SizeTextXLarge != 36 || th.SizeTextLarge != 19 {
		t.Errorf("text = %v, %v, want 36, 19", th.SizeTextXLarge, th.SizeTextLarge)
	}
}

// A theme built from scratch without steps gets the built-in ones, and
// changing one of them later leaves the others alone.
func TestUnstatedStepsThenOneChanged(t *testing.T) {
	th := ThemeMaker(ThemeCfg{Padding: PadAll(14), Radius: 6, Spacing: 14}).
		WithChanges(func(c *ThemeCfg) { c.RadiusSteps.Large = 1 })
	if th.RadiusSmall != 4 || th.RadiusLarge != 6 {
		t.Errorf("radius steps = %v, %v, want 4, 6", th.RadiusSmall, th.RadiusLarge)
	}
	if th.PaddingSmall != PadAll(6) || th.SpacingLarge != 28 || th.SizeTextXLarge != 22 {
		t.Errorf("built-in steps lost: %v, %v, %v",
			th.PaddingSmall, th.SpacingLarge, th.SizeTextXLarge)
	}
}

func TestStepOfBadValues(t *testing.T) {
	nan, inf := float32(math.NaN()), float32(math.Inf(1))
	for _, c := range [][2]float32{{nan, 1}, {14, nan}, {inf, 1}, {14, inf}, {14, -1}, {-3, 1}} {
		if got := stepOf(c[0], c[1]); got != 0 {
			t.Errorf("stepOf(%v, %v) = %v, want 0", c[0], c[1], got)
		}
	}
}

// Widgets take their padding from the theme, not from the built-in
// constant of the same name.
func TestSmallPaddingFollowsTheme(t *testing.T) {
	prior := currentDefaultTheme()
	t.Cleanup(func() { SetTheme(prior) })
	SetTheme(ThemeDark.WithChanges(func(c *ThemeCfg) { c.Padding = PadAll(21) })) // small step 9

	var roller DatePickerRollerCfg
	applyRollerDefaults(&roller)
	if roller.Padding != PadAll(9) {
		t.Errorf("date roller padding = %v, want 9", roller.Padding)
	}
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	root := w.TestRender(func(*Window) View { return ThemePicker(ThemePickerCfg{ID: "tp"}) })
	if l, ok := root.FindByID("tp"); !ok || l.Shape.Padding != PadAll(9) {
		t.Errorf("theme picker found %v, want padding 9", ok)
	}
}
