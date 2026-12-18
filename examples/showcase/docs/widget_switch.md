Pill-shaped on/off toggle switch with a thumb that sits at the start (off) or
the end (on), and an optional label.

The switch does not flip itself. `OnClick` runs on a left click and on Space,
and the app changes the state that feeds `Selected`. Without `OnClick` the
switch shows no hover and ignores input.

## Usage

```go
gui.Switch(gui.SwitchCfg{
    ID:       "feature",
    Label:    "Enable feature",
    Selected: app.Enabled,
    OnClick: func(ctx gui.EventCtx) {
        s := gui.State[App](ctx.Window)
        s.Enabled = !s.Enabled
    },
})
```

## Key Properties

| Property      | Type         | Description                                       |
| ------------- | ------------ | ------------------------------------------------- |
| Label         | string       | Label text beside the switch                      |
| Selected      | bool         | On/off state                                      |
| Width         | Opt[float32] | Track width (theme default)                       |
| Height        | Opt[float32] | Track height (theme default); the track is a pill |
| FocusDisabled | bool         | Opt out of default-on focus                       |
| Sound         | SoundCue     | Replaces the toggle cue                           |
| SoundDisabled | bool         | Mute the toggle cue                               |
| Disabled      | bool         | Stops all input, dims the switch                  |
| Invisible     | bool         | Takes no space and draws nothing                  |

## Appearance

| Property       | Type      | Description                                                                                           |
| -------------- | --------- | ----------------------------------------------------------------------------------------------------- |
| Padding        | Padding   | Inset of the thumb in the track                                                                       |
| SizeBorder     | Border    | Border width                                                                                          |
| Color          | Color     | Track fill, on and off (resting only; hover, press and focus come from `Colors.Base`, else the theme) |
| Colors         | ColorSet  | Per-state colors: Base, Hover, Click, Focus, Border, BorderFocus                                      |
| ColorSelect    | Color     | Thumb color when on                                                                                   |
| ColorUnselect  | Color     | Thumb color when off                                                                                  |
| TextStyleLabel | TextStyle | Label text styling                                                                                    |

## Events

| Callback | Signature      | Fired when                      |
| -------- | -------------- | ------------------------------- |
| OnClick  | func(EventCtx) | Left click, or Space with focus |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
