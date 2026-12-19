package gui

import (
	"math"
	"testing"
	"time"
)

// drawerClick sends a left press and release at (x, y).
func drawerClick(w *Window, x, y float32) {
	down := Event{Type: EventMouseDown, MouseButton: MouseLeft, MouseX: x, MouseY: y}
	w.EventFn(&down)
	w.settle()
	up := Event{Type: EventMouseUp, MouseButton: MouseLeft, MouseX: x, MouseY: y}
	w.EventFn(&up)
	w.settle()
	w.TestRender(nil)
}

// drawerPanel returns the panel shape: the only child of the layer root.
func drawerPanel(t *testing.T, w *Window) *Shape {
	t.Helper()
	layers := w.layout.Children
	d := dialogLayerIndex(layers)
	if d < 0 {
		t.Fatal("no dialog layer")
	}
	if len(layers[d].Children) != 1 || layers[d].Children[0].Shape == nil {
		t.Fatalf("drawer root has %d children, want the panel", len(layers[d].Children))
	}
	return layers[d].Children[0].Shape
}

// openDrawer shows a drawer and lets its slide-in finish, so a test sees the
// panel at rest. The slide tests below use openDrawerSliding instead.
func openDrawer(t *testing.T, cfg DrawerCfg) *Window {
	t.Helper()
	w := openDrawerSliding(t, cfg)
	settleDrawer(w)
	return w
}

func openDrawerSliding(t *testing.T, cfg DrawerCfg) *Window {
	t.Helper()
	return alertTestWindow(t, func(w *Window) { w.Drawer(cfg) })
}

// settleDrawer runs the slide to its end and renders the result.
func settleDrawer(w *Window) {
	w.TestStep(0)
	w.TestStep(drawerSlideDuration + 50*time.Millisecond)
	w.TestRender(nil)
}

func TestDrawerCurtainIsTheLayerRoot(t *testing.T) {
	c := RGBA(0, 0, 0, 120)
	w := openDrawer(t, DrawerCfg{Title: "t", CurtainColor: c})
	layers := w.layout.Children
	d := dialogLayerIndex(layers)
	if d < 0 {
		t.Fatal("no dialog layer")
	}
	root := layers[d].Shape
	if root.Color != c || root.Width != 400 || root.Height != 300 {
		t.Errorf("root = %v %vx%v, want the curtain over the whole window",
			root.Color, root.Width, root.Height)
	}
	// No second curtain layer under it.
	for i := range d {
		if s := layers[i].Shape; s != nil && s.Float && s.Width == 400 && s.Height == 300 {
			t.Errorf("layer %d is an extra window-sized float", i)
		}
	}
}

func TestDrawerEdgeGeometry(t *testing.T) {
	cases := []struct {
		name       string
		edge       DrawerEdge
		x, y, w, h float32
	}{
		{"start", DrawerStart, 0, 0, 200, 300},
		{"end", DrawerEnd, 200, 0, 200, 300},
		{"top", DrawerTop, 0, 0, 400, 200},
		{"bottom", DrawerBottom, 0, 100, 400, 200},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := openDrawer(t, DrawerCfg{Edge: tc.edge, Size: 200})
			s := drawerPanel(t, w)
			if s.X != tc.x || s.Y != tc.y || s.Width != tc.w || s.Height != tc.h {
				t.Errorf("panel = %v,%v %vx%v, want %v,%v %vx%v",
					s.X, s.Y, s.Width, s.Height, tc.x, tc.y, tc.w, tc.h)
			}
		})
	}
}

func TestDrawerSizeClampedToWindow(t *testing.T) {
	w := openDrawer(t, DrawerCfg{Size: 9999})
	if s := drawerPanel(t, w); s.Width != 400 || s.Height != 300 {
		t.Errorf("panel = %vx%v, want the window's 400x300", s.Width, s.Height)
	}
}

// A NaN or infinite Size takes the default, not a NaN panel.
func TestDrawerNonFiniteSizeTakesDefault(t *testing.T) {
	for _, size := range []float32{float32(math.NaN()), float32(math.Inf(1))} {
		w := openDrawer(t, DrawerCfg{Size: size})
		if s := drawerPanel(t, w); s.Width != 360 || s.Height != 300 {
			t.Errorf("Size %v: panel = %vx%v, want 360x300", size, s.Width, s.Height)
		}
	}
}

func TestDrawerCurtainClickDismisses(t *testing.T) {
	var got []DismissReason
	w := openDrawer(t, DrawerCfg{Size: 200, OnDismiss: func(r DismissReason, _ *Window) {
		got = append(got, r)
	}})
	drawerClick(w, 350, 150) // right of a 200-wide start panel
	settleDrawer(w)          // the drawer slides out, then closes
	if w.DialogIsVisible() {
		t.Error("drawer still open after a click on the curtain")
	}
	if len(got) != 1 || got[0] != DismissOutside {
		t.Errorf("OnDismiss = %v, want [DismissOutside]", got)
	}
}

func TestDrawerPanelClickKeepsItOpen(t *testing.T) {
	var calls int
	w := openDrawer(t, DrawerCfg{Size: 200, OnDismiss: func(DismissReason, *Window) { calls++ }})
	drawerClick(w, 100, 150)
	if !w.DialogIsVisible() || calls != 0 {
		t.Errorf("visible = %v, calls = %d, want open and 0", w.DialogIsVisible(), calls)
	}
}

func TestDrawerClickOutsideDisabled(t *testing.T) {
	w := openDrawer(t, DrawerCfg{Size: 200, ClickOutsideDisabled: true})
	drawerClick(w, 350, 150)
	if !w.DialogIsVisible() {
		t.Error("drawer closed on a curtain click with ClickOutsideDisabled")
	}
}

func TestDrawerEscapeDismisses(t *testing.T) {
	var got []DismissReason
	w := openDrawer(t, DrawerCfg{OnDismiss: func(r DismissReason, _ *Window) {
		got = append(got, r)
	}})
	e := Event{Type: EventKeyDown, KeyCode: KeyEscape}
	w.EventFn(&e)
	settleDrawer(w)
	if w.DialogIsVisible() || len(got) != 1 || got[0] != DismissEscape {
		t.Errorf("visible = %v, OnDismiss = %v, want closed and [DismissEscape]",
			w.DialogIsVisible(), got)
	}
}

func TestDrawerContentIsLive(t *testing.T) {
	n := 0
	w := openDrawer(t, DrawerCfg{Content: func(*Window) View {
		n++
		return Text(TextCfg{Text: "body"})
	}})
	before := n
	w.TestRender(nil)
	if n <= before {
		t.Error("Content was not rebuilt on the next frame")
	}
}

// A widget in the drawer takes Escape before the drawer does: the panel is in
// the root's subtree, so the key reaches the focused widget first.
func TestDrawerWidgetSeesEscapeFirst(t *testing.T) {
	var widgetKeys int
	w := openDrawer(t, DrawerCfg{Content: func(*Window) View {
		return Column(ContainerCfg{
			ID:         "box",
			Focusable:  true,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			OnKeyDown: func(ctx EventCtx) {
				if ctx.Event.KeyCode == KeyEscape {
					widgetKeys++
					ctx.Consume()
				}
			},
			Content: []View{Text(TextCfg{Text: "x"})},
		})
	}})
	w.SetFocus(w.ResolveID("box")[0])
	e := Event{Type: EventKeyDown, KeyCode: KeyEscape}
	w.EventFn(&e)
	w.TestRender(nil)
	if widgetKeys != 1 || !w.DialogIsVisible() {
		t.Errorf("widget keys = %d, visible = %v, want 1 and still open",
			widgetKeys, w.DialogIsVisible())
	}
}

// With no FocusID, a drawer opens with focus on its first tab stop.
func TestDrawerFocusesFirstTabStop(t *testing.T) {
	w := openDrawer(t, DrawerCfg{Content: func(*Window) View {
		return Button(ButtonCfg{ID: "first", Content: []View{Text(TextCfg{Text: "a"})}})
	}})
	ids := w.ResolveID("first")
	if len(ids) != 1 || w.FocusID() != ids[0] {
		t.Errorf("focus = %q, want %v", w.FocusID(), ids)
	}
}

// The release of the press that closed the drawer must not reach the app
// shape under the pointer.
func TestDrawerCurtainClickDropsRelease(t *testing.T) {
	var ups int
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			ID:         "app",
			Sizing:     FillFill,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			OnMouseUp:  func(EventCtx) { ups++ },
		})
	})
	// Reduced motion closes the drawer on the press itself. With a slide the
	// drawer layer would still be there for the release and swallow it, so the
	// dropped-press line would go untested.
	w.nativePlatform = flipReducedMotionPlatform{}
	w.Drawer(DrawerCfg{Size: 200})
	w.TestRender(nil)
	drawerClick(w, 350, 150)
	if w.DialogIsVisible() {
		t.Fatal("drawer still open")
	}
	if ups != 0 {
		t.Errorf("app OnMouseUp ran %d times, want 0", ups)
	}
}

// The panel starts off its edge and the curtain starts clear.
func TestDrawerStartsHidden(t *testing.T) {
	// The panel and its shadow are both off the window, so no shadow shows at
	// the edge on the first frame of the slide-in.
	reach := drawerShadowReach(DefaultDialogStyle.Shadow)
	if reach <= 0 {
		t.Fatal("the dialog theme has no shadow; the test would prove nothing")
	}
	cases := []struct {
		name string
		edge DrawerEdge
		// off is how far the far side of the panel is past the window edge.
		off func(s *Shape) float32
	}{
		{"start", DrawerStart, func(s *Shape) float32 { return -(s.X + s.Width) }},
		{"end", DrawerEnd, func(s *Shape) float32 { return s.X - 400 }},
		{"top", DrawerTop, func(s *Shape) float32 { return -(s.Y + s.Height) }},
		{"bottom", DrawerBottom, func(s *Shape) float32 { return s.Y - 300 }},
	}
	for _, tc := range cases {
		w := openDrawerSliding(t, DrawerCfg{Size: 200, Edge: tc.edge})
		if got := tc.off(drawerPanel(t, w)); got < reach {
			t.Errorf("%s: panel is %v past the edge, want at least the shadow reach %v",
				tc.name, got, reach)
		}
	}
	w := openDrawerSliding(t, DrawerCfg{Size: 200})
	layers := w.layout.Children
	if c := layers[dialogLayerIndex(layers)].Shape.Color; c.A != 0 {
		t.Errorf("curtain alpha = %d, want 0 at the start of the slide", c.A)
	}
}

// Mid-slide the panel is the size it has at rest and every child moved by the
// same amount, so nothing inside reflows while it slides.
func TestDrawerSlideDoesNotReflow(t *testing.T) {
	cfg := DrawerCfg{Size: 200, Title: "Filters", Content: func(*Window) View {
		return Text(TextCfg{Text: "A long line that wraps inside a narrow drawer", Mode: TextModeWrap})
	}}
	rest := openDrawer(t, cfg)
	restPanel := &rest.layout.Children[dialogLayerIndex(rest.layout.Children)].Children[0]

	mid := openDrawerSliding(t, cfg)
	mid.TestStep(0)
	mid.TestStep(drawerSlideDuration / 2)
	mid.TestRender(nil)
	midPanel := &mid.layout.Children[dialogLayerIndex(mid.layout.Children)].Children[0]

	dx := midPanel.Shape.X - restPanel.Shape.X
	if dx >= 0 || dx <= -200 {
		t.Fatalf("mid-slide shift = %v, want between -200 and 0", dx)
	}
	var walk func(a, b *Layout)
	walk = func(a, b *Layout) {
		if a.Shape.Width != b.Shape.Width || a.Shape.Height != b.Shape.Height {
			t.Errorf("size %vx%v at rest, %vx%v mid-slide",
				a.Shape.Width, a.Shape.Height, b.Shape.Width, b.Shape.Height)
		}
		// A float32 ulp of slack: a scrollbar's X is computed, not copied.
		if f32Abs(b.Shape.X-a.Shape.X-dx) > 0.01 || b.Shape.Y != a.Shape.Y {
			t.Errorf("child moved by %v,%v, want %v,0",
				b.Shape.X-a.Shape.X, b.Shape.Y-a.Shape.Y, dx)
		}
		if len(a.Children) != len(b.Children) {
			t.Fatalf("%d children at rest, %d mid-slide", len(a.Children), len(b.Children))
		}
		for i := range a.Children {
			walk(&a.Children[i], &b.Children[i])
		}
	}
	walk(restPanel, midPanel)
}

// Escape slides the drawer out first and removes it when the slide ends. The
// dismiss callback runs once, even if Escape is pressed again meanwhile.
func TestDrawerEscapeSlidesOut(t *testing.T) {
	var got []DismissReason
	w := openDrawer(t, DrawerCfg{Size: 200, OnDismiss: func(r DismissReason, _ *Window) {
		got = append(got, r)
	}})
	e := Event{Type: EventKeyDown, KeyCode: KeyEscape}
	w.EventFn(&e)
	w.TestStep(drawerSlideDuration / 2)
	w.TestRender(nil)
	if !w.DialogIsVisible() {
		t.Fatal("drawer gone mid-slide, want it still sliding out")
	}
	if s := drawerPanel(t, w); s.X >= 0 {
		t.Errorf("panel X = %v mid-exit, want it moving off the start edge", s.X)
	}
	e2 := Event{Type: EventKeyDown, KeyCode: KeyEscape}
	w.EventFn(&e2)
	settleDrawer(w)
	if w.DialogIsVisible() {
		t.Error("drawer still open after the exit slide")
	}
	if len(got) != 1 || got[0] != DismissEscape {
		t.Errorf("OnDismiss = %v, want one DismissEscape", got)
	}
}

// A dialog opened while the drawer slides out is not closed by the slide.
func TestDrawerExitDoesNotCloseALaterDialog(t *testing.T) {
	w := openDrawer(t, DrawerCfg{Size: 200})
	e := Event{Type: EventKeyDown, KeyCode: KeyEscape}
	w.EventFn(&e)
	w.Dialog(DialogCfg{DialogType: DialogMessage, Title: "next"})
	settleDrawer(w)
	if !w.DialogIsVisible() || w.dialogCfg.DialogType != DialogMessage {
		t.Error("the exit slide closed the dialog that replaced the drawer")
	}
}

// The app's own DialogDismiss closes at once, with no slide.
func TestDrawerAppDismissIsImmediate(t *testing.T) {
	w := openDrawer(t, DrawerCfg{Size: 200})
	w.DialogDismiss()
	w.TestRender(nil)
	if w.DialogIsVisible() {
		t.Error("DialogDismiss left the drawer open")
	}
}

// Escape starts the slide-out; a curtain click before it ends must not run the
// dismiss callback a second time.
func TestDrawerCurtainClickDuringExitRunsOneCallback(t *testing.T) {
	var got []DismissReason
	w := openDrawer(t, DrawerCfg{Size: 200, OnDismiss: func(r DismissReason, _ *Window) {
		got = append(got, r)
	}})
	e := Event{Type: EventKeyDown, KeyCode: KeyEscape}
	w.EventFn(&e)
	w.TestStep(drawerSlideDuration / 4)
	w.TestRender(nil)
	drawerClick(w, 380, 150)
	if !w.DialogIsVisible() {
		t.Error("a click mid-exit removed the drawer before its slide ended")
	}
	settleDrawer(w)
	if len(got) != 1 || got[0] != DismissEscape {
		t.Errorf("OnDismiss = %v, want one DismissEscape", got)
	}
}

// Content taller than the panel scrolls inside it and is clipped to it, so it
// never spills over the curtain or off the window.
func TestDrawerTallContentIsClippedAndScrolls(t *testing.T) {
	w := openDrawer(t, DrawerCfg{Size: 200, Edge: DrawerTop, Content: func(*Window) View {
		return Column(ContainerCfg{
			Sizing: FixedFixed, Width: 100, Height: 900,
			Padding: NoPadding, SizeBorder: NoBorder,
		})
	}})
	panel := drawerPanel(t, w)
	if !panel.Scrollable || !panel.Clip {
		t.Fatalf("panel Scrollable=%v Clip=%v, want both true",
			panel.Scrollable, panel.Clip)
	}
	if panel.Height > 200 {
		t.Errorf("panel height = %v, want at most 200", panel.Height)
	}
}

// Drawer A slides out; drawer B opens under reduced motion (no slide tween of
// its own, drawerStill). A's tween must not dismiss B when it ends.
func TestDrawerExitDoesNotCloseAReducedMotionDrawer(t *testing.T) {
	w := openDrawer(t, DrawerCfg{Size: 200})
	e := Event{Type: EventKeyDown, KeyCode: KeyEscape}
	w.EventFn(&e)
	w.nativePlatform = flipReducedMotionPlatform{}
	w.Drawer(DrawerCfg{Size: 200})
	settleDrawer(w)
	if !w.DialogIsVisible() || w.dialogCfg.DialogType != DialogDrawer {
		t.Error("the exit slide of drawer A closed drawer B")
	}
}

// A drawer that replaces a sliding-out drawer slides in and stays open.
func TestDrawerReplacesDrawerAndStaysOpen(t *testing.T) {
	w := openDrawer(t, DrawerCfg{Size: 200})
	e := Event{Type: EventKeyDown, KeyCode: KeyEscape}
	w.EventFn(&e)
	w.TestStep(drawerSlideDuration / 4)
	w.Drawer(DrawerCfg{Size: 240})
	settleDrawer(w)
	if !w.DialogIsVisible() || w.dialogCfg.drawerSize != 240 {
		t.Fatal("the replacing drawer is not open")
	}
	if w.dialogCfg.drawerHidden != 0 || w.dialogCfg.drawerClosing {
		t.Errorf("hidden=%v closing=%v, want a drawer at rest",
			w.dialogCfg.drawerHidden, w.dialogCfg.drawerClosing)
	}
}

// A new drawer opens at the top, not at the offset the last one was left at.
func TestDrawerOpensScrolledToTop(t *testing.T) {
	w := openDrawer(t, DrawerCfg{Size: 200})
	w.scrollY().Set(drawerPanelScrollID, -80)
	w.DialogDismiss()
	w.Drawer(DrawerCfg{Size: 200})
	if got := w.scrollY().GetOr(drawerPanelScrollID, 99); got != 0 {
		t.Errorf("scroll offset = %v, want 0", got)
	}
}

// A replaced file browser reports last, and its callback may open drawer B.
// The call that opened drawer A must then leave B's slide alone.
func TestDrawerOpenedByReplacedBrowserCallbackStillSlidesIn(t *testing.T) {
	w := alertTestWindow(t, func(w *Window) {
		w.fileBrowser = &fileBrowserState{cfg: fileBrowserCfg{
			onDone: func(_ NativeDialogResult, dw *Window) {
				dw.Drawer(DrawerCfg{Size: 240})
			},
		}}
		w.Drawer(DrawerCfg{Size: 200})
	})
	settleDrawer(w)
	if w.dialogCfg.drawerSize != 240 {
		t.Fatalf("drawer size = %v, want drawer B's 240", w.dialogCfg.drawerSize)
	}
	if w.dialogCfg.drawerHidden != 0 {
		t.Errorf("drawer B hidden = %v after the slide, want 0", w.dialogCfg.drawerHidden)
	}
}

// A wheel ease the last drawer left running must not write its offset back
// over the reset when the next drawer opens.
func TestDrawerOpensScrolledToTopDespiteRunningEase(t *testing.T) {
	cfg := DrawerCfg{Size: 200, Content: func(*Window) View {
		return Column(ContainerCfg{Sizing: FixedFixed, Width: 100, Height: 900,
			Padding: NoPadding, SizeBorder: NoBorder})
	}}
	w := openDrawer(t, cfg)
	w.ScrollVerticalToSmooth(drawerPanelScrollID, -300)
	// The ease must be running: it moves the offset off 0 before the dismiss.
	w.TestStep(50 * time.Millisecond)
	if w.scrollY().GetOr(drawerPanelScrollID, 0) == 0 {
		t.Fatal("the scroll ease did not start")
	}
	w.DialogDismiss()
	w.Drawer(cfg)
	settleDrawer(w)
	if got := w.scrollY().GetOr(drawerPanelScrollID, 99); got != 0 {
		t.Errorf("scroll offset = %v, want 0", got)
	}
}

// Under reduced motion a replaced file browser's callback may open drawer B and
// set its scroll. The call that opened drawer A must leave that offset alone.
func TestDrawerReducedMotionOpenedByBrowserCallbackKeepsScroll(t *testing.T) {
	w := alertTestWindow(t, func(w *Window) {
		w.nativePlatform = flipReducedMotionPlatform{}
		w.fileBrowser = &fileBrowserState{cfg: fileBrowserCfg{
			onDone: func(_ NativeDialogResult, dw *Window) {
				dw.Drawer(DrawerCfg{Size: 240, Content: tallDrawerContent})
				dw.scrollY().Set(drawerPanelScrollID, -40)
			},
		}}
		w.Drawer(DrawerCfg{Size: 200})
	})
	if w.dialogCfg.drawerSize != 240 {
		t.Fatalf("drawer size = %v, want drawer B's 240", w.dialogCfg.drawerSize)
	}
	if got := w.scrollY().GetOr(drawerPanelScrollID, 0); got != -40 {
		t.Errorf("scroll offset = %v, want drawer B's -40", got)
	}
}

// tallDrawerContent is taller than any test drawer, so the panel scrolls and
// a stored offset survives the layout clamp.
func tallDrawerContent(*Window) View {
	return Column(ContainerCfg{Sizing: FixedFixed, Width: 100, Height: 900,
		Padding: NoPadding, SizeBorder: NoBorder})
}

// DialogDrawer is exported, so an app can pass its own DialogCfg to w.Dialog.
// That drawer has no sequence number and no slide: Escape closes it at once.
func TestDrawerBuiltByAppClosesAtOnce(t *testing.T) {
	w := alertTestWindow(t, func(w *Window) {
		w.Dialog(DialogCfg{DialogType: DialogDrawer, Title: "mine"})
	})
	e := Event{Type: EventKeyDown, KeyCode: KeyEscape}
	w.EventFn(&e)
	w.TestRender(nil)
	if w.DialogIsVisible() {
		t.Error("Escape left an app-built drawer open")
	}
}

// Escape closes a drawer and puts focus back on what held it when the drawer
// opened (#1575).
func TestDrawerEscapeRestoresFocus(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 300})
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{ID: "root", Content: []View{
			Button(ButtonCfg{ID: "opener"}),
		}})
	})
	w.SetFocus(ScopeID("root", "opener"))
	w.Drawer(DrawerCfg{Title: "t"})
	w.TestRender(nil)
	settleDrawer(w)
	if w.FocusID() == ScopeID("root", "opener") {
		t.Fatal("drawer did not take focus")
	}
	e := Event{Type: EventKeyDown, KeyCode: KeyEscape}
	w.EventFn(&e)
	settleDrawer(w)
	if w.DialogIsVisible() {
		t.Fatal("drawer still visible after Escape")
	}
	if got := w.FocusID(); got != ScopeID("root", "opener") {
		t.Errorf("focus = %q, want %q", got, ScopeID("root", "opener"))
	}
}
