package gui

// RectangleCfg configures a rectangle. Rectangles can be
// filled, outlined, colored, and have radius corners.
type RectangleCfg struct {
	Gradient       *GradientDef
	BorderGradient *GradientDef
	Shadow         *BoxShadow
	Shader         *Shader
	ID             string
	Width          float32
	Height         float32
	MinWidth       float32
	MinHeight      float32
	MaxHeight      float32
	Radius         float32 // ergonomics-audit:opt-plain — a rectangle is a primitive: radius 0 (sharp) and border 0 (none) are the real choices, and the theme default is not applicable
	BlurRadius     float32
	SizeBorder     float32 // ergonomics-audit:opt-plain — same primitive reasoning as Radius: 0 = no border, applied as-is
	Color          Color
	ColorBorder    Color
	Sizing         Sizing
	Disabled       bool
	Invisible      bool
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
