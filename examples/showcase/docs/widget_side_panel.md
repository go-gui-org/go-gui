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

## Content During the Slide

The content is laid out once, at the open width, and the moving box only reveals
it. A Fill-width child or a wrapped text keeps its rest size and line breaks
while the panel opens or closes. Only the siblings of the panel move.

A floating child (`Float: true`) anchors to the open-width box, not to the
moving panel, so it is placed as if the panel were open.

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

A zero `TweenDuration` with no `TweenEasing` is not the spring: both take their
defaults, a 300 ms tween. To get the spring, leave `TweenDuration` at zero and
set `TweenEasing` to any easing. The easing is not used in spring mode.

```go
gui.SidePanel(gui.SidePanelCfg{
    ID:          "sb",
    Open:        app.Open,
    TweenEasing: gui.EaseInOutCubic,
    Spring:      gui.SpringStiff,
    Content:     content,
})
```

A toggle while the panel is still sliding uses the spring in both modes, so the
slide turns without stopping. The panel starts in the state of `Open`, with no
animation on the first frame.

## Key Properties

| Property  | Type      | Description                                  |
| --------- | --------- | -------------------------------------------- |
| ID        | string    | Unique identifier                            |
| Open      | bool      | Target state; app-owned                      |
| Width     | float32   | Panel width (default 250)                    |
| Content   | []View    | Panel body; clipped, dropped while closed    |
| Sizing    | Sizing    | Fixed width, set the height (FixedFill)      |
| Side      | PanelSide | `PanelSideStart` (default) or `PanelSideEnd` |
| Disabled  | bool      | Dims the panel and its content               |
| Invisible | bool      | Takes no space and draws nothing             |

## Appearance

| Property | Type       | Description                          |
| -------- | ---------- | ------------------------------------ |
| Color    | Color      | Background color (theme panel color) |
| Shadow   | *BoxShadow | Drop shadow; see Box Shadows         |
| Radius   | float32    | Corner radius                        |
| Padding  | Padding    | Inset of the content (theme default) |

## Animation

| Property      | Type          | Description                                                                         |
| ------------- | ------------- | ----------------------------------------------------------------------------------- |
| Spring        | SpringCfg     | Spring animation config                                                             |
| TweenDuration | time.Duration | Tween duration (default 300ms)                                                      |
| TweenEasing   | EasingFn      | Easing function (default InOutCubic); set it with TweenDuration 0 to get the spring |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
