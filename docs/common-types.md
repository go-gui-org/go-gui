# Common Types

The property tables in the widget guides use some types again and again:
`Padding`, `Color`, `Sizing`, `TextStyle` and others. Here is what each type
holds and how to make a value of it. In the showcase, this text is also at the
end of each widget guide.

A type that only one widget — or one pair of closely related widgets — uses is
explained in the guide for that widget. For example, `TreeNodeCfg` is in the
Tree guide, and `SelectOption` is in the Select and Combobox guides.

## Unset and set

Most of these types can tell "not set" from "set to zero". The zero value is
**unset**: the widget uses its theme default. A value that you make with a
constructor or a named value is **set**, also when it is zero.

```go
gui.ContainerCfg{}                          // Padding unset: theme padding
gui.ContainerCfg{Padding: gui.PaddingNone}  // Padding set to zero
```

Do not write a struct literal such as `gui.Padding{}` or `gui.Color{R: 255}`.
The literal has no "set" mark, so the widget reads it as unset. Use the
constructors on this page. `make ergonomics-audit` finds these literals.

## Color

One sRGB color with alpha.

| Make it with                       | Result                         |
| ---------------------------------- | ------------------------------ |
| `gui.RGB(r, g, b)`                 | Opaque color                   |
| `gui.RGBA(r, g, b, a)`             | Color with alpha               |
| `gui.Hex(0x3b82f6)`                | Opaque color from `0xRRGGBB`   |
| `gui.ColorFromString("#3b82f6")`   | Color from a name or `#RRGGBB` |
| `gui.White`, `gui.Red`, …          | Named colors                   |
| `gui.ColorTransparent`             | Set, and fully transparent     |
| `theme.ColorPanel`, `theme.Color…` | A color of the active theme    |

`Color{}` is unset. `ColorTransparent` is set: it draws nothing on purpose.
`ColorFromString` returns black for a name it does not know. Use
`gui.ColorLookup` to find a typo.

## ColorSet

The colors of a widget in each state, in one value. The `Colors` field of a
widget has this type.

| Field       | Used when                                         |
| ----------- | ------------------------------------------------- |
| Base        | The widget is at rest. Unset Hover, Click, Focus. |
| Hover       | The pointer is on the widget                      |
| Click       | The widget is pressed                             |
| Focus       | The widget has keyboard focus                     |
| Border      | Always, for the border                            |
| BorderFocus | The widget has keyboard focus, for the border     |
| Selected    | The item is selected (a tab, a row, a crumb)      |
| Disabled    | The widget is disabled                            |

When `Colors.Base` is set, an unset Hover, Click or Focus uses Base. Border does
not fall back to Base. If you set Border and not BorderFocus, the focus border
is also Border. Any other unset field takes the theme value.

`gui.Flat(c)` sets Base, Hover, Click, Focus and both borders to `c`, so the
widget does not change on hover, press or focus. It leaves Selected and Disabled
unset.

A widget's flat `Color` field sets only the resting color. It is not the same as
`Colors.Base`: an unset Hover, Click or Focus never uses `Color`. It uses
`Colors.Base` when that is set, and the theme value when it is not. If both
`Color` and `Colors.Base` are set, `Color` is the resting color and
`Colors.Base` is the hover, press and focus color.

## Padding

The space between the edges of a widget and its content. The order is the CSS
order: top, right, bottom, left.

| Make it with                       | Result                            |
| ---------------------------------- | --------------------------------- |
| `gui.PadAll(8)`                    | 8 on all four sides               |
| `gui.PadVH(4, 12)`                 | 4 at top and bottom, 12 at sides  |
| `gui.NewPadding(t, r, b, l)`       | Each side given                   |
| `gui.PaddingNone`                  | Set to zero                       |
| `gui.PaddingSmall`, `…Medium`, `…` | Fixed steps: 6, 14, 22 (XSmall 4) |
| `theme.PaddingSmall`, `…`          | Steps of the active theme         |

The `gui.Padding…` values do not change with the theme. To follow the theme,
read the steps from `w.Theme()`.

## Radius

The corner radius.

| Make it with                                     | Result                   |
| ------------------------------------------------ | ------------------------ |
| `gui.RadiusSmall`, `RadiusMedium`, `RadiusLarge` | A step of the theme      |
| `gui.RadiusPx(6)`                                | 6 px under all themes    |
| `gui.NoRadius`                                   | Square corners, set      |
| `gui.Radius{}`                                   | Unset: the theme default |

A theme step is read when the widget is built, so a theme change moves it. Use
`RadiusPx` for a shape that must stay the same, for example a pill
(`RadiusPx(height / 2)`).

## Border

The border width.

| Make it with      | Result                                 |
| ----------------- | -------------------------------------- |
| `gui.BorderThin`  | The theme border width                 |
| `gui.BorderPx(2)` | 2 px under all themes                  |
| `gui.NoBorder`    | No border, set                         |
| `gui.Border{}`    | Unset: the theme default for the field |

`SizeBorder = 0` in `Theme.WithChanges` turns off the theme border, so a
`BorderThin` border goes away too. A container keeps space for its border also
when it does not draw one. A container that only groups other views sets
`SizeBorder: gui.NoBorder`.

## Spacing

The gap between the children of a container.

| Make it with                                     | Result                   |
| ------------------------------------------------ | ------------------------ |
| `gui.SpacingTight`, `SpacingSmall`, `…Medium`, … | A step of the theme      |
| `gui.SpacingPx(1)`                               | 1 px under all themes    |
| `gui.NoSpacing`                                  | No gap, set              |
| `gui.Spacing{}`                                  | Unset: the theme default |

## Sizing

How a widget gets its width and its height. Each axis has one of three modes:

- **Fit**: as large as the content.
- **Fill**: as large as the space the parent gives.
- **Fixed**: the size in the `Width` or `Height` field of the widget.

The named values give the width mode first, then the height mode: `FitFit`,
`FitFill`, `FitFixed`, `FillFit`, `FillFill`, `FillFixed`, `FixedFit`,
`FixedFill`, `FixedFixed`.

```go
gui.Column(gui.ContainerCfg{Sizing: gui.FillFit}) // full width, content height
```

On a Fixed axis with a positive size, the min and max on that axis are set to
the size. A `MinWidth` or `MaxWidth` that you set there has no effect. A Fixed
axis with no positive size degrades to content sizing and keeps its bounds.

## TextStyle

The font, size and color of text, and some other settings.

Start from a style of the theme and change the fields you need:

```go
style := w.Theme().TextStyleBody
style.Color = gui.RGB(200, 60, 60)
gui.Text(gui.TextCfg{Text: "Alert", TextStyle: style})
```

`style.Bold()` returns a bold copy. A zero `TextStyle` is unset and the widget
uses its theme style. In most widgets, for example `Text`, `Select` and
`Listbox`, a `TextStyle` that is not zero replaces the theme style fully: in a
style with only `Color` set, the other fields are zero — and a zero size falls
back to the default text size, not the theme role's size. That is why you start
from a theme style. `Checkbox`, `Radio`, `Switch` and `SegmentedControl` merge
the style instead: each zero field, for example `Size` or `Family`, takes the
value of the widget's own style.

The theme gives styles by role, for example `TextStyleBody`, `TextStyleTitle`,
`TextStyleCaption`, `TextStyleCode`, `TextStyleSecondary` and
`TextStylePlaceholder`. Text that must look less important uses one of these
roles, not a lower alpha. See `docs/style-guide.md`.

## Opt[T]

An optional value: `Opt[float32]`, `Opt[TextMode]`, `Opt[HorizontalAlign]`. A
field has this type when zero is a real choice that must be different from "not
set".

```go
gui.SomeF(0)                   // Opt[float32], set to 0
gui.Some(gui.HAlignLeft)       // Opt[HorizontalAlign]
gui.Some(gui.TextModeWrap)     // Opt[TextMode]
```

The zero value is unset. More: the DX Cheat Sheet, section "`Opt[T]` vs plain
fields".

## A11YCfg

The name and the description that a screen reader announces. It is embedded in
the Cfg of every widget that has an accessible node.

```go
gui.ButtonCfg{ID: "save", A11YCfg: gui.A11YCfg{A11YLabel: "Save"}}
```

| Field           | Meaning                                          |
| --------------- | ------------------------------------------------ |
| A11YLabel       | The name. Empty: some widgets use their own text |
| A11YDescription | More detail, read after the name                 |

## HorizontalAlign and VerticalAlign

Where the content goes in the space of a container.

| Value          | Place                                   |
| -------------- | --------------------------------------- |
| `HAlignStart`  | Left, or right for right-to-left text   |
| `HAlignEnd`    | Right, or left for right-to-left text   |
| `HAlignCenter` | Center                                  |
| `HAlignLeft`   | Left, for all text directions           |
| `HAlignRight`  | Right, for all text directions          |
| `VAlignTop`    | Top (the zero value of `VerticalAlign`) |
| `VAlignMiddle` | Middle                                  |
| `VAlignBottom` | Bottom                                  |

`HAlignStart` is the zero value. Use `HAlignStart` and `HAlignEnd` when the
layout must turn around for right-to-left text.

## FloatAttach

A point on a box, for a floating view: `FloatTopLeft`, `FloatTopCenter`,
`FloatTopRight`, `FloatMiddleLeft`, `FloatMiddleCenter`, `FloatMiddleRight`,
`FloatBottomLeft`, `FloatBottomCenter`, `FloatBottomRight`.

`FloatAnchor` is the point on the parent. `FloatTieOff` is the point on the
floating view that goes on that anchor. `FloatOffsetX` and `FloatOffsetY` move
it from there. For example, a dropdown below its field has
`FloatAnchor: FloatBottomLeft` and `FloatTieOff: FloatTopLeft`.

## IconCfg

One icon: a glyph from an icon font, or a small SVG.

| Field   | Meaning                                             |
| ------- | --------------------------------------------------- |
| Glyph   | The character to draw, for example `gui.IconFolder` |
| Family  | The icon font. Empty: the theme icon font           |
| SvgData | SVG source. When set, it is used and Glyph is not   |
| Size    | Size in px. 0: the size of the place the icon is in |
| Color   | Tint. Unset: the color of the place (see below)     |

An SVG keeps its own colors only when `Color` is unset. When `Color` is set, it
tints the SVG paths, but SVG text keeps its own color. `ColorTransparent` hides
the whole SVG, text included.

A zero `IconCfg` draws nothing in a standalone `gui.Icon`. On a widget field, a
zero `IconCfg` gives a default icon only if the widget has one: a ThemePicker
draws `IconPalette`, and a Button draws no icon. Unset `Family`, `Size` and
`Color` take the surrounding style.

## SoundCue

The name of a user interface event that can make a sound: `SoundClick`,
`SoundToggleOn`, `SoundToggleOff`, `SoundSelection`, `SoundError`,
`SoundNotify`, `SoundOpen`, `SoundSuccess`. The zero value `SoundNone` is no
sound.

A widget `Sound` field overrides the theme's cue when set; an unset `Sound`
keeps the theme's. Setting `SoundDisabled` on the widget makes it silent. The
app supplies the sound player; with no player, there is no sound. See the Sound
Feedback page.

## BoxShadow

A drop shadow: `Color`, `OffsetX`, `OffsetY`, `BlurRadius` and `Spread`. The
`Shadow` field takes a pointer (`&gui.BoxShadow{…}`). See the Box Shadows page.

## GradientDef

A linear or radial gradient: the `Stops`, the `Type` (`GradientLinear`,
`GradientRadial`) and the `Direction` of a linear gradient. The `Gradient` and
`BorderGradient` fields take a pointer. See the Gradient page.

## View

The value that each widget function returns, for example `gui.Button(…)` or
`gui.Column(…)`. A `Content []gui.View` field holds the child views. A `nil`
view is skipped.

## EventCtx

The value that each event callback gets: `func(ctx gui.EventCtx)`.

| Field or method | Meaning                                                                                   |
| --------------- | ----------------------------------------------------------------------------------------- |
| `ctx.Window`    | The window. Read app state with `gui.State[App](ctx.Window)`                              |
| `ctx.Event`     | The input event. `nil` in `AmendLayout`, `OnScroll` and data callbacks such as `OnSelect` |
| `ctx.Layout`    | The laid-out shape of the widget. `nil` in data callbacks such as `OnSelect`              |
| `ctx.Consume()` | Mark the event as handled, so parents do not get it                                       |

A callback that acts on an event calls `ctx.Consume()`. Nothing calls it for
you.
