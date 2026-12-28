Collapsible section with a clickable header and expandable body. Header shows an
arrow indicator that reflects the open state.

## Usage

```go
gui.ExpandPanel(gui.ExpandPanelCfg{
    ID:   "ep",
    Open: app.Open,
    Head: gui.Text(gui.TextCfg{Text: "Details"}),
    Content: gui.Column(gui.ContainerCfg{
        Content: []gui.View{child1, child2},
    }),
    OnToggle: func(ctx gui.EventCtx) {
        gui.State[App](ctx.Window).Open = !gui.State[App](ctx.Window).Open
    },
})
```

The panel does not flip itself. `OnToggle` runs on a click on the header row,
and on Space or Enter when the header has focus. Change the state behind `Open`
there. Without `OnToggle`, the header does nothing when clicked. The header is
focusable unless `FocusDisabled` is set. While `Open` is false, `Content` takes
no space and draws nothing.

## Key Properties

| Property         | Type     | Description                           |
| ---------------- | -------- | ------------------------------------- |
| ID               | string   | Unique identifier                     |
| Head             | View     | Header view (always visible)          |
| Content          | View     | Collapsible body content              |
| Open             | bool     | Body shown; app-owned                 |
| Sizing           | Sizing   | Size mode (default FillFit)           |
| FocusDisabled    | bool     | Header skips tab order and focus ring |
| Sound            | SoundCue | Replaces the toggle cue               |
| SoundDisabled    | bool     | Mute the toggle cue                   |
| DisclosureOpen   | IconCfg  | Arrow while open; see below           |
| DisclosureClosed | IconCfg  | Arrow while closed                    |
| MinWidth         | float32  | Minimum width                         |
| MaxWidth         | float32  | Maximum width                         |
| MinHeight        | float32  | Minimum height                        |
| MaxHeight        | float32  | Maximum height                        |

The header shows its focus ring for keyboard use only.

## Disclosure Icons

`DisclosureOpen` and `DisclosureClosed` (`IconCfg`) replace the triangle at the
header's trailing edge. The zero value keeps the triangle.

```go
// shippingPanel shows plus and minus in place of the triangle.
func shippingPanel(open bool, body gui.View, onToggle func(gui.EventCtx)) gui.View {
	return gui.ExpandPanel(gui.ExpandPanelCfg{
		ID:               "shipping",
		Open:             open,
		DisclosureOpen:   gui.IconCfg{Glyph: gui.IconMinus},
		DisclosureClosed: gui.IconCfg{Glyph: gui.IconPlus},
		Head:             gui.Text(gui.TextCfg{Text: "Shipping"}),
		Content:          body,
		OnToggle:         onToggle,
	})
}
```

## Accordion

An accordion is not a separate widget. Keep the ID of the open panel in app
state, set each panel's `Open` to `app.Open == id`, and in `OnToggle` set
`app.Open` to the panel's ID, or to `""` when it was already open. The showcase
Expand Panel demo has three panels built this way.

## Appearance

| Property       | Type     | Description                                        |
| -------------- | -------- | -------------------------------------------------- |
| Color          | Color    | Resting fill only; wins over Colors.Base           |
| Colors         | ColorSet | Per-state colors; Hover and Click paint the header |
| Padding        | Padding  | Outer frame between the border and the contents    |
| PaddingHeader  | Padding  | Inset of the head view and arrow in the header     |
| PaddingContent | Padding  | Inset of the body below the header                 |
| SizeBorder     | Border   | Border width                                       |
| Radius         | Radius   | Corner radius                                      |

## Events

| Callback | Signature      | Fired when                                              |
| -------- | -------------- | ------------------------------------------------------- |
| OnToggle | func(EventCtx) | Header clicked, or Space or Enter on the focused header |

## Accessibility

| Property | Type    | Description                          |
| -------- | ------- | ------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
