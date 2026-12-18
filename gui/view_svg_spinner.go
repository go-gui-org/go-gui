//go:generate go run ./internal/gen/spinnerkinds/

package gui

// SvgSpinnerCfg configures a built-in SVG spinner.
//
// Animation coverage: SMIL <animate>/<animateTransform>/
// <animateMotion> with rotate, translate, scale, opacity / fill-
// opacity / stroke-opacity, attribute keyframes, spline easing,
// syncbase begins; CSS @keyframes for the same transform and
// opacity properties (animation-delay, iteration count, fill-
// mode, direction, timing-function). Out of scope: CSS keyframes
// targeting stroke-dasharray, stroke-dashoffset, stroke-width,
// or rect width; 3D rotateX / rotateY; calc() in transform-
// origin; :is() / :where() selectors. Affected assets render
// as the static initial frame.
type SvgSpinnerCfg struct {
	// OnClick runs on a click on the spinner.
	OnClick func(EventCtx)
	ID      string
	// A11YCfg: set A11YLabel, since the asset has no text to name it.
	A11YCfg
	// Padding insets the drawing.
	Padding Padding
	// Width and Height are the size. With both 0 or less the spinner is
	// 48 by 48. With one set, the other stays 0 and the layout or the
	// aspect ratio of the asset decides it.
	Width  float32
	Height float32
	// MinWidth, MaxWidth, MinHeight and MaxHeight are not read: the
	// spinner does not pass them on. Use Width, Height and Sizing.
	MinWidth  float32
	MaxWidth  float32
	MinHeight float32
	MaxHeight float32
	// Kind picks the spinner. A value past the last kind is the first.
	Kind SvgSpinnerKind
	// Color recolors assets that use fill="currentColor". Unset is the
	// theme's text color.
	Color Color
	// Sizing is the size mode.
	Sizing Sizing
}

// SvgSpinner renders a built-in animated SVG spinner identified
// by cfg.Kind. cfg.Color recolors monochrome assets via the
// SVG fill="currentColor" convention. When unset, defaults to
// the current theme's text color so spinners are visible on
// the standard background.
func SvgSpinner(cfg SvgSpinnerCfg) View {
	if uint16(cfg.Kind) >= svgSpinnerCount {
		cfg.Kind = 0
	}
	if !cfg.Color.IsSet() {
		cfg.Color = guiTheme.TextStyleDef.Color
	}
	width := cfg.Width
	height := cfg.Height
	if width <= 0 && height <= 0 {
		width = 48
		height = 48
	}
	return Svg(SvgCfg{
		ID:      cfg.ID,
		SvgData: svgSpinnerData[cfg.Kind],
		Width:   width,
		Height:  height,
		Color:   cfg.Color,
		Sizing:  cfg.Sizing,
		Padding: cfg.Padding,
		OnClick: cfg.OnClick,
		A11YCfg: cfg.A11YCfg,
	})
}

// SvgSpinnerName returns the asset basename for a given kind
// (e.g. "90-ring"). Useful for debugging and gallery labels.
func SvgSpinnerName(k SvgSpinnerKind) string {
	if uint16(k) >= svgSpinnerCount {
		return ""
	}
	return svgSpinnerName[k]
}

// SvgSpinnerCount returns the number of built-in spinner kinds.
// exportaudit:keep — collides with the svgSpinnerCount const
func SvgSpinnerCount() int { return svgSpinnerCount }
