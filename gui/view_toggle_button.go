package gui

// ToggleButtonCfg configures a toggle button: a button that stays
// pressed while Selected is true (#1483). Use it for toolbar toggles
// such as Bold or Italic, or an activity-bar entry, where each button
// keeps its own on/off state. For one choice out of several, use
// SegmentedControl or a ToggleGroup.
//
// The app owns the state, as with Checkbox and Switch: OnClick fires and
// the app flips Selected for the next frame.
type ToggleButtonCfg struct {
	// OnClick fires when the button is clicked or activated with Space
	// or Enter. The app flips Selected in it.
	OnClick func(EventCtx)

	ID string `gui:"auto"`
	// Label is the button text. Empty with an Icon makes an icon-only
	// button: set A11YLabel then.
	Label string
	// Icon draws before the label (see ButtonCfg.Icon).
	Icon IconCfg

	A11YCfg

	// Colors sets the per-state colors. Colors.Selected is the fill
	// while selected; unset takes the theme's ColorAccentSubtle. The
	// label keeps the theme text color while selected, also on a
	// filled Variant, so pick a Selected fill it reads on.
	Colors ColorSet

	// Variant is the button's look while not selected. ButtonGhost suits
	// a toolbar: no fill until hovered or selected.
	Variant ButtonVariant

	// Padding, SizeBorder and Radius are those of ButtonCfg. Unset
	// takes what Button takes for the Variant. Set them to match the
	// buttons beside a toggle, as in a compact toolbar.
	Padding    Padding
	SizeBorder Border
	Radius     Radius

	// Sound overrides the theme's toggle cue. SoundNone (the zero
	// value) takes Theme.Sounds.ToggleOn, or ToggleOff for a selected
	// button, because the cue names what the click does.
	Sound SoundCue
	// SoundDisabled suppresses this button's sound regardless of the
	// theme and of Sound above.
	SoundDisabled bool

	// FocusDisabled opts out of the default-on focus.
	FocusDisabled bool
	Disabled      bool
	Selected      bool
}

// ToggleButton creates a button that shows an on/off state (#1483). It
// reports AccessRoleToggleButton, so assistive technology tells it from
// a plain button in both states. A selected button paints
// Colors.Selected and adds AccessStateChecked, its pressed state. The click plays the theme's ToggleOn or ToggleOff cue, not the
// Click cue.
func ToggleButton(cfg ToggleButtonCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go. Own kind, so toggle buttons do not move the generated
	// IDs of the plain buttons beside them.
	if cfg.ID == "" && !cfg.FocusDisabled {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("togglebutton")
			return ToggleButton(autoCfg)
		})
	}

	a11yState := AccessStateNone
	if cfg.Selected {
		a11yState = AccessStateChecked
	}

	// Resolved here, where the state is known, as Checkbox does: a
	// selected button is about to turn off.
	themeCue := guiTheme.Sounds.ToggleOn
	if cfg.Selected {
		themeCue = guiTheme.Sounds.ToggleOff
	}
	soundCue := resolveSoundCue(themeCue, cfg.Sound, cfg.SoundDisabled)

	colors := cfg.Colors
	if !colors.Selected.IsSet() {
		colors.Selected = guiTheme.ColorAccentSubtle
	}

	return Button(ButtonCfg{
		ID:         cfg.ID,
		Label:      cfg.Label,
		Icon:       cfg.Icon,
		Variant:    cfg.Variant,
		OnClick:    cfg.OnClick,
		Colors:     colors,
		Padding:    cfg.Padding,
		SizeBorder: cfg.SizeBorder,
		Radius:     cfg.Radius,
		Disabled:   cfg.Disabled,
		A11YCfg:    cfg.A11YCfg,
		A11YRole:   AccessRoleToggleButton,
		A11YState:  a11yState,
		Sound:      soundCue,
		// Button falls back to the theme's Click cue when Sound is
		// SoundNone. A silent toggle cue must stay silent, so it is
		// spelled as SoundDisabled.
		SoundDisabled: soundCue == SoundNone,
		FocusDisabled: cfg.FocusDisabled,
		selected:      cfg.Selected,
	})
}
