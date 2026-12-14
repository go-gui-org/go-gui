package main

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func TestMainViewNoPanic(t *testing.T) {
	t.Parallel()
	gui.SetTheme(gui.ThemeDark)
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State:  &App{WeekdaysLen: "one"},
		Width:  1200,
		Height: 950,
	})
	_ = mainView(w).GenerateLayout(w)

}

// The bound and predicate options build without a panic too. Not
// parallel: both tests set the global theme and build against it, and
// two at once race under -race.
func TestMainViewBoundsNoPanic(t *testing.T) {
	gui.SetTheme(gui.ThemeDark)
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: &App{WeekdaysLen: "one",
			DisablePast: true, Next60Days: true, BlockThirteens: true,
			MarkPaydays: true},
		Width:  1200,
		Height: 950,
	})
	_ = mainView(w).GenerateLayout(w)
}
