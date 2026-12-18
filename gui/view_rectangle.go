package gui

// RectangleCfg configures a rectangle. Rectangles can be
// filled, outlined, colored, and have radius corners.
type RectangleCfg struct {
	// Gradient replaces the Color fill with a gradient.
	Gradient *GradientDef
	// BorderGradient replaces ColorBorder with a gradient.
	BorderGradient *GradientDef
	// Shadow draws a drop shadow behind the rectangle. Nil is none.
	Shadow *BoxShadow
	// Shader draws the fill with a custom fragment shader.
	Shader *Shader
	ID     string
	// Width and Height are the size in pixels. They also set the minimum
	// size, so a Fill axis never shrinks below them.
	Width  float32
	Height float32
	// MinWidth, MinHeight and MaxHeight are not read. The minimum is
	// Width and Height, and there is no maximum.
	MinWidth  float32
	MinHeight float32
	MaxHeight float32
	// Radius is the corner radius in pixels. 0 is sharp. A value of half
	// the shorter side or more makes a pill or a circle.
	Radius float32 // ergonomics-audit:opt-plain — a rectangle is a primitive: radius 0 (sharp) and border 0 (none) are the real choices, and the theme default is not applicable
	// BlurRadius blurs what is behind the rectangle, in pixels. It shows
	// through a translucent Color. 0 is none.
	BlurRadius float32
	// SizeBorder is the border width in pixels. 0 draws no border.
	SizeBorder float32 // ergonomics-audit:opt-plain — same primitive reasoning as Radius: 0 = no border, applied as-is
	Color      Color
	// ColorBorder is the border color. It needs SizeBorder above 0.
	ColorBorder Color
	// Sizing sets how each axis sizes. Use a Fill sizing for a
	// separator that spans its parent; Width and Height then give the
	// minimum.
	Sizing Sizing
	// Disabled halves the alpha of the rectangle's colors, as for any
	// disabled shape.
	Disabled bool
	// Invisible drops the rectangle: it takes no space and draws
	// nothing.
	Invisible bool
	// SnapAsRule is [ContainerCfg.SnapAsRule]: set it on a thin rectangle
	// that is used as a line.
	SnapAsRule SnapRule
}

// Rectangle draws a rectangle. Technically a container with no
// children, axis, or padding.
func Rectangle(cfg RectangleCfg) View {
	return container(ContainerCfg{
		ID:             cfg.ID,
		Width:          cfg.Width,
		Height:         cfg.Height,
		MinWidth:       cfg.Width,
		MinHeight:      cfg.Height,
		Sizing:         cfg.Sizing,
		Disabled:       cfg.Disabled,
		Invisible:      cfg.Invisible,
		Color:          cfg.Color,
		ColorBorder:    cfg.ColorBorder,
		Gradient:       cfg.Gradient,
		BorderGradient: cfg.BorderGradient,
		Shadow:         cfg.Shadow,
		BlurRadius:     cfg.BlurRadius,
		Shader:         cfg.Shader,
		Padding:        NoPadding,
		Radius:         RadiusPx(cfg.Radius),
		SizeBorder:     BorderPx(cfg.SizeBorder),
		SnapAsRule:     cfg.SnapAsRule,
	})
}
