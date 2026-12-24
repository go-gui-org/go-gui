//go:build linux && !js && !android

package gl

import (
	"image"
	"testing"

	"github.com/jezek/xgb/randr"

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
		if in, ok := n.WindowFrameInsets(); ok || in != (gui.Insets{}) {
			t.Errorf("%s: WindowFrameInsets = %+v, %v", name, in, ok)
		}
	}
}
