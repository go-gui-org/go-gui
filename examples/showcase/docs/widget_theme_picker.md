Palette icon that opens a floating dropdown of all registered themes. Clicking a
theme applies it immediately via w.SetTheme. The dropdown supports keyboard
navigation (arrow keys, Enter, Escape).

## Usage

```go
gui.ThemePicker(gui.ThemePickerCfg{
    ID:          "my-theme-picker",
    FloatAnchor: gui.FloatBottomLeft,
    FloatTieOff: gui.FloatTopLeft,
    OnSelect: func(name string, ctx gui.EventCtx) {
        fmt.Println("switched to", name)
    },
})
```

## Register Your Own Theme

The picker lists the nine built-in themes and every theme that the app
registers:

```go
// registerOceanTheme adds a theme to the list that ThemePicker shows.
func registerOceanTheme() {
	ocean := gui.ThemeDark.WithChanges(func(c *gui.ThemeCfg) {
		c.Name = "ocean" // without a new name it replaces "dark"
		c.ColorAccent = gui.RGB(0, 150, 170)
		c.Radius = 10
	})
	gui.ThemeRegister(ocean)
}
```

The picker shows the name of the theme. More about themes is on the Theme page.

## Float Positioning

The dropdown is a floating panel. Control its anchor and tie-off to place it
relative to the icon:

```go
gui.ThemePicker(gui.ThemePickerCfg{
    ID:          "tp",
    FloatAnchor: gui.FloatTopRight,
    FloatTieOff: gui.FloatBottomRight,
})
```

## Custom Icon

`Icon` replaces the palette glyph. The zero value keeps `IconPalette`. A `Size`
or `Color` alone restyles the palette glyph.

```go
// moonPicker is a ThemePicker with a moon glyph in place of the palette.
func moonPicker() gui.View {
	return gui.ThemePicker(gui.ThemePickerCfg{
		ID:   "theme",
		Icon: gui.IconCfg{Glyph: gui.IconMoon},
	})
}
```

A plain `Combobox` also makes a theme switcher: set `Items` to
`gui.ThemeRegisteredNames()` and, in `OnSelect`, call `gui.ThemeGet` and
`ctx.Window.SetTheme`.

## Key Properties

| Property     | Type                   | Description                                                                    |
| ------------ | ---------------------- | ------------------------------------------------------------------------------ |
| ID           | string                 | Unique identifier                                                              |
| Sizing       | Sizing                 | Combined axis sizing mode                                                      |
| Focusable    | bool                   | Makes the picker a tab stop; opt-in, needs an ID                               |
| OnSelect     | func(string, EventCtx) | Called with the theme name, after the window took the theme; ctx.Layout is nil |
| FloatAnchor  | FloatAttach            | Dropdown anchor point on parent                                                |
| FloatTieOff  | FloatAttach            | Dropdown tie-off point on dropdown                                             |
| FloatOffsetX | float32                | Horizontal offset from anchor                                                  |
| FloatOffsetY | float32                | Vertical offset from anchor                                                    |
| Icon         | IconCfg                | Replaces the palette glyph                                                     |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
