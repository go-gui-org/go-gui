package gui

import (
	"errors"
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
)

// ptToMM converts PostScript points to millimeters.
const ptToMM = 25.4 / 72.0

// maxPDFImageBytes caps a file image embedded in a PDF export.
// fpdf holds the whole file in memory, so an unbounded embed lets
// one oversized image OOM the exporter. Larger images are skipped.
const maxPDFImageBytes = 64 << 20

// pdfCtx holds coordinate-transform state shared by PDF render
// helpers.
type pdfCtx struct {
	pdf   *fpdf.Fpdf
	tr    func(string) string
	scale float32
	ox    float64 // margin offset X (mm)
	oy    float64 // margin offset Y (mm)
}

// sc scales a logical-pixel length to millimetres. It multiplies in
// float64: a float32 product overflowed to +Inf for a huge but finite
// value under a scale above 1, and fpdf wrote that Inf into the page.
func (c *pdfCtx) sc(v float32) float64 { return float64(v) * float64(c.scale) }

func (c *pdfCtx) px(x float32) float64 { return c.sc(x) + c.ox }
func (c *pdfCtx) py(y float32) float64 { return c.sc(y) + c.oy }
func (c *pdfCtx) pw(w float32) float64 { return c.sc(w) }
func (c *pdfCtx) ph(h float32) float64 { return c.sc(h) }

// renderToPDF renders a slice of RenderCmd to a PDF file at
// job.OutputPath. sourceW and sourceH are the source viewport
// dimensions in pixels (points).
//
//nolint:gocyclo // render command kind dispatch
func renderToPDF(renderers []RenderCmd, job PrintJob,
	sourceW, sourceH float32) error {

	if !f32IsFinite(sourceW) || !f32IsFinite(sourceH) {
		return errors.New("source dimensions must be finite")
	}
	if sourceW <= 0 || sourceH <= 0 {
		return errors.New("source dimensions must be positive")
	}
	if strings.TrimSpace(job.OutputPath) == "" {
		return errors.New("output_path is required")
	}

	pageW, pageH := PrintPageSize(job.Paper, job.Orientation)
	m := job.Margins

	printableW := (pageW - m.Left - m.Right) * ptToMM
	printableH := (pageH - m.Top - m.Bottom) * ptToMM

	if printableW <= 0 || printableH <= 0 {
		return errors.New("printable area is zero or negative")
	}

	// Scale factor: fit source viewport into printable area.
	var scale float32
	switch job.ScaleMode {
	case PrintScaleActualSize:
		// 1pt source = 1pt print (assume 72 DPI screen)
		scale = ptToMM
	default: // FitToPage
		sx := printableW / sourceW
		sy := printableH / sourceH
		scale = min(sx, sy)
	}

	orientation := "P"
	if job.Orientation == PrintLandscape {
		orientation = "L"
	}

	pdf := fpdf.NewCustom(&fpdf.InitType{
		OrientationStr: orientation,
		UnitStr:        "mm",
		Size: fpdf.SizeType{
			Wd: float64(pageW * ptToMM),
			Ht: float64(pageH * ptToMM),
		},
	})
	pdf.SetAutoPageBreak(false, 0)
	pdf.AddPage()

	// Translate UTF-8 to cp1252 for built-in PDF fonts.
	tr := pdf.UnicodeTranslatorFromDescriptor("")

	ctx := pdfCtx{
		pdf:   pdf,
		tr:    tr,
		scale: scale,
		ox:    float64(m.Left * ptToMM),
		oy:    float64(m.Top * ptToMM),
	}

	// Header/footer rendering.
	if job.Header.Enabled {
		renderHeaderFooter(pdf, tr, job.Header, job, pageW, m, true)
	}
	if job.Footer.Enabled {
		renderHeaderFooter(pdf, tr, job.Footer, job, pageW, m, false)
	}

	_, pageHMM := pdf.GetPageSize()
	gs := newPDFGState(pdf, &ctx, pdf.GetConversionRatio(), pageHMM)

	for _, cmd := range renderers {
		switch cmd.Kind {
		case RenderRect:
			pdfRenderRect(&ctx, cmd)
		case RenderStrokeRect:
			pdfRenderStrokeRect(&ctx, cmd)
		case RenderText:
			pdfRenderText(&ctx, cmd)
		case RenderLine:
			pdfRenderLine(&ctx, cmd)
		case RenderCircle:
			pdfRenderCircle(&ctx, cmd)
		case RenderImage:
			pdfRenderImage(&ctx, cmd)
		case RenderClip:
			gs.setClip(&cmd)
		case RenderGradient:
			pdfRenderGradient(&ctx, cmd)
		case RenderGradientBorder:
			pdfRenderGradientBorder(&ctx, cmd)
		case RenderSvg:
			pdfRenderSvg(&ctx, cmd)
		case RenderLayout, RenderLayoutTransformed, RenderRTF:
			pdfRenderLayout(&ctx, cmd)
		case RenderTextPath:
			pdfRenderTextPath(&ctx, cmd)
		case RenderStencilBegin:
			// A rounded-rect stencil is drawn as a rect clip.
			gs.beginStencil(&cmd)
		case RenderStencilEnd:
			gs.endStencil()
		case RenderRotateBegin:
			gs.beginRotate(&cmd)
		case RenderTransformBegin:
			gs.beginTransform(&cmd)
		case RenderRotateEnd, RenderTransformEnd:
			gs.pop()
		case RenderNone:
			// Marker only.
			continue
		case RenderShadow, RenderBlur, RenderFilterBegin,
			RenderFilterEnd, RenderFilterComposite,
			RenderCustomShader, RenderLayoutPlaced:
			// No PDF equivalent: glow/blur need raster
			// compositing, shaders need GLSL, and placed
			// layouts are positioning metadata. Skipped
			// rather than approximated.
			continue
		}
	}

	// Close any remaining clips and transforms.
	gs.unwind()

	if pdf.Err() {
		return fmt.Errorf("pdf generation: %w", pdf.Error())
	}
	return writePDFAtomically(pdf, job.OutputPath)
}

// writePDFAtomically stages the document beside its destination and
// renames it into place, so a failed export leaves no truncated PDF
// at path.
func writePDFAtomically(pdf *fpdf.Fpdf, path string) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".go-gui-print-*.pdf")
	if err != nil {
		return fmt.Errorf("pdf temp file: %w", err)
	}
	tmpName := tmp.Name()
	if err := pdf.Output(tmp); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return fmt.Errorf("pdf write: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("pdf write: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("pdf rename: %w", err)
	}
	return nil
}

func pdfRenderRect(ctx *pdfCtx, cmd RenderCmd) {
	r, g, b := cmd.Color.R, cmd.Color.G, cmd.Color.B
	ctx.pdf.SetFillColor(int(r), int(g), int(b))
	alphaSet := setAlpha(ctx.pdf, cmd.Color)
	if cmd.Radius > 0 {
		pdfRoundedRect(ctx.pdf, ctx.px(cmd.X), ctx.py(cmd.Y),
			ctx.pw(cmd.W), ctx.ph(cmd.H),
			ctx.sc(cmd.Radius), "F")
	} else {
		ctx.pdf.Rect(ctx.px(cmd.X), ctx.py(cmd.Y),
			ctx.pw(cmd.W), ctx.ph(cmd.H), "F")
	}
	if alphaSet {
		resetAlpha(ctx.pdf)
	}
}

// pdfRoundedRect draws a rounded rectangle with fpdf's path calls, in
// fpdf user units. fpdf's own RoundedRect opens a graphics state ("q")
// that it never ends: it shares its path with ClipRoundedRect, whose
// ClipEnd ends it. Each stray q then took a Q that pdfGState meant for a
// clip, so clips piled up and an alpha set before it came back. The path
// calls open no graphics state.
func pdfRoundedRect(pdf *fpdf.Fpdf, x, y, w, h, r float64, style string) {
	r = min(r, w/2, h/2)
	if !(r > 0) {
		pdf.Rect(x, y, w, h, style)
		return
	}
	// A cubic Bézier with its control points at 4/3·(√2−1) of the
	// radius from the ends is the usual quarter-circle approximation.
	c := r * (4.0 / 3.0) * (math.Sqrt2 - 1)
	pdf.MoveTo(x+r, y)
	pdf.LineTo(x+w-r, y)
	pdf.CurveBezierCubicTo(x+w-r+c, y, x+w, y+r-c, x+w, y+r)
	pdf.LineTo(x+w, y+h-r)
	pdf.CurveBezierCubicTo(x+w, y+h-r+c, x+w-r+c, y+h, x+w-r, y+h)
	pdf.LineTo(x+r, y+h)
	pdf.CurveBezierCubicTo(x+r-c, y+h, x, y+h-r+c, x, y+h-r)
	pdf.LineTo(x, y+r)
	pdf.CurveBezierCubicTo(x, y+r-c, x+r-c, y, x+r, y)
	pdf.ClosePath()
	pdf.DrawPath(style)
}

func pdfRenderStrokeRect(ctx *pdfCtx, cmd RenderCmd) {
	r, g, b := cmd.Color.R, cmd.Color.G, cmd.Color.B
	ctx.pdf.SetDrawColor(int(r), int(g), int(b))
	alphaSet := setAlpha(ctx.pdf, cmd.Color)
	lw := max(cmd.Thickness, 1)
	ctx.pdf.SetLineWidth(ctx.sc(lw))
	if cmd.Radius > 0 {
		pdfRoundedRect(ctx.pdf, ctx.px(cmd.X), ctx.py(cmd.Y),
			ctx.pw(cmd.W), ctx.ph(cmd.H),
			ctx.sc(cmd.Radius), "D")
	} else {
		ctx.pdf.Rect(ctx.px(cmd.X), ctx.py(cmd.Y),
			ctx.pw(cmd.W), ctx.ph(cmd.H), "D")
	}
	if alphaSet {
		resetAlpha(ctx.pdf)
	}
}

func pdfRenderLine(ctx *pdfCtx, cmd RenderCmd) {
	r, g, b := cmd.Color.R, cmd.Color.G, cmd.Color.B
	ctx.pdf.SetDrawColor(int(r), int(g), int(b))
	alphaSet := setAlpha(ctx.pdf, cmd.Color)
	lw := max(cmd.Thickness, 1)
	ctx.pdf.SetLineWidth(ctx.sc(lw))
	ctx.pdf.Line(ctx.px(cmd.X), ctx.py(cmd.Y),
		ctx.px(cmd.OffsetX), ctx.py(cmd.OffsetY))
	if alphaSet {
		resetAlpha(ctx.pdf)
	}
}

func pdfRenderCircle(ctx *pdfCtx, cmd RenderCmd) {
	r, g, b := cmd.Color.R, cmd.Color.G, cmd.Color.B
	radius := cmd.W / 2
	cx := cmd.X + radius
	cy := cmd.Y + radius
	style := "F"
	if cmd.Fill {
		ctx.pdf.SetFillColor(int(r), int(g), int(b))
	} else {
		ctx.pdf.SetDrawColor(int(r), int(g), int(b))
		style = "D"
	}
	alphaSet := setAlpha(ctx.pdf, cmd.Color)
	ctx.pdf.Circle(ctx.px(cx), ctx.py(cy), ctx.pw(radius), style)
	if alphaSet {
		resetAlpha(ctx.pdf)
	}
}

func pdfRenderImage(ctx *pdfCtx, cmd RenderCmd) {
	path := cmd.Resource
	if path == "" && cmd.Surface == nil {
		return
	}
	// Texel opacity matches the screen backends; the bg fill
	// (if any) is drawn by its own command with its own alpha.
	// The clamp is belt-and-braces for direct feeds: validated
	// commands already arrive in range.
	alphaSet := false
	if cmd.Opacity < 1 {
		ctx.pdf.SetAlpha(float64(f32Clamp(cmd.Opacity, 0, 1)), "Normal")
		alphaSet = true
	}
	if cmd.Surface != nil {
		pdfRenderSurface(ctx, cmd)
	} else if isMemImage(path) {
		pdfRenderMemImage(ctx, cmd)
	} else {
		pdfRenderFileImage(ctx, cmd, path)
	}
	if alphaSet {
		resetAlpha(ctx.pdf)
	}
}

func pdfRenderFileImage(ctx *pdfCtx, cmd RenderCmd, path string) {
	// Separate from pdfRenderImage so the alpha wrapper above
	// stays the single place SetAlpha is paired with its reset.
	info, err := os.Stat(path)
	// Only a regular file within the size cap: a directory, FIFO or
	// device node stats fine and then blocks or errors inside fpdf.
	if err != nil || !info.Mode().IsRegular() ||
		info.Size() > maxPDFImageBytes {
		return
	}
	key, opts := path, fpdf.ImageOptions{ReadDpi: true}
	if cmd.ImageFilter == ImageFilterNearest {
		// On failure the file is embedded as it is (pdfNearestFileImage).
		if nk, ok := pdfNearestFileImage(ctx, cmd, path); ok {
			key, opts = nk, fpdf.ImageOptions{ImageType: "PNG"}
		}
	}
	ctx.pdf.ImageOptions(key, ctx.px(cmd.X), ctx.py(cmd.Y),
		ctx.pw(cmd.W), ctx.ph(cmd.H), false, opts, 0, "")
}

// pdfRenderMemImage embeds a registered in-memory buffer. fpdf reads
// encoded image files, not raw pixels, so the buffer is PNG-encoded
// once and registered under its Resource name — repeat draws of the
// same key reuse the embedded image rather than re-encoding. A nearest
// draw registers the pixel-repeated form under its own key instead
// (print_pdf_nearest.go).
func pdfRenderMemImage(ctx *pdfCtx, cmd RenderCmd) {
	mi, ok := LookupImage(cmd.Resource)
	w, h, pix := mi.W, mi.H, mi.Pix
	if !ok || w <= 0 || h <= 0 || len(pix) == 0 {
		return
	}
	key, k := cmd.Resource, 1
	if cmd.ImageFilter == ImageFilterNearest {
		k = pdfNearestFactor(w, h, ctx.pw(cmd.W), ctx.ph(cmd.H))
		if k > 1 {
			key = pdfNearestKey(cmd.Resource, k)
		}
	}
	if info := ctx.pdf.GetImageInfo(key); info == nil {
		img := &image.NRGBA{
			Pix:    pix,
			Stride: w * 4,
			Rect:   image.Rect(0, 0, w, h),
		}
		if k > 1 {
			img = pdfUpscaleNearest(img, k)
		}
		if !pdfRegisterPNG(ctx.pdf, key, img) {
			return
		}
	}
	opts := fpdf.ImageOptions{ImageType: "PNG"}
	ctx.pdf.ImageOptions(key, ctx.px(cmd.X), ctx.py(cmd.Y),
		ctx.pw(cmd.W), ctx.ph(cmd.H), false, opts, 0, "")
}

func pdfRenderGradient(ctx *pdfCtx, cmd RenderCmd) {
	// fpdf only supports two-color linear gradients;
	// use first and last stop colors as approximation.
	if cmd.Gradient == nil || len(cmd.Gradient.Stops) == 0 {
		return
	}
	stops := cmd.Gradient.Stops
	c1 := stops[0].Color
	c2 := stops[len(stops)-1].Color
	x := ctx.px(cmd.X)
	y := ctx.py(cmd.Y)
	w := ctx.pw(cmd.W)
	h := ctx.ph(cmd.H)
	gx1, gy1, gx2, gy2 := gradientCoords(cmd.Gradient.Direction)
	// Nor per-stop alpha: one alpha for the whole fill, the mean of the
	// ends, so a faded gradient exports faded.
	alpha := uint8((int(c1.A) + int(c2.A)) / 2)
	alphaSet := setAlpha(ctx.pdf, RGBA(c1.R, c1.G, c1.B, alpha))
	ctx.pdf.LinearGradient(x, y, w, h,
		int(c1.R), int(c1.G), int(c1.B),
		int(c2.R), int(c2.G), int(c2.B),
		gx1, gy1, gx2, gy2)
	if alphaSet {
		resetAlpha(ctx.pdf)
	}
}

func pdfRenderGradientBorder(ctx *pdfCtx, cmd RenderCmd) {
	// fpdf has no gradient stroke; use first stop color
	// as a solid border approximation.
	if cmd.Gradient == nil || len(cmd.Gradient.Stops) == 0 {
		return
	}
	c := cmd.Gradient.Stops[0].Color
	ctx.pdf.SetDrawColor(int(c.R), int(c.G), int(c.B))
	alphaSet := setAlpha(ctx.pdf, RGBA(c.R, c.G, c.B, c.A))
	lw := max(cmd.Thickness, 1)
	ctx.pdf.SetLineWidth(ctx.sc(lw))
	if cmd.Radius > 0 {
		pdfRoundedRect(ctx.pdf, ctx.px(cmd.X), ctx.py(cmd.Y),
			ctx.pw(cmd.W), ctx.ph(cmd.H),
			ctx.sc(cmd.Radius), "D")
	} else {
		ctx.pdf.Rect(ctx.px(cmd.X), ctx.py(cmd.Y),
			ctx.pw(cmd.W), ctx.ph(cmd.H), "D")
	}
	if alphaSet {
		resetAlpha(ctx.pdf)
	}
}

func pdfRenderSvg(ctx *pdfCtx, cmd RenderCmd) {
	if len(cmd.Triangles) < 6 {
		return
	}
	// Render SVG triangles as filled polygons.
	// Vertices are in local SVG space; transform with the command's
	// own affine (animateTransform, or a canvas Translate/ScaleBy)
	// first, then the cmd.X/Y offset and cmd.Scale — the same order
	// the GPU and soft backends apply.
	svgScale := cmd.Scale
	if svgScale == 0 {
		svgScale = 1
	}
	for i := 0; i+5 < len(cmd.Triangles); i += 6 {
		x1, y1 := svgCmdVertex(cmd, svgScale,
			cmd.Triangles[i], cmd.Triangles[i+1])
		x2, y2 := svgCmdVertex(cmd, svgScale,
			cmd.Triangles[i+2], cmd.Triangles[i+3])
		x3, y3 := svgCmdVertex(cmd, svgScale,
			cmd.Triangles[i+4], cmd.Triangles[i+5])

		// Use vertex color if available, else cmd color.
		var vc Color
		vi := i / 2 // vertex index
		if vi < len(cmd.VertexColors) {
			vc = cmd.VertexColors[vi]
		} else {
			vc = cmd.Color
		}
		ctx.pdf.SetFillColor(int(vc.R), int(vc.G), int(vc.B))
		ctx.pdf.SetDrawColor(int(vc.R), int(vc.G), int(vc.B))
		ctx.pdf.SetLineWidth(0.1)
		alphaSet := setAlpha(ctx.pdf, vc)

		pts := []fpdf.PointType{
			{X: ctx.px(x1), Y: ctx.py(y1)},
			{X: ctx.px(x2), Y: ctx.py(y2)},
			{X: ctx.px(x3), Y: ctx.py(y3)},
		}
		ctx.pdf.Polygon(pts, "FD")
		if alphaSet {
			resetAlpha(ctx.pdf)
		}
	}
}

func pdfRenderLayout(ctx *pdfCtx, cmd RenderCmd) {
	if cmd.LayoutPtr == nil {
		return
	}
	// RenderLayout/Transformed use TextStylePtr for font family and
	// style. Rich text mixes styles, so each RenderRTF run uses its
	// own (below).
	family := "Helvetica"
	fontStyle := ""
	cmdStyle := cmd.Kind != RenderRTF && cmd.TextStylePtr != nil
	if cmdStyle {
		family = pdfFontName(cmd.TextStylePtr.Family)
		// The layout's items carry the underline, drawn below from its
		// own metrics. fpdf's "U" would draw a second one.
		fontStyle = strings.ReplaceAll(pdfFontStyle(cmd.TextStylePtr), "U", "")
	}
	// A transformed layout turns, skews or moves as one block.
	if cmd.LayoutTransform != nil {
		if !ctx.beginTextTransform(*cmd.LayoutTransform, cmd.X, cmd.Y) {
			return
		}
		defer ctx.pdf.TransformEnd()
	}
	layoutText := cmd.LayoutPtr.Text
	for i := range cmd.LayoutPtr.Items {
		item := &cmd.LayoutPtr.Items[i]
		if item.IsObject {
			continue
		}
		// Text lives in Layout.Text; Item references
		// a substring via StartIndex/Length. Bounds are checked:
		// a corrupt or recycled layout must skip the item, not
		// panic the export.
		if item.StartIndex < 0 || item.Length < 0 ||
			item.StartIndex > len(layoutText) {
			continue
		}
		end := item.StartIndex + item.Length
		if end > len(layoutText) || end < item.StartIndex {
			continue
		}
		text := ctx.tr(stripUnprintable(
			layoutText[item.StartIndex:end]))
		if text == "" {
			continue
		}
		r, g, b := item.Color.R, item.Color.G, item.Color.B
		ctx.pdf.SetTextColor(int(r), int(g), int(b))
		itemAlpha := item.Color.A < 255
		if itemAlpha {
			ctx.pdf.SetAlpha(float64(item.Color.A)/255.0, "Normal")
		}
		// A run carries its own font: a code span in a markdown
		// paragraph is monospace, and drawing it in Helvetica made
		// the width fit below blow narrow tokens up to giant glyphs.
		itemFamily, itemStyle := family, fontStyle
		if !cmdStyle && item.Style.FontName != "" {
			ts := TextStyle{Family: item.Style.FontName,
				Typeface: item.Style.Typeface}
			itemFamily, itemStyle = pdfFontName(ts.Family), pdfFontStyle(&ts)
		}
		// Derive font size from ascent (≈75% of em for
		// standard PDF fonts).
		srcSize := item.Ascent / 0.75
		size := srcSize * float64(ctx.scale) / float64(ptToMM)
		ctx.pdf.SetFont(itemFamily, itemStyle, size)

		// Scale font so PDF text width matches the
		// glyph-computed item width. Built-in PDF
		// fonts have different metrics than the
		// system font used by glyph.
		wantW := float64(item.Width) * float64(ctx.scale)
		pdfW := ctx.pdf.GetStringWidth(text)
		if pdfW > 0 && wantW > 0 {
			size *= wantW / pdfW
			ctx.pdf.SetFont(itemFamily, itemStyle, size)
		}

		ix := ctx.px(cmd.X + float32(item.X))
		iy := ctx.py(cmd.Y + float32(item.Y))
		ctx.pdf.Text(ix, iy, text)

		if item.HasUnderline {
			ctx.pdf.SetDrawColor(int(r), int(g), int(b))
			lw := max(item.UnderlineThickness*float64(ctx.scale), 0.1)
			ctx.pdf.SetLineWidth(lw)
			uy := ctx.py(pdfUnderlineY(cmd.Y, item.Y,
				item.UnderlineOffset, item.UnderlineThickness))
			ctx.pdf.Line(ix, uy,
				ix+ctx.pw(float32(item.Width)), uy)
		}
		if item.HasStrikethrough {
			ctx.pdf.SetDrawColor(int(r), int(g), int(b))
			lw := max(item.StrikethroughThickness*float64(ctx.scale), 0.1)
			ctx.pdf.SetLineWidth(lw)
			sy := ctx.py(pdfStrikethroughY(cmd.Y, item.Y,
				item.StrikethroughOffset, item.StrikethroughThickness))
			ctx.pdf.Line(ix, sy,
				ix+ctx.pw(float32(item.Width)), sy)
		}
		if itemAlpha {
			resetAlpha(ctx.pdf)
		}
	}
}

// pdfUnderlineY returns the layout-space Y center of an underline stroke.
// go-glyph's UnderlineOffset is the distance from the baseline down to the
// bottom edge, so the center sits half a thickness above that.
func pdfUnderlineY(cmdY float32, itemY, offset, thickness float64) float32 {
	return cmdY + float32(itemY+offset-0.5*thickness)
}

// pdfStrikethroughY returns the layout-space Y center of a strikethrough
// stroke. go-glyph's StrikethroughOffset is the distance from the baseline up
// to the top edge plus StrikethroughThickness, so the top edge is at
// itemY - offset + thickness and the stroke center sits half a thickness below
// that.
func pdfStrikethroughY(cmdY float32, itemY, offset, thickness float64) float32 {
	top := itemY - offset + thickness
	return cmdY + float32(top+0.5*thickness)
}

// ptToMM64 returns ptToMM as float64 (used for font baseline).
func ptToMM64() float64 { return float64(ptToMM) }

// setAlpha applies alpha transparency to the PDF state. Returns true
// if state was changed (caller should call resetAlpha). Unset colors
// (Color.IsSet() == false) are treated as fully opaque.
func setAlpha(pdf *fpdf.Fpdf, c Color) bool {
	if c.IsSet() && c.A < 255 {
		pdf.SetAlpha(float64(c.A)/255.0, "Normal")
		return true
	}
	return false
}

// resetAlpha restores full opacity.
func resetAlpha(pdf *fpdf.Fpdf) {
	pdf.SetAlpha(1.0, "Normal")
}

// gradientCoords returns (x1,y1,x2,y2) for fpdf.LinearGradient
// based on gradient direction.
func gradientCoords(dir GradientDirection) (float64, float64, float64, float64) {
	switch dir {
	case GradientToRight:
		return 0, 0, 1, 0
	case GradientToBottom:
		return 0, 0, 0, 1
	case GradientToLeft:
		return 1, 0, 0, 0
	case GradientToTop:
		return 0, 1, 0, 0
	case GradientToBottomRight:
		return 0, 0, 1, 1
	case GradientToBottomLeft:
		return 1, 0, 0, 1
	case GradientToTopRight:
		return 0, 1, 1, 0
	case GradientToTopLeft:
		return 1, 1, 0, 0
	default:
		return 0, 0, 0, 1
	}
}

// renderHeaderFooter draws a header or footer line on the page.
func renderHeaderFooter(pdf *fpdf.Fpdf, tr func(string) string,
	cfg PrintHeaderFooterCfg,
	job PrintJob, pageW float32, m PrintMargins, isHeader bool) {

	fontSize := 8.0 // points
	pdf.SetFont("Helvetica", "", fontSize)
	pdf.SetTextColor(0, 0, 0)

	var yPt float32
	if isHeader {
		yPt = m.Top * 0.5 // center in top margin
	} else {
		_, pageH := PrintPageSize(job.Paper, job.Orientation)
		yPt = pageH - m.Bottom*0.5
	}
	y := float64(yPt * ptToMM)

	leftX := float64(m.Left * ptToMM)
	rightX := float64((pageW - m.Right) * ptToMM)
	centerX := float64(pageW * ptToMM / 2)

	replacer := headerFooterReplacer(job)

	if cfg.Left != "" {
		text := tr(replacer.Replace(cfg.Left))
		pdf.Text(leftX, y, text)
	}
	if cfg.Center != "" {
		text := tr(replacer.Replace(cfg.Center))
		tw := pdf.GetStringWidth(text)
		pdf.Text(centerX-tw/2, y, text)
	}
	if cfg.Right != "" {
		text := tr(replacer.Replace(cfg.Right))
		tw := pdf.GetStringWidth(text)
		pdf.Text(rightX-tw, y, text)
	}
}

// headerFooterReplacer builds a strings.Replacer for print tokens.
func headerFooterReplacer(job PrintJob) *strings.Replacer {
	return strings.NewReplacer(
		"{page}", "1",
		"{pages}", "1",
		"{date}", time.Now().Format("2006-01-02"),
		"{title}", job.Title,
		"{job}", job.JobName,
	)
}
