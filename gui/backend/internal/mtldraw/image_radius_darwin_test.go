//go:build darwin && arm64

package mtldraw

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// The BgColor fill behind a rounded image is rounded too (#1707): a
// square fill shows as square corners around the image.
func TestDrawImageRoundedBgColor(t *testing.T) {
	src := gui.UseImage("mtl-test-radius", 1, 1, []byte{255, 0, 0, 255})
	if src == "" {
		t.Fatal("UseImage refused the buffer")
	}
	t.Cleanup(func() { gui.DropImage("mtl-test-radius") })

	const side = 32
	o := newOffscreen(t, side)
	b := &Renderer{ctx: o.c, dpiScale: 1,
		textures: newMetalTexCacheLRU(o.c, 4, 0)}
	orthoInto(&b.mvp, side, side)
	b.drawImage(&gui.RenderCmd{
		Kind: gui.RenderImage, W: side, H: side, Resource: src,
		Opacity: 1, Color: gui.RGB(0, 255, 0), ClipRadius: 12,
	})
	px := o.finish(t)

	if r, g, bl := rgbAt(px, side, 0, 0); r != 0 || g != 0 || bl != 0 {
		t.Errorf("corner = %d,%d,%d, want the black page", r, g, bl)
	}
	if r, g, _ := rgbAt(px, side, side/2, side/2); r != 255 || g != 0 {
		t.Errorf("center r=%d g=%d, want the red image", r, g)
	}
}
