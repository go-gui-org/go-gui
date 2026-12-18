Grouped radio buttons in row or column layout with optional group-box border and
title.

## Usage

```go
gui.RadioButtonGroupColumn(gui.RadioButtonGroupCfg{
    Value:   app.Lang,
    Title:   "Language",
    Options: []gui.RadioOption{
        gui.NewRadioOption("Go", "go"),
        gui.NewRadioOption("Rust", "rust"),
    },
    OnSelect: func(v string, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Lang = v
    },
})
```

The group keeps no selection. `OnSelect` runs with the `Value` of the clicked
option, also when that option is already selected. Set `Value` from it, or the
old option stays marked. A `Value` that no option holds marks none.

## Horizontal Layout

```go
gui.RadioButtonGroupRow(gui.RadioButtonGroupCfg{
    Value:   app.Size,
    Options: []gui.RadioOption{
        gui.NewRadioOption("S", "s"),
        gui.NewRadioOption("M", "m"),
        gui.NewRadioOption("L", "l"),
    },
    OnSelect: func(v string, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Size = v
    },
})
```

## Stdlib Data Binding

Use `Items []string` when label equals value:

```go
gui.RadioButtonGroupColumn(gui.RadioButtonGroupCfg{
    Value:   "go",
    Items:   []string{"go", "rust", "zig"},
    OnSelect: func(v string, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Lang = v // pass it back as Value
    },
})
```

When `Items` is set, `Options` is ignored.

## Key Properties

| Property      | Type          | Description                          |
| ------------- | ------------- | ------------------------------------ |
| Value         | string        | Selected value; app-owned            |
| Items         | []string      | Simple string list (alt. to Options) |
| Options       | []RadioOption | Available choices (Label + Value)    |
| Title         | string        | Group-box label                      |
| TitleBG       | Color         | Border-eraser background for title   |
| MinWidth      | float32       | Minimum width                        |
| MinHeight     | float32       | Minimum height                       |
| Sizing        | Sizing        | Size mode of the group               |
| Disabled      | bool          | Stops input on every option          |
| FocusDisabled | bool          | Opt out of default-on focus          |
| Sound         | SoundCue      | Replaces the selection cue           |
| SoundDisabled | bool          | Mute the selection cue               |

## Appearance

| Property    | Type    | Description               |
| ----------- | ------- | ------------------------- |
| Padding     | Padding | Inner padding             |
| Spacing     | Spacing | Gap between radio buttons |
| SizeBorder  | Border  | Group border width        |
| ColorBorder | Color   | Group border color        |

## Factories

| Function                    | Layout              |
| --------------------------- | ------------------- |
| RadioButtonGroupColumn(cfg) | Vertical (stacked)  |
| RadioButtonGroupRow(cfg)    | Horizontal (inline) |

## Events

| Callback | Signature              | Fired when                                     |
| -------- | ---------------------- | ---------------------------------------------- |
| OnSelect | func(string, EventCtx) | An option is clicked, even if already selected |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.

## Toggle Group

A radio button group is a Toggle Group of kind `ToggleGroupRadio`. Use
`ToggleGroupRow` or `ToggleGroupColumn` for per-option `Disabled`, a custom
`Layout`, or options drawn as toggle buttons, switches or checkboxes.
