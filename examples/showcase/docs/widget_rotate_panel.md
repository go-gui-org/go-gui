Rotate child content by quarter turns (90° increments). Returns the child
directly when turns == 0 (no rotation). Negative values and values > 3 are
normalized (mod 4).

## Usage

```go
gui.RotatePanel(gui.RotatePanelCfg{
    QuarterTurns: 1,
    Content:      gui.Text(gui.TextCfg{Text: "Sideways"}),
})
```

## Vertical Label

```go
gui.RotatePanel(gui.RotatePanelCfg{
    QuarterTurns: 3,
    Content: gui.Text(gui.TextCfg{
        Text:      "Y Axis",
        TextStyle: t.TextStyleTitleSmall,
    }),
})
```

## Key Properties

| Property     | Type | Description                         |
| ------------ | ---- | ----------------------------------- |
| QuarterTurns | int  | Number of 90° clockwise turns (0–3) |
| Content      | View | Single child view to rotate         |

## Behavior

| Turns | Angle | Dimensions |
| ----- | ----- | ---------- |
| 0     | 0°    | unchanged  |
| 1     | 90°   | w ↔ h swap |
| 2     | 180°  | unchanged  |
| 3     | 270°  | w ↔ h swap |

Content is clipped to the rotated bounds. Sizing is always FitFit — the rotated
box measures to its child size (swapping width/height for odd quarter turns).

The layout sizes the content of a turned panel first, then swaps the panel. The
rows, columns, grids and text around the panel are sized once, with the size the
panel keeps. A turned panel takes no Fill space, and a Fit grid track or a Fit
parent shrinks to it.
