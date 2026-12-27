package gui

import "errors"

// ColorOverrides specifies which colors to update across all widget
// styles. A zero Color means "keep existing" (Color carries its own
// set flag), so an explicit fully-transparent override stays
// honorable. See WithColors for how derived slots follow.
//
// exportaudit:keep — public recolor surface (WithColors); consumers
// land with the next release.
type ColorOverrides struct {
	ColorBackground  Color
	ColorPanel       Color
	ColorInterior    Color
	ColorHover       Color
	ColorFocus       Color
	ColorActive      Color
	ColorBorder      Color
	ColorBorderFocus Color
	ColorSeparator   Color
	ColorSelect      Color
	// ColorTextOnSelect is the text drawn over ColorSelect fills.
	// Unset keeps the theme's current value.
	ColorTextOnSelect Color

	// Accent ramp. ColorAccent is the single accent decision; the
	// hover, pressed, subtle and text-on slots derive from it exactly
	// as in ThemeMaker unless explicitly overridden here.
	ColorAccent        Color
	ColorAccentHover   Color
	ColorAccentPressed Color
	ColorAccentSubtle  Color
	ColorTextOnAccent  Color

	// Semantic colors and their subtle washes, painted by the toast,
	// badge and danger-button styles.
	ColorSuccess       Color
	ColorWarning       Color
	ColorError         Color
	ColorSuccessSubtle Color
	ColorWarningSubtle Color
	ColorErrorSubtle   Color
}

func colorOr(override, fallback Color) Color {
	if override.IsSet() {
		return override
	}
	return fallback
}

// separatorFor is the separator color a theme gets when it states none: the
// border color. A theme with no border either gets transparent, which paints
// the same as no color and keeps Theme.ColorSeparator set (issue #1432).
func separatorFor(border Color) Color {
	return colorOr(border, ColorTransparent)
}

// accentShift moves c by delta on the lightness axis, the same
// absolute-L step ThemeMaker builds the accent and danger ramps with.
func accentShift(c Color, delta float32) Color {
	return oklchShift(c, delta)
}

// textOnFor returns the foreground paired with an accent fill: white
// under the 0.45 luminance threshold, black above it — the same rule
// ThemeMaker uses.
func textOnFor(c Color) Color {
	if srgbLuminance(c) < 0.45 {
		return White
	}
	return RGB(0, 0, 0)
}

// controlEdgeFor is the edge color of an off checkbox, radio or
// switch, and of the slider's track and thumb. The shared hairline
// border is kept faint on purpose: around a panel or a field, the
// fill already shows the shape. An off
// checkbox has no fill of its own, so its edge is all that shows
// there is a control, and the hairline sat near 1.2:1 on light
// presets. The edge keeps the border's hue and moves on lightness
// until it reads at 3:1 on the page and on a panel (WCAG 1.4.11). An
// unset surface is left out, as for the text roles.
//
// The dark presets give the border as white at a low alpha, so it
// lays the same tint over any surface. Moving its lightness cannot
// help there: the alpha caps the contrast. The alpha is raised first,
// which keeps the tint; lightness moves only if a full alpha is still
// short.
func controlEdgeFor(border, bg, panel Color) Color {
	return edgeReadable(border, contrastNonText, bg, panel)
}

// controlEdgeActiveFor is the edge under the pointer, for the controls
// that paint hover on their edge: the radio ring (hover and press) and
// the slider track. The hover and click fills sit near 1.05:1 on the
// page, so as an edge they made the control vanish as the pointer
// reached it. This takes the edge to body-text contrast instead: it
// darkens (or, on dark themes, brightens) under the pointer.
func controlEdgeActiveFor(edge, bg, panel Color) Color {
	return edgeReadable(edge, contrastText, bg, panel)
}

// edgeReadable is c brought to minRatio on the page surfaces: alpha
// first, then lightness. See controlEdgeFor.
func edgeReadable(c Color, minRatio float64, bg, panel Color) Color {
	s, n := contrastSurfaceColors(onPage, bg, panel, Color{})
	edge := readableAlpha(c, minRatio, s[:n]...)
	return readableOn(edge, minRatio, s[:n]...)
}

// radioUnselect is the off-state fill of a radio. With a border the
// well takes the panel color, like Checkbox. With no border it takes
// the active color, so the radio stays visible on a panel.
func radioUnselect(sizeBorder float32, panel, active Color) Color {
	if sizeBorder > 0 {
		return panel
	}
	return active
}

// WithColors returns a new Theme with the specified colors updated
// across all widget styles.
//
// An explicitly set override always wins; an unset one keeps the
// theme's current value. Derived slots follow their parent while the
// two still agree and stay put once forked: overriding select alone
// moves the accent while accent and select match (the state every
// preset ships in), and overriding both sets them apart. The same
// rule carries border-focus with select, the separator with border,
// text-on-select with text-on-accent, and every subtle wash with its
// color.
//
// exportaudit:keep — public recolor surface; consumers land with the
// next release.
func (t Theme) WithColors(o ColorOverrides) Theme {
	// Select and accent are one decision while they agree: a lone
	// override moves both, stating both sets them apart.
	if t.ColorAccent.Eq(t.ColorSelect) {
		o.ColorSelect, o.ColorAccent =
			colorOr(o.ColorSelect, o.ColorAccent), colorOr(o.ColorAccent, o.ColorSelect)
	}
	return t.WithChanges(func(c *ThemeCfg) {
		c.releaseDerivedColors(&t)
		o.applyTo(c)
	})
}

// releaseDerivedColors unsets every stated color that equals what t
// derives anyway, so it follows its parent through a recolor.
func (c *ThemeCfg) releaseDerivedColors(t *Theme) {
	release := func(slot *Color, derived Color) {
		if *slot == derived {
			*slot = Color{}
		}
	}
	subtle := func(col Color) Color {
		return subtleFor(col, t.TextStyleDef.Color, t.ColorBackground)
	}
	release(&c.ColorAccentHover, accentShift(t.ColorAccent, oklchRampDelta))
	release(&c.ColorAccentPressed, accentShift(t.ColorAccent, -oklchRampDelta))
	release(&c.ColorAccentSubtle, subtle(t.ColorAccent))
	release(&c.ColorTextOnAccent, textOnFor(t.ColorAccent))
	release(&c.ColorTextOnSelect, t.ColorTextOnAccent)
	release(&c.ColorBorderFocus, t.ColorSelect)
	release(&c.ColorSuccessSubtle, subtle(t.ColorSuccess))
	release(&c.ColorWarningSubtle, subtle(t.ColorWarning))
	release(&c.ColorErrorSubtle, subtle(t.ColorError))
	// With no border, a derived separator is transparent, and so is one
	// the theme stated as transparent. Only the derived one may follow.
	if t.ColorBorder.IsSet() {
		release(&c.ColorSeparator, t.ColorBorder)
	}
}

// applyTo writes every set override into c.
func (o *ColorOverrides) applyTo(c *ThemeCfg) {
	set := func(dst *Color, src Color) { *dst = colorOr(src, *dst) }
	set(&c.ColorBackground, o.ColorBackground)
	set(&c.ColorPanel, o.ColorPanel)
	set(&c.ColorInterior, o.ColorInterior)
	set(&c.ColorHover, o.ColorHover)
	set(&c.ColorFocus, o.ColorFocus)
	set(&c.ColorActive, o.ColorActive)
	set(&c.ColorBorder, o.ColorBorder)
	set(&c.ColorBorderFocus, o.ColorBorderFocus)
	set(&c.ColorSeparator, o.ColorSeparator)
	set(&c.ColorSelect, o.ColorSelect)
	set(&c.ColorTextOnSelect, o.ColorTextOnSelect)
	set(&c.ColorAccent, o.ColorAccent)
	set(&c.ColorAccentHover, o.ColorAccentHover)
	set(&c.ColorAccentPressed, o.ColorAccentPressed)
	set(&c.ColorAccentSubtle, o.ColorAccentSubtle)
	set(&c.ColorTextOnAccent, o.ColorTextOnAccent)
	set(&c.ColorSuccess, o.ColorSuccess)
	set(&c.ColorWarning, o.ColorWarning)
	set(&c.ColorError, o.ColorError)
	set(&c.ColorSuccessSubtle, o.ColorSuccessSubtle)
	set(&c.ColorWarningSubtle, o.ColorWarningSubtle)
	set(&c.ColorErrorSubtle, o.ColorErrorSubtle)
}

// AdjustFontSize returns a new Theme with all font sizes adjusted by
// delta. The body size must land inside [minSize, maxSize] or the
// theme comes back unchanged with an error; the derived rungs are
// clamped individually at a floor of sizeTextFloor, which is a
// legibility limit and not the caller's range.
func (t Theme) AdjustFontSize(delta, minSize, maxSize float32) (Theme, error) {
	// The guard is >= 1, so say so: the old text read "> 0" and a
	// caller passing 0.5 got an error the message denied.
	if minSize < 1 {
		return t, errors.New("minSize must be >= 1")
	}
	// An inverted range accepted nothing, and said "out of range"
	// about the size rather than about the range.
	if maxSize < minSize {
		return t, errors.New("maxSize must be >= minSize")
	}
	newSize := t.Cfg.TextStyleDef.Size + delta
	if newSize < minSize || newSize > maxSize {
		return t, errors.New("new font size out of range")
	}
	return t.WithChanges(func(c *ThemeCfg) {
		// Tune before the body size moves: an unstated rung derives from
		// the body, so resolving after the bump would count delta twice.
		tuneTextLadder(c, delta)
		c.TextStyleDef.Size = newSize
	}), nil
}

// tuneTextLadder shifts a Cfg's six size rungs by delta, clamped at
// sizeTextFloor.
//
// It resolves the ladder first. ThemeMaker leaves the Cfg's SizeText*
// fields exactly as the caller wrote them — the resolved rungs land on
// the Theme, not back on the Cfg — so a theme built from a Cfg that
// states only TextStyleDef.Size still has six zeros here. Adding delta
// to those zeros put every rung on the floor: a one-step zoom took a
// 10/11/12/14/17/22 ladder to a flat 6.
func tuneTextLadder(cfg *ThemeCfg, delta float32) {
	ladder := resolveTextLadder(*cfg)
	cfg.SizeTextTiny = max(ladder.tiny+delta, sizeTextFloor)
	cfg.SizeTextXSmall = max(ladder.xSmall+delta, sizeTextFloor)
	cfg.SizeTextSmall = max(ladder.small+delta, sizeTextFloor)
	cfg.SizeTextMedium = max(ladder.medium+delta, sizeTextFloor)
	cfg.SizeTextLarge = max(ladder.large+delta, sizeTextFloor)
	cfg.SizeTextXLarge = max(ladder.xLarge+delta, sizeTextFloor)
}
