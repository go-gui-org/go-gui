package main

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func TestMainViewNoPanic(t *testing.T) {
	t.Parallel()
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State:  &app{},
		Width:  600,
		Height: 500,
	})
	_ = mainView(w).GenerateLayout(w)

}
