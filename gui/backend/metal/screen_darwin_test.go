//go:build darwin && arm64 && !ios

package metal

import (
	"fmt"
	"image"
	"slices"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func TestFlipRect(t *testing.T) {
	t.Parallel()
	const desktopH = 1000
	for _, c := range []struct {
		name string
		in   nsRect
		want image.Rectangle
	}{
		{"primary", nsRect{X: 0, Y: 0, W: 1600, H: 1000},
			image.Rect(0, 0, 1600, 1000)},
		// Menu bar at the top, Dock at the bottom.
		{"work area", nsRect{X: 0, Y: 70, W: 1600, H: 905},
			image.Rect(0, 25, 1600, 930)},
		{"left of and above primary",
			nsRect{X: -800, Y: 1000, W: 800, H: 600},
			image.Rect(-800, -600, 0, 0)},
		{"fractions round inward",
			nsRect{X: 0.5, Y: 70.5, W: 1599, H: 904},
			image.Rect(1, 26, 1599, 929)},
	} {
		if got := flipRect(c.in, desktopH); got != c.want {
			t.Errorf("%s: flipRect = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestFrameInsetsOf(t *testing.T) {
	t.Parallel()
	frame := nsRect{X: 100, Y: 200, W: 400, H: 328}
	content := nsRect{X: 100, Y: 200, W: 400, H: 300}
	if got, want := frameInsets(frame, content), (gui.Insets{Top: 28}); got != want {
		t.Errorf("titled = %+v, want %+v", got, want)
	}
	if got := frameInsets(frame, frame); got != (gui.Insets{}) {
		t.Errorf("borderless = %+v, want zeros", got)
	}
}

// CoreGraphics has its own codes for a value it does not know.
func TestCGFields(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name                  string
		vendor, model, serial uint32
		want                  [3]string
	}{
		{"apple", 0x610, 0xA061, 4251086178,
			[3]string{"APP", "A061", "4251086178"}},
		{"unknown vendor", cgUnknownVendor, cgGenericProduct, 0, [3]string{}},
		{"generic product", 0x10AC, cgGenericProduct, 0xFFFFFFFF,
			[3]string{"DEL", "", ""}},
		{"too large", 0x110AC, 0x1A061, 1, [3]string{"", "", "1"}},
	} {
		maker, model, serial := cgFields(c.vendor, c.model, c.serial)
		if got := [3]string{maker, model, serial}; got != c.want {
			t.Errorf("%s: cgFields = %q, want %q", c.name, got, c.want)
		}
	}
}

// runScreenTests checks the two queries against real windows. Main thread
// only: it runs from TestMain through runMainThreadTests.
func runScreenTests() {
	for _, c := range []struct {
		name        string
		decorations int
		titled      bool
	}{
		{"default", decorationDefault, true},
		{"frameless", decorationNone, false},
		{"hidden titlebar", decorationHiddenTitlebar, false},
	} {
		w := metalWindowCreate(c.name, 300, 200, false, c.decorations, false)
		if w == nil {
			panic("metalWindowCreate " + c.name + " failed")
		}
		s, ok := metalWindowScreen(w)
		if !ok {
			panic(c.name + ": no screen for a window on screen")
		}
		if !s.Primary && s.Bounds.Min == (image.Point{}) {
			panic(fmt.Sprintf("%s: screen at the origin is not primary: %+v",
				c.name, s))
		}
		if s.WorkArea.Empty() || !s.WorkArea.In(s.Bounds) || s.DesktopScale != 1 {
			panic(fmt.Sprintf("%s: bad screen %+v", c.name, s))
		}
		// Every display AppKit lists has a name.
		if s.Name == "" || s.Connector != "" {
			panic(fmt.Sprintf("%s: bad description %+v", c.name, s))
		}
		list := metalScreens()
		primaries := 0
		for _, m := range list {
			if m.Primary {
				primaries++
			}
		}
		if !slices.Contains(list, s) || primaries != 1 {
			panic(fmt.Sprintf("%s: screens %+v, window on %+v", c.name, list, s))
		}
		in, ok := metalWindowFrameInsets(w)
		if !ok || (in.Top > 0) != c.titled ||
			in.Left != 0 || in.Right != 0 || in.Bottom != 0 {
			panic(fmt.Sprintf("%s: insets %+v, %v", c.name, in, ok))
		}
		metalWindowDestroy(w)
	}
}
