Quick command search overlay with fuzzy filtering, keyboard navigation, and
grouped items. Shows a floating card with a search input and scrollable results
list. The card opens where the palette sits in the layout, over a backdrop that
covers the whole window. A click on the backdrop closes it.

## Usage

```go
gui.CommandPalette(gui.CommandPaletteCfg{
    ID:    "cmd",
    Items: items,
    OnAction: func(id string, ctx gui.EventCtx) {
        // handle action
    },
})

// Open it from a shortcut or a menu item. The widget binds no key itself:
gui.CommandPaletteToggle("cmd", w)
```

## API

| Function                       | Description                 |
| ------------------------------ | --------------------------- |
| CommandPaletteToggle(id, w)    | Toggle visibility           |
| CommandPaletteShow(id, w)      | Open the palette            |
| CommandPaletteDismiss(id, w)   | Close the palette           |
| CommandPaletteIsVisible(id, w) | Whether the palette is open |

`id` is the palette's `ID`. A menu item or shortcut that opens the palette calls
`Show`; `Toggle` flips whatever state it finds.

## Choosing and Closing

Up and Down move the highlight, and Enter or a click chooses an item. A disabled
item stays in the list but cannot be chosen. `OnAction` runs with the item's
`ID`, then the palette closes, then `OnDismiss` runs. Escape and a click on the
backdrop close it and run `OnDismiss` only. `CommandPaletteDismiss` from your
code does not run `OnDismiss`. Without `OnAction`, a click closes the palette
and Enter does nothing. Each time the palette opens, the search box is empty and
the first item is highlighted.

## Key Properties

| Property      | Type                 | Description                                          |
| ------------- | -------------------- | ---------------------------------------------------- |
| ID            | string               | Unique identifier                                    |
| Items         | []CommandPaletteItem | Available commands                                   |
| Placeholder   | string               | Search input hint text                               |
| Width         | float32              | Card width (theme default)                           |
| MaxHeight     | float32              | Result list height before it scrolls (theme default) |
| FloatZIndex   | int                  | Z-order of backdrop and card                         |
| Sound         | SoundCue             | Backdrop-dismiss cue                                 |
| SoundDisabled | bool                 | Suppress backdrop sound                              |

## Appearance

| Property             | Type      | Description                                          |
| -------------------- | --------- | ---------------------------------------------------- |
| Color                | Color     | Card background color                                |
| ColorBorder          | Color     | Card border color                                    |
| ColorHighlight       | Color     | Highlighted row tint; wins over ColorHighlightSubtle |
| ColorHighlightSubtle | Color     | Tint behind highlighted row                          |
| BackdropColor        | Color     | Semi-transparent backdrop                            |
| SizeBorder           | Border    | Border width                                         |
| Radius               | Radius    | Corner radius                                        |
| TextStyle            | TextStyle | Item label text styling                              |
| DetailStyle          | TextStyle | Item detail text styling                             |

## CommandPaletteItem

| Property | Type   | Description                  |
| -------- | ------ | ---------------------------- |
| ID       | string | Action identifier            |
| Label    | string | Display text                 |
| Detail   | string | Secondary description        |
| Icon     | string | Icon glyph                   |
| Group    | string | Group heading                |
| Disabled | bool   | Listed, but cannot be chosen |

## Events

| Callback  | Signature              | Fired when                                             |
| --------- | ---------------------- | ------------------------------------------------------ |
| OnAction  | func(string, EventCtx) | An item is chosen by click or Enter; ctx has no Layout |
| OnDismiss | func(*Window)          | Palette closes by choice, Escape or backdrop click     |
