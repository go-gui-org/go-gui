package main

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func TestMainViewNoPanic(t *testing.T) {
	t.Parallel()
	gui.SetTheme(gui.ThemeDark.WithPadding(false))
	w := gui.NewTestWindow(t, gui.WindowCfg{
		Width:  800,
		Height: 800,
	})
	_ = mainView(w).GenerateLayout(w)

}
