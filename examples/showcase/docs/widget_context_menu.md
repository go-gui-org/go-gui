Right-click context menu that opens at the cursor position. Wraps any content
view and intercepts right-click to show a floating menu. Supports submenus,
separators, subtitles, and keyboard navigation.

## Usage

```go
gui.ContextMenu(w, gui.ContextMenuCfg{
    ID:     "ctx",
    Sizing: gui.FillFit,
    Items: []gui.MenuItemCfg{
        {ID: "cut", Text: "Cut"},
        {ID: "copy", Text: "Copy"},
        {ID: "paste", Text: "Paste"},
        gui.MenuSeparator(),
        {ID: "delete", Text: "Delete"},
    },
    Action: func(id string, ctx gui.EventCtx) {
        // handle selected item
    },
    Content: []gui.View{
        gui.Text(gui.TextCfg{Text: "Right-click here"}),
    },
})
```

## Opening and Closing

A right press on the content opens the menu at the pointer. Any other press on
the content closes it, and so does a click outside or Escape. The menu flips to
stay in the window. When it closes, focus goes back to the widget that had it.

`OnAnyClick` runs first, on a press of any button. If it consumes the event
(`ctx.Consume()`), the menu does not open and stays as it is. Its `MouseX` and
`MouseY` are relative to the content wrapper.

`Action` runs with the chosen item's ID, after the item's own `Action`. The menu
has closed by then. An item with a `Submenu` calls them too, when it opens the
submenu, and the menu stays open. A pick of an item with `KeepOpen` also leaves
it open. Set `Icon` on an item to draw a glyph or an SVG before its label. See
the Menus guide. Item IDs must be unique across the whole tree, or `ContextMenu`
panics. `Padding`, `Width`, `Height`, `Sizing`, `HAlign` and `VAlign` size and
place the wrapper around `Content`; they do not change the menu.

## With Submenus

```go
gui.ContextMenu(w, gui.ContextMenuCfg{
    ID:     "ctx-fmt",
    Sizing: gui.FillFit,
    Items: []gui.MenuItemCfg{
        gui.MenuSubtitle("Edit"),
        {ID: "cut", Text: "Cut"},
        {ID: "copy", Text: "Copy"},
        gui.MenuSeparator(),
        gui.MenuSubmenu("format", "Format", []gui.MenuItemCfg{
            {ID: "bold", Text: "Bold"},
            {ID: "italic", Text: "Italic"},
        }),
    },
    Action: func(id string, ctx gui.EventCtx) {},
    Content: []gui.View{...},
})
```

## Key Properties

| Property    | Type            | Description                                    |
| ----------- | --------------- | ---------------------------------------------- |
| ID          | string          | Unique identifier                              |
| Items       | []MenuItemCfg   | Menu items to display                          |
| Content     | []View          | Child views wrapped by context menu            |
| FloatZIndex | int             | Z-order of the open menu                       |
| Sizing      | Sizing          | Container sizing mode                          |
| Width       | float32         | Wrapper width                                  |
| Height      | float32         | Wrapper height                                 |
| HAlign      | HorizontalAlign | Horizontal content alignment                   |
| VAlign      | VerticalAlign   | Vertical content alignment                     |
| Padding     | Padding         | Inset of Content in the wrapper (not the menu) |

## Appearance

| Property          | Type         | Description                                 |
| ----------------- | ------------ | ------------------------------------------- |
| Color             | Color        | Resting fill only; wins over Colors.Base    |
| Colors            | ColorSet     | Per-state colors; Border is the menu border |
| ColorSelect       | Color        | Highlighted item color                      |
| ColorTextOnSelect | Color        | Text color over the highlighted item        |
| SizeBorder        | Border       | Border width                                |
| Radius            | Radius       | Menu corner radius                          |
| RadiusMenuItem    | Radius       | Item corner radius                          |
| TextStyle         | TextStyle    | Menu item text styling                      |
| TextStyleSubtitle | TextStyle    | Subtitle text styling                       |
| PaddingMenuItem   | Padding      | Menu item padding                           |
| PaddingSubmenu    | Padding      | Submenu padding                             |
| SpacingSubmenu    | Spacing      | Submenu item spacing                        |
| WidthSubmenuMin   | Opt[float32] | Minimum submenu width                       |
| WidthSubmenuMax   | Opt[float32] | Maximum submenu width                       |

## Events

| Callback   | Signature              | Fired when                                                                    |
| ---------- | ---------------------- | ----------------------------------------------------------------------------- |
| Action     | func(string, EventCtx) | An item is chosen, after its own Action                                       |
| OnAnyClick | func(EventCtx)         | A press of any button on the content, before the menu logic; Consume stops it |

## Menu Item Helpers

| Helper                               | Description                     |
| ------------------------------------ | ------------------------------- |
| MenuItemText(id, text)               | Standard menu item              |
| MenuSeparator()                      | Horizontal divider              |
| MenuSubtitle(text)                   | Non-interactive section heading |
| MenuSubmenu(id, text, []MenuItemCfg) | Nested submenu                  |

## Disabled Items

Set `Disabled` on a `MenuItemCfg` to grey an item that does not apply now, such
as `{ID: "paste", Text: "Paste", Disabled: !canPaste}`. The item ignores input,
and its submenu cannot be used.

## Keyboard Navigation

| Key         | Action                           |
| ----------- | -------------------------------- |
| Escape      | Close menu                       |
| Up / Down   | Move selection                   |
| Enter/Space | Activate selected item           |
| Right       | Open submenu                     |
| Left        | Close submenu / return to parent |
