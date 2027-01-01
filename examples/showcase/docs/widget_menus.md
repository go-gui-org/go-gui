Horizontal menubar with keyboard navigation (arrow keys, Enter/Space to select,
Escape to close), nested submenus, separators, and subtitles. `Menubar` is the
only factory. For a standalone vertical menu, use `ContextMenu`; it builds the
same items.

## Menubar Usage

```go
gui.Menubar(w, gui.MenubarCfg{
    ID:      "mb",
    Items: []gui.MenuItemCfg{
        gui.MenuSubmenu("file", "File", []gui.MenuItemCfg{
            gui.MenuItemText("new", "New"),
            gui.MenuItemText("open", "Open"),
            gui.MenuSeparator(),
            gui.MenuItemText("quit", "Quit"),
        }),
    },
    Action: func(id string, ctx gui.EventCtx) {
        // handle menu action
    },
})
```

## Behaviour

- **Action order.** Choosing an item runs the item's `Action`, then
  `MenubarCfg.Action` with the item's `ID`. Neither gets a `Layout` in its
  `EventCtx`. A click chooses an item when the button is released over it.
- **Submenus.** A click on an item with a `Submenu` opens it and calls the
  actions; the menu stays open. A leaf item closes the menu, unless it sets
  `KeepOpen`. An action that moves focus closes the menu for any item.
- **Keyboard.** The bar is focusable. Left/Right move along the bar, Up/Down
  move in a submenu, Enter and Space choose, Escape closes.
- **IDs.** Item IDs must be unique across the whole tree, submenus included.
  `Menubar` panics on a duplicate. Separators and subtitles are exempt.
- **Disabled items.** Set `Disabled` to grey an item. It ignores the mouse, the
  keyboard and assistive technology, and its submenu cannot be used. An item
  bound to a `CommandID` is also disabled while the command's `CanExecute`
  returns false. `Disabled: false` does not override that. `Disabled` does not
  stop the command's shortcut: to stop both, return false from `CanExecute`.
  Subtitles cannot be selected.
- **Commands.** With a `CommandID` the item takes the command's label (if `Text`
  is empty) and shortcut, and runs `Execute` when it has no `Action`.
- **Check and radio items.** `MenuItemCheck` and `MenuItemRadio` draw a check
  mark or a dot in a gutter while `Checked` is set. A menu that holds one gives
  every item the gutter, so the labels line up. A pick runs the actions and
  closes the menu like any leaf, unless the item sets `KeepOpen`. The app owns
  `Checked`: toggle a checkbox in `Action`, set the chosen radio item and clear
  the other radio items, and build the menu from that state. A top-level bar
  item ignores `Check`. A checked item sets the checked state and its role stays
  menu item. The web backend exposes the state as `aria-checked` and Windows as
  the Toggle pattern. The macOS backend does not map it yet. An unchecked item
  reads as a plain item.
- **Keep open.** Set `KeepOpen` on an item to let the user pick several in one
  visit, such as a list of ticks. A pick runs the actions and leaves the menu
  open, with the same focus and highlight. A held Enter or Space picks once. The
  menu still closes if an action moves or clears focus. `MenuButton` does not
  call `OnDismiss` for such a pick.
- **Icons.** `Icon` draws before the label, after the check gutter. A menu that
  holds one gives every item the icon column, so the labels line up. A top-level
  bar item draws its icon and reserves no column. The icon takes the label's
  size, and a glyph takes its color, unless `IconCfg` sets them. An SVG keeps
  its own colors: set `IconCfg.Color` to tint it. `CustomView` replaces it.
  Assistive technology does not see it.
- **Sound.** A chosen item plays the theme's click cue. `Sound` replaces it and
  `SoundDisabled` mutes it.

## MenuItemCfg

| Property   | Type                         | Description                                     |
| ---------- | ---------------------------- | ----------------------------------------------- |
| ID         | string                       | Action identifier                               |
| Text       | string                       | Display label                                   |
| Icon       | IconCfg                      | Glyph or SVG before the label                   |
| Submenu    | []MenuItemCfg                | Nested submenu items                            |
| CustomView | View                         | Custom rendered content                         |
| Separator  | bool                         | Render as separator line                        |
| CommandID  | string                       | Registered command: label, shortcut and action  |
| Check      | MenuCheckKind                | `MenuCheckCheckbox` or `MenuCheckRadio` item    |
| Checked    | bool                         | Shows the mark of a check item; the app owns it |
| Disabled   | bool                         | Greys the item and ignores input                |
| Padding    | Padding                      | Overrides the menu's item padding               |
| Action     | func(*MenuItemCfg, EventCtx) | Runs when the item is chosen, before the bar's  |
| KeepOpen   | bool                         | A pick leaves the menu open                     |

| Helper                               | Result                                   |
| ------------------------------------ | ---------------------------------------- |
| MenuItemText(id, text)               | An item with `ID` and `Text`             |
| MenuSeparator()                      | A separator line                         |
| MenuSubtitle(text)                   | A section heading. It cannot be selected |
| MenuSubmenu(id, text, []MenuItemCfg) | An item that opens `Submenu`             |
| MenuItemCheck(id, text, checked)     | A checkbox item                          |
| MenuItemRadio(id, text, checked)     | A radio item                             |

## MenubarCfg Key Properties

| Property      | Type                   | Description                                                               |
| ------------- | ---------------------- | ------------------------------------------------------------------------- |
| ID            | string                 | Unique identifier                                                         |
| Items         | []MenuItemCfg          | Top-level menu items                                                      |
| Action        | func(string, EventCtx) | Runs with the chosen item's ID                                            |
| Sizing        | Sizing                 | Combined axis sizing (default FillFit in flow, FitFit when Float is true) |
| Disabled      | bool                   | Disable interaction                                                       |
| Invisible     | bool                   | Takes no space and draws nothing                                          |
| Sound         | SoundCue               | Replaces the click cue                                                    |
| SoundDisabled | bool                   | Mute the click cue                                                        |

## MenubarCfg Appearance

| Property          | Type         | Description                                 |
| ----------------- | ------------ | ------------------------------------------- |
| Color             | Color        | Resting fill only; wins over Colors.Base    |
| Colors            | ColorSet     | Per-state colors; Border is the menu border |
| ColorSelect       | Color        | Selected item highlight                     |
| ColorTextOnSelect | Color        | Text color over the selected item           |
| TextStyle         | TextStyle    | Item text style                             |
| TextStyleSubtitle | TextStyle    | Subtitle text style                         |
| Padding           | Padding      | Outer padding                               |
| PaddingMenuItem   | Padding      | Menu item padding                           |
| PaddingSubmenu    | Padding      | Submenu panel padding                       |
| PaddingSubtitle   | Padding      | Subtitle item padding                       |
| SizeBorder        | Border       | Border width of the bar and the panes       |
| Radius            | Radius       | Not read; use RadiusBorder/RadiusSubmenu    |
| RadiusBorder      | Radius       | Bar corner radius                           |
| RadiusSubmenu     | Radius       | Submenu panel corner radius                 |
| RadiusMenuItem    | Radius       | Menu item corner radius                     |
| Spacing           | Spacing      | Top-level item spacing                      |
| SpacingSubmenu    | Spacing      | Submenu item spacing                        |
| WidthSubmenuMin   | Opt[float32] | Minimum submenu width                       |
| WidthSubmenuMax   | Opt[float32] | Maximum submenu width                       |

## MenubarCfg Floating

| Property      | Type        | Description                               |
| ------------- | ----------- | ----------------------------------------- |
| Float         | bool        | Float above siblings (submenus always do) |
| FloatAutoFlip | bool        | Auto-flip when clipped                    |
| FloatAnchor   | FloatAttach | Anchor attachment point                   |
| FloatTieOff   | FloatAttach | Tie-off attachment point                  |
| FloatOffsetX  | float32     | Horizontal float offset                   |
| FloatOffsetY  | float32     | Vertical float offset                     |
| FloatZIndex   | int         | Z-order of a Float bar (not the panes)    |

## Events

| Callback                | Signature                    | Fired when                            |
| ----------------------- | ---------------------------- | ------------------------------------- |
| Action (on MenubarCfg)  | func(string, EventCtx)       | Any item chosen, after the item's own |
| Action (on MenuItemCfg) | func(*MenuItemCfg, EventCtx) | That item is chosen                   |
