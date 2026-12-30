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
    TieOff: gui.Some(gui.FloatMiddleLeft),
    Content: []gui.View{
        gui.Button(gui.ButtonCfg{...}),
    },
})
```

## Custom Card

`Card` builds the card content in place of `Text`. It runs only while the card
is open. Set `Text` too: it stays the accessible description. The card closes
when the pointer leaves the wrapped widget, so do not put controls in it.

```go
gui.WithTooltip(w, gui.WithTooltipCfg{
    Text: "Save, Ctrl+S",
    Card: func(*gui.Window) []gui.View {
        t := gui.CurrentTheme()
        return []gui.View{
            gui.Text(gui.TextCfg{Text: "Save", TextStyle: t.TextStyleBody}),
            gui.Text(gui.TextCfg{Text: "Ctrl+S", TextStyle: t.TextStyleSecondary}),
        }
    },
    Content: []gui.View{
        gui.Button(gui.ButtonCfg{ID: "save", Label: "Save"}),
    },
})
```

## Placement and Timing

The card is 4 px from the widget. `OffsetX` and `OffsetY` replace that gap, each
on its own axis. An `Anchor` and `TieOff` pair that asks for an overlap gets no
gap. While one card is open, or for 300 ms after it closes, the next wrapper
opens its card at once.

The tooltip shows after the pointer rests on the wrapper for `Delay`, below the
widget and centred. It flips to the other side at a window edge. The wrapper
takes no space of its own. A dialog, dropdown or clip over the wrapper keeps its
tooltip shut. `ID` defaults to `Text`, so give each tooltip an `ID` when two
share the same text in one scope. With both empty, the ID is generated.

`Tooltip(TooltipCfg)` alone only builds the floating card. It does not watch the
pointer; `WithTooltip` does that. `TooltipCfg.Delay` and `TextStyle` are not
read by `Tooltip`.

## WithTooltipCfg Properties

| Property | Type             | Description                                 |
| -------- | ---------------- | ------------------------------------------- |
| ID       | string           | Hover key (default: Text, then generated)   |
| Text     | string           | Tooltip text content                        |
| Card     | func             | `func(*Window) []View`, replaces Text       |
| OffsetX  | Opt[float32]     | Horizontal offset (default: the gap)        |
| OffsetY  | Opt[float32]     | Vertical offset (default: the gap)          |
| Delay    | time.Duration    | Rest time before showing (theme default)    |
| Anchor   | Opt[FloatAttach] | Point on the widget (default bottom centre) |
| TieOff   | Opt[FloatAttach] | Point on the card (default top centre)      |
| Content  | []View           | Wrapped target views                        |

## TooltipCfg Properties (Advanced)

| Property    | Type             | Description                 |
| ----------- | ---------------- | --------------------------- |
| ID          | string           | Unique identifier           |
| Delay       | time.Duration    | Not read by Tooltip         |
| Content     | []View           | Custom tooltip content      |
| Anchor      | Opt[FloatAttach] | Point on the widget         |
| TieOff      | Opt[FloatAttach] | Point on the card           |
| OffsetX     | Opt[float32]     | Horizontal offset (the gap) |
| OffsetY     | Opt[float32]     | Vertical offset (the gap)   |
| FloatZIndex | int              | Z-index for float layering  |

## Appearance

| Property    | Type      | Description                            |
| ----------- | --------- | -------------------------------------- |
| Color       | Color     | Tooltip background color               |
| ColorBorder | Color     | Border color                           |
| Padding     | Padding   | Inner padding                          |
| TextStyle   | TextStyle | Not read by Tooltip; style the Content |
| Radius      | Radius    | Corner radius                          |
| SizeBorder  | Border    | Border width                           |
