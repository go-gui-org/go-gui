package main

import (
	"fmt"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func TestMainViewNoPanic(t *testing.T) {
	t.Parallel()
	gui.SetTheme(gui.ThemeDark)
	items := make([]gui.ListboxOption, 0, 10)
	for i := 1; i <= 10; i++ {
		id := fmt.Sprintf("%05d", i)
		items = append(items, gui.NewListboxOption(id, id+" text", id))
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State:  &App{Items: items},
		Width:  240,
		Height: 420,
	})
	_ = mainView(w).GenerateLayout(w)

}
