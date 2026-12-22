package gui

// splitterButtonSuffix maps SplitterCollapsed → button ID suffix.
var splitterButtonSuffix = [3]string{
	":button:0",
	":button:1",
	":button:2",
}

// splitterHandleView builds the drag handle. id is the splitter's
// effective ID, so the handle and its buttons are named under the same
// path the framework stamps on the splitter's own shape.
func splitterHandleView(cfg *SplitterCfg, core *splitterCore, id string) View {
	content := make([]View, 0, 3)
	if cfg.ShowCollapseButtons &&
		(cfg.First.Collapsible || cfg.Second.Collapsible) {
		if cfg.First.Collapsible {
			content = append(content,
				splitterButton(cfg, core, SplitterCollapseFirst, id))
		}
		content = append(content, splitterGrip(cfg))
		if cfg.Second.Collapsible {
			content = append(content,
				splitterButton(cfg, core, SplitterCollapseSecond, id))
		}
	} else {
		content = append(content, splitterGrip(cfg))
	}

	orientation := cfg.Orientation

	s := &defaultSplitterStyle
	handleSize := cfg.HandleSize.Get(s.HandleSize)
	var handleWidth, handleHeight float32
	// The handle moves across the split: left and right between side by
	// side panes. A touch pan along that axis drags it, also in a page
	// that scrolls on that axis (#1226).
	dragAxis := ScrollbarVertical
	if orientation == SplitterHorizontal {
		handleWidth = handleSize
		dragAxis = ScrollbarHorizontal
	} else {
		handleHeight = handleSize
	}

	handleCfg := ContainerCfg{
		ID:          ScopeID(id, "handle"),
		Sizing:      FixedFixed,
		Width:       handleWidth,
		Height:      handleHeight,
		Padding:     NoPadding,
		Spacing:     SpacingPx(1), // ergonomics-audit:spacing — 1px grip hairline, not a gap
		Color:       cfg.ColorsHandle.Base,
		ColorBorder: cfg.ColorsHandle.Border,
		SizeBorder:  cfg.SizeBorder,
		Radius:      cfg.Radius,
		HAlign:      HAlignCenter,
		VAlign:      VAlignMiddle,
		OnClick: func(ctx EventCtx) {
			splitterOnHandleClick(core, ctx.Layout, ctx.Event, ctx.Window)
		},
		OnHover: func(ctx EventCtx) {
			splitterOnHandleHover(core, ctx.Layout, ctx.Event, ctx.Window)
		},
		Content: content,

		touchDragAxis: dragAxis,
	}

	if orientation == SplitterHorizontal {
		return Column(handleCfg)
	}
	return Row(handleCfg)
}

func splitterGrip(cfg *SplitterCfg) View {
	s := &defaultSplitterStyle
	handleSize := cfg.HandleSize.Get(s.HandleSize)
	isHoriz := cfg.Orientation == SplitterHorizontal
	var w, h float32
	if isHoriz {
		w = f32Max(2, handleSize*0.35)
		h = f32Max(14, handleSize*2.0)
	} else {
		w = f32Max(14, handleSize*2.0)
		h = f32Max(2, handleSize*0.35)
	}
	return Rectangle(RectangleCfg{
		Width:  w,
		Height: h,
		Color:  cfg.ColorGrip,
		Radius: cfg.RadiusBorder.Or(s.radiusBorder),
		Sizing: FixedFixed,
	})
}

func splitterButton(cfg *SplitterCfg, core *splitterCore,
	target SplitterCollapsed, id string) View {
	s := &defaultSplitterStyle
	size := f32Max(4, cfg.HandleSize.Get(s.HandleSize)-2)
	ts := TextStyle{
		Color: cfg.ColorButtonIcon,
		Size:  size,
	}
	icon := splitterButtonIcon(core, target)
	// State-dependent, resolved here: clicking a pane that is already
	// collapsed expands it. A resolved cue fed into a nested ButtonCfg
	// must also pass SoundDisabled, or the theme's Click would win
	// where the cue came out silent (issue #467's convention).
	btnSound := core.soundCollapse
	// The name says what a press does, and the description says to which
	// pane: two buttons can carry the same name.
	loc := CurrentLocale()
	a11y := A11YCfg{A11YLabel: loc.StrCollapse, A11YDescription: loc.StrFirstPane}
	if target == SplitterCollapseSecond {
		a11y.A11YDescription = loc.StrSecondPane
	}
	if splitterEffectiveCollapsed(core, core.collapsed) == target {
		btnSound = core.soundExpand
		a11y.A11YLabel = loc.StrExpand
	}
	return Button(ButtonCfg{
		ID:      id + splitterButtonSuffix[target],
		A11YCfg: a11y,
		Width:   size,
		Height:  size,
		Sizing:  FixedFixed,
		Padding: NoPadding,
		// A triangle sits well above the baseline and its side bearings
		// are lopsided, so advance-box centring puts it high and off to
		// one side of this small square button. Note Button's own amend
		// hook skips a disabled button, so a disabled one keeps the
		// uncorrected position — cosmetic, and disabled splitter buttons
		// are not a state the widget produces today.
		AmendLayout: centerGlyphOnInk(icon, ts),
		Color:       cfg.ColorsButton.Base,
		// Fully resolved in applySplitterDefaults; Button fills the
		// border slots from its own theme, as before (issue #720).
		Colors:        cfg.ColorsButton,
		Radius:        cfg.RadiusBorder,
		Sound:         btnSound,
		SoundDisabled: btnSound == SoundNone,
		OnClick: func(ctx EventCtx) {
			splitterOnButtonClick(core, target, ctx.Event, ctx.Window)
		},
		Content: []View{
			Text(TextCfg{
				Text:      icon,
				TextStyle: ts,
			}),
		},
	})
}

func splitterButtonIcon(core *splitterCore, target SplitterCollapsed) string {
	current := splitterEffectiveCollapsed(core, core.collapsed)
	if core.orientation == SplitterHorizontal {
		if target == SplitterCollapseFirst {
			if current == SplitterCollapseFirst {
				return "▶"
			}
			return "◀"
		}
		if current == SplitterCollapseSecond {
			return "◀"
		}
		return "▶"
	}
	if target == SplitterCollapseFirst {
		if current == SplitterCollapseFirst {
			return "▼"
		}
		return "▲"
	}
	if current == SplitterCollapseSecond {
		return "▲"
	}
	return "▼"
}

// --- Event handlers ---

func splitterOnKeydown(core *splitterCore, e *Event, w *Window) {
	if core.disabled {
		return
	}
	ly, ok := w.layout.FindByID(core.id)
	if !ok {
		return
	}
	mainSz := splitterMainSize(ly, core.orientation)
	handle := splitterHandleSizeFromLayout(ly, core.orientation,
		core.handleSize)
	available := f32Max(0, mainSz-handle)

	nextRatio := splitterClampRatio(core, available, core.ratio)
	nextCollapsed := splitterEffectiveCollapsed(core, core.collapsed)
	handled := false

	isNone := e.Modifiers == ModNone

	switch e.KeyCode {
	case KeyLeft:
		nextRatio, handled = splitterArrowStep(core,
			SplitterHorizontal, -1, e.Modifiers, available, nextRatio)
	case KeyRight:
		nextRatio, handled = splitterArrowStep(core,
			SplitterHorizontal, +1, e.Modifiers, available, nextRatio)
	case KeyUp:
		nextRatio, handled = splitterArrowStep(core,
			SplitterVertical, -1, e.Modifiers, available, nextRatio)
	case KeyDown:
		nextRatio, handled = splitterArrowStep(core,
			SplitterVertical, +1, e.Modifiers, available, nextRatio)
	case KeyHome:
		if isNone && core.first.collapsible {
			nextCollapsed = SplitterCollapseFirst
			handled = true
			playSoundCue(core.soundCollapse, w)
		}
	case KeyEnd:
		if isNone && core.second.collapsible {
			nextCollapsed = SplitterCollapseSecond
			handled = true
			playSoundCue(core.soundCollapse, w)
		}
	// Space reads from KeyCode, not CharCode: backends populate
	// CharCode only on EventChar, so a keydown-only handler that tested
	// CharCode never saw the spacebar. Matches DatePicker, Tree, Menu
	// and the rest.
	case KeyEnter, KeySpace:
		if isNone {
			nextCollapsed, handled = splitterToggleCollapse(
				core, nextCollapsed)
			if handled {
				// splitterCollapseNone as the *next* state means a
				// pane just expanded; anything else means one just
				// collapsed (issue #468).
				cue := core.soundCollapse
				if nextCollapsed == SplitterCollapseNone {
					cue = core.soundExpand
				}
				playSoundCue(cue, w)
			}
		}
	}
	// Arrow keys clear collapse state.
	if handled {
		switch e.KeyCode {
		case KeyLeft, KeyRight, KeyUp, KeyDown:
			nextCollapsed = SplitterCollapseNone
		}
	}

	if handled {
		splitterEmitChange(core, nextRatio, nextCollapsed, e, w)
	}
}

// splitterOnHandleClick arms the drag: it locks the mouse, records the
// pressed flag the amend paint keys on, and paints the handle active
// immediately (the press frame's amend pass already ran, so this is the
// only write that colors this frame).
func splitterOnHandleClick(core *splitterCore, layout *Layout, e *Event, w *Window) {
	if core.disabled {
		return
	}
	splitterSetCursor(core.orientation, w)
	splitterFocus(core, w)

	// Pressed state is keyed by the splitter's effective ID — stamped
	// on the core by splitterAmendLayout and the same key the amend
	// paint reads off the root shape. The core itself is rebuilt by the
	// view function every frame, so cross-frame drag state lives in
	// window state, mirroring the slider's nsSliderPress.
	StateMap[string, bool](w, nsSplitterDrag, capModerate).Set(core.id, true)
	// The press frame's amend pass already ran, so this is the only
	// write that colors this frame. pick keeps the one precedence
	// rule (issue #720); the border it returns is the seeding the
	// shape already carries.
	layout.Shape.Color, layout.Shape.ColorBorder =
		core.colorsHandle.pick(stateFlags{
			disabled: layout.Shape.Disabled,
			pressed:  true,
		})

	focusID := core.focusID
	w.MouseLock(MouseLockCfg{
		MouseMove: func(ctx EventCtx) {
			splitterOnDragMove(core, ctx.Event, ctx.Window)
		},
		MouseUp: func(ctx EventCtx) {
			// Clear the pressed look first; the unlock that follows
			// lets hover take over painting the handle next frame.
			StateMap[string, bool](ctx.Window, nsSplitterDrag, capModerate).
				Set(core.id, false)
			ctx.Window.MouseUnlock()
			if focusID != "" {
				ctx.Window.SetFocus(focusID)
			}
		},
		Cancel: func(w *Window) {
			// Capture revoked without a release (see MouseCancel,
			// issue #237): the pressed flag must not pin the handle
			// active forever.
			StateMap[string, bool](w, nsSplitterDrag, capModerate).
				Set(core.id, false)
		},
	})
	e.IsHandled = true
}

// splitterOnHandleHover paints the hover color. The active color is not
// this handler's job: pressing the handle starts a drag, and layoutHover
// bails while the mouse is locked, so the pressed state never reaches
// this handler during the drag it matters for (issue #265) — the drag
// paint lives in splitterAmendLayout instead.
func splitterOnHandleHover(core *splitterCore, layout *Layout, e *Event, w *Window) {
	splitterSetCursor(core.orientation, w)
	// Amend sees the press (lock bails hover), so hovered is all
	// this pass can be (issue #265). pick keeps the one
	// precedence rule (issue #720).
	layout.Shape.Color, layout.Shape.ColorBorder =
		core.colorsHandle.pick(stateFlags{
			disabled: layout.Shape.Disabled,
			hovered:  true,
		})
	e.IsHandled = true
}

func splitterOnButtonClick(
	core *splitterCore,
	target SplitterCollapsed,
	e *Event, w *Window,
) {
	if core.disabled {
		return
	}
	validTarget := splitterEffectiveCollapsed(core, target)
	if validTarget == SplitterCollapseNone {
		return
	}
	ratio := splitterCurrentRatio(core, w)
	current := splitterEffectiveCollapsed(core, core.collapsed)
	next := validTarget
	if current == validTarget {
		next = SplitterCollapseNone
	}
	splitterEmitChange(core, ratio, next, e, w)
}
