256 icons from the Feather icon font. Each icon is a named constant (for
example, `gui.IconCheck`, `gui.IconFolder`, `gui.IconSearch`). Render with
`gui.Text` using one of the six theme Icon styles. Icons are Unicode glyphs — no
image files required.

## Usage

```go
// Single icon
gui.Text(gui.TextCfg{Text: gui.IconCheck, TextStyle: t.TextStyleIconSmall})

// Icon with custom color
gui.Text(gui.TextCfg{
    Text:      gui.IconAlertCircle,
    TextStyle: t.TextStyleIconMedium,
    Color:     gui.ColorRed,
})

// Icon inside a button
gui.Button(gui.ButtonCfg{
    ID: "save",
    Content: []gui.View{
        gui.Text(gui.TextCfg{Text: gui.IconSave, TextStyle: t.TextStyleIconSmall}),
        gui.Text(gui.TextCfg{Text: "Save"}),
    },
})
```

## IconCfg and Icon

`gui.IconCfg` describes one icon: a `Glyph` in the theme icon font or in
`Family`, or an inline `SvgData` (which wins over `Glyph`). `Size` and `Color`
override the slot's themed values. `gui.Icon(cfg)` draws one icon with the
`TextStyleIconMedium` role as its default.

```go
// iconViews draws three icons: a themed glyph, a tinted SVG and a
// glyph from a custom font.
func iconViews(t gui.Theme, svg string) []gui.View {
	return []gui.View{
		gui.Icon(gui.IconCfg{Glyph: gui.IconStar, Size: 32, Color: t.ColorAccent}),
		// An SVG keeps its own colors unless Color is set.
		gui.Icon(gui.IconCfg{SvgData: svg, Size: 24, Color: t.TextStyleBody.Color}),
		gui.Icon(gui.IconCfg{Glyph: "", Family: "myicons"}),
	}
}
```

Register a custom icon font with `gui.RegisterAppFontBytes` before the backend
starts. On the web only the bundled Feather font loads.

Widgets take an `IconCfg` in place of their default icon: `ThemePickerCfg.Icon`,
`SelectOption.Icon`, `TreeCfg.DisclosureOpen` / `DisclosureClosed`, and
`ExpandPanelCfg.DisclosureOpen` / `DisclosureClosed`. See `examples/icons/`.

## Icon Styles

| Style                 | Size   | Maps to        |
| --------------------- | ------ | -------------- |
| t.TextStyleIconXLarge | XLarge | SizeTextXLarge |
| t.TextStyleIconLarge  | Large  | SizeTextLarge  |
| t.TextStyleIconMedium | Medium | SizeTextMedium |
| t.TextStyleIconSmall  | Small  | SizeTextSmall  |
| t.TextStyleIconXSmall | XSmall | SizeTextXSmall |
| t.TextStyleIconTiny   | Tiny   | SizeTextTiny   |

## Programmatic Access

`gui.IconLookup` is a `map[string]string` mapping snake_case names to Unicode
glyphs:

```go
for name, glyph := range gui.IconLookup {
    gui.Text(gui.TextCfg{Text: glyph, TextStyle: t.TextStyleIconSmall})
}
```

## Common Icons

| Constant        | Glyph  | Usage                 |
| --------------- | ------ | --------------------- |
| IconCheck       | check  | Confirmation, success |
| IconX           | x      | Close, dismiss        |
| IconFolder      | folder | File browser          |
| IconSearch      | search | Search fields         |
| IconSave        | save   | Save actions          |
| IconTrash       | trash  | Delete actions        |
| IconAlertCircle | alert  | Warnings, errors      |
| IconEdit        | edit   | Edit actions          |
