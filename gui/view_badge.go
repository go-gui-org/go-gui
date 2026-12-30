package gui

import "strconv"

// BadgeVariant selects the badge color preset.
type BadgeVariant uint8

// BadgeVariant values.
const (
	BadgeDefault BadgeVariant = iota
	BadgeInfo
	BadgeSuccess
	BadgeWarning
	BadgeError
)

// BadgeFill selects how a badge paints its color.
type BadgeFill uint8

// BadgeFill values.
const (
	// BadgeFillSolid fills the pill with the color. It is the zero value.
	BadgeFillSolid BadgeFill = iota
	// BadgeFillTinted fills the pill with a pale, opaque tint of the
	// color and draws the label in the color, adjusted to read on the
	// tint. It is the quiet form, for a badge in each row of a table.
	BadgeFillTinted
)

// BadgeCfg configures a Badge view.
type BadgeCfg struct {
	// TextStyle styles the label. Zero takes the theme default. An unset
	// text color is chosen to read on the fill.
	TextStyle TextStyle
	// Label is the text. A dot badge ignores it.
	Label string

	// Accessibility: the label is Label (after Max), or the locale's
	// "status" for a dot, when A11YLabel is empty.
	A11YCfg
	// Max caps a count. 0 is no cap. A Label of only digits that is more
	// than Max shows as "Max+". A Label with a non-digit after the digits
	// that pass Max is capped too, so use Max with a plain count. Any other
	// Label is shown as it is.
	Max int
	// Padding insets the label in the pill. Unset takes the theme
	// default. The pill's radius is half of the label's height with it.
	Padding Padding
	// DotSize is the dot badge's diameter. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	DotSize Opt[float32]
	// SizeBorder is the border width. Unset is no border. BorderThin
	// follows the theme, and is 0 in a borderless theme. A border adds to
	// the outer size of a labeled badge. A dot stays DotSize wide, and the
	// border draws inside it.
	SizeBorder Border

	// Color is the fill for BadgeDefault. A variant other than
	// BadgeDefault uses its own theme color and ignores Color.
	Color Color
	// ColorBorder is the border color. Unset takes the label color at a
	// low alpha, which includes a TextStyle.Color that you set. It has no
	// effect without SizeBorder. The border is decorative, and no contrast
	// floor applies to it.
	ColorBorder Color
	// Variant picks a theme color: Info, Success, Warning or Error.
	Variant BadgeVariant
	// Fill picks the solid or the tinted form. A status variant takes its
	// tint from the theme's Color*Subtle token. BadgeDefault takes it from
	// Color, and stays solid when Color is unset or fully transparent. A
	// dot is always solid. A TextStyle.Color that you set is not adjusted.
	Fill BadgeFill
	// Dot draws a small circle with no text, sized by DotSize.
	Dot bool
}

// Badge creates a badge view. Dot mode renders a fixed-size
// circle; labeled mode renders text inside a rounded row.
func Badge(cfg BadgeCfg) View {
	// A dot takes its name from the locale. Building it at layout
	// generation lets a view the app keeps follow a locale switch.
	if cfg.Dot {
		return deferCfg(cfg, badgeBuild)
	}
	return badgeBuild(nil, cfg)
}

func badgeBuild(_ *Window, cfg BadgeCfg) View {
	// A dot has no label, and a pale dot does not show.
	tinted := cfg.Fill == BadgeFillTinted && !cfg.Dot
	// Read before the default fill goes in: only a caller's own color
	// tints a BadgeDefault.
	ownColor := cfg.Color.IsSet() && cfg.Color.A > 0
	if !cfg.Color.IsSet() {
		cfg.Color = guiTheme.badgeStyle.Colors.Base
	}
	if !cfg.Padding.IsSet() {
		cfg.Padding = guiTheme.badgeStyle.Padding
	}
	style := guiTheme.badgeStyle
	// A caller with no text color gets the paired label for the
	// fill this badge actually paints. Full-zero still takes the
	// theme's whole style; a partial style keeps its fields and
	// only the color pairs, so Size:20 on an error fill stays 20
	// and readable.
	pairLabel := !cfg.TextStyle.Color.IsSet()
	if cfg.TextStyle == (TextStyle{}) {
		cfg.TextStyle = style.TextStyle
	}
	pad := cfg.Padding.Or(style.Padding)
	// Unset must become NoBorder: passed on unset, it takes the theme's
	// container border.
	if !cfg.SizeBorder.IsSet() {
		cfg.SizeBorder = NoBorder
	}
	border := max(cfg.SizeBorder.Or(0), 0)
	// The border is part of the outer height, so of the pill's radius.
	radius := (cfg.TextStyle.Size+pad.Top+pad.Bottom)/2 + border
	dotSize := cfg.DotSize.Get(style.dotSize)
	bg := cfg.Color
	var tint badgeTint
	switch cfg.Variant {
	case BadgeInfo:
		bg, tint = style.colorInfo, style.tintInfo
	case BadgeSuccess:
		bg, tint = style.ColorSuccess, style.tintSuccess
	case BadgeWarning:
		bg, tint = style.ColorWarning, style.tintWarning
	case BadgeError:
		bg, tint = style.ColorError, style.tintError
	default:
		if tinted && ownColor {
			// The caller's color is not known at theme build.
			solid := RGB(cfg.Color.R, cfg.Color.G, cfg.Color.B)
			tint = badgeTintFor(
				subtleFor(solid, guiTheme.TextStyleBody.Color, guiTheme.ColorBackground),
				solid, badgeTintBase(&guiTheme))
		}
	}
	// No tint means BadgeDefault without a color: it is already quiet.
	tinted = tinted && tint.fill.IsSet()
	if tinted {
		bg = tint.fill
	}
	if pairLabel && tinted {
		cfg.TextStyle.Color = tint.text
	} else if pairLabel {
		// The fill and the text on it are one decision (issue #373).
		// bg is whatever this badge actually paints — a variant color
		// or the caller's own — so the label pairs with that, not
		// with the neutral fill the theme resolved its label against.
		cfg.TextStyle.Color = textOnFor(bg)
	}
	// Resolved last, so the edge follows the label color that is painted.
	if border > 0 && !cfg.ColorBorder.IsSet() {
		cfg.ColorBorder = badgeEdgeFor(cfg.TextStyle.Color)
	}

	if cfg.Dot {
		sz := dotSize
		return Row(ContainerCfg{
			A11YRole: AccessRoleStaticText,
			A11YCfg: A11YCfg{
				A11YLabel:       a11yProseLabel(cfg.A11YLabel, CurrentLocale().StrStatus),
				A11YDescription: cfg.A11YDescription,
			},
			Color:       bg,
			ColorBorder: cfg.ColorBorder,
			SizeBorder:  cfg.SizeBorder,
			Radius:      RadiusPx(sz / 2),
			Width:       sz,
			Height:      sz,
			Sizing:      FixedFixed,
			Padding:     NoPadding,
		})
	}

	label := badgeLabel(cfg.Label, cfg.Max)
	return Row(ContainerCfg{
		A11YRole: AccessRoleStaticText,
		A11YCfg: A11YCfg{
			A11YLabel:       a11yProseLabel(cfg.A11YLabel, label),
			A11YDescription: cfg.A11YDescription,
		},
		Color:       bg,
		ColorBorder: cfg.ColorBorder,
		SizeBorder:  cfg.SizeBorder,
		Radius:      RadiusPx(radius),
		Sizing:      FitFit,
		Padding:     pad,
		HAlign:      HAlignCenter,
		VAlign:      VAlignMiddle,
		// A badge carries a count or a short tag it renders itself, so
		// the reserved descent below a cap-only label is what makes an
		// uncorrected badge read high in its pill (issue #346). The
		// label is measured, so "128" centres exactly and a tag with a
		// descender keeps metric centring instead of sinking.
		AmendLayout: OpticalCenterText,
		Content: []View{
			Text(TextCfg{
				Text:      label,
				TextStyle: cfg.TextStyle,
			}),
		},
	})
}

func badgeLabel(label string, maxVal int) string {
	if maxVal <= 0 || len(label) == 0 {
		return label
	}
	n := 0
	for _, c := range label {
		if c < '0' || c > '9' {
			return label
		}
		n = n*10 + int(c-'0')
		if n > maxVal {
			return strconv.Itoa(maxVal) + "+"
		}
	}
	return label
}
