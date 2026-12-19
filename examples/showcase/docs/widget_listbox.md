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

Plain rows are one line of text, so they share one height. For rows that your
app builds on its own, with no selection from the list, use `VirtualList`. See
the Virtual List page.

## Custom Rows

`ItemView` builds the content of each selectable row. It can return any view: a
`Row` with an icon, a title and a second line of text, for example.

```go
gui.Listbox(gui.ListboxCfg{
    ID:          "folders",
    MaxHeight:   260,
    Data:        app.Folders,
    SelectedIDs: app.Selected,
    ItemView: func(opt gui.ListboxOption, st gui.ListboxRowState) gui.View {
        t := gui.CurrentTheme()
        return gui.Row(gui.ContainerCfg{
            Sizing:     gui.FillFit,
            Padding:    gui.NoPadding,
            SizeBorder: gui.NoBorder,
            Content: []gui.View{
                gui.Text(gui.TextCfg{Text: gui.IconFolder, TextStyle: t.TextStyleIconMedium}),
                gui.Column(gui.ContainerCfg{
                    Sizing:     gui.FillFit,
                    Padding:    gui.NoPadding,
                    SizeBorder: gui.NoBorder,
                    Content: []gui.View{
                        gui.Text(gui.TextCfg{Text: opt.Name}),
                        gui.Text(gui.TextCfg{Text: opt.Value, TextStyle: t.TextStyleSecondary}),
                    },
                }),
            },
        })
    },
    OnSelect: func(ids []string, ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Selected = ids
    },
})
```

- The list keeps the row: fill, hover, focus ring, padding, click, drag, keys
  and the accessibility label (`ListboxOption.Name`). `ItemView` fills the
  inside only.
- Set no height. The list measures each row it builds, so rows may differ in
  height and wrapped text is fine. The first frame uses an estimate and the list
  then corrects the scroll position without a jump. An image that changes size
  when it loads is measured again on the next frame. Give an `Image` a fixed
  `Width` and `Height` to keep the height stable.
- `ListboxRowState` tells the row if it is `Selected` or `Focused`, and its
  `Index` in `Data` (subheadings count). Subheadings never call `ItemView`.
- Keep the content non-interactive. Keyboard focus belongs to the list, and a
  child that consumes a click stops the row from selecting.
- An `ID` set inside the content must be unique in the window. Build it from the
  option, for example `ScopeID(opt.ID, "detail")`.
- `ItemView` runs once for each built row on each frame. Keep it cheap.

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

| Property      | Type                                      | Description                                                  |
| ------------- | ----------------------------------------- | ------------------------------------------------------------ |
| SelectedIDs   | []string                                  | Selected item IDs; app-owned                                 |
| Items         | []string                                  | Simple string list (alt. to Data)                            |
| Data          | []ListboxOption                           | Rows (ID, Name, Value); NewListboxSubheading makes a caption |
| ItemView      | func(ListboxOption, ListboxRowState) View | Builds each selectable row's content; rows are measured      |
| Multiple      | bool                                      | Allow multi-select                                           |
| Height        | float32                                   | Fixed height (activates virtualization)                      |
| MinWidth      | float32                                   | Minimum width                                                |
| MaxWidth      | float32                                   | Maximum width                                                |
| MinHeight     | float32                                   | Minimum height                                               |
| MaxHeight     | float32                                   | Maximum height                                               |
| Reorderable   | bool                                      | Drag or Alt+arrow reorder; needs OnReorder                   |
| Sizing        | Sizing                                    | Combined axis sizing mode                                    |
| Disabled      | bool                                      | Disable interaction                                          |
| Invisible     | bool                                      | Takes no space and draws nothing                             |
| FocusDisabled | bool                                      | Opt out of default-on focus                                  |
| Sound         | SoundCue                                  | Row-activation cue                                           |
| SoundDisabled | bool                                      | Suppress row sounds                                          |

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
