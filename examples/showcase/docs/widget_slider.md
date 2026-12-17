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

| Property         | Type     | Description                                                                               |
| ---------------- | -------- | ----------------------------------------------------------------------------------------- |
| Padding          | Padding  | Inner padding                                                                             |
| Radius           | Radius   | Track corner radius                                                                       |
| RadiusBorder     | Radius   | Border corner radius                                                                      |
| SizeBorder       | Border   | Border width                                                                              |
| Color            | Color    | Resting fill only; wins over Colors.Base                                                  |
| Colors           | ColorSet | Base: track fill; Border: track and thumb borders; Hover: track border; Focus: thumb fill |
| ColorLeft        | Color    | Filled portion color                                                                      |
| ColorThumb       | Color    | Thumb color                                                                               |
| ColorThumbBorder | Color    | Thumb border color; default the track's                                                   |
| SizeBorderThumb  | Border   | Thumb border width; default the track's                                                   |
| RadiusThumb      | Radius   | Thumb corner radius; default half the thumb size, which draws a circle                    |

## Thumb Styling

The thumb has its own border color, border width and corner radius. The border
color and width fall back to the slider's own; the radius falls back to half the
thumb size, so an unset field keeps the theme's thumb: a full circle carrying
the track's border.

```go
func sliderThumbStylingDemo(t gui.Theme, app *ShowcaseApp) gui.View {
	return gui.Slider(gui.SliderCfg{
		ID:               "slider-thumb-styling",
		Value:            app.RangeValue,
		Min:              0,
		Max:              100,
		Sizing:           gui.FillFit,
		ColorThumbBorder: t.ColorAccent,
		// The literals are the demo: explicit pixels are what these
		// fields exist to take.
		SizeBorderThumb: gui.BorderPx(2), // ergonomics-audit:spacing — demo of an explicit border width
		RadiusThumb:     gui.RadiusSmall,
		OnChange: func(v float32, ctx gui.EventCtx) {
			appState(ctx.Window).RangeValue = v
			// The write acted on the event, so it is consumed
			// (#1594 review).
			ctx.Consume()
		},
	})
}
```

Keyboard focus draws the theme's focus ring around the thumb, not around the
whole control, so the glow follows the handle the arrow keys move.

The thumb stays inside the slider. Its center travels the track less half a
thumb at each end. A press maps to a value over the same span, so a press on the
center of the thumb gives the value that the thumb shows. A track that is not
longer than the thumb has no travel, and a press maps over the whole slider. A
shorter track cannot hold the thumb: it sits at the track's start and overhangs
the far end.

## Events

| Callback | Signature               | Fired when    |
| -------- | ----------------------- | ------------- |
| OnChange | func(float32, EventCtx) | Value changes |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
