# Icons

> **Framework:** text, input **Description:** `IconCfg` and `Icon`: built-in
> icon glyphs, a symbol from another font, a custom icon font, an inline SVG,
> and icon slots on widgets.

![Preview](screenshot.png)

<!-- explorer: tags=text,input category=text run=go -->

---

## Run

```sh
go run ./examples/icons/
```

To show a glyph from your own icon font:

```sh
go run ./examples/icons/ -font myicons.ttf -family myicons -glyph X
```

where `X` is the glyph's character.

## What it demonstrates

- `gui.Icon` draws one icon. Unset fields take the theme's `TextStyleIconMedium`
  role.
- An `IconCfg` field on a widget replaces that widget's default icon:
  `ThemePickerCfg.Icon`, `SelectOption.Icon` (Combobox and Select rows),
  `TreeCfg.DisclosureOpen` / `DisclosureClosed` / `DisclosureHidden`, and
  `ExpandPanelCfg.DisclosureOpen` / `DisclosureClosed`. The zero value keeps the
  default icon.

## How it works

```go
// builtInIcons draws icons with gui.Icon.
func builtInIcons(t gui.Theme) []gui.View {
	return []gui.View{
		// A glyph from the theme icon font, at the icon medium role.
		gui.Icon(gui.IconCfg{Glyph: gui.IconHeart}),
		// Larger, and in the accent color.
		gui.Icon(gui.IconCfg{Glyph: gui.IconStar, Size: 32, Color: t.ColorAccent}),
		// A symbol from another font family.
		gui.Icon(gui.IconCfg{Glyph: "★", Family: t.TextStyleBody.Family, Size: 32}),
		// An inline SVG, tinted.
		gui.Icon(gui.IconCfg{SvgData: heartSvg, Size: 32, Color: gui.RGB(230, 60, 90)}),
	}
}
```

- `SvgData` wins over `Glyph`. An SVG takes `Color` only when it is set, so a
  multicolor SVG keeps its own colors.
- A glyph in any family is centred on its own ink, not on a text cap band.

## Custom icon font

```go
// customIcon registers an icon font and returns an IconCfg that draws
// glyph from it. Register fonts before backend.Run.
func customIcon(fontData []byte, family, glyph string) gui.IconCfg {
	gui.RegisterAppFontBytes(fontData)
	return gui.IconCfg{Glyph: glyph, Family: family}
}
```

To use the font for every icon, set `ThemeCfg.IconFontFamily` instead. The web
backend loads only the bundled Feather font, so a custom family draws as a
missing glyph there.

See `main.go` for the implementation.
