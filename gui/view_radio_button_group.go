package gui

// RadioOption defines a radio button for a RadioButtonGroupCfg.
type RadioOption struct {
	// Label is the text beside the button.
	Label string
	// Value is what Value and OnSelect carry. Make it unique in the group.
	Value string
}

// NewRadioOption creates a RadioOption.
func NewRadioOption(label, value string) RadioOption {
	return RadioOption{Label: label, Value: value}
}

// RadioButtonGroupCfg configures a radio button group.
type RadioButtonGroupCfg struct {
	// TextStyle is retained for compatibility and has no effect;
	// TextStyleLabel styles the option labels.
	TextStyle TextStyle
	// TextStyleLabel styles the option labels. Zero takes the
	// theme default. An explicit TextStyleLabel wins over TextStyle.
	// exportaudit:keep — caller-facing config (issue #372)
	TextStyleLabel TextStyle

	// OnSelect runs with the Value of the clicked option, also when that
	// option is already selected. The group keeps no selection: set Value
	// from it, or the old option stays marked.
	OnSelect func(string, EventCtx)
	// Value is the Value of the selected option. The app owns it. A value
	// that no option holds marks none.
	Value string
	// Title draws the group as a group box with this label in its top
	// border, as ContainerCfg.Title does.
	Title string

	A11YCfg
	// Items is a convenience field for simple string lists. Each
	// string becomes a RadioOption with Label==Value. When set,
	// Items takes precedence over Options.
	Items []string
	// Options are the choices as label and value pairs. Items wins when
	// both are set.
	Options []RadioOption
	ID      string `gui:"auto"`
	// Padding insets the options from the group border. Unset takes the
	// theme default.
	Padding Padding
	// Spacing is the gap between options. Unset takes the theme default.
	Spacing Spacing
	// SizeBorder is the width of the group border, which shows with Title.
	SizeBorder Border
	// MinWidth and MinHeight set the least size of the group.
	MinWidth  float32
	MinHeight float32
	// FocusDisabled opts out of the default-on focus.
	FocusDisabled bool
	// ColorBorder is the group border color.
	ColorBorder Color
	// TitleBG is the patch behind the Title that hides the border
	// line, as ContainerCfg.TitleBG: unset, it takes the color drawn
	// under the border.
	TitleBG Color
	// Sizing is the size mode of the group.
	Sizing Sizing
	// Disabled stops input on every option. For one option, use
	// ToggleGroupColumn.
	Disabled bool

	// Sound overrides the theme's selection cue for this instance.
	// SoundNone (the zero value) takes the theme's cue for that role,
	// which is itself silent unless the app opted in (issue #446).
	// exportaudit:keep — caller-facing config (issue #467)
	Sound SoundCue

	// SoundDisabled suppresses every option's sound regardless of the theme
	// and of Sound above.
	// exportaudit:keep — caller-facing config (issue #467)
	SoundDisabled bool
}

// RadioButtonGroupColumn creates a vertically stacked radio
// button group.
func RadioButtonGroupColumn(cfg RadioButtonGroupCfg) View {
	return deferCfg(cfg, func(vw *Window, c RadioButtonGroupCfg) View {
		return radioGroup(vw, c, Column)
	})
}

// RadioButtonGroupRow creates a horizontally stacked radio
// button group.
func RadioButtonGroupRow(cfg RadioButtonGroupCfg) View {
	return deferCfg(cfg, func(vw *Window, c RadioButtonGroupCfg) View {
		return radioGroup(vw, c, Row)
	})
}

// radioGroup builds the group at generation time; its callers defer
// it with deferCfg. Since #1483 it is a ToggleGroup of kind Radio: the
// group semantics (IDs, a11y role, sound forwarding) live in one place.
// The leaf kind stays "radiogroup" so generated IDs do not move.
func radioGroup(vw *Window, cfg RadioButtonGroupCfg, axis func(ContainerCfg) View) View {
	return toggleGroup(vw, radioToToggleGroup(cfg), axis, "radiogroup")
}

// radioToToggleGroup maps the radio group's Cfg onto ToggleGroupCfg.
// Items pass through unconverted; toggleGroup caps that shorthand.
// Options cost one slice and are not capped: they are the app's own
// data, and the radio group drew every one before #1483.
func radioToToggleGroup(cfg RadioButtonGroupCfg) ToggleGroupCfg {
	// The group renamed its label style alongside Radio: an explicit
	// TextStyleLabel wins, a legacy TextStyle still reaches the label
	// so existing groups keep their look.
	labelStyle := cfg.TextStyleLabel
	if labelStyle == (TextStyle{}) {
		labelStyle = cfg.TextStyle
	}
	var opts []ToggleOption
	if len(cfg.Items) == 0 && len(cfg.Options) > 0 {
		opts = make([]ToggleOption, len(cfg.Options))
		for i := range cfg.Options {
			opts[i] = ToggleOption{
				Label: cfg.Options[i].Label, Value: cfg.Options[i].Value}
		}
	}
	return ToggleGroupCfg{
		OnSelect:       cfg.OnSelect,
		Value:          cfg.Value,
		Title:          cfg.Title,
		A11YCfg:        cfg.A11YCfg,
		Items:          cfg.Items,
		Options:        opts,
		ID:             cfg.ID,
		TextStyleLabel: labelStyle,
		Padding:        cfg.Padding,
		Spacing:        cfg.Spacing,
		SizeBorder:     cfg.SizeBorder,
		Sizing:         cfg.Sizing,
		MinWidth:       cfg.MinWidth,
		MinHeight:      cfg.MinHeight,
		ColorBorder:    cfg.ColorBorder,
		TitleBG:        cfg.TitleBG,
		Kind:           ToggleGroupRadio,
		Sound:          cfg.Sound,
		SoundDisabled:  cfg.SoundDisabled,
		FocusDisabled:  cfg.FocusDisabled,
		Disabled:       cfg.Disabled,
	}
}
