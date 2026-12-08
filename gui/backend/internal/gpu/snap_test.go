package gpu

import (
	"math"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func TestSnapRect(t *testing.T) {
	cases := []struct {
		name           string
		x, y, w, h, s  float32
		wx, wy, ww, wh float32
	}{
		{"whole", 10, 10, 40, 20, 1, 10, 10, 40, 20},
		{"half rounds edges, not size", 10.5, 10.5, 40, 20, 1, 11, 11, 40, 20},
		{"quarter", 10.25, 10.75, 40, 20, 1, 10, 11, 40, 20},
		{"size from edges", 10.4, 10, 40.2, 20, 1, 10, 10, 41, 20},
		{"scale 1.25", 10, 10, 31, 31, 1.25, 13, 13, 38, 38},
		{"scale 2", 10.25, 10, 40, 20, 2, 21, 20, 80, 40},
		{"sub-pixel keeps 1px", 10.1, 10.1, 0.2, 0.2, 1, 10, 10, 1, 1},
		{"zero stays zero", 10, 10, 0, 0, 1, 10, 10, 0, 0},
		{"negative origin", -10.5, -3.25, 20, 6, 1, -10, -3, 20, 6},
	}
	for _, c := range cases {
		x, y, w, h := SnapRect(c.x, c.y, c.w, c.h, c.s)
		if x != c.wx || y != c.wy || w != c.ww || h != c.wh {
			t.Errorf("%s: SnapRect = (%v, %v, %v, %v), want (%v, %v, %v, %v)",
				c.name, x, y, w, h, c.wx, c.wy, c.ww, c.wh)
		}
	}
}

// Boxes that share a logical edge must share a device edge after
// snapping, or a gap or overlap opens between them.
func TestSnapRectAdjacentBoxesMeet(t *testing.T) {
	for _, s := range []float32{1, 1.25, 1.5, 1.75, 2} {
		for _, x := range []float32{0, 0.3, 0.5, 7.7} {
			const w = 13.3
			ax, _, aw, _ := SnapRect(x, 0, w, 1, s)
			bx, _, _, _ := SnapRect(x+w, 0, w, 1, s)
			if ax+aw != bx {
				t.Errorf("s=%v x=%v: left box ends at %v, right starts at %v",
					s, x, ax+aw, bx)
			}
		}
	}
}

func TestSnapRectPassesNonFinite(t *testing.T) {
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	if x, _, _, _ := SnapRect(nan, 0, 1, 1, 1); x == x {
		t.Errorf("NaN x snapped to %v, want NaN for the caller's guard", x)
	}
	if _, _, w, _ := SnapRect(0, 0, inf, 1, 1); !math.IsInf(float64(w), 0) &&
		w == w {
		t.Errorf("Inf w snapped to finite %v, want non-finite", w)
	}
}

func TestSnapThickness(t *testing.T) {
	cases := []struct{ th, s, want float32 }{
		{0, 1, 0}, // zero means fill
		{0, 2, 0},
		{1, 1, 1},
		{1, 1.25, 1},
		{1, 1.5, 2},
		{1, 2, 2},
		{0.25, 1, 1}, // a hairline stays visible
		{2, 1.25, 3}, // 2.5 rounds up
	}
	for _, c := range cases {
		if got := SnapThickness(c.th, c.s); got != c.want {
			t.Errorf("SnapThickness(%v, %v) = %v, want %v", c.th, c.s, got, c.want)
		}
	}
	if got := SnapThickness(float32(math.NaN()), 1); got == got {
		t.Errorf("NaN thickness snapped to %v, want NaN", got)
	}
}

// Opposite strips share one snapped thickness and stay inside the
// snapped box at every scale and offset.
func TestSnapBorderStrips(t *testing.T) {
	for _, s := range []float32{1, 1.25, 1.5, 1.75, 2} {
		for _, y := range []float32{10, 10.25, 10.5, 10.75} {
			for _, th := range []float32{0.25, 1, 2} {
				st := SnapBorderStrips(10, y, 40, 20, th, s)
				bx, by, bw, bh := SnapRect(10, y, 40, 20, s)
				want := SnapThickness(th, s)
				if st[0].H != want || st[1].H != want ||
					st[2].W != want || st[3].W != want {
					t.Errorf("s=%v y=%v th=%v: thickness %v/%v/%v/%v, want %v",
						s, y, th, st[0].H, st[1].H, st[2].W, st[3].W, want)
				}
				for i, r := range st {
					if r.X < bx || r.Y < by || r.X+r.W > bx+bw || r.Y+r.H > by+bh {
						t.Errorf("s=%v y=%v th=%v: strip %d %+v outside box (%v,%v,%v,%v)",
							s, y, th, i, r, bx, by, bw, bh)
					}
				}
			}
		}
	}
	// A box thinner than the line caps the line at the box.
	if st := SnapBorderStrips(10, 10, 40, 1, 4, 1); st[0].H != 1 || st[1].Y != 10 {
		t.Errorf("thin box: strips %+v, want 1px top and bottom at y=10", st)
	}
	if st := SnapBorderStrips(10, 10, 0, 20, 1, 1); st != [4]Strip{} {
		t.Errorf("empty box: strips %+v, want none", st)
	}
}

func TestSnapAllocs(t *testing.T) {
	if n := testing.AllocsPerRun(100, func() {
		SnapRect(10.5, 3.25, 40, 20, 1.25)
		SnapThickness(1, 1.25)
		SnapBorderStrips(10.5, 3.25, 40, 20, 1, 1.25)
	}); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}

// A rule has one device thickness at every position, the same as a border
// of that width (#1434). Its far edge stays where SnapRect puts it, so the
// next box never paints over the line. Both directions are checked.
func TestSnapFillRuleKeepsThickness(t *testing.T) {
	const long = 100
	for _, s := range []float32{1, 1.25, 1.3, 1.5, 1.75, 2, 2.6} {
		for _, size := range []float32{0.25, 1, 2, 3} {
			want := SnapThickness(size, s)
			for i := range 400 {
				p := float32(i-100) * 0.25
				next, _, _, _ := SnapRect(p+size, 0, 10, 10, s)
				// Horizontal rule: short on y, long side as SnapRect.
				x, y, w, h := SnapFill(p, p, long, size, s, gui.SnapRuleBoth)
				wx, _, ww, _ := SnapRect(p, p, long, size, s)
				if h != want || y+h != next || x != wx || w != ww {
					t.Fatalf("horizontal s=%v size=%v p=%v: (%v, %v, %v, %v)",
						s, size, p, x, y, w, h)
				}
				// Vertical rule: short on x.
				x, _, w, _ = SnapFill(p, p, size, long, s, gui.SnapRuleBoth)
				if w != want || x+w != next {
					t.Fatalf("vertical s=%v size=%v p=%v: x=%v w=%v",
						s, size, p, x, w)
				}
			}
		}
	}
}

// Thin fills that are not rules (stripes, heatmap cells, selection rects)
// must tile with no gap and no overlap.
func TestSnapFillThinFillsTile(t *testing.T) {
	for _, s := range []float32{1, 1.25, 1.3, 1.5, 2.6} {
		prevEnd := float32(0)
		for i := range 50 {
			x, _, w, _ := SnapFill(float32(i), 0, 1, 10, s, gui.SnapRuleNone)
			if x != prevEnd {
				t.Fatalf("s=%v cell %d: starts at %v, previous ends at %v",
					s, i, x, prevEnd)
			}
			prevEnd = x + w
		}
	}
}

// An empty box and non-finite values behave as in SnapRect.
func TestSnapFillRulePassesDegenerate(t *testing.T) {
	for _, c := range [][4]float32{{10.3, 7.7, 0, 0}, {10.3, 7.7, -1, -1}} {
		ax, ay, aw, ah := SnapFill(c[0], c[1], c[2], c[3], 1.25, gui.SnapRuleBoth)
		bx, by, bw, bh := SnapRect(c[0], c[1], c[2], c[3], 1.25)
		if ax != bx || ay != by || aw != bw || ah != bh {
			t.Errorf("%v: SnapFill (%v, %v, %v, %v), SnapRect (%v, %v, %v, %v)",
				c, ax, ay, aw, ah, bx, by, bw, bh)
		}
	}
	nan := float32(math.NaN())
	if x, _, w, _ := SnapFill(nan, 0, 1, 1, 1, gui.SnapRuleBoth); x == x {
		t.Errorf("NaN x snapped to %v, %v", x, w)
	}
	if _, _, w, _ := SnapFill(0, 0, nan, 1, 1, gui.SnapRuleBoth); w == w {
		t.Errorf("NaN w snapped to %v", w)
	}
}

func TestSnapFillAllocs(t *testing.T) {
	if n := testing.AllocsPerRun(100, func() {
		SnapFill(10.5, 3.25, 40, 1, 1.25, gui.SnapRuleBoth)
	}); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}

// Table cells overlap by one border width, so two cells draw
// the same logical line. With rule set, both must draw it on the same
// device pixels (#1434). Positions accumulate in float32, as in layout.
func TestSnapStrokeRuleSharedBorder(t *testing.T) {
	widths := []float32{40, 33.3, 57.6, 41.2, 80, 23.7, 100.1, 19, 62.5, 44}
	for _, s := range []float32{1, 1.1, 1.25, 1.3, 1.4, 1.5, 1.75, 2, 2.6, 3} {
		for _, th := range []float32{1, 0.5, 2} {
			for _, origin := range []float32{0, 1, 2, 7.5, 10, 313.3} {
				x := origin
				prevFar := float32(0)
				for i := range 60 {
					w := widths[i%len(widths)]
					// X axis; the same box also checks the Y axis.
					dx, dy, dw, dh := SnapStroke(x, x, w, w, th, 0, s, gui.SnapRuleBoth)
					tk := SnapThickness(th, s)
					if dx != dy || dw != dh {
						t.Fatalf("s=%v: axes differ", s)
					}
					if i > 0 && dx != prevFar-tk {
						t.Fatalf("s=%v th=%v origin=%v cell %d: near band at %v, "+
							"neighbour's far band at %v", s, th, origin, i, dx, prevFar-tk)
					}
					if d := dx - round32(x*s); d < -1 || d > 1 {
						t.Fatalf("s=%v th=%v x=%v: near edge moved %v px", s, th, x, d)
					}
					prevFar = dx + dw
					x = x + w - th
				}
			}
		}
	}
}

// Without the flag, and for a rounded border, SnapStroke is SnapRect.
func TestSnapStrokeWithoutRule(t *testing.T) {
	for _, c := range []struct {
		th, radius float32
		rule       gui.SnapRule
	}{{1, 0, gui.SnapRuleNone}, {1, 4, gui.SnapRuleBoth}, {0, 0, gui.SnapRuleBoth}} {
		x, y, w, h := SnapStroke(3.3, 7.7, 40.4, 20.2, c.th, c.radius, 1.3, c.rule)
		wx, wy, ww, wh := SnapRect(3.3, 7.7, 40.4, 20.2, 1.3)
		if x != wx || y != wy || w != ww || h != wh {
			t.Errorf("%+v: got %v %v %v %v", c, x, y, w, h)
		}
	}
}

// SnapRuleX moves the left band only: y stays as SnapRect, and a fill keeps
// its edge-rounded height.
func TestSnapRuleXLeavesY(t *testing.T) {
	for i := range 200 {
		p := float32(i) * 0.7
		x, y, w, h := SnapStroke(p, p, 40, 20, 1, 0, 1.3, gui.SnapRuleX)
		bx, _, bw, _ := SnapStroke(p, p, 40, 20, 1, 0, 1.3, gui.SnapRuleBoth)
		_, ry, _, rh := SnapRect(p, p, 40, 20, 1.3)
		if x != bx || w != bw || y != ry || h != rh {
			t.Fatalf("stroke p=%v: %v %v %v %v", p, x, y, w, h)
		}
		x, y, w, h = SnapFill(p, p, 40, 1, 1.3, gui.SnapRuleX)
		rx, ry2, rw, rh2 := SnapRect(p, p, 40, 1, 1.3)
		if x != rx || y != ry2 || w != rw || h != rh2 {
			t.Fatalf("horizontal fill p=%v: %v %v %v %v", p, x, y, w, h)
		}
		if _, _, w, _ = SnapFill(p, p, 1, 40, 1.3, gui.SnapRuleX); w != 1 {
			t.Fatalf("vertical fill p=%v: width %v", p, w)
		}
	}
}
