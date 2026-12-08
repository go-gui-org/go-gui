//go:build js && wasm

package web

import (
	"fmt"
	"slices"
	"strings"
	"syscall/js"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// rectRecorder is a canvas that records fillRect and strokeRect calls
// with the lineWidth in force.
func rectRecorder(t *testing.T) (*Backend, *[]string) {
	t.Helper()
	obj := js.Global().Get("Object").New()
	var calls []string
	rec := func(name string) {
		f := js.FuncOf(func(_ js.Value, a []js.Value) any {
			parts := make([]string, len(a))
			for i, v := range a {
				parts[i] = fmt.Sprintf("%.6g", v.Float())
			}
			s := name + "(" + strings.Join(parts, ",") + ")"
			if name == "strokeRect" {
				s += fmt.Sprintf(" lw=%.6g", obj.Get("lineWidth").Float())
			}
			calls = append(calls, s)
			return nil
		})
		t.Cleanup(f.Release)
		obj.Set(name, f)
	}
	rec("fillRect")
	rec("strokeRect")
	return &Backend{ctx2d: obj}, &calls
}

// Rect edges snap to whole device pixels, and a stroke lies inside its
// box on whole device pixels, as the SDF backends draw it (#1334).
func TestDrawRectSnapsToDevicePixels(t *testing.T) {
	cases := []struct {
		scale float32
		cmd   gui.RenderCmd
		want  string
	}{
		{1, gui.RenderCmd{Kind: gui.RenderRect, Fill: true,
			X: 10.5, Y: 10.25, W: 40, H: 20, Color: gui.RGB(1, 2, 3)},
			"fillRect(11,10,40,20)"},
		// A rule keeps the thickness of a border at every position:
		// device far edge round(14*1.25)=18, 1 px thick (#1434). Edge
		// rounding gave 2 px here.
		{1.25, gui.RenderCmd{Kind: gui.RenderRect, Fill: true, SnapAsRule: gui.SnapRuleBoth,
			X: 8, Y: 13, W: 40, H: 1, Color: gui.RGB(1, 2, 3)},
			"fillRect(8,13.6,40,0.8)"},
		{1, gui.RenderCmd{Kind: gui.RenderStrokeRect, Thickness: 1,
			X: 10, Y: 10.5, W: 40, H: 20, Color: gui.RGB(1, 2, 3)},
			"strokeRect(10.5,11.5,39,19) lw=1"},
		// Device: x 13..63, th 1.25 -> 1 px = 0.8 logical.
		{1.25, gui.RenderCmd{Kind: gui.RenderStrokeRect, Thickness: 1,
			X: 10, Y: 10, W: 40, H: 20, Color: gui.RGB(1, 2, 3)},
			"strokeRect(10.8,10.8,39.2,19.2) lw=0.8"},
		// A box thinner than the line caps the line at half the box, as
		// soft and the SDF quad do, so the stroke stays inside.
		{1, gui.RenderCmd{Kind: gui.RenderStrokeRect, Thickness: 4,
			X: 10, Y: 10, W: 40, H: 2, Color: gui.RGB(1, 2, 3)},
			"strokeRect(10.5,10.5,39,1) lw=1"},
		// An empty box strokes nothing.
		{1, gui.RenderCmd{Kind: gui.RenderStrokeRect, Thickness: 1,
			X: 10, Y: 10, W: 0, H: 20, Color: gui.RGB(1, 2, 3)}, ""},
	}
	for _, c := range cases {
		b, calls := rectRecorder(t)
		b.dpiScale = c.scale
		if c.cmd.Kind == gui.RenderRect {
			b.drawRect(&c.cmd)
		} else {
			b.drawStrokeRect(&c.cmd)
		}
		var want []string
		if c.want != "" {
			want = []string{c.want}
		}
		if !slices.Equal(*calls, want) {
			t.Errorf("scale %v %v: calls %q, want %q",
				c.scale, c.cmd.Kind, *calls, want)
		}
	}
}

// Gradient border strips come from one snapped box and thickness: at
// 1.5 the 1.5 px line is 2 device px on every side, inside the box.
func TestDrawGradientBorderSnapsOnce(t *testing.T) {
	b, calls := rectRecorder(t)
	b.dpiScale = 1.5
	b.drawGradientBorder(&gui.RenderCmd{Kind: gui.RenderGradientBorder,
		X: 10, Y: 10, W: 40, H: 20, Thickness: 1,
		Gradient: &gui.GradientDef{Stops: []gui.GradientStop{
			{Color: gui.RGB(255, 255, 255), Pos: 0},
			{Color: gui.RGB(255, 255, 255), Pos: 1},
		}}})
	want := []string{
		"fillRect(10,10,40,1.33333)",
		"fillRect(10,28.6667,40,1.33333)",
		"fillRect(10,10,1.33333,20)",
		"fillRect(48.6667,10,1.33333,20)",
	}
	if !slices.Equal(*calls, want) {
		t.Errorf("calls %q, want %q", *calls, want)
	}
}
