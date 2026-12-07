//go:build js && wasm

package web

import (
	"fmt"
	"math"
	"strings"
	"syscall/js"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/homography"
)

// ctxState is the part of a canvas 2D state the WebGL path relies on:
// the clip rects in force and the transform and filter operations
// applied since the frame began.
type ctxState struct {
	clips  []string
	xf     []string
	filter string
}

func (s ctxState) String() string {
	return fmt.Sprintf("clips=%v xf=%v filter=%q", s.clips, s.xf, s.filter)
}

// stateCtx is a fake 2D context that models save/restore, clip and
// transform state, and records fills with the state they ran under.
type stateCtx struct {
	t     *testing.T
	obj   js.Value
	cur   ctxState
	stack []ctxState
	path  string // last rect() since beginPath
	fills []string
	errs  []string
}

func newStateCtx(t *testing.T) *stateCtx {
	t.Helper()
	c := &stateCtx{t: t, obj: js.Global().Get("Object").New()}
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
	copyState := func(s ctxState) ctxState {
		return ctxState{
			clips:  append([]string(nil), s.clips...),
			xf:     append([]string(nil), s.xf...),
			filter: s.filter,
		}
	}
	// filter is a property the backend sets directly, and a real
	// context saves and restores it with the rest of the state.
	on("save", func([]js.Value) {
		st := copyState(c.cur)
		st.filter = c.filterNow()
		c.stack = append(c.stack, st)
	})
	on("restore", func([]js.Value) {
		if len(c.stack) == 0 {
			c.errs = append(c.errs, "restore without save")
			return
		}
		c.cur = c.stack[len(c.stack)-1]
		c.stack = c.stack[:len(c.stack)-1]
		c.obj.Set("filter", c.cur.filter)
	})
	on("beginPath", func([]js.Value) { c.path = "" })
	on("rect", func(a []js.Value) {
		c.path = fmt.Sprintf("%g,%g %gx%g", a[0].Float(), a[1].Float(), a[2].Float(), a[3].Float())
	})
	on("clip", func([]js.Value) { c.cur.clips = append(c.cur.clips, c.path) })
	xf := func(name string) func([]js.Value) {
		return func(a []js.Value) {
			parts := make([]string, len(a))
			for i, v := range a {
				parts[i] = fmt.Sprintf("%g", v.Float())
			}
			c.cur.xf = append(c.cur.xf, name+"("+strings.Join(parts, ",")+")")
		}
	}
	on("translate", xf("translate"))
	on("rotate", xf("rotate"))
	on("transform", xf("transform"))
	on("setTransform", xf("setTransform"))
	for _, n := range []string{"moveTo", "lineTo", "closePath", "fillRect"} {
		on(n, func([]js.Value) {})
	}
	on("fill", func([]js.Value) {
		s := c.cur
		s.filter = c.filterNow()
		c.fills = append(c.fills, s.String())
	})
	return c
}

// filterNow reads the filter property the backend sets directly.
func (c *stateCtx) filterNow() string {
	if v := c.obj.Get("filter"); v.Type() == js.TypeString {
		return v.String()
	}
	return ""
}

// newStateBackend is a Canvas2D backend over a stateCtx.
func newStateBackend(t *testing.T) (*Backend, *stateCtx) {
	t.Helper()
	ctx := newStateCtx(t)
	b := &Backend{ctx2d: ctx.obj, dpiScale: 1}
	b.resetTransforms()
	return b, ctx
}

func clipCmd(x, y, w, h float32) gui.RenderCmd {
	return gui.RenderCmd{Kind: gui.RenderClip, X: x, Y: y, W: w, H: h}
}

// svgCmd is a one-triangle mesh covering (x, y)–(x+10, y+10). Its
// fill records the 2D state it ran under.
func svgCmd(x, y float32) gui.RenderCmd {
	return gui.RenderCmd{
		Kind:      gui.RenderSvg,
		Triangles: []float32{0, 0, 10, 0, 0, 10},
		Color:     gui.RGB(255, 0, 0),
		X:         x, Y: y, Scale: 1,
	}
}

func checkNoErrs(t *testing.T, ctx *stateCtx) {
	t.Helper()
	if len(ctx.errs) > 0 {
		t.Errorf("2D context misuse: %v", ctx.errs)
	}
}

// lastXf returns the last canvas transform op recorded on a fill.
// Rotation brackets keep their matrix in Go and apply it with
// setTransform (draw_transform.go), not on the canvas save stack, so
// the current transform is the last setTransform before the fill.
func lastXf(fill string) string {
	_, after, found := strings.Cut(fill, "xf=[")
	if !found {
		return ""
	}
	before, _, found := strings.Cut(after, "] filter=")
	if !found {
		return ""
	}
	ops := strings.Fields(before)
	if len(ops) == 0 {
		return ""
	}
	return ops[len(ops)-1]
}

const xfIdentity = "setTransform(1,0,0,1,0,0)"

// xfOp formats an affine as the fake 2D context records setTransform:
// one %g per component, comma-separated.
func xfOp(m affine) string {
	return fmt.Sprintf("setTransform(%g,%g,%g,%g,%g,%g)",
		m[0], m[1], m[2], m[3], m[4], m[5])
}

// rot90about5050 is the canvas transform of a 90° rotation about
// (50,50), computed the same way beginRotation does so the float
// formatting (cos(90°) is 6e-17, not 0) matches exactly.
func rot90about5050() affine {
	const cx, cy = 50.0, 50.0
	sin, cos := math.Sincos(90 * math.Pi / 180)
	return affine{cos, sin, -sin, cos,
		cx - cos*cx + sin*cy,
		cy - sin*cx - cos*cy}
}

// A clip inside a rotation bracket must not undo the rotation. The
// rotation is kept in Go and reapplied with setTransform after every
// clip rebuild, so it is not on the canvas save stack for a clip
// restore to pop.
func TestClipInsideRotationKeepsTransform(t *testing.T) {
	b, ctx := newStateBackend(t)
	b.drawCmds([]gui.RenderCmd{
		clipCmd(0, 0, 1000, 1000),
		{Kind: gui.RenderRotateBegin, RotAngle: 90, RotCX: 50, RotCY: 50},
		clipCmd(0, 0, 500, 500), svgCmd(10, 10),
		{Kind: gui.RenderRotateEnd},
		svgCmd(20, 20),
	})
	if len(ctx.fills) != 2 {
		t.Fatalf("fills = %v, want 2", ctx.fills)
	}
	if f := ctx.fills[0]; !strings.Contains(f, "clips=[0,0 500x500]") || lastXf(f) != xfOp(rot90about5050()) {
		t.Errorf("fill inside the bracket = %s, want clip 0,0 500x500 drawn under %s", f, xfOp(rot90about5050()))
	}
	if f := ctx.fills[1]; lastXf(f) != xfIdentity {
		t.Errorf("fill after the bracket = %s, want it drawn under %s", f, xfIdentity)
	}
	checkNoErrs(t, ctx)
}

// The same for a filter bracket: its blur must survive a clip.
func TestClipInsideFilterKeepsFilter(t *testing.T) {
	b, ctx := newStateBackend(t)
	b.drawCmds([]gui.RenderCmd{
		clipCmd(0, 0, 1000, 1000),
		{Kind: gui.RenderFilterBegin, BlurRadius: 4},
		clipCmd(0, 0, 500, 500), svgCmd(10, 10),
		{Kind: gui.RenderFilterEnd},
	})
	if len(ctx.fills) != 1 {
		t.Fatalf("fills = %v, want 1", ctx.fills)
	}
	if f := ctx.fills[0]; !strings.Contains(f, "clips=[0,0 500x500]") ||
		!strings.Contains(f, `filter="blur(4px)"`) {
		t.Errorf("fill = %s, want clip 0,0 500x500 under blur(4px)", f)
	}
	if v := ctx.filterNow(); v != "" {
		t.Errorf("filter after the bracket = %q, want none", v)
	}
	checkNoErrs(t, ctx)
}

// A stencil clip begun inside a rotation is replayed under that
// rotation when a later rect clip forces a replay: the stencil keeps
// the canvas transform from when it opened.
func TestStencilClipReplaysUnderItsBracket(t *testing.T) {
	b, ctx := newStateBackend(t)
	b.drawCmds([]gui.RenderCmd{
		{Kind: gui.RenderRotateBegin, RotAngle: 90, RotCX: 50, RotCY: 50},
		{Kind: gui.RenderStencilBegin, X: 5, Y: 5, W: 20, H: 20},
		clipCmd(0, 0, 500, 500), svgCmd(10, 10),
		{Kind: gui.RenderStencilEnd},
		{Kind: gui.RenderRotateEnd},
	})
	if len(ctx.fills) != 1 {
		t.Fatalf("fills = %v, want 1", ctx.fills)
	}
	if f := ctx.fills[0]; !strings.Contains(f, "clips=[0,0 500x500 5,5 20x20]") || lastXf(f) != xfOp(rot90about5050()) {
		t.Errorf("fill = %s, want the rect clip, then the stencil under %s", f, xfOp(rot90about5050()))
	}
	checkNoErrs(t, ctx)
}

// Nested brackets close in order: after the inner one the outer
// rotation is still in force, after both the transform is identity.
func TestNestedBracketsClose(t *testing.T) {
	b, ctx := newStateBackend(t)
	b.drawCmds([]gui.RenderCmd{
		{Kind: gui.RenderRotateBegin, RotAngle: 90, RotCX: 50, RotCY: 50},
		{Kind: gui.RenderRotateBegin, RotAngle: 45, RotCX: 10, RotCY: 10},
		clipCmd(0, 0, 500, 500), svgCmd(10, 10),
		{Kind: gui.RenderRotateEnd},
		svgCmd(20, 20),
		{Kind: gui.RenderRotateEnd},
		svgCmd(30, 30),
	})
	if len(ctx.fills) != 3 {
		t.Fatalf("fills = %v, want 3", ctx.fills)
	}
	// The inner fill composes both rotations, so its transform is
	// neither identity nor the outer rotation alone.
	if got := lastXf(ctx.fills[0]); got == xfIdentity || got == xfOp(rot90about5050()) {
		t.Errorf("fill in the inner bracket = %s, want the composed transform, got %q", ctx.fills[0], got)
	}
	if got := lastXf(ctx.fills[1]); got != xfOp(rot90about5050()) {
		t.Errorf("fill in the outer bracket = %s, want %s", ctx.fills[1], xfOp(rot90about5050()))
	}
	if got := lastXf(ctx.fills[2]); got != xfIdentity {
		t.Errorf("fill after both = %s, want %s", ctx.fills[2], xfIdentity)
	}
	checkNoErrs(t, ctx)
}

// blurCases is shared by the filter bracket and RenderBlur tests. want
// is the filter bracket's blur in bitmap pixels for BlurRadius 2;
// RenderBlur's sigma is half of it, as in the soft backend.
var blurCases = []struct {
	name  string
	scale float32
	xf    affine
	want  float64
}{
	{"dpi1", 1, affineIdentity, 2},
	{"dpi2", 2, affineIdentity, 4},
	{"dpi-unset", 0, affineIdentity, 2},
	{"zoom2-dpi2", 2, affine{2, 0, 0, 2, 5, 7}, 8},
	{"quarter-turn", 1, affine{0, 1, -1, 0, 0, 0}, 2},
	{"nan-matrix", 2, affine{math.NaN(), 0, 0, math.NaN(), 0, 0}, 4},
	// Capped at maxBlurPx, as in the soft backend: a zoom cannot ask the
	// browser for an unbounded blur.
	{"huge-zoom", 2, affine{1e6, 0, 0, 1e6, 0, 0}, maxBlurPx},
}

// Canvas filter blur(Npx) is in bitmap pixels and ignores the canvas
// transform (#1422), so the backend scales it, as the soft backend does.
func TestFilterBlurInBitmapPixels(t *testing.T) {
	for _, tc := range blurCases {
		t.Run(tc.name, func(t *testing.T) {
			b, ctx := newStateBackend(t)
			b.dpiScale, b.xfCur = tc.scale, tc.xf
			b.beginFilter(&gui.RenderCmd{Kind: gui.RenderFilterBegin, BlurRadius: 2})
			want := fmt.Sprintf("blur(%gpx)", tc.want)
			if got := ctx.filterNow(); got != want {
				t.Errorf("filter = %q, want %q", got, want)
			}
			b.endFilter()
			checkNoErrs(t, ctx)
		})
	}
}

// A clip replays the open brackets. The filter must keep the size it had
// when it opened, not take the scale of a transform opened inside it.
func TestFilterBlurKeptAcrossReplay(t *testing.T) {
	b, ctx := newStateBackend(t)
	zoom2 := &homography.Mat{2, 0, 0, 0, 2, 0, 0, 0, 1}
	zoom3 := &homography.Mat{3, 0, 0, 0, 3, 0, 0, 0, 1}
	b.drawCmds([]gui.RenderCmd{
		{Kind: gui.RenderTransformBegin, Homography: zoom2, W: 200, H: 200},
		{Kind: gui.RenderFilterBegin, BlurRadius: 4},
		{Kind: gui.RenderTransformBegin, Homography: zoom3, W: 200, H: 200},
		clipCmd(0, 0, 500, 500), svgCmd(10, 10),
		{Kind: gui.RenderTransformEnd},
		{Kind: gui.RenderFilterEnd},
		{Kind: gui.RenderTransformEnd},
	})
	if len(ctx.fills) != 1 {
		t.Fatalf("fills = %v, want 1", ctx.fills)
	}
	if f := ctx.fills[0]; !strings.Contains(f, `filter="blur(8px)"`) {
		t.Errorf("fill = %s, want blur(8px)", f)
	}
	checkNoErrs(t, ctx)
}

// noBlurRadii are radii that give no usable blur.
var noBlurRadii = []float32{0, -1, float32(math.NaN()), float32(math.Inf(1))}

// A filter bracket with no usable blur sets no filter, and still closes
// in balance.
func TestFilterBlurUnusableRadius(t *testing.T) {
	for _, radius := range noBlurRadii {
		b, ctx := newStateBackend(t)
		b.beginFilter(&gui.RenderCmd{Kind: gui.RenderFilterBegin, BlurRadius: radius})
		if got := ctx.filterNow(); got != "" {
			t.Errorf("radius %g: filter = %q, want none", radius, got)
		}
		b.endFilter()
		if len(b.brackets) != 0 || len(ctx.stack) != 0 {
			t.Errorf("radius %g: brackets=%d saves=%d, want 0",
				radius, len(b.brackets), len(ctx.stack))
		}
		checkNoErrs(t, ctx)
	}
}

// RenderBlur's sigma is half of BlurRadius, in bitmap pixels (#1422).
func TestDrawBlurInBitmapPixels(t *testing.T) {
	run := func(t *testing.T, radius, scale float32, xf affine) string {
		b, ctx := newStateBackend(t)
		b.dpiScale, b.xfCur = scale, xf
		var got string
		f := js.FuncOf(func(js.Value, []js.Value) any {
			got = ctx.filterNow()
			return nil
		})
		t.Cleanup(f.Release)
		ctx.obj.Set("fillRect", f)
		b.drawBlur(&gui.RenderCmd{
			Kind: gui.RenderBlur, W: 10, H: 10,
			BlurRadius: radius, Color: gui.RGB(255, 0, 0),
		})
		checkNoErrs(t, ctx)
		return got
	}
	for _, tc := range blurCases {
		t.Run(tc.name, func(t *testing.T) {
			want := fmt.Sprintf("blur(%gpx)", tc.want/2)
			if got := run(t, 2, tc.scale, tc.xf); got != want {
				t.Errorf("filter = %q, want %q", got, want)
			}
		})
	}
	// No usable blur: the filter is left unset.
	for _, radius := range noBlurRadii {
		if got := run(t, radius, 2, affineIdentity); got != "" {
			t.Errorf("radius %g: filter = %q, want none", radius, got)
		}
	}
}
