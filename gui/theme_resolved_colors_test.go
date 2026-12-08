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

func TestWithColorsUpdatesResolvedColors(t *testing.T) {
	got := ThemeDark.WithColors(ColorOverrides{
		ColorBorderFocus: Red,
		ColorSeparator:   Green,
		ColorSuccess:     Blue,
		ColorWarning:     Yellow,
		ColorError:       Purple,
	})
	if got.ColorBorderFocus != Red || got.ColorSeparator != Green ||
		got.ColorSuccess != Blue || got.ColorWarning != Yellow ||
		got.ColorError != Purple {
		t.Errorf("overrides not applied: %v %v %v %v %v",
			got.ColorBorderFocus, got.ColorSeparator, got.ColorSuccess,
			got.ColorWarning, got.ColorError)
	}

	// Derived slots follow their parent while the two still agree. Dark
	// states its own separator, so it takes a bare theme to check that one.
	moved := ThemeDark.WithColors(ColorOverrides{ColorSelect: Red})
	if moved.ColorBorderFocus != Red {
		t.Errorf("ColorBorderFocus = %v, want it to follow select", moved.ColorBorderFocus)
	}
	sep := ThemeMaker(ThemeCfg{ColorBorder: Blue}).
		WithColors(ColorOverrides{ColorBorder: Green})
	if sep.ColorSeparator != Green {
		t.Errorf("ColorSeparator = %v, want it to follow border", sep.ColorSeparator)
	}
}

// A slot the theme states keeps its value when the color it would otherwise
// follow is overridden.
func TestWithColorsKeepsStatedResolvedColors(t *testing.T) {
	base := ThemeMaker(ThemeCfg{
		ColorSelect:      Blue,
		ColorBorder:      Blue,
		ColorBorderFocus: Red,
		ColorSeparator:   Green,
	})
	got := base.WithColors(ColorOverrides{
		ColorSelect: Yellow,
		ColorBorder: Yellow,
	})
	if got.ColorBorderFocus != Red || got.ColorSeparator != Green {
		t.Errorf("stated slots moved: focus %v, separator %v",
			got.ColorBorderFocus, got.ColorSeparator)
	}
}

// WithPadding and WithBorders rebuild from Cfg, so the resolved fields must
// come out of that rebuild with the recolor intact.
func TestResolvedColorsSurviveRebuild(t *testing.T) {
	recolored := ThemeDark.WithColors(ColorOverrides{
		ColorSelect:    Red,
		ColorSeparator: Green,
		ColorSuccess:   Blue,
		ColorWarning:   Yellow,
		ColorError:     Purple,
	})
	for name, got := range map[string]Theme{
		"WithBorders": recolored.WithBorders(false),
		"strip":       recolored.WithPadding(false),
		"restore":     recolored.WithPadding(false).WithPadding(true),
	} {
		// ColorBorderFocus is not overridden: it follows select.
		if got.ColorBorderFocus != Red || got.ColorSeparator != Green ||
			got.ColorSuccess != Blue || got.ColorWarning != Yellow ||
			got.ColorError != Purple {
			t.Errorf("%s: %v %v %v %v %v", name, got.ColorBorderFocus,
				got.ColorSeparator, got.ColorSuccess, got.ColorWarning,
				got.ColorError)
		}
	}
}

// A theme that states no border has a transparent separator, not an unset
// one, and that separator still follows a later border override.
func TestSeparatorWithoutBorder(t *testing.T) {
	bare := ThemeMaker(ThemeCfg{})
	if bare.ColorSeparator != ColorTransparent {
		t.Errorf("ColorSeparator = %v, want transparent", bare.ColorSeparator)
	}
	got := bare.WithColors(ColorOverrides{ColorBorder: Green})
	if got.ColorSeparator != Green || got.separatorStyle.Colors.Base != Green {
		t.Errorf("separator = %v, style = %v, want both to follow border",
			got.ColorSeparator, got.separatorStyle.Colors.Base)
	}
}

// A theme that states a transparent separator means it. It must not follow a
// border override, or the recolor disagrees with the next rebuild from Cfg.
func TestStatedTransparentSeparatorStays(t *testing.T) {
	got := ThemeMaker(ThemeCfg{ColorSeparator: ColorTransparent}).
		WithColors(ColorOverrides{ColorBorder: Green})
	for name, th := range map[string]Theme{
		"recolor": got,
		"rebuild": got.WithBorders(false),
	} {
		if th.ColorSeparator != ColorTransparent {
			t.Errorf("%s: ColorSeparator = %v, want transparent",
				name, th.ColorSeparator)
		}
	}
}
