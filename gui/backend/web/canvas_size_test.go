//go:build js && wasm

package web

import (
	"math"
	"strconv"
	"strings"
	"syscall/js"
	"testing"
)

// The CSS box of the canvas must cover exactly as many device pixels as the
// backing store holds. If not, the browser resamples the frame, and 1 px
// borders change thickness across the window (#1434).
func TestResizeCanvasBackingMatchesCSSBox(t *testing.T) {
	g := js.Global()
	oldDPR := g.Get("devicePixelRatio")
	t.Cleanup(func() { g.Set("devicePixelRatio", oldDPR) })

	noop := js.FuncOf(func(js.Value, []js.Value) any { return nil })
	t.Cleanup(noop.Release)
	rect := js.FuncOf(func(js.Value, []js.Value) any {
		return map[string]any{"left": 0, "top": 0}
	})
	t.Cleanup(rect.Release)

	cases := []struct {
		dpr        float64
		cssW, cssH int
	}{
		{1, 1475, 813},
		{1.100000023841858, 1475, 815},
		{1.25, 1475, 814},
		{1.2999999523162842, 1476, 813},
		{1.2999999523162842, 1477, 901},
		{1.5, 1475, 813},
		{2.5999999046325684, 1203, 867},
	}
	for _, c := range cases {
		g.Set("devicePixelRatio", c.dpr)
		style := g.Get("Object").New()
		canvas := g.Get("Object").New()
		canvas.Set("style", style)
		canvas.Set("getBoundingClientRect", rect)
		ctx := g.Get("Object").New()
		ctx.Set("setTransform", noop)

		b := Backend{canvas: canvas, ctx2d: ctx, dpiScale: 1}
		b.resizeCanvas(c.cssW, c.cssH)
		// GOGUI_DEVICE_SCALE can replace the fixture's ratio.
		dpr := float64(b.dpiScale)

		for _, d := range []struct {
			name string
			css  int
		}{{"width", c.cssW}, {"height", c.cssH}} {
			s := style.Get(d.name).String()
			box, err := strconv.ParseFloat(strings.TrimSuffix(s, "px"), 64)
			if err != nil {
				t.Fatalf("dpr %v: style %s = %q: %v", c.dpr, d.name, s, err)
			}
			phys := canvas.Get(d.name).Int()
			if got := box * dpr; math.Abs(got-float64(phys)) > 1e-3 {
				t.Errorf("dpr %v css %d: %s box = %v device px, backing = %d",
					c.dpr, d.css, d.name, got, phys)
			}
			// The box stays within half a device pixel of the viewport.
			if diff := math.Abs(float64(phys) - float64(d.css)*dpr); diff > 0.5+1e-3 {
				t.Errorf("dpr %v css %d: %s backing = %d, off by %v",
					c.dpr, d.css, d.name, phys, diff)
			}
		}
		// Layout keeps the integer viewport size.
		if b.width != c.cssW || b.height != c.cssH {
			t.Errorf("logical size = %dx%d, want %dx%d",
				b.width, b.height, c.cssW, c.cssH)
		}
	}
}
