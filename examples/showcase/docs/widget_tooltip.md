Hover hints attached to any widget. Wrap any view with `WithTooltip` to show
text on hover after a configurable delay. Tooltips auto-flip when near screen
edges.

## Usage

```go
gui.WithTooltip(w, gui.WithTooltipCfg{
    Text: "Helpful hint",
    Content: []gui.View{
        gui.Button(gui.ButtonCfg{...}),
    },
})
```

## Custom Positioning

```go
gui.WithTooltip(w, gui.WithTooltipCfg{
    Text:   "Right side tooltip",
    Anchor: gui.Some(gui.FloatMiddleRight),
    Content: []gui.View{
        gui.Button(gui.ButtonCfg{...}),
    },
})
```

The tooltip shows after the pointer rests on the wrapper for `Delay`, below the
widget and centred. It flips to the other side at a window edge. The wrapper
takes no space of its own. A dialog, dropdown or clip over the wrapper keeps its
tooltip shut. `ID` defaults to `Text`, so give each tooltip an `ID` when two
share the same text in one scope.

`Tooltip(TooltipCfg)` alone only builds the floating card. It does not watch the
pointer; `WithTooltip` does that. `TooltipCfg.Delay` and `TextStyle` are not
read by `Tooltip`.

## WithTooltipCfg Properties

| Property | Type             | Description                                 |
| -------- | ---------------- | ------------------------------------------- |
| ID       | string           | Hover key (default: Text)                   |
| Text     | string           | Tooltip text content                        |
| Delay    | time.Duration    | Rest time before showing (theme default)    |
| Anchor   | Opt[FloatAttach] | Point on the widget (default bottom centre) |
| TieOff   | Opt[FloatAttach] | Point on the card (default top centre)      |
| Content  | []View           | Wrapped target views                        |

## TooltipCfg Properties (Advanced)

| Property    | Type             | Description                    |
| ----------- | ---------------- | ------------------------------ |
| ID          | string           | Unique identifier              |
| Delay       | time.Duration    | Not read by Tooltip            |
| Content     | []View           | Custom tooltip content         |
| Anchor      | Opt[FloatAttach] | Point on the widget            |
| TieOff      | Opt[FloatAttach] | Point on the card              |
| OffsetX     | Opt[float32]     | Horizontal offset (default -3) |
| OffsetY     | Opt[float32]     | Vertical offset (default -3)   |
| FloatZIndex | int              | Z-index for float layering     |

## Appearance

| Property    | Type      | Description                            |
| ----------- | --------- | -------------------------------------- |
| Color       | Color     | Tooltip background color               |
| ColorBorder | Color     | Border color                           |
| Padding     | Padding   | Inner padding                          |
| TextStyle   | TextStyle | Not read by Tooltip; style the Content |
| Radius      | Radius    | Corner radius                          |
| SizeBorder  | Border    | Border width                           |
