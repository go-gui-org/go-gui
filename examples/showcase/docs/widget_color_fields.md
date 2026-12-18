Hex and channel inputs for a color: a hex field, the R, G, B and A channels, and
optionally the H, S and L channels. `ColorPicker` uses it for its numeric side.
Use `ColorFields` alone when you have your own plane or sliders and only need
exact entry.

The value is an `HSLA`: hue in degrees, saturation, lightness and alpha from 0
to 1. The app owns it.

## Usage

```go
gui.ColorFields(gui.ColorFieldsCfg{
    ID:      "fields",
    Value:   app.Color,
    ShowHSL: true,
    OnChange: func(v gui.HSLA, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Color = v
    },
})
```

## How Edits Commit

The fields commit on every keystroke that parses, and ignore the ones that do
not. A half-typed `#3b8` leaves the color alone instead of jumping to black.
`OnChange` runs with the new `HSLA`. The fields do not change `Value`: set it
from `OnChange`, or the fields show the old color again. Without `OnChange` an
edit does nothing.

- **Hex** takes a color in hex form. Enter also applies it and does not submit a
  `Form` that the fields sit in.
- **R, G, B and A** take a whole number from 0 to 255. A value that does not fit
  is ignored.
- **H, S and L** take whole numbers. H is 0 to 360, and S and L are percents
  from 0 to 100. A larger value is set to the limit.

A color with no saturation has no hue of its own. When a hex or RGBA edit gives
a gray, the fields keep the hue of the current `Value`, so the other controls do
not jump to red. The H, S and L fields edit `Value` directly, and so they never
lose the hue.

## Layout

| Row  | Shown                                            |
| ---- | ------------------------------------------------ |
| Hex  | Unless `HideHex` is set; the swatch is beside it |
| RGBA | Always                                           |
| HSL  | Only with `ShowHSL`                              |

`ShowSwatch` puts a `ColorSwatch` of `Value` at the right end of the hex row,
twice as wide as `SwatchSize`. It is ignored with `HideHex`.

## Key Properties

| Property   | Type      | Description                                              |
| ---------- | --------- | -------------------------------------------------------- |
| ID         | string    | Unique identifier (auto when empty)                      |
| Value      | HSLA      | The color shown; app-owned                               |
| ShowHSL    | bool      | Add the H, S and L row                                   |
| HideHex    | bool      | Drop the hex field                                       |
| ShowSwatch | bool      | Preview swatch beside the hex field                      |
| SwatchSize | float32   | Swatch height, 0 = 28; it is 2x as wide                  |
| FieldWidth | float32   | Width of one channel input, 0 = 52 (grows with the font) |
| TextStyle  | TextStyle | Text of the inputs; zero takes the picker style          |

## Events

| Callback | Signature            | Fired when                         |
| -------- | -------------------- | ---------------------------------- |
| OnChange | func(HSLA, EventCtx) | An edit parses; gets the new color |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

The channel labels and the name of the hex field come from the current locale.
