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

## Option Details

`SelectOption.Detail` draws a hint at the far end of the dropdown row (the
right, or the left in right-to-left layout), in the secondary text role. The
closed field shows the label only. Type-ahead and the Combobox filter match the
label, not the detail. A detail that does not fit is clipped.

```go
// runtimeOptions are options with a hint at the far end of each row.
func runtimeOptions() []gui.SelectOption {
	return []gui.SelectOption{
		{Label: "Go", Value: "go", Detail: "compiled"},
		{Label: "Python", Value: "python", Detail: "interpreted"},
	}
}
```

## Selection

The select keeps no selection. `OnSelect` runs with the new list of selected
`Value`s when the user picks an option, by click or by Enter on the highlighted
row. A single select reports one value and closes the list. With
`SelectMultiple`, a pick on a selected option removes it, a pick on another adds
it, and the list stays open. Pass the result back as `Selected`. Without
`OnSelect`, a pick does nothing. With `SelectMultiple` the field shows the
selected labels joined with commas; `NoWrap` keeps them on one line.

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

| Field  | Type    | Description                               |
| ------ | ------- | ----------------------------------------- |
| Label  | string  | Text the user sees                        |
| Value  | string  | What `Selected` and `OnSelect` carry      |
| Icon   | IconCfg | Icon before the label in the dropdown row |
| Detail | string  | Hint at the far end of the dropdown row   |

| Constructor                   | Result                                  |
| ----------------------------- | --------------------------------------- |
| NewSelectOption(label, value) | An option                               |
| NewSelectSubheading(label)    | A section header. It cannot be selected |

## Key Properties

| Property        | Type           | Description                         |
| --------------- | -------------- | ----------------------------------- |
| Selected        | []string       | Values of the selected option(s)    |
| Items           | []string       | Label==Value list ("---" = subhead) |
| Options         | []SelectOption | Label/value choices; Items wins     |
| Placeholder     | string         | Hint text when empty                |
| SelectMultiple  | bool           | Allow multi-select                  |
| NoWrap          | bool           | Clip the field text to one line     |
| NoMinWidthFloor | bool           | Drop the theme minimum field width  |
| FocusDisabled   | bool           | Opt out of default-on focus         |
| Label           | string         | Label above the field               |
| Sound           | SoundCue       | Replaces the field and option cues  |
| SoundDisabled   | bool           | Mute the field and option cues      |
| MinWidth        | float32        | Minimum width (theme floor when 0)  |
| MaxWidth        | float32        | Maximum width                       |
| FloatZIndex     | int            | Z-order for dropdown overlay        |
| Sizing          | Sizing         | Combined axis sizing mode           |
| Disabled        | bool           | Disable interaction                 |
| Invisible       | bool           | Takes no space and draws nothing    |

## Appearance

| Property          | Type       | Description                                                              |
| ----------------- | ---------- | ------------------------------------------------------------------------ |
| Padding           | Padding    | Inner padding                                                            |
| Radius            | Radius     | Corner radius                                                            |
| SizeBorder        | Border     | Border width                                                             |
| Shadow            | *BoxShadow | Box shadow of the field; nil draws none. The focus glow is drawn over it |
| Color             | Color      | Resting fill only; wins over Colors.Base                                 |
| Colors            | ColorSet   | Per-state colors: fill, hover, focus, border ...                         |
| ColorSelect       | Color      | Fill of the highlighted row; set, it replaces the theme wash             |
| ColorSelectSubtle | Color      | Fill of the highlighted row; wins over ColorSelect                       |
| TextStyle         | TextStyle  | Option text styling                                                      |
| SubheadingStyle   | TextStyle  | Subheading text styling                                                  |
| PlaceholderStyle  | TextStyle  | Unset: TextStyle's font, size and spacing; color below the table         |

An unset `PlaceholderStyle` keeps a text color of your own at the theme's
placeholder alpha. The theme's text color, or none, takes the theme's
placeholder color. A gradient or stroke on `TextStyle` is not carried over.

## Events

| Callback  | Signature                | Fired when                               |
| --------- | ------------------------ | ---------------------------------------- |
| OnSelect  | func([]string, EventCtx) | An option is picked; gets the new values |
| OnKeyDown | func(EventCtx)           | A key the select does not use is pressed |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
