package gui

import "time"

// SidebarRuntimeState tracks animation state for a sidebar.
type sidebarRuntimeState struct {
	animFrac    float32
	prevOpen    bool
	Initialized bool
}

// PanelSide names the side of its parent a SidePanel sits on. The side
// is logical: Start and End follow the text direction, as HAlignStart and
// HAlignEnd do. The panel does not move itself there. Its parent places
// it: put a PanelSideEnd panel last in its Row.
type PanelSide uint8

// PanelSide constants.
const (
	// PanelSideStart is a panel at the start of its Row (the left in
	// LTR). The zero value.
	PanelSideStart PanelSide = iota
	// PanelSideEnd is a panel at the end of its Row (the right in LTR).
	// While the panel slides, its content stays pinned to its end edge,
	// so the panel slides in from that edge (#1513).
	PanelSideEnd
)

// SidePanelCfg configures a SidePanel view.
type SidePanelCfg struct {
	// Shadow draws a drop shadow. Nil draws none.
	Shadow *BoxShadow
	// TweenEasing is the easing for tween animation. Ignored when
	// TweenDuration is zero (spring mode). A nil TweenEasing with a zero
	// TweenDuration is not spring mode: both take the defaults, a 300 ms
	// tween with EaseInOutCubic. To get the spring, set TweenEasing to
	// any easing and leave TweenDuration at zero.
	// exportaudit:keep — caller-facing config (issue #372)
	TweenEasing EasingFn
	ID          string

	// Accessibility
	A11YCfg
	// Content is the panel body. It is clipped to the panel's width and
	// is dropped while the panel is fully closed. It sits in a box at the open
	// width, so a child with Float set anchors to that box, not to the panel
	// while it slides: it is placed for the open panel.
	Content []View
	// TweenDuration > 0 uses tween animation; 0 uses spring, but only if
	// TweenEasing is set (see there). Unset with no TweenEasing is 300
	// ms. A toggle
	// while the sidebar is still sliding uses the spring in both modes,
	// so the slide turns without stopping (#1015).
	// exportaudit:keep — caller-facing config (issue #372)
	TweenDuration time.Duration
	// Padding insets the content. It is dropped while the panel is fully
	// closed. Unset takes the container theme padding.
	Padding Padding
	// Spring tunes the spring animation (used when TweenDuration
	// is zero, and for a toggle during a slide). Zero takes the stiff
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	Spring SpringCfg
	// Width is the open width. 0 is 250. The panel animates between 0 and
	// Width.
	Width  float32
	Radius float32 // ergonomics-audit:opt-plain — sidebar radius 0 (sharp) is a real choice; no theme default distinct from it
	// Color is the fill. Unset takes the theme's panel color.
	Color Color
	// Sizing is the size mode. Unset is FixedFill: Width wide, the
	// parent's height. The width is always Width, which the panel animates:
	// a Fit or Fill width is not supported, and the content does not grow the
	// panel. Choose the height with Sizing.Height.
	Sizing Sizing
	// Open is the target state. The app owns it. Change it to slide the
	// panel; the panel starts in this state with no animation.
	Open bool
	// Disabled dims the panel and stops input in its content.
	Disabled bool
	// Invisible takes no space and draws nothing.
	Invisible bool
	// Side is the side of its parent the panel sits on. It sets which
	// edge the content stays pinned to while the panel slides: the outer
	// edge, so the content is cut on the inner side. It does not place
	// the panel; see PanelSide.
	Side PanelSide
}

// sidebarView defers the sidebar's construction to layout-generation
// time.
//
// The deferral is load-bearing, not a style choice. A factory body runs
// while the application builds its View tree, before generateViewLayout
// descends it, so the generation-time ID scope is still empty there and
// (*Window).EffID would answer with the bare leaf. The animation state
// below is keyed by the sidebar's identity, so it must resolve that
// identity in the phase that knows the scope. See issue #518.
type sidebarView struct {
	cfg SidePanelCfg
}

// SidePanel creates an animated panel that slides in and out along its width. It
// takes only its Cfg: the build is deferred to generation time (see sidebarView), so
// it needs no Window.
func SidePanel(cfg SidePanelCfg) View {
	return &sidebarView{cfg: cfg}
}

// SidebarCfg is the old name of SidePanelCfg.
//
// Deprecated: use [SidePanelCfg]. Removed in the next minor release (#1508).
// exportaudit:keep — deprecated alias, kept for one release (#1508)
type SidebarCfg = SidePanelCfg

// Sidebar is the old form of SidePanel. The Window receiver was never used.
//
// Deprecated: use [SidePanel]. Removed in the next minor release (#1508).
// exportaudit:keep — deprecated alias, kept for one release (#1508)
func (w *Window) Sidebar(cfg SidePanelCfg) View { return SidePanel(cfg) }

func (sv *sidebarView) GenerateLayout(w *Window) Layout {
	// A copy, because the defaults and the resolved ID below are
	// per-generation values and the view outlives none of them.
	cfg := sv.cfg
	if cfg.Width == 0 {
		cfg.Width = 250
	}
	cfg.Sizing = cfg.Sizing.Or(FixedFill)
	if !cfg.Color.IsSet() {
		cfg.Color = guiTheme.ColorPanel
	}
	if !cfg.Padding.IsSet() {
		cfg.Padding = guiTheme.containerStyle.Padding
	}
	if cfg.Spring == (SpringCfg{}) {
		cfg.Spring = SpringStiff
	}
	if cfg.TweenDuration == 0 && cfg.TweenEasing == nil {
		cfg.TweenDuration = 300 * time.Millisecond
		cfg.TweenEasing = EaseInOutCubic
	}

	if cfg.Invisible {
		return generateViewLayout(invisibleContainerView(), w)
	}

	// One resolved identity for every key below; see (*Window).EffID.
	// This runs during generation, so the scope is live.
	cfg.ID = w.EffID(cfg.ID)

	animW := sidebarAnimatedWidth(w, cfg)

	// A Fixed-width box with Width 0 degrades to content sizing in
	// layoutWidths (issue #94), so a fully closed sidebar that kept
	// its children would snap back to content width the moment the
	// close animation lands on exactly 0. Drop the content instead:
	// childless Fixed-0 boxes still resolve to width 0.
	content := cfg.Content
	if animW <= 0 {
		content = nil
	}

	// An end-side panel aligns its content to its end edge, and keeps
	// it there when the content is wider than the sliding width, so the
	// cut falls on the inner (start) edge. A start-side panel keeps the
	// default: content pinned at its start edge, the outer one there.
	hAlign := HAlignStart
	if cfg.Side == PanelSideEnd {
		hAlign = HAlignEnd
	}

	// The content is laid out once, at the width the panel has when open, and
	// the animated outer box only reveals it. Without this the content lives
	// in a box that grows from 0, so Fill-width children and wrapped text are
	// re-laid out on every frame of the slide. The inner box is the open
	// panel's whole inside, padding included, so at rest it is exactly where
	// the content used to sit. Until the slide ends it is wider than the outer
	// box: the outer clip hides the excess and overflowToAlign pins it to the
	// edge the content belongs to. The padding sits on the inner box, not the
	// outer one, so it too keeps its rest size while the panel is narrow.
	border := defaultContainerStyle.SizeBorder
	// An open panel gets the box even with no content, so its padding still
	// counts toward a Fit height. A closed one stays childless (see above).
	if animW > 0 {
		inner := FixedFill
		if cfg.Sizing.Height == SizingFit {
			inner = FixedFit
		}
		content = []View{Column(ContainerCfg{
			Sizing:     inner,
			Width:      f32Max(0, cfg.Width-2*border),
			HAlign:     hAlign,
			Padding:    cfg.Padding,
			SizeBorder: NoBorder,
			// A child wider than the content area is hidden here, as the
			// outer box hid it before.
			Clip:            true,
			Content:         content,
			overflowToAlign: cfg.Side == PanelSideEnd,
		})}
	}

	return generateViewLayout(Column(ContainerCfg{
		ID:      cfg.ID,
		HAlign:  hAlign,
		Sizing:  cfg.Sizing,
		Width:   animW,
		Padding: PaddingNone,
		// Pinned to the value the inner box's width subtracts.
		SizeBorder: BorderPx(border),
		Color:      cfg.Color,
		Shadow:     cfg.Shadow,
		Radius:     RadiusPx(cfg.Radius),
		// A sidebar animates its width from 0, so its content must
		// always clip: unclipped content sticks out for the whole
		// slide, not only at rest (issue #641).
		Clip:     true,
		Disabled: cfg.Disabled,
		A11YRole: AccessRoleGroup,
		A11YCfg: A11YCfg{
			A11YLabel:       a11yLabel(cfg.A11YLabel, cfg.ID),
			A11YDescription: cfg.A11YDescription,
		},
		Content:         content,
		overflowToAlign: cfg.Side == PanelSideEnd,
	}), w)
}

func sidebarAnimatedWidth(w *Window, cfg SidePanelCfg) float32 {
	sm := StateMap[string, sidebarRuntimeState](
		w, nsSidebar, capFew)

	rt, ok := sm.Get(cfg.ID)
	if !ok {
		rt = sidebarRuntimeState{}
	}

	target := float32(0)
	if cfg.Open {
		target = 1
	}

	if !rt.Initialized {
		rt.animFrac = target
		rt.prevOpen = cfg.Open
		rt.Initialized = true
		sm.Set(cfg.ID, rt)
		return cfg.Width * target
	}

	if cfg.Open != rt.prevOpen {
		rt.prevOpen = cfg.Open
		sm.Set(cfg.ID, rt)
		sidebarStartAnimation(cfg.ID, rt.animFrac, target,
			cfg.Spring, cfg.TweenDuration, cfg.TweenEasing, w)
	}

	return cfg.Width * f32Max(0, rt.animFrac)
}

func sidebarStartAnimation(
	sidebarID string, from, to float32,
	spring SpringCfg,
	tweenDur time.Duration, tweenEasing EasingFn,
	w *Window,
) {
	animID := ScopeID("sidebar", sidebarID)
	onValue := func(v float32, w *Window) {
		sm := StateMap[string, sidebarRuntimeState](
			w, nsSidebar, capFew)
		// Default zero: valid initial state for a new sidebar.
		rt := sm.GetOr(sidebarID, sidebarRuntimeState{})
		rt.animFrac = v
		sm.Set(sidebarID, rt)
	}
	sp := &SpringAnimation{
		AnimID:  animID,
		Config:  spring,
		OnValue: onValue,
	}
	sp.SpringTo(from, to)
	if tweenDur <= 0 {
		w.AnimationAdd(sp)
		return
	}
	// A tween always starts from rest, so a toggle during the slide would
	// stop dead and restart. While the running animation still moves, hand
	// the motion to the spring instead (#1015). A toggle from rest keeps
	// the configured tween. The spring is built either way: one small
	// allocation per toggle, a user action, not a per-frame cost.
	w.animationAddMoving(sp, &TweenAnimation{
		AnimID:   animID,
		From:     from,
		To:       to,
		Duration: tweenDur,
		Easing:   tweenEasing,
		OnValue:  onValue,
	})
}
