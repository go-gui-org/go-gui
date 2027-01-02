//go:build windows

package hicon

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

// smallIconPNG builds an 16x16 RGBA PNG with an opaque center and a
// fully transparent corner, the shape a real app icon has.
func smallIconPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	for y := range 16 {
		for x := range 16 {
			a := uint8(255)
			if x == 0 && y == 0 {
				a = 0 // fully transparent corner pixel
			}
			img.SetNRGBA(x, y, color.NRGBA{R: 200, G: 100, B: 50, A: a})
		}
	}
	return encodePNG(t, img)
}

func encodePNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png encode: %v", err)
	}
	return buf.Bytes()
}

// TestFromPNG exercises the only path through this package: a valid
// PNG must yield a real HICON (issue #235: a NULL mask made
// CreateIconIndirect fail silently, returning an error here).
func TestFromPNG(t *testing.T) {
	h, err := FromPNG(smallIconPNG(t), 32)
	if err != nil {
		t.Fatalf("FromPNG: %v", err)
	}
	if h == 0 {
		t.Fatal("FromPNG returned a zero HICON")
	}
	Destroy(h)
}

// TestFromPNGOddWidth covers an odd-width icon, which exercises the
// mask stride rounding (1bpp rows are word-aligned).
func TestFromPNGOddWidth(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 17, 5))
	for y := range 5 {
		for x := range 17 {
			img.SetNRGBA(x, y, color.NRGBA{R: 10, G: 20, B: 30, A: 255})
		}
	}
	h, err := FromPNG(encodePNG(t, img), 32)
	if err != nil {
		t.Fatalf("FromPNG: %v", err)
	}
	if h == 0 {
		t.Fatal("FromPNG returned a zero HICON")
	}
	Destroy(h)
}

func TestFromPNGBadData(t *testing.T) {
	if h, err := FromPNG([]byte("not a png"), 32); err == nil {
		Destroy(h)
		t.Fatal("FromPNG accepted garbage bytes")
	}
}

func TestFromPNGTooLarge(t *testing.T) {
	h, err := FromPNG(smallIconPNG(t), 8)
	if err == nil {
		Destroy(h)
		t.Fatal("FromPNG accepted an icon larger than maxDim")
	}
}

func TestFromPNGSizedDownscale(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 128, 128))
	for y := range 128 {
		for x := range 128 {
			a := uint8(255)
			if x < 16 || y < 16 {
				a = 0
			}
			img.SetNRGBA(x, y, color.NRGBA{R: 60, G: 140, B: 70, A: a})
		}
	}
	data := encodePNG(t, img)

	for _, dim := range []int{16, 24, 32, 48} {
		h, err := FromPNGSized(data, 1024, dim, dim)
		if err != nil {
			t.Fatalf("FromPNGSized(%dx%d): %v", dim, dim, err)
		}
		if h == 0 {
			t.Fatalf("FromPNGSized(%dx%d) returned zero HICON", dim, dim)
		}
		Destroy(h)
	}

	if h, err := FromPNGSized(data, 128, 256, 256); err == nil {
		Destroy(h)
		t.Fatal("FromPNGSized accepted target dimensions larger than maxDim")
	}
}

func TestScaleBGRAPremultipliedAverage(t *testing.T) {
	// 2x2 block: two opaque red pixels (BGRA: 0,0,200,255) and two transparent pixels.
	src := []byte{
		0, 0, 200, 255, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 200, 255,
	}
	got := scaleBGRA(src, 2, 2, 1, 1)
	if len(got) != 4 {
		t.Fatalf("len = %d, want 4", len(got))
	}
	if got[0] != 0 || got[1] != 0 || got[2] != 100 || got[3] != 128 {
		t.Fatalf("got BGRA %v, want [0 0 100 128]", got)
	}
}

func TestFromPNGPairAndUpscale(t *testing.T) {
	data := smallIconPNG(t) // 16x16
	big, small, err := FromPNGPair(data, 1024, 48, 48, 16, 16)
	if err != nil {
		t.Fatalf("FromPNGPair upscale: %v", err)
	}
	if big == 0 || small == 0 || big == small {
		t.Fatalf("FromPNGPair returned (%x, %x), want two distinct non-zero handles", big, small)
	}
	Destroy(big)
	Destroy(small)

	// Failure on small target must destroy big and return zeros.
	big, small, err = FromPNGPair(data, 64, 32, 32, 128, 128)
	if err == nil || big != 0 || small != 0 {
		Destroy(big)
		Destroy(small)
		t.Fatalf("FromPNGPair oversized small = (%x, %x, %v), want (0, 0, error)", big, small, err)
	}
}
