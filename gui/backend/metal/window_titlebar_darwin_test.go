//go:build darwin && arm64 && !ios

package metal

import (
	"fmt"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/go-gui-org/go-gui/gui/internal/darwinffi"
)

func TestWindowButtonOrigins(t *testing.T) {
	button := func(x float64) nsRect { return nsRect{X: x, Y: 9, W: 14, H: 14} }
	ltr := [3]nsRect{button(9), button(32), button(55)}
	rtl := [3]nsRect{button(477), button(454), button(431)}
	for _, c := range []struct {
		name   string
		strip  float64
		frames [3]nsRect
		want   [3]nsPoint
	}{
		{"own height", 32, ltr, [3]nsPoint{{9, 9}, {32, 9}, {55, 9}}},
		{"higher", 44, ltr, [3]nsPoint{{15, 15}, {38, 15}, {61, 15}}},
		{"right to left", 44, rtl, [3]nsPoint{{471, 15}, {448, 15}, {425, 15}}},
	} {
		got := windowButtonOrigins(500, c.strip, c.strip, c.frames)
		if got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
		// A second call must not move them again.
		for i := range c.frames {
			c.frames[i].X, c.frames[i].Y = got[i].X, got[i].Y
		}
		if again := windowButtonOrigins(500, c.strip, c.strip, c.frames); again != got {
			t.Errorf("%s: second call moved the buttons to %v", c.name, again)
		}
	}
}

// Right-to-left buttons are reserved at the right edge, not the left.
func TestTrafficLightInsets(t *testing.T) {
	button := func(x float64) nsRect { return nsRect{X: x, W: 14, H: 14} }
	for _, c := range []struct {
		name              string
		closeAt, zoom     nsRect
		leading, trailing float32
	}{
		{"left to right", button(15), button(61), 61 + 14 + trafficLightGap, 0},
		{"right to left", button(471), button(425), 0, 500 - 425 + trafficLightGap},
	} {
		lead, trail := trafficLightInsets(500, c.closeAt, c.zoom)
		if lead != c.leading || trail != c.trailing {
			t.Errorf("%s: got %v, %v, want %v, %v", c.name, lead, trail,
				c.leading, c.trailing)
		}
	}
}

// runTitlebarHeightTests checks a set title bar height against a real
// window. Main thread only: it runs from TestMain through
// runMainThreadTests.
func runTitlebarHeightTests() {
	pool := darwinffi.PoolPush()
	defer darwinffi.PoolPop(pool)
	for _, hidden := range []bool{false, true} {
		w := metalWindowCreate("height", 400, 300, false,
			decorationHiddenTitlebar, hidden)
		if w == nil {
			panic("metalWindowCreate titlebar height failed")
		}
		// High enough that the buttons leave AppKit's own title bar.
		const height = 64
		metalWindowSetTitlebarHeight(w, height)
		if hidden {
			metalWindowShow(w)
		}
		check := func(when string) {
			_, lead, trail, _ := metalWindowTitlebarArea(w)
			for kind := range 3 {
				b := w.ns.Send(darwinffi.Sel("standardWindowButton:"), kind)
				r := objc.Send[nsRect](b, darwinffi.Sel("convertRect:toView:"),
					objc.Send[nsRect](b, sels.bounds), objc.ID(0))
				top := objc.Send[nsRect](w.ns, sels.frame).H - (r.Y + r.H/2)
				if top != height/2 {
					panic(fmt.Sprintf("%s (hidden %v): button %d is centered "+
						"%v points below the top, want %v", when, hidden, kind,
						top, height/2))
				}
				// The view under the pointer must be the button itself.
				at := nsPoint{r.X + r.W/2, r.Y + 1}
				content := w.ns.Send(sels.contentView)
				if hit := content.Send(darwinffi.Sel("superview")).
					Send(darwinffi.Sel("hitTest:"), at); hit != b {
					panic(fmt.Sprintf("%s (hidden %v): a click on button %d "+
						"goes to another view", when, hidden, kind))
				}
				if kind != nsWindowZoomButton {
					continue
				}
				// The side with the buttons is the only one reserved. It
				// depends on the text direction the test process runs in.
				width := objc.Send[nsRect](w.ns, sels.frame).W
				want := [2]float32{float32(r.X+r.W) + trafficLightGap, 0}
				if r.X > width/2 {
					want = [2]float32{0, float32(width-r.X) + trafficLightGap}
				}
				if got := [2]float32{lead, trail}; got != want {
					panic(fmt.Sprintf("%s (hidden %v): insets %v, want %v",
						when, hidden, got, want))
				}
			}
			// The rest of the strip stays the app's.
			content := w.ns.Send(sels.contentView)
			top := objc.Send[nsRect](w.ns, sels.frame).H
			for _, y := range []float64{4, height - 4} {
				if hit := content.Send(darwinffi.Sel("superview")).
					Send(darwinffi.Sel("hitTest:"), nsPoint{200, top - y}); hit != content {
					panic(fmt.Sprintf("%s (hidden %v): a click %v points below "+
						"the top does not reach the app", when, hidden, y))
				}
			}
		}
		check("at the start")
		metalWindowSetTitle(w, "another title")
		check("after a new title")
		w.ns.Send(darwinffi.Sel("setContentSize:"), nsSize{W: 520, H: 360})
		check("after a resize")
		testRunLoopFor(0.1)
		check("after the run loop")
		// AppKit lays out the title bar again for a new appearance. The
		// window follows the app until it is pinned.
		for _, dark := range []bool{true, false, true} {
			testSetAppAppearanceDark(dark)
			check(fmt.Sprintf("after the app turned dark %v", dark))
			testRunLoopFor(0.05)
			check(fmt.Sprintf("a moment after the app turned dark %v", dark))
		}
		for _, dark := range []bool{false, true, false} {
			metalWindowSetAppearanceDark(w, dark)
			check(fmt.Sprintf("after a pin to dark %v", dark))
			testRunLoopFor(0.05)
			check(fmt.Sprintf("a moment after a pin to dark %v", dark))
		}
		testSharedApp().Send(darwinffi.Sel("setAppearance:"), objc.ID(0))
		// A live resize calls it for each step.
		if n := testing.AllocsPerRun(100, w.placeWindowButtons); n != 0 {
			panic(fmt.Sprintf("placing the buttons allocates %v times", n))
		}
		check("after placing them again")
		metalWindowDestroy(w)
	}
}

func testSharedApp() objc.ID {
	return darwinffi.Class("NSApplication").Send(darwinffi.Sel("sharedApplication"))
}

// testSetAppAppearanceDark changes what every window without a pin
// follows, as a light or dark switch of the system does.
func testSetAppAppearanceDark(dark bool) {
	name := "NSAppearanceNameAqua"
	if dark {
		name = "NSAppearanceNameDarkAqua"
	}
	testSharedApp().Send(darwinffi.Sel("setAppearance:"),
		darwinffi.Class("NSAppearance").Send(darwinffi.Sel("appearanceNamed:"),
			darwinffi.NSString(name)))
}
