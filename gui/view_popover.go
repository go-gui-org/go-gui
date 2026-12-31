package gui

// popoverState is the open state of one Popover, keyed by effective ID.
// The flags and the callback are copied from the Cfg on every build, so
// the window-level Escape path can act without the Cfg.
type popoverState struct {
	Open bool
	// popupID is the effective ID of the panel, kept so the event path
	// builds no string. seen is the view pass of the last build, which
	// finds an open popover whose widget left the tree.
	popupID string
	seen    uint64
	// prevFocus is the focus saved when the popover opened. It lives in
	// the state, not in a map of its own, so it is kept exactly as long
	// as the open record is.
	prevFocus       string
	escapeDisabled  bool
	outsideDisabled bool
	onDismiss       func(DismissReason, *Window)
}

// PopoverCfg configures a Popover: a trigger and a panel of arbitrary
// content that floats next to it while open.
type PopoverCfg struct {
	A11YCfg
	OverlayCfg

	// ID names the popover. PopoverShow, PopoverDismiss and PopoverIsOpen
	// take its effective ID (w.ResolveID), so set it when code opens the
	// popover. Empty takes a generated ID.
	ID string `gui:"auto"`

	// Trigger builds the view the panel hangs from. It runs at view
	// build time with toggle, a click handler that opens a closed popover
	// and closes an open one. Call toggle from the OnClick of the control
	// that owns the press, and call ctx.Consume() there as for any other
	// handler. A control that handles its own press, such as a Button,
	// never lets the press reach a wrapper, so the toggle must be wired
	// by the app. Nil builds no trigger: open the popover with
	// PopoverShow.
	Trigger func(toggle func(EventCtx)) View

	// Content is the panel. It takes focus when the panel opens, and the
	// popover closes when focus leaves it.
	Content []View

	// Color is the panel's resting fill. Unset takes the theme's menu
	// fill.
	Color Color
	// Colors sets the panel fill (Base) and border (Border). Color wins
	// over Base.
	Colors ColorSet
	// SizeBorder is the border width of the panel. Unset takes the theme
	// default.
	SizeBorder Border
	// Radius rounds the panel. Unset takes the theme default.
	Radius Radius
	// Padding insets Content inside the panel. Unset takes the theme's
	// menu pane padding.
	Padding Padding
}

// Popover shows Content in a floating panel next to Trigger. The panel
// is built only while open. Opening moves focus into it and saves the
// previous focus. Escape closes it and returns focus to where it was. It
// also closes when focus leaves the panel: a press on another focusable
// control, or Tab. A press that leaves focus unchanged does not close
// it, such as a right press on a widget with no context menu, or a press
// on a FocusDisabled control.
//
// The build is deferred to generation: the open state, the saved focus
// and the panel's own ID are keyed on the effective ID, which exists
// only once the enclosing ID scope is known.
func Popover(w *Window, cfg PopoverCfg) View {
	// No ID: take a generated leaf at generation time; see id_auto.go.
	if cfg.ID == "" {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("popover")
			return Popover(vw, autoCfg)
		})
	}
	return ViewFunc(func(vw *Window) View {
		return popoverBuild(vw, cfg)
	})
}

// PopoverShow opens the popover with the given effective ID and moves
// focus into its panel. The previous focus is saved for Escape. Safe to
// call when already open.
func PopoverShow(id string, w *Window) {
	sm := StateMap[string, popoverState](w, nsPopover, capFew)
	st, _ := sm.Get(id)
	// State left by a widget that is no longer in the tree is not an
	// open popover: show it afresh, and save the focus of now. Called
	// between passes, so the last pass that ran is viewPass itself.
	if popoverStale(st, w.viewPass) {
		st = popoverState{}
	}
	if !st.Open {
		st.prevFocus = w.FocusID()
	}
	st.Open = true
	st.popupID = ScopeID(id, "popup")
	sm.Set(id, st)
	w.SetFocus(st.popupID)
	// The panel is built by the next pass. A call from a command on an
	// idle window would otherwise change state and show nothing.
	w.InvalidateLayout()
}

// PopoverDismiss closes the popover with the given effective ID. Focus
// returns to where it was when the popover opened, but only if it is
// still inside the panel. OnDismiss does not run.
func PopoverDismiss(id string, w *Window) {
	popoverClose(w, id, true)
	w.InvalidateLayout()
}

// PopoverIsOpen reports whether the popover with the given effective ID
// is open.
//
// A popover that left the tree while open reads as open until the next
// pass that builds it, or a show, drops the stale record. A view may
// call this mid-pass, so it cannot tell a one-pass absence from a popover
// not yet built this pass.
func PopoverIsOpen(id string, w *Window) bool {
	st := StateReadOr(w, nsPopover, id, popoverState{})
	return st.Open && !popoverStale(st, w.lastViewPass())
}

// popoverClose drops the open state of id. With restore set, focus goes
// back to the saved widget when it is still inside the panel (or on
// nothing), so a press that moved focus elsewhere is not undone.
func popoverClose(w *Window, id string, restore bool) {
	sm := StateMapRead[string, popoverState](w, nsPopover)
	if sm == nil {
		return
	}
	st, _ := sm.Get(id)
	sm.Delete(id)
	popupID, prev := st.popupID, st.prevFocus
	if !restore {
		return
	}
	focus := w.FocusID()
	if focus == "" || !targetWithin(focus, popupID) {
		return
	}
	// Focus is still in the panel that is going away. Nothing had focus
	// when it opened (prev is empty): clear it, so it does not point at
	// a panel that no longer exists.
	if prev == "" {
		w.ClearFocus()
		return
	}
	w.SetFocus(prev)
}

// popoverEscape closes the open popover that holds focus when Escape
// reached nobody else. Called from handleKeyDownEvent, because a key
// goes only to the focused shape and never to its ancestors, so the
// panel cannot see an Escape pressed in a field inside it.
func popoverEscape(w *Window, e *Event) {
	sm := StateMapRead[string, popoverState](w, nsPopover)
	if sm == nil || sm.Len() == 0 {
		return
	}
	focus := w.FocusID()
	// Nested popovers: the panel of an inner one lies inside the outer
	// panel, so both match. The longest panel ID is the innermost.
	var openID string
	var st popoverState
	sm.Range(func(id string, s popoverState) bool {
		if s.Open && !s.escapeDisabled &&
			targetWithin(focus, s.popupID) &&
			(openID == "" || len(s.popupID) > len(st.popupID)) {
			openID, st = id, s
		}
		return true
	})
	if openID == "" {
		return
	}
	popoverClose(w, openID, true)
	if st.onDismiss != nil {
		st.onDismiss(DismissEscape, w)
	}
	e.IsHandled = true
}

// popoverBuild assembles the trigger and, while open, the panel.
func popoverBuild(w *Window, cfg PopoverCfg) View {
	d := &defaultMenubarStyle
	cfg.Colors = cfg.Colors.resolved(cfg.Color, d.Colors)
	if !cfg.SizeBorder.IsSet() {
		cfg.SizeBorder = BorderPx(d.SizeBorder)
	}
	if !cfg.Radius.IsSet() {
		cfg.Radius = RadiusPx(d.radiusSubmenu)
	}
	if !cfg.Padding.IsSet() {
		cfg.Padding = d.paddingSubmenu
	}

	// One resolved identity for every key below; see (*Window).EffID.
	id := w.EffID(cfg.ID)
	popupID := ScopeID(id, "popup")
	st := StateReadOr(w, nsPopover, id, popoverState{})
	// Open, but not built in the last pass: the widget left the tree (a
	// tab switch, say) and nothing ran its amend. Drop the stale state,
	// so it does not come back open with no focus and a false dismiss.
	// View generation holds no w.mu, so restoring focus is safe. It acts
	// only when focus is still inside the dead panel.
	if popoverStale(st, w.lastViewPass()) {
		popoverClose(w, id, true)
		st = popoverState{}
	}

	content := make([]View, 0, 2)
	if cfg.Trigger != nil {
		content = append(content, cfg.Trigger(popoverToggle(id)))
	}
	if st.Open {
		// Refresh what the window-level Escape path reads.
		st.escapeDisabled = cfg.EscapeDisabled
		st.outsideDisabled = cfg.OutsideDisabled
		st.popupID = popupID
		st.seen = w.viewPass
		st.onDismiss = cfg.OnDismiss
		StateMap[string, popoverState](w, nsPopover, capFew).Set(id, st)
		content = append(content, popoverPanel(cfg, popupID))
	}

	return Column(ContainerCfg{
		ID:         id,
		Sizing:     FitFit,
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Spacing:    NoSpacing,
		AmendLayout: func(ctx EventCtx) {
			popoverAmend(ctx.Window, id, popupID)
		},
		Content: content,
	})
}

// popoverToggle returns the click handler handed to Trigger.
func popoverToggle(id string) func(EventCtx) {
	return func(ctx EventCtx) {
		if PopoverIsOpen(id, ctx.Window) {
			PopoverDismiss(id, ctx.Window)
		} else {
			PopoverShow(id, ctx.Window)
		}
	}
}

// popoverAmend closes an open popover once focus has left its panel.
// It runs under the frame lock, so it only edits state and defers the
// app callback.
func popoverAmend(w *Window, id, popupID string) {
	sm := StateMapRead[string, popoverState](w, nsPopover)
	if sm == nil {
		return
	}
	st, ok := sm.Get(id)
	if !ok || !st.Open || st.outsideDisabled ||
		targetWithin(w.FocusID(), popupID) ||
		inputMenuOwnedWithin(w, popupID) {
		return
	}
	// Focus already went where the user sent it: do not pull it back.
	sm.Delete(id)
	// The panel is in the tree built this frame: ask for another pass
	// so it is gone from the next one even with no OnDismiss to do it.
	w.InvalidateLayout()
	if fn := st.onDismiss; fn != nil {
		w.deferCallback(func(dw *Window) { fn(DismissOutside, dw) })
	}
}

// popoverPanel builds the floating panel.
func popoverPanel(cfg PopoverCfg, popupID string) View {
	anchor, tieOff := cfg.Placement.floatPair()
	return Column(ContainerCfg{
		ID:            popupID,
		A11YCfg:       cfg.A11YCfg,
		A11YRole:      AccessRoleGroup,
		Focusable:     true,
		Float:         true,
		FloatAutoFlip: true,
		FloatAnchor:   anchor,
		FloatTieOff:   tieOff,
		FloatOffsetX:  cfg.OffsetX,
		FloatOffsetY:  cfg.OffsetY,
		FloatZIndex:   cfg.FloatZIndex,
		Sizing:        FitFit,
		Color:         cfg.Colors.Base,
		ColorBorder:   cfg.Colors.Border,
		SizeBorder:    cfg.SizeBorder,
		Radius:        cfg.Radius,
		Padding:       cfg.Padding,
		Shadow:        defaultMenubarStyle.Shadow,
		Content:       cfg.Content,
		// The panel owns the pointer over it; see popupPanelOnHover.
		hoverStatic: true,
		OnHover:     popupPanelOnHover,
	})
}

// popoverStale reports whether st is open state left by a widget that
// was not built in lastPass, the last view pass that ran. A state never
// built (seen is zero) is not stale: it was just shown.
func popoverStale(st popoverState, lastPass uint64) bool {
	return st.Open && st.seen != 0 && st.seen < lastPass
}

// lastViewPass is the last view pass that finished. Generation bumps
// viewPass before it builds, so inside a build that is one back.
func (w *Window) lastViewPass() uint64 {
	if w.viewPass == 0 {
		return 0
	}
	return w.viewPass - 1
}
