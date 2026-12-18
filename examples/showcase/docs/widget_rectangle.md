Standalone visual shape — sharp, rounded, bordered, or pill. Technically a
container with no children, axis, or padding. Supports gradients, shadows,
shaders, and background blur.

## Usage

```go
gui.Rectangle(gui.RectangleCfg{
    Width:  100,
    Height: 60,
    Sizing: gui.FixedFixed,
    Color:  gui.ColorFromString("#3b82f6"),
    Radius: 8,
})
```

## Bordered

```go
gui.Rectangle(gui.RectangleCfg{
    Width:       80,
    Height:      80,
    Sizing:      gui.FixedFixed,
    ColorBorder: gui.White,
    SizeBorder:  2,
    Radius:      40,
})
```

## Key Properties

| Property    | Type    | Description                      |
| ----------- | ------- | -------------------------------- |
| Color       | Color   | Fill color                       |
| ColorBorder | Color   | Border color                     |
| SizeBorder  | float32 | Border width; 0 draws no border  |
| Radius      | float32 | Corner radius                    |
| BlurRadius  | float32 | Blur of what is behind (px)      |
| Width       | float32 | Width; also the minimum width    |
| Height      | float32 | Height; also the minimum height  |
| MinWidth    | float32 | Not read; Width is the minimum   |
| MinHeight   | float32 | Not read; Height is the minimum  |
| MaxHeight   | float32 | Not read                         |
| Sizing      | Sizing  | Combined axis sizing mode        |
| Disabled    | bool    | Halves the alpha of its colors   |
| Invisible   | bool    | Takes no space and draws nothing |

A rectangle has no children and no event callbacks. `Width` and `Height` also
set the minimum size, so a `Fill` sizing, used for a separator, never shrinks it
below them. `MinWidth`, `MinHeight` and `MaxHeight` are not read.

## Appearance

| Property       | Type         | Description                   |
| -------------- | ------------ | ----------------------------- |
| Gradient       | *GradientDef | Gradient fill; see Gradient   |
| BorderGradient | *GradientDef | Gradient border; see Gradient |
| Shadow         | *BoxShadow   | Drop shadow; see Box Shadows  |
| Shader         | *Shader      | Custom fragment shader        |
