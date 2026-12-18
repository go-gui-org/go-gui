A floating panel of any content next to a trigger. The panel is built only while
open. Opening moves focus into it. Escape closes it and returns focus to where
it was. It also closes when focus leaves the panel.

## Usage

```go
gui.Popover(w, gui.PopoverCfg{
    ID: "pop",
    Trigger: func(toggle func(gui.EventCtx)) gui.View {
        return gui.Button(gui.ButtonCfg{
            Content: []gui.View{gui.Text(gui.TextCfg{Text: "Open"})},
            OnClick: func(ctx gui.EventCtx) {
                toggle(ctx)
                ctx.Consume()
            },
        })
    },
    Content: []gui.View{
        gui.Text(gui.TextCfg{Text: "Any content goes here."}),
    },
})
```

## Opening and Closing

`Trigger` gets `toggle`. Call it from the `OnClick` of your own control. A
control that handles its own press, such as a Button, never lets the press reach
a wrapper, so `Popover` cannot wire the click for you. `toggle` opens a closed
popover and closes an open one.

Open and close from code with `PopoverShow(id, w)`, `PopoverDismiss(id, w)` and
`PopoverIsOpen(id, w)`. They take the effective ID: read it with `w.ResolveID`
when the popover sits in a scope. Leave `Trigger` nil to open it only from code.

The popover closes itself on Escape, and when focus leaves the panel: a press on
another focusable control, or Tab past the end. A press that leaves focus
unchanged does not close it, such as a right press on a widget with no context
menu, or a press on a `FocusDisabled` control. Closing the window does not close
it. `OnDismiss` runs after a self-close, with `DismissEscape` or
`DismissOutside`. It does not run when code or the trigger closes the popover.
After Escape, focus returns to the control that had it. After `DismissOutside`,
focus stays where the user sent it.

## PopoverCfg Properties

| Property   | Type                             | Description                                   |
| ---------- | -------------------------------- | --------------------------------------------- |
| ID         | string                           | Identity; set it when code opens the popover  |
| Trigger    | func(toggle func(EventCtx)) View | Builds the anchor; wire `toggle` to a click   |
| Content    | []View                           | Panel content                                 |
| Color      | Color                            | Panel fill (theme menu fill when unset)       |
| Colors     | ColorSet                         | `Base` and `Border` of the panel              |
| SizeBorder | Border                           | Border width (theme default when unset)       |
| Radius     | Radius                           | Corner radius (theme default when unset)      |
| Padding    | Padding                          | Inset of the content (theme default if unset) |
| A11YCfg    | A11YCfg                          | Label and description of the panel            |
| OverlayCfg | OverlayCfg                       | Placement and dismiss behavior, below         |

## OverlayCfg Properties

| Property        | Type                         | Description                                        |
| --------------- | ---------------------------- | -------------------------------------------------- |
| Placement       | Placement                    | Side and alignment; default `PlacementBottomStart` |
| OffsetX/OffsetY | float32                      | Shift from the placement, in pixels                |
| EscapeDisabled  | bool                         | Escape does not close the panel                    |
| OutsideDisabled | bool                         | Losing focus does not close the panel              |
| OnDismiss       | func(DismissReason, *Window) | Runs after a self-close                            |
| FloatZIndex     | int                          | Orders the panel against other floats              |

`Placement` has twelve values: `PlacementBottom`, `Top`, `Right` and `Left`,
each with `Start`, `Center` and `End` (for example `PlacementTopEnd`). The panel
flips to the other side at a window edge.
