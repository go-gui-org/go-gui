package main

import (
	"image"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func TestMainViewNoPanic(t *testing.T) {
	t.Parallel()
	gui.SetTheme(gui.ThemeDark)
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State:  &MainState{},
		Width:  400,
		Height: 300,
	})
	_ = mainView(w).GenerateLayout(w)
}

func TestBesidePoint(t *testing.T) {
	t.Parallel()
	work := image.Rect(0, 25, 1600, 1000)
	frame := gui.Insets{Top: 28, Right: 2, Bottom: 2, Left: 2}
	child := image.Pt(250, 150)
	for _, c := range []struct {
		name   string
		opener image.Rectangle
		work   image.Rectangle
		child  image.Point
		want   image.Point
	}{
		// Opener's frame right edge 502, child's content 2 further in.
		{"right", image.Rect(100, 100, 500, 400), work, child,
			image.Pt(504, 100)},
		// No room on the right: child's frame ends where the opener's begins.
		{"left", image.Rect(1100, 100, 1500, 400), work, child,
			image.Pt(846, 100)},
		{"no room either side", image.Rect(100, 100, 1500, 400), work, child,
			image.Pt(1348, 100)},
		{"above the work area", image.Rect(100, 30, 500, 330), work, child,
			image.Pt(504, 53)},
		{"below the work area", image.Rect(100, 950, 500, 1250), work, child,
			image.Pt(504, 848)},
		{"wider than the work area", image.Rect(10, 100, 190, 400),
			image.Rect(0, 25, 200, 1000), child, image.Pt(2, 100)},
		// An opener dragged partly off screen, past a panel on either side.
		{"opener off the left", image.Rect(-350, 100, 50, 400),
			image.Rect(80, 0, 1600, 1000), child, image.Pt(82, 100)},
		{"opener off the right", image.Rect(1900, 100, 2300, 400), work, child,
			image.Pt(1348, 100)},
		// Scale 1.5: the caller scales every size, and a monitor left of the
		// primary one has negative coordinates.
		{"scale 1.5, negative", image.Rect(-1800, 100, -1200, 550),
			image.Rect(-1920, 0, 0, 1040), image.Pt(375, 225),
			image.Pt(-1196, 100)},
	} {
		if got := besidePoint(c.opener, c.child, frame, c.work); got != c.want {
			t.Errorf("%s: besidePoint = %v, want %v", c.name, got, c.want)
		}
	}
}
