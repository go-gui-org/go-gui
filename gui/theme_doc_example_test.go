package gui_test

import (
	"slices"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// doc:snippet-begin register-theme
//
// Quoted in widget_theme_gen.md and widget_theme_picker.md under
// "Register Your Own Theme".

// registerOceanTheme adds a theme to the list that ThemePicker shows.
func registerOceanTheme() {
	ocean := gui.ThemeDark.WithChanges(func(c *gui.ThemeCfg) {
		c.Name = "ocean" // without a new name it replaces "dark"
		c.ColorAccent = gui.RGB(0, 150, 170)
		c.Radius = 10
	})
	gui.ThemeRegister(ocean)
}

// doc:snippet-end register-theme

// The registered theme is in the list of the picker, the arrow keys
// reach it, and the theme it was made from stays unchanged.
func TestRegisterThemeExample(t *testing.T) {
	t.Cleanup(func() { gui.UnregisterThemeForTest("ocean") })
	registerOceanTheme()

	names := gui.ThemeRegisteredNames()
	pos := slices.Index(names, "ocean")
	if pos < 0 {
		t.Fatalf("names = %v, want ocean in it", names)
	}
	if dark, ok := gui.ThemeGet("dark"); !ok || dark.Cfg.Radius != gui.ThemeDark.Cfg.Radius {
		t.Error("the dark theme changed")
	}

	w := gui.NewTestWindow(t, gui.WindowCfg{Width: 400, Height: 600})
	w.SetTheme(gui.ThemeDark) // the first name in the list
	w.TestRender(func(*gui.Window) gui.View {
		return gui.ThemePicker(gui.ThemePickerCfg{ID: "theme", Focusable: true})
	})
	keys := append([]gui.KeyCode{gui.KeyEnter}, slices.Repeat([]gui.KeyCode{gui.KeyDown}, pos)...)
	for _, key := range keys {
		if err := w.TestKey("theme", key, 0); err != nil {
			t.Fatal(err)
		}
	}
	if got := w.Theme().Name; got != "ocean" {
		t.Errorf("window theme = %q, want ocean", got)
	}
}
