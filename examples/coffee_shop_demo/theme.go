package main

import "github.com/go-gui-org/go-gui/gui"

// The metrics of the theme. Views read them back as roles, for example
// gui.SpacingSmall or gui.RadiusLarge.
const (
	textBody = 14

	spacing       = 12
	padding       = 16
	paddingButton = 14
	paddingLabel  = 6 // above and below the label of a button

	radiusSmall  = 6
	radiusButton = 8
	radiusField  = 10
	radiusCard   = 14

	hairline = 0.5
)

// curtain dims the window behind a dialog.
var curtain = gui.RGBA(10, 12, 16, 90)

// palette holds the colors that no theme role names.
type palette struct {
	navFill  gui.Color // behind the title bar and the sidebar
	navHover gui.Color
	track    gui.Color // the empty part of a meter
	neutral  gui.Color // marks without a meaning, quiet icons
	chart1   gui.Color
	chart2   gui.Color
	shade    gui.Color // the shadow below cards and buttons
	lift     uint8     // the opacity of the shadow below menus and dialogs
	tags     tagColors
}

// tagColors are for the dot and the hairline of a tag. They are the same
// in both themes, because no text has them.
type tagColors struct{ cyan, green, violet, red, amber gui.Color }

func lightTheme() gui.Theme {
	cfg := gui.ThemeLight.Cfg
	cfg.Name = "roastery-light"

	cfg.TextStyleDef.Color = gui.Hex(0x1a212c)
	cfg.ColorTextSecondary = gui.Hex(0x5a6372)
	cfg.ColorTextLink = gui.Hex(0x2a5ad2)

	cfg.ColorBackground = gui.Hex(0xfafafb)
	cfg.ColorPanel = gui.Hex(0xffffff)
	cfg.ColorHover = gui.Hex(0xf5f6f8)
	cfg.ColorActive = gui.Hex(0xf1f3f6)
	cfg.ColorBorder = gui.RGBA(22, 28, 38, 36)

	cfg.ColorAccent = gui.Hex(0x2a5ad2)
	cfg.ColorAccentSubtle = gui.Hex(0xe5edfc)

	cfg.ColorSuccess = gui.Hex(0x1d6b49)
	cfg.ColorTextSuccess = gui.Hex(0x1d6b49)
	cfg.ColorSuccessSubtle = gui.Hex(0xe2f3ea)
	cfg.ColorWarning = gui.Hex(0xb57e00)
	cfg.ColorTextWarning = gui.Hex(0x875900)
	cfg.ColorWarningSubtle = gui.Hex(0xfdf0d4)
	cfg.ColorError = gui.Hex(0xb12a22)
	cfg.ColorTextError = gui.Hex(0xb12a22)
	cfg.ColorErrorSubtle = gui.Hex(0xfbe5e3)

	return finishTheme(cfg, palette{
		navFill:  gui.Hex(0xf3f4f6),
		navHover: gui.Hex(0xe5e8ed),
		track:    gui.Hex(0xe8ebf0),
		neutral:  gui.Hex(0x838c9b),
		chart1:   gui.Hex(0x2a5ad2),
		chart2:   gui.Hex(0xd9750f),
		shade:    gui.RGBA(22, 28, 38, 18),
		lift:     50,
	})
}

func darkTheme() gui.Theme {
	cfg := gui.ThemeDark.Cfg
	cfg.Name = "roastery-dark"

	cfg.TextStyleDef.Color = gui.Hex(0xeaedf1)
	cfg.ColorTextSecondary = gui.Hex(0xaab2be)
	cfg.ColorTextLink = gui.Hex(0x9abaff)

	cfg.ColorBackground = gui.Hex(0x17191d)
	cfg.ColorPanel = gui.Hex(0x1f2227)
	cfg.ColorHover = gui.Hex(0x282c33)
	cfg.ColorActive = gui.Hex(0x272b33)
	cfg.ColorBorder = gui.RGBA(255, 255, 255, 33)

	cfg.ColorAccent = gui.Hex(0x3a68d8)
	cfg.ColorAccentSubtle = gui.Hex(0x293856)

	cfg.ColorSuccess = gui.Hex(0x90d3af)
	cfg.ColorTextSuccess = gui.Hex(0x90d3af)
	cfg.ColorSuccessSubtle = gui.Hex(0x203a2e)
	cfg.ColorWarning = gui.Hex(0xf0c46c)
	cfg.ColorTextWarning = gui.Hex(0xf2c668)
	cfg.ColorWarningSubtle = gui.Hex(0x42351b)
	cfg.ColorError = gui.Hex(0xd0443a)
	cfg.ColorTextError = gui.Hex(0xffa59c)
	cfg.ColorErrorSubtle = gui.Hex(0x4a2927)

	return finishTheme(cfg, palette{
		navFill:  gui.Hex(0x131418),
		navHover: gui.Hex(0x23272d),
		track:    gui.Hex(0x111316),
		neutral:  gui.Hex(0x7e8795),
		chart1:   gui.Hex(0x5f8ff0),
		chart2:   gui.Hex(0xcf6f1a),
		shade:    gui.RGBA(0, 0, 0, 80),
		lift:     150,
	})
}

// finishTheme adds what both themes share: the roles that follow from
// the colors, and the metrics.
func finishTheme(cfg gui.ThemeCfg, p palette) gui.Theme {
	p.tags = tagColors{
		cyan:   gui.Hex(0x0b93ad),
		green:  gui.Hex(0x3f9b4f),
		violet: gui.Hex(0x8b5cf0),
		red:    gui.Hex(0xdc3030),
		amber:  gui.Hex(0xb57e00),
	}
	cfg.ColorInterior = cfg.ColorPanel
	cfg.ColorFocus = cfg.ColorPanel
	cfg.ColorBorderFocus = cfg.ColorTextLink
	cfg.ColorSeparator = cfg.ColorBorder.WithOpacity(0.6)
	cfg.ColorTextLabel = cfg.ColorTextSecondary
	cfg.ColorTextPlaceholder = cfg.ColorTextSecondary
	cfg.ColorTextOnAccent = gui.Hex(0xffffff)
	cfg.ColorSelect = cfg.ColorAccentSubtle
	cfg.ColorTextOnSelect = cfg.ColorTextLink

	cfg.TextStyleDef.Size = textBody
	cfg.TextSteps = gui.TextSteps{Tiny: -3, XSmall: -2, Small: -1, Large: 2, XLarge: 8}
	cfg.Spacing = spacing
	cfg.SpacingSteps = gui.SpacingSteps{Tight: 1.0 / 3, Small: 2.0 / 3, Large: 4.0 / 3}
	cfg.Padding = gui.PadAll(padding)
	cfg.PaddingSteps = gui.Steps{Small: 0.5, Large: 1.5}
	cfg.Radius = radiusField
	cfg.RadiusSteps = gui.Steps{
		Small: radiusSmall / float32(radiusField),
		Large: radiusCard / float32(radiusField),
	}
	cfg.SizeBorder = hairline
	cfg.SizeScrollbar = 4
	cfg.Button = gui.WidgetShape{
		Padding: gui.PadVH(paddingLabel, paddingButton),
		Radius:  gui.RadiusPx(radiusButton),
	}
	cfg.Dialog = gui.WidgetShape{
		Padding: gui.PadAll(padding * 1.5),
		Radius:  gui.RadiusPx(radiusCard),
	}
	cfg.ShadowPopover = &gui.BoxShadow{
		Color: gui.RGBA(0, 0, 0, p.lift), OffsetY: 6, BlurRadius: 20,
	}
	cfg.ShadowDialog = &gui.BoxShadow{
		Color: gui.RGBA(0, 0, 0, p.lift), OffsetY: 16, BlurRadius: 48,
	}
	return gui.WithExt(gui.ThemeMaker(cfg), p)
}

func applyTheme(w *gui.Window) {
	if gui.State[App](w).Dark {
		w.SetTheme(darkTheme())
	} else {
		w.SetTheme(lightTheme())
	}
}
