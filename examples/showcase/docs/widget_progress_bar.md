Determinate and indeterminate progress indicators with an optional percentage
readout and vertical orientation.

## Usage

```go
gui.ProgressBar(gui.ProgressBarCfg{
    ID:      "loading",
    Percent: 0.75,
    Sizing:  gui.FillFit,
})
```

## Indefinite

```go
gui.ProgressBar(gui.ProgressBarCfg{
    ID:         "sync",
    Indefinite: true,
    Sizing:     gui.FillFit,
})
```

## Key Properties

| Property   | Type    | Description                                              |
| ---------- | ------- | -------------------------------------------------------- |
| ID         | string  | Unique identifier (takes a generated ID when empty)      |
| Percent    | float32 | Progress 0.0–1.0, clamped; no animation between values   |
| Text       | string  | Accessible label only; not drawn                         |
| TextShow   | bool    | Show a "NN%" readout after the bar (off by default)      |
| Indefinite | bool    | Sweeping bar, 1.5 s a pass; ignores Percent and TextShow |
| Vertical   | bool    | Vertical orientation                                     |
| Disabled   | bool    | Dims the bar; it takes no input anyway                   |
| Invisible  | bool    | Takes no space and draws nothing                         |
| Sizing     | Sizing  | Combined axis sizing mode                                |
| Width      | float32 | Track width (0 = theme bar size)                         |
| Height     | float32 | Track height (0 = theme bar size)                        |
| MinWidth   | float32 | Minimum width                                            |
| MaxWidth   | float32 | Maximum width                                            |
| MinHeight  | float32 | Minimum height                                           |
| MaxHeight  | float32 | Maximum height                                           |

## Appearance

| Property       | Type      | Description                           |
| -------------- | --------- | ------------------------------------- |
| Color          | Color     | Track background color                |
| ColorBar       | Color     | Fill bar color                        |
| TextBackground | Color     | Fill behind the readout (theme: none) |
| TextPadding    | Padding   | Padding around the readout            |
| TextStyle      | TextStyle | Readout text styling                  |
| Radius         | Radius    | Corner radius of track and fill       |

The readout trails the bar and does not sit over it, so its contrast does not
depend on where the fill ends. `Percent` jumps to its new value; to animate it,
change it each frame from your own state. `Indefinite` starts its animation when
the bar first shows, so give the bar another `ID` to switch between modes.

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
