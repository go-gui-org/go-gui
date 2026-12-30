package gui

import "math"

// Named text roles.
//
// De-emphasized text used to be spelled as a literal alpha at each call
// site: seven distinct values covering four semantic roles, in three
// different notations, with the same "disabled text" state rendering at
// 65, 127 and 130 depending on the widget (issue #335; measurements in
// docs/specs/widget-visual-consistency-audit.md).
//
// A role names the *reason* text is quiet. A widget asks for the role;
// the theme decides what that looks like. Adding a literal alpha at a
// call site is the thing this replaces — if none of the four roles fits,
// the answer is a fifth role, not a local number.
//
//	TextStyleSecondary   supporting text beside primary text
//	TextStyleLabel       text naming a nearby value; the value is read
//	TextStyleDisabled    text in a control the user cannot act on
//	TextStylePlaceholder text standing in for a value not yet entered
//
// Roles are per-theme values, not one multiplier applied everywhere. See
// textRolesFor for why that distinction is load-bearing.

// textRoleAlphas is one theme's de-emphasis ladder, as alpha applied to
// the theme's own text color.
type textRoleAlphas struct {
	placeholder uint8
	disabled    uint8
	secondary   uint8
	label       uint8
	// prose is long-form body text (markdown paragraphs). Unlike the
	// rungs above it is not contrast-matched: light text on a dark
	// ground reads brighter and heavier than dark text on a light one,
	// so dark prose steps down to about 80% while light prose keeps
	// full body contrast (issue #1297).
	prose uint8
}

// The two ladders are contrast-matched, not equal.
//
// Alpha blends text toward the background, and that is not perceptually
// symmetric between a dark and a light ground. Recorded from the render
// pipeline, every de-emphasis alpha in the package today is byte
// identical across ThemeDark and ThemeLight — which means the light
// theme has been running at materially lower contrast for every quiet
// role. Worked example, disabled text at alpha 128:
//
//	dark   225 over 48   -> #898989 on #303030, contrast 3.77
//	light   32 over 225  -> #808080 on #e1e1e1, contrast 3.11
//
// textRolesOnLight is the dark ladder solved back through the sRGB
// luminance curve to land on the *same* contrast ratio against a light
// ground. So a role means the same amount of de-emphasis in either
// theme, which is what lets a widget name a role and stop thinking.
var (
	textRolesOnDark = textRoleAlphas{
		placeholder: 100,
		disabled:    128,
		secondary:   160,
		label:       178,
		prose:       204,
	}
	textRolesOnLight = textRoleAlphas{
		placeholder: 124,
		disabled:    149,
		secondary:   174,
		label:       186,
		prose:       255,
	}
)

// srgbLuminance returns the WCAG relative luminance of c, ignoring
// alpha. Used only to classify a theme's polarity, so the channel
// coefficients matter more than exactness.
func srgbLuminance(c Color) float64 {
	lin := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// contrastRatio is the WCAG ratio between two opaque colors, 1 to 21.
func contrastRatio(a, b Color) float64 {
	la, lb := srgbLuminance(a), srgbLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// readableStep is the OKLCH lightness step readableOn moves by. Small
// enough that the result lands close to the floor, not far past it.
const readableStep = float32(0.01)

// readableOn returns c moved on the OKLCH lightness axis until it
// reaches minRatio contrast against every surface in bgs. Hue and
// chroma stay, so red text still reads as red (issue #861).
//
// A status color is picked as a fill: a toast accent or a badge
// background, where 3:1 is enough. As body text it needs 4.5:1, and
// on a light theme the fills land near 3. So the text role takes the
// fill's hue at a lightness that reads.
//
// The first direction is toward black or white, whichever gives the higher
// contrast against the first surface. A custom theme can mix light and dark
// surfaces, where only the other direction reaches the floor, so that one is
// tried next (issue #1718). c already readable comes back unchanged. Both
// loops are bounded by the lightness range: when the floor is out of reach
// (a mid-gray surface), the result is the extreme with the better worst-case
// contrast.
//
// Values only; no allocation.
func readableOn(c Color, minRatio float64, bgs ...Color) Color {
	worst := func(x Color) float64 {
		ratio := 21.0
		for _, bg := range bgs {
			ratio = min(ratio, contrastRatio(x, bg))
		}
		return ratio
	}
	if worst(c) >= minRatio {
		return c
	}
	step := readableStep
	if contrastRatio(Black, bgs[0]) > contrastRatio(White, bgs[0]) {
		step = -step
	}
	var best Color
	bestRatio := 0.0
	for _, dir := range [...]float32{step, -step} {
		v := colorToOKLCH(c)
		var out Color
		for range int(1/readableStep) + 1 {
			v.L = f32Clamp(v.L+dir, 0, 1)
			out = fitChroma(v)
			if worst(out) >= minRatio {
				return out
			}
			if v.L == 0 || v.L == 1 {
				break
			}
		}
		// A tie keeps the first direction.
		if ratio := worst(out); ratio > bestRatio {
			best, bestRatio = out, ratio
		}
	}
	return best
}

// fitChroma converts v to a Color at the most chroma sRGB can hold for
// v's lightness and hue, up to v.C.
//
// oklch.color() halves chroma until the color fits. That is fine for a
// ramp step, which leaves the gamut rarely and by little, but a status
// color darkened for text sits just past the wall, and one halving
// turned light-theme amber text gray-brown. A binary search lands on
// the wall instead. Sixteen rounds resolve chroma to under 1e-5, far
// below one 8-bit step.
func fitChroma(v oklch) Color {
	n := v.normalize()
	if r, g, b := oklchToLinearRGB(n.L, n.C, n.H); inGamut(r, g, b) {
		return oklchToColor(r, g, b, n.A)
	}
	lo, hi := float32(0), n.C
	for range 16 {
		mid := (lo + hi) / 2
		if r, g, b := oklchToLinearRGB(n.L, mid, n.H); inGamut(r, g, b) {
			lo = mid
		} else {
			hi = mid
		}
	}
	r, g, b := oklchToLinearRGB(n.L, lo, n.H)
	return oklchToColor(r, g, b, n.A)
}

// textRolesFor picks the ladder matching a theme's polarity: text
// lighter than its background is a dark theme, and the reverse is a
// light one.
//
// Deriving this rather than requiring every ThemeCfg to state it means a
// theme an app builds itself gets correct de-emphasis without knowing
// these roles exist. A theme that wants different values still sets the
// ColorText* fields explicitly, which win.
func textRolesFor(text, background Color) textRoleAlphas {
	if srgbLuminance(text) < srgbLuminance(background) {
		return textRolesOnLight
	}
	return textRolesOnDark
}

// proseTextStyle is t's body style at the theme's prose alpha. Derived
// on demand rather than stored on Theme: markdown is its only reader,
// and DefaultMarkdownStyle already rebuilds from the live theme.
//
// The prose alpha scales the body's own alpha instead of replacing it,
// so an app's translucent body stays translucent. Like the other derived
// roles, the result is raised to the text contrast floor on the page
// surfaces (issue #863). It is never made more opaque than body: if body
// itself fails the floor, that is the app's choice, and DebugLowContrast
// reports it on body.
func proseTextStyle(t *Theme) TextStyle {
	s := t.TextStyleBody
	c := s.Color
	prose := textRolesFor(c, t.ColorBackground).prose
	alpha := uint8(uint16(c.A) * uint16(prose) / 255)
	page, nPage := contrastSurfaceColors(onPage,
		t.ColorBackground, t.ColorPanel, t.ColorInterior)
	out := readableAlpha(RGBA(c.R, c.G, c.B, alpha), contrastText, page[:nPage]...)
	out.A = min(out.A, c.A)
	s.Color = out
	return s
}

// subtleFor returns c at the polarity-fixed subtle alpha: 40 on a dark
// ground, 30 on a light one (visual-refresh §4.3/§4.4). The amount of
// tint a light wash can carry without becoming a slab.
//
// The polarity is the theme's own, so it is read off text against
// background — the same comparison textRolesFor makes, and the reason
// text is a parameter. Reading it off c instead made the wash's alpha a
// property of the subject: a dark-leaning accent on a dark theme took
// the light ladder's 30, and two status colors of opposite lightness in
// one theme washed at two different strengths.
func subtleFor(c, text, background Color) Color {
	alpha := uint8(40)
	if srgbLuminance(text) < srgbLuminance(background) {
		alpha = 30
	}
	return RGBA(c.R, c.G, c.B, alpha)
}

// badgeEdgeFor returns the hairline border of a badge: the label color at
// a low alpha, close to the dark theme's own border alpha (44/255). The
// edge thus has the hue of the badge's variant.
func badgeEdgeFor(label Color) Color {
	return label.WithOpacity(0.16)
}

// subtleSlot resolves a widget's subtle fill slot from its defaults:
// the caller's explicit color wins over the theme's wash, and the
// wash wins when neither is stated (visual-refresh §4.3). The
// explicit color keeps painting as before phase 3 — the wash is the
// default, not a veto.
func subtleSlot(slot *Color, explicit, fallback Color) {
	if slot.IsSet() {
		return
	}
	if explicit.IsSet() {
		*slot = explicit
		return
	}
	*slot = fallback
}

// themeTextRoles builds the four role styles for a theme.
//
// base is the theme's default text style; every role inherits its family
// and size from it, so a theme that shifts its type scale carries the
// roles along. Only TextStyleLabel steps size, down to the N5 rung —
// naming a value should not compete with reading it.
//
// An explicitly configured ColorText* wins over the derived ladder,
// which is what makes the roles per-theme values rather than a fixed
// multiplier.
func themeTextRoles(cfg ThemeCfg, base TextStyle, labelSize float32) (
	secondary, label, disabled, placeholder TextStyle,
) {
	roles := textRolesFor(base.Color, cfg.ColorBackground)

	// Unset Color reads as "not specified" (Color carries its own set
	// flag), so an explicit fully-transparent role stays honorable.
	//
	// A derived role is raised to its contrast floor (issue #863): the
	// ladder is contrast-matched for the preset grounds, and a custom
	// ground or a lighter body color can push a rung under it. An
	// explicit color is the app's and stays; DebugLowContrast reports
	// it. Disabled has no floor: no surfaces reads as met.
	page, nPage := contrastSurfaceColors(onPage,
		cfg.ColorBackground, cfg.ColorPanel, cfg.ColorInterior)
	field, nField := contrastSurfaceColors(onField,
		cfg.ColorBackground, cfg.ColorPanel, cfg.ColorInterior)
	roleColor := func(explicit Color, alpha uint8, floor float64, on []Color) Color {
		if explicit.IsSet() {
			return explicit
		}
		return readableAlpha(RGBA(base.Color.R, base.Color.G, base.Color.B, alpha),
			floor, on...)
	}

	secondary = base
	secondary.Color = roleColor(cfg.ColorTextSecondary, roles.secondary,
		contrastText, page[:nPage])

	label = base
	label.Color = roleColor(cfg.ColorTextLabel, roles.label,
		contrastText, page[:nPage])
	if labelSize > 0 {
		label.Size = labelSize
	}

	disabled = base
	disabled.Color = roleColor(cfg.ColorTextDisabled, roles.disabled, 0, nil)
	// This style already says "disabled"; renderText must not halve
	// it a second time. See TextStyle.disabledRole.
	disabled.disabledRole = true

	placeholder = base
	placeholder.Color = roleColor(cfg.ColorTextPlaceholder,
		roles.placeholder, contrastPlaceholder, field[:nField])

	return secondary, label, disabled, placeholder
}

// disabledTextColor is the color disabled text takes when its own base
// color is base: base's hue at the theme's disabled amount.
//
// Unexported on purpose. The role reaches downstream widgets without
// this seam: they build Shapes, layoutDisables stamps the state, and
// renderText asks the theme for them — so a caller outside gui/ has
// nothing to ask. Export it when something outside the shape pipeline
// needs the amount, not before.
//
// The amount is the theme's decision — per-theme and contrast-matched
// (see textRolesFor) — so a caller never spells it. The renderer asks
// this question for text shapes stamped Disabled, which is how a
// widget that never themed its disabled text still lands on the role
// instead of dimAlpha's theme-blind halving (issue #341). Factories
// composing the same state at generation time use withRoleAlpha with
// TextStyleDisabled, which also carries the disabledRole marker this
// color answer cannot.
//
// base's own alpha is deliberately discarded, not multiplied: the role
// is an absolute amount of de-emphasis, and one disabled control reads
// as one amount of dead — a translucent base is therefore raised to the
// role, not quieted twice. The consequence to know about is at the
// renderText call site, where a shape's Opacity has already been folded
// into base: a disabled text shape ignores its Opacity. Fade a disabled
// text shape by animating the color itself, or by fading a parent whose
// own text is not stamped Disabled.
func (t Theme) disabledTextColor(base Color) Color {
	return RGBA(base.R, base.G, base.B, t.TextStyleDisabled.Color.A)
}

// inspectorStyleFor returns the inspector palette for a theme, with its
// help text taken from the secondary role.
//
// defaultInspectorStyle stays a ThemeMaker input holding real literals
// (see gui/styles.go), because the inspector's panel and wireframe
// colors are deliberately theme-independent — a debug overlay that
// restyled itself per theme would be harder to recognize, not easier.
// Its help text is not in that category: it is ordinary supporting text
// and was drifting at its own alpha (issue #335).
func inspectorStyleFor(secondary TextStyle) inspectorStyle {
	s := defaultInspectorStyle
	s.colorTextHelp = secondary.Color
	return s
}

// withRoleAlpha de-emphasizes base by as much as role does, keeping
// base's own color.
//
// Widgets whose text color is caller-supplied cannot just adopt a role
// style outright — that would silently discard the caller's color. What
// should be shared between widgets is the *amount* of de-emphasis, not
// the hue, so this takes the role's alpha and leaves everything else on
// base. base's own alpha is replaced, not multiplied: a role is an
// absolute statement about how quiet the text is.
func withRoleAlpha(base, role TextStyle) TextStyle {
	out := base
	out.Color = RGBA(
		base.Color.R, base.Color.G, base.Color.B, role.Color.A)
	// Carry the role's disabled marker: the result expresses the same
	// state the role does, so it must be exempt from the same second
	// dim. See TextStyle.disabledRole.
	out.disabledRole = role.disabledRole
	return out
}

// themedRole is text in the given quiet role. The theme's own text color, or
// none, takes the role's color, because a theme can give a role a separate hue,
// and an unset color with an alpha added would draw as black. A color the
// caller chose keeps its hue at the role's alpha. Font, size and the other
// fields come from text.
func themedRole(text, role TextStyle) TextStyle {
	out := withRoleAlpha(text, role)
	if !text.Color.IsSet() || text.Color == guiTheme.TextStyleDef.Color {
		out.Color = role.Color
	}
	return out
}

// fieldPlaceholderStyle is the default PlaceholderStyle of a field whose
// text is drawn in text. role is the theme's placeholder style.
//
// Font, size and spacing come from text, so an empty field is as high as
// a filled one (issue #1525). The color follows themedRole.
//
// A gradient paints over Color, and a stroke draws at its own alpha.
// Either one would make the placeholder look like a typed value, so
// both come from role, not from text.
func fieldPlaceholderStyle(text, role TextStyle) TextStyle {
	out := themedRole(text, role)
	out.Gradient = nil
	out.StrokeColor, out.StrokeWidth = role.StrokeColor, role.StrokeWidth
	return out
}

// textOnFill swaps ts's color to over when the text sits on a fill.
// The fill and the text on it are one decision (issue #373); a
// row's paired foreground is resolved by the theme alongside the
// fill it belongs to. Resolving the pairing here keeps the rule at
// one named source instead of at each row-rendering call site.
func textOnFill(ts TextStyle, on bool, over Color) TextStyle {
	if !on {
		return ts
	}
	ts.Color = over
	return ts
}
