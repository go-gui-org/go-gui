package gui

// SwitchCfg configures a pill-shaped toggle switch.
type SwitchCfg struct {
	// TextStyle is retained for compatibility and has no effect;
	// TextStyleLabel styles the trailing label.
	TextStyle TextStyle
	// TextStyleLabel styles the trailing label. Zero takes the
	// theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	TextStyleLabel TextStyle
	// OnClick runs on a left click, and on Space when the switch has
	// focus. The switch does not flip itself: change the state that feeds
	// Selected here. Without OnClick the switch shows no hover and
	// ignores input. A callback that acts on the event should call
	// ctx.Consume().
	OnClick func(EventCtx)
	ID      string `gui:"auto"`
	// Label is the text after the switch. It is also the accessible
	// label when A11YLabel is empty.
	Label string

	A11YCfg
	// Padding insets the thumb inside the track. Unset takes the theme
	// default.
	Padding Padding
	// SizeBorder is the track's border width. Unset takes the theme
	// default.
	SizeBorder Border
	// Width and Height size the track. The thumb is the height less the
	// padding and border. The track is a pill, with a radius of half the
	// height. Unset takes the theme default.
	Width  Opt[float32]
	Height Opt[float32]
	// FocusDisabled opts out of the default-on focus.
	FocusDisabled bool
	// Color is the track's resting fill, on and off. The state shows in
	// the thumb: its place and its color. See Colors.
	Color Color
	// Colors sets the per-state colors. Color above sets only the resting
	// fill and wins over Base. Hover/Click/Focus use Colors.Base, else the theme.
	Colors ColorSet
	// ColorSelect is the thumb color while on. Unset takes the theme
	// default.
	ColorSelect Color
	// ColorUnselect is the thumb color while off. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorUnselect Color
	// Disabled stops all input and dims the switch.
	Disabled bool
	// Invisible drops the switch: it takes no space and draws nothing.
	Invisible bool
	// Selected is the on state: the thumb sits at the end. The app owns
	// it.
	Selected bool

	// Sound overrides the theme's toggle cue for this instance.
	// SoundNone (the zero value) takes the theme's cue for that role,
	// which is itself silent unless the app opted in (issue #446).
	// exportaudit:keep — caller-facing config (issue #467)
	Sound SoundCue

	// SoundDisabled suppresses this switch's sound regardless of the theme
	// and of Sound above.
	// exportaudit:keep — caller-facing config (issue #467)
	SoundDisabled bool
}

// LabeledSwitch is the thin form of Switch for the common case: a
// label next to a pill switch in its initial selected state. Callers
// needing TextStyleLabel, Colors, Width, or the rest of SwitchCfg use
// Switch directly.
// exportaudit:keep — convenience form; no example uses it yet
func LabeledSwitch(id, label string, selected bool, onClick func(EventCtx)) View {
	return Switch(SwitchCfg{
		ID:       id,
		Label:    label,
		Selected: selected,
		OnClick:  onClick,
	})
}

// Switch creates a pill-shaped toggle switch.
func Switch(cfg SwitchCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go.
	if cfg.ID == "" && !cfg.FocusDisabled {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("switch")
			return Switch(autoCfg)
		})
	}
	applySwitchDefaults(&cfg)

	d := &defaultSwitchStyle
	width := cfg.Width.Get(d.sizeWidth)
	height := cfg.Height.Get(d.sizeHeight)
	radius := height / 2
	sizeBorder := cfg.SizeBorder.Or(d.SizeBorder)

	thumbColor := cfg.ColorUnselect
	if cfg.Selected {
		thumbColor = cfg.ColorSelect
	}
	circleSize := height - cfg.Padding.Or(PaddingNone).Height() - (sizeBorder * 2)

	// The pill takes cfg.Colors whole: selection lives in the thumb,
	// not in the pill's fill, so no resting override is needed here
	// (contrast Toggle). ColorSet.pick assigns both channels (#690).
	pillColors := cfg.Colors

	hAlign := HAlignStart
	if cfg.Selected {
		hAlign = HAlignEnd
	}

	content := make([]View, 0, 2)
	// No ID here: the focusable outer row owns cfg.ID, and IDs must be
	// unique per window.
	content = append(content, Row(ContainerCfg{
		Width:       width,
		Height:      height,
		Sizing:      FixedFit,
		Color:       cfg.Colors.Base,
		ColorBorder: cfg.Colors.Border,
		SizeBorder:  BorderPx(sizeBorder),
		Radius:      RadiusPx(radius),
		Disabled:    cfg.Disabled,
		Invisible:   cfg.Invisible,
		Padding:     cfg.Padding,
		HAlign:      hAlign,
		VAlign:      VAlignMiddle,
		Content: []View{
			Circle(ContainerCfg{
				Color:  thumbColor,
				Width:  circleSize,
				Height: circleSize,
				Sizing: FixedFixed,
			}),
		},
	}))
	if len(cfg.Label) > 0 {
		content = append(content,
			trailingLabel(cfg.Label, cfg.TextStyleLabel))
	}

	a11yState := AccessStateNone
	if cfg.Selected {
		a11yState = AccessStateChecked
	}

	// The cue names what the click will do, not the current state: a
	// selected switch is about to turn off. Resolved at generation
	// time, so no runtime branch and no closure (issue #467).
	themeCue := guiTheme.Sounds.ToggleOn
	if cfg.Selected {
		themeCue = guiTheme.Sounds.ToggleOff
	}
	soundCue := resolveSoundCue(themeCue, cfg.Sound, cfg.SoundDisabled)

	return Row(ContainerCfg{
		ID:         cfg.ID,
		Focusable:  !cfg.FocusDisabled,
		Disabled:   cfg.Disabled,
		Invisible:  cfg.Invisible,
		SizeBorder: NoBorder,
		Padding:    NoPadding,
		// Centre the pill and its label on the row's cross axis so the
		// label sits vertically middle-aligned with the switch.
		VAlign:    VAlignMiddle,
		A11YRole:  AccessRoleSwitchToggle,
		A11YState: a11yState,
		A11YCfg: A11YCfg{
			A11YLabel:       a11yProseLabel(cfg.A11YLabel, cfg.Label),
			A11YDescription: cfg.A11YDescription,
		},
		ClickOnSpace: true,
		OnClick:      cfg.OnClick,
		Sound:        soundCue,
		clickButton:  clickLeftOnly,
		OnHover: func(ctx EventCtx) {
			if ctx.Layout.Shape.Disabled ||
				!ctx.Layout.Shape.hasEvents() ||
				ctx.Layout.Shape.events.OnClick == nil {
				return
			}
			ctx.Window.setMouseCursor(CursorPointingHand)
			if len(ctx.Layout.Children) > 0 {
				pill := ctx.Layout.Children[0].Shape
				pill.Color, pill.ColorBorder = pillColors.pick(stateFlags{
					disabled: ctx.Layout.Shape.Disabled,
					pressed:  ctx.Window.IsPressed(ctx.Layout.Shape.idKey()),
					focused:  ctx.Window.focusCue(ctx.Layout.Shape.idKey()),
					hovered:  true,
				})
			}
		},
		AmendLayout: amendAll(
			func(ctx EventCtx) {
				if ctx.Layout.Shape.Disabled ||
					!ctx.Layout.Shape.hasEvents() ||
					ctx.Layout.Shape.events.OnClick == nil {
					return
				}
				// Highlight only the pill (child 0), not the outer row —
				// the outer row also spans the label.
				if len(ctx.Layout.Children) == 0 {
					return
				}
				// hovered stays false: this pass has no Event and so no
				// pointer. The hover pass runs later and re-picks.
				pill := ctx.Layout.Children[0].Shape
				pill.Color, pill.ColorBorder = pillColors.pick(stateFlags{
					disabled: ctx.Layout.Shape.Disabled,
					pressed: ctx.Window.isKeyPressed(
						ctx.Layout.Shape.idKey()),
					focused: ctx.Window.focusCue(ctx.Layout.Shape.idKey()),
				})
			},
			// Ring shadow on the focusable row; the pill keeps its own
			// accent fill and border (visual-refresh § 5.4).
			focusRingAmend(Color{}, Color{})),
		Content: content,
	})
}

func applySwitchDefaults(cfg *SwitchCfg) {
	d := &defaultSwitchStyle
	cfg.Colors = cfg.Colors.resolved(cfg.Color, d.Colors)
	if !cfg.ColorSelect.IsSet() {
		cfg.ColorSelect = d.ColorSelect
	}
	if !cfg.ColorUnselect.IsSet() {
		cfg.ColorUnselect = d.colorUnselect
	}

	if !cfg.Padding.IsSet() {
		cfg.Padding = d.Padding
	}
	if cfg.TextStyle == (TextStyle{}) {
		cfg.TextStyle = d.textStyleNormal
	} else {
		cfg.TextStyle = mergeTextStyle(cfg.TextStyle, d.textStyleNormal)
	}
	if cfg.TextStyleLabel == (TextStyle{}) {
		cfg.TextStyleLabel = d.textStyleLabel
	} else {
		cfg.TextStyleLabel = mergeTextStyle(cfg.TextStyleLabel, d.textStyleLabel)
	}
}
