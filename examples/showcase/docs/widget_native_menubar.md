The menubar of the operating system, at the top of the screen. Build it with
`NativeMenubarCfg` and install it with `App.SetNativeMenubar`. Only macOS has
one: on every other backend `SetNativeMenubar` does nothing, so use `Menubar`,
the in-window menu, for those. The call needs no guard: it also does nothing
when the app has no main window yet.

## Usage

```go
app.SetNativeMenubar(gui.NativeMenubarCfg{
    AppName:           "My App",
    IncludeEditMenu:   true,
    IncludeWindowMenu: true,
    Menus: []gui.NativeMenuCfg{
        {Title: "File", Items: []gui.NativeMenuItemCfg{
            {ID: "file.open", Text: "Open…", Shortcut: gui.Shortcut{
                Key: gui.KeyO, Modifiers: gui.ModSuper}},
            {Separator: true},
            {ID: "file.autosave", Text: "Autosave", Checked: app.Autosave},
        }},
    },
    OnAction: func(id string) {
        // Items with no registered command come here.
    },
})
```

Install it once the first window exists, for example in `WindowCfg.OnInit`.
Installing a menubar replaces the default one of the backend.
`ClearNativeMenubar` removes it.

## What Runs When an Item Is Clicked

The click goes to the main window, as a queued command. If the command registry
holds a command with the same ID as the item's `ID`, the command runs. It does
not run when its `CanExecute` says no. Items whose `ID` names no command call
`OnAction` with that ID.

`NativeMenuItemCfg.CommandID` is not read when the menubar is built. To run a
registered command, give the item that command's ID as its `ID`.

## Menus the Framework Adds

| Field                     | Effect                                                                                                             |
| ------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| `AppName`                 | Names the app menu ("About My App"); empty takes the `WindowCfg.AppInfo.Name`                                      |
| `OmitAboutItem`           | Drops "About" from the app menu, leaving Quit                                                                      |
| `AboutActionID`           | Sends the About click to `OnAction` with this ID, in place of the system About panel; ignored with `OmitAboutItem` |
| `IncludeEditMenu`         | Adds the standard Edit menu                                                                                        |
| `SuppressSystemEditItems` | Removes the items that macOS adds to Edit (AutoFill, Writing Tools, Dictation)                                     |
| `IncludeWindowMenu`       | Adds the Window menu (Close, Minimize, Zoom, Bring All to Front). Without it the app loses Cmd+W and Cmd+M         |

The texts of the menus that go-gui adds follow the app locale. The texts in
`Menus` are yours: after a locale change, call `SetNativeMenubar` again with new
ones. macOS names Undo, Redo and its own items. For those in the user's
language, list the app's languages with the `languages` key of `appinfo.toml`
(see `cmd/buildapp/README.md`). They do not follow `SetLocale` while the app
runs.

## Items

| Field       | Description                                                     |
| ----------- | --------------------------------------------------------------- |
| `ID`        | Sent to the command registry, then `OnAction`                   |
| `Text`      | The label                                                       |
| `Submenu`   | Nested items. An item with a submenu opens it and has no action |
| `Shortcut`  | The key equivalent shown beside the item                        |
| `Separator` | A divider line; the other fields are ignored                    |
| `Disabled`  | Draws the item gray and stops its click                         |
| `Checked`   | Puts a check mark beside the item                               |
| `CommandID` | Not read; see above                                             |

The shortcut takes a letter, a digit, Space or one of these punctuation keys:
`'` `,` `-` `.` `/` `;` `=` `[` `\` `]` and the grave accent. Escape and the
function keys give no key equivalent. `ModSuper` is the Command key.

An in-window `MenuItemCfg` list converts to native items with the same `ID`,
`Text`, `Separator` and submenus, and the item's disabled state. `Shortcut` and
`Checked` have no source there.
