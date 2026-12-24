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
	truncated := truncatedFilterWindow(t)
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
			if b.filterFBO == 0 {
				// beginFilter gave up before it changed the function.
				t.Fatal("no filter framebuffer: the case would prove nothing")
			}
			b.endFilter()
			gogl.BindFramebuffer(gogl.FRAMEBUFFER, rt.fbo)
			b.drawRect(half)
		}, [4]byte{128, 128, 128, 255}},
		// The layer holds alpha a², which the composite applies to the color.
		{"inside a filter", func() {
			b.msaaMain.fbo = rt.fbo // endFilter composites into this
			defer func() { b.msaaMain.fbo = 0 }()
			b.beginFilter(&gui.RenderCmd{Layers: 1})
			b.drawRect(half)
			b.endFilter()
		}, [4]byte{32, 32, 32, 255}},
		// A stream that stops inside a filter must not leave the function of
		// the filter for the next frame.
		{"after a truncated filter", func() {
			b.renderersDraw(truncated)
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

// TestTransparentClearPremultiplied: the clear of a Transparent window writes
// premultiplied color, as the compositor reads it (#1663). An opaque window keeps
// the straight color: WindowCfg.BgColor documents that its alpha is discarded
// there, so a multiply would darken it.
func TestTransparentClearPremultiplied(t *testing.T) {
	b := newBatchProbeBackend(t)
	rt := newReadbackTarget(t, b)
	saved := b.msaaMain
	defer func() { b.msaaMain = saved }()
	for _, tc := range []struct {
		name        string
		transparent bool
		bg          gui.Color
		want        []byte // RGB, or RGBA when alpha is checked
	}{
		{"white half alpha", true, gui.RGBA(255, 255, 255, 128), []byte{128, 128, 128, 128}},
		{"color half alpha", true, gui.RGBA(200, 100, 50, 128), []byte{100, 50, 25, 128}},
		{"unset", true, gui.Color{}, []byte{0, 0, 0, 0}},
		{"opaque color", true, gui.RGB(200, 100, 50), []byte{200, 100, 50, 255}},
		{"opaque window", false, gui.RGBA(255, 255, 255, 128), []byte{255, 255, 255}},
	} {
		// No view and no FrameFn: with no render commands, the frame is only
		// the clear.
		w := newBackendTestWindow(t, gui.WindowCfg{
			State: new(int), Width: 64, Height: 64,
			Transparent: tc.transparent, BgColor: tc.bg,
		})
		// drawFrame draws into msaaMain. resolveChecked keeps a refused
		// resolve from deleting the framebuffer of the test.
		b.msaaMain = msaaTarget{fbo: rt.fbo, resolveChecked: true}
		px := pixelAt(b, rt.render(b, func() { b.drawFrame(w) }),
			int(b.physW)/2, int(b.physH)/2)
		for i := range tc.want {
			if d := int(px[i]) - int(tc.want[i]); d < -1 || d > 1 {
				t.Errorf("%s: pixel = %v, want %v", tc.name, px, tc.want)
				break
			}
		}
	}
}

// truncatedFilterWindow returns a window whose render stream opens a filter and
// never ends it.
func truncatedFilterWindow(t *testing.T) *gui.Window {
	t.Helper()
	w := newBackendTestWindow(t, gui.WindowCfg{State: new(int), Width: 64, Height: 64})
	w.SetView(func(_ *gui.Window) gui.View {
		return gui.Column(gui.ContainerCfg{
			ColorFilter: gui.ColorFilterGrayscale(),
			Content:     []gui.View{gui.Rectangle(gui.RectangleCfg{Width: 32, Height: 32, Color: gui.Blue})},
		})
	})
	w.FrameFn()
	begins, ends := 0, 0
	cmds := w.Renderers()
	for i := range cmds {
		switch cmds[i].Kind {
		case gui.RenderFilterBegin:
			begins++
		case gui.RenderFilterEnd:
			ends++
			cmds[i] = gui.RenderCmd{Kind: gui.RenderRect} // draws nothing
		}
	}
	if begins == 0 || ends == 0 {
		t.Fatalf("stream has %d filter begins and %d ends, want both", begins, ends)
	}
	return w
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
