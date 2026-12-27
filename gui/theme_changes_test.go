package gui

import (
	"reflect"
	"sync"
	"testing"

	"github.com/go-gui-org/go-glyph"
)

// WithChanges builds one new theme from a private copy: the source
// theme, its settings and what they point at stay as they are.
func TestWithChangesLeavesSourceAlone(t *testing.T) {
	src := ThemeMaker(func() ThemeCfg {
		cfg := themeDarkCfg
		cfg.TextStyleDef.AffineTransform = &glyph.AffineTransform{XX: 1, YY: 1}
		cfg.TextStyleDef.Gradient = &glyph.GradientConfig{Stops: make([]glyph.GradientStop, 2)}
		cfg.TextStyleDef.Features = &glyph.FontFeatures{
			OpenTypeFeatures: make([]glyph.FontFeature, 1), VariationAxes: make([]glyph.FontAxis, 1)}
		return cfg
	}())
	blur := src.Cfg.ShadowDialog.BlurRadius

	got := src.WithChanges(func(c *ThemeCfg) {
		c.SizeBorder = 3
		c.ColorSelect = Red
		c.Button.Radius = RadiusPx(2)
		c.ShadowDialog.BlurRadius = blur + 5
		c.ShadowPopover.BlurRadius = 77
		c.TextStyleDef.AffineTransform.XX = 9
		c.TextStyleDef.Gradient.Stops[0].Position = 9
		c.TextStyleDef.Features.OpenTypeFeatures[0].Value = 9
		c.TextStyleDef.Features.VariationAxes[0].Value = 9
	})

	if got.SizeBorder != 3 || got.ColorSelect != Red || got.buttonStyle.Radius != 2 ||
		got.dialogStyle.Shadow.BlurRadius != blur+5 {
		t.Errorf("changes missing: border %v, select %v, radius %v, blur %v", got.SizeBorder,
			got.ColorSelect, got.buttonStyle.Radius, got.dialogStyle.Shadow.BlurRadius)
	}
	if got.id == src.id {
		t.Error("changed theme reuses the id of its source")
	}
	ts := src.Cfg.TextStyleDef
	if src.SizeBorder != sizeBorderDef || src.buttonStyle.Radius == 2 ||
		src.dialogStyle.Shadow.BlurRadius != blur || src.menubarStyle.Shadow.BlurRadius == 77 ||
		ts.AffineTransform.XX != 1 || ts.Gradient.Stops[0].Position != 0 ||
		ts.Features.OpenTypeFeatures[0].Value != 0 || ts.Features.VariationAxes[0].Value != 0 {
		t.Error("WithChanges wrote through to its source theme")
	}
}

// Goroutines may derive themes from one source at the same time. The
// race detector is the check.
func TestWithChangesConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			for range 5 {
				got := ThemeDark.WithChanges(func(c *ThemeCfg) {
					c.SizeBorder = float32(i)
					c.ShadowDialog.BlurRadius = float32(i)
					c.FocusRing.Spread = float32(i)
				})
				if got.SizeBorder != float32(i) || got.dialogStyle.Shadow.BlurRadius != float32(i) {
					t.Errorf("goroutine %d got border %v", i, got.SizeBorder)
				}
			}
		})
	}
	wg.Wait()
}

// Two calls give the same theme as one call with both changes, for
// every built-in theme: a later change loses nothing of an earlier one.
func TestWithChangesInStepsEqualsAtOnce(t *testing.T) {
	first := func(c *ThemeCfg) {
		c.ColorAccent, c.ColorBorder = RGB(200, 40, 90), RGB(10, 90, 10)
		c.Button = WidgetShape{Padding: PadAll(9), SizeBorder: BorderPx(4), Radius: RadiusLarge}
		c.Menu = MenuShape{Padding: PadAll(7), SpacingItems: SpacingSmall}
	}
	next := func(c *ThemeCfg) {
		c.SizeBorder, c.Padding, c.TextStyleDef.Size = 0, PaddingNone, 18
		c.Input.SizeBorder = BorderPx(2)
	}
	for _, name := range ThemeRegisteredNames() {
		base, _ := ThemeGet(name)
		steps := base.WithChanges(first).WithChanges(next)
		once := base.WithChanges(func(c *ThemeCfg) { first(c); next(c) })
		steps.id, once.id = 0, 0
		if !reflect.DeepEqual(steps, once) {
			t.Errorf("%s: two steps differ from one", name)
		}
	}
}

// Setting everything back gives back the theme it came from: no old
// value stays behind in a style (issues #1507, #1703).
func TestWithChangesSetBack(t *testing.T) {
	shape := WidgetShape{Padding: PadAll(23), SizeBorder: BorderPx(12), Radius: RadiusPx(17)}
	base := ThemeDark
	got := base.WithChanges(func(c *ThemeCfg) {
		c.SizeBorder, c.Padding = 0, PaddingNone
		c.Button, c.Input, c.Select, c.Dialog, c.Container = shape, shape, shape, shape, shape
		c.Menu = MenuShape{Padding: PadAll(24), RadiusMenuItem: RadiusPx(18), SpacingItems: SpacingPx(19)}
	}).WithChanges(func(c *ThemeCfg) {
		c.SizeBorder, c.Padding = base.Cfg.SizeBorder, base.Cfg.Padding
		c.Button, c.Input, c.Select, c.Dialog, c.Container = WidgetShape{}, WidgetShape{}, WidgetShape{}, WidgetShape{}, WidgetShape{}
		c.Menu = MenuShape{}
	})
	got.id = base.id
	if !reflect.DeepEqual(got, base) {
		t.Error("theme differs from its source after setting everything back")
	}
}

// ColorAccent recolors every built-in theme the same way, and
// ColorSelect moves only what derives from the selection.
func TestAccentMovesDerivedColors(t *testing.T) {
	for _, name := range ThemeRegisteredNames() {
		base, _ := ThemeGet(name)
		got := base.WithChanges(func(c *ThemeCfg) { c.ColorAccent = Red })
		if got.ColorAccent != Red || got.ColorSelect != Red || got.ColorBorderFocus != Red ||
			got.buttonStylePrimary.Colors.Base != Red || got.ColorAccentHover != accentShift(Red, oklchRampDelta) {
			t.Errorf("%s: accent %v, select %v, focus border %v, hover %v", name,
				got.ColorAccent, got.ColorSelect, got.ColorBorderFocus, got.ColorAccentHover)
		}
		sel := base.WithChanges(func(c *ThemeCfg) { c.ColorSelect = Red })
		if sel.ColorSelect != Red || sel.ColorBorderFocus != Red || sel.ColorAccent != base.ColorAccent {
			t.Errorf("%s: select %v, focus border %v, accent %v", name,
				sel.ColorSelect, sel.ColorBorderFocus, sel.ColorAccent)
		}
	}
}

// The body size scales all text of every built-in theme, down to the
// legibility floor.
func TestTextSizeScalesLadder(t *testing.T) {
	ladder := func(t *Theme) [6]float32 {
		return [6]float32{t.SizeTextTiny, t.SizeTextXSmall, t.SizeTextSmall,
			t.SizeTextMedium, t.SizeTextLarge, t.SizeTextXLarge}
	}
	for _, name := range ThemeRegisteredNames() {
		base, _ := ThemeGet(name)
		got := base.WithChanges(func(c *ThemeCfg) { c.TextStyleDef.Size += 2 })
		want := ladder(&base)
		for i := range want {
			want[i] += 2
		}
		if ladder(&got) != want || got.TextStyleDisplay.Size != base.TextStyleDisplay.Size+2 {
			t.Errorf("%s: ladder = %v, want %v", name, ladder(&got), want)
		}
	}
	small := ThemeDark.WithChanges(func(c *ThemeCfg) { c.TextStyleDef.Size = 7 })
	if want := [6]float32{6, 6, 6, 7, 10, 15}; ladder(&small) != want {
		t.Errorf("small ladder = %v, want %v", ladder(&small), want)
	}
}

func TestWithChangesKeepsExtensions(t *testing.T) {
	type ext struct{ n int }
	got, ok := Ext[ext](WithExt(ThemeDark, ext{4}).WithChanges(func(c *ThemeCfg) { c.SizeBorder = 2 }))
	if !ok || got.n != 4 {
		t.Errorf("extension = %+v, %v, want kept", got, ok)
	}
}

func BenchmarkWithChanges(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		_ = ThemeDark.WithChanges(func(c *ThemeCfg) {
			c.SizeBorder = 3
			c.ColorSelect = Blue
			c.Button.Radius = RadiusPx(2)
		})
	}
}
