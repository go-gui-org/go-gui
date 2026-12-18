Toolbar that hides items that do not fit and shows them in a dropdown menu. Use
it for responsive toolbars and action bars. Items that overflow appear in a
dropdown menu opened by a trigger button.

## Usage

```go
gui.OverflowPanel(gui.OverflowPanelCfg{
    ID:      "toolbar",
    Items: []gui.OverflowItem{
        {ID: "cut",   View: cutBtn,   Text: "Cut"},
        {ID: "copy",  View: copyBtn,  Text: "Copy"},
        {ID: "paste", View: pasteBtn, Text: "Paste"},
    },
})
```

Items hide from the end of the list, so keep the most important first. The
dropdown lists the hidden items in order. Each row shows `Text`, or `ID` when
`Text` is empty, and runs `Action` when chosen. `Action` is not used while the
`View` is in the row: the `View` handles its own clicks. Item IDs must be unique
in the panel.

## Custom Trigger Button

```go
gui.OverflowPanel(gui.OverflowPanelCfg{
    ID:    "tb",
    Items: items,
    Trigger: []gui.View{
        gui.Text(gui.TextCfg{Text: "More..."}),
    },
})
```

## OverflowItem

| Property | Type                         | Description                |
| -------- | ---------------------------- | -------------------------- |
| ID       | string                       | Item identifier            |
| View     | View                         | Visible toolbar view       |
| Text     | string                       | Label in overflow dropdown |
| Action   | func(*MenuItemCfg, EventCtx) | Overflow item action       |

## Key Properties

| Property     | Type           | Description                               |
| ------------ | -------------- | ----------------------------------------- |
| ID           | string         | Unique identifier                         |
| Items        | []OverflowItem | Ordered toolbar items                     |
| Trigger      | []View         | Button content (default "⋮")              |
| Padding      | Padding        | Inset of the trigger button               |
| Spacing      | Spacing        | Gap between items (SpacingSmall)          |
| Focusable    | bool           | Row takes focus (needs an ID)             |
| Disabled     | bool           | Stops input on row, items, trigger        |
| FloatAnchor  | FloatAttach    | Point on the row (default bottom right)   |
| FloatTieOff  | FloatAttach    | Point on the dropdown (default top right) |
| FloatOffsetX | float32        | Dropdown horizontal offset                |
| FloatOffsetY | float32        | Dropdown vertical offset                  |
| FloatZIndex  | int            | Dropdown z-order                          |
