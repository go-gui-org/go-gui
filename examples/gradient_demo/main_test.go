package main

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func TestMainViewNoPanic(t *testing.T) {
	t.Parallel()
	gui.SetTheme(gui.ThemeLight.WithPadding(false))
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State:  &App{Direction: gui.GradientToBottom},
		Width:  1000,
		Height: 800,
	})
	_ = mainView(w).GenerateLayout(w)

}
