package gui

// AlertCfg configures Window.Alert: a modal message with a severity icon,
// one OK button and a dimmed window behind it.
type AlertCfg struct {
	// OnDismiss runs after OK or Escape closes the alert. The alert is
	// already closed when it runs.
	OnDismiss func(*Window)

	Title string
	Body  string

	// CurtainColor dims the window behind the alert. Unset takes the
	// theme backdrop color.
	CurtainColor Color

	// Level picks the icon and its color: AlertInfo (the zero value),
	// AlertWarning or AlertCritical. The native message dialog uses the
	// same levels.
	Level NativeAlertLevel
}

// Alert shows a modal alert: the dialog slot, so the one-dialog rule,
// Escape, focus trap and focus return are the dialog's own. A later
// Dialog or Alert replaces it.
func (w *Window) Alert(cfg AlertCfg) {
	curtain := cfg.CurtainColor
	if !curtain.IsSet() {
		curtain = w.Theme().commandPaletteStyle.backdropColor
	}
	w.Dialog(DialogCfg{
		DialogType:   DialogAlert,
		AlertLevel:   cfg.Level,
		Title:        cfg.Title,
		Body:         cfg.Body,
		OnOkYes:      cfg.OnDismiss,
		OnCancelNo:   cfg.OnDismiss,
		CurtainColor: curtain,
	})
}

// alertIcon returns the glyph and color for an alert level. Colors are the
// toast severity colors, so one theme change moves both.
func alertIcon(level NativeAlertLevel) IconCfg {
	ts := &guiTheme.toastStyle
	switch level {
	case AlertWarning:
		return IconCfg{Glyph: IconWarning, Color: ts.ColorWarning}
	case AlertCritical:
		return IconCfg{Glyph: IconStop, Color: ts.ColorError}
	}
	return IconCfg{Glyph: IconInfo, Color: ts.colorInfo}
}

// alertHeader is the icon and the title in one row. The icon is hidden from
// assistive technology: the dialog title names the alert.
func alertHeader(cfg DialogCfg) View {
	content := []View{decorativeIcon(alertIcon(cfg.AlertLevel), guiTheme.TextStyleIconLarge)}
	if cfg.Title != "" {
		content = append(content, Text(TextCfg{
			Text:      cfg.Title,
			TextStyle: cfg.TitleTextStyle,
		}))
	}
	return Row(ContainerCfg{
		Sizing:     FillFit,
		VAlign:     VAlignMiddle,
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Spacing:    SpacingMedium,
		Content:    content,
	})
}

// dialogCurtainView is the window-sized color layer under a dialog. Like
// the CommandPalette backdrop it takes the window size on every frame.
func dialogCurtainView(color Color) View {
	return Column(ContainerCfg{
		Float:            true,
		FloatAnchor:      FloatTopLeft,
		FloatTieOff:      FloatTopLeft,
		floatWindowFixed: true,
		Color:            color,
		Sizing:           FixedFixed,
		Padding:          NoPadding,
		SizeBorder:       NoBorder,
		AmendLayout: func(ctx EventCtx) {
			if ctx.Window == nil {
				return
			}
			bw, bh := ctx.Window.WindowSize()
			sh := ctx.Layout.Shape
			sh.X, sh.Y = 0, 0
			sh.Width, sh.Height = float32(bw), float32(bh)
		},
	})
}
