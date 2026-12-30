A button that opens a menu of actions. Click, Enter, Space or the Down key opens
it with the first item selected. The arrow keys move, Enter or Space chooses.
Choosing an item closes the menu and returns focus to the button. Escape does
the same.

## Usage

```go
gui.MenuButton(w, gui.MenuButtonCfg{
    ID:    "file",
    Label: "File",
    Items: []gui.MenuItemCfg{
        {ID: "new", Text: "New"},
        {ID: "open", Text: "Open"},
        gui.MenuSeparator(),
        {ID: "quit", Text: "Quit"},
    },
    Action: func(id string, ctx gui.EventCtx) {
        // id is the item the user chose.
    },
})
```

## Opening and Closing

Open and close from code with `MenuButtonShow(id, w)`,
`MenuButtonDismiss(id, w)` and `MenuButtonIsOpen(id, w)`. They take the
effective ID: read it with `w.ResolveID` when the button sits in a scope.

The menu closes itself on a choice, on Escape, and when focus leaves it (a press
on another focusable control, or Tab). `OnDismiss` runs after a self-close with
`DismissSelect`, `DismissEscape` or `DismissOutside`. It does not run when code
closes the menu. After a choice or Escape, focus returns to the button. After
`DismissOutside`, focus stays where the user sent it.

An item with a submenu opens it and keeps the menu open. So does an item with
`KeepOpen`, for which `OnDismiss` does not run. `Action` also runs for both.

Set `Icon` on a `MenuItemCfg` to draw a glyph or an SVG before its label. See
the Menus guide.

Items can be check or radio items (`MenuItemCheck`, `MenuItemRadio`). The app
owns the marks: toggle a checkbox, or set the chosen radio item and clear the
others, in `Action`, and build `Items` from that state. See the Menus guide.

## MenuButtonCfg Properties

| Property   | Type                   | Description                                    |
| ---------- | ---------------------- | ---------------------------------------------- |
| ID         | string                 | Identity; set it when code opens the menu      |
| Label      | string                 | Button text; a disclosure arrow follows it     |
| Icon       | IconCfg                | Icon before the label; icon-only if no Label   |
| Variant    | ButtonVariant          | Button look, as on `ButtonCfg`                 |
| Disabled   | bool                   | Greys the button; it does not open             |
| Items      | []MenuItemCfg          | Menu items; IDs unique across the tree         |
| Action     | func(string, EventCtx) | Runs with the chosen item ID, after its own    |
| A11YCfg    | A11YCfg                | Label and description of the button            |
| OverlayCfg | OverlayCfg             | Placement and dismiss behavior (see `Popover`) |

`OnDismiss` and the other `OverlayCfg` fields work as on `Popover`. The default
`Placement` is `PlacementBottomStart`: the menu hangs below the button, aligned
to its start edge.
