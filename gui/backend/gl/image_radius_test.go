//go:build !js && !darwin && !android && !cgo

package gl

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// The BgColor fill behind a rounded image is rounded too (#1707): a
// square fill shows as square corners around the image.
func TestDrawImageRoundedBgColor(t *testing.T) {
	src := gui.UseImage("gl-test-radius", 1, 1, []byte{255, 0, 0, 255})
	if src == "" {
		t.Fatal("UseImage refused the buffer")
	}
	t.Cleanup(func() { gui.DropImage("gl-test-radius") })

	b := newBatchProbeBackend(t)
	rt := newReadbackTarget(t, b)
	const side = 32
	px := rt.render(b, func() {
		b.drawImage(&gui.RenderCmd{
			Kind: gui.RenderImage, W: side, H: side, Resource: src,
			Opacity: 1, Color: gui.RGB(0, 255, 0), ClipRadius: 12,
		})
	})

	if got := pixelAt(b, px, 0, 0); got[0] != 0 || got[1] != 0 {
		t.Errorf("corner = %v, want the black page", got)
	}
	mid := int(side / 2 * b.dpiScale)
	if got := pixelAt(b, px, mid, mid); got[0] != 255 || got[1] != 0 {
		t.Errorf("center = %v, want the red image", got)
	}
}
