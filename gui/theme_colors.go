package gui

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

// scrollThumbFor is the scrollbar thumb color (issue #1718). The thumb is all
// that shows that a region scrolls, so it is held to the non-text floor (WCAG
// 1.4.11). A scrolling region can be the page, a panel or a field, so unlike
// controlEdgeFor the interior counts too: on dark presets it is the lightest
// of the three. The border gives the hue. A theme with no border starts from
// the active color.
func scrollThumbFor(border, active, bg, panel, interior Color) Color {
	var surfaces [3]Color
	n := 0
	for _, c := range [...]Color{bg, panel, interior} {
		// A bare ThemeCfg leaves surfaces unset. See contrastSurfaceColors.
		if c.IsSet() {
			surfaces[n] = c
			n++
		}
	}
	thumb := readableAlpha(colorOr(border, active), contrastNonText, surfaces[:n]...)
	return readableOn(thumb, contrastNonText, surfaces[:n]...)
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
