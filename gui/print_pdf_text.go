package gui

import (
	"math"
	"strings"
	"unicode"

	"github.com/go-gui-org/go-glyph"
)

// Text rendering for the PDF print backend: run placement, text-on-
// path flattening, and the font-name/style mapping that turns a
// TextStyle into one of fpdf's built-in families.

// beginTextTransform opens a q that draws text through t about the logical
// origin (x, y): a point p lands at origin + t.Apply(p - origin), as on
// screen. The caller ends it with TransformEnd. It returns false, with
// nothing opened, when there is nothing to draw: a value is not finite, or
// t flattens the text to a line.
func (c *pdfCtx) beginTextTransform(t glyph.AffineTransform, x, y float32) bool {
	if !t.IsFinite() || !f32IsFinite(x) || !f32IsFinite(y) {
		return false
	}
	ox, oy := float64(x), float64(y)
	xx, xy := float64(t.XX), float64(t.XY)
	yx, yy := float64(t.YX), float64(t.YY)
	// T(x,y) · t · T(-x,-y)
	m := pdfAffine{
		xx, yx, xy, yy,
		ox + float64(t.X0) - xx*ox - xy*oy,
		oy + float64(t.Y0) - yx*ox - yy*oy,
	}
	if _, ok := m.inverse(); !ok {
		return false
	}
	_, pageH := c.pdf.GetPageSize()
	phi := pdfPhi(c, c.pdf.GetConversionRatio(), pageH)
	phiInv, ok := phi.inverse()
	if !ok {
		return false
	}
	c.pdf.TransformBegin()
	c.pdf.Transform(pdfNativeMatrix(phi, phiInv, m))
	return true
}

func pdfRenderText(ctx *pdfCtx, cmd RenderCmd) {
	text := ctx.tr(stripUnprintable(cmd.Text))
	if text == "" {
		return
	}
	// Affine canvas text. Opened before any other state change, so that the
	// early return leaks none.
	hasXform := cmd.LayoutTransform != nil
	if hasXform && !ctx.beginTextTransform(*cmd.LayoutTransform, cmd.X, cmd.Y) {
		return
	}
	tc := cmd.Color
	// Gradient text: use first stop color as fallback
	// (true gradient fill not supported in built-in PDF
	// fonts).
	if cmd.TextGradient != nil &&
		len(cmd.TextGradient.Stops) > 0 {
		gc := cmd.TextGradient.Stops[0].Color
		tc = RGBA(gc.R, gc.G, gc.B, gc.A)
	}
	r, g, b := tc.R, tc.G, tc.B
	ctx.pdf.SetTextColor(int(r), int(g), int(b))
	alphaSet := setAlpha(ctx.pdf, tc)
	family := pdfFontName(cmd.FontName)
	style := pdfFontStyle(cmd.TextStylePtr)
	size := ctx.sc(cmd.FontSize) / float64(ptToMM)
	ctx.pdf.SetFont(family, style, size)

	// Scale font so PDF text width matches source.
	// Built-in PDF fonts have different metrics than
	// the system font used by glyph.
	if cmd.TextWidth > 0 && !strings.Contains(text, "\n") {
		wantW := float64(cmd.TextWidth) * float64(ctx.scale)
		pdfW := ctx.pdf.GetStringWidth(text)
		if pdfW > 0 && wantW > 0 {
			size *= wantW / pdfW
			ctx.pdf.SetFont(family, style, size)
		}
	}

	// Y is top of text box; fpdf expects baseline.
	// Use actual font ascent when available; fall back
	// to 75% of em for SVG text and other paths that
	// don't populate FontAscent.
	fa := cmd.FontAscent
	if fa == 0 {
		fa = cmd.FontSize * 0.75
	}
	ascent := ctx.sc(fa)
	lineH := size * ptToMM64() * 1.2
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		ctx.pdf.Text(ctx.px(cmd.X),
			ctx.py(cmd.Y)+ascent+float64(i)*lineH, line)
	}

	// Strikethrough — fpdf has no built-in support.
	if cmd.TextStylePtr != nil && cmd.TextStylePtr.Strikethrough {
		ctx.pdf.SetDrawColor(int(r), int(g), int(b))
		lw := max(float64(ctx.scale)*0.5, 0.1)
		ctx.pdf.SetLineWidth(lw)
		for i, line := range lines {
			lineW := ctx.pdf.GetStringWidth(line)
			sy := ctx.py(cmd.Y) + ascent*0.65 + float64(i)*lineH
			ctx.pdf.Line(ctx.px(cmd.X), sy, ctx.px(cmd.X)+lineW, sy)
		}
	}
	if hasXform {
		ctx.pdf.TransformEnd()
	}
	if alphaSet {
		resetAlpha(ctx.pdf)
	}
}

func pdfRenderTextPath(ctx *pdfCtx, cmd RenderCmd) {
	tp := cmd.textPath
	if tp == nil || cmd.TextStylePtr == nil || cmd.Text == "" {
		return
	}
	text := ctx.tr(stripUnprintable(cmd.Text))
	if text == "" {
		return
	}
	ts := cmd.TextStylePtr
	r, g, b := ts.Color.R, ts.Color.G, ts.Color.B
	ctx.pdf.SetTextColor(int(r), int(g), int(b))
	alphaSet := setAlpha(ctx.pdf, ts.Color)
	family := pdfFontName(ts.Family)
	style := pdfFontStyle(ts)
	size := ctx.sc(ts.Size) / float64(ptToMM)
	ctx.pdf.SetFont(family, style, size)

	// Measure per-character advances with fpdf.
	runes := []rune(text)
	advances := make([]float64, len(runes))
	var totalAdv float64
	for i, ch := range runes {
		advances[i] = ctx.pdf.GetStringWidth(string(ch))
		totalAdv += advances[i]
	}

	// Apply text-anchor offset.
	offset := ctx.sc(tp.Offset)
	switch tp.Anchor {
	case SvgTextAnchorMiddle:
		offset -= totalAdv / 2
	case SvgTextAnchorEnd:
		offset -= totalAdv
	}

	// Method=stretch: scale advances to fill path.
	advScale := 1.0
	if tp.method == svgTextPathMethodStretch && totalAdv > 0 {
		remaining := ctx.sc(tp.totalLen) - offset
		if remaining > 0 {
			advScale = remaining / totalAdv
		}
	}

	// Place each character along the path.
	cumAdv := 0.0
	for i, ch := range runes {
		adv := advances[i] * advScale
		centerDist := float32((offset + cumAdv + adv/2) / float64(ctx.scale))
		pathX, pathY, angle := samplePathAt(
			tp.Polyline, tp.Table, centerDist)
		halfAdv := float32(adv / 2 / float64(ctx.scale))
		cosA := float32(math.Cos(float64(angle)))
		sinA := float32(math.Sin(float64(angle)))
		gx := pathX + cmd.X - halfAdv*cosA
		gy := pathY + cmd.Y - halfAdv*sinA

		angleDeg := float64(angle) * 180 / math.Pi
		mx := ctx.px(gx)
		my := ctx.py(gy)
		ctx.pdf.TransformBegin()
		ctx.pdf.TransformRotate(-angleDeg, mx, my)
		ctx.pdf.Text(mx, my, string(ch))
		ctx.pdf.TransformEnd()
		cumAdv += adv
	}
	if alphaSet {
		resetAlpha(ctx.pdf)
	}
}

// pdfFontStyle returns an fpdf style string ("B", "I", "BI", "U",
// etc.) derived from a TextStyle. Returns "" when ts is nil.
func pdfFontStyle(ts *TextStyle) string {
	if ts == nil {
		return ""
	}
	// The built-in PDF fonts have no semibold, so it prints as bold.
	bold := ts.Typeface == glyph.TypefaceBold ||
		ts.Typeface == glyph.TypefaceBoldItalic ||
		ts.Typeface == glyph.TypefaceSemibold ||
		ts.Typeface == glyph.TypefaceSemiboldItalic
	italic := isItalicFace(ts.Typeface)

	// SVG text encodes weight/style in the Pango font name
	// (e.g. "Sans Bold") rather than in Typeface.
	if !bold || !italic {
		lower := strings.ToLower(ts.Family)
		if !bold && strings.Contains(lower, "bold") {
			bold = true
		}
		if !bold && pdfHeavyWeight(lower) {
			bold = true
		}
		if !italic && (strings.Contains(lower, "italic") ||
			strings.Contains(lower, "oblique")) {
			italic = true
		}
	}

	var s string
	if bold {
		s += "B"
	}
	if italic {
		s += "I"
	}
	if ts.Underline {
		s += "U"
	}
	return s
}

// pdfStyleWords are the Pango style keywords glyph strips from the end of
// a font name (go-glyph fontname.go, fontStyleWords).
var pdfStyleWords = map[string]bool{
	"bold": true, "italic": true, "oblique": true,
	"light": true, "medium": true, "semibold": true,
	"heavy": true, "ultrabold": true, "ultralight": true,
	"condensed": true, "expanded": true, "regular": true,
}

// pdfHeavyWeight reports whether a lower-case font name carries Pango's
// "Heavy" weight among its trailing style keywords ("Inter Heavy
// Condensed"), read as glyph reads them: never the name's only word. The
// built-in PDF fonts have only regular and bold, so bold is the closest.
// A family that merely ends in "Black" is left regular: "Arial Black" is
// a heavy face but "Pitch Black" is not, glyph treats neither word as a
// weight, and only the font's own weight data could tell them apart.
func pdfHeavyWeight(lower string) bool {
	words := strings.FieldsFunc(lower, func(r rune) bool {
		return !unicode.IsLetter(r)
	})
	for end := len(words); end > 1 && pdfStyleWords[words[end-1]]; end-- {
		if words[end-1] == "heavy" {
			return true
		}
	}
	return false
}

// pdfFontName maps a gui font family name to a built-in PDF font.
func pdfFontName(name string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.Contains(lower, "mono"),
		strings.Contains(lower, "courier"),
		strings.Contains(lower, "consol"),
		// The macOS monospace families: Menlo is the default
		// MonoFontFamily there (theme_defaults_darwin.go).
		strings.Contains(lower, "menlo"),
		strings.Contains(lower, "monaco"):
		return "Courier"
	case strings.Contains(lower, "serif") &&
		!strings.Contains(lower, "sans"):
		return "Times"
	case strings.Contains(lower, "georgia"),
		strings.Contains(lower, "times"),
		strings.Contains(lower, "palatino"),
		strings.Contains(lower, "garamond"):
		return "Times"
	default:
		return "Helvetica"
	}
}

// stripUnprintable removes Private Use Area and other non-printable
// runes that built-in PDF fonts cannot render.
func stripUnprintable(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.In(r, unicode.Co) { // Co = Private Use
			return -1
		}
		return r
	}, s)
}
