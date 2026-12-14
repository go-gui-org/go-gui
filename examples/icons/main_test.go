package main

import (
	"os"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func TestMainViewNoPanic(t *testing.T) {
	gui.SetTheme(gui.ThemeDark)
	w := gui.NewTestWindow(t, gui.WindowCfg{State: &App{}, Width: 560, Height: 560})
	_ = mainView(w).GenerateLayout(w)
}

// customIcon names the registered family, and the view draws the
// custom icon beside the built-in ones.
func TestCustomIcon(t *testing.T) {
	data, err := os.ReadFile("../../gui/assets/feathericon.ttf")
	if err != nil {
		t.Fatal(err)
	}
	icon := customIcon(data, "feathericon", gui.IconHome)
	want := gui.IconCfg{Glyph: gui.IconHome, Family: "feathericon"}
	if icon != want {
		t.Fatalf("customIcon = %+v, want %+v", icon, want)
	}
	gui.SetTheme(gui.ThemeDark)
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: &App{Custom: icon}, Width: 560, Height: 560,
	})
	_ = mainView(w).GenerateLayout(w)
}
