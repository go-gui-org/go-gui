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

## Selection and Keys

The list keeps no selection. `OnSelect` runs with the new list of selected IDs
on a click, and on Enter or Space for the highlighted row. A single list reports
that one ID. With `Multiple`, a click on a selected row removes it and a click
on another row adds it. Pass the result back as `SelectedIDs`.

Without `OnSelect`, rows ignore clicks and keys and show no hover. With focus,
Up, Down, Home, End, PageUp and PageDown move the highlight. Subheadings cannot
be selected or focused. `ListboxOption.ID` must be unique in the list. `Value`
is for the app; the list does not read it.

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

| Property      | Type            | Description                                                  |
| ------------- | --------------- | ------------------------------------------------------------ |
| SelectedIDs   | []string        | Selected item IDs; app-owned                                 |
| Items         | []string        | Simple string list (alt. to Data)                            |
| Data          | []ListboxOption | Rows (ID, Name, Value); NewListboxSubheading makes a caption |
| Multiple      | bool            | Allow multi-select                                           |
| Height        | float32         | Fixed height (activates virtualization)                      |
| MinWidth      | float32         | Minimum width                                                |
| MaxWidth      | float32         | Maximum width                                                |
| MinHeight     | float32         | Minimum height                                               |
| MaxHeight     | float32         | Maximum height                                               |
| Reorderable   | bool            | Drag or Alt+arrow reorder; needs OnReorder                   |
| Sizing        | Sizing          | Combined axis sizing mode                                    |
| Disabled      | bool            | Disable interaction                                          |
| Invisible     | bool            | Takes no space and draws nothing                             |
| FocusDisabled | bool            | Opt out of default-on focus                                  |
| Sound         | SoundCue        | Row-activation cue                                           |
| SoundDisabled | bool            | Suppress row sounds                                          |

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

| Callback  | Signature                                | Fired when                                               |
| --------- | ---------------------------------------- | -------------------------------------------------------- |
| OnSelect  | func([]string, EventCtx)                 | Row clicked, or Enter/Space on the highlighted row       |
| OnReorder | func(movedID, beforeID string, EventCtx) | A row is dropped in a new place, or moved with Alt+arrow |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
