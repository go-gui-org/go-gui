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

// Off and on gives back the stated width, not the default one.
func TestBordersOffKeepsStatedWidth(t *testing.T) {
	base := ThemeDark.WithChanges(func(c *ThemeCfg) { c.SizeBorder = 3 })
	off := base.WithBorders(false)
	if off.SizeBorder != 0 || off.inputStyle.SizeBorder != 0 {
		t.Errorf("borders off: theme %v, input %v, want 0", off.SizeBorder, off.inputStyle.SizeBorder)
	}
	for name, th := range map[string]Theme{
		"on again":      off.WithBorders(true),
		"already on":    base.WithBorders(true),
		"padding cycle": base.WithPadding(false).WithPadding(true),
	} {
		if th.SizeBorder != 3 || th.inputStyle.SizeBorder != 3 {
			t.Errorf("%s: theme %v, input %v, want 3", name, th.SizeBorder, th.inputStyle.SizeBorder)
		}
	}
}

// A recolor survives a rebuild, in every built-in theme.
func TestRecolorSurvivesRebuild(t *testing.T) {
	for _, name := range ThemeRegisteredNames() {
		base, _ := ThemeGet(name)
		for what, o := range map[string]ColorOverrides{
			"select": {ColorSelect: RGB(200, 40, 90)},
			"accent": {ColorAccent: RGB(20, 150, 90)},
			"border": {ColorBorder: RGB(10, 90, 10)},
		} {
			recolored := base.WithColors(o)
			rebuilt := recolored.WithBorders(true)
			recolored.id, rebuilt.id = 0, 0
			if !reflect.DeepEqual(recolored, rebuilt) {
				t.Errorf("%s: a rebuild lost part of the %s recolor", name, what)
			}
		}
	}
}

// A lone ColorSelect set through WithChanges carries the focus border
// with it: no built-in theme states a focus border that equals its
// select color.
func TestWithChangesSelectCarriesFocusBorder(t *testing.T) {
	for _, name := range ThemeRegisteredNames() {
		base, _ := ThemeGet(name)
		if got := base.WithChanges(func(c *ThemeCfg) { c.ColorSelect = Red }); got.ColorBorderFocus != Red {
			t.Errorf("%s: focus border = %v, want the new select color", name, got.ColorBorderFocus)
		}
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
