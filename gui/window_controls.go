package gui

// windowControlsID scopes the IDs of the three buttons.
const windowControlsID = "window_controls"

// Inline SVG icons for the three buttons. They use currentColor-free
// strokes; the button tints them through IconCfg.Color.
const (
	svgWinMinimize = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10">` +
		`<path d="M1 5h8" stroke="#000" stroke-width="1" fill="none"/></svg>`
	svgWinMaximize = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10">` +
		`<rect x="1.5" y="1.5" width="7" height="7" stroke="#000" ` +
		`stroke-width="1" fill="none"/></svg>`
	svgWinRestore = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10">` +
		`<path d="M3 3V1.5h5.5V7H7M1.5 3h5.5v5.5H1.5z" stroke="#000" ` +
		`stroke-width="1" fill="none"/></svg>`
	svgWinClose = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10">` +
		`<path d="M1.5 1.5l7 7M8.5 1.5l-7 7" stroke="#000" ` +
		`stroke-width="1" fill="none"/></svg>`
)

// windowControlWidth is the width of one button, in logical pixels.
const windowControlWidth float32 = 46

// WindowControls draws the minimize, maximize/restore and close
// buttons of a window made with DecorationHiddenTitlebar. Put it at
// the right end of the app's header.
//
// It draws nothing when the OS already shows the controls (macOS), and
// when the window has no hidden title bar, so one layout works on every
// platform. The buttons use Window.Minimize, Maximize, Restore and
// Close. The maximize button reads the state from the window, so it
// stays right when the user maximizes with a shortcut or by snapping.
func WindowControls(w *Window) View {
	area := w.TitlebarArea()
	if area == (TitlebarArea{}) || area.NativeControls {
		// An invisible row keeps the view tree one shape either way.
		return Row(ContainerCfg{
			ID:         ScopeID(windowControlsID, "none"),
			Invisible:  true,
			SizeBorder: NoBorder,
		})
	}
	theme := w.Theme()
	maxSvg, maxLabel := svgWinMaximize, "Maximize"
	if w.IsMaximized() {
		maxSvg, maxLabel = svgWinRestore, "Restore"
	}
	return Row(ContainerCfg{
		ID:         ScopeID(windowControlsID, "row"),
		Sizing:     FitFill,
		SizeBorder: NoBorder,
		Padding:    PaddingNone,
		Content: []View{
			windowControlButton("minimize", "Minimize", svgWinMinimize,
				Color{}, func(w *Window) { w.Minimize() }, theme),
			windowControlButton("maximize", maxLabel, maxSvg,
				Color{}, func(w *Window) {
					if w.IsMaximized() {
						w.Restore()
					} else {
						w.Maximize()
					}
				}, theme),
			// The close button takes the theme's danger color on hover.
			windowControlButton("close", "Close", svgWinClose,
				theme.ColorError, func(w *Window) { w.Close() }, theme),
		},
	})
}

func windowControlButton(
	part, label, svg string, hover Color, act func(*Window), theme Theme,
) View {
	colors := ColorSet{Base: ColorTransparent}
	if hover.IsSet() {
		colors.Hover = hover
		colors.Click = hover
	} else {
		colors.Hover = theme.ColorHover
		colors.Click = theme.ColorActive
	}
	return Button(ButtonCfg{
		ID:         ScopeID(windowControlsID, part),
		A11YCfg:    A11YCfg{A11YLabel: label + " window"},
		Sizing:     FixedFill,
		Width:      windowControlWidth,
		Colors:     colors,
		SizeBorder: NoBorder,
		Icon: IconCfg{
			SvgData: svg,
			Size:    10,
			Color:   theme.TextStyleBody.Color,
		},
		OnClick: func(ctx EventCtx) {
			act(ctx.Window)
			ctx.Consume()
		},
	})
}
