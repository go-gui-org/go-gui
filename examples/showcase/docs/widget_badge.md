Numeric and colored pill labels for counts and status indicators. Dot mode
renders a small circle. Labeled mode renders text inside a rounded pill.

## Usage

```go
gui.Badge(gui.BadgeCfg{Label: "5", Variant: gui.BadgeInfo})
```

## Tinted

A tinted badge has a pale fill and a label in the status color. Use it where a
solid badge is too strong, for example in each row of a table.

```go
gui.Badge(gui.BadgeCfg{Label: "Paid", Variant: gui.BadgeSuccess, Fill: gui.BadgeFillTinted})
```

A status variant takes its tint from the theme's `Color*Subtle` token. With
`BadgeDefault`, the tint comes from `Color`. The fill is opaque, and the label
color is adjusted to read on it. A `TextStyle.Color` that you set is used as it
is, so check its contrast on the tint. A dot badge is always solid.

## Border

`SizeBorder` draws a border. The color is the label color at a low alpha, so the
edge matches the variant. Set `ColorBorder` for a different color.

```go
func paidBadge() gui.View {
	return gui.Badge(gui.BadgeCfg{
		Label:      "Paid",
		Variant:    gui.BadgeSuccess,
		Fill:       gui.BadgeFillTinted,
		SizeBorder: gui.BorderThin,
	})
}
```

A labeled badge with a border is larger than a plain one. A dot stays `DotSize`
wide, and the border draws inside it. A badge with a transparent `Color` needs
its own `TextStyle.Color`, because no fill is there to pick the label color
from.

## Dot Mode

```go
gui.Badge(gui.BadgeCfg{Dot: true, Variant: gui.BadgeSuccess})
```

## Capped Count

```go
gui.Badge(gui.BadgeCfg{Label: "150", Max: 99})
// Displays "99+"
```

## Key Properties

| Property | Type         | Description                                                |
| -------- | ------------ | ---------------------------------------------------------- |
| Label    | string       | Badge text                                                 |
| Variant  | BadgeVariant | Color variant preset                                       |
| Max      | int          | Cap for a digit-only Label; "Max+" when exceeded (0: none) |
| Dot      | bool         | Show as a small dot instead of text                        |

## Appearance

| Property    | Type         | Description                                                  |
| ----------- | ------------ | ------------------------------------------------------------ |
| Color       | Color        | Fill for BadgeDefault; other variants ignore it              |
| DotSize     | Opt[float32] | Dot diameter (dot mode only)                                 |
| Padding     | Padding      | Inset of the label; the pill radius follows the label height |
| TextStyle   | TextStyle    | Label text styling                                           |
| Fill        | BadgeFill    | BadgeFillSolid (default) or BadgeFillTinted                  |
| SizeBorder  | Border       | Border width; unset is no border                             |
| ColorBorder | Color        | Border color; unset follows the label                        |

## Variants

| Variant      | Use case        |
| ------------ | --------------- |
| BadgeDefault | Custom color    |
| BadgeInfo    | Informational   |
| BadgeSuccess | Positive status |
| BadgeWarning | Needs attention |
| BadgeError   | Critical        |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
