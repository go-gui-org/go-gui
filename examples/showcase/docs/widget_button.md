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

| Property     | Type            | Description                       |
| ------------ | --------------- | --------------------------------- |
| Content      | []View          | Child views inside the button     |
| Label        | string          | Button text                       |
| Icon         | IconCfg         | Icon before the label             |
| Float        | bool            | Float above siblings              |
| HAlign       | HorizontalAlign | Horizontal content alignment      |
| VAlign       | VerticalAlign   | Vertical content alignment        |
| Disabled     | bool            | Disable interaction               |
| Loading      | bool            | Spinner in place of content, busy |
| HoldDuration | time.Duration   | Hold this long to fire OnClick    |
| Invisible    | bool            | Hide without removing from layout |
| Sizing       | Sizing          | Combined axis sizing mode         |
| Width        | float32         | Fixed width                       |
| Height       | float32         | Fixed height                      |
| MinWidth     | float32         | Minimum width                     |
| MaxWidth     | float32         | Maximum width                     |
| MinHeight    | float32         | Minimum height                    |
| MaxHeight    | float32         | Maximum height                    |

## Appearance

| Property   | Type         | Description                                                                                       |
| ---------- | ------------ | ------------------------------------------------------------------------------------------------- |
| Padding    | Padding      | Inner padding                                                                                     |
| Radius     | Radius       | Corner radius                                                                                     |
| SizeBorder | Border       | Border width                                                                                      |
| Color      | Color        | Resting background (resting only; hover, press and focus come from `Colors.Base`, else the theme) |
| Colors     | ColorSet     | Per-state colors: Base, Hover, Click, Focus, Border, BorderFocus                                  |
| BlurRadius | float32      | Background blur radius                                                                            |
| Shadow     | *BoxShadow   | Drop shadow; see Box Shadows                                                                      |
| Gradient   | *GradientDef | Background gradient; see Gradient                                                                 |

## Events

| Callback | Signature      | Fired when     |
| -------- | -------------- | -------------- |
| OnClick  | func(EventCtx) | Button clicked |
| OnHover  | func(EventCtx) | Mouse hover    |

## Accessibility

| Property  | Type        | Description                          |
| --------- | ----------- | ------------------------------------ |
| A11YRole  | AccessRole  | Accessible role override             |
| A11YState | AccessState | Accessible state override            |
| A11YCfg   | A11YCfg     | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
