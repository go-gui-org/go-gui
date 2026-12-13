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

// track resolves a derived slot: the explicit override wins; otherwise
// the slot tracks its parent while the two still agree, and stays put
// once forked. oldWant is the parent's old derivation, newWant the new
// one — so a slot the theme stated explicitly is never stomped by an
// unrelated override. The comparison includes the set flag, so an
// explicit transparent stays distinct from an unset zero value.
func track(cur, override, oldWant, newWant Color) Color {
	if override.IsSet() {
		return override
	}
	if cur == oldWant {
		return newWant
	}
	return cur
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
// color. Touched fields sync into Cfg, so a later rebuild
// (WithPadding, WithBorders, AdjustFontSize) keeps the overrides.
// Like every with*Style helper, the result carries a fresh id.
//
// exportaudit:keep — public recolor surface; consumers land with the
// next release.
func (t Theme) WithColors(o ColorOverrides) Theme {
	bg := colorOr(o.ColorBackground, t.ColorBackground)
	panel := colorOr(o.ColorPanel, t.ColorPanel)
	interior := colorOr(o.ColorInterior, t.ColorInterior)
	hover := colorOr(o.ColorHover, t.ColorHover)
	focus := colorOr(o.ColorFocus, t.ColorFocus)
	active := colorOr(o.ColorActive, t.ColorActive)
	border := colorOr(o.ColorBorder, t.ColorBorder)

	oldSel := t.ColorSelect
	oldAccent := t.ColorAccent
	oldBg := t.ColorBackground
	oldPanel := t.ColorPanel
	// A recolor never moves the body text color, so one local
	// serves both the before and after subtle washes: what flips
	// their polarity is the background moving under it.
	textColor := t.TextStyleDef.Color
	oldBorder := t.ColorBorder
	oldTextOnAccent := t.ColorTextOnAccent
	oldTextOnSelect := t.ColorTextOnSelect
	oldBorderFocus := t.ColorBorderFocus
	oldSeparator := t.ColorSeparator

	// Select and accent are one decision while they agree: a lone
	// override moves both, stating both sets them apart.
	sel := colorOr(o.ColorSelect, oldSel)
	accent := colorOr(o.ColorAccent, oldAccent)
	if !o.ColorAccent.IsSet() && o.ColorSelect.IsSet() && oldAccent.Eq(oldSel) {
		accent = sel
	}
	if !o.ColorSelect.IsSet() && o.ColorAccent.IsSet() && oldAccent.Eq(oldSel) {
		sel = accent
	}

	// Accent ramp, derived exactly as in ThemeMaker.
	accentHover := track(t.ColorAccentHover, o.ColorAccentHover,
		accentShift(oldAccent, oklchRampDelta), accentShift(accent, oklchRampDelta))
	accentPressed := track(t.ColorAccentPressed, o.ColorAccentPressed,
		accentShift(oldAccent, -oklchRampDelta), accentShift(accent, -oklchRampDelta))
	accentSubtle := track(t.ColorAccentSubtle, o.ColorAccentSubtle,
		subtleFor(oldAccent, textColor, oldBg),
		subtleFor(accent, textColor, bg))
	textOnAccent := track(oldTextOnAccent, o.ColorTextOnAccent,
		textOnFor(oldAccent), textOnFor(accent))

	// Slots that default to a sibling: follow while they agree.
	selText := track(t.ColorTextOnSelect, o.ColorTextOnSelect,
		oldTextOnAccent, textOnAccent)
	borderFocus := track(oldBorderFocus, o.ColorBorderFocus, oldSel, sel)
	// With no border, a derived separator is transparent, and so is one the
	// theme stated as transparent. Only the derived one may follow: an unset
	// oldWant matches no resolved separator.
	oldSeparatorWant := separatorFor(oldBorder)
	if !oldBorder.IsSet() && t.Cfg.ColorSeparator.IsSet() {
		oldSeparatorWant = Color{}
	}
	separator := track(oldSeparator, o.ColorSeparator,
		oldSeparatorWant, separatorFor(border))
	controlEdge := controlEdgeFor(border, bg, panel)
	edgeActive := controlEdgeActiveFor(controlEdge, bg, panel)

	// The toast and badge styles paint the semantic colors, and the
	// danger button derives its ramp from the error color.
	oldSuccess := t.ColorSuccess
	oldWarning := t.ColorWarning
	oldError := t.ColorError
	colorSuccess := colorOr(o.ColorSuccess, oldSuccess)
	colorWarning := colorOr(o.ColorWarning, oldWarning)
	colorError := colorOr(o.ColorError, oldError)
	successSubtle := track(t.ColorSuccessSubtle, o.ColorSuccessSubtle,
		subtleFor(oldSuccess, textColor, oldBg),
		subtleFor(colorSuccess, textColor, bg))
	warningSubtle := track(t.ColorWarningSubtle, o.ColorWarningSubtle,
		subtleFor(oldWarning, textColor, oldBg),
		subtleFor(colorWarning, textColor, bg))
	errorSubtle := track(t.ColorErrorSubtle, o.ColorErrorSubtle,
		subtleFor(oldError, textColor, oldBg),
		subtleFor(colorError, textColor, bg))

	// Named text roles are polarity-matched, not fixed (textRolesFor):
	// the same role means a different alpha over a dark ground than
	// over a light one. A background override can therefore flip the
	// whole ladder, and before this every quiet style kept the old
	// polarity's alpha — unreadable across a dark-to-light recolor.
	//
	// Derived twice and carried with track's rule: a role the theme
	// forked by hand (or stated through ThemeCfg.ColorText*) keeps its
	// value, one still sitting on its derivation follows.
	oldCfg := t.Cfg
	newCfg := oldCfg
	newCfg.ColorBackground = bg
	// The rungs are raised to their contrast floor against these
	// (issue #863), so a recolor of either moves them too.
	newCfg.ColorPanel = panel
	newCfg.ColorInterior = interior
	oldSecondary, oldLabel, oldDisabled, oldPlaceholder :=
		themeTextRoles(oldCfg, t.TextStyleDef, t.SizeTextXSmall)
	newSecondary, newLabel, newDisabled, newPlaceholder :=
		themeTextRoles(newCfg, t.TextStyleDef, t.SizeTextXSmall)
	trackStyle := func(cur, oldWant, newWant TextStyle) TextStyle {
		if cur == oldWant {
			return newWant
		}
		return cur
	}

	t.TextStyleSecondary = trackStyle(
		t.TextStyleSecondary, oldSecondary, newSecondary)
	t.TextStyleLabel = trackStyle(t.TextStyleLabel, oldLabel, newLabel)
	t.TextStyleDisabled = trackStyle(
		t.TextStyleDisabled, oldDisabled, newDisabled)
	t.TextStylePlaceholder = trackStyle(
		t.TextStylePlaceholder, oldPlaceholder, newPlaceholder)

	// Every style ThemeMaker builds from a role follows it here, or
	// the role moves and the widget drawing it does not.
	t.inputStyle.PlaceholderStyle = trackStyle(
		t.inputStyle.PlaceholderStyle, oldPlaceholder, newPlaceholder)
	t.datePickerStyle.ColorTextWeekend = track(
		t.datePickerStyle.ColorTextWeekend, Color{},
		oldSecondary.Color, newSecondary.Color)
	t.selectStyle.PlaceholderStyle = trackStyle(
		t.selectStyle.PlaceholderStyle, oldPlaceholder, newPlaceholder)
	t.comboboxStyle.PlaceholderStyle = trackStyle(
		t.comboboxStyle.PlaceholderStyle, oldPlaceholder, newPlaceholder)
	t.selectStyle.subheadingStyle = trackStyle(
		t.selectStyle.subheadingStyle, oldSecondary, newSecondary)
	t.listBoxStyle.subheadingStyle = trackStyle(
		t.listBoxStyle.subheadingStyle, oldSecondary, newSecondary)
	t.progressBarStyle.TextStyle = trackStyle(
		t.progressBarStyle.TextStyle, oldSecondary, newSecondary)
	t.commandPaletteStyle.detailStyle = trackStyle(
		t.commandPaletteStyle.detailStyle, oldSecondary, newSecondary)
	t.breadcrumbStyle.textStyleSeparator = trackStyle(
		t.breadcrumbStyle.textStyleSeparator, oldSecondary, newSecondary)
	t.breadcrumbStyle.textStyleDisabled = trackStyle(
		t.breadcrumbStyle.textStyleDisabled, oldDisabled, newDisabled)
	t.tabControlStyle.textStyleDisabled = trackStyle(
		t.tabControlStyle.textStyleDisabled, oldDisabled, newDisabled)
	t.segmentedStyle.textStyleDisabled = trackStyle(
		t.segmentedStyle.textStyleDisabled, oldDisabled, newDisabled)
	// The inspector's panel and wireframe colors stay deliberately
	// theme-independent (inspectorStyleFor); only its help text is
	// ordinary supporting text, so only that follows.
	t.inspectorStyle.colorTextHelp = track(
		t.inspectorStyle.colorTextHelp, Color{},
		oldSecondary.Color, newSecondary.Color)

	t.ColorBackground = bg
	t.ColorPanel = panel
	t.ColorInterior = interior
	t.ColorHover = hover
	t.ColorFocus = focus
	t.ColorActive = active
	t.ColorBorder = border
	t.ColorSelect = sel
	t.ColorBorderFocus = borderFocus
	t.ColorSeparator = separator
	t.ColorSuccess = colorSuccess
	t.ColorWarning = colorWarning
	t.ColorError = colorError
	t.ColorTextOnSelect = selText
	t.ColorAccent = accent
	t.ColorAccentHover = accentHover
	t.ColorAccentPressed = accentPressed
	t.ColorAccentSubtle = accentSubtle
	t.ColorTextOnAccent = textOnAccent
	t.ColorSuccessSubtle = successSubtle
	t.ColorWarningSubtle = warningSubtle
	t.ColorErrorSubtle = errorSubtle
	// The status and link text roles follow their source color, and
	// the surfaces their readable lightness is solved against, while
	// they still sit on their derivation (issues #861, #863). No
	// override slot: a role the app forked by hand keeps its color even
	// when the source color is stated.
	trackStatus := func(cur, oldC, newC Color) Color {
		return track(cur, Color{},
			readableOnPage(oldC, oldBg, oldPanel),
			readableOnPage(newC, bg, panel))
	}
	t.TextStyleError.Color = trackStatus(
		t.TextStyleError.Color, oldError, colorError)
	t.TextStyleSuccess.Color = trackStatus(
		t.TextStyleSuccess.Color, oldSuccess, colorSuccess)
	t.TextStyleWarning.Color = trackStatus(
		t.TextStyleWarning.Color, oldWarning, colorWarning)
	t.TextStyleLink.Color = trackStatus(
		t.TextStyleLink.Color, oldSel, sel)

	t.buttonStyle.Colors.Base = interior
	t.buttonStyle.Colors.Hover = hover
	t.buttonStyle.Colors.Focus = active
	t.buttonStyle.Colors.Click = focus
	t.buttonStyle.Colors.Border = border
	t.buttonStyle.Colors.BorderFocus = borderFocus

	t.inputStyle.Colors.Base = interior
	t.inputStyle.Colors.Hover = hover
	t.inputStyle.Colors.Focus = interior
	t.inputStyle.Colors.Click = active
	t.inputStyle.Colors.Border = border
	t.inputStyle.Colors.BorderFocus = borderFocus
	t.inputStyle.colorSpellError = colorError

	t.radioStyle.Colors.Base = panel
	t.radioStyle.Colors.Hover = edgeActive
	t.radioStyle.Colors.Focus = sel
	t.radioStyle.Colors.Click = edgeActive
	t.radioStyle.Colors.Border = controlEdge
	t.radioStyle.Colors.BorderFocus = borderFocus
	t.radioStyle.ColorSelect = sel
	t.radioStyle.colorUnselect = radioUnselect(
		t.radioStyle.SizeBorder, panel, active)
	t.radioStyle.colorDot = selText

	t.switchStyle.Colors.Base = panel
	t.switchStyle.Colors.Hover = hover
	t.switchStyle.Colors.Click = interior
	t.switchStyle.Colors.Focus = interior
	t.switchStyle.Colors.Border = controlEdge
	t.switchStyle.Colors.BorderFocus = borderFocus
	t.switchStyle.ColorSelect = sel
	t.switchStyle.colorUnselect = controlEdge

	t.toggleStyle.Colors.Base = panel
	t.toggleStyle.Colors.Hover = hover
	t.toggleStyle.Colors.Click = interior
	t.toggleStyle.Colors.Focus = interior
	t.toggleStyle.ColorSelect = interior
	t.toggleStyle.Colors.Border = controlEdge
	t.toggleStyle.Colors.BorderFocus = borderFocus

	t.selectStyle.Colors.Base = interior
	t.selectStyle.Colors.Hover = hover
	t.selectStyle.Colors.Focus = focus
	t.selectStyle.Colors.Click = active
	t.selectStyle.Colors.Border = border
	t.selectStyle.Colors.BorderFocus = borderFocus
	t.selectStyle.ColorSelect = sel
	t.selectStyle.ColorSelectSubtle = accentSubtle

	t.listBoxStyle.Colors.Base = interior
	t.listBoxStyle.Colors.Hover = hover
	t.listBoxStyle.Colors.Selected = accentSubtle
	t.listBoxStyle.Colors.Border = border
	t.listBoxStyle.Colors.BorderFocus = borderFocus
	t.listBoxStyle.ColorSelect = sel

	t.treeStyle.Colors.Hover = hover
	t.treeStyle.Colors.Focus = focus
	// No ColorBorder: ThemeMaker gives the tree a transparent border
	// whatever the theme's border color is, and painting one here
	// made a recolor add an outline the theme never asked for.

	t.ScrollbarStyle.colorThumb = active
	t.rectangleStyle.ColorBorder = border

	t.buttonStylePrimary.Colors.Base = accent
	t.buttonStylePrimary.Colors.Hover = accentHover
	t.buttonStylePrimary.Colors.Click = accentPressed
	t.buttonStylePrimary.Colors.Focus = accent
	t.buttonStylePrimary.Colors.Border = accent
	t.buttonStylePrimary.Colors.BorderFocus = borderFocus

	// Ghost drops fill and border, but keeps the base button's
	// pressed color and focus ring (deriveButtonStyles).
	t.buttonStyleGhost.Colors.Hover = hover
	t.buttonStyleGhost.Colors.Click = focus
	t.buttonStyleGhost.Colors.BorderFocus = borderFocus

	errorHover := accentShift(colorError, oklchRampDelta)
	errorPressed := accentShift(colorError, -oklchRampDelta)
	t.buttonStyleDanger.Colors.Base = colorError
	t.buttonStyleDanger.Colors.Hover = errorHover
	t.buttonStyleDanger.Colors.Click = errorPressed
	t.buttonStyleDanger.Colors.Focus = colorError
	t.buttonStyleDanger.Colors.Border = colorError
	t.buttonStyleDanger.Colors.BorderFocus = borderFocus

	t.dialogStyle.Colors.Base = panel
	t.dialogStyle.Colors.Border = border
	t.dialogStyle.Colors.BorderFocus = borderFocus

	t.toastStyle.Colors.Base = panel
	t.toastStyle.Colors.Border = border
	t.toastStyle.colorInfo = sel
	t.toastStyle.ColorSuccess = colorSuccess
	t.toastStyle.ColorWarning = colorWarning
	t.toastStyle.ColorError = colorError

	t.tooltipStyle.Colors.Base = interior
	t.tooltipStyle.Colors.Border = border

	// The neutral badge fill moves with ColorActive, and its label is
	// the paired foreground (issue #373), so the label follows.
	t.badgeStyle.TextStyle.Color = track(
		t.badgeStyle.TextStyle.Color, Color{},
		textOnFor(t.badgeStyle.Colors.Base), textOnFor(active))
	t.badgeStyle.Colors.Base = active
	t.badgeStyle.colorInfo = sel
	t.badgeStyle.ColorSuccess = colorSuccess
	t.badgeStyle.ColorWarning = colorWarning
	t.badgeStyle.ColorError = colorError

	t.expandPanelStyle.Colors.Base = panel
	t.expandPanelStyle.Colors.Hover = hover
	t.expandPanelStyle.Colors.Click = active
	t.expandPanelStyle.Colors.Border = border
	t.expandPanelStyle.Colors.BorderFocus = borderFocus

	t.progressBarStyle.Colors.Base = interior
	t.progressBarStyle.colorBar = sel
	t.progressBarStyle.Colors.Border = border
	t.progressBarStyle.textBackground = ColorTransparent

	t.sliderStyle.Colors.Base = interior
	t.sliderStyle.Colors.Click = active
	t.sliderStyle.colorThumb = panel
	t.sliderStyle.colorLeft = sel
	t.sliderStyle.Colors.Focus = sel
	t.sliderStyle.Colors.Hover = edgeActive
	t.sliderStyle.Colors.Border = controlEdge
	t.sliderStyle.Colors.BorderFocus = borderFocus

	// Field-fill track, accent pill: the same roles as
	// segmentedControlStyleFor.
	t.segmentedStyle.colors.Base = interior
	t.segmentedStyle.colors.Border = border
	t.segmentedStyle.colors.BorderFocus = borderFocus
	t.segmentedStyle.colorsSegment.Hover = hover
	t.segmentedStyle.colorsSegment.Click = active
	t.segmentedStyle.colorsSegment.Selected = sel
	t.segmentedStyle.colorDivider = border

	t.tabControlStyle.Colors.Base = panel
	t.tabControlStyle.Colors.Border = border
	t.tabControlStyle.colorContent = panel
	t.tabControlStyle.colorContentBorder = border
	t.tabControlStyle.ColorsTab.Base = interior
	t.tabControlStyle.ColorsTab.Hover = hover
	t.tabControlStyle.ColorsTab.Focus = focus
	t.tabControlStyle.ColorsTab.Click = active
	t.tabControlStyle.ColorsTab.Selected = sel
	// Pre-dimmed: an explicit Disabled replaces the render dim (#741).
	t.tabControlStyle.ColorsTab.Disabled = dimAlpha(panel)
	t.tabControlStyle.ColorsTab.Border = border
	t.tabControlStyle.ColorsTab.BorderFocus = borderFocus
	// The selected tab fills with the select color, so its label is
	// the paired foreground (issue #373). Without this a light accent
	// kept a white label on it.
	t.tabControlStyle.textStyleSelected = trackStyle(
		t.tabControlStyle.textStyleSelected,
		textOnFill(t.TextStyleTitleSmall, true, oldTextOnSelect),
		textOnFill(t.TextStyleTitleSmall, true, selText))
	t.segmentedStyle.textStyleSelected = trackStyle(
		t.segmentedStyle.textStyleSelected,
		textOnFill(t.TextStyleDef, true, oldTextOnSelect),
		textOnFill(t.TextStyleDef, true, selText))

	t.breadcrumbStyle.ColorsCrumb.Hover = hover
	t.breadcrumbStyle.ColorsCrumb.Click = active
	t.breadcrumbStyle.colorContent = panel
	t.breadcrumbStyle.colorContentBorder = border

	t.splitterStyle.ColorsHandle.Base = interior
	t.splitterStyle.ColorsHandle.Hover = hover
	t.splitterStyle.ColorsHandle.Click = active
	t.splitterStyle.ColorsHandle.Border = border
	t.splitterStyle.colorGrip = sel
	t.splitterStyle.ColorsButton.Base = interior
	t.splitterStyle.ColorsButton.Hover = hover
	t.splitterStyle.ColorsButton.Click = active
	t.splitterStyle.ColorsButton.Focus = hover

	t.tableStyle.Colors.Border = border
	t.tableStyle.Colors.BorderFocus = borderFocus
	t.tableStyle.ColorSelect = sel
	t.tableStyle.Colors.Hover = hover
	t.tableStyle.Colors.Focus = hover
	t.tableStyle.Colors.Selected = accentSubtle

	t.comboboxStyle.Colors.Base = interior
	t.comboboxStyle.Colors.Hover = hover
	t.comboboxStyle.Colors.Focus = interior
	t.comboboxStyle.Colors.Border = border
	t.comboboxStyle.Colors.BorderFocus = borderFocus
	t.comboboxStyle.ColorHighlight = sel
	t.comboboxStyle.ColorHighlightSubtle = accentSubtle

	t.commandPaletteStyle.Colors.Base = panel
	t.commandPaletteStyle.Colors.Border = border
	t.commandPaletteStyle.ColorHighlight = sel
	t.commandPaletteStyle.ColorHighlightSubtle = accentSubtle

	t.menubarStyle.Colors.Base = interior
	t.menubarStyle.Colors.Hover = hover
	t.menubarStyle.Colors.Focus = focus
	t.menubarStyle.Colors.Border = border
	t.menubarStyle.Colors.BorderFocus = borderFocus
	t.menubarStyle.ColorSelect = sel
	t.menubarStyle.ColorTextOnSelect = selText

	t.datePickerStyle.Colors.Base = interior
	t.datePickerStyle.Colors.Hover = hover
	t.datePickerStyle.Colors.Focus = focus
	t.datePickerStyle.Colors.Click = active
	t.datePickerStyle.Colors.Border = border
	t.datePickerStyle.Colors.BorderFocus = borderFocus
	t.datePickerStyle.ColorSelect = sel
	t.datePickerStyle.ColorTextOnSelect = selText

	t.colorPickerStyle.Colors.Base = interior
	t.colorPickerStyle.Colors.Border = border
	t.colorPickerStyle.Colors.BorderFocus = borderFocus

	t.dataGridStyle.ColorBackground = interior
	t.dataGridStyle.ColorsHeader.Base = panel
	t.dataGridStyle.ColorsHeader.Hover = hover
	t.dataGridStyle.ColorFilter = interior
	t.dataGridStyle.ColorQuickFilter = panel
	t.dataGridStyle.ColorsRow.Hover = hover
	t.dataGridStyle.ColorsRow.Selected = accentSubtle
	t.dataGridStyle.ColorsRow.Border = border

	t.separatorStyle.Colors.Base = separator

	t.skeletonStyle.Colors.Base = interior
	// The shimmer is the fill lifted a fixed amount on a dark
	// ground and dropped on a light one — same derivation
	// ThemeMaker uses. A fixed lighten clamps to identical on a
	// white interior, which hid the animation on light themes.
	t.skeletonStyle.ColorHighlight = skeletonHighlight(interior)

	// Keep Cfg in sync so a later rebuild from the configuration
	// (WithPadding, WithBorders, AdjustFontSize) does not drop the
	// overrides. Only set fields sync; an unset override leaves both
	// the styles and the configuration alone. A stripped theme tunes
	// its restore point the same way, so strip, recolor, restore
	// keeps the recolor.
	// applyTo writes every set override into a configuration. Both the
	// live Cfg and the restore point take the same pass, so a stripped
	// theme's restore, restore-after-recolor and recolor-after-strip
	// all land on the same colors.
	applyTo := func(cfg *ThemeCfg) {
		syncColor := func(dst *Color, src Color) {
			if src.IsSet() {
				*dst = src
			}
		}
		syncColor(&cfg.ColorBackground, o.ColorBackground)
		syncColor(&cfg.ColorPanel, o.ColorPanel)
		syncColor(&cfg.ColorInterior, o.ColorInterior)
		syncColor(&cfg.ColorHover, o.ColorHover)
		syncColor(&cfg.ColorFocus, o.ColorFocus)
		syncColor(&cfg.ColorActive, o.ColorActive)
		syncColor(&cfg.ColorBorder, o.ColorBorder)
		syncColor(&cfg.ColorBorderFocus, o.ColorBorderFocus)
		syncColor(&cfg.ColorSeparator, o.ColorSeparator)
		syncColor(&cfg.ColorSelect, o.ColorSelect)
		syncColor(&cfg.ColorTextOnSelect, o.ColorTextOnSelect)
		syncColor(&cfg.ColorAccent, o.ColorAccent)
		syncColor(&cfg.ColorAccentHover, o.ColorAccentHover)
		syncColor(&cfg.ColorAccentPressed, o.ColorAccentPressed)
		syncColor(&cfg.ColorAccentSubtle, o.ColorAccentSubtle)
		syncColor(&cfg.ColorTextOnAccent, o.ColorTextOnAccent)
		syncColor(&cfg.ColorSuccess, o.ColorSuccess)
		syncColor(&cfg.ColorWarning, o.ColorWarning)
		syncColor(&cfg.ColorError, o.ColorError)
		syncColor(&cfg.ColorSuccessSubtle, o.ColorSuccessSubtle)
		syncColor(&cfg.ColorWarningSubtle, o.ColorWarningSubtle)
		syncColor(&cfg.ColorErrorSubtle, o.ColorErrorSubtle)
	}
	applyTo(&t.Cfg)
	if t.restoreCfg != nil {
		dup := *t.restoreCfg
		applyTo(&dup)
		t.restoreCfg = &dup
	}

	t.id = nextThemeID()
	return t
}

// AdjustFontSize returns a new Theme with all font sizes adjusted by
// delta. The body size must land inside [minSize, maxSize] or the
// theme comes back unchanged with an error; the derived rungs are
// clamped individually at a floor of sizeTextFloor, which is a
// legibility limit and not the caller's range. A stripped theme keeps
// its restore point, tuned by the same delta, so a later
// WithPadding(true) restores with the tune kept.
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
	cfg := t.Cfg
	newSize := cfg.TextStyleDef.Size + delta
	if newSize < minSize || newSize > maxSize {
		return t, errors.New("new font size out of range")
	}
	// Tune before the body size moves: an unstated rung derives from
	// the body, so resolving after the bump would count delta twice.
	tuneTextLadder(&cfg, delta)
	cfg.TextStyleDef.Size = newSize
	out := ThemeMaker(cfg)
	out.ext = t.ext
	applyWidgetPatches(&out)
	if t.restoreCfg != nil {
		dup := *t.restoreCfg
		tuneTextLadder(&dup, delta)
		dup.TextStyleDef.Size += delta
		out.restoreCfg = &dup
	}
	return out, nil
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
