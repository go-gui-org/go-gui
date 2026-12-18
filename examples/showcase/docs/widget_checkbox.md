Checkbox with an optional label. `Checkbox` was called `Toggle` before #1483;
`Toggle`, `ToggleCfg` and `LabeledToggle` still compile as deprecated aliases
for one release.

## Usage

```go
gui.Checkbox(gui.CheckboxCfg{
    ID:       "accept",
    Label:    "Accept terms",
    Selected: app.Accepted,
    OnClick: func(ctx gui.EventCtx) {
        s := gui.State[App](ctx.Window)
        s.Accepted = !s.Accepted
    },
})
```

The checkbox does not flip itself. `OnClick` runs on a left click and on Space,
and the app changes the state that feeds `Selected`. Without `OnClick` the
checkbox shows no hover and ignores input.

## Custom Check Text

```go
gui.Checkbox(gui.CheckboxCfg{
    ID:           "star",
    TextSelect:   "★",
    TextUnselect: "☆",
    Selected:     app.Starred,
})
```

## Key Properties

| Property      | Type         | Description                            |
| ------------- | ------------ | -------------------------------------- |
| Label         | string       | Label text beside the checkbox         |
| Selected      | bool         | Checked state                          |
| TextSelect    | string       | Text when selected (default "✓")       |
| TextUnselect  | string       | Text when unselected (default: none)   |
| MinWidth      | float32      | Minimum width of box and label         |
| Size          | Opt[float32] | Edge of the square box (theme default) |
| FocusDisabled | bool         | Opt out of default-on focus            |
| Sound         | SoundCue     | Replaces the toggle on/off cue         |
| SoundDisabled | bool         | Mute the toggle cue                    |
| Disabled      | bool         | Stops all input, dims the checkbox     |
| Invisible     | bool         | Takes no space and draws nothing       |

## Appearance

| Property       | Type      | Description                                                                                     |
| -------------- | --------- | ----------------------------------------------------------------------------------------------- |
| Padding        | Padding   | Inner padding                                                                                   |
| Radius         | Radius    | Corner radius                                                                                   |
| SizeBorder     | Border    | Border width                                                                                    |
| Color          | Color     | Background color (resting only; hover, press and focus come from `Colors.Base`, else the theme) |
| Colors         | ColorSet  | Per-state colors: Base, Hover, Click, Focus, Border, BorderFocus                                |
| ColorSelect    | Color     | Box fill while selected                                                                         |
| TextStyle      | TextStyle | Check mark text styling                                                                         |
| TextStyleLabel | TextStyle | Label text styling                                                                              |

## Events

| Callback  | Signature      | Fired when                        |
| --------- | -------------- | --------------------------------- |
| OnClick   | func(EventCtx) | Left click, or Space with focus   |
| OnKeyDown | func(EventCtx) | A key other than Space is pressed |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
