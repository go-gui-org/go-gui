package gui

import (
	"cmp"
	"time"

	"github.com/go-gui-org/go-glyph"
)

// skeletonHighlight returns the shimmer band color for a skeleton
// fill: the fill lifted on a dark ground, dropped on a light one.
// A fixed lighten clamps to identical on a white interior, which is
// why the shimmer vanished on every light preset. The step keeps
// the dark value, so dark themes render as before.
func skeletonHighlight(interior Color) Color {
	if srgbLuminance(interior) >= 0.5 {
		return interior.Sub(RGBA(20, 20, 20, 0))
	}
	return interior.Add(RGBA(20, 20, 20, 0))
}

// ThemeMaker builds a full Theme from a ThemeCfg.
func ThemeMaker(cfg ThemeCfg) Theme {
	cfg.fillSteps()
	cfg.fillWidgetDefaults()
	// The theme keeps copies of what the app's text style points at, as
	// isolateThemeShadows does below for the shadows.
	isolateTextStyle(&cfg.TextStyleDef)
	cfg.TextStyleDef.Size = finitePositiveOr(cfg.TextStyleDef.Size, sizeTextMedium)
	ts := cfg.TextStyleDef

	// The base of each size is the medium step (theme_steps.go).
	ladder := cfg.textLadder()
	padSmall, padLarge := cfg.paddingSteps()
	radSmall, radLarge := cfg.radiusSteps()
	gapStepTight, gapStepSmall, gapStepLarge := cfg.spacingSteps()

	// Icon family for every theme-driven icon style. A ThemeCfg built
	// from scratch (not via baseCfg) leaves this empty, so fall back to
	// the bundled font rather than render icons in the default family.
	iconFamily := cmp.Or(cfg.IconFontFamily, IconFontName)

	// Accent ramp (visual-refresh §4.3). One decision with a fallback
	// chain: ColorAccent, else ColorSelect (a platform or taste theme
	// keeps its native select as its accent), else the legacy select
	// value, so a theme that states neither renders as before. Every
	// unset slot derives from the accent; an explicit slot always
	// wins.
	accent := cfg.ColorAccent
	switch {
	case accent.IsSet():
	case cfg.ColorSelect.IsSet():
		accent = cfg.ColorSelect
	default:
		accent = colorSelectDark
	}
	// The selection fill defaults to the accent, so selection and
	// accent stay one decision by default and two when a theme needs
	// them apart.
	colorSelect := cfg.ColorSelect
	if !colorSelect.IsSet() {
		colorSelect = accent
	}

	// OKLCH offsets are absolute on L, not relative: a relative step
	// collapses to nothing on a dark accent and overshoots on a light
	// one. Clamped to [0,1]; the derivation is pinned against the
	// spec table by TestThemeMakerAccentRamp.
	accentHover := cfg.ColorAccentHover
	if !accentHover.IsSet() {
		accentHover = accentShift(accent, oklchRampDelta)
	}
	accentPressed := cfg.ColorAccentPressed
	if !accentPressed.IsSet() {
		accentPressed = accentShift(accent, -oklchRampDelta)
	}
	accentSubtle := cfg.ColorAccentSubtle
	if !accentSubtle.IsSet() {
		accentSubtle = subtleFor(accent, ts.Color, cfg.ColorBackground)
	}
	// Text on the accent: white under the 0.45 luminance threshold,
	// not the midpoint — white on a mid-blue reads better than black
	// at the same luminance.
	textOnAccent := cfg.ColorTextOnAccent
	if !textOnAccent.IsSet() {
		if srgbLuminance(accent) < 0.45 {
			textOnAccent = White
		} else {
			textOnAccent = RGB(0, 0, 0)
		}
	}

	// Semantic colors (visual-refresh §4.4). Filled on the Cfg by the
	// presets; unset falls back to the values the toast/badge styles
	// historically painted, so a theme that never stated them renders
	// as before.
	colorSuccess := cfg.ColorSuccess
	if !colorSuccess.IsSet() {
		colorSuccess = RGBA(46, 160, 67, 255)
	}
	colorWarning := cfg.ColorWarning
	if !colorWarning.IsSet() {
		colorWarning = RGBA(210, 153, 34, 255)
	}
	colorError := cfg.ColorError
	if !colorError.IsSet() {
		colorError = RGBA(218, 54, 51, 255)
	}
	successSubtle := cfg.ColorSuccessSubtle
	if !successSubtle.IsSet() {
		successSubtle = subtleFor(colorSuccess, ts.Color, cfg.ColorBackground)
	}
	warningSubtle := cfg.ColorWarningSubtle
	if !warningSubtle.IsSet() {
		warningSubtle = subtleFor(colorWarning, ts.Color, cfg.ColorBackground)
	}
	errorSubtle := cfg.ColorErrorSubtle
	if !errorSubtle.IsSet() {
		errorSubtle = subtleFor(colorError, ts.Color, cfg.ColorBackground)
	}

	// Off checkbox, radio, switch and the slider: see controlEdgeFor.
	controlEdge := controlEdgeFor(cfg.ColorBorder, cfg.ColorBackground, cfg.ColorPanel)
	edgeActive := controlEdgeActiveFor(controlEdge, cfg.ColorBackground, cfg.ColorPanel)
	scrollThumb := scrollThumbFor(cfg.ColorBorder, cfg.ColorActive,
		cfg.ColorBackground, cfg.ColorPanel, cfg.ColorInterior)

	borderFocus := cfg.ColorBorderFocus
	// Unset means "not specified" (Color carries its own set flag),
	// so an explicit fully-transparent focus border stays honorable
	// instead of falling back to the select color.
	if !borderFocus.IsSet() {
		borderFocus = colorSelect
	}

	// Text drawn over the select fill. The fill and the text on it
	// are one decision (issue #373); unset resolves to the
	// accent-paired foreground — white on a dark accent, black on a
	// light one — so the full-accent fills (menus, the selected tab,
	// the slider fill, the progress bar) stay readable on any
	// polarity. This is the same rule as ColorTextOnAccent, which is
	// what the pairing would have been anyway (visual-refresh §4.3;
	// the old body-color default made a light theme draw near-black
	// text on its blue accent).
	colorTextOnSelect := cfg.ColorTextOnSelect
	if !colorTextOnSelect.IsSet() {
		colorTextOnSelect = textOnAccent
	}

	// Separator role: a divider is an edge, and reusing ColorBorder
	// would couple the two forever. Unset falls back to the border
	// color so existing themes keep their look without restating it.
	colorSeparator := colorOr(cfg.ColorSeparator, separatorFor(cfg.ColorBorder))
	sizeSeparator := cfg.SizeSeparator
	if sizeSeparator == 0 {
		sizeSeparator = 1
	}

	// Field inset: the padding a text-bearing form control puts
	// around its text. One value, so an Input and a Select in the same
	// row share a height (issue #335, audit section 7). Button inset:
	// the same for every button variant (issue #850).
	fieldPad, buttonPad := paddingField, paddingButton
	if cfg.Input.Padding.IsSet() {
		fieldPad = shapePadding(cfg.Input.Padding)
	}
	if cfg.Button.Padding.IsSet() {
		buttonPad = shapePadding(cfg.Button.Padding)
	}

	// Elevation and focus pointers are per-theme values; isolate the
	// local cfg so the styles and the stored theme.Cfg share copies
	// nothing else can write through.
	isolateThemeShadows(&cfg)

	// Named text roles. Every de-emphasized style below draws from
	// these rather than restating an alpha (issue #335).
	textSecondary, textLabel, textDisabled, textPlaceholder :=
		themeTextRoles(cfg, ts, ladder.xSmall)

	buttonBase, buttonPrimary, buttonGhost, buttonDanger :=
		deriveButtonStyles(cfg, buttonPad, accent, accentHover,
			accentPressed, colorError, borderFocus)

	theme := Theme{
		Cfg:                  cfg,
		Name:                 cfg.Name,
		focusRing:            cfg.FocusRing,
		TextStyleSecondary:   textSecondary,
		TextStyleLabel:       textLabel,
		TextStyleDisabled:    textDisabled,
		TextStylePlaceholder: textPlaceholder,
		ColorBackground:      cfg.ColorBackground,
		ColorPanel:           cfg.ColorPanel,
		ColorInterior:        cfg.ColorInterior,
		ColorHover:           cfg.ColorHover,
		ColorFocus:           cfg.ColorFocus,
		ColorActive:          cfg.ColorActive,
		ColorBorder:          cfg.ColorBorder,
		ColorSelect:          colorSelect,
		TitlebarDark:         cfg.TitlebarDark,
		ColorBorderFocus:     borderFocus,
		ColorSeparator:       colorSeparator,
		ColorSuccess:         colorSuccess,
		ColorWarning:         colorWarning,
		ColorError:           colorError,
		ColorTextOnSelect:    colorTextOnSelect,
		ColorAccent:          accent,
		ColorAccentHover:     accentHover,
		ColorAccentPressed:   accentPressed,
		ColorAccentSubtle:    accentSubtle,
		ColorTextOnAccent:    textOnAccent,
		ColorSuccessSubtle:   successSubtle,
		ColorWarningSubtle:   warningSubtle,
		ColorErrorSubtle:     errorSubtle,

		buttonStyle:        buttonBase,
		buttonStylePrimary: buttonPrimary,
		buttonStyleGhost:   buttonGhost,
		buttonStyleDanger:  buttonDanger,
		containerStyle: containerStyle{
			Color:       ColorTransparent,
			ColorBorder: ColorTransparent,
			Padding:     cfg.Padding,
			Radius:      cfg.Radius,
			Spacing:     cfg.Spacing,
			SizeBorder:  cfg.SizeBorder,
		},
		rectangleStyle: rectangleStyle{
			Color:       ColorTransparent,
			ColorBorder: cfg.ColorBorder,
			Radius:      cfg.Radius,
			SizeBorder:  cfg.SizeBorder,
		},
		TextStyleDef: ts,
		inputStyle: inputStyle{
			Colors: ColorSet{
				Base:        cfg.ColorInterior,
				Hover:       cfg.ColorHover,
				Click:       cfg.ColorActive,
				Focus:       cfg.ColorInterior,
				Border:      cfg.ColorBorder,
				BorderFocus: borderFocus,
			},
			Padding:          fieldPad,
			SizeBorder:       cfg.SizeBorder,
			Radius:           cfg.Radius,
			textStyleNormal:  ts,
			PlaceholderStyle: textPlaceholder,
			colorSpellError:  colorError,
		},
		ScrollbarStyle: ScrollbarStyle{
			Size:            cfg.SizeScrollbar,
			minThumbSize:    cfg.SizeScrollbarMin,
			colorThumb:      scrollThumb,
			ColorBackground: ColorTransparent,
			Radius:          radSmall,
			radiusThumb:     radSmall,
			GapEdge:         cfg.SizeScrollbarGap.Get(scrollbarGapEdge),
			GapEnd:          cfg.SizeScrollbarGapEnd.Get(scrollbarGapEnd),
		},
		radioStyle: radioStyle{
			Size: cfg.SizeRadio,
			Colors: ColorSet{
				Base:        cfg.ColorPanel,
				Hover:       edgeActive,
				Click:       edgeActive,
				Focus:       colorSelect,
				Border:      controlEdge,
				BorderFocus: borderFocus,
			},
			ColorSelect: colorSelect,
			// Panel fill, like Checkbox: the off state is an empty well.
			// ColorActive there read as a filled grey dot. A borderless
			// theme keeps ColorActive: with no ring, a panel-colored well
			// on a panel draws nothing.
			colorUnselect: radioUnselect(
				cfg.SizeBorder, cfg.ColorPanel, cfg.ColorActive),
			// The dot sits on the ColorSelect disc, so it takes the role
			// already contrast-matched to that fill.
			colorDot:        colorTextOnSelect,
			Padding:         PadAll(4),
			SizeBorder:      cfg.SizeBorder,
			textStyleNormal: ts,
			textStyleLabel:  ts,
		},
		switchStyle: switchStyle{
			sizeWidth:  cfg.SizeSwitchWidth,
			sizeHeight: cfg.SizeSwitchHeight,
			Colors: ColorSet{
				Base:        cfg.ColorPanel,
				Hover:       cfg.ColorHover,
				Click:       cfg.ColorInterior,
				Focus:       cfg.ColorInterior,
				Border:      controlEdge,
				BorderFocus: borderFocus,
			},
			ColorSelect:     colorSelect,
			colorUnselect:   controlEdge,
			Padding:         paddingThree,
			SizeBorder:      cfg.SizeBorder,
			Radius:          radiusLarge * 2,
			textStyleNormal: ts,
			textStyleLabel:  ts,
		},
		toggleStyle: toggleStyle{
			Colors: ColorSet{
				Base:        cfg.ColorPanel,
				Hover:       cfg.ColorHover,
				Click:       cfg.ColorInterior,
				Focus:       cfg.ColorInterior,
				Border:      controlEdge,
				BorderFocus: borderFocus,
			},
			ColorSelect: cfg.ColorInterior,
			// Symmetric: the check is centred on its ink (see
			// centerGlyphOnInk), so any padding asymmetry here is a
			// pure off-centre error, not a nudge that helps.
			Padding:         PadAll(1),
			Size:            ladder.medium + 4,
			SizeBorder:      cfg.SizeBorder,
			Radius:          cfg.Radius,
			textStyleNormal: ts,
			textStyleLabel:  ts,
		},
		selectStyle: selectStyle{
			Shadow: cfg.ShadowPopover,
			// One theme-stated floor, shared with Input and
			// Combobox; the old 75/200 pair was why a Select and
			// an Input in one row disagreed on width for a reason
			// neither the theme nor the caller stated. No ceiling:
			// a capped Select cannot fill the row a labelled field
			// can now ask for.
			MinWidth: cfg.SizeFieldMinWidth,
			MaxWidth: 0,
			Colors: ColorSet{
				Base:        cfg.ColorInterior,
				Hover:       cfg.ColorHover,
				Click:       cfg.ColorActive,
				Focus:       cfg.ColorFocus,
				Border:      cfg.ColorBorder,
				BorderFocus: borderFocus,
			},
			ColorSelect:       colorSelect,
			ColorSelectSubtle: accentSubtle,
			Padding:           fieldPad,
			SizeBorder:        cfg.SizeBorder,
			Radius:            cfg.Radius,
			textStyleNormal:   ts,
			subheadingStyle:   textSecondary, // hierarchy by color, body weight (style guide)
			PlaceholderStyle:  textPlaceholder,
		},
		listboxStyle: listboxStyle{
			Colors: ColorSet{
				Base:        cfg.ColorInterior,
				Hover:       cfg.ColorHover,
				Selected:    accentSubtle,
				Border:      cfg.ColorBorder,
				BorderFocus: borderFocus,
			},
			ColorSelect:     colorSelect,
			Padding:         cfg.Padding,
			SizeBorder:      cfg.SizeBorder,
			Radius:          cfg.Radius,
			textStyleNormal: ts,
			subheadingStyle: textSecondary, // hierarchy by color, body weight (style guide)
		},
		treeStyle: treeStyle{
			Colors: ColorSet{
				Base:   ColorTransparent,
				Hover:  cfg.ColorHover,
				Focus:  cfg.ColorFocus,
				Border: ColorTransparent,
			},
			Padding:    PaddingNone,
			SizeBorder: cfg.SizeBorder,
			Radius:     cfg.Radius,
			TextStyle:  ts,
			textStyleIcon: TextStyle{
				Color:     ts.Color,
				Size:      ladder.small,
				Family:    iconFamily,
				glyphRole: true,
			},
			indent:  25,
			Spacing: 0,
		},
		dialogStyle: dialogStyle{
			Shadow: cfg.ShadowDialog,
			Colors: ColorSet{
				Base:        cfg.ColorPanel,
				Border:      cfg.ColorBorder,
				BorderFocus: borderFocus,
			},
			Padding:      padLarge,
			SizeBorder:   cfg.SizeBorder,
			Radius:       cfg.Radius,
			radiusBorder: cfg.Radius,
			AlignButtons: HAlignCenter,
			MinWidth:     200,
			MaxWidth:     300,
			// titleTextStyle is a heading role, assigned from the B2
			// rung below once the rungs exist. Seeding it here would
			// read the size before it is calculated.
			TextStyle: ts,
		},
		toastStyle: toastStyle{
			Shadow:       cfg.ShadowPopover,
			maxVisible:   5,
			Anchor:       resolveToastAnchor(cfg.ToastAnchor),
			Width:        260,
			margin:       16,
			Spacing:      cfg.Spacing,
			accentWidth:  4,
			Padding:      cfg.Padding.withSet(),
			Radius:       cfg.Radius,
			SizeBorder:   cfg.SizeBorder,
			Colors:       ColorSet{Base: cfg.ColorPanel, Border: cfg.ColorBorder},
			colorInfo:    colorSelect,
			ColorSuccess: colorSuccess,
			ColorWarning: colorWarning,
			ColorError:   colorError,
			TextStyle:    ts,
			// TitleStyle takes the B3 rung below, for the same reason
			// dialogStyle.titleTextStyle does.
		},
		tooltipStyle: tooltipStyle{
			Shadow:     cfg.ShadowPopover,
			Delay:      500 * time.Millisecond,
			Colors:     ColorSet{Base: cfg.ColorInterior, Border: cfg.ColorBorder},
			Padding:    padSmall,
			SizeBorder: cfg.SizeBorder,
			Radius:     radSmall,
			TextStyle:  ts,
			gap:        4,
		},
		badgeStyle: badgeStyle{
			Colors:       ColorSet{Base: cfg.ColorActive},
			colorInfo:    colorSelect,
			ColorSuccess: colorSuccess,
			ColorWarning: colorWarning,
			ColorError:   colorError,
			Padding:      NewPadding(2, 6, 2, 6),
			dotSize:      8,
		},
		expandPanelStyle: expandPanelStyleFor(cfg, borderFocus),
		progressBarStyle: progressBarStyle{
			Size:     cfg.SizeProgressBar,
			Colors:   ColorSet{Base: cfg.ColorInterior, Border: cfg.ColorBorder},
			colorBar: colorSelect,
			// The readout trails the bar unboxed (visual-refresh §8):
			// it no longer straddles fill and track, so it takes the
			// secondary role outright.
			textBackground: ColorTransparent,
			Padding:        PaddingNone,
			textPadding:    NewPadding(1, 4, 1, 4),
			Radius:         radSmall,
			TextShow:       true,
			TextStyle:      textSecondary,
		},
		skeletonStyle: skeletonStyle{
			Colors:         ColorSet{Base: cfg.ColorInterior},
			ColorHighlight: skeletonHighlight(cfg.ColorInterior),
			Radius:         radSmall,
		},
		separatorStyle: separatorStyle{
			Colors: ColorSet{Base: colorSeparator},
			Size:   sizeSeparator,
		},
		sliderStyle: sliderStyle{
			Size:      cfg.SizeSlider,
			ThumbSize: cfg.SizeSliderThumb,
			Colors: ColorSet{
				Base:        cfg.ColorInterior,
				Hover:       edgeActive,
				Click:       cfg.ColorActive,
				Focus:       colorSelect,
				Border:      controlEdge,
				BorderFocus: borderFocus,
			},
			colorThumb: cfg.ColorPanel,
			colorLeft:  colorSelect,
			Padding:    PaddingNone,
			SizeBorder: cfg.SizeBorder,
			Radius:     cfg.SizeSlider / 2,
		},
		segmentedStyle: segmentedControlStyleFor(
			cfg, ts, textDisabled, fieldPad, colorSelect, borderFocus),
		tabControlStyle: tabControlStyle{
			Colors:             ColorSet{Base: cfg.ColorPanel, Border: cfg.ColorBorder},
			ColorHeader:        ColorTransparent,
			colorHeaderBorder:  ColorTransparent,
			colorContent:       cfg.ColorPanel,
			colorContentBorder: cfg.ColorBorder,
			ColorsTab: ColorSet{
				Base:        cfg.ColorInterior,
				Hover:       cfg.ColorHover,
				Focus:       cfg.ColorFocus,
				Click:       cfg.ColorActive,
				Border:      cfg.ColorBorder,
				BorderFocus: borderFocus,
				Selected:    colorSelect,
				// A disabled tab has always painted the panel color
				// at the renderer's half alpha. An explicit Disabled
				// replaces that dim (#741), so the theme states the
				// dimmed color itself and the tab looks the same.
				Disabled: dimAlpha(cfg.ColorPanel),
			},
			Padding:           PaddingNone,
			PaddingHeader:     PaddingNone,
			paddingContent:    cfg.Padding.withSet(),
			paddingTab:        padSmall,
			SizeBorder:        cfg.SizeBorder,
			sizeTabBorder:     cfg.SizeBorder,
			Radius:            cfg.Radius,
			radiusHeader:      radSmall,
			radiusContent:     cfg.Radius,
			radiusTab:         radSmall,
			spacingHeader:     gapStepTight,
			TextStyle:         ts,
			textStyleSelected: ts,
			textStyleDisabled: textDisabled,
		},
		breadcrumbStyle: breadcrumbStyle{
			Separator:  "/",
			Colors:     ColorSet{Base: ColorTransparent, Border: ColorTransparent},
			colorTrail: ColorTransparent,
			ColorsCrumb: ColorSet{
				Base:     ColorTransparent,
				Hover:    cfg.ColorHover,
				Click:    cfg.ColorActive,
				Selected: ColorTransparent,
				Disabled: ColorTransparent,
			},
			colorContent:       cfg.ColorPanel,
			colorContentBorder: cfg.ColorBorder,
			Padding:            PaddingNone,
			paddingTrail:       padSmall,
			paddingCrumb:       NewPadding(2, 4, 2, 4),
			paddingContent:     cfg.Padding.withSet(),
			Radius:             cfg.Radius,
			radiusCrumb:        radSmall,
			radiusContent:      cfg.Radius,
			Spacing:            gapStepSmall,
			spacingTrail:       gapStepSmall,
			sizeContentBorder:  cfg.SizeBorder,
			TextStyle:          ts,
			textStyleSelected:  ts,
			textStyleDisabled:  textDisabled,
			textStyleSeparator: textSecondary,
		},
		splitterStyle: splitterStyle{
			HandleSize:    9,
			dragStep:      0.02,
			dragStepLarge: 0.10,
			ColorsHandle: ColorSet{
				Base:   cfg.ColorInterior,
				Hover:  cfg.ColorHover,
				Click:  cfg.ColorActive,
				Border: cfg.ColorBorder,
			},
			colorGrip: colorSelect,
			ColorsButton: ColorSet{
				Base:  cfg.ColorInterior,
				Hover: cfg.ColorHover,
				Click: cfg.ColorActive,
				Focus: cfg.ColorHover,
			},
			colorButtonIcon: ts.Color,
			SizeBorder:      cfg.SizeBorder,
			Radius:          radSmall,
			radiusBorder:    radSmall,
		},
		tableStyle: tableStyle{
			Colors: ColorSet{
				Hover:       cfg.ColorHover,
				Focus:       cfg.ColorHover,
				Selected:    accentSubtle,
				Border:      cfg.ColorBorder,
				BorderFocus: borderFocus,
			},
			ColorSelect:        colorSelect,
			cellPadding:        PaddingTwoFive,
			TextStyle:          ts,
			TextStyleHead:      ts,
			alignHead:          HAlignCenter,
			columnWidthDefault: 50,
			columnWidthMin:     20,
		},
		comboboxStyle: comboboxStyle{
			Shadow: cfg.ShadowPopover,
			Colors: ColorSet{
				Base:        cfg.ColorInterior,
				Hover:       cfg.ColorHover,
				Focus:       cfg.ColorInterior,
				Border:      cfg.ColorBorder,
				BorderFocus: borderFocus,
			},
			ColorHighlight:       colorSelect,
			ColorHighlightSubtle: accentSubtle,
			Padding:              fieldPad,
			SizeBorder:           cfg.SizeBorder,
			Radius:               cfg.Radius,
			// Same floor and same uncapped width as selectStyle
			// above; maxDropdownHeight bounds the popup list, not
			// the control, and is unrelated.
			MinWidth:          cfg.SizeFieldMinWidth,
			MaxWidth:          0,
			maxDropdownHeight: 200,
			TextStyle:         ts,
			PlaceholderStyle:  textPlaceholder,
		},
		commandPaletteStyle: commandPaletteStyle{
			Shadow:               cfg.ShadowDialog,
			Colors:               ColorSet{Base: cfg.ColorPanel, Border: cfg.ColorBorder},
			ColorHighlight:       colorSelect,
			ColorHighlightSubtle: accentSubtle,
			SizeBorder:           cfg.SizeBorder,
			Radius:               cfg.Radius,
			Width:                500,
			MaxHeight:            400,
			TextStyle:            ts,
			detailStyle:          textSecondary,
			backdropColor:        RGBA(0, 0, 0, 120),
		},
		menubarStyle: menubarStyle{
			Shadow:          cfg.ShadowPopover,
			widthSubmenuMin: 50,
			widthSubmenuMax: 200,
			Colors: ColorSet{
				Base:        cfg.ColorInterior,
				Hover:       cfg.ColorHover,
				Focus:       cfg.ColorFocus,
				Border:      cfg.ColorBorder,
				BorderFocus: borderFocus,
			},
			ColorSelect:       colorSelect,
			ColorTextOnSelect: colorTextOnSelect,
			Padding:           padSmall,
			paddingMenuItem:   PaddingTwoFive,
			paddingSubmenu:    padSmall,
			paddingSubtitle:   NewPadding(0, padSmall.Right, 0, padSmall.Left),
			SizeBorder:        cfg.SizeBorder,
			Radius:            radSmall,
			radiusBorder:      cfg.Radius,
			radiusSubmenu:     radSmall,
			radiusMenuItem:    radSmall,
			Spacing:           cfg.Spacing,
			spacingSubmenu:    gapStepTight,
			TextStyle:         ts,
			textStyleSubtitle: TextStyle{
				Color: ts.Color,
				Size:  ladder.small,
			},
		},
		datePickerStyle: datePickerStyle{
			Shadow:      cfg.ShadowPopover,
			cellSpacing: gapStepTight,
			Colors: ColorSet{
				Base:        cfg.ColorInterior,
				Hover:       cfg.ColorHover,
				Click:       cfg.ColorActive,
				Focus:       cfg.ColorFocus,
				Border:      cfg.ColorBorder,
				BorderFocus: borderFocus,
			},
			ColorSelect:       colorSelect,
			ColorTextOnSelect: colorTextOnSelect,
			// Weekends read quieter than weekdays: the secondary
			// role is contrast-matched to the theme already.
			ColorTextWeekend: textSecondary.Color,
			Padding:          padSmall,
			SizeBorder:       cfg.SizeBorder,
			Radius:           cfg.Radius,
			radiusBorder:     cfg.Radius,
			TextStyle:        ts,
		},
		colorPickerStyle: ColorPickerStyle{
			Colors: ColorSet{
				Base:        cfg.ColorInterior,
				Border:      cfg.ColorBorder,
				BorderFocus: borderFocus,
			},
			SizeBorder:    cfg.SizeBorder,
			Radius:        cfg.Radius,
			sVSize:        200,
			sliderHeight:  24,
			indicatorSize: 16,
			TextStyle:     ts,
		},
		dataGridStyle: DataGridStyle{
			ColorBackground:  cfg.ColorInterior,
			ColorsHeader:     ColorSet{Base: cfg.ColorPanel, Hover: cfg.ColorHover},
			ColorFilter:      cfg.ColorInterior,
			ColorQuickFilter: cfg.ColorPanel,
			ColorsRow: ColorSet{
				Hover:    cfg.ColorHover,
				Selected: accentSubtle,
				Border:   cfg.ColorBorder,
			},
			ColorRowAlt:   ColorTransparent,
			ColorsResize:  ColorSet{Base: ColorTransparent, Click: ColorTransparent},
			PaddingCell:   PaddingTwoFive,
			PaddingHeader: PaddingTwoFive,
			PaddingFilter: PaddingNone,
			SizeBorder:    cfg.SizeBorder,
			Radius:        radSmall,
			TextStyle:     ts,
			TextStyleHeader: TextStyle{
				Color:    ts.Color,
				Size:     ts.Size,
				Typeface: glyph.TypefaceBold,
			},
			TextStyleFilter: ts,
			// The filter inputs take the border of every other input.
			SizeBorderFilter: cfg.SizeBorder,
		},
		inspectorStyle: inspectorStyleFor(textSecondary),

		// Layout constants.
		PaddingSmall:      padSmall,
		PaddingMedium:     cfg.Padding.withSet(),
		PaddingLarge:      padLarge,
		PaddingField:      fieldPad,
		PaddingButton:     buttonPad,
		SizeFieldMinWidth: cfg.SizeFieldMinWidth,
		SizeBorder:        cfg.SizeBorder,

		RadiusSmall:  radSmall,
		RadiusMedium: cfg.Radius,
		RadiusLarge:  radLarge,

		SpacingTight:  gapStepTight,
		SpacingSmall:  gapStepSmall,
		SpacingMedium: cfg.Spacing,
		SpacingLarge:  gapStepLarge,

		SizeTextTiny:   ladder.tiny,
		SizeTextXSmall: ladder.xSmall,
		SizeTextSmall:  ladder.small,
		SizeTextMedium: ladder.medium,
		SizeTextLarge:  ladder.large,
		SizeTextXLarge: ladder.xLarge,

		Sounds: cfg.Sounds,

		ScrollMultiplier: cfg.ScrollMultiplier,
		ScrollDeltaLine:  cfg.ScrollDeltaLine,
		ScrollDeltaPage:  cfg.ScrollDeltaPage,
	}
	theme.resolveFocusOutline(cfg)

	// Text rungs, heading roles and the styles that pair with a fill.
	// Own file so theme_maker.go stays under the large-files gate.
	theme.fillTextRungs(cfg, ts, iconFamily)

	theme.applyWidgetShapes(&cfg)

	// Every theme leaving this constructor carries a fresh identity.
	// Install and cache-invalidation compare ids, never Name: two themes
	// may legitimately share a name and differ in styles.
	theme.id = nextThemeID()

	return theme
}
