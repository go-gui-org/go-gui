Horizontal container — children flow left to right. Uses ContainerCfg for all
sizing, alignment, scrolling, floating, borders, and event handling.

## Usage

```go
gui.Row(gui.ContainerCfg{
    Spacing: gui.SpacingPx(8),
    Padding: gui.NewPadding(4, 8, 4, 8),
    Sizing:  gui.FillFit,
    Content: []gui.View{child1, child2},
})
```

## Scrollable Row

```go
gui.Row(gui.ContainerCfg{
    ID:         "my-row",
    Scrollable: true,
    ScrollMode: gui.ScrollHorizontalOnly,
    Sizing:     gui.FillFixed,
    Height:     200,
    Content:    items,
})
```

## Group Box (Titled Border)

`TitleCorner` moves the title: `gui.TitleTopStart` (default), `gui.TitleTopEnd`,
`gui.TitleBottomStart` or `gui.TitleBottomEnd`.

```go
gui.Row(gui.ContainerCfg{
    Title:       "Options",
    TitleBG:     theme.ColorPanel,
    TitleCorner: gui.TitleBottomEnd, // default: gui.TitleTopStart
    ColorBorder: theme.ColorBorder,
    Content:     items,
})
```

## Key Properties

| Property   | Type            | Description                                         |
| ---------- | --------------- | --------------------------------------------------- |
| Content    | []View          | Child views                                         |
| Sizing     | Sizing          | Combined axis sizing mode                           |
| Width      | float32         | Fixed width                                         |
| Height     | float32         | Fixed height                                        |
| MinWidth   | float32         | Minimum width                                       |
| MaxWidth   | float32         | Maximum width                                       |
| MinHeight  | float32         | Minimum height                                      |
| MaxHeight  | float32         | Maximum height                                      |
| Spacing    | Spacing         | Gap between children                                |
| Padding    | Padding         | Inner padding                                       |
| HAlign     | HorizontalAlign | Horizontal content alignment                        |
| VAlign     | VerticalAlign   | Vertical content alignment                          |
| TextDir    | TextDirection   | Direction of this subtree (LTR/RTL); unset inherits |
| Scrollable | bool            | Opt into the scroll system (state keyed by ID)      |
| ScrollMode | ScrollMode      | Scroll axis mode                                    |
| Clip       | bool            | Clip children to bounds                             |
| Disabled   | bool            | Disable interaction                                 |
| Invisible  | bool            | Hide without removing from layout                   |
| OverDraw   | bool            | Draw over siblings                                  |
| Hero       | bool            | Hero animation participant                          |

## Appearance

| Property       | Type         | Description                       |
| -------------- | ------------ | --------------------------------- |
| Color          | Color        | Background color                  |
| ColorBorder    | Color        | Border color                      |
| SizeBorder     | Border       | Border width                      |
| Radius         | Radius       | Corner radius                     |
| Opacity        | float32      | Opacity (0..1)                    |
| BlurRadius     | float32      | Background blur radius            |
| Shadow         | *BoxShadow   | Drop shadow; see Box Shadows      |
| Gradient       | *GradientDef | Background gradient; see Gradient |
| BorderGradient | *GradientDef | Border gradient; see Gradient     |
| Shader         | *Shader      | Custom shader                     |
| Title          | string       | Group-box label in the border     |
| TitleBG        | Color        | Background behind title text      |
| TitleCorner    | TitleCorner  | Corner of the title               |

## Floating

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

| Callback    | Signature              | Fired when              |
| ----------- | ---------------------- | ----------------------- |
| OnClick     | func(EventCtx)         | Left-click              |
| OnAnyClick  | func(EventCtx)         | Any mouse button click  |
| OnChar      | func(EventCtx)         | Character input         |
| OnKeyDown   | func(EventCtx)         | Key pressed             |
| OnMouseMove | func(EventCtx)         | Mouse movement          |
| OnMouseDown | func(EventCtx)         | Mouse button pressed    |
| OnMouseUp   | func(EventCtx)         | Mouse button released   |
| OnHover     | func(EventCtx)         | Mouse hover             |
| OnScroll    | func(EventCtx)         | Scroll position changed |
| OnIMECommit | func(string, EventCtx) | IME text committed      |
| AmendLayout | func(EventCtx)         | Post-layout amendment   |

## Accessibility

| Property  | Type        | Description                          |
| --------- | ----------- | ------------------------------------ |
| A11YRole  | AccessRole  | Accessible role override             |
| A11YState | AccessState | Accessible state override            |
| A11YCfg   | A11YCfg     | Embedded: A11YLabel, A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
