package main

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func TestMainViewNoPanic(t *testing.T) {
	t.Parallel()
	gui.SetTheme(gui.ThemeDark)
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State:  &App{Text: "test text"},
		Width:  400,
		Height: 300,
	})
	_ = mainView(w).GenerateLayout(w)

}
