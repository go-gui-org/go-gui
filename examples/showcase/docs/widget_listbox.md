Scrollable list with single or multi-select, optional subheadings, and
drag-reorder support.

## Usage

```go
gui.Listbox(gui.ListboxCfg{
    ID:          "lb",
    Multiple:    true,
    Height:      200,
    SelectedIDs: app.Selected,
    Data: []gui.ListboxOption{
        gui.NewListboxSubheading("hdr", "Languages"),
        gui.NewListboxOption("go", "Go", "go"),
        gui.NewListboxOption("rs", "Rust", "rust"),
    },
    OnSelect: func(ids []string, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Selected = ids
    },
})
```

## Reorderable List

```go
gui.Listbox(gui.ListboxCfg{
    ID:          "reorder",
    Reorderable: true,
    Data:        items,
    OnReorder: func(movedID, beforeID string, ctx gui.EventCtx) {
        reorderItems(movedID, beforeID, ctx.Window)
    },
})
```

## Virtualization

Renders only visible rows when height is constrained. The list always scrolls,
so `Height` or `MaxHeight > 0` is the only requirement. Scroll state is keyed by
the widget's string ID.

```go
gui.Listbox(gui.ListboxCfg{
    ID:        "virt-lb",
    MaxHeight: 200,
    Data:      items,
})
```

All rows of a `Listbox` have one height. For rows that your app builds, with
heights that differ (cards, messages, log lines), use `VirtualList`. See the
Virtual List page.

## Stdlib Data Binding

Use `Items []string` instead of `Data` for simple lists:

```go
gui.Listbox(gui.ListboxCfg{
    ID:    "simple",
    Items: []string{"Go", "Rust", "Zig"},
    OnSelect: func(ids []string, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Selected = ids
    },
})
```

When `Items` is set, `Data` is ignored.

## Key Properties

| Property      | Type            | Description                             |
| ------------- | --------------- | --------------------------------------- |
| SelectedIDs   | []string        | Selected item IDs                       |
| Items         | []string        | Simple string list (alt. to Data)       |
| Data          | []ListboxOption | Items (ID, Name, Value, IsSubhead)      |
| Multiple      | bool            | Allow multi-select                      |
| Height        | float32         | Fixed height (activates virtualization) |
| MinWidth      | float32         | Minimum width                           |
| MaxWidth      | float32         | Maximum width                           |
| MinHeight     | float32         | Minimum height                          |
| MaxHeight     | float32         | Maximum height                          |
| Reorderable   | bool            | Enable drag-reorder                     |
| Sizing        | Sizing          | Combined axis sizing mode               |
| Disabled      | bool            | Disable interaction                     |
| Invisible     | bool            | Hide without removing from layout       |
| FocusDisabled | bool            | Opt out of default-on focus             |
| Sound         | SoundCue        | Row-activation cue                      |
| SoundDisabled | bool            | Suppress row sounds                     |

## Appearance

| Property        | Type      | Description                                      |
| --------------- | --------- | ------------------------------------------------ |
| Padding         | Padding   | Inner padding                                    |
| Radius          | Radius    | Corner radius                                    |
| SizeBorder      | Border    | Border width                                     |
| Color           | Color     | Resting fill only; wins over Colors.Base         |
| Colors          | ColorSet  | Per-state colors: fill, hover, focus, border ... |
| ColorSelect     | Color     | Selected item highlight                          |
| TextStyle       | TextStyle | Item text styling                                |
| SubheadingStyle | TextStyle | Subheading text styling                          |

## Events

| Callback  | Signature                                | Fired when        |
| --------- | ---------------------------------------- | ----------------- |
| OnSelect  | func([]string, EventCtx)                 | Selection changes |
| OnReorder | func(movedID, beforeID string, EventCtx) | Item reordered    |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
