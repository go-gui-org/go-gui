package gui

// RadioCfg configures a radio button.
type RadioCfg struct {
	// TextStyle is retained for compatibility and has no effect;
	// TextStyleLabel styles the trailing label.
	TextStyle TextStyle
	// TextStyleLabel styles the trailing label. Zero takes the
	// theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	TextStyleLabel TextStyle
	// OnClick runs on a left click, and on Space when the radio has
	// focus. The radio does not select itself: change the state that feeds
	// Selected here. Without OnClick the radio shows no hover and ignores
	// input. A callback that acts on the event should call ctx.Consume().
	// For a set of options with one selection, use RadioButtonGroupColumn
	// or RadioButtonGroupRow.
	OnClick func(EventCtx)
	ID      string `gui:"auto"`
	// Label is the text after the circle. It is also the accessible label
	// when A11YLabel is empty.
	Label string

	A11YCfg
	// Padding insets the whole radio, circle and label. Unset takes the
	// container default.
	Padding Padding
	// Size is the diameter of the circle. Unset takes the theme default.
	Size Opt[float32]
	// SizeBorder is the border width of the circle. Unset takes the theme
	// default.
	SizeBorder Border
	// FocusDisabled opts out of the default-on focus.
	FocusDisabled bool
	// Color is not drawn: it sets Colors.Base, which a radio does not
	// use. Set Colors.Border for the resting border, and ColorSelect and
	// ColorUnselect for the fill.
	Color Color
	// Colors sets the per-state colors. Color above sets only the resting
	// fill and wins over Base. Hover/Click/Focus use Colors.Base, else the theme.
	// A radio shows hover, press and focus on the border of the circle:
	// its fill is the selection, set by ColorSelect and ColorUnselect.
	Colors ColorSet
	// ColorSelect is the fill of the circle while selected. The dot is
	// drawn in a color that reads on it. Unset takes the theme default.
	ColorSelect Color
	// ColorUnselect is the fill of the circle while not selected. Unset
	// takes the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorUnselect Color
	// Disabled stops all input and dims the radio.
	Disabled bool
	// Selected draws the filled circle with a dot. The app owns it.
	Selected bool
	// Invisible drops the radio: it takes no space and draws nothing.
	Invisible bool

	// Sound overrides the theme's selection cue for this instance.
	// SoundNone (the zero value) takes the theme's cue for that role,
	// which is itself silent unless the app opted in (issue #446).
	// exportaudit:keep — caller-facing config (issue #467)
	Sound SoundCue

	// SoundDisabled suppresses this radio's sound regardless of the theme
	// and of Sound above.
	// exportaudit:keep — caller-facing config (issue #467)
	SoundDisabled bool
}

// radioDotRatio sizes the selected dot against the radio's diameter.
// 0.4 matches the macOS and Fluent radios: big enough to read at the
// 15px default, small enough to leave a clear accent ring around it.
const radioDotRatio = 0.4

// Radio creates a radio button view.
func Radio(cfg RadioCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go.
	if cfg.ID == "" && !cfg.FocusDisabled {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("radio")
			return Radio(autoCfg)
		})
	}
	applyRadioDefaults(&cfg)

	dr := &defaultRadioStyle
	size := cfg.Size.Get(dr.Size)
	// A NaN, infinite or negative size would give the disc and its dot
	// a bad rect, and a NaN rect poisons every later f32Max in arrange.
	if !f32IsFinite(size) || size < 0 {
		size = dr.Size
	}
	sizeBorder := cfg.SizeBorder.Or(dr.SizeBorder)

	// Radio paints every interaction state onto the circle's BORDER,
	// never its fill: the fill is the selection. So the set handed to
	// ColorSet.pick is border-valued throughout, and pick's fill return
	// is what lands on ColorBorder. Deliberate, not a wiring mistake —
	// pick's border return is unused here (#690).
	ringColors := ColorSet{
		Base:  cfg.Colors.Border,
		Hover: cfg.Colors.Hover,
		Click: cfg.Colors.Click,
		Focus: cfg.Colors.BorderFocus,
	}
	// The outset ring goes around the circle, in the focus border color.
	// Captured here, where the theme read honours a Themed scope.
	outline := radioFocusOutline(cfg.Colors.BorderFocus)
	circleColor := cfg.ColorUnselect
	if cfg.Selected {
		circleColor = cfg.ColorSelect
	}

	// A selected radio draws a dot inside the accent disc. Without it
	// the disc is a flat blob that reads as a status light, not a
	// radio. Built only when selected, so an unselected radio pays no
	// extra allocation.
	var dot []View
	if cfg.Selected {
		dotSize := size * radioDotRatio
		// The theme's dot color is matched to the theme's ColorSelect.
		// A caller's own ColorSelect may be light, so the dot follows
		// that fill instead, or it vanishes into the disc.
		dotColor := dr.colorDot
		if cfg.ColorSelect != dr.ColorSelect {
			dotColor = textOnFor(cfg.ColorSelect)
		}
		dot = []View{Circle(ContainerCfg{
			Width:      dotSize,
			Height:     dotSize,
			Color:      dotColor,
			SizeBorder: NoBorder,
			Padding:    NoPadding,
			Disabled:   cfg.Disabled,
			Invisible:  cfg.Invisible,
			Sizing:     FixedFixed,
		})}
	}

	content := make([]View, 0, 2)
	content = append(content, Circle(ContainerCfg{
		Width:       size,
		Height:      size,
		Color:       circleColor,
		ColorBorder: cfg.Colors.Border,
		SizeBorder:  BorderPx(sizeBorder),
		Padding:     NoPadding,
		Disabled:    cfg.Disabled,
		Invisible:   cfg.Invisible,
		Sizing:      FixedFixed,
		HAlign:      HAlignCenter,
		VAlign:      VAlignMiddle,
		Content:     dot,
	}))

	if len(cfg.Label) > 0 {
		content = append(content,
			trailingLabel(cfg.Label, cfg.TextStyleLabel))
	}

	a11yState := AccessStateNone
	if cfg.Selected {
		a11yState = AccessStateSelected
	}

	// A radio picks one option out of several, so it takes the
	// selection role rather than the plain click one (issue #467).
	soundCue := resolveSoundCue(
		guiTheme.Sounds.Selection, cfg.Sound, cfg.SoundDisabled)

	return Row(ContainerCfg{
		ID:        cfg.ID,
		Focusable: !cfg.FocusDisabled,
		Disabled:  cfg.Disabled,
		Invisible: cfg.Invisible,
		Padding:   cfg.Padding,
		VAlign:    VAlignMiddle,
		A11YRole:  AccessRoleRadioButton,
		A11YState: a11yState,
		A11YCfg: A11YCfg{
			A11YLabel:       a11yProseLabel(cfg.A11YLabel, cfg.Label),
			A11YDescription: cfg.A11YDescription,
		},
		OnClick:      cfg.OnClick,
		Sound:        soundCue,
		clickButton:  clickLeftOnly,
		ClickOnSpace: true,
		AmendLayout: amendAll(
			func(ctx EventCtx) {
				if ctx.Layout.Shape.Disabled ||
					!ctx.Layout.Shape.hasEvents() ||
					ctx.Layout.Shape.events.OnClick == nil {
					return
				}
				if len(ctx.Layout.Children) == 0 {
					return
				}
				// hovered stays false: this pass has no Event and so no
				// pointer. The hover pass runs later and re-picks.
				focused := ctx.Window.IsFocus(ctx.Layout.Shape.idKey())
				ring, _ := ringColors.pick(stateFlags{
					disabled: ctx.Layout.Shape.Disabled,
					pressed: ctx.Window.isKeyPressed(
						ctx.Layout.Shape.idKey()),
					focused: focused,
				})
				ctx.Layout.Children[0].Shape.ColorBorder = ring
				// The selected disc is accent too, so the recolored
				// border alone does not show focus on it (#1430).
				if focused {
					applyFocusOutline(ctx.Layout.Children[0].Shape,
						ctx.Window, outline)
				}
			},
			// Glow on the focusable row, with no colour change there
			// (visual-refresh § 5.4).
			focusRingAmend(Color{}, Color{})),
		OnHover: func(ctx EventCtx) {
			if ctx.Layout.Shape.Disabled ||
				!ctx.Layout.Shape.hasEvents() ||
				ctx.Layout.Shape.events.OnClick == nil {
				return
			}
			ctx.Window.setMouseCursor(CursorPointingHand)
			if len(ctx.Layout.Children) == 0 {
				return
			}
			ring, _ := ringColors.pick(stateFlags{
				disabled: ctx.Layout.Shape.Disabled,
				pressed:  ctx.Window.IsPressed(ctx.Layout.Shape.idKey()),
				focused:  ctx.Window.IsFocus(ctx.Layout.Shape.idKey()),
				hovered:  true,
			})
			ctx.Layout.Children[0].Shape.ColorBorder = ring
		},
		Content: content,
	})
}

func applyRadioDefaults(cfg *RadioCfg) {
	d := &defaultRadioStyle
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
