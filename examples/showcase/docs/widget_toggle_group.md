A set of options that share one selection state. Each option draws as a toggle
button, switch, checkbox or radio. The group owns the option IDs, the a11y group
role and each option's selected state. Use it for a toolbar group such as text
alignment, a set of settings switches, or a checkbox list.

The app owns the selection. `OnSelect` reports the clicked option's value. For
single selection the app stores it in `Value`.

## Usage

```go
gui.ToggleGroupRow(gui.ToggleGroupCfg{
    ID:      "align",
    Kind:    gui.ToggleGroupButton,
    Variant: gui.ButtonGhost,
    Value:   app.Align,
    Options: []gui.ToggleOption{
        {Value: "left", Icon: gui.IconCfg{Glyph: gui.IconAlignLeft},
            A11YCfg: gui.A11YCfg{A11YLabel: "Align left"}},
        {Value: "right", Icon: gui.IconCfg{Glyph: gui.IconAlignRight},
            A11YCfg: gui.A11YCfg{A11YLabel: "Align right"}},
    },
    OnSelect: func(v string, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Align = v
        ctx.Consume()
    },
})
```

## Multiple Selection

With `Multiple`, the group reads `Values`. `OnSelect` still reports one value:
the app adds it to its set or removes it. A radio group is always single-select,
so `Multiple` has no effect on `ToggleGroupRadio`.

```go
gui.ToggleGroupColumn(gui.ToggleGroupCfg{
    ID:       "notify",
    Title:    "Notifications",
    Kind:     gui.ToggleGroupSwitch,
    Multiple: true,
    Values:   app.Notify,
    Items:    []string{"Email", "Push", "SMS"},
    OnSelect: func(v string, ctx gui.EventCtx) {
        s := gui.State[App](ctx.Window)
        if i := slices.Index(s.Notify, v); i >= 0 {
            s.Notify = slices.Delete(s.Notify, i, i+1)
        } else {
            s.Notify = append(s.Notify, v)
        }
        ctx.Consume()
    },
})
```

## Custom Layout

`Layout` gets one view per option, in order, and returns the view to put inside
the group box. Use it for a grid or a wrapping row. The group keeps its ID
scope, title and role.

```go
Layout: func(opts []gui.View) gui.View {
    return gui.Wrap(gui.ContainerCfg{
        Sizing:     gui.FillFit,
        Padding:    gui.NoPadding,
        SizeBorder: gui.NoBorder,
        Content:    opts,
    })
},
```

## Key Properties

| Property      | Type              | Description                                         |
| ------------- | ----------------- | --------------------------------------------------- |
| Kind          | ToggleGroupKind   | Radio (zero value), Checkbox, Switch or Button      |
| Value         | string            | Selected value, single selection                    |
| Values        | []string          | Selected values with Multiple                       |
| Multiple      | bool              | Any number of options selected; no effect on Radio  |
| Items         | []string          | Simple options, Label == Value; wins over Options   |
| Options       | []ToggleOption    | Label, Value, Icon (Button kind), A11YCfg, Disabled |
| Title         | string            | Group-box label in the top border                   |
| Layout        | func([]View) View | Arranges the option views inside the group box      |
| Variant       | ButtonVariant     | Look of an unselected Button-kind option            |
| Disabled      | bool              | Disable every option                                |
| Sizing        | Sizing            | Size mode of the group                              |
| MinWidth      | float32           | Least width of the group                            |
| MinHeight     | float32           | Least height of the group                           |
| FocusDisabled | bool              | Opt every option out of the default-on focus        |

## Appearance

| Property       | Type      | Description                                                        |
| -------------- | --------- | ------------------------------------------------------------------ |
| Padding        | Padding   | Inside the group box; unset takes the theme's large padding        |
| Spacing        | Spacing   | Gap between options; unset is Medium, or Small for the Button kind |
| SizeBorder     | Border    | Group-box border; NoBorder for a bare toolbar                      |
| ColorBorder    | Color     | Group-box border color                                             |
| TitleBG        | Color     | Patch behind the title                                             |
| TextStyleLabel | TextStyle | Option labels of the Radio, Checkbox and Switch kinds              |

## Events

| Callback | Signature              | Fired when                           |
| -------- | ---------------------- | ------------------------------------ |
| OnSelect | func(string, EventCtx) | An option is clicked; gets its Value |

## Sound

Each option plays its own control's cue. `Sound` overrides it for every option;
`SoundDisabled` silences them all.

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

A radio group reports `AccessRoleRadioGroup`; the other kinds report
`AccessRoleGroup`. Each option reports its own role and state: a selected radio
reports `AccessStateSelected`, and a selected checkbox, switch or toggle button
reports `AccessStateChecked`. The group's container carries `ID`, so `FindByID`
finds the group. Option IDs are `ScopeIDN(groupID, "opt", i)`, where `groupID`
is the resolved group ID: inside a parent scope it includes that scope, so read
it with `w.ResolveID`. An icon-only option needs `A11YLabel`. Give each option a
unique `Value`: options that share a value all show as selected.
