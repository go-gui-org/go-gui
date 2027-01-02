package gui

// Issue #1784: glyph-laid-out text in the PDF export. The tests read the operators
// back from an uncompressed page, so they check where the ink lands and not only
// that the export runs.

import (
	"bytes"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/go-gui-org/go-glyph"
	"github.com/go-pdf/fpdf"
)

// Scale and margins are deliberately not 1 and 0: a matrix that mixes millimetres
// with points, or y-down with y-up, then lands in the wrong place.
const (
	pdfTestScale = 0.25
	pdfTestOX    = 10.0
	pdfTestOY    = 20.0
)

func pdfTestStream(t *testing.T, draw func(ctx *pdfCtx)) (string, *pdfCtx) {
	t.Helper()
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetCompression(false)
	pdf.AddPage()
	ctx := &pdfCtx{
		pdf:   pdf,
		tr:    pdf.UnicodeTranslatorFromDescriptor(""),
		scale: pdfTestScale,
		ox:    pdfTestOX,
		oy:    pdfTestOY,
	}
	draw(ctx)
	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		t.Fatalf("pdf.Output: %v", err)
	}
	return buf.String(), ctx
}

// pdfTestPhi maps a logical point to PDF native space: points, y up.
func pdfTestPhi(ctx *pdfCtx, x, y float32) (float64, float64) {
	k := ctx.pdf.GetConversionRatio()
	_, pageH := ctx.pdf.GetPageSize()
	return k * ctx.px(x), k * (pageH - ctx.py(y))
}

var (
	pdfTestNum = `(-?[0-9]+(?:\.[0-9]+)?)`
	pdfTestCm  = regexp.MustCompile(strings.Repeat(pdfTestNum+" ", 6) + "cm")
	pdfTestTd  = regexp.MustCompile(pdfTestNum + " " + pdfTestNum + " Td")
	pdfTestLn  = regexp.MustCompile(pdfTestNum + " " + pdfTestNum + " m " +
		pdfTestNum + " " + pdfTestNum + " l S")
)

func pdfTestFloats(t *testing.T, s []string) []float64 {
	t.Helper()
	out := make([]float64, len(s))
	for i, v := range s {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			t.Fatalf("parse %q: %v", v, err)
		}
		out[i] = f
	}
	return out
}

// pdfTestOrigins returns where each text baseline origin lands on the page: the
// Td point, mapped through the cm in force. A stream with no cm maps by identity.
func pdfTestOrigins(t *testing.T, raw string) [][2]float64 {
	t.Helper()
	var out [][2]float64
	m := []float64{1, 0, 0, 1, 0, 0}
	for line := range strings.SplitSeq(raw, "\n") {
		if s := pdfTestCm.FindStringSubmatch(line); s != nil {
			m = pdfTestFloats(t, s[1:])
		}
		if line == "Q" {
			m = []float64{1, 0, 0, 1, 0, 0}
		}
		if s := pdfTestTd.FindStringSubmatch(line); s != nil {
			p := pdfTestFloats(t, s[1:])
			out = append(out, [2]float64{
				m[0]*p[0] + m[2]*p[1] + m[4],
				m[1]*p[0] + m[3]*p[1] + m[5],
			})
		}
	}
	return out
}

func pdfTestNear(t *testing.T, got [2]float64, wx, wy float64) {
	t.Helper()
	// Td is written with two decimals.
	if math.Abs(got[0]-wx) > 0.05 || math.Abs(got[1]-wy) > 0.05 {
		t.Errorf("text origin = (%.3f, %.3f), want (%.3f, %.3f)",
			got[0], got[1], wx, wy)
	}
}

func pdfTestLayout() *glyph.Layout {
	return &glyph.Layout{
		Text: "Text",
		Items: []glyph.Item{{
			Length: 4, X: 30, Y: 20, Width: 40, Ascent: 12,
		}},
	}
}

var pdfTestTransforms = map[string]glyph.AffineTransform{
	"rotate90": {XY: -1, YX: 1, X0: 7, Y0: 11},
	"skew":     {XX: 1, XY: -0.3, YX: 0.1, YY: 1, X0: 5, Y0: -4},
}

func TestPDFLayoutTransformPlacesText(t *testing.T) {
	for name, xf := range pdfTestTransforms {
		t.Run(name, func(t *testing.T) {
			raw, ctx := pdfTestStream(t, func(ctx *pdfCtx) {
				pdfRenderLayout(ctx, RenderCmd{
					Kind: RenderLayoutTransformed, X: 100, Y: 200,
					LayoutPtr: pdfTestLayout(), LayoutTransform: &xf,
				})
			})
			got := pdfTestOrigins(t, raw)
			if len(got) != 1 {
				t.Fatalf("want 1 text, got %d:\n%s", len(got), raw)
			}
			x, y := xf.Apply(30, 20)
			wx, wy := pdfTestPhi(ctx, 100+x, 200+y)
			pdfTestNear(t, got[0], wx, wy)
		})
	}
}

// The chunks of one block share an origin and differ only in translation.
func TestPDFLayoutTransformChunksDoNotOverprint(t *testing.T) {
	raw, ctx := pdfTestStream(t, func(ctx *pdfCtx) {
		for _, dy := range []float32{0, 50} {
			pdfRenderLayout(ctx, RenderCmd{
				Kind: RenderLayoutTransformed, X: 100, Y: 200,
				LayoutPtr:       pdfTestLayout(),
				LayoutTransform: &glyph.AffineTransform{XX: 1, YY: 1, Y0: dy},
			})
		}
	})
	got := pdfTestOrigins(t, raw)
	if len(got) != 2 {
		t.Fatalf("want 2 texts, got %d", len(got))
	}
	for i, dy := range []float32{0, 50} {
		wx, wy := pdfTestPhi(ctx, 130, 220+dy)
		pdfTestNear(t, got[i], wx, wy)
	}
}

func TestPDFCanvasTextTransformPlacesText(t *testing.T) {
	for name, xf := range pdfTestTransforms {
		t.Run(name, func(t *testing.T) {
			raw, ctx := pdfTestStream(t, func(ctx *pdfCtx) {
				pdfRenderText(ctx, RenderCmd{
					Kind: RenderText, X: 100, Y: 200, Text: "Text",
					FontSize: 16, FontAscent: 12, LayoutTransform: &xf,
				})
			})
			got := pdfTestOrigins(t, raw)
			if len(got) != 1 {
				t.Fatalf("want 1 text, got %d:\n%s", len(got), raw)
			}
			// The baseline sits one ascent below the origin, in the
			// command's own frame, so the transform applies to it too.
			x, y := xf.Apply(0, 12)
			wx, wy := pdfTestPhi(ctx, 100+x, 200+y)
			pdfTestNear(t, got[0], wx, wy)
		})
	}
}

// A transform the screen cannot draw draws nothing, and opens no q.
func TestPDFBadTextTransformDrawsNothing(t *testing.T) {
	bad := map[string]glyph.AffineTransform{
		"nan":      {XX: float32(math.NaN()), YY: 1},
		"inf":      {XX: 1, YY: 1, X0: float32(math.Inf(1))},
		"singular": {XX: 1, XY: 1, YX: 1, YY: 1},
	}
	for name, xf := range bad {
		t.Run(name, func(t *testing.T) {
			color := RGBA(0, 0, 0, 128)
			raw, ctx := pdfTestStream(t, func(ctx *pdfCtx) {
				pdfRenderLayout(ctx, RenderCmd{
					Kind: RenderLayoutTransformed, X: 100, Y: 200,
					LayoutPtr: pdfTestLayout(), LayoutTransform: &xf,
				})
				pdfRenderText(ctx, RenderCmd{
					Kind: RenderText, X: 100, Y: 200, Text: "Text",
					FontSize: 16, Color: color, LayoutTransform: &xf,
				})
			})
			if err := ctx.pdf.Error(); err != nil {
				t.Fatal(err)
			}
			if pdfTestTd.MatchString(raw) {
				t.Errorf("text drawn:\n%s", raw)
			}
			if strings.Contains(raw, "\nq\n") || strings.Contains(raw, " gs\n") {
				t.Errorf("state opened:\n%s", raw)
			}
		})
	}
}

func TestPDFUnderlineY(t *testing.T) {
	// Baseline at 20, bottom edge 6 below it, thickness 2: centre at 25.
	if got := pdfUnderlineY(10, 20, 6, 2); got != 35 {
		t.Errorf("pdfUnderlineY = %v, want 35", got)
	}
}

// One underline, drawn as a line whose bottom edge is UnderlineOffset.
func TestPDFLayoutUnderlineDrawnOnce(t *testing.T) {
	layout := pdfTestLayout()
	it := &layout.Items[0]
	it.HasUnderline, it.UnderlineOffset, it.UnderlineThickness = true, 6, 2
	raw, ctx := pdfTestStream(t, func(ctx *pdfCtx) {
		pdfRenderLayout(ctx, RenderCmd{
			Kind: RenderLayout, X: 100, Y: 200, LayoutPtr: layout,
			TextStylePtr: &TextStyle{Underline: true},
		})
	})
	if strings.Contains(raw, "re f") {
		t.Errorf("fpdf drew a second underline:\n%s", raw)
	}
	lines := pdfTestLn.FindAllStringSubmatch(raw, -1)
	if len(lines) != 1 {
		t.Fatalf("want 1 underline, got %d:\n%s", len(lines), raw)
	}
	// Bottom edge at 20+6, thickness 2: the stroke centre is at 25.
	_, wy := pdfTestPhi(ctx, 0, 225)
	if got := pdfTestFloats(t, lines[0][2:3])[0]; math.Abs(got-wy) > 0.05 {
		t.Errorf("underline y = %.3f, want %.3f", got, wy)
	}
}
