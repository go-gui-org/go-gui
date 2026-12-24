//go:build windows && !cgo

package gl

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
	gogl "github.com/go-gui-org/go-gui/gui/backend/internal/glbind"
)

// A needless wglMakeCurrent is left out (#1675), a needed one is not.
func TestMakeCurrentOnlyWhenNeeded(t *testing.T) {
	first := newProbeBackend(t)
	second := newProbeBackend(t)
	calls := 0
	makeCurrentFunc = func(hdc, hglrc uintptr) {
		calls++
		wglMakeCurrent(hdc, hglrc)
	}
	defer func() { makeCurrentFunc = wglMakeCurrent }()

	for _, step := range []struct {
		name string
		b    *Backend
		want int // calls
	}{
		{"the other window's context is current", first, 1},
		{"current already", first, 0},
		{"back to the other window", second, 1},
	} {
		calls = 0
		step.b.plat.makeCurrent()
		if calls != step.want || !wglIsCurrent(step.b.plat.hdc, step.b.plat.hglrc) {
			t.Errorf("%s: %d calls, want %d, and the window's context current", step.name, calls, step.want)
		}
	}

	setUp := func(hdc, hglrc uintptr) {
		t.Helper()
		wglMakeCurrent(hdc, hglrc)
		if !wglIsCurrent(hdc, hglrc) {
			t.Fatal("setup: wglMakeCurrent failed")
		}
		calls = 0
	}

	// The context alone is not enough: it can be current with another
	// window's DC.
	setUp(second.plat.hdc, first.plat.hglrc)
	first.plat.makeCurrent()
	if calls != 1 || !wglIsCurrent(first.plat.hdc, first.plat.hglrc) {
		t.Errorf("current with another window's DC: %d calls, want 1, and the window's DC current", calls)
	}

	setUp(0, 0)
	second.plat.makeCurrent()
	if calls != 1 || !wglIsCurrent(second.plat.hdc, second.plat.hglrc) {
		t.Errorf("no context current: %d calls, want 1, and the window's context current", calls)
	}
}

// Two frames that draw nothing but their background: the second one shows.
// Before #1675 the second clear was lost now and then with an Intel driver,
// so this tries it often.
func TestClearOfTheNextFrameIsNotLost(t *testing.T) {
	b := newBatchProbeBackend(t)
	rt := newReadbackTarget(t, b)
	saved := b.msaaMain
	defer func() { b.msaaMain = saved }()
	frame := func(bg gui.Color) func() {
		w := newBackendTestWindow(t, gui.WindowCfg{State: new(int), Width: 64, Height: 64, BgColor: bg})
		return func() {
			b.msaaMain = msaaTarget{fbo: rt.fbo, resolveChecked: true}
			b.drawFrame(w)
		}
	}
	black, orange := frame(gui.RGB(0, 0, 0)), frame(gui.RGB(200, 100, 50))
	want := [4]byte{200, 100, 50, 255}
	const tries = 100
	lost := 0
	var last [4]byte
	for range tries {
		px := pixelAt(b, rt.render(b, func() {
			black()
			b.plat.swap()
			orange()
		}), int(b.physW)/2, int(b.physH)/2)
		if px != want {
			lost++
			last = px
		}
	}
	if lost > 0 {
		t.Errorf("%d of %d frames lost their clear: pixel = %v, want %v", lost, tries, last, want)
	}
	if e := gogl.GetError(); e != gogl.NO_ERROR {
		t.Errorf("GL error 0x%x", e)
	}
}
