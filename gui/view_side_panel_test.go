package gui

import (
	"strings"
	"testing"
	"time"
)

func TestSidePanelOpenWidth(t *testing.T) {
	w := &Window{}
	v := SidePanel(SidePanelCfg{
		ID:    "sb",
		Open:  true,
		Width: 200,
		Content: []View{
			Text(TextCfg{Text: "nav"}),
		},
	})
	layout := generateViewLayout(v, w)
	if layout.Shape.Width != 200 {
		t.Errorf("open width = %f, want 200", layout.Shape.Width)
	}
}

func TestSidePanelClosedWidth(t *testing.T) {
	w := &Window{}
	v := SidePanel(SidePanelCfg{
		ID:    "sb",
		Open:  false,
		Width: 200,
		Content: []View{
			Text(TextCfg{Text: "nav"}),
		},
	})
	layout := generateViewLayout(v, w)
	if layout.Shape.Width != 0 {
		t.Errorf("closed width = %f, want 0", layout.Shape.Width)
	}
}

// TestSidePanelClosedStaysClosedAfterFitPass guards against the
// Fixed-width-0 degrade-to-content-sizing rule (issue #94) reopening
// a fully closed sidebar: layoutWidths grows a Fixed box with Width 0
// to its content width, so the closed sidebar must render childless.
// The child here has a definite Fixed width because Text measures 0
// under the nil test TextMeasurer and would mask the regression.
func TestSidePanelClosedStaysClosedAfterFitPass(t *testing.T) {
	w := &Window{}
	v := SidePanel(SidePanelCfg{
		ID:    "sb",
		Open:  false,
		Width: 200,
		Content: []View{
			Column(ContainerCfg{
				Sizing: FixedFixed,
				Width:  120,
				Height: 40,
			}),
		},
	})
	layout := generateViewLayout(v, w)
	layoutWidths(&layout)
	if layout.Shape.Width != 0 {
		t.Errorf("closed width after fit pass = %f, want 0",
			layout.Shape.Width)
	}
	if len(layout.Children) != 0 {
		t.Errorf("closed sidebar children = %d, want 0",
			len(layout.Children))
	}
}

func TestSidePanelInvisible(t *testing.T) {
	w := &Window{}
	v := SidePanel(SidePanelCfg{
		ID:        "sb",
		Invisible: true,
		Content:   []View{Text(TextCfg{Text: "x"})},
	})
	layout := generateViewLayout(v, w)
	if !layout.Shape.Disabled || !layout.Shape.OverDraw {
		t.Error("invisible sidebar should be disabled+overdraw")
	}
}

func TestSidePanelA11YRole(t *testing.T) {
	w := &Window{}
	v := SidePanel(SidePanelCfg{
		ID:      "sb",
		Open:    true,
		Width:   100,
		Content: []View{Text(TextCfg{Text: "x"})},
	})
	layout := generateViewLayout(v, w)
	if layout.Shape.A11YRole != AccessRoleGroup {
		t.Errorf("role = %d, want Group", layout.Shape.A11YRole)
	}
}

func TestSidePanelRuntimeStateInit(t *testing.T) {
	w := &Window{}
	v := SidePanel(SidePanelCfg{
		ID:      "sb",
		Open:    true,
		Width:   100,
		Content: []View{Text(TextCfg{Text: "x"})},
	})
	// The state is written during generation, not by the factory call:
	// only generation knows the ID scope the key must carry.
	_ = generateViewLayout(v, w)
	sm := StateMap[string, sidebarRuntimeState](
		w, nsSidebar, capFew)
	rt, ok := sm.Get("sb")
	if !ok {
		t.Fatal("runtime state should exist")
	}
	if !rt.Initialized {
		t.Error("should be initialized")
	}
	if rt.animFrac != 1 {
		t.Errorf("animFrac = %f, want 1 (open)", rt.animFrac)
	}
}

func TestSidePanelToggleToClosedPreservesState(t *testing.T) {
	w := &Window{}

	// First frame: sidebar is open.
	v := SidePanel(SidePanelCfg{
		ID:      "sb",
		Open:    true,
		Width:   200,
		Content: []View{Text(TextCfg{Text: "nav"})},
	})
	layout := generateViewLayout(v, w)
	if layout.Shape.Width != 200 {
		t.Fatalf("initial open width = %f, want 200", layout.Shape.Width)
	}

	// Simulate animation completing to closed: manually set state.
	sm := StateMap[string, sidebarRuntimeState](w, nsSidebar, capFew)
	sm.Set("sb", sidebarRuntimeState{animFrac: 0, prevOpen: false, Initialized: true})

	// Next frame: sidebar should stay closed.
	v2 := SidePanel(SidePanelCfg{
		ID:      "sb",
		Open:    false,
		Width:   200,
		Content: []View{Text(TextCfg{Text: "nav"})},
	})
	layout2 := generateViewLayout(v2, w)
	if layout2.Shape.Width != 0 {
		t.Errorf("closed width = %f, want 0", layout2.Shape.Width)
	}

	// Verify state is still consistent.
	rt, _ := sm.Get("sb")
	if rt.animFrac != 0 {
		t.Errorf("AnimFrac = %f, want 0", rt.animFrac)
	}
	if rt.prevOpen != false {
		t.Errorf("PrevOpen = %v, want false", rt.prevOpen)
	}
}

func TestSidePanelReinitAfterClearWithOpenFalse(t *testing.T) {
	w := &Window{}

	// First frame: sidebar is open, then cleared.
	_ = SidePanel(SidePanelCfg{
		ID:      "sb",
		Open:    true,
		Width:   200,
		Content: []View{Text(TextCfg{Text: "nav"})},
	})

	// Clear the state map entirely (simulating clearViewState).
	w.viewState.registry.Clear()

	// Next frame with Open=false: re-init should produce closed sidebar.
	v := SidePanel(SidePanelCfg{
		ID:      "sb",
		Open:    false,
		Width:   200,
		Content: []View{Text(TextCfg{Text: "nav"})},
	})
	layout := generateViewLayout(v, w)
	if layout.Shape.Width != 0 {
		t.Errorf("re-init closed width = %f, want 0", layout.Shape.Width)
	}

	sm := StateMap[string, sidebarRuntimeState](w, nsSidebar, capFew)
	rt, ok := sm.Get("sb")
	if !ok {
		t.Fatal("state should exist after re-init")
	}
	if rt.animFrac != 0 {
		t.Errorf("AnimFrac = %f, want 0", rt.animFrac)
	}
	if rt.prevOpen != false {
		t.Errorf("PrevOpen = %v, want false", rt.prevOpen)
	}
}

func TestSidePanelReinitAfterClearWithOpenTrue(t *testing.T) {
	w := &Window{}

	// First frame: sidebar is open, then cleared.
	_ = SidePanel(SidePanelCfg{
		ID:      "sb",
		Open:    true,
		Width:   200,
		Content: []View{Text(TextCfg{Text: "nav"})},
	})

	// Clear the state map entirely.
	w.viewState.registry.Clear()

	// Next frame with Open=true: re-init should produce open sidebar.
	v := SidePanel(SidePanelCfg{
		ID:      "sb",
		Open:    true,
		Width:   200,
		Content: []View{Text(TextCfg{Text: "nav"})},
	})
	layout := generateViewLayout(v, w)
	if layout.Shape.Width != 200 {
		t.Errorf("re-init open width = %f, want 200", layout.Shape.Width)
	}

	sm := StateMap[string, sidebarRuntimeState](w, nsSidebar, capFew)
	rt, ok := sm.Get("sb")
	if !ok {
		t.Fatal("state should exist after re-init")
	}
	if rt.animFrac != 1 {
		t.Errorf("AnimFrac = %f, want 1", rt.animFrac)
	}
}

func TestSidePanelNoDoubleAnimation(t *testing.T) {
	w := &Window{}

	// Open sidebar.
	v := SidePanel(SidePanelCfg{
		ID:      "sb",
		Open:    true,
		Width:   200,
		Content: []View{Text(TextCfg{Text: "nav"})},
	})
	_ = generateViewLayout(v, w)

	// Simulate closing animation halfway done.
	sm := StateMap[string, sidebarRuntimeState](w, nsSidebar, capFew)
	sm.Set("sb", sidebarRuntimeState{animFrac: 0.5, prevOpen: true, Initialized: true})

	// Now toggle closed — should start animation 0.5→0.
	v2 := SidePanel(SidePanelCfg{
		ID:      "sb",
		Open:    false,
		Width:   200,
		Content: []View{Text(TextCfg{Text: "nav"})},
	})
	layout2 := generateViewLayout(v2, w)
	// Still at 0.5 width (anim hasn't ticked yet).
	if layout2.Shape.Width != 100 {
		t.Errorf("width = %f, want 100 (half)", layout2.Shape.Width)
	}

	// PrevOpen should now be false.
	rt, _ := sm.Get("sb")
	if rt.prevOpen != false {
		t.Errorf("PrevOpen = %v, want false", rt.prevOpen)
	}

	// Same-frame second call (simulating double layout): should NOT restart animation.
	v3 := SidePanel(SidePanelCfg{
		ID:      "sb",
		Open:    false,
		Width:   200,
		Content: []View{Text(TextCfg{Text: "nav"})},
	})
	layout3 := generateViewLayout(v3, w)
	if layout3.Shape.Width != 100 {
		t.Errorf("second call width = %f, want 100", layout3.Shape.Width)
	}
	rt2, _ := sm.Get("sb")
	if rt2.prevOpen != false {
		t.Errorf("PrevOpen after second call = %v, want false", rt2.prevOpen)
	}
}

// TestSidePanelStateKeyIsScoped pins the fix for the defect
// DebugUnresolvedKeys reports: the sidebar's animation state must be
// keyed by the effective ID, so two sidebars written with the same leaf
// under different panels animate independently.
//
// The factory body cannot resolve the key. It runs while the
// application builds its View tree, before generateViewLayout descends
// it, so the scope is still empty there. sidebarView.GenerateLayout
// resolves it in the phase that knows the scope.
func TestSidePanelStateKeyIsScoped(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(w *Window) View {
		return Column(ContainerCfg{
			ID:     "detail",
			Sizing: FillFill,
			Content: []View{
				SidePanel(SidePanelCfg{
					ID:      "nav",
					Open:    true,
					Width:   100,
					Content: []View{Text(TextCfg{Text: "x"})},
				}),
			},
		})
	})

	sm := StateMap[string, sidebarRuntimeState](w, nsSidebar, capFew)
	if _, ok := sm.Get("detail:nav"); !ok {
		t.Fatalf("want state under the effective ID, keys are %q", sm.Keys())
	}
	if _, ok := sm.Get("nav"); ok {
		t.Error("state must not also live under the bare leaf")
	}
}

// A sidebar always clips its content (issue #641): it animates its
// width from 0, so unclipped content sticks out for the whole slide,
// not only at rest. The inner container clips regardless of config.
func TestSidePanelAlwaysClips(t *testing.T) {
	w := &Window{}
	v := SidePanel(SidePanelCfg{
		ID:    "sb",
		Open:  true,
		Width: 200,
		Content: []View{
			Text(TextCfg{Text: "nav"}),
		},
	})
	layout := generateViewLayout(v, w)
	if !layout.Shape.Clip {
		t.Error("open sidebar should clip its content")
	}
}

// Content wider than the sidebar must not escape it (issue #641):
// the clip exempts the sidebar from the containment invariant, so
// the audit that found the defect stays silent on the widget.
func TestSidePanelWideContentStaysInside(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	defer w.Close()
	w.TestRender(func(w *Window) View {
		return SidePanel(SidePanelCfg{
			ID:    "sb",
			Open:  true,
			Width: 100,
			Content: []View{
				Column(ContainerCfg{
					Sizing: FixedFixed,
					Width:  150,
					Height: 20,
				}),
			},
		})
	})

	if found := w.TestFindings(DebugLayoutInvariants); len(found) != 0 {
		t.Fatalf("wide sidebar content must not escape, got %q", found)
	}
}

// The audit that found this defect must now be silent on the widget.
func TestSidePanelNoUnresolvedKeyFinding(t *testing.T) {
	buf := captureDebugMask(t, DebugAll|DebugUnresolvedKeys)
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(w *Window) View {
		return Column(ContainerCfg{
			ID:     "detail",
			Sizing: FillFill,
			Content: []View{
				SidePanel(SidePanelCfg{
					ID:      "nav",
					Open:    true,
					Width:   100,
					Content: []View{Text(TextCfg{Text: "x"})},
				}),
			},
		})
	})

	if got := buf.String(); strings.Contains(got, nsSidebar) {
		t.Fatalf("want no sidebar finding, got %q", got)
	}
}

// Toggling a sidebar during its slide keeps the spring's motion (#1015):
// the width does not jump, and the velocity at the toggle is the velocity
// of the slide, so the reversal is smooth instead of a stop and restart.
func TestSidePanelToggleMidSlideKeepsVelocity(t *testing.T) {
	w := &Window{}
	sidebar := func(open bool) {
		v := SidePanel(SidePanelCfg{
			ID:    "sb",
			Open:  open,
			Width: 200,
			// An easing with no duration selects spring mode; the
			// zero Cfg defaults to a 300ms tween.
			TweenEasing: EaseInOutCubic,
			Content:     []View{Text(TextCfg{Text: "nav"})},
		})
		_ = generateViewLayout(v, w)
	}
	animID := ScopeID("sidebar", "sb")
	spring := func() *SpringAnimation {
		sp, ok := w.animations[animID].(*SpringAnimation)
		if !ok {
			t.Fatalf("no spring under %q", animID)
		}
		return sp
	}
	// tick runs the spring's queued OnValue against w, so the sidebar's
	// state sees the frames the animation loop would deliver.
	tick := func(sp *SpringAnimation, n int) {
		for range n {
			deferred := make([]queuedCommand, 0, 4)
			ac := newAnimationCommands(&deferred)
			updateSpring(sp, 0.016, &ac)
			for i := range deferred {
				if deferred[i].kind == queuedCommandValueFn {
					deferred[i].valueFn(deferred[i].value, w)
				}
			}
		}
	}

	sidebar(false)
	sidebar(true) // start opening
	opening := spring()
	tick(opening, 5)
	vel := opening.state.velocity
	if vel <= 0 {
		t.Fatalf("setup: opening velocity = %f, want > 0", vel)
	}
	sm := StateMap[string, sidebarRuntimeState](w, nsSidebar, capFew)
	rt, _ := sm.Get("sb")
	frac := rt.animFrac

	sidebar(false) // toggle mid-slide
	closing := spring()
	if closing.state.position != frac {
		t.Errorf("position = %f, want %f (no jump)", closing.state.position, frac)
	}
	if closing.state.velocity != vel {
		t.Errorf("velocity = %f, want %f (kept)", closing.state.velocity, vel)
	}
	// The opening momentum brakes the first closing step. A spring that
	// restarts from rest at the same point (the bug) jumps further toward
	// closed in one frame: that jerk is what the carried velocity removes.
	fromRest := &SpringAnimation{AnimID: "ref", Config: SpringStiff,
		OnValue: func(float32, *Window) {}}
	fromRest.SpringTo(frac, 0)
	tick(fromRest, 1)
	tick(closing, 1)
	rt, _ = sm.Get("sb")
	gotStep := frac - rt.animFrac
	restStep := frac - fromRest.state.position
	if gotStep >= restStep {
		t.Errorf("first closing step = %f, want < %f (from-rest step)",
			gotStep, restStep)
	}
}

// The default sidebar slides with a tween. Toggling it during the tween
// hands the motion to a spring that starts at the tween's value and
// velocity (#1015), so the width does not jump and the slide does not stop
// dead. A toggle from rest still uses the tween.
func TestSidePanelDefaultToggleMidTweenKeepsVelocity(t *testing.T) {
	w := &Window{}
	sidebar := func(open bool) {
		v := SidePanel(SidePanelCfg{
			ID:      "sb",
			Open:    open,
			Width:   200,
			Content: []View{Text(TextCfg{Text: "nav"})},
		})
		_ = generateViewLayout(v, w)
	}
	animID := ScopeID("sidebar", "sb")

	sidebar(false)
	sidebar(true) // start opening from rest: a tween
	tw, ok := w.animations[animID].(*TweenAnimation)
	if !ok {
		t.Fatalf("toggle from rest: got %T, want *TweenAnimation",
			w.animations[animID])
	}
	// Halfway through EaseInOutCubic: the fastest point of the slide. A
	// long duration makes the wall time between this sample and the
	// hand-off too small to move the value, so the check below is exact
	// to float precision even on a loaded runner.
	tw.Duration = time.Hour
	tw.start = time.Now().Add(-tw.Duration / 2)
	deferred := make([]queuedCommand, 0, 4)
	ac := newAnimationCommands(&deferred)
	updateTween(tw, &ac)
	for i := range deferred {
		if deferred[i].kind == queuedCommandValueFn {
			deferred[i].valueFn(deferred[i].value, w)
		}
	}
	sm := StateMap[string, sidebarRuntimeState](w, nsSidebar, capFew)
	rt, _ := sm.Get("sb")
	frac := rt.animFrac

	sidebar(false) // toggle mid-tween
	sp, ok := w.animations[animID].(*SpringAnimation)
	if !ok {
		t.Fatalf("toggle mid-tween: got %T, want *SpringAnimation",
			w.animations[animID])
	}
	if f32Abs(sp.state.position-frac) > 1e-4 {
		t.Errorf("position = %f, want ~%f (no jump)", sp.state.position, frac)
	}
	// Still moving open: the spring inherits the tween's direction.
	if sp.state.velocity <= 0 {
		t.Errorf("velocity = %f, want > 0 (kept)", sp.state.velocity)
	}
	if sp.state.target != 0 {
		t.Errorf("target = %f, want 0", sp.state.target)
	}
}

// A tween that has run its course but is still registered (the loop
// retires it on its next tick) has no motion to hand over. A toggle then
// gets the configured tween, not a spring at rest.
func TestSidePanelToggleAfterTweenEndsUsesTween(t *testing.T) {
	w := &Window{}
	sidebar := func(open bool) {
		v := SidePanel(SidePanelCfg{
			ID:      "sb",
			Open:    open,
			Width:   200,
			Content: []View{Text(TextCfg{Text: "nav"})},
		})
		_ = generateViewLayout(v, w)
	}
	animID := ScopeID("sidebar", "sb")

	sidebar(false)
	sidebar(true)
	tw, ok := w.animations[animID].(*TweenAnimation)
	if !ok {
		t.Fatalf("setup: got %T, want *TweenAnimation", w.animations[animID])
	}
	tw.start = time.Now().Add(-2 * tw.Duration) // elapsed, not yet retired

	sidebar(false)
	if _, ok = w.animations[animID].(*TweenAnimation); !ok {
		t.Errorf("toggle after tween end: got %T, want *TweenAnimation",
			w.animations[animID])
	}
}

// halfOpenSidePanel renders, under a locale with the given text
// direction, a 400px-wide Row that holds one SidePanel on the given side, caught half-way through
// its slide: Width 200 at animFrac 0.5 is 100px wide. The panel holds
// one 200px-wide child, so the content is twice as wide as the panel.
// It returns the panel and the child.
func halfOpenSidePanel(t *testing.T, side PanelSide, dir TextDirection) (panel, child *Layout) {
	t.Helper()
	l := halfOpenSidePanelWith(t, side, dir, []View{
		Column(ContainerCfg{ID: "c", Sizing: FixedFixed, Width: 200,
			Height: 20, Padding: PaddingNone, SizeBorder: NoBorder}),
	})
	var ok bool
	if panel, ok = l.FindByID("sb"); !ok {
		t.Fatal("panel not found")
	}
	if child, ok = l.FindByID(ScopeID("sb", "c")); !ok {
		t.Fatal("child not found")
	}
	return panel, child
}

// halfOpenSidePanelWith is halfOpenSidePanel with the panel's content
// given. It returns the window's layout.
func halfOpenSidePanelWith(t *testing.T, side PanelSide, dir TextDirection, panelContent []View) *Layout {
	t.Helper()
	return halfOpenSidePanelDirs(t, side, dir, TextDirAuto, panelContent)
}

// halfOpenSidePanelDirs is halfOpenSidePanelWith with the direction
// given two ways: localeDir is the global locale's, rowDir the outer
// Row's own TextDir (Auto leaves it unset). The panel and its content
// inherit rowDir when it is set (#1515).
func halfOpenSidePanelDirs(t *testing.T, side PanelSide, localeDir, rowDir TextDirection, panelContent []View) *Layout {
	t.Helper()
	saved := CurrentLocale()
	t.Cleanup(func() { SetLocale(saved) })
	loc := saved
	loc.TextDir = localeDir
	SetLocale(loc)
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 200})
	w.TestRender(func(*Window) View {
		panel := SidePanel(SidePanelCfg{ID: "sb", Open: true, Width: 200,
			Side: side, Padding: PaddingNone, Content: panelContent})
		// A Fill body beside the panel, so the panel sits at its side of
		// the Row as it does in an app: first for Start, last for End.
		body := Column(ContainerCfg{Sizing: FillFill, Padding: PaddingNone,
			SizeBorder: NoBorder})
		content := []View{panel, body}
		if side == PanelSideEnd {
			content = []View{body, panel}
		}
		return Row(ContainerCfg{Sizing: FillFill, Padding: PaddingNone,
			SizeBorder: NoBorder, Spacing: SpacingPx(0), TextDir: rowDir,
			Content: content})
	})
	// The first frame opened the panel fully. Move its slide state to
	// half-way, as a running animation would, and render again. Open is
	// unchanged, so no animation starts and the next frame reads 0.5.
	sm := StateMap[string, sidebarRuntimeState](w, nsSidebar, capFew)
	rt := sm.GetOr("sb", sidebarRuntimeState{})
	rt.animFrac = 0.5
	sm.Set("sb", rt)
	l := w.TestRender(nil)
	panel, ok := l.FindByID("sb")
	if !ok {
		t.Fatal("panel not found")
	}
	if !f32AreClose(panel.Shape.Width, 100) {
		t.Fatalf("panel width = %v, want 100 half-way through the slide", panel.Shape.Width)
	}
	return l
}

// A Start panel keeps its content at its start edge while it slides
// (the behavior before #1513): in LTR the content is cut on the right.
func TestSidePanelStartPinsContentToStartEdge(t *testing.T) {
	panel, child := halfOpenSidePanel(t, PanelSideStart, TextDirLTR)
	inner := panel.Shape.X + panel.Shape.SizeBorder
	if !f32AreClose(child.Shape.X, inner) {
		t.Fatalf("child X = %v, want the panel's left edge %v", child.Shape.X, inner)
	}
}

// An End panel sits at the end of its Row, so its start edge is the
// inner one. While it slides, its content stays pinned to its end edge
// (the window edge) and is cut on the inner side, so the panel slides in
// from the edge instead of wiping (#1513).
func TestSidePanelEndPinsContentToEndEdge(t *testing.T) {
	panel, child := halfOpenSidePanel(t, PanelSideEnd, TextDirLTR)
	inner := panel.Shape.X + panel.Shape.Width - panel.Shape.SizeBorder
	if got := child.Shape.X + child.Shape.Width; !f32AreClose(got, inner) {
		t.Fatalf("child right edge = %v, want the panel's right edge %v", got, inner)
	}
}

// Under RTL a Start panel sits at the right, and its content already
// pinned to the right edge before #1513 (the RTL branch of
// childCrossAxisHAlign).
func TestSidePanelStartRTLPinsContentToRightEdge(t *testing.T) {
	panel, child := halfOpenSidePanel(t, PanelSideStart, TextDirRTL)
	inner := panel.Shape.X + panel.Shape.Width - panel.Shape.SizeBorder
	if got := child.Shape.X + child.Shape.Width; !f32AreClose(got, inner) {
		t.Fatalf("child right edge = %v, want the panel's right edge %v", got, inner)
	}
}

// Under RTL the Row mirrors, so the End side is the left one. An End
// panel then pins its content to its left edge.
func TestSidePanelEndRTLPinsContentToLeftEdge(t *testing.T) {
	panel, child := halfOpenSidePanel(t, PanelSideEnd, TextDirRTL)
	inner := panel.Shape.X + panel.Shape.SizeBorder
	if !f32AreClose(child.Shape.X, inner) {
		t.Fatalf("child X = %v, want the panel's left edge %v", child.Shape.X, inner)
	}
}

// An End panel moves only content wider than itself. Content that fits
// is aligned to the end edge by HAlignEnd as any Column would align it,
// a Fill child takes the panel's width, and no content or a nil child
// leaves nothing to place (#1513).
func TestSidePanelEndChildKinds(t *testing.T) {
	fixed := func(w float32) View {
		return Column(ContainerCfg{ID: "c", Sizing: FixedFixed, Width: w,
			Height: 20, Padding: PaddingNone, SizeBorder: NoBorder})
	}
	for _, tc := range []struct {
		name    string
		content []View
		// wantW is the child's width; -1 means the inner width the panel has
		// when fully open (200 here), not the width it has mid-slide: the
		// content is laid out at rest and only revealed.
		// 0 means no child is expected.
		wantW float32
		// fillH means the child is Fill on the height axis, so it must
		// take the panel's inner height.
		fillH bool
	}{
		{"no children", nil, 0, false},
		{"nil child", []View{nil}, 0, false},
		{"nil then fixed", []View{nil, fixed(200)}, 200, false},
		{"fixed narrower", []View{fixed(40)}, 40, false},
		{"fixed wider", []View{fixed(200)}, 200, false},
		{"fit wrapping wider", []View{Column(ContainerCfg{ID: "c", Sizing: FitFit,
			Padding: PaddingNone, SizeBorder: NoBorder,
			Content: []View{Column(ContainerCfg{Sizing: FixedFixed, Width: 200,
				Height: 20, Padding: PaddingNone, SizeBorder: NoBorder})}})}, 200, false},
		{"fill", []View{Column(ContainerCfg{ID: "c", Sizing: FillFixed, Height: 20,
			Padding: PaddingNone, SizeBorder: NoBorder})}, -1, false},
		// A Fill child takes the rest width whatever its MinWidth, so it
		// does not shrink, or re-wrap, during the slide.
		{"fill with min width", []View{Column(ContainerCfg{ID: "c", Sizing: FillFill,
			MinWidth: 160, Padding: PaddingNone, SizeBorder: NoBorder})}, -1, true},
		{"fixed wider, fill height", []View{Column(ContainerCfg{ID: "c",
			Sizing: FixedFill, Width: 200, Padding: PaddingNone,
			SizeBorder: NoBorder})}, 200, true},
		{"fit height wider", []View{Column(ContainerCfg{ID: "c", Sizing: FixedFit,
			Width: 200, Padding: PaddingNone, SizeBorder: NoBorder,
			Content: []View{Column(ContainerCfg{Sizing: FixedFixed, Width: 10,
				Height: 30, Padding: PaddingNone, SizeBorder: NoBorder})}})}, 200, false},
		// A SidePanel in a SidePanel: the inner End panel, fully open at
		// 200, is wider than the outer one half-way through its slide.
		{"nested end panel", []View{SidePanel(SidePanelCfg{ID: "c", Open: true,
			Width: 200, Side: PanelSideEnd, Padding: PaddingNone,
			Content: []View{fixed(200)}})}, 200, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := halfOpenSidePanelWith(t, PanelSideEnd, TextDirLTR, tc.content)
			panel, _ := l.FindByID("sb")
			inner := panel.Shape.X + panel.Shape.Width - panel.Shape.SizeBorder
			if tc.wantW == 0 {
				if _, ok := l.FindByID(ScopeID("sb", "c")); ok {
					t.Fatal("want no child")
				}
				return
			}
			child, ok := l.FindByID(ScopeID("sb", "c"))
			if !ok {
				t.Fatal("child not found")
			}
			wantW := tc.wantW
			if wantW < 0 {
				// A Fill child takes the open panel's inner width.
				wantW = 200 - panel.Shape.paddingWidth()
			}
			if !f32AreClose(child.Shape.Width, wantW) {
				t.Fatalf("child width = %v, want %v", child.Shape.Width, wantW)
			}
			if got := child.Shape.X + child.Shape.Width; !f32AreClose(got, inner) {
				t.Fatalf("child right edge = %v, want the panel's right edge %v", got, inner)
			}
			if tc.fillH {
				wantH := panel.Shape.Height - panel.Shape.paddingHeight()
				if !f32AreClose(child.Shape.Height, wantH) {
					t.Fatalf("child height = %v, want the panel's inner height %v",
						child.Shape.Height, wantH)
				}
			}
		})
	}
}

// A Column whose HAlign is center and which sets overflowToAlign
// centers an over-wide child: it sticks out by the same amount on both
// sides. No widget sets this today; the rule covers it so the flag
// means the same thing for every alignment.
func TestOverflowToAlignCentersWideChild(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 200})
	l := w.TestRender(func(*Window) View {
		return Row(ContainerCfg{Sizing: FillFill, Padding: PaddingNone,
			SizeBorder: NoBorder, Content: []View{
				Column(ContainerCfg{ID: "p", Sizing: FixedFill, Width: 100,
					HAlign: HAlignCenter, Padding: PaddingNone, SizeBorder: NoBorder,
					Clip: true, overflowToAlign: true, Content: []View{
						Column(ContainerCfg{ID: "c", Sizing: FixedFixed, Width: 200,
							Height: 20, Padding: PaddingNone, SizeBorder: NoBorder}),
					}}),
			}})
	})
	p, _ := l.FindByID("p")
	c, ok := l.FindByID(ScopeID("p", "c"))
	if !ok {
		t.Fatal("child not found")
	}
	if want := p.Shape.X - 50; !f32AreClose(c.Shape.X, want) {
		t.Fatalf("child X = %v, want %v", c.Shape.X, want)
	}
}

// Content that fills the panel's width keeps the width it has at rest while
// the panel slides, so wrapped text does not re-wrap on every frame. Half-way
// through the slide the panel is 100px wide and the content is still 198px
// (the open width less the two border pixels).
func TestSidePanelFillContentKeepsRestWidthWhileSliding(t *testing.T) {
	for _, side := range []PanelSide{PanelSideStart, PanelSideEnd} {
		l := halfOpenSidePanelWith(t, side, TextDirLTR, []View{
			Column(ContainerCfg{ID: "c", Sizing: FillFixed, Height: 20,
				Padding: PaddingNone, SizeBorder: NoBorder}),
		})
		child, ok := l.FindByID(ScopeID("sb", "c"))
		if !ok {
			t.Fatalf("side %v: child not found", side)
		}
		if !f32AreClose(child.Shape.Width, 198) {
			t.Errorf("side %v: content width = %v mid-slide, want its 198px rest width",
				side, child.Shape.Width)
		}
	}
}

// An open panel with no content keeps its padding, so a Fit height counts it:
// 10 padding on each side plus the border.
func TestSidePanelOpenWithoutContentKeepsPadding(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 200})
	w.TestRender(func(*Window) View {
		return Row(ContainerCfg{Sizing: FillFill, Padding: PaddingNone,
			SizeBorder: NoBorder, Content: []View{
				SidePanel(SidePanelCfg{ID: "sb", Open: true, Width: 200,
					Sizing: FixedFit, Padding: PadAll(10)}),
			}})
	})
	l, ok := w.layout.FindByID("sb")
	if !ok {
		t.Fatal("panel not found")
	}
	border := defaultContainerStyle.SizeBorder
	if want := 20 + 2*border; !f32AreClose(l.Shape.Height, want) {
		t.Errorf("height = %v, want %v (padding kept)", l.Shape.Height, want)
	}
}
