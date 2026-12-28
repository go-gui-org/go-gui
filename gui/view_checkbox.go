// Checkbox widget. Before #1483 the primary names were Toggle,
// ToggleCfg and LabeledToggle. Most toolkits use "toggle" for a switch
// or a toggle button, so the checkbox names are now primary. The old
// names stay as deprecated aliases for one minor release, then are removed.
// Do not reuse the bare name Toggle later for another widget: old code
// would compile against it with a different meaning.

package gui

// CheckboxCfg configures a checkbox.
type CheckboxCfg struct {
	// TextStyle styles the check mark text. Zero takes the theme default.
	TextStyle TextStyle
	// TextStyleLabel styles the trailing label. Zero takes the
	// theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	TextStyleLabel TextStyle
	// OnClick runs on a left click, and on Space when the checkbox has
	// focus. The checkbox does not flip itself: change the app state
	// that feeds Selected here. Without OnClick the checkbox shows no
	// hover and ignores input. A click that acts on the event should call
	// ctx.Consume().
	OnClick func(EventCtx)
	ID      string `gui:"auto"`
	// Label is the text after the box. It is also the accessible label
	// when A11YLabel is empty.
	Label string
	// TextSelect is the mark drawn in the box while selected. Empty is
	// "✓".
	TextSelect string
	// TextUnselect is the mark drawn while not selected. Empty is a
	// space, which draws nothing.
	TextUnselect string
	// OnKeyDown receives the keys the checkbox does not use itself:
	// every key but Space, which toggles it.
	OnKeyDown func(EventCtx)

	A11YCfg
	// Padding insets the mark inside the box. Unset takes the theme
	// default.
	Padding Padding
	// Size overrides the square edge length of the check box.
	Size Opt[float32]
	// SizeBorder and Radius style the box. Unset takes the theme default.
	SizeBorder Border
	Radius     Radius
	// MinWidth is the minimum width of the whole row, box and label.
	MinWidth float32
	// FocusDisabled opts out of the default-on focus.
	FocusDisabled bool
	// Color is the box's resting fill while not selected. See Colors.
	Color Color
	// Colors sets the per-state colors. Color above sets only the resting
	// fill and wins over Base. Hover/Click/Focus use Colors.Base, else the theme.
	Colors ColorSet
	// ColorSelect is the box's resting fill while Selected is set. Unset
	// takes the theme's accent.
	ColorSelect Color
	// Disabled stops all input and dims the checkbox.
	Disabled bool
	// Invisible drops the checkbox: it takes no space and draws nothing.
	Invisible bool
	// Selected is the checked state. The app owns it.
	Selected bool

	// Sound overrides the theme's checkbox cue for this instance.
	// SoundNone (the zero value) takes Theme.Sounds.ToggleOn or
	// ToggleOff depending on what the next click will do (issue #446).
	// exportaudit:keep — caller-facing config (issue #446)
	Sound SoundCue

	// SoundDisabled suppresses this checkbox's sound regardless of the
	// theme and of Sound above.
	// exportaudit:keep — caller-facing config (issue #446)
	SoundDisabled bool
}

// ToggleCfg is the old name of CheckboxCfg.
//
// Deprecated: use [CheckboxCfg]. Removed in the next minor release (#1483).
// exportaudit:keep — deprecated alias, kept for one release (#1483)
type ToggleCfg = CheckboxCfg

// LabeledCheckbox is the thin form of Checkbox for the common case: a
// label next to a checkbox in its initial selected state. Callers
// needing TextStyle, Colors, Size, or the rest of CheckboxCfg use
// Checkbox directly.
// exportaudit:keep — convenience form; no example uses it yet
func LabeledCheckbox(id, label string, selected bool, onClick func(EventCtx)) View {
	return Checkbox(CheckboxCfg{
		ID:       id,
		Label:    label,
		Selected: selected,
		OnClick:  onClick,
	})
}

// LabeledToggle is the old name of LabeledCheckbox.
//
// Deprecated: use [LabeledCheckbox]. Removed in the next minor release
// (#1483).
// exportaudit:keep — deprecated alias, kept for one release (#1483)
func LabeledToggle(id, label string, selected bool, onClick func(EventCtx)) View {
	return LabeledCheckbox(id, label, selected, onClick)
}

// Toggle is the old name of Checkbox.
//
// Deprecated: use [Checkbox]. Removed in the next minor release (#1483).
// exportaudit:keep — deprecated alias, kept for one release (#1483)
func Toggle(cfg CheckboxCfg) View { return Checkbox(cfg) }

// Checkbox creates a checkbox: a square box with a check mark and an
// optional trailing label.
func Checkbox(cfg CheckboxCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go.
	// The leaf kind stays "toggle" so generated IDs (~toggle3) do not
	// move under apps and goldens with the rename (#1483).
	if cfg.ID == "" && !cfg.FocusDisabled {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("toggle")
			return Checkbox(autoCfg)
		})
	}
	applyToggleDefaults(&cfg)

	d := &defaultToggleStyle
	sizeBorder := cfg.SizeBorder.Or(d.SizeBorder)
	radius := cfg.Radius.Or(d.Radius)
	size := cfg.Size.Get(d.Size)
	// A NaN, infinite or negative size would give the box a bad rect,
	// and a NaN rect poisons every later f32Max in arrange.
	if !f32IsFinite(size) || size < 0 {
		size = d.Size
	}

	boxColor := cfg.Colors.Base
	if cfg.Selected {
		boxColor = cfg.ColorSelect
	}

	txt := cfg.TextSelect
	txtStyle := cfg.TextStyle
	if !cfg.Selected {
		if cfg.TextUnselect == " " {
			txtStyle.Color = ColorTransparent
		} else {
			txt = cfg.TextUnselect
		}
	}

	// The box's own set: cfg.Colors, but resting on boxColor so a
	// selected checkbox keeps its accent fill at rest. ColorSet.pick
	// assigns both channels outright, so the resting pair has to be in
	// the set rather than left on the shape (#690).
	boxColors := cfg.Colors
	boxColors.Base = boxColor

	content := make([]View, 0, 2)
	// Fixed square box: without Fixed sizing the box fits the check
	// glyph, which is narrower than the line height, so it renders as
	// a tall rectangle. Padding stays for the inner text inset.
	content = append(content, Row(ContainerCfg{
		Color:       boxColor,
		ColorBorder: cfg.Colors.Border,
		SizeBorder:  BorderPx(sizeBorder),
		Padding:     cfg.Padding,
		Radius:      RadiusPx(radius),
		Disabled:    cfg.Disabled,
		Invisible:   cfg.Invisible,
		Width:       size,
		Height:      size,
		Sizing:      FixedFixed,
		HAlign:      HAlignCenter,
		VAlign:      VAlignMiddle,
		AmendLayout: centerGlyphOnInk(txt, txtStyle),
		Content: []View{
			Text(TextCfg{Text: txt, TextStyle: txtStyle}),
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
	// selected checkbox is about to turn off. Resolved at generation
	// time, where the state is already known, so no runtime branch and
	// no closure (issue #446).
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
		VAlign:     VAlignMiddle,
		A11YRole:   AccessRoleCheckbox,
		A11YState:  a11yState,
		A11YCfg: A11YCfg{
			A11YLabel:       a11yProseLabel(cfg.A11YLabel, cfg.Label),
			A11YDescription: cfg.A11YDescription,
		},
		ClickOnSpace: true,
		OnClick:      cfg.OnClick,
		OnKeyDown:    checkboxOnKeyDown(cfg.OnKeyDown),
		Sound:        soundCue,
		clickButton:  clickLeftOnly,
		MinWidth:     cfg.MinWidth,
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
			box := ctx.Layout.Children[0].Shape
			box.Color, box.ColorBorder = boxColors.pick(stateFlags{
				disabled: ctx.Layout.Shape.Disabled,
				pressed:  ctx.Window.IsPressed(ctx.Layout.Shape.idKey()),
				focused:  ctx.Window.focusCue(ctx.Layout.Shape.idKey()),
				hovered:  true,
			})
		},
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
				box := ctx.Layout.Children[0].Shape
				box.Color, box.ColorBorder = boxColors.pick(stateFlags{
					disabled: ctx.Layout.Shape.Disabled,
					pressed: ctx.Window.isKeyPressed(
						ctx.Layout.Shape.idKey()),
					focused: ctx.Window.focusCue(ctx.Layout.Shape.idKey()),
				})
			},
			// Ring shadow on the focusable row; the box keeps its own
			// accent fill and border (visual-refresh § 5.4).
			focusRingAmend(Color{}, Color{})),
		Content: content,
	})
}

func applyToggleDefaults(cfg *CheckboxCfg) {
	d := &defaultToggleStyle
	cfg.Colors = cfg.Colors.resolved(cfg.Color, d.Colors)
	if cfg.TextSelect == "" {
		cfg.TextSelect = "✓"
	}
	if cfg.TextUnselect == "" {
		cfg.TextUnselect = " "
	}
	if !cfg.ColorSelect.IsSet() {
		cfg.ColorSelect = d.ColorSelect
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

// checkboxOnKeyDown passes the app's key handler every key the
// checkbox does not use. Space presses and toggles the checkbox; a
// container's OnKeyDown runs before that, so it is held back here.
func checkboxOnKeyDown(onKeyDown func(EventCtx)) func(EventCtx) {
	if onKeyDown == nil {
		return nil
	}
	return func(ctx EventCtx) {
		if ctx.Event != nil && ctx.Event.KeyCode == KeySpace {
			return
		}
		onKeyDown(ctx)
	}
}
