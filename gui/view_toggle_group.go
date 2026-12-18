package gui

import "slices"

// ToggleGroupKind picks the control a ToggleGroup draws for each option
// (#1483). The group owns the selection, the IDs and the a11y group
// role; the kind only changes the look of one option.
type ToggleGroupKind uint8

// ToggleGroupKind values.
const (
	// ToggleGroupRadio draws a Radio per option. The zero value, so a
	// ToggleGroup with no Kind is a radio group. Always single-select:
	// Multiple has no effect on it.
	ToggleGroupRadio ToggleGroupKind = iota
	// ToggleGroupCheckbox draws a Checkbox per option.
	ToggleGroupCheckbox
	// ToggleGroupSwitch draws a Switch per option.
	ToggleGroupSwitch
	// ToggleGroupButton draws a ToggleButton per option: a toolbar
	// group such as text alignment (single) or Bold/Italic (Multiple).
	ToggleGroupButton
)

// ToggleOption is one option of a ToggleGroup.
type ToggleOption struct {
	// Label is the text of the option. Empty is allowed for an icon-only
	// ToggleGroupButton option.
	Label string
	// Value is what OnSelect carries and what Value or Values hold. Make
	// it unique in the group: options that share a value all show as
	// selected.
	Value string
	// Icon draws before the label. Only ToggleGroupButton draws it.
	// An icon-only option (no Label) needs A11YLabel.
	Icon IconCfg
	A11YCfg
	// Disabled disables this option only. ToggleGroupCfg.Disabled
	// disables every option.
	Disabled bool
}

// ToggleGroupCfg configures a ToggleGroup: a set of options that share
// one selection state (#1483).
//
// The app owns the state, as with every other control. OnSelect fires
// with the clicked option's Value. For single selection the app stores
// it in Value. With Multiple, the app adds the value to Values or
// removes it, so the group does not allocate a new slice per click.
type ToggleGroupCfg struct {
	// OnSelect fires with the Value of the clicked option.
	OnSelect func(string, EventCtx)
	// Value is the selected option for single selection.
	Value string
	// Values are the selected options when Multiple is set.
	Values []string
	// Title draws the group as a group box with this label in its top
	// border, as ContainerCfg.Title does.
	Title string

	A11YCfg
	// Items is a convenience field for simple string lists. Each
	// string becomes a ToggleOption with Label==Value. When set,
	// Items takes precedence over Options.
	Items   []string
	Options []ToggleOption
	ID      string `gui:"auto"`

	// Layout arranges the option views. Nil stacks them along the
	// factory's axis. Set, the group calls it with one view per option,
	// in Options order, and puts the result inside the group box, so a
	// grid or a wrapped row keeps the group's ID, a11y role and title.
	Layout func(options []View) View

	// TextStyleLabel styles the option labels of the Radio, Checkbox
	// and Switch kinds. Zero takes the theme default.
	TextStyleLabel TextStyle
	// Padding insets the options from the group border. Unset is the
	// theme's large padding.
	Padding Padding
	// Spacing is the gap between options. Unset takes SpacingMedium,
	// or SpacingSmall for ToggleGroupButton, whose buttons read as one
	// toolbar.
	Spacing Spacing
	// SizeBorder is the group border width. Unset takes the container
	// theme default; NoBorder gives a bare toolbar.
	SizeBorder Border
	// Sizing is the size mode of the group.
	Sizing Sizing
	// MinWidth and MinHeight set the least size of the group.
	MinWidth  float32
	MinHeight float32
	// ColorBorder and TitleBG are as ContainerCfg's.
	ColorBorder Color
	TitleBG     Color

	// Kind picks the control drawn for each option.
	Kind ToggleGroupKind
	// Variant is the look of an unselected ToggleGroupButton option.
	Variant ButtonVariant

	// Sound overrides each option's theme cue. SoundNone (the zero
	// value) leaves the cue to the option's control.
	Sound SoundCue
	// SoundDisabled suppresses every option's sound.
	SoundDisabled bool

	// Multiple selects any number of options, read from Values. It has
	// no effect on ToggleGroupRadio.
	Multiple bool
	// FocusDisabled opts every option out of the default-on focus.
	FocusDisabled bool
	// Disabled stops input on every option. For one option, use
	// ToggleOption.Disabled.
	Disabled bool
}

// ToggleGroupRow creates a ToggleGroup with its options in a row.
func ToggleGroupRow(cfg ToggleGroupCfg) View {
	return deferCfg(cfg, func(vw *Window, c ToggleGroupCfg) View {
		return toggleGroup(vw, c, Row, "togglegroup")
	})
}

// ToggleGroupColumn creates a ToggleGroup with its options in a column.
func ToggleGroupColumn(cfg ToggleGroupCfg) View {
	return deferCfg(cfg, func(vw *Window, c ToggleGroupCfg) View {
		return toggleGroup(vw, c, Column, "togglegroup")
	})
}

// toggleGroup builds the group at generation time; its callers defer it
// with deferCfg. autoKind is the generated-leaf kind: RadioButtonGroup
// passes "radiogroup" so its generated IDs did not move when it became a
// wrapper over this builder.
func toggleGroup(vw *Window, cfg ToggleGroupCfg,
	axis func(ContainerCfg) View, autoKind string) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go. Also with FocusDisabled: the option IDs are scoped
	// by this one, so every ID-less group would claim "opt:0".
	// Inner option IDs compose from the resolved ID, not the leaf: an
	// auto leaf opens no scope, and a leaf-built absolute would collide
	// across panels. EffID needs the generation-time scope, so the whole
	// build defers.
	if cfg.ID == "" {
		cfg.ID = vw.autoLeaf(autoKind)
	}
	owner := vw.EffID(cfg.ID)
	applyToggleGroupDefaults(&cfg)
	if len(cfg.Items) > 0 {
		n := min(len(cfg.Items), maxDataConvLen)
		cfg.Options = make([]ToggleOption, n)
		for i := range n {
			cfg.Options[i] = ToggleOption{
				Label: cfg.Items[i], Value: cfg.Items[i]}
		}
	}
	// A radio group says "pick one" to assistive technology. Any other
	// kind is a plain group: each checkbox, switch or toggle button
	// already reports its own checked state.
	role := AccessRoleGroup
	if cfg.Kind == ToggleGroupRadio {
		role = AccessRoleRadioGroup
	}
	content := buildToggleOptions(cfg, owner)
	if cfg.Layout != nil {
		content = []View{cfg.Layout(content)}
	}
	// The group's border is the group box's, so pass the Opt through
	// unresolved and let Container fall back to the themed container
	// style. Resolving it here against a private literal was how the
	// radio group stayed at a 1.5px border under every theme (issue #300).
	// The container carries the group's ID so FindByID and ResolveID find
	// the group. The option IDs hold a ':', so they are absolute and the
	// scope this ID opens does not join them a second time.
	return axis(ContainerCfg{
		ID:          cfg.ID,
		A11YRole:    role,
		A11YCfg:     cfg.A11YCfg,
		ColorBorder: cfg.ColorBorder,
		SizeBorder:  cfg.SizeBorder,
		Title:       cfg.Title,
		TitleBG:     cfg.TitleBG,
		Spacing:     cfg.Spacing,
		Padding:     cfg.Padding,
		MinWidth:    cfg.MinWidth,
		MinHeight:   cfg.MinHeight,
		Sizing:      cfg.Sizing,
		Disabled:    cfg.Disabled,
		Content:     content,
	})
}

// toggleGroupSelected reports whether value is selected. A radio group
// is single-select whatever Multiple says: a radio that shares a group
// with another selected radio breaks the role's contract.
func toggleGroupSelected(cfg *ToggleGroupCfg, value string) bool {
	if cfg.Multiple && cfg.Kind != ToggleGroupRadio {
		return slices.Contains(cfg.Values, value)
	}
	return cfg.Value == value
}

func buildToggleOptions(cfg ToggleGroupCfg, owner string) []View {
	content := make([]View, 0, len(cfg.Options))
	onSelect := cfg.OnSelect
	for i := range cfg.Options {
		opt := &cfg.Options[i]
		optValue := opt.Value
		// One closure per option, as before the rework: it carries the
		// option's value to OnSelect.
		onClick := func(ctx EventCtx) {
			if onSelect != nil {
				onSelect(optValue, ctx)
			}
		}
		content = append(content,
			toggleGroupOption(&cfg, opt, ScopeIDN(owner, "opt", i), onClick))
	}
	return content
}

// toggleGroupOption builds one option's control for cfg.Kind. The group
// forwards Sound and SoundDisabled instead of resolving them: each
// control owns its own cue precedence (issue #467).
func toggleGroupOption(cfg *ToggleGroupCfg, opt *ToggleOption, id string,
	onClick func(EventCtx)) View {
	selected := toggleGroupSelected(cfg, opt.Value)
	disabled := cfg.Disabled || opt.Disabled
	switch cfg.Kind {
	case ToggleGroupCheckbox:
		return Checkbox(CheckboxCfg{
			ID: id, Label: opt.Label, A11YCfg: opt.A11YCfg,
			Selected: selected, Disabled: disabled,
			FocusDisabled:  cfg.FocusDisabled,
			TextStyleLabel: cfg.TextStyleLabel,
			Sound:          cfg.Sound, SoundDisabled: cfg.SoundDisabled,
			OnClick: onClick,
		})
	case ToggleGroupSwitch:
		return Switch(SwitchCfg{
			ID: id, Label: opt.Label, A11YCfg: opt.A11YCfg,
			Selected: selected, Disabled: disabled,
			FocusDisabled:  cfg.FocusDisabled,
			TextStyleLabel: cfg.TextStyleLabel,
			Sound:          cfg.Sound, SoundDisabled: cfg.SoundDisabled,
			OnClick: onClick,
		})
	case ToggleGroupButton:
		return ToggleButton(ToggleButtonCfg{
			ID: id, Label: opt.Label, Icon: opt.Icon, A11YCfg: opt.A11YCfg,
			Selected: selected, Disabled: disabled,
			FocusDisabled: cfg.FocusDisabled,
			Variant:       cfg.Variant,
			Sound:         cfg.Sound, SoundDisabled: cfg.SoundDisabled,
			OnClick: onClick,
		})
	default:
		return Radio(RadioCfg{
			ID: id, Label: opt.Label, A11YCfg: opt.A11YCfg,
			Selected: selected, Disabled: disabled,
			FocusDisabled:  cfg.FocusDisabled,
			TextStyleLabel: cfg.TextStyleLabel,
			Sound:          cfg.Sound, SoundDisabled: cfg.SoundDisabled,
			OnClick: onClick,
		})
	}
}

func applyToggleGroupDefaults(cfg *ToggleGroupCfg) {
	// No ColorBorder fallback here: a titled group is a group box, and
	// the container resolves the group-box ink for an unset border
	// (gui/view_container.go). Resolving to guiTheme.ColorBorder here
	// would pin the hairline wash, which reads as nothing on a
	// transparent ground.
	if !cfg.Padding.IsSet() {
		cfg.Padding = guiTheme.PaddingLarge
	}
	if !cfg.Spacing.IsSet() {
		// Sibling controls in a stack take the Medium tier (audit §4,
		// issue #344). Toggle buttons are members of one visual group,
		// a toolbar, so they take the Small tier.
		cfg.Spacing = SpacingMedium
		if cfg.Kind == ToggleGroupButton {
			cfg.Spacing = SpacingSmall
		}
	}
}
