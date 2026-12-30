package gui

import "github.com/go-gui-org/go-glyph"

// fillTextRungs fills the semantic text roles (issue #734) and the
// styles that can only be resolved once the roles exist: the heading
// roles, and the two labels that draw over a fill.
//
// Split out of ThemeMaker, which the large-files gate keeps under 800
// lines. Everything here reads sizes already resolved onto theme, so
// the order matters: roles first, then the styles naming them.
func (theme *Theme) fillTextRungs(
	cfg ThemeCfg, ts TextStyle, iconFamily string,
) {
	makeStyle := func(base TextStyle, size float32) TextStyle {
		s := base
		s.Size = size
		return s
	}

	normal := ts
	bold := ts
	bold.Typeface = glyph.TypefaceBold

	// Display and TitleSmall come off the ladder, not off a body
	// style directly. The two agree on every preset (they state
	// the body size only) and on any
	// theme that states one of them, since the ladder derives the
	// medium rung from the body. They part only when a Cfg states
	// both and disagrees — and taking ts there left Body at the body
	// size while TitleSmall took the ladder, so a bold word inside a
	// sentence rendered at a different size from the sentence, and a
	// table header outgrew the rows it headed.
	theme.TextStyleDisplay = makeStyle(bold, theme.SizeTextXLarge)
	theme.TextStyleTitle = makeStyle(bold, theme.SizeTextLarge)
	theme.TextStyleTitleSmall = makeStyle(bold, theme.SizeTextMedium)
	theme.TextStyleBodyLarge = makeStyle(normal, theme.SizeTextLarge)
	theme.TextStyleBody = makeStyle(normal, theme.SizeTextMedium)
	theme.TextStyleBodySmall = makeStyle(normal, theme.SizeTextSmall)
	theme.TextStyleCaption = makeStyle(normal, theme.SizeTextXSmall)
	theme.TextStyleCaptionSmall = makeStyle(normal, theme.SizeTextTiny)
	// Status text is Body with only the color changed (issue #861).
	// The status colors are the resolved theme slots; Cfg.ColorError
	// and friends may be unset. Link text is the same rule on
	// ColorSelect, plus the underline that marks it as a link
	// (issue #863). A stated Cfg.ColorText* wins over the rule.
	theme.TextStyleError = textStyleOnPage(theme.TextStyleBody,
		theme.Cfg.ColorTextError, theme.ColorError, theme.ColorBackground, theme.ColorPanel)
	theme.TextStyleSuccess = textStyleOnPage(theme.TextStyleBody,
		theme.Cfg.ColorTextSuccess, theme.ColorSuccess, theme.ColorBackground, theme.ColorPanel)
	theme.TextStyleWarning = textStyleOnPage(theme.TextStyleBody,
		theme.Cfg.ColorTextWarning, theme.ColorWarning, theme.ColorBackground, theme.ColorPanel)
	theme.TextStyleLink = textStyleOnPage(theme.TextStyleBody,
		theme.Cfg.ColorTextLink, theme.ColorSelect, theme.ColorBackground, theme.ColorPanel)
	theme.TextStyleLink.Underline = true
	theme.tableStyle.TextStyleHead = theme.TextStyleTitleSmall
	theme.badgeStyle.TextStyle = theme.TextStyleCaption.Bold()
	// The fill and the text on it are one decision (issue #373).
	// A literal White here was polarity-blind: every light preset
	// fills a neutral badge with ColorActive, a near-white, and
	// drew a white label on it at contrast 1.26-1.32. Badge
	// re-pairs per variant and per caller fill.
	theme.badgeStyle.TextStyle.Color = textOnFor(theme.badgeStyle.Colors.Base)
	theme.fillBadgeTints()

	// Heading roles take the title roles (visual-refresh §2.2): a widget
	// rendering a heading, a group-box title, a dialog title, a tab
	// label or a table header names a title role; body and value text
	// stays Body. TableStyle.TextStyleHead above and the DataGrid header
	// are the pre-existing members of the set; these three join it
	// here, where the roles exist. The group-box title lives in
	// addGroupBoxTitle (gui/view_container.go), reading the TitleSmall role.
	theme.dialogStyle.titleTextStyle = theme.TextStyleTitle
	theme.toastStyle.TitleStyle = theme.TextStyleTitleSmall
	// The selected tab carries the weight, the strip stays quiet.
	// It also fills with the accent, so its label draws in the
	// paired foreground (issue #373, visual-refresh §4.3) — the
	// literal above is overwritten here because the title roles
	// only exist after the styles are built.
	theme.tabControlStyle.textStyleSelected =
		textOnFill(theme.TextStyleTitleSmall, true, theme.ColorTextOnSelect)

	// Code roles: +1 at every rung, so CodeSmall (13) does not share
	// BodySmall's (12) baseline. Mono faces typically draw optically
	// smaller than regular ones at the same point size; the offset is
	// the compensation, applied uniformly because it is the same face
	// at every size. Theme.Mono applies the same step to a donor.
	mono := ts
	mono.Family = cfg.MonoFontFamily
	theme.TextStyleCode = makeStyle(mono, theme.SizeTextMedium+1)
	theme.TextStyleCodeSmall = makeStyle(mono, theme.SizeTextXSmall+1)
	theme.TextStyleCodeTiny = makeStyle(mono, theme.SizeTextTiny+1)

	// Icon roles.
	icon := ts
	icon.Family = iconFamily
	// Runs in this family are glyphs, not text: optical centring must
	// centre them on their own ink rather than on a cap band the face
	// does not really have.
	icon.glyphRole = true
	theme.TextStyleIconXLarge = makeStyle(icon, theme.SizeTextXLarge)
	theme.TextStyleIconLarge = makeStyle(icon, theme.SizeTextLarge)
	theme.TextStyleIconMedium = makeStyle(icon, theme.SizeTextMedium)
	theme.TextStyleIconSmall = makeStyle(icon, theme.SizeTextSmall)
	theme.TextStyleIconXSmall = makeStyle(icon, theme.SizeTextXSmall)
	theme.TextStyleIconTiny = makeStyle(icon, theme.SizeTextTiny)
	// A segment's icon sits beside body-size label text, so it takes
	// the body-size icon role.
	theme.segmentedStyle.textStyleIcon = theme.TextStyleIconMedium
	// The pill fills with the accent, so its label draws in the paired
	// foreground, as on a selected tab (issue #373).
	theme.segmentedStyle.textStyleSelected =
		textOnFill(ts, true, theme.ColorTextOnSelect)
}

// fillBadgeTints pairs each status badge's subtle token with its status
// text role (issue #1719). The role is solved against the page and the
// panel only, so it is solved again against the tint.
func (theme *Theme) fillBadgeTints() {
	base := badgeTintBase(theme)
	s := &theme.badgeStyle
	s.tintInfo = badgeTintFor(theme.ColorAccentSubtle, theme.TextStyleLink.Color, base)
	s.tintSuccess = badgeTintFor(theme.ColorSuccessSubtle, theme.TextStyleSuccess.Color, base)
	s.tintWarning = badgeTintFor(theme.ColorWarningSubtle, theme.TextStyleWarning.Color, base)
	s.tintError = badgeTintFor(theme.ColorErrorSubtle, theme.TextStyleError.Color, base)
}

// badgeTintBase is the opaque surface a badge tint is blended over: the
// panel, over the background. A bare ThemeCfg states neither, so black or
// white, opposite to the text, is under them. An unset color has no alpha
// and lets the one below through.
func badgeTintBase(t *Theme) Color {
	under := White
	// Light text (black reads on it) means a dark theme.
	if textOnFor(t.TextStyleBody.Color).Eq(RGB(0, 0, 0)) {
		under = Black
	}
	return t.ColorPanel.Over(t.ColorBackground.Over(under))
}

// badgeTintFor blends subtle over base and moves role until it reads on
// the result. The fill is opaque, so the contrast holds on any surface the
// badge sits on, a selected row included. Values only; no allocation.
func badgeTintFor(subtle, role, base Color) badgeTint {
	fill := subtle.Over(base)
	return badgeTint{
		fill: fill,
		text: readableOn(role.Over(fill), contrastText, fill),
	}
}

// textStyleOnPage is body in the stated color, or, when none is stated,
// in fill at a lightness that reads on the page surfaces. A stated color
// is the app's and never moves. One spelling for every role.
func textStyleOnPage(body TextStyle, stated, fill, background, panel Color) TextStyle {
	if stated.IsSet() {
		body.Color = stated
		return body
	}
	body.Color = readableOnPage(fill, background, panel)
	return body
}
