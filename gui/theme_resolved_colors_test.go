package gui

import "testing"

// Apps read these five slots off the Theme, not off Theme.Cfg, where an
// unset slot is normal (issue #1432). Every built theme must fill them
// with the same value the widgets paint.
func TestThemeResolvedColorsMatchWidgets(t *testing.T) {
	// A bare Cfg states none of the five, so every fallback runs.
	themes := map[string]Theme{"bare": ThemeMaker(ThemeCfg{})}
	for _, name := range ThemeRegisteredNames() {
		themes[name], _ = ThemeGet(name)
	}
	for name, th := range themes {
		checks := []struct {
			slot      string
			got, want Color
		}{
			{"BorderFocus", th.ColorBorderFocus, th.buttonStyle.Colors.BorderFocus},
			{"Separator", th.ColorSeparator, th.separatorStyle.Colors.Base},
			{"Success", th.ColorSuccess, th.toastStyle.ColorSuccess},
			{"Warning", th.ColorWarning, th.toastStyle.ColorWarning},
			{"Error", th.ColorError, th.toastStyle.ColorError},
		}
		for _, c := range checks {
			if c.got != c.want {
				t.Errorf("%s: Color%s = %v, want %v", name, c.slot, c.got, c.want)
			}
		}
	}
	bare := themes["bare"]
	for slot, c := range map[string]Color{
		"BorderFocus": bare.ColorBorderFocus,
		"Separator":   bare.ColorSeparator,
		"Success":     bare.ColorSuccess,
		"Warning":     bare.ColorWarning,
		"Error":       bare.ColorError,
	} {
		if !c.IsSet() {
			t.Errorf("bare theme leaves Color%s unset", slot)
		}
	}
}

func TestRecolorUpdatesResolvedColors(t *testing.T) {
	got := ThemeDark.WithChanges(func(c *ThemeCfg) {
		c.ColorBorderFocus = Red
		c.ColorSeparator = Green
		c.ColorSuccess = Blue
		c.ColorWarning = Yellow
		c.ColorError = Purple
	})
	if got.ColorBorderFocus != Red || got.ColorSeparator != Green ||
		got.ColorSuccess != Blue || got.ColorWarning != Yellow ||
		got.ColorError != Purple {
		t.Errorf("overrides not applied: %v %v %v %v %v",
			got.ColorBorderFocus, got.ColorSeparator, got.ColorSuccess,
			got.ColorWarning, got.ColorError)
	}

	// Unset slots follow the color they derive from. Dark
	// states its own separator, so it takes a bare theme to check that one.
	moved := ThemeDark.WithChanges(func(c *ThemeCfg) { c.ColorSelect = Red })
	if moved.ColorBorderFocus != Red {
		t.Errorf("ColorBorderFocus = %v, want it to follow select", moved.ColorBorderFocus)
	}
	sep := ThemeMaker(ThemeCfg{ColorBorder: Blue}).WithChanges(func(c *ThemeCfg) { c.ColorBorder = Green })
	if sep.ColorSeparator != Green {
		t.Errorf("ColorSeparator = %v, want it to follow border", sep.ColorSeparator)
	}
}

// A slot the theme states keeps its value when the color it would otherwise
// follow is overridden.
func TestRecolorKeepsStatedResolvedColors(t *testing.T) {
	base := ThemeMaker(ThemeCfg{
		ColorSelect:      Blue,
		ColorBorder:      Blue,
		ColorBorderFocus: Red,
		ColorSeparator:   Green,
	})
	got := base.WithChanges(func(c *ThemeCfg) {
		c.ColorSelect = Yellow
		c.ColorBorder = Yellow
	})
	if got.ColorBorderFocus != Red || got.ColorSeparator != Green {
		t.Errorf("stated slots moved: focus %v, separator %v",
			got.ColorBorderFocus, got.ColorSeparator)
	}
}

// A theme that states no border has a transparent separator, not an unset
// one, and that separator still follows a later border override.
func TestSeparatorWithoutBorder(t *testing.T) {
	bare := ThemeMaker(ThemeCfg{})
	if bare.ColorSeparator != ColorTransparent {
		t.Errorf("ColorSeparator = %v, want transparent", bare.ColorSeparator)
	}
	got := bare.WithChanges(func(c *ThemeCfg) { c.ColorBorder = Green })
	if got.ColorSeparator != Green || got.separatorStyle.Colors.Base != Green {
		t.Errorf("separator = %v, style = %v, want both to follow border",
			got.ColorSeparator, got.separatorStyle.Colors.Base)
	}
}

// A theme that states a transparent separator means it. It must not follow a
// border override, or the recolor disagrees with the next rebuild from Cfg.
func TestStatedTransparentSeparatorStays(t *testing.T) {
	got := ThemeMaker(ThemeCfg{ColorSeparator: ColorTransparent}).WithChanges(func(c *ThemeCfg) { c.ColorBorder = Green })
	for name, th := range map[string]Theme{
		"recolor": got,
		"rebuild": got.WithChanges(func(c *ThemeCfg) { c.SizeBorder = 0 }),
	} {
		if th.ColorSeparator != ColorTransparent {
			t.Errorf("%s: ColorSeparator = %v, want transparent",
				name, th.ColorSeparator)
		}
	}
}
