package soft

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// The BgColor fill behind a rounded image is rounded too (#1707): a
// square fill shows as square corners around the image.
func TestDrawImageRoundedBgColor(t *testing.T) {
	src := gui.UseImage("soft-test-radius", 1, 1, []byte{255, 0, 0, 255})
	if src == "" {
		t.Fatal("UseImage refused the buffer")
	}
	t.Cleanup(func() { gui.DropImage("soft-test-radius") })

	r := newRenderer(32, 32, 1)
	r.drawAll([]gui.RenderCmd{{
		Kind: gui.RenderImage, W: 32, H: 32, Resource: src, Opacity: 1,
		Color: gui.RGB(0, 255, 0), ClipRadius: 12,
	}})

	if red, green, _, _ := at(r.buf.img, 0, 0); red != 0 || green != 0 {
		t.Errorf("corner r=%d g=%d, want the black page", red, green)
	}
	if red, green, _, _ := at(r.buf.img, 16, 16); red != 255 || green != 0 {
		t.Errorf("center r=%d g=%d, want the red image", red, green)
	}
}
