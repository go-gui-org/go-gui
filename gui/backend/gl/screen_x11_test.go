//go:build linux && !js && !android

package gl

import (
	"image"
	"testing"

	"github.com/jezek/xgb/randr"
	"github.com/jezek/xgb/xproto"

	"github.com/go-gui-org/go-gui/gui"
)

func TestPickMonitor(t *testing.T) {
	t.Parallel()
	monitors := []image.Rectangle{
		image.Rect(0, 0, 1920, 1080),
		image.Rect(1920, 0, 3840, 1080),
		image.Rect(-1280, -200, 0, 824),
	}
	for _, c := range []struct {
		name string
		win  image.Rectangle
		want int
	}{
		{"inside", image.Rect(2000, 10, 2400, 300), 1},
		{"negative coordinates", image.Rect(-900, -100, -500, 200), 2},
		{"spanning, more on the right", image.Rect(1800, 0, 2200, 300), 1},
		{"off screen, right", image.Rect(5000, 100, 5400, 400), 1},
		{"off screen, left", image.Rect(-3000, 0, -2900, 100), 2},
	} {
		if got := pickMonitor(c.win, monitors); got != c.want {
			t.Errorf("%s: pickMonitor = %d, want %d", c.name, got, c.want)
		}
	}
	if got := pickMonitor(image.Rect(0, 0, 1, 1), nil); got != -1 {
		t.Errorf("no monitors: %d, want -1", got)
	}
}

// A monitor is primary only when the server says so.
func TestMonitorListPrimary(t *testing.T) {
	t.Parallel()
	root := image.Rect(0, 0, 3840, 1080)
	mon := func(x int16, primary bool) randr.MonitorInfo {
		return randr.MonitorInfo{X: x, Width: 1920, Height: 1080, Primary: primary}
	}
	for _, c := range []struct {
		name        string
		infos       []randr.MonitorInfo
		count, want int
	}{
		{"none marked", []randr.MonitorInfo{mon(0, false), mon(1920, false)}, 2, -1},
		{"second marked", []randr.MonitorInfo{mon(0, false), mon(1920, true)}, 2, 1},
		{"empty one skipped", []randr.MonitorInfo{{}, mon(0, true)}, 1, 0},
		{"no list, root", nil, 1, 0},
	} {
		rects, primary := monitorList(c.infos, root)
		if len(rects) != c.count || primary != c.want {
			t.Errorf("%s: %v, primary %d, want %d rects, primary %d",
				c.name, rects, primary, c.count, c.want)
		}
	}
}

// A strut counts on the desktops its window is on, and only there.
func TestOnDesktop(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		cards []uint32
		want  bool
	}{
		{"same desktop", []uint32{1}, true},
		{"all desktops", []uint32{allDesktops}, true},
		{"other desktop", []uint32{0}, false},
		{"not set", nil, true},
	} {
		if got := onDesktop(c.cards, 1); got != c.want {
			t.Errorf("%s: onDesktop = %v, want %v", c.name, got, c.want)
		}
	}
}

// strut builds a _NET_WM_STRUT_PARTIAL value for one edge: 0 left, 1 right,
// 2 top, 3 bottom.
func strut(edge int, width, start, end uint32) []uint32 {
	s := make([]uint32, strutCards)
	s[edge], s[4+2*edge], s[5+2*edge] = width, start, end
	return s
}

func TestApplyStruts(t *testing.T) {
	t.Parallel()
	root := image.Pt(3840, 1080)
	left := image.Rect(0, 0, 1920, 1080)
	right := image.Rect(1920, 0, 3840, 1080)
	for _, c := range []struct {
		name   string
		mon    image.Rectangle
		struts [][]uint32
		want   image.Rectangle
	}{
		{"none", left, nil, left},
		{"top panel", left, [][]uint32{strut(2, 30, 0, 1919)},
			image.Rect(0, 30, 1920, 1080)},
		{"top panel of the other monitor", right,
			[][]uint32{strut(2, 30, 0, 1919)}, right},
		{"bottom and right", right, [][]uint32{
			strut(3, 40, 1920, 3839), strut(1, 60, 0, 1079)},
			image.Rect(1920, 0, 3780, 1040)},
		// A panel on the left edge of the right monitor reserves from the
		// root's left edge.
		{"inner edge, own monitor", right,
			[][]uint32{strut(0, 1970, 0, 1079)},
			image.Rect(1970, 0, 3840, 1080)},
		{"inner edge, other monitor", left,
			[][]uint32{strut(0, 1970, 0, 1079)}, left},
		{"oversized", left, [][]uint32{strut(2, 5000, 0, 1919)}, left},
		{"hostile", left, [][]uint32{strut(2, 1<<31, 0, 1919)}, left},
		{"crossing", left, [][]uint32{
			strut(2, 600, 0, 1919), strut(3, 600, 0, 1919)}, left},
		{"short", left, [][]uint32{{1, 2, 3}}, left},
	} {
		if got := applyStruts(c.mon, root, c.struts); got != c.want {
			t.Errorf("%s: applyStruts = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestGTKWorkArea(t *testing.T) {
	t.Parallel()
	cards := []uint32{
		0, 30, 1920, 1050, // left monitor
		1920, 0, 1920, 1080, // right monitor
	}
	mon := image.Rect(1920, 0, 3840, 1080)
	if got, ok := gtkWorkArea(cards, mon); !ok || got != mon {
		t.Errorf("gtkWorkArea = %v, %v, want %v", got, ok, mon)
	}
	for name, bad := range map[string][]uint32{
		"none":       nil,
		"short":      {0, 30, 1920},
		"zero size":  {1920, 0, 0, 0},
		"hostile":    {1920, 0, 1 << 31, 1080},
		"no overlap": {0, 30, 1920, 1050},
	} {
		if got, ok := gtkWorkArea(bad, mon); ok {
			t.Errorf("%s: gtkWorkArea = %v, want none", name, got)
		}
	}
}

func TestX11CardsDropsPartWord(t *testing.T) {
	t.Parallel()
	got := x11Cards([]byte{1, 0, 0, 0, 2, 0})
	if len(got) != 1 || got[0] != 1 {
		t.Errorf("x11Cards = %v, want [1]", got)
	}
}

func TestScreenQueriesNoConnection(t *testing.T) {
	t.Parallel()
	for name, n := range map[string]*nativePlatform{
		"no backend":    {},
		"no connection": {b: &Backend{}},
	} {
		if s, ok := n.WindowScreen(); ok || s != (gui.Screen{}) {
			t.Errorf("%s: WindowScreen = %+v, %v", name, s, ok)
		}
		if list := n.WindowScreens(); list != nil {
			t.Errorf("%s: WindowScreens = %+v", name, list)
		}
		if in, ok := n.WindowFrameInsets(); ok || in != (gui.Insets{}) {
			t.Errorf("%s: WindowFrameInsets = %+v, %v", name, in, ok)
		}
	}
}

// Mirrored outputs appear once, and stay primary if one of them was.
func TestMonitorListDropsMirrors(t *testing.T) {
	t.Parallel()
	mon := func(x int16, primary bool) randr.MonitorInfo {
		return randr.MonitorInfo{X: x, Width: 1920, Height: 1080, Primary: primary}
	}
	for _, c := range []struct {
		name        string
		infos       []randr.MonitorInfo
		count, want int
	}{
		{"mirror of the primary", []randr.MonitorInfo{mon(0, true), mon(0, false)}, 1, 0},
		{"primary is the mirror", []randr.MonitorInfo{mon(0, false), mon(0, true)}, 1, 0},
		{"primary after a mirror", []randr.MonitorInfo{
			mon(0, false), mon(0, false), mon(1920, true)}, 2, 1},
		{"none marked", []randr.MonitorInfo{mon(0, false), mon(0, false)}, 1, -1},
	} {
		rects, primary := monitorList(c.infos, image.Rect(0, 0, 3840, 1080))
		if len(rects) != c.count || primary != c.want {
			t.Errorf("%s: %v, primary %d, want %d rects, primary %d",
				c.name, rects, primary, c.count, c.want)
		}
	}
}

// _GTK_WORKAREAS is one rect per monitor, so each monitor gets its own.
func TestWorkAreaSourcePerMonitor(t *testing.T) {
	t.Parallel()
	src := workAreaSource{
		gtk: []uint32{0, 30, 1920, 1050, 1920, 0, 1920, 1040},
		// Set, so the test needs no X connection.
		haveStruts: true,
	}
	root := image.Pt(3840, 1080)
	for mon, want := range map[image.Rectangle]image.Rectangle{
		image.Rect(0, 0, 1920, 1080):    image.Rect(0, 30, 1920, 1080),
		image.Rect(1920, 0, 3840, 1080): image.Rect(1920, 0, 3840, 1040),
	} {
		if got := src.area(mon, root); got != want {
			t.Errorf("area(%v) = %v, want %v", mon, got, want)
		}
	}
}

func TestX11ScreenAtomsSignal(t *testing.T) {
	t.Parallel()
	a := x11ScreenAtoms{workArea: 10, currentDesktop: 11, gtkWorkAreas: 12}
	for atom, want := range map[xproto.Atom]bool{
		10: true, 11: true, 12: true, 13: false, 0: false,
	} {
		if got := a.signals(atom); got != want {
			t.Errorf("signals(%d) = %v, want %v", atom, got, want)
		}
	}
	// An atom that failed to intern is 0 and matches nothing.
	if (x11ScreenAtoms{}).signals(0) {
		t.Error("zero atoms signal")
	}
}

// The window's own monitor keeps the window's scale, so its entry equals
// WindowScreen also after Xft.dpi changed and the window has not moved.
func TestX11ScreenScale(t *testing.T) {
	t.Parallel()
	at := func() float32 { return 2 }
	for _, c := range []struct {
		name       string
		i, own     int
		perMonitor bool
		want       float32
	}{
		{"own monitor", 1, 1, true, 1.5},
		{"other monitor", 0, 1, true, 2},
		{"one scale for all", 0, 1, false, 1.5},
		{"window monitor unknown", 0, -1, true, 2},
	} {
		if got := x11ScreenScale(c.i, c.own, 1.5, c.perMonitor, at); got != c.want {
			t.Errorf("%s: scale = %v, want %v", c.name, got, c.want)
		}
	}
}

// A window across two monitors takes the scale of the one under its corner, not
// of the one it overlaps most. So Screens gives the same list during a drag as
// at rest, and a move sends no event.
func TestX11ScreenScaleWindowAcrossMonitors(t *testing.T) {
	t.Parallel()
	monitors := []image.Rectangle{
		image.Rect(0, 0, 1920, 1080),
		image.Rect(1920, 0, 3840, 1080),
	}
	scales := []float32{1, 2}
	// The corner is on the left monitor, most of the window on the right one.
	win := image.Rect(1820, 100, 2420, 500)
	own := originMonitor(win.Min, monitors)
	if own != 0 || pickMonitor(win, monitors) != 1 {
		t.Fatalf("own = %d, pick = %d, want 0 and 1", own, pickMonitor(win, monitors))
	}
	for i := range monitors {
		got := x11ScreenScale(i, own, scales[own], true,
			func() float32 { return scales[i] })
		if got != scales[i] {
			t.Errorf("monitor %d: scale = %v, want %v", i, got, scales[i])
		}
	}
	if got := originMonitor(image.Pt(-10, -10), monitors); got != -1 {
		t.Errorf("corner off screen: %d, want -1", got)
	}
}

// The own monitor is the one the window's scale was read at. A window that the
// window manager moved, with the ConfigureNotify not yet read, still has the
// scale of the old point.
func TestX11ScaleMonitorFollowsScalePoint(t *testing.T) {
	t.Parallel()
	monitors := []image.Rectangle{
		image.Rect(0, 0, 1920, 1080),
		image.Rect(1920, 0, 3840, 1080),
	}
	p := platformState{scaleAt: image.Pt(2000, 10)}
	if got := p.scaleMonitor(monitors); got != 1 {
		t.Errorf("scaleMonitor = %d, want 1", got)
	}
	// A new window reads its scale at 0,0.
	if got := (&platformState{}).scaleMonitor(monitors); got != 0 {
		t.Errorf("new window: scaleMonitor = %d, want 0", got)
	}
}

// The root window's ConfigureNotify reports a monitor change. It must not
// resize this window to the size of the root.
func TestX11RootConfigureNotifyIsNotAResize(t *testing.T) {
	t.Parallel()
	b := &Backend{}
	b.plat.w = gui.NewTestWindow(t, gui.WindowCfg{})
	b.plat.window, b.plat.root = 2, 1
	b.plat.physW, b.plat.physH = 300, 200
	b.handleXEvent(xproto.ConfigureNotifyEvent{Window: 1, Width: 3840, Height: 1080})
	if b.plat.physW != 300 || b.plat.physH != 200 {
		t.Errorf("window size = %d x %d, want 300 x 200", b.plat.physW, b.plat.physH)
	}
}

// With Xft.dpi the window has one scale for all monitors, so Screens lists the
// window's scale for each. A live change of Xft.dpi then shows when the window
// rescales, all monitors at once.
func TestX11ScalePerMonitor(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		p    *platformState
		want bool
	}{
		{"RandR", &platformState{haveRandr: true}, true},
		{"Xft.dpi", &platformState{haveRandr: true, scaleFromXft: true}, false},
		{"no RandR", &platformState{}, false},
		{"XWayland", &platformState{haveRandr: true, xwayland: true}, false},
	} {
		if got := c.p.scalePerMonitor(); got != c.want {
			t.Errorf("%s: scalePerMonitor = %v, want %v", c.name, got, c.want)
		}
	}
}

// A move that changes the monitor Screens gives the window's scale to has to
// queue a check, also when the scale is the same.
func TestNoteScaleReadReportsANewOwner(t *testing.T) {
	t.Parallel()
	apart := []image.Rectangle{
		image.Rect(0, 0, 1920, 1080),
		image.Rect(1920, 0, 3840, 1080),
	}
	// The second monitor starts inside the first. The first one owns the
	// shared area, because it has the lower index.
	overlap := []image.Rectangle{
		image.Rect(0, 0, 1920, 1080),
		image.Rect(1280, 0, 3200, 1080),
	}
	for _, c := range []struct {
		name  string
		rects []image.Rectangle
		owner int
		at    image.Point
		want  bool
	}{
		{"same monitor", apart, 0, image.Pt(10, 10), false},
		{"new monitor", apart, 0, image.Pt(2000, 10), true},
		{"into the overlap, new owner", overlap, 1, image.Pt(1500, 10), true},
		{"into the overlap, same owner", overlap, 0, image.Pt(1500, 10), false},
		{"off screen to off screen", apart, -1, image.Pt(-500, -500), false},
		{"off screen to a monitor", apart, -1, image.Pt(10, 10), true},
		{"off every monitor", apart, 0, image.Pt(-10, -10), true},
		// No Screens read yet: owner 0 of an empty list.
		{"no read", nil, 0, image.Pt(10, 10), true},
	} {
		p := platformState{curCrtc: 1, ownerRects: c.rects, owner: c.owner}
		if got := p.noteScaleRead(c.at, 2, false); got != c.want {
			t.Errorf("%s: noteScaleRead = %v, want %v", c.name, got, c.want)
		}
		if p.scaleAt != c.at || p.curCrtc != 2 {
			t.Errorf("%s: recorded %v crtc %d", c.name, p.scaleAt, p.curCrtc)
		}
	}
	// With one Xft scale for all, a move changes no entry.
	p := platformState{scaleFromXft: true, ownerRects: apart}
	if p.noteScaleRead(image.Pt(2000, 10), 0, true) {
		t.Error("move under Xft.dpi reported")
	}
	if !p.noteScaleRead(image.Pt(2000, 10), 2, false) {
		t.Error("new source not reported")
	}
}

// The kept rect of mirrored monitors takes the primary one's output, and a
// monitor with no output has none.
func TestMonitorOutput(t *testing.T) {
	t.Parallel()
	mon := func(x int16, primary bool, outs ...randr.Output) randr.MonitorInfo {
		return randr.MonitorInfo{X: x, Width: 1920, Height: 1080,
			Primary: primary, Outputs: outs}
	}
	at := func(x int) image.Rectangle { return image.Rect(x, 0, x+1920, 1080) }
	infos := []randr.MonitorInfo{
		mon(0, false, 1), mon(0, true, 2), mon(1920, false),
		mon(3840, false), mon(3840, false, 3), mon(3840, false, 4),
	}
	for _, c := range []struct {
		name string
		rect image.Rectangle
		want randr.Output
	}{
		{"primary of the mirrors", at(0), 2},
		{"no output", at(1920), 0},
		{"first with an output", at(3840), 3},
		{"no such monitor, as the root fallback", at(5760), 0},
	} {
		got, ok := monitorOutput(infos, c.rect)
		if got != c.want || ok != (c.want != 0) {
			t.Errorf("%s: monitorOutput = %v, %v, want %v", c.name, got, ok, c.want)
		}
	}
}
