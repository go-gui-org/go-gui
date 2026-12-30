package gui

import "testing"

// A theme can give a quiet text role its own hue (ThemeCfg.ColorText*). Text in
// the theme's own color takes that hue; a caller's color keeps its hue at the
// role's alpha. Sweep from the review of #1758.

// roleHueTheme is ThemeDark with a separate hue for each role under test.
func roleHueTheme(t *testing.T) {
	t.Helper()
	old := guiTheme
	t.Cleanup(func() { guiTheme = old })
	guiTheme.TextStyleSecondary.Color = RGBA(200, 0, 0, 160)
	guiTheme.TextStyleLabel.Color = RGBA(0, 200, 0, 170)
	guiTheme.TextStyleDisabled.Color = RGBA(0, 0, 200, 90)
}

func TestThemedRole(t *testing.T) {
	roleHueTheme(t)
	role := guiTheme.TextStyleSecondary
	for name, base := range map[string]Color{
		"theme color": guiTheme.TextStyleDef.Color,
		"unset":       {},
	} {
		got := themedRole(TextStyle{Color: base}, role).Color
		if got != role.Color {
			t.Errorf("%s: %v, want the role color", name, got)
		}
	}
	got := themedRole(TextStyle{Color: RGB(10, 20, 30)}, role).Color
	if want := RGBA(10, 20, 30, 160); got != want {
		t.Errorf("own color: %v, want %v", got, want)
	}
}

func TestFieldLabelTakesLabelHue(t *testing.T) {
	roleHueTheme(t)
	got := fieldLabelStyle(TextStyle{Color: guiTheme.TextStyleDef.Color})
	if got.Color != guiTheme.TextStyleLabel.Color {
		t.Errorf("label color %v, want the label role's", got.Color)
	}
}
