Generate a complete theme from a `ThemeCfg` struct using `ThemeMaker`. Provides
full control over colors, sizing, padding, radius, spacing, text sizes, and
per-widget styles. Nine built-in themes are included as starting points.

## Usage

```go
cfg := gui.ThemeCfg{
    Name:            "ocean",
    ColorBackground: gui.ColorFromHSV(220, 0.15, 0.19),
    TextStyleDef:    gui.ThemeDark.Cfg.TextStyleDef,
    TitlebarDark:    true,
}
gui.SetTheme(gui.ThemeMaker(cfg))
```

## Built-in Themes

| Name                      | Look                          |
| ------------------------- | ----------------------------- |
| `dark`, `light`           | The standard themes of Go-Gui |
| `macos`, `macos-dark`     | Like macOS, light and dark    |
| `gnome`, `gnome-dark`     | Like GNOME, light and dark    |
| `windows`, `windows-dark` | Like Windows, light and dark  |
| `graphite`                | Dark, with a violet accent    |

The first two are also variables: `gui.ThemeDark` and `gui.ThemeLight`. Get the
others by name:

```go
if theme, ok := gui.ThemeGet("macos-dark"); ok {
    gui.SetTheme(theme)
}
```

`WithChanges` makes a new theme from an existing one. It changes a copy of the
settings; settings that you do not change stay as they are.

```go
compact := gui.ThemeDark.WithChanges(func(c *gui.ThemeCfg) {
    c.SizeBorder = 0
    c.Padding = gui.PaddingNone
    c.TextStyleDef.Size = 12
})
gui.SetTheme(compact)
```

## Register Your Own Theme

`ThemeRegister` adds a theme to the list that `ThemePicker` shows. Call it once
when the app starts:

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

- **The name counts.** The picker shows it, and `ThemeGet` finds the theme by
  it. A second theme with the same name replaces the first. A theme without a
  name is not added, and `ThemeRegister` returns `false`.
- **Registering does not switch the theme.** The user picks it in the picker, or
  the app calls `SetTheme`.

## ThemeCfg Color Properties

| Property         | Type  | Description           |
| ---------------- | ----- | --------------------- |
| ColorBackground  | Color | Window background     |
| ColorPanel       | Color | Panel/card background |
| ColorInterior    | Color | Input field interior  |
| ColorHover       | Color | Hover highlight       |
| ColorFocus       | Color | Focus ring color      |
| ColorActive      | Color | Active/pressed state  |
| ColorBorder      | Color | Default border color  |
| ColorBorderFocus | Color | Border when focused   |
| ColorSelect      | Color | Selection highlight   |
| ColorSuccess     | Color | Success state color   |
| ColorWarning     | Color | Warning state color   |
| ColorError       | Color | Error state color     |
| ColorTextLink    | Color | Link text             |
| ColorTextError   | Color | Error text            |
| ColorTextWarning | Color | Warning text          |
| ColorTextSuccess | Color | Success text          |

Leave the last four unset and the text follows ColorSelect, ColorError,
ColorWarning and ColorSuccess, made lighter or darker until it is readable. A
color you set is used exactly as it is.

## ThemeCfg Layout Properties

| Property     | Type    | Description              |
| ------------ | ------- | ------------------------ |
| Padding      | Padding | Space inside containers  |
| Spacing      | float32 | Gap between things       |
| SizeBorder   | float32 | Default border width     |
| Radius       | float32 | Default corner radius    |
| TitlebarDark | bool    | Request dark OS titlebar |

## ThemeCfg Size Steps

A theme states one value per size: `Padding`, `Radius`, `Spacing` and
`TextStyleDef.Size`. The smaller and larger steps are calculated from it. Set
the steps only if you want other proportions.

| Property     | Type         | Default                        | Calculation             |
| ------------ | ------------ | ------------------------------ | ----------------------- |
| PaddingSteps | Steps        | 14 gives 6 and 22              | Padding times the step  |
| RadiusSteps  | Steps        | 6 gives 4 and 12               | Radius times the step   |
| SpacingSteps | SpacingSteps | 14 gives 2, 6 and 28           | Spacing times the step  |
| TextSteps    | TextSteps    | 14 gives 10, 11, 12, 17 and 22 | Text size plus the step |

```go
round := gui.ThemeDark.WithChanges(func(c *gui.ThemeCfg) {
    c.Radius = 10
    c.RadiusSteps = gui.Steps{Small: 0.5, Large: 2} // 5 and 20
})
```

## Color Strategies (Showcase)

| Strategy   | Description              |
| ---------- | ------------------------ |
| Mono       | Single-hue variations    |
| Complement | Opposite hue accent      |
| Analogous  | Adjacent hue palette     |
| Triadic    | Three evenly-spaced hues |
| Warm       | Warm-shifted palette     |
| Cool       | Cool-shifted palette     |

Use the tint slider to control surface saturation. The framework derives dark
mode automatically from the same seed color.
