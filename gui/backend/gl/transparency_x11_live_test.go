//go:build linux && !js && !android

package gl

import (
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"

	"github.com/go-gui-org/go-gui/gui"
)

// Live tests of the GL-to-CPU switch for a transparent window (#1645), where
// newX11Pick makes it. tools/glrendertest runs each in its own process under
// Xvfb. TestTransparentSoftFallback pins the decision alone.

// noARGBDisplay makes the EGL display of a real X server look like the driver
// of #1645: the probe reports a hardware renderer, and no GL config has a
// depth-32 visual. It returns a second X connection, which also keeps Xvfb up
// while a window is torn down and opened again.
func noARGBDisplay(t *testing.T) *xgb.Conn {
	t.Helper()
	if os.Getenv("DISPLAY") == "" {
		softSkip(t, "no DISPLAY; the test needs an X server")
	}
	conn, err := xgb.NewConn()
	if err != nil {
		softSkip(t, "x11 connect: %v", err)
	}
	// Registered first, so it runs last, after the window's Destroy.
	t.Cleanup(conn.Close)
	screen := xproto.Setup(conn).DefaultScreen(conn)
	depths := visualDepths(screen.AllowedDepths)
	if _, _, argb, ok := pickSoftVisual(screen.AllowedDepths, screen.RootVisual,
		true); !ok || !argb {
		softSkip(t, "the X screen has no depth-32 visual")
	}

	t.Setenv("GOGUI_RENDERER", "")
	resetAutoProbe(t, func() probeResult { return probeResult{renderer: "Mali-G52"} })
	old := eglInitDisplayNFunc
	eglInitDisplayNFunc = func() (uintptr, []eglConfigVisual, error) {
		dpy, cands, err := old()
		var opaque []eglConfigVisual
		for _, c := range cands {
			if depths[c.visualID] != argbDepth {
				opaque = append(opaque, c)
			}
		}
		if err == nil && len(opaque) == 0 {
			err = errors.New("every GL config has an ARGB visual")
		}
		return dpy, opaque, err
	}
	t.Cleanup(func() { eglInitDisplayNFunc = old })
	return conn
}

// ownCompositorSelection makes conn the compositing manager when the server has
// none. A real compositor is left alone: to take its selection can stop it.
func ownCompositorSelection(t *testing.T, conn *xgb.Conn) {
	t.Helper()
	if hasCompositor(conn, conn.DefaultScreen) {
		return
	}
	wid, err := conn.NewId()
	if err != nil {
		t.Fatalf("x11 new id: %v", err)
	}
	win := xproto.Window(wid)
	screen := xproto.Setup(conn).DefaultScreen(conn)
	xproto.CreateWindow(conn, 0, win, screen.Root, 0, 0, 1, 1, 0,
		xproto.WindowClassInputOnly, 0, 0, nil)
	atom := internAtom(conn, fmt.Sprintf("_NET_WM_CM_S%d", conn.DefaultScreen))
	xproto.SetSelectionOwner(conn, win, atom, xproto.TimeCurrentTime)
	conn.Sync()
	if !hasCompositor(conn, conn.DefaultScreen) {
		softSkip(t, "could not own the compositor selection")
	}
}

// openTransparentX11 opens one Transparent window through newX11.
func openTransparentX11(t *testing.T) *Backend {
	t.Helper()
	w := newBackendTestWindow(t, gui.WindowCfg{
		State: new(int), Width: 64, Height: 64, Transparent: true,
	})
	w.SetView(func(_ *gui.Window) gui.View { return gui.Column(gui.ContainerCfg{}) })
	b, err := newX11(w)
	// No GPU context is the machine's state. Any other error is a failure of
	// the fallback, and must not show as a skip.
	if errors.Is(err, ErrNoGPUContext) {
		softSkip(t, "x11 window: %v", err)
	}
	if err != nil {
		t.Fatalf("x11 window: %v", err)
	}
	t.Cleanup(b.Destroy)
	return b
}

// windowDepth asks the server for the depth of b's window.
func windowDepth(t *testing.T, b *Backend) byte {
	t.Helper()
	geom, err := xproto.GetGeometry(b.plat.conn, xproto.Drawable(b.plat.window)).Reply()
	if err != nil {
		t.Fatalf("GetGeometry: %v", err)
	}
	return geom.Depth
}

// TestTransparentNoARGBUsesSoft: the window must come up on the CPU renderer,
// on a depth-32 visual, with the EGL display released.
func TestTransparentNoARGBUsesSoft(t *testing.T) {
	ownCompositorSelection(t, noARGBDisplay(t))
	terminated := 0
	// eglTerminate is nil until eglInitDisplayNFunc loads EGL.
	if err := loadEGL(); err != nil {
		softSkip(t, "load EGL: %v", err)
	}
	oldTerminate := eglTerminate
	eglTerminate = func(dpy uintptr) uint32 {
		terminated++
		return oldTerminate(dpy)
	}
	t.Cleanup(func() { eglTerminate = oldTerminate })

	softTransparentOnce.Store(false)
	b := openTransparentX11(t)
	if !softTransparentOnce.Load() {
		t.Error("the fallback was not logged")
	}
	if !b.plat.softMode || b.plat.soft == nil {
		t.Fatal("the window is not on the CPU renderer")
	}
	if b.plat.eglDpy != 0 || b.plat.eglContext != 0 {
		t.Errorf("soft window holds EGL state: dpy=%#x context=%#x",
			b.plat.eglDpy, b.plat.eglContext)
	}
	if terminated != 1 {
		t.Errorf("eglTerminate ran %d times, want 1", terminated)
	}
	if d := windowDepth(t, b); d != argbDepth {
		t.Errorf("window depth = %d, want %d", d, argbDepth)
	}
}

// TestTransparentSoftInitFailureFallsBackToGL: the CPU renderer then fails to
// start. GL can still draw, so the window opens on GL, opaque.
func TestTransparentSoftInitFailureFallsBackToGL(t *testing.T) {
	ownCompositorSelection(t, noARGBDisplay(t))
	old := newSoftPresentFunc
	tried := 0
	newSoftPresentFunc = func(*xgb.Conn, xproto.Window, byte, *gui.Window, float32) (*softPresent, error) {
		tried++
		return nil, errors.New("injected soft present failure")
	}
	t.Cleanup(func() { newSoftPresentFunc = old })

	softTransparentOnce.Store(false)
	b := openTransparentX11(t)
	if softTransparentOnce.Load() {
		t.Error("logged a CPU renderer fallback that did not happen")
	}
	if tried != 1 {
		t.Errorf("the CPU renderer was tried %d times, want 1", tried)
	}
	if b.plat.softMode || b.plat.eglDpy == 0 {
		t.Fatalf("want a GL window: softMode=%v dpy=%#x", b.plat.softMode, b.plat.eglDpy)
	}
	if d := windowDepth(t, b); d == argbDepth {
		t.Errorf("window depth = %d, want the opaque GL visual", d)
	}
}

// TestTransparentNoCompositorKeepsGL: an ARGB window renders black with no
// compositing manager, so the window stays on GL.
func TestTransparentNoCompositorKeepsGL(t *testing.T) {
	conn := noARGBDisplay(t)
	if hasCompositor(conn, conn.DefaultScreen) {
		t.Skip("a compositing manager runs on this X server")
	}
	b := openTransparentX11(t)
	if b.plat.softMode {
		t.Fatal("no compositor, but the window left GL")
	}
}
