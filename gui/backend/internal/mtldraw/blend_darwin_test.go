//go:build darwin && arm64

package mtldraw

import (
	"testing"
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/msl"
	"github.com/go-gui-org/go-gui/gui/internal/darwinffi"
)

// The side of the targets of these tests, in pixels.
const blendSide = 32

// restore binds the solid pipeline and the pixel MVP, as the draw code does
// on a new encoder.
func (o *offscreen) restore() {
	var mvp [16]float32
	orthoInto(&mvp, o.n, o.n)
	o.c.setPipeline(pipeSolid)
	o.c.setMVP(&mvp)
}

// halfRect draws white at alpha 128 over the whole target.
func (o *offscreen) halfRect() {
	o.rect(0, 0, float32(o.n), float32(o.n), gui.RGBA(255, 255, 255, 128))
}

// filtered runs draw inside a filter with no blur and one layer.
func (o *offscreen) filtered(t *testing.T, draw func()) {
	t.Helper()
	if rc := o.c.beginFilter(o.n, o.n); rc != 0 {
		t.Fatalf("beginFilter = %d, want 0", rc)
	}
	o.restore()
	draw()
	o.c.endFilter(0, 1, nil)
	o.restore()
}

// custom draws white at alpha 128 with the custom shader pipeline idx.
func (o *offscreen) custom(idx int32) {
	o.c.setCustomPipeline(idx)
	var mvp, tm [16]float32
	orthoInto(&mvp, o.n, o.n)
	o.c.setMVP(&mvp)
	o.c.setTM(&tm)
	o.c.setFragment0(&tm)
	o.rect(0, 0, float32(o.n), float32(o.n), gui.White)
	o.restore()
}

// centerPixel returns the RGBA value of the center of a blendSide target.
func centerPixel(px []byte) [4]byte {
	i := (blendSide/2*blendSide + blendSide/2) * 4
	return [4]byte{px[i+2], px[i+1], px[i], px[i+3]}
}

// near reports whether got is within 1 of each channel of want.
func near(got, want []byte) bool {
	for i := range want {
		if d := int(got[i]) - int(want[i]); d < -1 || d > 1 {
			return false
		}
	}
	return true
}

// TestWindowBlendAlpha: a translucent draw over an opaque pixel leaves the
// alpha of the window at 1, and one over nothing leaves its own alpha. A
// layer that is not opaque hands that alpha to the compositor, so a lower
// value lets the desktop show through shadows, text and anti-aliased edges
// (#1669). The color channels are premultiplied by the blend itself.
func TestWindowBlendAlpha(t *testing.T) {
	src := msl.BuildCustomDecls("", "float4 frag_color = float4(1.0, 1.0, 1.0, 128.0/255.0);")
	for _, tc := range []struct {
		name string
		draw func(t *testing.T, o *offscreen, custom int32)
		want [4]byte
	}{
		{"over an opaque pixel", func(_ *testing.T, o *offscreen, _ int32) {
			o.halfRect()
		}, [4]byte{128, 128, 128, 255}},
		{"over nothing", func(_ *testing.T, o *offscreen, _ int32) {
			o.c.endMainEncoder(false)
			o.c.beginMainEncoder(0, 0, 0, 0, true)
			o.restore()
			o.halfRect()
		}, [4]byte{128, 128, 128, 128}},
		// A filter draws into its own textures with another blend function,
		// and the window must get its own back.
		{"after a filter", func(t *testing.T, o *offscreen, _ int32) {
			o.filtered(t, func() {})
			o.halfRect()
		}, [4]byte{128, 128, 128, 255}},
		// The layer holds alpha a², which the composite applies to the color.
		{"inside a filter", func(t *testing.T, o *offscreen, _ int32) {
			o.filtered(t, o.halfRect)
		}, [4]byte{32, 32, 32, 255}},
		// A stream that stops inside a filter must not leave the pipelines
		// of the filter for the next frame.
		{"after a truncated filter", func(t *testing.T, o *offscreen, _ int32) {
			if rc := o.c.beginFilter(o.n, o.n); rc != 0 {
				t.Fatalf("beginFilter = %d, want 0", rc)
			}
			o.finish(t)
			o.begin()
			o.halfRect()
		}, [4]byte{128, 128, 128, 255}},
		// The second begin suspends a filter pass, not the main pass. Run
		// with MTL_DEBUG_LAYER=1 to check the pass.
		{"after a nested filter", func(t *testing.T, o *offscreen, _ int32) {
			o.filtered(t, func() { o.filtered(t, func() {}) })
			o.halfRect()
		}, [4]byte{128, 128, 128, 255}},
		{"custom shader", func(_ *testing.T, o *offscreen, idx int32) {
			o.custom(idx)
		}, [4]byte{128, 128, 128, 255}},
		{"custom shader inside a filter", func(t *testing.T, o *offscreen, idx int32) {
			o.filtered(t, func() { o.custom(idx) })
		}, [4]byte{32, 32, 32, 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := newOffscreen(t, blendSide)
			idx := o.c.buildCustomPipeline(src)
			if idx < 0 {
				t.Fatal("custom shader did not build")
			}
			tc.draw(t, o, idx)
			if got := centerPixel(o.finish(t)); !near(got[:], tc.want[:]) {
				t.Errorf("pixel = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestClearColor: the clear of a layer that is not opaque is premultiplied.
// It needs no GPU.
func TestClearColor(t *testing.T) {
	bg := gui.RGBA(255, 255, 255, 51)
	for _, tc := range []struct {
		opaque bool
		want   [4]float32
	}{
		{true, [4]float32{1, 1, 1, 0.2}},
		{false, [4]float32{0.2, 0.2, 0.2, 0.2}},
	} {
		r, g, b, a := clearColor(bg, tc.opaque)
		for i, got := range [4]float32{r, g, b, a} {
			if d := got - tc.want[i]; d < -0.001 || d > 0.001 {
				t.Errorf("opaque %v: clearColor = %v,%v,%v,%v, want %v",
					tc.opaque, r, g, b, a, tc.want)
				break
			}
		}
	}
}

// TestTransparentClearPremultiplied: the clear of a frame on a layer that is
// not opaque writes premultiplied color, as the compositor reads it (#1669).
// An opaque layer keeps the straight color. Vibrancy makes the layer not
// opaque with Config.Transparent unset. The frame runs on a real CAMetalLayer
// and its drawable.
func TestTransparentClearPremultiplied(t *testing.T) {
	pool := darwinffi.PoolPush()
	defer darwinffi.PoolPop(pool)
	loadRenderer()
	dev := objc.ID(msgCall(mtlCreateDevice))
	if dev == 0 {
		t.Skip("no Metal device")
	}
	release(dev)
	layer := newObj(rcls.metalLayer)
	defer release(layer)
	c := newMetalCtx(layer, msl.Source)
	if c == nil {
		t.Fatal("newMetalCtx failed")
	}
	defer c.destroy()
	// The blit below reads the drawable.
	msg(layer, rsel.setFramebufferOnly, 0)
	c.resize(blendSide, blendSide)
	r := &Renderer{ctx: c}

	tex := c.newTexture(blendSide, blendSide, mtlPixelFormatBGRA8Unorm,
		mtlTextureUsageShaderRead, mtlStorageModeShared, 1)
	if tex == 0 {
		t.Fatal("no readback texture")
	}
	defer release(tex)
	setOpaque := darwinffi.Sel("setOpaque:")
	blitEncoder := darwinffi.Sel("blitCommandEncoder")
	copyTexture := darwinffi.Sel("copyFromTexture:toTexture:")
	// Not a constant size, so that px is on the heap: its address goes to
	// Metal as a uintptr (ptr).
	px := make([]byte, c.viewW*c.viewH*4)
	drawn := false

	for _, tc := range []struct {
		name                string
		opaque, transparent bool
		bg                  gui.Color
		want                []byte // RGB, or RGBA when alpha is checked
	}{
		{"white half alpha", false, true, gui.RGBA(255, 255, 255, 128), []byte{128, 128, 128, 128}},
		{"color half alpha", false, true, gui.RGBA(200, 100, 50, 128), []byte{100, 50, 25, 128}},
		{"unset", false, true, gui.Color{}, []byte{0, 0, 0, 0}},
		{"opaque color", false, true, gui.RGB(200, 100, 50), []byte{200, 100, 50, 255}},
		{"opaque window", true, false, gui.RGBA(255, 255, 255, 128), []byte{255, 255, 255}},
		{"vibrancy", false, false, gui.RGBA(255, 255, 255, 128), []byte{128, 128, 128, 128}},
	} {
		w := gui.NewTestWindow(t, gui.WindowCfg{
			State: new(int), Transparent: tc.transparent, BgColor: tc.bg,
		})
		var opaque uintptr
		if tc.opaque {
			opaque = 1
		}
		msg(layer, setOpaque, opaque)
		if !r.beginFrame(w) {
			// A host with no drawable fails on the first frame. Later, it is
			// a fault.
			if !drawn {
				t.Skip("no drawable")
			}
			t.Fatalf("%s: no drawable", tc.name)
		}
		drawn = true
		// The blit goes in the command buffer of the frame, before the
		// drawable is presented. endFrame finds no encoder to end.
		c.endMainEncoder(false)
		blit := objc.ID(msg(c.cmdBuf, blitEncoder))
		msg(blit, copyTexture, uintptr(c.target), uintptr(tex))
		msg(blit, rsel.endEncoding)
		cb := retain(c.cmdBuf)
		c.endFrame()
		msg(cb, rsel.waitUntilCompleted)
		st := msg(cb, rsel.status)
		release(cb)
		if st != mtlCommandBufferStatusCompleted {
			t.Fatalf("%s: command buffer status %d", tc.name, st)
		}
		c.region = [6]uint{0, 0, 0, blendSide, blendSide, 1}
		msg(tex, rsel.getBytes, uintptr(unsafe.Pointer(&px[0])), blendSide*4, ptr(&c.region), 0)
		if got := centerPixel(px); !near(got[:], tc.want) {
			t.Errorf("%s: pixel = %v, want %v", tc.name, got, tc.want)
		}
	}
}
