package gui

import "github.com/go-gui-org/go-glyph"

// RenderKind identifies the type of drawing command stored in a
// RenderCmd. The renderer pipeline emits a flat []RenderCmd slice;
// the dispatch loop switches on Kind to draw each command.
type RenderKind uint8

// RenderKind values.
const (
	RenderNone RenderKind = iota
	RenderClip
	RenderRect
	RenderStrokeRect
	RenderCircle
	RenderImage
	RenderText
	RenderLine
	RenderShadow
	RenderBlur
	RenderGradient
	RenderGradientBorder
	RenderSvg
	RenderLayout
	RenderLayoutTransformed
	RenderLayoutPlaced
	RenderFilterBegin
	RenderFilterEnd
	RenderFilterComposite
	RenderCustomShader
	RenderTextPath
	RenderRTF
	RenderRotateBegin
	RenderRotateEnd
	RenderStencilBegin
	RenderStencilEnd
	RenderTransformBegin
	RenderTransformEnd
)

// renderGuardWarned is a 32-bit per-kind mask: the kind count
// must fit in it. Appending a kind past 31 fails the build here
// instead of silently sharing no warn-once slot.
const _ uint = 32 - uint(RenderTransformEnd) - 1

// RenderCmd is a flat discriminated struct holding all draw
// command variants. Kind selects which fields are meaningful.
// Stored in a pre-allocated slice reused via renderers[:0] each
// frame to minimize heap allocations.
type RenderCmd struct {
	ColorMatrix *[16]float32 // FilterBegin: color transform
	// Homography is the view transform a TransformBegin opens: a
	// row-major 3x3 matrix in logical pixels, mapping a point in the
	// view's own frame to its parent's frame. A backend multiplies it
	// into its MVP, after scaling it to physical pixels. It points into
	// the shape, so it is valid until the next view rebuild. X, Y, W
	// and H carry the view's box in its own frame.
	Homography *[9]float32

	// shaderBuiltins is a RenderCustomShader's built-in uniform block
	// in logical pixels; backends read it through ShaderBuiltinsAt. It
	// points into the shape, so it is valid until the next render pass.
	shaderBuiltins *[16]float32

	// Pointer fields.
	Shader       *Shader
	Gradient     *GradientDef
	TextStylePtr *TextStyle            // full text style (typeface, etc.)
	TextGradient *glyph.GradientConfig // text gradient for glyph-layout draws
	textPath     *textPathData         // SVG textPath placement data
	LayoutPtr    *glyph.Layout         // pre-shaped glyph layout
	// LayoutTransform holds the affine for RenderLayoutTransformed and,
	// when set, for RenderText (canvas affine text). The backend's
	// drawText draws a cached layout with it; unset means the fast
	// DrawText path. Keep the field on RenderText so the canvas can
	// carry skew/squash without shaping in gui (see #436).
	LayoutTransform *glyph.AffineTransform

	// String data.
	Text     string // Text
	FontName string // Text font family
	Resource string // Image file path

	// Surface is the mutable source of a RenderImage, overriding
	// Resource. Backends upload a new frame on their own thread. A
	// RenderCustomShader reads its surface from Shader.Surface; see
	// DrawnSurface.
	Surface *PixelSurface

	// Slice data (Svg).
	Triangles    []float32
	VertexColors []Color
	ClipGroup    int // Svg clip group id
	Layers       int // FilterComposite
	groupIdx     int // FilterBegin

	// Position/size — used by most kinds.
	X, Y float32
	W, H float32

	Radius float32

	// Type-specific numerics.
	Thickness  float32 // StrokeRect, GradientBorder
	BlurRadius float32 // Shadow, Blur
	Spread     float32 // Shadow: grows the shadow shape beyond the caster
	Scale      float32 // Svg, FilterBegin
	OffsetX    float32 // Shadow; Line X1
	OffsetY    float32 // Shadow; Line Y1
	ClipRadius float32 // Image
	Opacity    float32 // Image: texel alpha multiplier 0..1.
	// Folded at emit from shape opacity and the disabled dim
	// (see imageAlpha), so backends apply it to the sampled
	// pixels; the bg fill in Color carries its own dimming.
	// Emitters always set it; 1 is opaque.
	FontSize   float32 // Text font size (points)
	FontAscent float32 // Text font ascent (pixels)
	TextWidth  float32 // Text source width (pixels)

	// SVG animation rotation (degrees, center in SVG space).
	RotAngle float32
	RotCX    float32
	RotCY    float32

	// SVG animateTransform translate + scale, and the canvas
	// Translate/ScaleBy/Rotate matrix. Applied to each vertex as
	// x' = x*ScaleX + y*XformXY + TransX,
	// y' = x*XformYX + y*ScaleY + TransY,
	// before rotation. Only honored when HasXform is true.
	// XformXY/XformYX are the off-diagonal terms: zero for an SVG
	// animateTransform and for a translate+scale canvas, nonzero once
	// a canvas Rotate turns the axes (#904).
	TransX  float32
	TransY  float32
	ScaleX  float32
	ScaleY  float32
	XformXY float32
	XformYX float32
	// Optional multiplier for SVG vertex alpha (0..1) to avoid
	// per-frame vertex color copies when animating opacity.
	VertexAlphaScale float32

	// Visual properties.
	Color Color
	Kind  RenderKind

	StencilDepth uint8 // StencilBegin/End
	// ImageFilter is the texel sampling for an Image. The zero value
	// is linear; a backend tests only for ImageFilterNearest.
	ImageFilter ImageFilter

	// Flags.
	Fill       bool // Rect fill, Circle fill
	IsClipMask bool // Svg stencil mask
	HasXform   bool

	HasVertexAlpha bool
	// SnapAsRule marks a line, so that equal lines look equal at a
	// fractional scale (#1434). On a filled RenderRect, the short side of
	// the rect takes one whole device thickness at every position. On a
	// RenderStrokeRect with no radius, the left and top bands snap from
	// their far side, so boxes that overlap by the border width draw one
	// shared line. Without it, edges round, so fills tile.
	SnapAsRule bool
	// VertexColorsFlat says the VertexColors are not a gradient mesh:
	// every triangle has one color, and the triangles must blend over
	// each other in order, as separate flat commands would (#945). A
	// merged canvas batch sets it, so marks of different colors share
	// one command. A backend that blends every triangle in submit
	// order already draws it right and can ignore the flag; a backend
	// that draws vertex colors as one seamless mesh must not.
	VertexColorsFlat bool
}

// TextPathData holds pre-computed path data for RenderTextPath.
type textPathData struct {
	Polyline []float32 // flattened path [x0,y0, x1,y1, ...]
	Table    []float32 // cumulative arc-length table
	totalLen float32
	Offset   float32           // resolved start offset (screen coords)
	Anchor   SvgTextAnchor     // text-anchor alignment
	method   svgTextPathMethod // glyph placement method
}
