Resizable two-pane split with a draggable divider handle. Supports horizontal
and vertical orientation, keyboard navigation, pane collapse, and optional
collapse buttons.

## Usage

```go
gui.Splitter(gui.SplitterCfg{
    ID:          "split",
    Ratio:       gui.SomeF(0.3),
    Orientation: gui.SplitterHorizontal,
    First:  gui.SplitterPaneCfg{Content: []gui.View{left}},
    Second: gui.SplitterPaneCfg{Content: []gui.View{right}},
    OnChange: func(ratio float32, c gui.SplitterCollapsed,
        ctx gui.EventCtx) {
        s := gui.State[App](ctx.Window)
        s.Ratio = ratio
        s.Collapsed = c
    },
})
```

## Collapsible Panes

```go
gui.Splitter(gui.SplitterCfg{
    ID:                  "split",
    ShowCollapseButtons: true,
    First: gui.SplitterPaneCfg{
        Collapsible:   true,
        CollapsedSize: 0,
        MinSize:       100,
        Content:       []gui.View{sidebar},
    },
    Second: gui.SplitterPaneCfg{Content: []gui.View{main}},
    OnChange: onChange,
})
```

## Behaviour

- **Orientation.** `SplitterHorizontal` puts the panes side by side (first on
  the left) with a vertical handle, and `Ratio` splits the width.
  `SplitterVertical` stacks them (first on top), and `Ratio` splits the height.
- **State is yours.** The splitter does not store the ratio or the collapsed
  pane. `OnChange` reports the new values; pass them back as `Ratio` and
  `Collapsed`, or the handle snaps back. `OnChange` runs on each pointer move of
  a drag, so keep it cheap.
- **Limits.** `MinSize` and `MaxSize` (pixels, along the split axis) of both
  panes bound the ratio. `MaxSize` 0 is no limit. The ratio that `OnChange`
  reports is already clamped.
- **Collapse.** A pane collapses only if its `Collapsible` is set. It shrinks to
  `CollapsedSize` (0 means fully), unless the other pane's limits keep it
  larger. A drag or an arrow key clears the collapse and reports
  `SplitterCollapseNone`.
- **Keyboard.** Needs `Focusable` and an `ID`. The arrows that follow the split
  axis (Left/Right for horizontal, Up/Down for vertical) move the handle by
  `DragStep`, or by `DragStepLarge` with Shift. Home collapses the first pane,
  End the second, and Enter or Space toggles the collapse. These keys need
  `Collapsible` on the pane, not `ShowCollapseButtons`.
- **Sound.** Collapse and expand play the theme's `ToggleOn` and `ToggleOff`
  cues. A drag is silent. `Sound` overrides them and `SoundDisabled` mutes them.

## Key Properties

| Property            | Type                | Description                                   |
| ------------------- | ------------------- | --------------------------------------------- |
| ID                  | string              | Unique identifier                             |
| Orientation         | SplitterOrientation | Horizontal or vertical split                  |
| Sizing              | Sizing              | Combined axis sizing (default FillFill)       |
| Ratio               | Opt[float32]        | First pane's share, 0.0-1.0 (default 0.5)     |
| Collapsed           | SplitterCollapsed   | Which pane is collapsed                       |
| HandleSize          | Opt[float32]        | Handle thickness in pixels (theme: 9)         |
| DragStep            | Opt[float32]        | Arrow key step, as ratio (theme: 0.02)        |
| DragStepLarge       | Opt[float32]        | Shift+arrow step (theme: 0.10)                |
| ShowCollapseButtons | bool                | A button on the handle per Collapsible pane   |
| Focusable           | bool                | Take focus, so the keys work (off by default) |
| Sound               | SoundCue            | Replaces the collapse/expand cues             |
| SoundDisabled       | bool                | Mute the collapse/expand cues                 |
| Disabled            | bool                | Stops drag, keys and buttons                  |
| Invisible           | bool                | Takes no space and draws nothing              |

## SplitterPaneCfg (First / Second)

| Property      | Type    | Description                                          |
| ------------- | ------- | ---------------------------------------------------- |
| MinSize       | float32 | Minimum pane size in pixels, along the split axis    |
| MaxSize       | float32 | Maximum pane size in pixels (0 = no limit)           |
| Collapsible   | bool    | Allow pane collapse (button and Home/End/Enter keys) |
| CollapsedSize | float32 | Size when collapsed (0 = fully collapsed)            |
| Content       | []View  | Pane content                                         |

## Appearance

| Property        | Type     | Description                                           |
| --------------- | -------- | ----------------------------------------------------- |
| ColorHandle     | Color    | Handle resting fill only                              |
| ColorsHandle    | ColorSet | Handle fill per state (Base, Hover, Click) and Border |
| ColorGrip       | Color    | Grip indicator color                                  |
| ColorButton     | Color    | Collapse button resting fill only                     |
| ColorsButton    | ColorSet | Collapse button fill per state                        |
| ColorButtonIcon | Color    | Collapse button icon color                            |
| SizeBorder      | Border   | Handle border width                                   |
| Radius          | Radius   | Handle corner radius                                  |
| RadiusBorder    | Radius   | Collapse button and grip corner radius                |

## Events

| Callback | Signature                                  | Fired when                                                                   |
| -------- | ------------------------------------------ | ---------------------------------------------------------------------------- |
| OnChange | func(float32, SplitterCollapsed, EventCtx) | The user drags, presses a key or clicks a collapse button; ctx has no Layout |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

## Serialization

SplitterState has JSON struct tags and text-marshaled enums, so standard
`encoding/json` works directly.

```go
// Save
state := gui.SplitterStateNormalize(gui.SplitterState{
    Ratio:     ratio,
    Collapsed: collapsed,
})
data, _ := json.Marshal(state)
// → {"ratio":0.3,"collapsed":"first"}

// Restore
var restored gui.SplitterState
json.Unmarshal(data, &restored)
```

Call SplitterStateNormalize before saving to clamp ratio to [0,1].

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
