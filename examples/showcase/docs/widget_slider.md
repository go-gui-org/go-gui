Draggable slider for selecting a value within a numeric range. Supports
horizontal and vertical orientations.

## Example

```go
gui.Slider(gui.SliderCfg{
    ID:      "vol",
    Value:   app.Volume,
    Min:     0, Max: 100,
    OnChange: func(v float32, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Volume = v
    },
})
```

## Vertical Slider

```go
gui.Slider(gui.SliderCfg{
    ID:       "vert",
    Vertical: true,
    Value:    app.Level,
    Min:      0, Max: 10,
    Step:     0.5,
})
```

## Key Properties

| Property   | Type    | Description                       |
| ---------- | ------- | --------------------------------- |
| Value      | float32 | Current value                     |
| Min        | float32 | Range minimum (default 0)         |
| Max        | float32 | Range maximum (default 100)       |
| Step       | float32 | Step increment                    |
| Vertical   | bool    | Vertical orientation              |
| RoundValue | bool    | Round to nearest integer          |
| ThumbSize  | float32 | Thumb diameter                    |
| Size       | float32 | Track thickness                   |
| Width      | float32 | Fixed width                       |
| Height     | float32 | Fixed height                      |
| Sizing     | Sizing  | Combined axis sizing mode         |
| Disabled   | bool    | Disable interaction               |
| Invisible  | bool    | Hide without removing from layout |

## Appearance

| Property     | Type     | Description                                    |
| ------------ | -------- | ---------------------------------------------- |
| Padding      | Padding  | Inner padding                                  |
| Radius       | Radius   | Track corner radius                            |
| RadiusBorder | Radius   | Border corner radius                           |
| SizeBorder   | Border   | Border width                                   |
| Color        | Color    | Resting fill only; wins over Colors.Base       |
| Colors       | ColorSet | Base and Border: track; Hover and Focus: thumb |
| ColorLeft    | Color    | Filled portion color                           |
| ColorThumb   | Color    | Thumb color                                    |

## Events

| Callback | Signature               | Fired when    |
| -------- | ----------------------- | ------------- |
| OnChange | func(float32, EventCtx) | Value changes |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
