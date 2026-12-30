package gui

// shapeEffects holds optional visual effect fields.
type shapeEffects struct {
	Shadow         *BoxShadow
	Gradient       *GradientDef
	BorderGradient *GradientDef
	Shader         *Shader
	ColorFilter    *ColorFilter
	BlurRadius     float32

	// focusRing is the theme's focus glow on a shape that already has its
	// own Shadow; it is drawn over that shadow (#1748). Nil otherwise: a
	// shape with no shadow takes the glow in Shadow itself. So focusRing is
	// only ever set together with Shadow.
	focusRing *BoxShadow

	// focusOutline is the extra focus ring of a control (#1430). The
	// zero value draws nothing. Held by value: it adds no allocation
	// to the one the focused shape's effects already cost.
	focusOutline focusOutline

	// shaderBuiltins backs RenderCmd.shaderBuiltins for this shape's
	// shader. It is rewritten on every render pass, so a render-only
	// animation reuses it instead of allocating per pass.
	shaderBuiltins [16]float32

	// imageSurface is ImageCfg.Surface, kept here rather than on Shape
	// so the field does not grow every shape (TestShapeFitsSizeClass).
	imageSurface *PixelSurface

	// groupTitle is a titled container's group-box label, a text shape
	// the container draws itself (renderGroupBoxTitle), and titleBG is
	// ContainerCfg.TitleBG behind it. Here rather than on Shape for the
	// same reason as imageSurface (#1238). titleBand is half a line of
	// the label, the band outside its border (groupTitleBand); a label
	// with more lines is taller than twice it.
	groupTitle *Shape
	titleBG    Color
	titleBand  float32
	// titleCorner is ContainerCfg.TitleCorner. A bottom corner puts
	// the band below the bottom border instead.
	titleCorner TitleCorner

	// grid is the Grid or UniformGrid state of a grid container, and the
	// cell placement of a view wrapped in GridCell. Here rather than on
	// Shape for the same reason as imageSurface (#1579).
	grid *gridInfo
}
