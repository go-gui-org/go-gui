//go:build !js && !darwin && !android && !cgo

package gl

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
	gogl "github.com/go-gui-org/go-gui/gui/backend/internal/glbind"
)

// TestWindowBlendAlpha: a translucent draw over an opaque pixel leaves the
// alpha of the window at 1, and one over nothing leaves its own alpha. A
// Transparent window hands that alpha to the compositor, so a lower value
// lets the desktop show through shadows, text and anti-aliased edges. The
// color channels are premultiplied by the blend itself.
func TestWindowBlendAlpha(t *testing.T) {
	b := newBatchProbeBackend(t)
	rt := newReadbackTarget(t, b)
	side := float32(max(b.physW, b.physH)) / b.dpiScale
	half := &gui.RenderCmd{
		Kind: gui.RenderRect, W: side, H: side, Fill: true,
		Color: gui.RGBA(255, 255, 255, 128),
	}
	for _, tc := range []struct {
		name string
		draw func()
		want [4]byte
	}{
		{"over an opaque pixel", func() { b.drawRect(half) }, [4]byte{128, 128, 128, 255}},
		{"over nothing", func() {
			gogl.ClearColor(0, 0, 0, 0)
			gogl.Clear(gogl.COLOR_BUFFER_BIT)
			b.drawRect(half)
		}, [4]byte{128, 128, 128, 128}},
		// A filter draws into its own textures with another blend function
		// and must put the one for the window back.
		{"after a filter", func() {
			b.beginFilter(&gui.RenderCmd{BlurRadius: 2, Layers: 1})
			b.endFilter()
			gogl.BindFramebuffer(gogl.FRAMEBUFFER, rt.fbo)
			b.drawRect(half)
		}, [4]byte{128, 128, 128, 255}},
	} {
		// No t.Run: the GL context is current on this goroutine's thread.
		px := pixelAt(b, rt.render(b, tc.draw), int(b.physW)/2, int(b.physH)/2)
		for i := range px {
			if d := int(px[i]) - int(tc.want[i]); d < -1 || d > 1 {
				t.Errorf("%s: pixel = %v, want %v", tc.name, px, tc.want)
				break
			}
		}
	}
}

// TestNestedFilterBlend: the blur and color-matrix passes of a filter leave the
// same pixels when a nested filter bracket has set the blend function for the
// window before them.
func TestNestedFilterBlend(t *testing.T) {
	b := newBatchProbeBackend(t)
	rt := newReadbackTarget(t, b)
	// endFilter composites into the draw target of the frame.
	b.msaaMain.fbo = rt.fbo
	defer func() { b.msaaMain.fbo = 0 }()
	side := float32(max(b.physW, b.physH)) / b.dpiScale
	identity := [16]float32{0: 1, 5: 1, 10: 1, 15: 1}
	render := func(nested bool) [4]byte {
		px := rt.render(b, func() {
			b.beginFilter(&gui.RenderCmd{BlurRadius: 2, Layers: 1, ColorMatrix: &identity})
			b.drawRect(&gui.RenderCmd{
				Kind: gui.RenderRect, W: side, H: side, Fill: true,
				Color: gui.RGBA(255, 255, 255, 220),
			})
			if nested {
				blendToWindow() // as the endFilter of the inner bracket leaves it
			}
			b.endFilter()
		})
		return pixelAt(b, px, int(b.physW)/2, int(b.physH)/2)
	}
	single, nested := render(false), render(true)
	if single[0] == 0 {
		t.Fatalf("the filter drew nothing: %v", single)
	}
	if nested != single {
		t.Errorf("after a nested bracket: pixel = %v, want %v", nested, single)
	}
}
