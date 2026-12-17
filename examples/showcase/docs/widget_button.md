Clickable button with hover, focus, and click color states. Content is any set
of child views.

## Usage

```go
gui.Button(gui.ButtonCfg{
    ID:      "submit",
    Content: []gui.View{gui.Text(gui.TextCfg{Text: "Submit"})},
    OnClick: func(ctx gui.EventCtx) {
        ctx.Consume()
    },
})
```

## Icon

`Icon` draws an icon before the label, and before `Content` when that is set
too. With no `Label` and no `Content` the button is icon-only; set `A11YLabel`
then, because an icon font glyph gives a screen reader no name. The icon itself
is hidden from assistive technology.

By default the icon takes the label's size, and a glyph icon also takes the
label's color, so it follows a filled variant. `IconCfg.Size` and
`IconCfg.Color` override those defaults. An SVG icon keeps its own colors unless
`IconCfg.Color` is set.

```go
gui.Button(gui.ButtonCfg{
    ID:      "apply",
    Label:   "Apply",
    Icon:    gui.IconCfg{Glyph: gui.IconCheck},
    Variant: gui.ButtonPrimary,
    OnClick: apply,
})
```

For a button that stays pressed while on, use `ToggleButton`.

## Disabled Button

```go
gui.Button(gui.ButtonCfg{
    ID:       "noop",
    Disabled: true,
    Content:  []gui.View{gui.Text(gui.TextCfg{Text: "Disabled"})},
})
```

## Loading Button

Set `Loading` while the work that the button started runs. The button shows a
spinner in place of its content and keeps its width. A click does nothing. The
button keeps its colors and its focus, and reports the busy state to assistive
tech.

```go
gui.Button(gui.ButtonCfg{
    ID:      "save",
    Label:   "Save",
    Loading: app.Saving,
    OnClick: startSave,
})
```

## Hold Button

Set `HoldDuration` to guard a destructive action. `OnClick` fires only after the
user presses and holds for that long. The button fills from left to right while
it is held. Releasing early, moving off the button, or losing focus cancels it.
Holding Space on a focused button works the same way. Enter does nothing. A
screen reader's press fires `OnClick` at once, because it cannot hold.

```go
gui.Button(gui.ButtonCfg{
    ID:           "delete",
    Variant:      gui.ButtonDanger,
    Label:        "Hold to delete",
    HoldDuration: 1200 * time.Millisecond,
    OnClick:      deleteItem,
})
```

## Key Properties

| Property      | Type            | Description                                   |
| ------------- | --------------- | --------------------------------------------- |
| Content       | []View          | Child views inside the button                 |
| Label         | string          | Button text, recolored for the variant        |
| Icon          | IconCfg         | Icon before the label                         |
| Variant       | ButtonVariant   | Secondary (default), Primary, Ghost or Danger |
| Float         | bool            | Float above siblings (see ContainerCfg)       |
| FloatAnchor   | FloatAttach     | Anchor point for a floating button            |
| FloatTieOff   | FloatAttach     | Which point of the float sits on the anchor   |
| FloatOffsetX  | float32         | Float offset from the anchor, x               |
| FloatOffsetY  | float32         | Float offset from the anchor, y               |
| HAlign        | HorizontalAlign | Horizontal content alignment (unset centers)  |
| VAlign        | VerticalAlign   | Vertical content alignment (unset centers)    |
| FocusDisabled | bool            | Opt out of the default-on focus               |
| Disabled      | bool            | Disable interaction                           |
| Loading       | bool            | Spinner in place of content, busy             |
| HoldDuration  | time.Duration   | Hold this long to fire OnClick                |
| Sound         | SoundCue        | Click cue; zero takes the theme's             |
| SoundDisabled | bool            | No click cue for this button                  |
| Invisible     | bool            | Takes no space and draws nothing              |
| Sizing        | Sizing          | Combined axis sizing mode                     |
| Width         | float32         | Fixed width                                   |
| Height        | float32         | Fixed height                                  |
| MinWidth      | float32         | Minimum width                                 |
| MaxWidth      | float32         | Maximum width                                 |
| MinHeight     | float32         | Minimum height                                |
| MaxHeight     | float32         | Maximum height                                |

## Appearance

| Property   | Type         | Description                                                                                       |
| ---------- | ------------ | ------------------------------------------------------------------------------------------------- |
| Padding    | Padding      | Inner padding                                                                                     |
| Radius     | Radius       | Corner radius                                                                                     |
| SizeBorder | Border       | Border width                                                                                      |
| Color      | Color        | Resting background (resting only; hover, press and focus come from `Colors.Base`, else the theme) |
| Colors     | ColorSet     | Per-state colors: Base, Hover, Click, Focus, Border, BorderFocus                                  |
| BlurRadius | float32      | Backdrop blur behind the fill                                                                     |
| Shadow     | *BoxShadow   | Drop shadow; see Box Shadows                                                                      |
| Gradient   | *GradientDef | Background gradient; see Gradient                                                                 |

## Events

| Callback    | Signature      | Fired when                                            |
| ----------- | -------------- | ----------------------------------------------------- |
| OnClick     | func(EventCtx) | Left press, or Space/Enter while focused              |
| OnHover     | func(EventCtx) | Each layout pass while the pointer is over the button |
| AmendLayout | func(EventCtx) | After layout; `ctx.Event` is nil                      |

`OnHover` runs only on an enabled button that has `OnClick` (or is `Loading`). A
pointer move inside the button runs it again. There is no leave callback. A
`Loading` button keeps `OnHover` but never fires `OnClick`, and reports the busy
state to assistive tech. With `HoldDuration` set, `OnClick` fires when the hold
completes, not on the press.

## Accessibility

| Property  | Type        | Description                          |
| --------- | ----------- | ------------------------------------ |
| A11YRole  | AccessRole  | Accessible role override             |
| A11YState | AccessState | Accessible state override            |
| A11YCfg   | A11YCfg     | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
