//go:build darwin && arm64 && !ios

package metal

import (
	"fmt"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/internal/darwinffi"
)

// What the delegate tells gui around a fullscreen transition. Leaving
// fullscreen, the state is reported as soon as the style mask drops the bit,
// with the maximized state saved on the way in: the size limits are still
// lifted then, so AppKit's own answer can be wrong.
func TestFullscreenReport(t *testing.T) {
	for _, c := range []struct {
		name                           string
		transitioning, exiting, fsMask bool
		zoomed, before                 bool
		onResize, wantZoomed           bool
	}{
		{name: "windowed", zoomed: true, onResize: true, wantZoomed: true},
		{name: "fullscreen", fsMask: true, before: true,
			onResize: true, wantZoomed: true},
		{name: "entering, mask not set yet", transitioning: true},
		{name: "exiting, mask still set", transitioning: true, exiting: true,
			fsMask: true, before: true, wantZoomed: true},
		{name: "exiting, capped maximized window", transitioning: true,
			exiting: true, before: true, onResize: true, wantZoomed: true},
		{name: "exiting, was not maximized", transitioning: true,
			exiting: true, zoomed: true, onResize: true},
	} {
		if got := resizeReportsState(c.transitioning, c.exiting,
			c.fsMask); got != c.onResize {
			t.Errorf("%s: report on resize = %v, want %v", c.name, got,
				c.onResize)
		}
		if got := reportedZoom(c.exiting, c.fsMask, c.zoomed,
			c.before); got != c.wantZoomed {
			t.Errorf("%s: zoomed = %v, want %v", c.name, got, c.wantZoomed)
		}
	}
}

// runFullscreenExitTests drives the delegate through an exit from fullscreen on
// a real window, without the animation. Main thread only: it runs from
// TestMain through runMainThreadTests.
func runFullscreenExitTests() {
	pool := darwinffi.PoolPush()
	defer darwinffi.PoolPop(pool)
	gw := gui.NewWindow(gui.WindowCfg{
		State: new(int), Width: 400, Height: 300,
		Decorations:    gui.DecorationHiddenTitlebar,
		TitlebarHeight: 44,
	})
	defer gw.WindowCleanup()
	ws, err := createWindowState(gw)
	if err != nil {
		panic(fmt.Sprintf("fullscreen exit: %v", err))
	}
	defer ws.destroy()
	injectInterfaces(gw, ws)
	ws.setAttachedWindow(gw)

	// What the last frame's view saw.
	var frames int
	var full bool
	var area gui.TitlebarArea
	gw.SetView(func(w *gui.Window) gui.View {
		frames++
		full, area = w.IsFullscreen(), w.TitlebarArea()
		return gui.Column(gui.ContainerCfg{})
	})
	send := func(name string) {
		ws.window.ns.Send(darwinffi.Sel(name), objc.ID(0))
	}

	gui.DispatchWindowState(gw, false, true)
	gw.FrameFn()
	if !full || area != (gui.TitlebarArea{}) {
		panic(fmt.Sprintf("in fullscreen: full %v, area %+v", full, area))
	}

	send("windowWillExitFullScreen:")
	before := frames
	send("windowDidResize:")
	if frames == before || full || area.Height != 44 {
		panic(fmt.Sprintf("resize on the way out: %d frames, full %v, "+
			"area %+v", frames-before, full, area))
	}

	// A resize asked for during the animation waits for its end.
	gw.SetWindowSize(520, 360)
	testRunLoopFor(0.1)
	if w, h := metalWindowGetSize(ws.window); w != 400 || h != 300 {
		panic(fmt.Sprintf("resized during the exit to %dx%d", w, h))
	}

	gw.FrameFn()
	before = frames
	send("windowDidExitFullScreen:")
	gw.FrameFn()
	if frames == before {
		panic("the end of the exit asked for no new layout")
	}
	testRunLoopFor(0.1)
	if w, h := metalWindowGetSize(ws.window); w != 520 || h != 360 {
		panic(fmt.Sprintf("size after the exit is %dx%d, want 520x360", w, h))
	}
}
