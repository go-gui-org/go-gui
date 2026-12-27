package gui

import (
	"strings"
	"testing"
)

// textColorSettings pairs each text color setting with the role it
// colors and with the fill color the role follows when it is unset.
var textColorSettings = []struct {
	name string
	set  func(*ThemeCfg, Color)
	fill func(*ThemeCfg, Color)
	role func(*Theme) TextStyle
}{
	{"error",
		func(c *ThemeCfg, v Color) { c.ColorTextError = v },
		func(c *ThemeCfg, v Color) { c.ColorError = v },
		func(t *Theme) TextStyle { return t.TextStyleError }},
	{"success",
		func(c *ThemeCfg, v Color) { c.ColorTextSuccess = v },
		func(c *ThemeCfg, v Color) { c.ColorSuccess = v },
		func(t *Theme) TextStyle { return t.TextStyleSuccess }},
	{"warning",
		func(c *ThemeCfg, v Color) { c.ColorTextWarning = v },
		func(c *ThemeCfg, v Color) { c.ColorWarning = v },
		func(t *Theme) TextStyle { return t.TextStyleWarning }},
	{"link",
		func(c *ThemeCfg, v Color) { c.ColorTextLink = v },
		func(c *ThemeCfg, v Color) { c.ColorSelect = v },
		func(t *Theme) TextStyle { return t.TextStyleLink }},
}

// TestTextColorSettingIsUsedExactly checks that a stated color reaches
// its own role unchanged, even one too faint to read, that nothing else
// about any role moves, and that the debug check reports the faint text.
func TestTextColorSettingIsUsedExactly(t *testing.T) {
	faint := RGB(200, 200, 200)
	for _, tc := range textColorSettings {
		t.Run(tc.name, func(t *testing.T) {
			th := ThemeLight.WithChanges(func(c *ThemeCfg) { tc.set(c, faint) })
			for _, other := range textColorSettings {
				want := other.role(&ThemeLight)
				if other.name == tc.name {
					want.Color = faint
				}
				if got := other.role(&th); got != want {
					t.Errorf("%s = %+v, want %+v", other.name, got, want)
				}
			}
			if th.ColorError != ThemeLight.ColorError ||
				th.ColorSuccess != ThemeLight.ColorSuccess ||
				th.ColorWarning != ThemeLight.ColorWarning ||
				th.ColorSelect != ThemeLight.ColorSelect {
				t.Error("a fill color moved with the text color")
			}

			w := NewTestWindow(t, WindowCfg{})
			w.SetTheme(th)
			w.SetView(func(_ *Window) View {
				return Column(ContainerCfg{Sizing: FillFill})
			})
			found := w.TestFindings(DebugLowContrast)
			if len(found) != 1 || !strings.Contains(found[0], tc.name) {
				t.Errorf("want one low-contrast finding naming %s, got %q", tc.name, found)
			}
		})
	}
}

// TestTextColorSettingSurvivesLaterChanges checks what a direct write to
// the finished theme cannot do: the color stays when the fill it would
// follow, or any other setting, changes later.
func TestTextColorSettingSurvivesLaterChanges(t *testing.T) {
	want := RGB(90, 20, 110)
	for _, tc := range textColorSettings {
		t.Run(tc.name, func(t *testing.T) {
			th := ThemeLight.WithChanges(func(c *ThemeCfg) { tc.set(c, want) }).
				WithChanges(func(c *ThemeCfg) { tc.fill(c, RGB(10, 90, 60)) }).
				WithChanges(func(c *ThemeCfg) { c.TextStyleDef.Size = 20 })
			if got := tc.role(&th); !got.Color.Eq(want) || got.Size != 20 {
				t.Errorf("color %v size %v, want %v size 20", got.Color, got.Size, want)
			}

			// Taking the setting away makes the text follow the fill again.
			back := th.WithChanges(func(c *ThemeCfg) { tc.set(c, Color{}) })
			follow := readableOnPage(RGB(10, 90, 60), back.ColorBackground, back.ColorPanel)
			if got := tc.role(&back).Color; !got.Eq(follow) {
				t.Errorf("unset again = %v, want %v", got, follow)
			}
		})
	}
}

// TestTextColorLinkReachesWidgets checks the link setting where a user
// sees it: a rich text link and a markdown link.
func TestTextColorLinkReachesWidgets(t *testing.T) {
	prev := currentDefaultTheme()
	t.Cleanup(func() { SetTheme(prev) })
	want := RGB(90, 20, 110)
	SetTheme(ThemeLight.WithChanges(func(c *ThemeCfg) { c.ColorTextLink = want }))
	if got := RichLink("a", "https://example.com", TextStyle{}).Style.Color; !got.Eq(want) {
		t.Errorf("RichLink = %v, want %v", got, want)
	}
	if got := DefaultMarkdownStyle().LinkColor; !got.Eq(want) {
		t.Errorf("markdown link = %v, want %v", got, want)
	}
}
