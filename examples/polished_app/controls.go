package main

import "github.com/go-gui-org/go-gui/gui"

// button is a stock button with an outline icon, a bold label, or both.
func (u *ui) button(id, path, text string, do func(*gui.Window)) gui.ButtonCfg {
	c := gui.ButtonCfg{
		ID:      id,
		A11YCfg: gui.A11YCfg{A11YLabel: text},
		Height:  controlHeight,
		Sizing:  gui.FitFixed,
		Shadow:  u.shadow(),
		OnClick: act(do),
	}
	return u.face(c, path, text, u.TextStyleBody.Color)
}

// primary is the one call to action of a page or a dialog.
func (u *ui) primary(id, path, text string, do func(*gui.Window)) gui.ButtonCfg {
	c := u.button(id, "", text, do)
	c.Variant = gui.ButtonPrimary
	return u.face(c, path, text, u.ColorTextOnAccent)
}

// danger is the button that goes on with something that cannot be undone.
func (u *ui) danger(id, text string, do func(*gui.Window)) gui.ButtonCfg {
	c := u.button(id, "", text, do)
	c.Variant = gui.ButtonDanger
	return u.face(c, "", text, u.ColorTextOnAccent)
}

// fieldPadding makes a field in a form as high as a button.
func (u *ui) fieldPadding() gui.Padding {
	text := u.TextStyleBody.Size
	if m := u.w.TextMeasurer(); m != nil {
		text = m.FontHeight(u.TextStyleBody)
	}
	return gui.PadVH((controlHeight-text)/2, u.PaddingField.Left)
}

// link is a button without a frame, in the color of a link.
func (u *ui) link(id, path, text string, do func(*gui.Window)) gui.ButtonCfg {
	c := u.button(id, "", text, do)
	c.Variant = gui.ButtonGhost
	c.Shadow = nil
	c.Height = 24
	c.Padding = gui.PadVH(0, u.PaddingSmall.Left)
	return u.face(c, path, text, u.TextStyleLink.Color)
}

// face fills a button. The label is content and not ButtonCfg.Label,
// which has no weight of its own.
func (u *ui) face(c gui.ButtonCfg, path, text string, fg gui.Color) gui.ButtonCfg {
	var views []gui.View
	if path != "" {
		views = append(views, icon(path, iconSize, fg))
	}
	views = append(views, label(text, tint(u.TextStyleTitleSmall, fg)))
	c.Content = []gui.View{hug(gui.SpacingSmall, views...)}
	return c
}

// trail puts a small icon behind the label of a button.
func trail(c gui.ButtonCfg, path string, fg gui.Color) gui.ButtonCfg {
	c.Content = []gui.View{hug(gui.SpacingSmall,
		append(c.Content, icon(path, iconSizeSmall, fg))...)}
	return c
}

// iconButton is a square button that shows only an icon.
func (u *ui) iconButton(id, path, name string, do func(*gui.Window)) gui.ButtonCfg {
	return gui.ButtonCfg{
		ID:      id,
		A11YCfg: gui.A11YCfg{A11YLabel: name},
		Width:   controlHeight,
		Height:  controlHeight,
		Sizing:  gui.FixedFixed,
		Padding: gui.NoPadding,
		Shadow:  u.shadow(),
		Content: []gui.View{icon(path, iconSize, u.TextStyleSecondary.Color)},
		OnClick: act(do),
	}
}

// tip names a control that shows only an icon when the pointer rests on it.
func (u *ui) tip(text string, control gui.View) gui.View {
	return gui.WithTooltip(u.w, gui.WithTooltipCfg{
		ID: "tip_" + text, Text: text, Content: []gui.View{control},
	})
}

// ghostIcon is an iconButton of another size without a frame.
func (u *ui) ghostIcon(id, path, name string, size float32, do func(*gui.Window)) gui.ButtonCfg {
	c := u.iconButton(id, path, name, do)
	c.Variant = gui.ButtonGhost
	c.Shadow = nil
	c.Width, c.Height = size, size
	return c
}

// search is an input with a magnifier and a button that empties it.
func (u *ui) search(id, value string, width float32, change func(string)) gui.View {
	const side, clearSize = 34, 20
	// The input has no shadow of its own, so the box behind it draws one.
	field := gui.Row(bare(gui.ContainerCfg{
		Color:  u.ColorPanel,
		Radius: gui.RadiusMedium,
		Shadow: u.shadow(),
		Content: []gui.View{gui.Input(gui.InputCfg{
			ID:              id,
			Text:            value,
			Placeholder:     "Search…",
			A11YCfg:         gui.A11YCfg{A11YLabel: "Search"},
			Width:           width,
			Height:          controlHeight,
			Sizing:          gui.FixedFixed,
			NoMinWidthFloor: true,
			Padding: gui.NewPadding(
				u.PaddingField.Top, side, u.PaddingField.Bottom, side),
			OnTextChanged: func(text string, _ gui.EventCtx) { change(text) },
		})},
	}))
	glass := icon(iconSearch, iconSizeSmall+2, u.TextStyleSecondary.Color)
	views := []gui.View{
		at(0, 0, field),
		at(0, 0, centered(side, controlHeight, glass)),
	}
	if value != "" {
		empty := u.ghostIcon(id+"_clear", iconCross, "Clear the search", clearSize,
			func(w *gui.Window) {
				change("")
				w.SetFocus(gui.ScopeID("page_"+u.app.Page, id))
			})
		views = append(views, at(width-clearSize-u.SpacingSmall,
			(controlHeight-clearSize)/2, gui.Button(empty)))
	}
	return gui.Canvas(bare(gui.ContainerCfg{
		Width: width, Height: controlHeight, Sizing: gui.FixedFixed, Content: views,
	}))
}

// choice is a segmented control for a few values.
func choice(id, name, value string, values []string, disabled bool, pick func(string, *gui.Window)) gui.View {
	return gui.SegmentedControl(gui.SegmentedControlCfg{
		ID:       id,
		A11YCfg:  gui.A11YCfg{A11YLabel: name},
		Items:    values,
		Disabled: disabled,
		Value:    value,
		OnSelect: func(v string, ctx gui.EventCtx) {
			pick(v, ctx.Window)
			ctx.Consume()
		},
	})
}

// checkbox is out of the tab order: the table around it has its own keys.
func (u *ui) checkbox(id, name string, on bool, toggle func()) gui.View {
	c := gui.CheckboxCfg{
		ID:            id,
		A11YCfg:       gui.A11YCfg{A11YLabel: name},
		Selected:      on,
		Size:          gui.Some[float32](16),
		Radius:        gui.RadiusPx(u.RadiusSmall * 2 / 3),
		SizeBorder:    gui.BorderThin,
		ColorSelect:   u.ColorAccent,
		TextStyle:     tint(u.TextStyleCaption.Bold(), u.ColorTextOnAccent),
		FocusDisabled: true,
		OnClick:       act(func(*gui.Window) { toggle() }),
	}
	c.Colors.Border = u.neutral
	if on {
		c.Colors = gui.Flat(u.ColorAccent)
	}
	return gui.Checkbox(c)
}

// meter is a bar that is filled to a share from 0 to 1.
func (u *ui) meter(name string, width, share float32, c gui.Color) gui.View {
	return gui.ProgressBar(gui.ProgressBarCfg{
		A11YCfg:  gui.A11YCfg{A11YLabel: name},
		Width:    width,
		Height:   dotSize,
		Sizing:   gui.FixedFixed,
		Radius:   gui.RadiusPx(dotSize / 2),
		Percent:  share,
		Color:    u.track,
		ColorBar: c,
	})
}
