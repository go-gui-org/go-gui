package gui

import (
	"testing"
	"time"
)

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

// Theme.With keeps the name, so a row cache keyed on the name kept the old
// detail color. It is keyed on Theme.id.
func TestCachedRowsFollowThemeChange(t *testing.T) {
	red := RGBA(200, 0, 0, 255)
	for _, kind := range []string{"combobox", "palette"} {
		w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
		view := func(vw *Window) View {
			if kind == "palette" {
				CommandPaletteShow("p", vw)
				return CommandPalette(CommandPaletteCfg{ID: "p",
					Items: []CommandPaletteItem{{ID: "a", Label: "a", Detail: "hint"}}})
			}
			StateMap[string, bool](vw, nsCombobox, capModerate).Set("p", true)
			return Combobox(ComboboxCfg{ID: "p",
				Options: []SelectOption{{Label: "a", Value: "a", Detail: "hint"}}})
		}
		w.TestRender(view)
		w.SetTheme(w.Theme().With(func(c *ThemeCfg) {
			c.ColorTextSecondary = red
		}))
		shape := findTextShape(w.TestRender(nil), "hint")
		if shape == nil {
			t.Fatalf("%s: detail missing", kind)
		}
		if got := shape.TC.TextStyle.Color; got != red {
			t.Errorf("%s: detail color %v, want %v", kind, got, red)
		}
	}
}

// A selected item's text is the on-select color, paired with the fill. It can
// equal the body color, and must not then become the page's quiet hue.
func TestSelectedQuietTextKeepsOnSelectColor(t *testing.T) {
	roleHueTheme(t)
	body := guiTheme.TextStyleDef.Color
	alpha := guiTheme.TextStyleSecondary.Color.A

	item := MenuItemText("m", "Copy")
	item.level = 1
	item.shortcutText = "Ctrl+C"
	item.textStyle = guiTheme.TextStyleDef
	item.selected = true
	item.colorTextOnSelect = body
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	layout := w.TestRender(func(*Window) View {
		return menuItem(MenubarCfg{ID: "bar"}, item)
	})
	hint := findTextShape(layout, "Ctrl+C")
	if hint == nil {
		t.Fatal("hint missing")
	}
	want := RGBA(body.R, body.G, body.B, alpha)
	if got := hint.TC.TextStyle.Color; got != want {
		t.Errorf("menu hint %v, want %v", got, want)
	}

	day := time.Date(2026, 3, 11, 0, 0, 0, 0, time.UTC)
	layout = w.TestRender(func(*Window) View {
		return DatePicker(DatePickerCfg{ID: "d", Dates: []time.Time{day},
			MaxDate: day.AddDate(0, 0, -1), ColorTextOnSelect: body})
	})
	number := findTextShape(layout, "11")
	if number == nil {
		t.Fatal("day missing")
	}
	dis := guiTheme.TextStyleDisabled.Color.A
	want = RGBA(body.R, body.G, body.B, dis)
	if got := number.TC.TextStyle.Color; got != want {
		t.Errorf("selected disabled day %v, want %v", got, want)
	}
}

// The row cache is keyed on the text style, so a changed color shows while the
// list is open.
func TestCachedRowsFollowTextStyle(t *testing.T) {
	for _, kind := range []string{"combobox", "palette"} {
		w := NewTestWindow(t, WindowCfg{Width: 800, Height: 600})
		style := guiTheme.TextStyleDef
		view := func(vw *Window) View {
			if kind == "palette" {
				CommandPaletteShow("p", vw)
				return CommandPalette(CommandPaletteCfg{ID: "p",
					TextStyle: style, DetailStyle: style,
					Items: []CommandPaletteItem{{ID: "a", Label: "a", Detail: "hint"}}})
			}
			StateMap[string, bool](vw, nsCombobox, capModerate).Set("p", true)
			return Combobox(ComboboxCfg{ID: "p", TextStyle: style,
				Options: []SelectOption{{Label: "a", Value: "a", Detail: "hint"}}})
		}
		w.TestRender(view)
		style.Color = RGB(200, 0, 0)
		shape := findTextShape(w.TestRender(nil), "hint")
		if shape == nil {
			t.Fatalf("%s: detail missing", kind)
		}
		if got := shape.TC.TextStyle.Color; got.R != 200 || got.G != 0 {
			t.Errorf("%s: detail color %v, want the new hue", kind, got)
		}
	}
}
