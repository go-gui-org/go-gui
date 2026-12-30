package gui

// ComboboxCfg configures a combobox view with typeahead filtering.
type ComboboxCfg struct {
	// Label names this field. Empty renders exactly as before: no
	// wrapper and no extra shape. Set, it stacks above the field in
	// the theme's label role, and fills A11YLabel when that is unset.
	// See gui/field_label.go for the convention and why it is one.
	Label string
	// TextStyle styles the field text and the option rows. Zero takes the
	// theme default.
	TextStyle TextStyle
	// PlaceholderStyle styles Placeholder. Zero
	// takes the font, size and spacing of TextStyle. Your own text color
	// keeps its hue at the theme's placeholder alpha; the theme's text
	// color, or none, takes the theme's placeholder color.
	PlaceholderStyle TextStyle
	// OnSelect receives the Value of the picked option, on a click on a
	// row or on Enter for the highlighted row. The combobox keeps no
	// value: set Value from it, or the field keeps its old text. The
	// dropdown closes after it. Without OnSelect a click closes the list
	// and Enter does nothing. The EventCtx has no Layout.
	OnSelect func(string, EventCtx)
	ID       string `gui:"auto"`
	// Value is the Value of the current option. The closed field shows
	// that option's Label, or Value itself when no option holds it.
	Value string
	// Placeholder shows in the closed field while Value is empty. It is
	// also the accessible label when Label and A11YLabel are empty.
	Placeholder string

	A11YCfg
	// Items is a convenience field for simple string lists. Each
	// string is both label and value. When set, Items takes
	// precedence over Options.
	Items []string
	// Options lists the choices as label/value pairs. The dropdown
	// shows and filters on Label; Value and OnSelect carry Value. A
	// Combobox has no section rows, so a NewSelectSubheading entry is
	// left out.
	Options []SelectOption
	// FloatZIndex orders the dropdown against other floats.
	FloatZIndex int
	// Padding insets the field text and each option row. Unset takes the
	// theme default.
	Padding Padding
	// SizeBorder and Radius style the field. Unset takes the theme
	// default.
	SizeBorder Border
	// Shadow draws a box shadow around the field. Nil draws none. The
	// pointer is passed as is, and the focus glow is drawn over it.
	// exportaudit:keep — caller-facing config (issue #1748)
	Shadow *BoxShadow
	Radius Radius
	// MinWidth and MaxWidth bound the field's width, and the dropdown's
	// MaxWidth. 0 takes the theme default.
	MinWidth float32
	MaxWidth float32
	// MaxDropdownHeight caps the dropdown list's height. Zero takes
	// the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	MaxDropdownHeight float32
	// FocusDisabled opts out of the default-on focus.
	FocusDisabled bool

	// Color is the field's resting fill. See Colors.
	Color Color
	// ColorHighlight is the selected-row fill in the dropdown.
	ColorHighlight Color
	// ColorHighlightSubtle is the tint behind the highlighted row —
	// the wash, never the full accent slab; focus is the ring, not a
	// second fill (visual-refresh §4.3). Unset takes the theme's.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorHighlightSubtle Color
	// Colors sets the per-state colors. Color above sets only the resting
	// fill and wins over Base. Hover/Click/Focus use Colors.Base, else the theme.
	Colors ColorSet
	// Sizing is the size mode of the field.
	Sizing Sizing
	// Disabled stops all input and dims the field.
	Disabled bool

	// Sound overrides the theme's toggle cue for this instance.
	// SoundNone (the zero value) takes the theme's cue for that role,
	// which is itself silent unless the app opted in (issue #446).
	// exportaudit:keep — caller-facing config (issue #467)
	Sound SoundCue

	// SoundDisabled suppresses the field's sound regardless of the theme
	// and of Sound above.
	// exportaudit:keep — caller-facing config (issue #467)
	SoundDisabled bool
}
