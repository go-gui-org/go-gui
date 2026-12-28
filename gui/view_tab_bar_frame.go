package gui

// Leading and Trailing (#1472) put app views at the two ends of a TabBar.
// They cannot be children of the strip: a TabScroll strip would scroll them
// away, and a TabMenu strip would hide them with its tabs. So a bar with
// sides is a frame that holds the sides and the strip.
//
// The frame has no ID. The strip keeps the bar's ID, with its focus, scroll
// and overflow state, so the sides change no identity. It also means that the
// sides' IDs are not scoped by the bar.

// frame moves the bar's own look from strip to a row around it and the two
// sides, and returns that row. strip is left bare.
func (tv *tabBarView) frame(
	strip ContainerCfg, tabs *tabStrip, spacing float32,
) ContainerCfg {
	cfg := &tv.cfg
	frame := ContainerCfg{
		Sizing:      strip.Sizing,
		Color:       strip.Color,
		ColorBorder: strip.ColorBorder,
		SizeBorder:  strip.SizeBorder,
		Radius:      strip.Radius,
		Padding:     strip.Padding,
		Spacing:     strip.Spacing,
		// The baseline of every part is at the bottom, also when a side
		// is taller than the tabs.
		VAlign:    VAlignBottom,
		Disabled:  strip.Disabled,
		Invisible: strip.Invisible,
	}

	// The strip is the focus target, but the ring goes around the bar.
	effID, colorFocus := tabs.id, cfg.ColorsTab.BorderFocus
	ring := guiTheme.focusRing
	frame.AmendLayout = func(ctx EventCtx) {
		shape := ctx.Layout.Shape
		if shape.Disabled || !ctx.Window.focusCue(effID) {
			return
		}
		if colorFocus.IsSet() {
			shape.ColorBorder = colorFocus
		}
		applyFocusRingShadow(shape, ctx.Window, ring)
	}

	content := make([]View, 0, 3)
	if len(cfg.Leading) > 0 {
		content = append(content, tabSide(cfg.Leading, tabs))
	}
	strip.Sizing = FillFit
	strip.Color = ColorTransparent
	strip.ColorBorder = ColorTransparent
	strip.SizeBorder = NoBorder
	strip.Radius = NoRadius
	strip.Padding = NoPadding
	strip.Spacing = SpacingPx(spacing)
	// The frame holds these; a child inherits Disabled and Invisible.
	strip.Disabled = false
	strip.Invisible = false
	content = append(content, Row(strip))
	if len(cfg.Trailing) > 0 {
		content = append(content, tabSide(cfg.Trailing, tabs))
	}
	frame.Content = content
	return frame
}

// tabSide holds the views of one end. A line or folder strip runs its
// baseline under them too.
func tabSide(views []View, tabs *tabStrip) View {
	row := Row(ContainerCfg{
		Sizing:     FitFill,
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		VAlign:     VAlignMiddle,
		Content:    views,
	})
	if tabs.variant == TabBoxed {
		return row
	}
	return Column(ContainerCfg{
		Sizing:     FitFill,
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Spacing:    NoSpacing,
		Content: []View{
			row, tabLine(tabs.lineSize(), tabs.colors.Border),
		},
	})
}
