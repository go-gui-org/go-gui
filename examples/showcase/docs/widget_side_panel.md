Animated slide-out panel. Width animates between 0 and the configured width
using either a tween or spring animation. Takes only its Cfg; `w.Sidebar` is the
deprecated old form (#1508).

## Usage

```go
gui.SidePanel(gui.SidePanelCfg{
    ID:      "sb",
    Open:    app.SidePanelOpen,
    Width:   250,
    Content: []gui.View{navItems},
})
```

## End-Side Panel

Put the panel last in its `Row` and set `Side: gui.PanelSideEnd`. The parent
places the panel; `Side` only sets which edge the content stays at while the
panel slides. With `PanelSideEnd` the content stays at the outer edge and is cut
on the inner edge, so the panel slides in from the window edge. The side is
logical: under right-to-left text the end is the left side, and the `Row`
mirrors to match.

```go
gui.Row(gui.ContainerCfg{
    Sizing: gui.FillFill,
    Content: []gui.View{
        mainContent,
        gui.SidePanel(gui.SidePanelCfg{
            ID:      "details",
            Open:    app.DetailsOpen,
            Side:    gui.PanelSideEnd,
            Content: []gui.View{details},
        }),
    },
})
```

## Spring Animation

```go
gui.SidePanel(gui.SidePanelCfg{
    ID:            "sb",
    Open:          app.Open,
    TweenDuration: 0,
    Spring:        gui.SpringStiff,
    Content:       content,
})
```

## Key Properties

| Property  | Type      | Description                                  |
| --------- | --------- | -------------------------------------------- |
| ID        | string    | Unique identifier                            |
| Open      | bool      | Side panel visibility                        |
| Width     | float32   | Panel width (default 250)                    |
| Content   | []View    | Side panel content                           |
| Sizing    | Sizing    | Combined axis sizing (default FixedFill)     |
| Side      | PanelSide | `PanelSideStart` (default) or `PanelSideEnd` |
| Disabled  | bool      | Disable interaction                          |
| Invisible | bool      | Hide without removing from layout            |

## Appearance

| Property | Type       | Description                  |
| -------- | ---------- | ---------------------------- |
| Color    | Color      | Background color             |
| Shadow   | *BoxShadow | Drop shadow; see Box Shadows |
| Radius   | float32    | Corner radius                |
| Padding  | Padding    | Inner padding                |

## Animation

| Property      | Type          | Description                          |
| ------------- | ------------- | ------------------------------------ |
| Spring        | SpringCfg     | Spring animation config              |
| TweenDuration | time.Duration | Tween duration (default 300ms)       |
| TweenEasing   | EasingFn      | Easing function (default InOutCubic) |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
