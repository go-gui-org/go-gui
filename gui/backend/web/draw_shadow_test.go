//go:build js && wasm

package web

import (
	"math"
	"slices"
	"syscall/js"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// rect2 is an axis-aligned rect recorded from a canvas path call.
type rect2 struct{ x, y, w, h float64 }

func (r rect2) intersects(o rect2) bool {
	return r.x < o.x+o.w && o.x < r.x+r.w &&
		r.y < o.y+o.h && o.y < r.y+r.h
}

// shadowFill is one fill with the state it ran under.
type shadowFill struct {
	geom    rect2     // filled geometry, in logical units
	clips   [][]rect2 // evenodd clips in force: path rects per clip
	offsetX float64   // shadowOffsetX at fill time
	offsetY float64
	blur    float64      // shadowBlur at fill time
	xf      [6]float64   // canvas transform at fill time
	outer   rect2        // device bounds of the cut-out clip's outer rect
	holeXf  [6]float64   // transform the caster hole was added under
	pts     [][2]float64 // device points of the fill's moveTo/arcTo
	holePts [][2]float64 // device points of the clip hole (arcTo fallback)
}

// shadowSave is the state save/restore keeps.
type shadowSave struct {
	clips [][]rect2
	xf    [6]float64
}

// shadowCtx is a fake 2D context that records path rects, clips and
// the shadow offsets in force when a fill runs.
type shadowCtx struct {
	obj     js.Value
	path    []rect2
	pathXf  [][6]float64 // canvas transform when each path rect was added
	clips   [][]rect2
	outer   rect2        // device bounds of the last clip's first path rect
	arcR    []float64    // radius argument of each arcTo
	raw     [][2]float64 // logical points of the current path's moveTo/arcTo
	pts     [][2]float64 // device points of the current path's moveTo/arcTo
	holePts [][2]float64 // device points of the clip's hole path (arcTo fallback)
	holeXf  [6]float64   // transform of the last clip's last path rect (the caster)
	stack   []shadowSave
	xf      [6]float64
	fills   []shadowFill
	rules   []string
}

func newShadowCtx(t *testing.T) *shadowCtx {
	t.Helper()
	c := &shadowCtx{obj: js.Global().Get("Object").New()}
	var funcs []js.Func
	on := func(name string, fn func(a []js.Value)) {
		f := js.FuncOf(func(_ js.Value, a []js.Value) any { fn(a); return nil })
		funcs = append(funcs, f)
		c.obj.Set(name, f)
	}
	t.Cleanup(func() {
		for _, f := range funcs {
			f.Release()
		}
	})
	addRect := func(a []js.Value) {
		c.path = append(c.path, rect2{
			a[0].Float(), a[1].Float(), a[2].Float(), a[3].Float()})
		c.pathXf = append(c.pathXf, c.xf)
	}
	on("save", func([]js.Value) {
		c.stack = append(c.stack, shadowSave{append([][]rect2(nil), c.clips...), c.xf})
	})
	on("restore", func([]js.Value) {
		c.clips, c.xf = c.stack[len(c.stack)-1].clips, c.stack[len(c.stack)-1].xf
		c.stack = c.stack[:len(c.stack)-1]
	})
	on("beginPath", func([]js.Value) { c.path, c.pathXf, c.pts, c.raw = nil, nil, nil, nil })
	addPt := func(x, y float64) {
		c.raw = append(c.raw, [2]float64{x, y})
		c.pts = append(c.pts, [2]float64{
			c.xf[0]*x + c.xf[2]*y + c.xf[4], c.xf[1]*x + c.xf[3]*y + c.xf[5]})
	}
	on("moveTo", func(a []js.Value) { addPt(a[0].Float(), a[1].Float()) })
	on("arcTo", func(a []js.Value) {
		c.arcR = append(c.arcR, a[4].Float())
		addPt(a[0].Float(), a[1].Float())
		addPt(a[2].Float(), a[3].Float())
	})
	on("closePath", func([]js.Value) {})
	on("setTransform", func(a []js.Value) {
		for i := range c.xf {
			c.xf[i] = a[i].Float()
		}
	})
	on("rect", addRect)
	on("roundRect", addRect)
	on("clip", func(a []js.Value) {
		rule := ""
		if len(a) > 0 {
			rule = a[0].String()
		}
		c.rules = append(c.rules, rule)
		c.clips = append(c.clips, append([]rect2(nil), c.path...))
		if len(c.path) > 0 {
			c.outer = devBounds(c.path[0], c.pathXf[0])
			c.holeXf = c.pathXf[len(c.pathXf)-1]
		}
		if len(c.pts) > 0 {
			c.holePts = append([][2]float64(nil), c.pts...)
		}
	})
	record := func(g rect2) {
		c.fills = append(c.fills, shadowFill{
			geom:    g,
			clips:   append([][]rect2(nil), c.clips...),
			offsetX: numOr0(c.obj.Get("shadowOffsetX")),
			offsetY: numOr0(c.obj.Get("shadowOffsetY")),
			blur:    numOr0(c.obj.Get("shadowBlur")),
			xf:      c.xf,
			outer:   c.outer,
			holeXf:  c.holeXf,
			holePts: c.holePts,
			pts:     append([][2]float64(nil), c.pts...),
		})
	}
	on("fill", func([]js.Value) {
		if len(c.path) > 0 {
			record(c.path[len(c.path)-1])
			return
		}
		// arcTo fallback: no rect call, so take the bounds of the
		// logical control points as the filled geometry.
		g := rect2{c.raw[0][0], c.raw[0][1], 0, 0}
		minX, minY, maxX, maxY := g.x, g.y, g.x, g.y
		for _, p := range c.raw {
			minX, maxX = math.Min(minX, p[0]), math.Max(maxX, p[0])
			minY, maxY = math.Min(minY, p[1]), math.Max(maxY, p[1])
		}
		record(rect2{minX, minY, maxX - minX, maxY - minY})
	})
	on("fillRect", func(a []js.Value) {
		record(rect2{a[0].Float(), a[1].Float(), a[2].Float(), a[3].Float()})
	})
	return c
}

// devBounds maps r through the affine xf and returns the bounding box.
func devBounds(r rect2, xf [6]float64) rect2 {
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, p := range [][2]float64{
		{r.x, r.y}, {r.x + r.w, r.y}, {r.x, r.y + r.h}, {r.x + r.w, r.y + r.h},
	} {
		x := xf[0]*p[0] + xf[2]*p[1] + xf[4]
		y := xf[1]*p[0] + xf[3]*p[1] + xf[5]
		minX, maxX = math.Min(minX, x), math.Max(maxX, x)
		minY, maxY = math.Min(minY, y), math.Max(maxY, y)
	}
	return rect2{minX, minY, maxX - minX, maxY - minY}
}

// effRadius is the source's corner radius after the backend limits it to
// half the smaller side, as native roundRect does.
func effRadius(radius, spread float32, c rect2) float64 {
	if math.IsInf(float64(radius), 0) || math.IsNaN(float64(radius)) {
		return 0 // roundedRectPath clamps it to 0
	}
	side := math.Min(c.w, c.h) + 2*float64(spread)
	return math.Min(float64(radius+spread), side/2)
}

func numOr0(v js.Value) float64 {
	if v.Type() == js.TypeNumber {
		return v.Float()
	}
	return 0
}

// cutsCaster reports whether the fill runs under an evenodd clip whose
// path holds the caster rect, so the caster interior is excluded.
func (f shadowFill) cutsCaster(caster rect2, rules []string) bool {
	for i, clip := range f.clips {
		if i >= len(rules) || rules[i] != "evenodd" {
			continue
		}
		if slices.Contains(clip, caster) {
			return true
		}
	}
	return false
}

// A shadow must never paint its caster (#1419). Fill-less casters (the
// focus ring on Radio, Toggle, Switch, Tree rows and Slider) have no
// background to hide an opaque source fill, so it showed as a black box
// on light themes. The canvas shadow cannot skip its source, so the
// backend clips the caster out and, for a blurred shadow, draws the
// source off-screen so only the shadow lands.
func TestDrawShadowNeverPaintsCaster(t *testing.T) {
	caster := rect2{20, 30, 100, 40}
	cases := []struct {
		name   string
		blur   float32
		spread float32
		radius float32
		offX   float32
		offY   float32
		scale  float32
		xf     *affine // view transform pushed before drawing
		noRR   bool    // no native roundRect: arcTo fallback
	}{
		{"blur", 2, 0, 0, 0, 0, 1, nil, false},
		{"blur-rounded", 2, 0, 6, 0, 0, 1, nil, false},
		{"blur-spread", 4, 3, 6, 1, 2, 1, nil, false},
		{"blur-dpi2", 2, 0, 6, 1, 2, 2, nil, false},
		{"blur-quarter-turn", 2, 0, 6, 1, 2, 1, &affine{0, 1, -1, 0, 0, 0}, false},
		{"blur-zoom-out", 2, 0, 6, 1, 2, 1, &affine{0.05, 0, 0, 0.05, 0, 0}, false},
		{"blur-zoom-out-deep", 2, 0, 6, 1, 2, 1, &affine{0.001, 0, 0, 0.001, 0, 0}, false},
		{"blur-pan-far", 2, 0, 6, 1, 2, 1, &affine{1, 0, 0, 1, -2e5, 0}, false},
		{"hard-pan-far", 0, 0, 6, 0, 0, 1, &affine{1, 0, 0, 1, 2e5, 0}, false},
		{"blur-caster-far", 2, 0, 6, 1, 2, 1, &affine{1, 0, 0, 1, 1e5, 0}, false},
		{"blur-huge-radius", 2, 0, 200, 0, 0, 1, nil, false},
		{"blur-huge-finite-radius-arcto", 2, 0, 1e9, 0, 0, 1, nil, true},
		{"blur-maxfloat-radius-arcto", 2, 0, math.MaxFloat32, 0, 0, 1, nil, true},
		{"blur-inf-radius-arcto", 2, 0, float32(math.Inf(1)), 0, 0, 1, nil, true},
		{"blur-huge-radius-arcto", 2, 0, 200, 0, 0, 1, nil, true},
		{"blur-huge-radius-arcto-zoom", 2, 3, 200, 0, 0, 2, &affine{0.5, 0, 0, 0.5, 0, 0}, true},
		{"blur-scale2-dpi2", 2, 0, 6, 1, 2, 2, &affine{2, 0, 0, 2, 5, 7}, false},
		{"hard", 0, 0, 0, 0, 0, 1, nil, false},
		{"hard-spread", 0, 3, 6, 2, 2, 1, nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := newShadowCtx(t)
			b := &Backend{ctx2d: ctx.obj, dpiScale: tc.scale, hasRoundRect: !tc.noRR}
			b.resetTransforms()
			if tc.xf != nil {
				b.pushTransform(*tc.xf)
			}
			b.drawShadow(&gui.RenderCmd{
				Kind: gui.RenderShadow,
				X:    float32(caster.x), Y: float32(caster.y),
				W: float32(caster.w), H: float32(caster.h),
				Radius: tc.radius, BlurRadius: tc.blur, Spread: tc.spread,
				OffsetX: tc.offX, OffsetY: tc.offY,
				Color: gui.RGBA(47, 111, 224, 63),
			})
			if len(ctx.fills) != 1 {
				t.Fatalf("fills = %d, want 1", len(ctx.fills))
			}
			if len(ctx.stack) != 0 {
				t.Fatalf("unbalanced save/restore: %d open", len(ctx.stack))
			}
			f := ctx.fills[0]
			// The arcTo fallback adds the caster as moveTo/arcTo points,
			// not a rect, so the rect-based hole checks skip it. The
			// clip must still be even-odd.
			if tc.noRR && math.IsInf(float64(tc.radius), 0) {
				// An infinite radius clamps to 0 in roundedRectPath: the
				// hole is a plain rect that matches the caster's square
				// fill, with no arc points.
				if len(f.holePts) != 0 || !f.cutsCaster(caster, ctx.rules) {
					t.Fatalf("inf radius: hole is not a plain caster rect: pts=%v rules=%v",
						f.holePts, ctx.rules)
				}
			} else if tc.noRR {
				// The hole's points must stay inside the caster's device
				// bounds: an unclamped radius draws a self-intersecting
				// even-odd hole that does not match the caster.
				ds1 := float64(tc.scale)
				mh := b.xfCur
				hb := devBounds(caster, [6]float64{ds1 * mh[0], ds1 * mh[1],
					ds1 * mh[2], ds1 * mh[3], ds1 * mh[4], ds1 * mh[5]})
				if len(f.holePts) == 0 && !math.IsInf(float64(tc.radius), 0) {
					t.Fatal("arcTo fallback recorded no hole points")
				}
				for _, p := range f.holePts {
					if p[0] < hb.x-1e-6 || p[0] > hb.x+hb.w+1e-6 ||
						p[1] < hb.y-1e-6 || p[1] > hb.y+hb.h+1e-6 {
						t.Fatalf("hole point %v outside caster bounds %+v", p, hb)
					}
				}
				if len(f.clips) == 0 || len(ctx.rules) == 0 || ctx.rules[0] != "evenodd" {
					t.Fatalf("no evenodd clip: rules=%v", ctx.rules)
				}
			} else if !f.cutsCaster(caster, ctx.rules) {
				t.Fatalf("fill is not under an evenodd clip excluding the caster: %+v rules=%v", f, ctx.rules)
			}
			// The outer clip rect is in device space: it covers a
			// canvas at the origin whatever the view transform, and
			// a transformed caster that is on the canvas.
			if f.outer.x > 0 || f.outer.y > 0 ||
				f.outer.x+f.outer.w < 8000 || f.outer.y+f.outer.h < 8000 {
				t.Fatalf("outer clip rect %+v does not cover the canvas", f.outer)
			}
			ds0 := float64(tc.scale)
			mm := b.xfCur
			// The caster hole must be added under the real transform,
			// in bitmap pixels, or it sits in the wrong place.
			wantHole := [6]float64{ds0 * mm[0], ds0 * mm[1], ds0 * mm[2],
				ds0 * mm[3], ds0 * mm[4], ds0 * mm[5]}
			if !tc.noRR && f.holeXf != wantHole {
				t.Fatalf("caster hole under transform %v, want %v", f.holeXf, wantHole)
			}
			cdev := devBounds(caster, [6]float64{ds0 * mm[0], ds0 * mm[1],
				ds0 * mm[2], ds0 * mm[3], ds0 * mm[4], ds0 * mm[5]})
			onCanvas := cdev.intersects(rect2{0, 0, 8000, 8000})
			if !tc.noRR && onCanvas && (cdev.x < f.outer.x || cdev.y < f.outer.y ||
				cdev.x+cdev.w > f.outer.x+f.outer.w ||
				cdev.y+cdev.h > f.outer.y+f.outer.h) {
				t.Fatalf("outer clip rect %+v does not hold caster %+v", f.outer, cdev)
			}
			if tc.blur <= 0 {
				return
			}
			// Blur path: the source is moved off-screen in device
			// space, far past any canvas, whatever the transform.
			dev := func(x, y float64) (float64, float64) {
				return f.xf[0]*x + f.xf[2]*y + f.xf[4],
					f.xf[1]*x + f.xf[3]*y + f.xf[5]
			}
			sx, sy := dev(f.geom.x, f.geom.y)
			ds := float64(tc.scale)
			m := b.xfCur
			// Every corner of the source must be left of the canvas
			// (device x < 0), wherever the caster is.
			for _, c := range [][2]float64{
				{f.geom.x, f.geom.y}, {f.geom.x + f.geom.w, f.geom.y},
				{f.geom.x, f.geom.y + f.geom.h},
				{f.geom.x + f.geom.w, f.geom.y + f.geom.h},
			} {
				// The fallback path can reach radius past the rect.
				reach := effRadius(tc.radius, tc.spread, caster) * ds *
					(math.Abs(m[0]) + math.Abs(m[1]) + math.Abs(m[2]) + math.Abs(m[3]))
				if x, _ := dev(c[0], c[1]); x+reach > -shadowOffscreenMargin {
					t.Fatalf("source corner at device x=%g is within the %g px margin of the canvas", x, shadowOffscreenMargin)
				}
			}
			// The arcTo fallback does not limit an oversized radius, so
			// its control points plus the radius must stay off-canvas.
			rr := effRadius(tc.radius, tc.spread, caster) * ds *
				(math.Abs(m[0]) + math.Abs(m[1]) + math.Abs(m[2]) + math.Abs(m[3]))
			for _, p := range f.pts {
				if p[0]+rr >= 0 {
					t.Fatalf("path point at device x=%g (+radius %g) is on the canvas", p[0], rr)
				}
			}
			if tc.noRR && len(f.pts) == 0 && !math.IsInf(float64(tc.radius), 0) {
				t.Fatal("arcTo fallback recorded no path points")
			}
			// The shadow offset carries the source back to the
			// caster plus the requested offset, in bitmap pixels.
			// The offset skips the canvas transform, the source
			// does not.
			wx, wy := caster.x-float64(tc.spread), caster.y-float64(tc.spread)
			ox, oy := float64(tc.offX), float64(tc.offY)
			wantX := ds * (m[0]*(wx+ox) + m[2]*(wy+oy) + m[4])
			wantY := ds * (m[1]*(wx+ox) + m[3]*(wy+oy) + m[5])
			gx, gy := sx+f.offsetX, sy+f.offsetY
			// Under the arcTo fallback the recorded geometry is the
			// control-point box, not the rect, so skip the landing check.
			if !tc.noRR && (math.Abs(gx-wantX) > 1e-6 || math.Abs(gy-wantY) > 1e-6) {
				t.Fatalf("shadow lands at (%g,%g), want (%g,%g)",
					gx, gy, wantX, wantY)
			}
		})
	}
}

// Canvas shadowBlur is in bitmap pixels and ignores the canvas transform,
// like the shadow offsets (#1421). The backend must scale BlurRadius by
// dpiScale and by the transform's area scale, so the glow matches the
// soft and Metal backends (BlurRadius * dpiScale, sigma = blur / 2).
func TestDrawShadowBlurInBitmapPixels(t *testing.T) {
	nan := math.NaN()
	cases := []struct {
		name  string
		blur  float32
		scale float32
		xf    affine
		want  float64
	}{
		{"dpi1", 2, 1, affine{1, 0, 0, 1, 0, 0}, 2},
		{"dpi2", 2, 2, affine{1, 0, 0, 1, 0, 0}, 4},
		{"zoom2-dpi2", 2, 2, affine{2, 0, 0, 2, 5, 7}, 8},
		{"quarter-turn", 2, 1, affine{0, 1, -1, 0, 0, 0}, 2},
		// sqrt(|det|) = sqrt(4) = 2: the geometric mean of the axis scales.
		{"non-uniform", 2, 1, affine{4, 0, 0, 1, 0, 0}, 4},
		{"degenerate", 2, 1, affine{}, 0},
		// A non-finite result is not assignable: canvas would keep the
		// stale value, so the backend falls back to BlurRadius * dpiScale.
		{"nan-matrix", 2, 2, affine{nan, 0, 0, nan, 0, 0}, 4},
		// A NaN or Inf radius has no usable fallback: write 0.
		{"nan-blur", float32(nan), 1, affine{1, 0, 0, 1, 0, 0}, 0},
		{"inf-blur", float32(math.Inf(1)), 1, affine{1, 0, 0, 1, 0, 0}, 0},
		// The cap is in bitmap pixels, as soft.maxBlur is.
		{"huge-blur", 1e6, 2, affine{1, 0, 0, 1, 0, 0}, maxBlurPx},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := newShadowCtx(t)
			b := &Backend{ctx2d: ctx.obj, dpiScale: tc.scale, hasRoundRect: true}
			b.resetTransforms()
			b.xfCur = tc.xf
			// A stale value: a row that expects 0 fails if the backend
			// skips the assignment instead of writing 0.
			ctx.obj.Set("shadowBlur", 99.0)
			b.drawShadow(&gui.RenderCmd{
				Kind: gui.RenderShadow,
				X:    20, Y: 30, W: 100, H: 40,
				Radius: 6, BlurRadius: tc.blur,
				Color: gui.RGBA(47, 111, 224, 63),
			})
			if len(ctx.fills) != 1 {
				t.Fatalf("fills = %d, want 1", len(ctx.fills))
			}
			// Written as !(<=) so a NaN result fails: NaN > x is false.
			if got := ctx.fills[0].blur; !(math.Abs(got-tc.want) <= 1e-9) {
				t.Fatalf("shadowBlur = %g, want %g", got, tc.want)
			}
		})
	}
}

// Without native roundRect the arcTo fallback must limit an oversized
// radius to half the smaller side, as roundRect does. Every shape built
// from one rect (a caster's fill, a shadow's clip hole) then matches
// (#1419).
func TestRoundedRectPathFallbackLimitsRadius(t *testing.T) {
	for _, tc := range []struct{ radius, want float64 }{
		{200, 20}, // 100x40 rect: half the smaller side
		{6, 6},    // in range: unchanged
		{math.MaxFloat32, 20},
	} {
		ctx := newShadowCtx(t)
		b := &Backend{ctx2d: ctx.obj, dpiScale: 1}
		b.roundedRectPath(0, 0, 100, 40, tc.radius)
		if len(ctx.arcR) != 4 {
			t.Fatalf("radius %g: arcTo calls = %d, want 4", tc.radius, len(ctx.arcR))
		}
		for _, r := range ctx.arcR {
			if r != tc.want {
				t.Fatalf("radius %g: arcTo radius = %g, want %g", tc.radius, r, tc.want)
			}
		}
	}
}
