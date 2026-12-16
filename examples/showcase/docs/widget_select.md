Dropdown selector with single or multi-select. Each option has a `Label` (the
text shown) and a `Value` (what `Selected` and `OnSelect` carry), so app state
can hold a stable key and not the display text.

Use Select to pick one or many values from a fixed list, with optional
subheadings. To pick one value by typing to filter the list, use Combobox.

For a plain string list, use `Items`. Each string is both label and value. An
`Items` string with the prefix "---" renders as a subheading.

## Usage

```go
gui.Select(gui.SelectCfg{
    ID:       "lang",
    Selected: app.Selected,
    Items:    []string{"Go", "Rust", "Zig"},
    OnSelect: func(sel []string, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Selected = sel
    },
})
```

## Multi-Select

```go
gui.Select(gui.SelectCfg{
    ID:             "tags",
    Placeholder:    "Choose tags...",
    SelectMultiple: true,
    Items:          []string{"alpha", "beta", "stable"},
    OnSelect: func(sel []string, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Tags = sel
    },
})
```

## Label/Value Options

```go
gui.Select(gui.SelectCfg{
    ID:       "runtime",
    Selected: app.Runtime, // for example []string{"typescript_node"}
    Options: []gui.SelectOption{
        gui.NewSelectOption("Go", "go"),
        gui.NewSelectSubheading("TypeScript"),
        gui.NewSelectOption("TypeScript (Node.js)", "typescript_node"),
        gui.NewSelectOption("TypeScript (Bun)", "typescript_bun"),
    },
    OnSelect: func(sel []string, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Runtime = sel // values
    },
})
```

`SelectOption.Icon` draws an icon before the label in the dropdown row, as on a
Combobox. On a Select the icon sits between the check mark and the label; a
Combobox row has no check mark. The closed field shows the label only.

## Type-Ahead

With the select focused, type the first letters of an option to move the
highlight to it. The match ignores case and skips subheadings. While the list is
open, letters typed within a second of each other build a longer prefix ("bl"
finds "Blueberry" past "Banana"). After a pause, or after the list closes, the
next letter starts a new search. The same letter typed again moves to the next
option that starts with it. The search wraps from the last option to the first.

A closed select opens when a typed letter matches an option, and ignores a
letter that matches nothing. Type-ahead moves the highlight only. It does not
filter the list or change the selection: press Enter or click to pick the
option.

## SelectOption

| Field | Type    | Description                               |
| ----- | ------- | ----------------------------------------- |
| Label | string  | Text the user sees                        |
| Value | string  | What `Selected` and `OnSelect` carry      |
| Icon  | IconCfg | Icon before the label in the dropdown row |

| Constructor                   | Result                                  |
| ----------------------------- | --------------------------------------- |
| NewSelectOption(label, value) | An option                               |
| NewSelectSubheading(label)    | A section header. It cannot be selected |

## Key Properties

| Property       | Type           | Description                         |
| -------------- | -------------- | ----------------------------------- |
| Selected       | []string       | Values of the selected option(s)    |
| Items          | []string       | Label==Value list ("---" = subhead) |
| Options        | []SelectOption | Label/value choices; Items wins     |
| Placeholder    | string         | Hint text when empty                |
| SelectMultiple | bool           | Allow multi-select                  |
| NoWrap         | bool           | Clip text in multi-select mode      |
| MinWidth       | float32        | Minimum width                       |
| MaxWidth       | float32        | Maximum width                       |
| FloatZIndex    | int            | Z-order for dropdown overlay        |
| Sizing         | Sizing         | Combined axis sizing mode           |
| Disabled       | bool           | Disable interaction                 |
| Invisible      | bool           | Hide without removing from layout   |

## Appearance

| Property         | Type      | Description                                      |
| ---------------- | --------- | ------------------------------------------------ |
| Padding          | Padding   | Inner padding                                    |
| Radius           | Radius    | Corner radius                                    |
| SizeBorder       | Border    | Border width                                     |
| Color            | Color     | Resting fill only; wins over Colors.Base         |
| Colors           | ColorSet  | Per-state colors: fill, hover, focus, border ... |
| ColorSelect      | Color     | Selected item highlight                          |
| TextStyle        | TextStyle | Option text styling                              |
| SubheadingStyle  | TextStyle | Subheading text styling                          |
| PlaceholderStyle | TextStyle | Placeholder text styling                         |

## Events

| Callback  | Signature                | Fired when                               |
| --------- | ------------------------ | ---------------------------------------- |
| OnSelect  | func([]string, EventCtx) | Selection changes; gets values           |
| OnKeyDown | func(EventCtx)           | A key the select does not use is pressed |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
