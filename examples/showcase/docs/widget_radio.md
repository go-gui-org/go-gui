Circular radio button for selecting one option. Typically used inside a radio
button group, but can be used standalone.

## Usage

```go
gui.Radio(gui.RadioCfg{
    ID:       "opt-go",
    Label:    "Go",
    Selected: app.Lang == "go",
    OnClick: func(ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Lang = "go"
    },
})
```

The radio does not select itself. `OnClick` runs on a left click and on Space,
and the app changes the state that feeds `Selected`. Without `OnClick` the radio
shows no hover and ignores input. For a set of options with one selection, use
the radio button group.

## Key Properties

| Property      | Type         | Description                        |
| ------------- | ------------ | ---------------------------------- |
| Label         | string       | Label text beside the radio circle |
| Selected      | bool         | Selection state                    |
| Size          | Opt[float32] | Circle diameter                    |
| Disabled      | bool         | Stops all input, dims the radio    |
| FocusDisabled | bool         | Opt out of default-on focus        |
| Sound         | SoundCue     | Replaces the selection cue         |
| SoundDisabled | bool         | Mute the selection cue             |
| Invisible     | bool         | Takes no space and draws nothing   |

## Appearance

| Property       | Type      | Description                                                                       |
| -------------- | --------- | --------------------------------------------------------------------------------- |
| Padding        | Padding   | Inset of circle and label                                                         |
| SizeBorder     | Border    | Border width                                                                      |
| Color          | Color     | Not drawn; use `Colors.Border`, ColorSelect and ColorUnselect                     |
| Colors         | ColorSet  | Per-state colors, drawn on the circle's border: Hover, Click, Border, BorderFocus |
| ColorSelect    | Color     | Fill color when selected                                                          |
| ColorUnselect  | Color     | Fill color when unselected                                                        |
| TextStyleLabel | TextStyle | Label text styling                                                                |

## Events

| Callback | Signature      | Fired when                      |
| -------- | -------------- | ------------------------------- |
| OnClick  | func(EventCtx) | Left click, or Space with focus |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
