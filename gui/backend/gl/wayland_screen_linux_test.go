//go:build linux && !js && !android && (amd64 || arm64)

package gl

import (
	"image"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
)

// newScreenTestDisplay is a display with no compositor objects.
func newScreenTestDisplay() *wlDisplay {
	return &wlDisplay{wins: map[uintptr]*Backend{}, outputs: map[uint32]*wlOutput{}}
}

// addTestOutput adds an output that has sent nothing yet, bound at the
// given wl_output version, with an xdg-output of version 3.
func addTestOutput(d *wlDisplay, name, version uint32) *wlOutput {
	o := &wlOutput{name: name, version: version, xdgVersion: 3, scale: 1}
	d.outputs[name] = o
	return o
}

// placeTestOutput sends an output's logical rect and ends the batch.
func placeTestOutput(d *wlDisplay, o *wlOutput, x, y, w, h int32) {
	d.xdgPosition(o, x, y)
	d.xdgSize(o, w, h)
	d.outputDone(o)
}

func TestWaylandScreenAppliesOnDone(t *testing.T) {
	d := newScreenTestDisplay()
	o := addTestOutput(d, 1, 4)
	d.outputGeometry(o, "DEL", "U2720Q")
	d.outputName(o, "DP-2")
	d.outputDescription(o, "Dell Inc. U2720Q (DP-2)")
	d.xdgPosition(o, 1920, 0)
	d.xdgSize(o, 2560, 1440)
	if got := d.screens(); got != nil {
		t.Fatalf("before done: %v, want nil", got)
	}
	d.outputDone(o)
	want := gui.Screen{
		Bounds:       image.Rect(1920, 0, 4480, 1440),
		DesktopScale: 1,
		Name:         "Dell Inc. U2720Q (DP-2)",
		Connector:    "DP-2",
		Maker:        "DEL",
	}
	if got := d.screens(); len(got) != 1 || got[0] != want {
		t.Fatalf("screens = %+v, want [%+v]", got, want)
	}
}

// wl_output v1 has no done: every value applies at once.
func TestWaylandScreenVersion1(t *testing.T) {
	d := newScreenTestDisplay()
	o := addTestOutput(d, 1, 1)
	d.xdgPosition(o, 0, 0)
	d.xdgSize(o, 800, 600)
	d.outputGeometry(o, "Acme Corp", "Panel")
	got := d.screens()
	if len(got) != 1 || got[0].Bounds != image.Rect(0, 0, 800, 600) {
		t.Fatalf("screens = %+v, want one 800×600", got)
	}
	// No description: the model is the name. The maker is not a PNP code.
	if got[0].Name != "Panel" || got[0].Maker != "" {
		t.Errorf("Name %q Maker %q, want \"Panel\" and empty", got[0].Name, got[0].Maker)
	}
}

// An xdg-output manager below v3 ends a batch with xdg_output.done. From v3
// that event is deprecated and must not apply anything.
func TestWaylandScreenXdgDone(t *testing.T) {
	for _, c := range []struct {
		version uint32
		want    int
	}{{2, 1}, {3, 0}} {
		d := newScreenTestDisplay()
		o := addTestOutput(d, 1, 2)
		o.xdgVersion = c.version
		d.xdgPosition(o, 0, 0)
		d.xdgSize(o, 800, 600)
		d.xdgDone(o)
		if got := len(d.screens()); got != c.want {
			t.Errorf("manager v%d: %d screens after xdg done, want %d",
				c.version, got, c.want)
		}
	}
}

// Before wl_output v4 the names come from xdg-output v2; from v4 the
// wl_output ones win and the deprecated pair is ignored.
func TestWaylandScreenXdgNames(t *testing.T) {
	for _, c := range []struct {
		version         uint32
		name, connector string
	}{{3, "xdg desc", "XDG-1"}, {4, "", ""}} {
		d := newScreenTestDisplay()
		o := addTestOutput(d, 1, c.version)
		d.xdgName(o, "XDG-1")
		d.xdgDescription(o, "xdg desc")
		placeTestOutput(d, o, 0, 0, 800, 600)
		got := d.screens()
		if len(got) != 1 || got[0].Name != c.name || got[0].Connector != c.connector {
			t.Errorf("wl_output v%d: %+v, want Name %q Connector %q",
				c.version, got, c.name, c.connector)
		}
	}
}

// No xdg-output manager means no logical rect, so no monitor is listed.
func TestWaylandScreenWithoutManager(t *testing.T) {
	d := newScreenTestDisplay()
	o := addTestOutput(d, 1, 4)
	d.outputGeometry(o, "DEL", "U2720Q")
	d.outputName(o, "DP-2")
	d.outputDone(o)
	ww := newOutputTestWindow(d, 1)
	ww.enterOutput(o)
	if got := d.screens(); got != nil {
		t.Errorf("screens = %v, want nil", got)
	}
	if s, ok := ww.screen(); ok {
		t.Errorf("screen = %+v, want ok false", s)
	}
}

func TestWaylandScreenOwnMonitor(t *testing.T) {
	d := newScreenTestDisplay()
	left, right := addTestOutput(d, 1, 4), addTestOutput(d, 2, 4)
	placeTestOutput(d, left, 0, 0, 1280, 800)
	placeTestOutput(d, right, 1280, 0, 1920, 1080)
	ww := newOutputTestWindow(d, 1)
	check := func(step string, wantOK bool, wantX int) {
		t.Helper()
		s, ok := ww.screen()
		if ok != wantOK || s.Bounds.Min.X != wantX {
			t.Errorf("%s: screen %v ok %t, want x %d ok %t",
				step, s.Bounds, ok, wantX, wantOK)
		}
	}
	check("on no output", false, 0)
	ww.enterOutput(right)
	check("on the right one", true, 1280)
	ww.enterOutput(left)
	check("spanning", true, 1280)
	ww.leaveOutput(right)
	check("left the right one", true, 0)

	// An output with no data yet is skipped, not reported empty.
	late := addTestOutput(d, 3, 4)
	ww.leaveOutput(left)
	ww.enterOutput(late)
	ww.enterOutput(left)
	check("first output incomplete", true, 0)
}

// The list is in registry order although the outputs are in a map, a mirrored
// pair is one entry, and both mirrored outputs report that entry.
func TestWaylandScreenOrderAndMirrors(t *testing.T) {
	d := newScreenTestDisplay()
	for _, c := range []struct {
		name  uint32
		x     int32
		label string
	}{{30, 800, "c"}, {10, 0, "a"}, {20, 0, "b"}} {
		o := addTestOutput(d, c.name, 4)
		d.outputDescription(o, c.label)
		placeTestOutput(d, o, c.x, 0, 800, 600)
	}
	for range 20 { // map order is random
		got := d.screens()
		if len(got) != 2 || got[0].Name != "a" || got[1].Name != "c" {
			t.Fatalf("screens = %+v, want a then c", got)
		}
	}
	ww := newOutputTestWindow(d, 1)
	ww.enterOutput(d.outputs[20])
	if s, ok := ww.screen(); !ok || s.Name != "a" {
		t.Errorf("screen on the mirror = %+v ok %t, want entry a", s, ok)
	}
}

func TestWaylandScreenUnplug(t *testing.T) {
	d := newScreenTestDisplay()
	a, b := addTestOutput(d, 1, 4), addTestOutput(d, 2, 4)
	placeTestOutput(d, a, 0, 0, 800, 600)
	placeTestOutput(d, b, 800, 0, 800, 600)
	ww := newOutputTestWindow(d, 1)
	ww.enterOutput(b)
	d.removeGlobal(b.name)
	if got := d.screens(); len(got) != 1 {
		t.Errorf("screens after unplug = %v, want one", got)
	}
	if s, ok := ww.screen(); ok {
		t.Errorf("screen after unplug = %+v, want ok false", s)
	}
}

// Every value comes from the compositor, so it is checked.
func TestWaylandScreenHostileValues(t *testing.T) {
	for _, c := range []struct{ x, y, w, h int32 }{
		{0, 0, 0, 600},
		{0, 0, 800, -1},
		{0, 0, maxX11Dim + 1, 600},
		{maxX11Dim + 1, 0, 800, 600},
		{0, -maxX11Dim - 1, 800, 600},
	} {
		d := newScreenTestDisplay()
		placeTestOutput(d, addTestOutput(d, 1, 4), c.x, c.y, c.w, c.h)
		if got := d.screens(); got != nil {
			t.Errorf("rect %+v listed: %v", c, got)
		}
	}
	for in, want := range map[string]string{
		"  Écran 4K  ":           "Écran 4K",
		"a\x00b\x1b[31m\nc":      "ab[31mc",
		"bad\xff\xfeutf8":        "badutf8",
		"rtl\u202eoverride":      "rtloverride",
		strings.Repeat("é", 500): strings.Repeat("é", maxOutputText/2),
	} {
		if got := cleanOutputText(in); got != want {
			t.Errorf("cleanOutputText(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{
		"DEL": "DEL", "del": "", "Dell Inc.": "", "D1L": "", "": "",
	} {
		if got := pnpMaker(in); got != want {
			t.Errorf("pnpMaker(%q) = %q, want %q", in, got, want)
		}
	}
}

// skipNoXdgOutput skips on a compositor without an xdg-output manager. All
// three harness compositors have one, so there a missing manager is a broken
// bind and fails the test.
func skipNoXdgOutput(t *testing.T) {
	t.Helper()
	if os.Getenv("GOGUI_REQUIRE_WAYLAND") == "1" {
		t.Fatal("zxdg_output_manager_v1 not bound")
	}
	t.Skip("compositor offers no zxdg_output_manager_v1")
}

// TestWaylandScreen reads the harness's virtual monitor from a real
// compositor.
func TestWaylandScreen(t *testing.T) {
	b := newWaylandTestBackend(t, gui.WindowCfg{Width: 300, Height: 200})
	defer b.Destroy()
	settleWindow(t, b)
	n := &nativePlatform{b: b}
	if !b.plat.wl.d.xdgOutputMgr.Valid() {
		if s, ok := n.WindowScreen(); ok || n.WindowScreens() != nil {
			t.Errorf("no xdg-output manager, yet screen %+v ok %t", s, ok)
		}
		skipNoXdgOutput(t)
	}
	// The surface is on an output only once a frame is shown.
	b.renderFrame(b.plat.w)
	pumpWindow(t, b, "the window's monitor", func() bool {
		_, ok := n.WindowScreen()
		return ok
	})
	own, _ := n.WindowScreen()
	list := n.WindowScreens()
	t.Logf("screens: %+v", list)
	if !slices.Contains(list, own) {
		t.Fatalf("screens = %+v, want the window's own %+v in it", list, own)
	}
	if os.Getenv("GOGUI_REQUIRE_WAYLAND") == "1" {
		if len(list) != 1 {
			t.Errorf("%d screens, want 1", len(list))
		}
		if want := image.Rect(0, 0, harnessScreenW, harnessScreenH); own.Bounds != want {
			t.Errorf("Bounds = %v, want %v", own.Bounds, want)
		}
		if own.Connector == "" || own.Name == "" {
			t.Errorf("Connector %q Name %q, want both set", own.Connector, own.Name)
		}
	}
}

// TestWaylandScreenChanges changes the monitors under sway: a scale change
// and a new output each reach the list and send one EventScreensChanged.
func TestWaylandScreenChanges(t *testing.T) {
	if os.Getenv("SWAYSOCK") == "" || os.Getenv("GOGUI_REQUIRE_WAYLAND") != "1" {
		t.Skip("changes the outputs: only in the harness, under sway")
	}
	b := newWaylandTestBackend(t, gui.WindowCfg{Width: 300, Height: 200})
	defer b.Destroy()
	w := b.plat.w
	events := 0
	w.OnEvent = func(e *gui.Event, _ *gui.Window) {
		if e.Type == gui.EventScreensChanged {
			events++
		}
	}
	// The first frames store the list the events are compared with.
	settleWindow(t, b)
	n := &nativePlatform{b: b}
	swaymsg := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("swaymsg", args...).CombinedOutput(); err != nil {
			t.Fatalf("swaymsg %v: %v: %s", args, err, out)
		}
	}
	// A failed wait ends the test in the middle: the later tests expect one
	// output at scale 1. The unplug fails when there is no second output.
	t.Cleanup(func() {
		_ = exec.Command("swaymsg", "output", "HEADLESS-1", "scale", "1").Run()
		_ = exec.Command("swaymsg", "output", "HEADLESS-2", "unplug").Run()
	})
	// change runs a request, waits for cond, and checks for one event.
	change := func(what string, cond func([]gui.Screen) bool, args ...string) {
		t.Helper()
		events = 0
		swaymsg(args...)
		pumpWindow(t, b, what, func() bool {
			w.FrameFn()
			return cond(n.WindowScreens())
		})
		settleWindow(t, b)
		if events != 1 {
			t.Errorf("%s: %d EventScreensChanged, want 1", what, events)
		}
	}
	width := func(want int) func([]gui.Screen) bool {
		return func(l []gui.Screen) bool { return len(l) == 1 && l[0].Bounds.Dx() == want }
	}
	change("scale 2", width(harnessScreenW/2), "output", "HEADLESS-1", "scale", "2")
	change("scale 1", width(harnessScreenW), "output", "HEADLESS-1", "scale", "1")
	change("a second output", func(l []gui.Screen) bool { return len(l) == 2 },
		"create_output")
	t.Logf("screens: %+v", n.WindowScreens())
	change("unplug", width(harnessScreenW), "output", "HEADLESS-2", "unplug")
}

// The first view is built before the window is on an output. Entering one
// must rebuild it, or Screen reads ok false until something else redraws.
func TestWaylandScreenRedrawsOnEnter(t *testing.T) {
	b := newWaylandTestBackend(t, gui.WindowCfg{Width: 300, Height: 200})
	defer b.Destroy()
	ww, w := b.plat.wl, b.plat.w
	if !ww.d.xdgOutputMgr.Valid() {
		skipNoXdgOutput(t)
	}
	seen := false
	w.SetView(func(w *gui.Window) gui.View {
		_, seen = w.Screen()
		return gui.Column(gui.ContainerCfg{})
	})
	// As the loop does: a frame is shown only when gui or the backend asks.
	for end := time.Now().Add(3 * time.Second); !seen; {
		if time.Now().After(end) {
			t.Fatal("the view never saw its monitor")
		}
		if changed := w.FrameFn(); changed || ww.dirty {
			ww.dirty = false
			b.renderFrame(w)
		}
		if err := ww.d.conn.Dispatch(20 * time.Millisecond); err != nil {
			t.Fatal(err)
		}
	}
}

// wl_output v1 has no done, but a manager below v3 still ends its batch with
// xdg_output.done: a new position must not show before its size.
func TestWaylandScreenVersion1XdgBatch(t *testing.T) {
	d := newScreenTestDisplay()
	o := addTestOutput(d, 1, 1)
	o.xdgVersion = 2
	d.xdgPosition(o, 0, 0)
	d.xdgSize(o, 1920, 1080)
	d.xdgDone(o)
	d.xdgPosition(o, 1920, 0)
	if got := d.screens(); len(got) != 1 || got[0].Bounds != image.Rect(0, 0, 1920, 1080) {
		t.Fatalf("inside a batch: %+v, want the old rect", got)
	}
	d.xdgSize(o, 1280, 720)
	d.xdgDone(o)
	if got := d.screens(); len(got) != 1 || got[0].Bounds != image.Rect(1920, 0, 3200, 720) {
		t.Fatalf("after done: %+v, want the new rect", got)
	}
}

// An xdg-output manager below v3 ends its own batch. A wl_output.done that
// arrives inside it must not publish a position without its size.
func TestWaylandScreenOldXdgBatchWithOutputDone(t *testing.T) {
	d := newScreenTestDisplay()
	o := addTestOutput(d, 1, 2)
	o.xdgVersion = 2
	d.xdgPosition(o, 0, 0)
	d.xdgSize(o, 1920, 1080)
	d.xdgDone(o)
	d.xdgPosition(o, 1920, 0)
	d.outputDone(o)
	if got := d.screens(); len(got) != 1 || got[0].Bounds != image.Rect(0, 0, 1920, 1080) {
		t.Fatalf("inside a batch: %+v, want the old rect", got)
	}
}

// Unplugging the window's monitor while it spans two changes what Screen
// answers, so the view is rebuilt.
func TestWaylandScreenUnplugRedraws(t *testing.T) {
	d := newScreenTestDisplay()
	a, b := addTestOutput(d, 1, 4), addTestOutput(d, 2, 4)
	placeTestOutput(d, a, 0, 0, 800, 600)
	placeTestOutput(d, b, 800, 0, 800, 600)
	ww := newOutputTestWindow(d, 1)
	ww.outputScale = false
	ww.enterOutput(a)
	ww.enterOutput(b)
	rebuilt := watchRebuild(t, ww)
	d.removeGlobal(a.name)
	if !rebuilt() {
		t.Error("the view was not rebuilt")
	}
}

// watchRebuild gives ww a gui window, and returns whether its view is built
// again by the next frame.
func watchRebuild(t *testing.T, ww *wlWindow) func() bool {
	builds := 0
	w := gui.NewTestWindow(t, gui.WindowCfg{State: new(int), Width: 100, Height: 80})
	w.SetView(func(_ *gui.Window) gui.View {
		builds++
		return gui.Column(gui.ContainerCfg{})
	})
	ww.b.plat.w = w
	w.FrameFn()
	before := builds
	return func() bool {
		w.FrameFn()
		return builds != before
	}
}

// A mirrored output can move to another mirror group and leave the list as it
// was, while the window on it now has the other entry.
func TestWaylandScreenMirrorMoveRedraws(t *testing.T) {
	d := newScreenTestDisplay()
	a, b, c := addTestOutput(d, 1, 4), addTestOutput(d, 2, 4), addTestOutput(d, 3, 4)
	placeTestOutput(d, a, 0, 0, 800, 600)
	placeTestOutput(d, b, 800, 0, 800, 600)
	placeTestOutput(d, c, 0, 0, 800, 600)
	ww := newOutputTestWindow(d, 1)
	ww.enterOutput(c)
	rebuilt := watchRebuild(t, ww)
	placeTestOutput(d, c, 800, 0, 800, 600)
	if !rebuilt() {
		t.Error("the view was not rebuilt")
	}
}

// A window on the second output of a mirrored pair never leaves the first, but
// unplugging the first changes which entry it reports.
func TestWaylandScreenUnplugMirrorRedraws(t *testing.T) {
	d := newScreenTestDisplay()
	for _, c := range []struct {
		name  uint32
		label string
	}{{1, "a"}, {2, "b"}} {
		o := addTestOutput(d, c.name, 4)
		d.outputDescription(o, c.label)
		placeTestOutput(d, o, 0, 0, 800, 600)
	}
	ww := newOutputTestWindow(d, 1)
	ww.enterOutput(d.outputs[2])
	rebuilt := watchRebuild(t, ww)
	d.removeGlobal(1)
	if !rebuilt() {
		t.Error("the view was not rebuilt")
	}
}
