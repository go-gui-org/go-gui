Horizontal menubar and standalone vertical menu with keyboard navigation (arrow
keys, Enter/Space to select, Escape to close), nested submenus, separators, and
subtitles. Two factory functions: Menubar (horizontal bar) and Menu (vertical
standalone).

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

## Standalone Menu

```go
gui.Menu(w, gui.MenubarCfg{
    ID:    "ctx",
    Float: true,
    Items: []gui.MenuItemCfg{
        gui.MenuItemText("cut", "Cut"),
        gui.MenuItemText("copy", "Copy"),
        gui.MenuSubtitle("Advanced"),
        gui.MenuItemText("paste", "Paste Special"),
    },
})
```

## MenuItemCfg

| Property   | Type                         | Description                                    |
| ---------- | ---------------------------- | ---------------------------------------------- |
| ID         | string                       | Action identifier                              |
| Text       | string                       | Display label                                  |
| Submenu    | []MenuItemCfg                | Nested submenu items                           |
| CustomView | View                         | Custom rendered content                        |
| Separator  | bool                         | Render as separator line                       |
| CommandID  | string                       | Registered command: label, shortcut and action |
| Padding    | Padding                      | Item padding override                          |
| Action     | func(*MenuItemCfg, EventCtx) | Item-level action callback                     |

| Helper                               | Result                                   |
| ------------------------------------ | ---------------------------------------- |
| MenuItemText(id, text)               | An item with `ID` and `Text`             |
| MenuSeparator()                      | A separator line                         |
| MenuSubtitle(text)                   | A section heading. It cannot be selected |
| MenuSubmenu(id, text, []MenuItemCfg) | An item that opens `Submenu`             |

## MenubarCfg Key Properties

| Property  | Type          | Description           |
| --------- | ------------- | --------------------- |
| ID        | string        | Unique identifier     |
| Items     | []MenuItemCfg | Top-level menu items  |
| Sizing    | Sizing        | Combined axis sizing  |
| Disabled  | bool          | Disable interaction   |
| Invisible | bool          | Hide without removing |

## MenubarCfg Appearance

| Property          | Type         | Description                                 |
| ----------------- | ------------ | ------------------------------------------- |
| Color             | Color        | Resting fill only; wins over Colors.Base    |
| Colors            | ColorSet     | Per-state colors; Border is the menu border |
| ColorSelect       | Color        | Selected item highlight                     |
| TextStyle         | TextStyle    | Item text style                             |
| TextStyleSubtitle | TextStyle    | Subtitle text style                         |
| Padding           | Padding      | Outer padding                               |
| PaddingMenuItem   | Padding      | Menu item padding                           |
| PaddingSubmenu    | Padding      | Submenu panel padding                       |
| PaddingSubtitle   | Padding      | Subtitle item padding                       |
| SizeBorder        | Border       | Border width                                |
| Radius            | Radius       | Outer corner radius                         |
| RadiusBorder      | Radius       | Border corner radius                        |
| RadiusSubmenu     | Radius       | Submenu panel corner radius                 |
| RadiusMenuItem    | Radius       | Menu item corner radius                     |
| Spacing           | Spacing      | Top-level item spacing                      |
| SpacingSubmenu    | Spacing      | Submenu item spacing                        |
| WidthSubmenuMin   | Opt[float32] | Minimum submenu width                       |
| WidthSubmenuMax   | Opt[float32] | Maximum submenu width                       |

## MenubarCfg Floating

| Property      | Type        | Description                  |
| ------------- | ----------- | ---------------------------- |
| Float         | bool        | Float above siblings         |
| FloatAutoFlip | bool        | Auto-flip when clipped       |
| FloatAnchor   | FloatAttach | Anchor attachment point      |
| FloatTieOff   | FloatAttach | Tie-off attachment point     |
| FloatOffsetX  | float32     | Horizontal float offset      |
| FloatOffsetY  | float32     | Vertical float offset        |
| FloatZIndex   | int         | Z-order for floated elements |

## Events

| Callback                | Signature                    | Fired when             |
| ----------------------- | ---------------------------- | ---------------------- |
| Action (on MenubarCfg)  | func(string, EventCtx)       | Any item selected      |
| Action (on MenuItemCfg) | func(*MenuItemCfg, EventCtx) | Specific item selected |
