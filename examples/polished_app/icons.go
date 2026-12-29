package main

import "github.com/go-gui-org/go-gui/gui"

// Outline icons on a grid of 24, as the d attribute of an SVG path.
const (
	iconHome    = "M4 10.5l8-6.5 8 6.5V18a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2z M9.5 20v-6h5v6"
	iconOrder   = "M6 3h8l4 4v14H6z M14 3v4h4 M9 12h6 M9 16h6"
	iconUser    = "M12 4a4 4 0 1 0 4 4 4 4 0 0 0-4-4z M5 20a7 7 0 0 1 14 0"
	iconStock   = "M4 8l8-4 8 4v8l-8 4-8-4z M4 8l8 4 8-4 M12 12v8"
	iconChart   = "M4 20h16 M6.5 16v-5 M12 16V5 M17.5 16V8.5"
	iconLog     = "M12 7v5l3 2 M12 3a9 9 0 1 0 9 9 9 9 0 0 0-9-9z"
	iconSliders = "M4 7h10 M18 7h2 M4 17h2 M10 17h10 M16 5v4 M8 15v4"
	iconSidebar = "M6.3 5.1h11.4a3 3 0 0 1 3 3v7.8a3 3 0 0 1-3 3H6.3a3 3 0 0 1-3-3V8.1a3 3 0 0 1 3-3z M7.8 9v6"
	iconLeft    = "M15 6l-6 6 6 6"
	iconRight   = "M9 6l6 6-6 6"
	iconUp      = "M6 15l6-6 6 6"
	iconDown    = "M6 9l6 6 6-6"
	iconUpDown  = "M8 9.5l4-4 4 4 M8 14.5l4 4 4-4"
	iconPlus    = "M12 5v14 M5 12h14"
	iconCross   = "M6 6l12 12 M18 6L6 18"
	iconCheck   = "M5 12l5 5 9-10"
	iconSearch  = "M11 4a7 7 0 1 0 7 7 7 7 0 0 0-7-7z M16 16l4 4"
	iconFilter  = "M4 5h16l-6 8v6l-4-2v-4z"
	iconMore    = "M4.5 12h1 M11.5 12h1 M18.5 12h1"
	iconShip    = "M12 19V6 M6 11l6-6 6 6 M5 21h14"
	iconFire    = "M12 3c1 4 6 6 6 11a6 6 0 0 1-12 0c0-2 1-3.5 2-4.5 0 2 1 3 2 3 1.5-2 0-5 2-9.5z"
	iconWarn    = "M12 4l9 16H3z M12 10v4 M12 17h.01"
	iconTrash   = "M4 7h16 M9 7V4h6v3 M6 7l1 13h10l1-13"
	iconSun     = "M12 8a4 4 0 1 0 4 4 4 4 0 0 0-4-4z M12 2v3 M12 19v3 M2 12h3 M19 12h3 M5 5l2 2 M17 17l2 2 M19 5l-2 2 M7 17l-2 2"
	iconMoon    = "M20 14A8 8 0 1 1 10 4a7 7 0 0 0 10 10z"
)

const (
	iconSize      = 18
	iconSizeSmall = 14
)

// icon draws one of the paths above in a color.
func icon(path string, size float32, c gui.Color) gui.View {
	return gui.Svg(gui.SvgCfg{
		SvgData: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">` +
			`<path d="` + path + `" fill="none" stroke="#000" stroke-width="1.75"` +
			` stroke-linecap="round" stroke-linejoin="round"/></svg>`,
		Width:  size,
		Height: size,
		Color:  c,
	})
}

// logo is a coffee bean. The groove shows what is behind it.
func logo(size float32, bean, ground gui.Color) gui.View {
	return gui.Svg(gui.SvgCfg{
		SvgData: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">` +
			`<g transform="rotate(35 12 12)">` +
			`<ellipse cx="12" cy="12" rx="7.5" ry="10.5" fill="` + bean.Hex() + `"/>` +
			`<path d="M12 1.5c-4.5 6 4.5 15 0 21" fill="none" stroke="` + ground.Hex() +
			`" stroke-width="2"/></g></svg>`,
		Width:  size,
		Height: size,
	})
}
