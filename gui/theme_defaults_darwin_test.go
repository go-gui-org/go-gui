//go:build darwin && !ios

package gui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-gui-org/go-glyph"
)

// The default text font on macOS is the system font, SF, as in native apps.
// An empty family resolves to Helvetica in go-glyph, so it must be named.
// Bold must stay in SF too.
func TestDefaultFontIsSystemFont(t *testing.T) {
	if _, err := os.Stat("/System/Library/Fonts/SFNS.ttf"); err != nil {
		t.Skipf("SF not installed: %v", err)
	}
	ctx, err := glyph.NewContext(1)
	if err != nil {
		t.Fatalf("NewContext: %v", err)
	}
	t.Cleanup(ctx.Free)

	for _, tf := range []glyph.Typeface{glyph.TypefaceRegular, glyph.TypefaceBold} {
		style := defaultTextStyle.ToGlyphStyle()
		style.Typeface = tf
		l, err := ctx.LayoutText("Kite", glyph.TextConfig{Style: style})
		if err != nil {
			t.Fatalf("LayoutText: %v", err)
		}
		if len(l.Items) == 0 {
			t.Fatal("no items")
		}
		if got := filepath.Base(l.Items[0].FontPath); got != "SFNS.ttf" {
			t.Errorf("typeface %d: font = %q, want SFNS.ttf", tf, got)
		}
	}
}
