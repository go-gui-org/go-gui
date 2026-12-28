//go:build !js && !darwin && !android

package gl

import (
	"log"
	"math"
	"unsafe"

	gogl "github.com/go-gui-org/go-gui/gui/backend/internal/glbind"

	"github.com/go-gui-org/go-glyph"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/glyphconv"
	"github.com/go-gui-org/go-gui/gui/backend/internal/gpu"
	"github.com/go-gui-org/go-gui/gui/backend/internal/imgload"
)

// renderersDraw iterates render commands and draws them.
func (b *Backend) renderersDraw(w *gui.Window) {
	b.surfaces.Prune(w.Renderers())
	b.channels.PruneShaders(w.Renderers())
	b.retired.poll()
	b.sweepMemTextures()
	// Textures drawn last frame stay safe from the byte budget (#1239).
	b.textures.BeginFrame()
	// A truncated command list must not leak backend state into the
	// next frame: a bound filter FBO, the blend function of a filter, a
	// rotated MVP, or an enabled stencil test all persist on the GL
	// context. A balanced stream ends in exactly the restored state, so
	// this is a no-op for it.
	savedMVP := b.mvp
	savedStackLen := len(b.mvpStack)
	defer func() {
		// Queued glyph quads were laid out under state this cleanup is
		// about to reset; drawing them into the next frame would be
		// wrong, so a truncated stream drops them. A balanced stream
		// has none: restoreAfterGlyph flushed them.
		if b.glyphBack != nil {
			b.glyphBack.discard()
		}
		// Same for a queued SVG run (#895): a balanced stream drew it
		// after the loop, a truncated one drops it.
		b.svgVerts = b.svgVerts[:0]
		b.mvp = savedMVP
		b.mvpStack = b.mvpStack[:savedStackLen]
		b.usePipeline(&b.pipelines.solid)
		b.filterMSAA = false
		b.unbindFBO()
		blendToWindow()
		gogl.Viewport(0, 0, b.physW, b.physH)
		gogl.Disable(gogl.STENCIL_TEST)
	}()
	cmds := w.Renderers()
	for i := range cmds {
		b.drawCmd(w, &cmds[i])
	}
	// The stream may end on an SVG run; nothing after it would draw it.
	b.flushSvg()
}

// drawCmd draws one render command. RenderSvg only queues its
// triangles (#895); every other kind first draws the queued run, so
// the run paints under the same scissor, stencil, framebuffer and MVP
// it was queued under, and before anything later in the stream.
func (b *Backend) drawCmd(w *gui.Window, r *gui.RenderCmd) {
	if r.Kind != gui.RenderSvg {
		b.flushSvg()
	}
	switch r.Kind {
	case gui.RenderClip:
		b.drawClip(r)
	case gui.RenderRect:
		b.drawRect(r)
	case gui.RenderStrokeRect:
		b.drawStrokeRect(r)
	case gui.RenderText:
		b.drawText(r)
	case gui.RenderCircle:
		b.drawCircle(r)
	case gui.RenderLine:
		b.drawLine(r)
	case gui.RenderShadow:
		b.drawShadow(r)
	case gui.RenderBlur:
		b.drawBlur(r)
	case gui.RenderGradient:
		b.drawGradient(w, r)
	case gui.RenderGradientBorder:
		b.drawGradientBorder(r)
	case gui.RenderImage:
		b.drawImage(r)
	case gui.RenderSvg:
		b.drawSvg(r)
	case gui.RenderLayout:
		b.drawLayout(r)
	case gui.RenderLayoutTransformed:
		b.drawLayoutTransformed(r)
	case gui.RenderTextPath:
		b.drawTextPath(r)
	case gui.RenderRTF:
		b.drawRtf(r)
	case gui.RenderCustomShader:
		b.drawCustomShader(r)
	case gui.RenderFilterBegin:
		b.beginFilter(r)
	case gui.RenderFilterEnd:
		b.endFilter()

	case gui.RenderStencilBegin:
		b.beginStencilClip(r)
	case gui.RenderStencilEnd:
		b.endStencilClip(r)

	case gui.RenderRotateBegin:
		b.beginRotation(r)
	case gui.RenderRotateEnd:
		b.endRotation()
	case gui.RenderTransformBegin:
		b.beginTransform(r)
	case gui.RenderTransformEnd:
		b.endRotation()

	// Not emitted by the GL backend render path.
	case gui.RenderNone,
		gui.RenderFilterComposite,
		gui.RenderLayoutPlaced:
	}
}

// --- Individual draw commands ---

func (b *Backend) drawClip(r *gui.RenderCmd) {
	// Rounds outward: floor the near edge, ceil the far one, so a
	// fractional DPI scale never shaves the right or bottom pixel.
	x, y, w, h := gpu.ClipRect(r.X, r.Y, r.W, r.H, b.dpiScale)
	// GL scissor Y is bottom-up.
	gogl.Enable(gogl.SCISSOR_TEST)
	b.scissorOn = true
	gogl.Scissor(x, b.physH-y-h, w, h)
}

func (b *Backend) drawRect(r *gui.RenderCmd) {
	if !r.Fill {
		return
	}
	s := b.dpiScale
	x, y, w, h := gpu.SnapRect(r.X, r.Y, r.W, r.H, s)
	b.usePipeline(&b.pipelines.solid)
	b.drawQuad(x, y, w, h,
		r.Color, r.Radius*s, 0)
}

func (b *Backend) drawStrokeRect(r *gui.RenderCmd) {
	s := b.dpiScale
	x, y, w, h := gpu.SnapRect(r.X, r.Y, r.W, r.H, s)
	b.usePipeline(&b.pipelines.solid)
	b.drawQuad(x, y, w, h,
		r.Color, r.Radius*s, gpu.SnapThickness(r.Thickness, s))
}

func (b *Backend) drawCircle(r *gui.RenderCmd) {
	if !r.Fill || r.Radius <= 0 {
		return
	}
	s := b.dpiScale
	rad := r.Radius * s
	b.usePipeline(&b.pipelines.solid)
	b.drawQuad(
		(r.X-r.Radius)*s,
		(r.Y-r.Radius)*s,
		2*rad, 2*rad,
		r.Color, rad, 0)
}

func (b *Backend) drawLine(r *gui.RenderCmd) {
	s := b.dpiScale
	x0 := r.X * s
	y0 := r.Y * s
	x1 := r.OffsetX * s
	y1 := r.OffsetY * s

	// Compute line quad from two endpoints.
	dx := x1 - x0
	dy := y1 - y0
	length := float32(math.Sqrt(float64(dx*dx + dy*dy)))
	if length < 0.001 {
		return
	}
	thick := max(r.Thickness*s, 1.0)
	// Normal perpendicular to line direction.
	nx := -dy / length * thick * 0.5
	ny := dx / length * thick * 0.5

	cr, cg, cb, ca := gpu.NormColor(r.Color.R, r.Color.G, r.Color.B, r.Color.A)

	verts := [4]vertex{
		{X: x0 + nx, Y: y0 + ny, Z: 0, U: -1, V: -1, R: cr, G: cg, B: cb, A: ca},
		{X: x1 + nx, Y: y1 + ny, Z: 0, U: 1, V: -1, R: cr, G: cg, B: cb, A: ca},
		{X: x1 - nx, Y: y1 - ny, Z: 0, U: 1, V: 1, R: cr, G: cg, B: cb, A: ca},
		{X: x0 - nx, Y: y0 - ny, Z: 0, U: -1, V: 1, R: cr, G: cg, B: cb, A: ca},
	}

	b.usePipeline(&b.pipelines.solid)
	gogl.BindVertexArray(b.quadVAO)
	gogl.BindBuffer(gogl.ARRAY_BUFFER, b.quadVBO)
	gogl.BufferSubData(gogl.ARRAY_BUFFER, 0,
		4*vertexStride, vertPtr(&verts[0]))
	gogl.DrawElements(gogl.TRIANGLES, 6, gogl.UNSIGNED_SHORT, nil)
	gogl.BindVertexArray(0)
}

func (b *Backend) drawShadow(r *gui.RenderCmd) {
	s := b.dpiScale
	x := (r.X + r.OffsetX) * s
	y := (r.Y + r.OffsetY) * s
	w := r.W * s
	h := r.H * s
	blur := r.BlurRadius * s
	rad := r.Radius * s
	spread := r.Spread * s

	// The quad must cover the ring beyond the caster, and the vertex
	// radius carries the inflated corner (rad+spread); the fragment
	// shader subtracts spread back out for the caster cut-out.
	expand := blur*1.5 + spread
	qx := x - expand
	qy := y - expand
	qw := w + 2*expand
	qh := h + 2*expand

	b.usePipeline(&b.pipelines.shadow)

	// Pack caster offset into tm matrix.
	tm := gpu.IdentityTM()
	// Offset from shadow center to caster center in shadow-local
	// pixel coordinates. Positive values move the caster clip in
	// the same direction as the configured shadow offset.
	tm[12] = r.OffsetX * s // tm[3].x
	tm[13] = r.OffsetY * s // tm[3].y
	tm[14] = spread        // tm[3].z: shadow growth beyond the caster
	gogl.UniformMatrix4fv(b.pipelines.shadow.uTM, 1, false,
		&tm[0])

	b.drawQuad(qx, qy, qw, qh, r.Color, rad+spread, blur)
}

func (b *Backend) drawBlur(r *gui.RenderCmd) {
	s := b.dpiScale
	blur := r.BlurRadius * s
	rad := r.Radius * s
	expand := blur * 1.5

	b.usePipeline(&b.pipelines.blur)
	tm := gpu.IdentityTM()
	gogl.UniformMatrix4fv(b.pipelines.blur.uTM, 1, false,
		&tm[0])

	b.drawQuad(
		r.X*s-expand, r.Y*s-expand,
		r.W*s+2*expand, r.H*s+2*expand,
		r.Color, rad+expand, blur)
}

func (b *Backend) drawGradient(w *gui.Window, r *gui.RenderCmd) {
	if r.Gradient == nil || len(r.Gradient.Stops) == 0 ||
		r.W <= 0 || r.H <= 0 {
		return
	}
	s := b.dpiScale
	x, y, width, h := gpu.SnapRect(r.X, r.Y, r.W, r.H, s)
	rad := r.Radius * s

	stops := gui.NormalizeGradientStopsInto(
		r.Gradient.Stops, &b.normBuf, &b.sampledBuf)
	if len(stops) == 0 {
		return
	}
	if len(stops) < len(r.Gradient.Stops) {
		w.DebugGradientResampled(r.X, r.Y, len(stops), len(r.Gradient.Stops))
	}

	tm, tm2 := gpu.PackGradientUniforms(r.Gradient, stops, width, h)

	b.usePipeline(&b.pipelines.gradient)
	gogl.UniformMatrix4fv(b.pipelines.gradient.uTM, 1, false,
		&tm[0])
	// Stops 4-7 go straight to the fragment stage; uniforms are
	// program-scoped in GL, so this is the same program object.
	gogl.UniformMatrix4fv(b.pipelines.gradient.uTM2, 1, false,
		&tm2[0])

	b.drawQuad(x, y, width, h, gui.White, rad, 0)
}

func (b *Backend) drawGradientBorder(r *gui.RenderCmd) {
	if r.Gradient == nil || len(r.Gradient.Stops) == 0 {
		return
	}
	s := b.dpiScale
	rects := gui.GradientBorderRects(r)
	strips := gpu.SnapBorderStrips(r.X, r.Y, r.W, r.H, r.Thickness, s)
	b.usePipeline(&b.pipelines.solid)
	for i := range 4 {
		rc := &rects[i]
		st := &strips[i]
		bx, by, bw, bh := st.X, st.Y, st.W, st.H
		b.drawQuad(bx, by, bw, bh, rc.Color, 0, 0)
	}
}

func (b *Backend) drawImage(r *gui.RenderCmd) {
	var tex glTexture
	var ok bool
	if r.Surface != nil {
		tex, ok = b.surfaces.Resolve(r.Surface, b.uploadSurfaceTexture)
	} else {
		tex, ok = b.resolveImageTexture(r.Resource)
	}
	if !ok || tex.id == 0 {
		return
	}

	s := b.dpiScale
	x := r.X * s
	y := r.Y * s
	w := r.W * s
	h := r.H * s

	// Fill background, rounded as the image is.
	if r.Color.A > 0 {
		b.usePipeline(&b.pipelines.solid)
		b.drawQuad(x, y, w, h, r.Color, r.ClipRadius*s, 0)
	}

	gogl.ActiveTexture(gogl.TEXTURE0)
	gogl.BindTexture(gogl.TEXTURE_2D, tex.id)

	b.usePipeline(&b.pipelines.imageClip)
	if b.pipelines.imageClip.uTex >= 0 {
		gogl.Uniform1i(b.pipelines.imageClip.uTex, 0)
	}
	// Opacity rides the vertex color: the imageClip shader
	// multiplies texel alpha by it, so faded and disabled
	// images blend instead of painting opaque.
	// The filter lives on the texture, which the cache shares between
	// every draw of this source. A nearest draw switches it for its own
	// quad and switches it back, so the next linear draw is unchanged.
	nearest := r.ImageFilter == gui.ImageFilterNearest
	if nearest {
		setTextureFilter(gogl.NEAREST)
	}
	b.drawQuadUV(x, y, w, h,
		gui.White.WithOpacity(r.Opacity), r.ClipRadius*s)
	if nearest {
		setTextureFilter(gogl.LINEAR)
	}
	gogl.BindTexture(gogl.TEXTURE_2D, 0)
}

// setTextureFilter sets the min and mag filter of the bound 2D texture.
func setTextureFilter(f int32) {
	gogl.TexParameteri(gogl.TEXTURE_2D, gogl.TEXTURE_MIN_FILTER, f)
	gogl.TexParameteri(gogl.TEXTURE_2D, gogl.TEXTURE_MAG_FILTER, f)
}

// sweepMemTextures deletes the textures of mem: images that left gui's
// registry — dropped, evicted or registered again — since the last sweep.
// A frame with no removal costs one atomic load (#1230).
func (b *Backend) sweepMemTextures() {
	if b.memSweep.Due() {
		b.textures.Sweep(keepTexture)
	}
}

// resolveImageTexture returns the uploaded texture for a render
// command's Resource, uploading on first use.
//
// A mem: source names a buffer in gui's in-memory registry: it has no
// path, so it skips path resolution and the AllowedImageRoots sandbox
// (see gui.LookupImage on why that is safe). A dropped one draws
// nothing. The texture is cached under the Resource string with the
// registration's serial; a draw that finds another serial — the key was
// registered again — uploads anew, and Set deletes the old texture.
func (b *Backend) resolveImageTexture(res string) (glTexture, bool) {
	if gui.IsMemImage(res) {
		mi, ok := gui.LookupImage(res)
		if !ok {
			return glTexture{}, false
		}
		tex, hit := b.textures.Get(res)
		if !hit || tex.serial != mi.Serial {
			tex = createTexture(int32(mi.W), int32(mi.H), mi.Pix)
			tex.serial = mi.Serial
			b.textures.Set(res, tex)
		}
		return tex, true
	}

	path, ok := b.imagePathCache.Get(res)
	if !ok {
		var err error
		path, err = imgload.ResolveValidatedPath(
			res, b.allowedImageRoots)
		if err != nil {
			log.Printf("gl: drawImage: %v", err)
			path = "-"
		}
		b.imagePathCache.Set(res, path)
	}
	if path == "-" {
		return glTexture{}, false
	}

	tex, ok := b.textures.Get(path)
	if !ok {
		var err error
		tex, err = b.loadImageTexture(path)
		if err != nil {
			log.Printf("gl: drawImage: %v", err)
		}
		b.textures.Set(path, tex)
	}
	return tex, true
}

func (b *Backend) drawText(r *gui.RenderCmd) {
	if b.textSys == nil || len(r.Text) == 0 {
		return
	}
	if gui.DrawTextTransformed(r, b.textSys,
		guiStyleToGlyphConfig,
		func(layout glyph.Layout, grad *glyph.GradientConfig) {
			b.useGlyphPipeline()
			if grad != nil {
				b.textSys.DrawLayoutTransformedWithGradient(
					layout, r.X, r.Y, *r.LayoutTransform, grad)
			} else {
				b.textSys.DrawLayoutTransformed(
					layout, r.X, r.Y, *r.LayoutTransform)
			}
			b.restoreAfterGlyph()
		}) {
		return
	}
	cfg := glyphconv.GuiTextConfigFromRender(r)

	// Glyph renders with its own GL calls through the
	// glyphBackend. Need to use a simple textured-quad
	// pipeline for it.
	b.useGlyphPipeline()
	if err := b.textSys.DrawText(r.X, r.Y, r.Text, cfg); err != nil && !b.textErrLogged {
		// Warn once per backend: a persistent failure (e.g. missing
		// font) would otherwise log every frame.
		b.textErrLogged = true
		log.Printf("gl: DrawText: %v", err)
	}
	b.restoreAfterGlyph()
}

func (b *Backend) drawTextPath(r *gui.RenderCmd) {
	layout, placements, err := gui.ComputeTextPathPlacements(
		r, b.textSys, &b.textPathPlacements,
		guiStyleToGlyphConfig)
	if err != nil || len(placements) == 0 {
		return
	}
	b.textPathPlacements = placements
	b.useGlyphPipeline()
	b.textSys.DrawLayoutPlaced(layout, placements)
	b.restoreAfterGlyph()
}

func (b *Backend) drawLayout(r *gui.RenderCmd) {
	if b.textSys == nil || r.LayoutPtr == nil {
		return
	}
	b.useGlyphPipeline()
	if r.TextGradient != nil {
		b.textSys.DrawLayoutWithGradient(
			*r.LayoutPtr, r.X, r.Y, r.TextGradient,
		)
		b.restoreAfterGlyph()
		return
	}
	b.textSys.DrawLayout(*r.LayoutPtr, r.X, r.Y)
	b.restoreAfterGlyph()
}

func (b *Backend) drawLayoutTransformed(r *gui.RenderCmd) {
	if b.textSys == nil || r.LayoutPtr == nil ||
		r.LayoutTransform == nil {
		return
	}
	b.useGlyphPipeline()
	if r.TextGradient != nil {
		b.textSys.DrawLayoutTransformedWithGradient(
			*r.LayoutPtr, r.X, r.Y,
			*r.LayoutTransform, r.TextGradient,
		)
		b.restoreAfterGlyph()
		return
	}
	b.textSys.DrawLayoutTransformed(
		*r.LayoutPtr, r.X, r.Y, *r.LayoutTransform,
	)
	b.restoreAfterGlyph()
}

func (b *Backend) drawRtf(r *gui.RenderCmd) {
	b.drawLayout(r)
}

func (b *Backend) drawCustomShader(r *gui.RenderCmd) {
	if r.Shader == nil || r.Shader.GLSL == "" {
		return
	}
	p, err := b.getOrBuildCustomPipeline(r.Shader)
	if err != nil {
		b.customOnce.Do(func() {
			log.Printf("gl: custom shader compile: %v", err)
		})
		return
	}

	s := b.dpiScale
	b.usePipeline(&p)
	// Keyed off Shader.Surface, which also chose the channel program, so
	// that program is never drawn with its channel textures unbound.
	if r.Shader.Surface != nil {
		var ch glChannels
		var ok bool
		if b.dmabuf != nil {
			ch, ok = b.channels.ResolveFrame(r.Shader.Surface, b.uploadChannels, b.importChannels)
		} else {
			ch, ok = b.channels.ResolvePlanes(r.Shader.Surface, b.uploadChannels)
		}
		b.bindChannels(ch, ok)
	}

	// Pack params into tm matrix (up to 16 floats → 4 columns).
	var tm [16]float32
	for i := range min(len(r.Shader.Params), 16) {
		tm[i] = r.Shader.Params[i]
	}
	gogl.UniformMatrix4fv(p.uTM, 1, false, &tm[0])
	if p.uBuiltin >= 0 {
		builtins := r.ShaderBuiltinsAt(s)
		gogl.UniformMatrix4fv(p.uBuiltin, 1, false, &builtins[0])
	}

	b.drawQuad(r.X*s, r.Y*s, r.W*s, r.H*s,
		r.Color, r.Radius*s, 0)
}

// --- Filter (glow) ---

// maxFilterLayers caps the composite repeat count. Layers is the
// count of feMergeNode elements in an SVG filter, so an untrusted
// document can name an arbitrary number of them; past a handful the
// glow is already saturated and each extra pass is a full-layer
// blend. Mirrors the soft backend's maxFilterLayers.
const maxFilterLayers = 32

func (b *Backend) beginFilter(r *gui.RenderCmd) {
	if !b.ensureFilterFBO(b.physW, b.physH) {
		return
	}
	blendToFilterLayer()
	b.filterBlur = r.BlurRadius * b.dpiScale
	// Clamped: Layers is the feMergeNode count of an untrusted SVG
	// filter, and endFilter composites once per layer. Mirrors the
	// soft backend's maxFilterLayers.
	b.filterLayer = min(max(r.Layers, 1), maxFilterLayers)
	b.filterColorMatrix = r.ColorMatrix

	// The filter content is drawn multisampled, like the main pass, so
	// shapes inside a filter container keep smooth edges (#823).
	// endFilter resolves it into filterTexA before the blur reads it.
	b.filterMSAA = b.msaaSamples > 1 &&
		b.msaaFilter.ensure(b.physW, b.physH, b.msaaSamples)
	clearMask := uint32(gogl.COLOR_BUFFER_BIT)
	if b.filterMSAA {
		gogl.BindFramebuffer(gogl.FRAMEBUFFER, b.msaaFilter.fbo)
		clearMask |= gogl.STENCIL_BUFFER_BIT
	} else {
		b.bindFBO(b.filterTexA)
	}
	gogl.Viewport(0, 0, b.physW, b.physH)
	gogl.ClearColor(0, 0, 0, 0)
	gogl.Clear(clearMask)
}

func (b *Backend) endFilter() {
	if b.filterMSAA {
		b.filterMSAA = false
		b.bindFBO(b.filterTexA)
		b.resolve(&b.msaaFilter, b.filterFBO)
	}
	b.unbindFBO()
	gogl.Viewport(0, 0, b.physW, b.physH)

	// A nested bracket (an SVG filter in a filter container) has set the
	// factors for the window. The passes below draw into the layers again.
	blendToFilterLayer()

	layers := b.filterLayer
	layers = max(layers, 1)

	// compositeSrc tracks which texture holds the final result.
	compositeSrc := b.filterTexA

	// Blur passes (skip when blur < 1).
	if b.filterBlur >= 1 {
		stdDev := b.filterBlur

		// Horizontal pass A→B.
		b.bindFBO(b.filterTexB)
		gogl.ClearColor(0, 0, 0, 0)
		gogl.Clear(gogl.COLOR_BUFFER_BIT)
		b.usePipeline(&b.pipelines.filterBlurH)
		var tm [16]float32
		tm[0] = stdDev
		gogl.UniformMatrix4fv(b.pipelines.filterBlurH.uTM, 1,
			false, &tm[0])
		gogl.ActiveTexture(gogl.TEXTURE0)
		gogl.BindTexture(gogl.TEXTURE_2D, b.filterTexA)
		if b.pipelines.filterBlurH.uTex >= 0 {
			gogl.Uniform1i(b.pipelines.filterBlurH.uTex, 0)
		}
		b.drawQuadTex(0, 0, float32(b.physW), float32(b.physH),
			gui.White)
		gogl.BindTexture(gogl.TEXTURE_2D, 0)

		// Vertical pass B→A.
		b.bindFBO(b.filterTexA)
		gogl.ClearColor(0, 0, 0, 0)
		gogl.Clear(gogl.COLOR_BUFFER_BIT)
		b.usePipeline(&b.pipelines.filterBlurV)
		gogl.UniformMatrix4fv(b.pipelines.filterBlurV.uTM, 1,
			false, &tm[0])
		gogl.ActiveTexture(gogl.TEXTURE0)
		gogl.BindTexture(gogl.TEXTURE_2D, b.filterTexB)
		if b.pipelines.filterBlurV.uTex >= 0 {
			gogl.Uniform1i(b.pipelines.filterBlurV.uTex, 0)
		}
		b.drawQuadTex(0, 0, float32(b.physW), float32(b.physH),
			gui.White)
		gogl.BindTexture(gogl.TEXTURE_2D, 0)
		// After blur, result is in filterTexA.
	}

	// Color matrix pass A→B (if color matrix is set).
	if b.filterColorMatrix != nil {
		b.bindFBO(b.filterTexB)
		gogl.ClearColor(0, 0, 0, 0)
		gogl.Clear(gogl.COLOR_BUFFER_BIT)
		b.usePipeline(&b.pipelines.filterColor)
		gogl.UniformMatrix4fv(b.pipelines.filterColor.uTM, 1,
			false, &b.filterColorMatrix[0])
		gogl.ActiveTexture(gogl.TEXTURE0)
		gogl.BindTexture(gogl.TEXTURE_2D, b.filterTexA)
		if b.pipelines.filterColor.uTex >= 0 {
			gogl.Uniform1i(b.pipelines.filterColor.uTex, 0)
		}
		b.drawQuadTex(0, 0, float32(b.physW), float32(b.physH),
			gui.White)
		gogl.BindTexture(gogl.TEXTURE_2D, 0)
		compositeSrc = b.filterTexB
	}

	b.unbindFBO()
	blendToWindow()
	gogl.Viewport(0, 0, b.physW, b.physH)

	// Composite: draw result texture once per layer at full alpha.
	b.usePipeline(&b.pipelines.filterTex)
	gogl.ActiveTexture(gogl.TEXTURE0)
	gogl.BindTexture(gogl.TEXTURE_2D, compositeSrc)
	if b.pipelines.filterTex.uTex >= 0 {
		gogl.Uniform1i(b.pipelines.filterTex.uTex, 0)
	}
	for range layers {
		b.drawQuadTex(0, 0, float32(b.physW), float32(b.physH),
			gui.White)
	}
	gogl.BindTexture(gogl.TEXTURE_2D, 0)
}

// --- Stencil clip ---

func (b *Backend) beginStencilClip(r *gui.RenderCmd) {
	s := b.dpiScale
	depth := r.StencilDepth

	// Enable stencil test.
	gogl.Enable(gogl.STENCIL_TEST)

	// Write to stencil: increment where SDF passes.
	gogl.StencilFunc(gogl.ALWAYS, 0, 0xFF)
	gogl.StencilOp(gogl.KEEP, gogl.KEEP, gogl.INCR)
	gogl.ColorMask(false, false, false, false)

	// Draw rounded-rect mask using stencil pipeline.
	b.usePipeline(&b.pipelines.stencil)
	b.drawQuad(r.X*s, r.Y*s, r.W*s, r.H*s,
		gui.White, r.Radius*s, 0)

	// Restore color writes; set stencil test for children.
	gogl.ColorMask(true, true, true, true)
	gogl.StencilFunc(gogl.LEQUAL, int32(depth), 0xFF)
	gogl.StencilOp(gogl.KEEP, gogl.KEEP, gogl.KEEP)
}

func (b *Backend) endStencilClip(r *gui.RenderCmd) {
	s := b.dpiScale
	depth := r.StencilDepth

	// Decrement stencil where SDF passes.
	gogl.StencilFunc(gogl.ALWAYS, 0, 0xFF)
	gogl.StencilOp(gogl.KEEP, gogl.KEEP, gogl.DECR)
	gogl.ColorMask(false, false, false, false)

	b.usePipeline(&b.pipelines.stencil)
	b.drawQuad(r.X*s, r.Y*s, r.W*s, r.H*s,
		gui.White, r.Radius*s, 0)

	gogl.ColorMask(true, true, true, true)

	if depth <= 1 {
		gogl.Disable(gogl.STENCIL_TEST)
	} else {
		gogl.StencilFunc(gogl.LEQUAL, int32(depth-1), 0xFF)
		gogl.StencilOp(gogl.KEEP, gogl.KEEP, gogl.KEEP)
	}
}

// --- Glyph pipeline helpers ---

// useGlyphPipeline sets up minimal GL state for glyph's
// DrawBackend to render textured quads. Glyph uses its own
// VAO/VBO but needs blend and our projection active.
func (b *Backend) useGlyphPipeline() {
	// Glyph draws through its own backend which issues raw GL
	// calls. We need a simple textured-quad shader active.
	b.usePipeline(&b.pipelines.filterTex)
	if b.pipelines.filterTex.uTex >= 0 {
		gogl.Uniform1i(b.pipelines.filterTex.uTex, 0)
	}
	tm := gpu.IdentityTM()
	gogl.UniformMatrix4fv(b.pipelines.filterTex.uTM, 1, false,
		&tm[0])
}

func (b *Backend) restoreAfterGlyph() {
	// Draw the text command's queued quads now, while its scissor,
	// stencil and framebuffer still hold (#816). A batch must never
	// cross into the next RenderCmd.
	if b.glyphBack != nil {
		b.glyphBack.flush()
	}
	// Re-bind the quad VAO in case glyph changed it.
	gogl.BindVertexArray(0)
}

// --- Helpers ---

func vertPtr(v *vertex) unsafe.Pointer {
	return unsafe.Pointer(v)
}
