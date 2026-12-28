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

## Value, Range and Keys

The slider keeps no value. `OnChange` runs on each pointer move of a drag, on a
click on the track, on a key and on a wheel step. Set `Value` from it, or the
thumb snaps back. Without `OnChange`, the slider ignores input.

With both `Min` and `Max` at 0, the range is 0 to 100. A `Max` not above `Min`
is logged and set to `Min+1`. `Step` (default 1) moves the value for an arrow
key or a wheel notch. A drag or click is not snapped to it: it gives any value
in the range, or whole numbers with `RoundValue`. With focus, Left and Down
lower the value, Right and Up raise it, and Home and End go to the ends. A key
that cannot move the value plays the theme's error cue, unless `SoundDisabled`
is set. A key with a modifier does nothing.

## Custom Look

`Look` replaces the stock track and thumb with views you build, and the slider
keeps its drag, keys, wheel and screen-reader value. It runs during layout
generation, under the frame lock, with the interaction state and the value as a
fraction of the range. It returns `SliderParts{Track, Fill, Handle}`. `Track`
stays in the layout flow and sets its own size. `Fill` and `Handle` sit outside
the flow; give them a fixed or fit size across the track. The slider centers
them on the track, puts the center of `Handle` at the value, and runs `Fill`
from the track start to that center. With `Look` set, the color, border, radius,
thumb size and thumb styling fields and the focus ring are not used. See
`examples/custom_controls/`.

## Key Properties

| Property      | Type                              | Description                                         |
| ------------- | --------------------------------- | --------------------------------------------------- |
| Value         | float32                           | Current value                                       |
| Min           | float32                           | Range minimum (0 with Max 0 = 0..100)               |
| Max           | float32                           | Range maximum (0 with Min 0 = 100)                  |
| Step          | float32                           | Key and wheel step (default 1); drag is not snapped |
| Vertical      | bool                              | Vertical orientation                                |
| RoundValue    | bool                              | Round to whole numbers (drag, click, keys)          |
| ThumbSize     | float32                           | Thumb diameter                                      |
| Size          | float32                           | Track thickness                                     |
| Width         | float32                           | Fixed width                                         |
| Height        | float32                           | Fixed height                                        |
| Sizing        | Sizing                            | Combined axis sizing mode                           |
| Disabled      | bool                              | Stops all input                                     |
| FocusDisabled | bool                              | Opt out of default-on focus                         |
| SoundDisabled | bool                              | Mute the error cue at a bound                       |
| Label         | string                            | Label above the slider                              |
| Look          | func(SliderLookState) SliderParts | Custom track, fill and handle                       |
| Invisible     | bool                              | Takes no space and draws nothing                    |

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
whole control, so the glow follows the handle the arrow keys move. A click or a
drag shows no ring. A `Look` reads `FocusVisible` for the same behavior.

The thumb stays inside the slider. Its center travels the track less half a
thumb at each end. A press maps to a value over the same span, so a press on the
center of the thumb gives the value that the thumb shows. A track that is not
longer than the thumb has no travel, and a press maps over the whole slider. A
shorter track cannot hold the thumb: it sits at the track's start and overhangs
the far end.

## Events

| Callback | Signature               | Fired when                                             |
| -------- | ----------------------- | ------------------------------------------------------ |
| OnChange | func(float32, EventCtx) | Drag move, click, key or wheel step; ctx has no Layout |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
