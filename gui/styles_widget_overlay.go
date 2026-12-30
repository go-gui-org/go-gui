package gui

import "time"

// ListboxStyle defines listbox visual properties.
type listboxStyle struct {
	textStyleNormal TextStyle
	subheadingStyle TextStyle
	Padding         Padding
	SizeBorder      float32
	Radius          float32
	// Colors carries the list's state colors. Colors.BorderFocus is
	// the border while the list holds focus: a Listbox is focusable
	// and key-navigable but drew no focus ring at all, so a keyboard
	// user could not tell which list they were in (issue #335).
	Colors      ColorSet
	ColorSelect Color
}

// TreeStyle defines tree view visual properties.
type treeStyle struct {
	TextStyle     TextStyle
	textStyleIcon TextStyle
	Padding       Padding
	SizeBorder    float32
	Radius        float32
	indent        float32
	Spacing       float32
	Colors        ColorSet
}

// dialogStyle defines dialog visual properties.
type dialogStyle struct {
	titleTextStyle TextStyle
	TextStyle      TextStyle
	Shadow         *BoxShadow
	Padding        Padding
	SizeBorder     float32
	Radius         float32
	radiusBorder   float32 // Reserved.
	BlurRadius     float32
	MinWidth       float32
	MaxWidth       float32
	// Colors.BorderFocus is reserved for future focus-ring styling.
	Colors       ColorSet
	AlignButtons HorizontalAlign
}

// ToastAnchor specifies toast notification position.
// exportaudit:keep — caller-facing config (#698).
type ToastAnchor uint8

// ToastAnchor constants. One keep marker per member: the audit reads
// the marker off each declared name.
const (
	// exportaudit:keep — caller-facing config (#698).
	ToastTopLeft ToastAnchor = iota
	// exportaudit:keep — caller-facing config (#698).
	ToastTopRight
	// exportaudit:keep — caller-facing config (#698).
	ToastBottomLeft
	// exportaudit:keep — caller-facing config (#698).
	ToastBottomRight
)

// resolveToastAnchor turns ThemeCfg.ToastAnchor into the anchor the
// toast style uses. Unset gives ToastBottomRight. An out-of-range value
// (a cast from an int) also gives ToastBottomRight, so view_toast.go
// never sees an anchor that it has no case for.
func resolveToastAnchor(o Opt[ToastAnchor]) ToastAnchor {
	a := o.Get(ToastBottomRight)
	if a > ToastBottomRight {
		return ToastBottomRight
	}
	return a
}

// ToastStyle defines toast notification visual properties.
type toastStyle struct {
	TextStyle    TextStyle
	TitleStyle   TextStyle
	Shadow       *BoxShadow
	maxVisible   int
	Padding      Padding
	Width        float32
	margin       float32
	Spacing      float32
	accentWidth  float32
	Radius       float32
	SizeBorder   float32
	Colors       ColorSet
	colorInfo    Color
	ColorSuccess Color
	ColorWarning Color
	ColorError   Color
	Anchor       ToastAnchor
}

// TooltipStyle defines tooltip visual properties.
type tooltipStyle struct {
	TextStyle  TextStyle
	Shadow     *BoxShadow
	Delay      time.Duration
	Padding    Padding
	SizeBorder float32
	Radius     float32
	Colors     ColorSet
	// gap is the free space between a card and the control it hangs from.
	gap float32
}

// BadgeStyle defines badge visual properties.
type badgeStyle struct {
	TextStyle    TextStyle
	Padding      Padding
	dotSize      float32
	Colors       ColorSet
	colorInfo    Color
	ColorSuccess Color
	ColorWarning Color
	ColorError   Color
	// The tinted form of each status variant (BadgeFillTinted). Solved
	// once per theme, so a status badge does no color math per frame.
	tintInfo    badgeTint
	tintSuccess badgeTint
	tintWarning badgeTint
	tintError   badgeTint
}

// badgeTint is one tinted badge: an opaque pale fill and a label color
// that reads on it.
type badgeTint struct {
	fill Color
	text Color
}

// ExpandPanelStyle defines expand panel visual properties.
type expandPanelStyle struct {
	// Colors.BorderFocus is the header's ring while the panel holds
	// focus.
	Colors ColorSet
	// Padding is the outer frame between the border and the header
	// and body. paddingHeader insets the head view and arrow inside
	// the header row, so its hover tint clears them; paddingContent
	// insets the body (#1494).
	Padding        Padding
	paddingHeader  Padding
	paddingContent Padding
	SizeBorder     float32
	Radius         float32
	radiusBorder   float32
}

// Widget style mirrors. See the note on the mirror block in styles.go:
// ThemeMaker is the only source of these values — never add an
// initializer here.
var (
	defaultListboxStyle listboxStyle

	defaultTreeStyle treeStyle

	defaultDialogStyle dialogStyle

	defaultToastStyle toastStyle

	defaultTooltipStyle tooltipStyle

	defaultBadgeStyle badgeStyle

	defaultExpandPanelStyle expandPanelStyle
)
