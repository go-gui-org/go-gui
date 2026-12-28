A button that stays pressed while it is on. Use it where each button keeps its
own on/off state, such as Bold and Italic on a toolbar. For one choice out of
several, use Segmented Control or a Toggle Group.

The app owns the state: `OnClick` flips a field, and the next frame draws the
button from it.

## Usage

```go
gui.ToggleButton(gui.ToggleButtonCfg{
    ID:       "bold",
    Icon:     gui.IconCfg{Glyph: gui.IconBold},
    Variant:  gui.ButtonGhost,
    Selected: app.Bold,
    A11YCfg:  gui.A11YCfg{A11YLabel: "Bold"},
    OnClick: func(ctx gui.EventCtx) {
        s := gui.State[App](ctx.Window)
        s.Bold = !s.Bold
        ctx.Consume()
    },
})
```

An icon-only button needs `A11YLabel`: an icon font glyph gives a screen reader
no name.

## Key Properties

| Property      | Type          | Description                                     |
| ------------- | ------------- | ----------------------------------------------- |
| Label         | string        | Button text                                     |
| Icon          | IconCfg       | Icon before the label; no Label makes icon-only |
| Selected      | bool          | On state                                        |
| Variant       | ButtonVariant | Look while not selected; Ghost suits a toolbar  |
| Disabled      | bool          | Disable interaction                             |
| FocusDisabled | bool          | Opt out of the default-on focus                 |

## Appearance

| Property   | Type     | Description                                                                       |
| ---------- | -------- | --------------------------------------------------------------------------------- |
| Colors     | ColorSet | Per-state colors. `Selected` is the fill while on; unset takes the subtle accent. |
| Padding    | Padding  | Inner padding; unset takes what Button takes                                      |
| SizeBorder | Border   | Border width; unset takes what Button takes                                       |
| Radius     | Radius   | Corner radius; unset takes what Button takes                                      |

## Events

| Callback | Signature      | Fired when                                 |
| -------- | -------------- | ------------------------------------------ |
| OnClick  | func(EventCtx) | Button clicked, or Space or Enter on focus |

## Sound

The click plays the theme's `ToggleOn` cue, or `ToggleOff` when the button is
selected. `Sound` overrides it; `SoundDisabled` silences it.

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

The button reports `AccessRoleToggleButton`. While selected it adds
`AccessStateChecked`, its pressed state. Each platform reads it as a toggle
button: `aria-pressed` on the web, the Toggle pattern on Windows, the toggle
subrole on macOS and `ROLE_TOGGLE_BUTTON` on Linux.
