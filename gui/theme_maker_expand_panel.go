package gui

// expandPanelStyleFor builds the expand panel style. Own file so
// theme_maker.go stays under the large-files gate.
//
// Three insets (#1494): Padding is the outer frame between the border
// and the header and body; paddingHeader insets the head view and the
// arrow inside the header row, so the hover and press tint has room
// around them; paddingContent insets the body.
func expandPanelStyleFor(cfg ThemeCfg, borderFocus Color) expandPanelStyle {
	small := cfg.PaddingSmall
	r := cfg.RadiusMedium
	return expandPanelStyle{
		Colors: ColorSet{
			Base:        cfg.ColorPanel,
			Hover:       cfg.ColorHover,
			Click:       cfg.ColorActive,
			Border:      cfg.ColorBorder,
			BorderFocus: borderFocus,
		},
		// Each side of the outer frame is at least RadiusMedium, so the
		// header tint stays inside the panel's rounded corners for any
		// theme, not only the default where the two are equal.
		Padding: NewPadding(
			f32Max(small.Top, r), f32Max(small.Right, r),
			f32Max(small.Bottom, r), f32Max(small.Left, r)),
		paddingHeader: small.withSet(),
		// No top inset: the header's bottom inset already separates
		// head and body. The left edge lines up with the head text.
		paddingContent: NewPadding(0, small.Right, small.Bottom, small.Left),
		SizeBorder:     cfg.SizeBorder,
		Radius:         r,
		radiusBorder:   r,
	}
}
