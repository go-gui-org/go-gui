A saturation and lightness plane, hue and alpha sliders, a preview swatch, a hex
input and RGBA channel inputs (HSL optional). Keeps the hue when saturation or
lightness reaches zero.

## Usage

```go
gui.ColorPicker(gui.ColorPickerCfg{
    ID:    "cp",
    Color: app.Color,
    OnColorChange: func(c gui.Color, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Color = c
    },
})
```

## With HSL Channels

```go
gui.ColorPicker(gui.ColorPickerCfg{
    ID:      "cp-hsl",
    Color:   app.Color,
    ShowHSL: true,
    OnColorChange: func(c gui.Color, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Color = c
    },
})
```

## Key Properties

| Property      | Type    | Description                          |
| ------------- | ------- | ------------------------------------ |
| Color         | Color   | Current color value; unset shows Red |
| ShowHSL       | bool    | Show the H/S/L channel inputs        |
| ShowHSV       | bool    | Deprecated alias of ShowHSL          |
| Label         | string  | Label above the field                |
| FocusDisabled | bool    | Opt out of focus                     |
| ID            | string  | Unique identifier (auto when empty)  |
| Sizing        | Sizing  | Combined axis sizing mode            |
| Width         | float32 | Fixed width                          |
| Height        | float32 | Fixed height                         |

## Appearance

| Property | Type             | Description         |
| -------- | ---------------- | ------------------- |
| Style    | ColorPickerStyle | Full style override |

ColorPickerStyle fields:

| Field      | Type      | Description                                        |
| ---------- | --------- | -------------------------------------------------- |
| TextStyle  | TextStyle | Text styling of the labels and inputs              |
| SizeBorder | float32   | Border width                                       |
| Radius     | float32   | Corner radius                                      |
| Colors     | ColorSet  | Base is the background; Border is the border color |

## Events

| Callback      | Signature             | Fired when                                     |
| ------------- | --------------------- | ---------------------------------------------- |
| OnColorChange | func(Color, EventCtx) | An edit changed the color; set `Color` from it |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

## Components

- **SV area** -- click/drag to set saturation and value
- **Hue slider** -- vertical rainbow slider for hue selection
- **Alpha slider** -- horizontal slider (0--255)
- **Hex input** -- editable hex color string
- **RGB inputs** -- Red, Green, Blue channel inputs (0--255)
- **HSV inputs** -- Hue (0--360), Sat (0--100), Val (0--100) (when ShowHSV is
  true)

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.

## Color Helpers

The hex field uses conversions an app can call too. `gui.ColorFromHexString(s)`
parses `#RRGGBB` or `#RRGGBBAA` and reports false on invalid input;
`c.ToHexString()` and `c.ToCSSString()` format a color back.
`gui.ColorFromHSVA(h, s, v, a)` and `gui.HueColor(h)` build a color from HSV
channels, and `c.Eq(other)` compares two colors.
