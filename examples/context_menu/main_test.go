package main

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func TestMainViewNoPanic(t *testing.T) {
	t.Parallel()
	gui.SetTheme(gui.ThemeDark)
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State:  &App{Status: "Right-click anywhere"},
		Width:  500,
		Height: 400,
	})
	_ = mainView(w).GenerateLayout(w)

}
