//go:build !wasm

package soft

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// Layout snaps line widths to the device scale, which a window learns when a
// frame is drawn. A new scale must rebuild the layout (#1436).
func TestRendererScaleChangeRebuildsLayout(t *testing.T) {
	w := newBackendTestWindow(t, gui.WindowCfg{Width: 100, Height: 100, State: new(int)})
	lr, err := NewRenderer(w, 1.25)
	if err != nil {
		t.Fatal(err)
	}
	defer lr.Release()
	builds := 0
	w.SetView(func(*gui.Window) gui.View {
		builds++
		return gui.Column(gui.ContainerCfg{Sizing: gui.FillFill})
	})
	// frame runs one frame as a backend loop does, and reports whether it
	// rebuilt the view.
	frame := func() bool {
		before := builds
		w.FrameFn()
		if _, err := lr.Draw(w, 125, 125); err != nil {
			t.Fatal(err)
		}
		return builds > before
	}
	frame() // first frame: the scale is not known yet
	if !frame() {
		t.Error("no rebuild after the first draw set the scale")
	}
	if frame() {
		t.Error("rebuild with no scale change")
	}
	if err := lr.SetScale(1.5); err != nil {
		t.Fatal(err)
	}
	frame()
	if !frame() {
		t.Error("no rebuild after the scale changed")
	}
}
