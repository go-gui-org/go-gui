Editable dropdown with type-ahead filtering. Typing narrows the options list and
ignores case. Typing on a focused, closed combobox opens the list and starts the
filter. Selecting an option commits the value.

Use Combobox to pick one value by typing to filter the list. To pick one or many
values from a fixed list, or to group the list under subheadings, use Select.
Select's type-ahead moves the highlight and does not filter.

Each option has a `Label` (shown, and matched by the typed query) and a `Value`
(what `Value` and `OnSelect` carry). For a plain string list, use `Items`: each
string is both label and value.

## Selection and Keys

The combobox keeps no value. `OnSelect` runs with the `Value` of the chosen
option, on a click on a row or on Enter for the highlighted row, and the
dropdown closes after it. Set `Value` from it, or the field keeps its old text.
Without `OnSelect`, a click closes the list and Enter does nothing.

On a focused, closed field, Space, Enter, Up and Down open the list, and so does
typing. With the list open, Up and Down move the highlight, Backspace edits the
query, and Escape or Tab closes the list. The query holds up to 256 bytes. The
`OnSelect` context has no `Layout`.

## Usage

```go
gui.Combobox(gui.ComboboxCfg{
    ID:    "cb",
    Value: app.Value,
    Items: []string{"Go", "Rust", "Zig"},
    OnSelect: func(v string, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Value = v
    },
})
```

## Label/Value Options

Typing "node" matches the label "TypeScript (Node.js)". Selecting it sets
`Value` to "typescript_node", and the closed field shows the label.

```go
gui.Combobox(gui.ComboboxCfg{
    ID:          "runtime",
    Placeholder: "Search runtimes...",
    Value:       app.Runtime, // for example "typescript_node"
    Options: []gui.SelectOption{
        gui.NewSelectOption("Go", "go"),
        gui.NewSelectOption("TypeScript (Node.js)", "typescript_node"),
        gui.NewSelectOption("TypeScript (Bun)", "typescript_bun"),
    },
    OnSelect: func(v string, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Runtime = v // the value
    },
})
```

A Combobox has no subheadings. It leaves out any `NewSelectSubheading` option.

## Option Icons

`SelectOption.Icon` draws an icon before the label in the dropdown row. A glyph
icon uses the theme icon family at the row's text size and color, unless the
`IconCfg` names its own. An SVG icon keeps its own colors unless `IconCfg.Color`
is set. The closed field shows the label only.

```go
// placeOptions are options with an icon before each label.
func placeOptions() []gui.SelectOption {
	return []gui.SelectOption{
		{Label: "Home", Value: "home", Icon: gui.IconCfg{Glyph: gui.IconHome}},
		{Label: "Office", Value: "office", Icon: gui.IconCfg{Glyph: gui.IconBuilding}},
	}
}
```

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

## Virtualization

The dropdown always scrolls, and virtualizes its rows once
`MaxDropdownHeight > 0` caps the list. Scroll state is keyed by the widget's
ID + `".dropdown"`.

```go
gui.Combobox(gui.ComboboxCfg{
    ID:                "large-cb",
    MaxDropdownHeight: 200,
    Items:             largeList,
})
```

## SelectOption

| Field  | Type    | Description                               |
| ------ | ------- | ----------------------------------------- |
| Label  | string  | Text the user sees                        |
| Value  | string  | What `Value` and `OnSelect` carry         |
| Icon   | IconCfg | Icon before the label in the dropdown row |
| Detail | string  | Hint at the far end of the dropdown row   |

| Constructor                   | Result                                     |
| ----------------------------- | ------------------------------------------ |
| NewSelectOption(label, value) | An option                                  |
| NewSelectSubheading(label)    | A section header. A Combobox leaves it out |

## Key Properties

| Property          | Type           | Description                                 |
| ----------------- | -------------- | ------------------------------------------- |
| Value             | string         | Value of the current option                 |
| Placeholder       | string         | Hint text shown when empty                  |
| Items             | []string       | Label==Value options                        |
| Options           | []SelectOption | Label/value options; Items wins             |
| MaxDropdownHeight | float32        | Dropdown height cap (0: theme default)      |
| MinWidth          | float32        | Minimum width                               |
| MaxWidth          | float32        | Maximum width (field and dropdown)          |
| FloatZIndex       | int            | Z-order for dropdown overlay                |
| Sizing            | Sizing         | Size mode of the field                      |
| Disabled          | bool           | Stops all input, dims the field             |
| Label             | string         | Label above the field (also the a11y label) |
| FocusDisabled     | bool           | Opt out of default-on focus                 |
| Sound             | SoundCue       | Replaces the toggle cue                     |
| SoundDisabled     | bool           | Mute the toggle cue                         |

## Appearance

| Property             | Type       | Description                                                              |
| -------------------- | ---------- | ------------------------------------------------------------------------ |
| Padding              | Padding    | Inner padding                                                            |
| Radius               | Radius     | Corner radius                                                            |
| SizeBorder           | Border     | Border width                                                             |
| Shadow               | *BoxShadow | Box shadow of the field; nil draws none. The focus glow is drawn over it |
| Color                | Color      | Resting fill only; wins over Colors.Base                                 |
| Colors               | ColorSet   | Per-state colors: fill, hover, focus, border ...                         |
| ColorHighlight       | Color      | Selected row fill in the dropdown                                        |
| ColorHighlightSubtle | Color      | Tint behind the highlighted row                                          |
| TextStyle            | TextStyle  | Option text styling                                                      |
| PlaceholderStyle     | TextStyle  | Unset: TextStyle's font, size and spacing; color below the table         |

An unset `PlaceholderStyle` keeps a text color of your own at the theme's
placeholder alpha. The theme's text color, or none, takes the theme's
placeholder color. A gradient or stroke on `TextStyle` is not carried over.

## Events

| Callback | Signature              | Fired when                                                               |
| -------- | ---------------------- | ------------------------------------------------------------------------ |
| OnSelect | func(string, EventCtx) | Row clicked or Enter on the highlight; gets its value; ctx has no Layout |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
