Shimmer placeholder for content that is still loading. Displays an animated
gradient sweep over a solid base color, signaling that real content will appear
once data arrives.

## Usage

```go
gui.Skeleton(gui.SkeletonCfg{
    ID:     "sk-line",
    Sizing: gui.FillFixed,
    Height: 14,
})
```

## Circle Variant

```go
gui.Skeleton(gui.SkeletonCfg{
    ID:      "sk-avatar",
    Variant: gui.SkeletonCircle,
    Width:   48,
    Height:  48,
})
```

## Card Placeholder

```go
gui.Row(gui.ContainerCfg{
    Sizing:  gui.FillFit,
    Spacing: gui.SpacingPx(12),
    Content: []gui.View{
        gui.Skeleton(gui.SkeletonCfg{
            ID: "avatar", Variant: gui.SkeletonCircle,
            Width: 48, Height: 48,
        }),
        gui.Column(gui.ContainerCfg{
            Sizing:  gui.FillFit,
            Spacing: gui.SpacingPx(6),
            Content: []gui.View{
                gui.Skeleton(gui.SkeletonCfg{ID: "l1", Sizing: gui.FillFixed, Height: 14}),
                gui.Skeleton(gui.SkeletonCfg{ID: "l2", Width: 200, Height: 14}),
            },
        }),
    },
})
```

## Custom Colors

```go
gui.Skeleton(gui.SkeletonCfg{
    ID:             "sk-custom",
    Sizing:         gui.FillFixed,
    Height:         24,
    Color:          gui.RGB(60, 60, 80),
    ColorHighlight: gui.RGB(100, 100, 140),
})
```

Match the pair to the theme's polarity: the dark slate above suits dark grounds
only. On a light theme lift the same hue, e.g. base `gui.RGB(200, 205, 218)`
with highlight `gui.RGB(240, 245, 255)`, or the block reads as a near-black
slab.

## Key Properties

| Property  | Type            | Description                                       |
| --------- | --------------- | ------------------------------------------------- |
| ID        | string          | Unique identifier (drives animation)              |
| Variant   | SkeletonVariant | Shape variant (rect or circle)                    |
| Sizing    | Sizing          | Size mode; an empty skeleton needs a size or Fill |
| Width     | float32         | Fixed width (0: Sizing decides)                   |
| Height    | float32         | Fixed height (0: Sizing decides)                  |
| MinWidth  | float32         | Minimum width                                     |
| MaxWidth  | float32         | Maximum width                                     |
| MinHeight | float32         | Minimum height                                    |
| MaxHeight | float32         | Maximum height                                    |
| Disabled  | bool            | Does not stop the shimmer                         |
| Invisible | bool            | Takes no space and draws nothing                  |

## Appearance

| Property       | Type   | Description                             |
| -------------- | ------ | --------------------------------------- |
| Color          | Color  | Base color (theme default)              |
| ColorHighlight | Color  | Shimmer band color (theme default)      |
| Radius         | Radius | Corner radius of a rect (theme default) |

## Variants

| Variant        | Description                       |
| -------------- | --------------------------------- |
| SkeletonCircle | Circle, sized by Width and Height |

## Accessibility

| Property | Type    | Description                                                  |
| -------- | ------- | ------------------------------------------------------------ |
| A11YCfg  | A11YCfg | Embedded: A11YLabel (defaults to "Loading"), A11YDescription |

Set the pair through the embed: `A11YCfg: gui.A11YCfg{A11YLabel: "Save"}`.
