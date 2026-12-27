package gui

import (
	"runtime"
	"testing"
	"weak"

	"github.com/go-gui-org/go-glyph"
)

// TestWithChangesCopiesAssignedPointers checks that a theme keeps copies
// of the objects an app assigns: a later write to them reaches no theme.
func TestWithChangesCopiesAssignedPointers(t *testing.T) {
	shadow := &BoxShadow{BlurRadius: 5}
	ring := &BoxShadow{Spread: 2}
	transform := &glyph.AffineTransform{XX: 1, YY: 1}
	gradient := &glyph.GradientConfig{Stops: []glyph.GradientStop{{Position: 0}}}
	features := &glyph.FontFeatures{OpenTypeFeatures: []glyph.FontFeature{{Tag: "liga"}}}
	got := ThemeDark.WithChanges(func(c *ThemeCfg) {
		c.ShadowPopover, c.ShadowDialog, c.FocusRing = shadow, shadow, ring
		c.TextStyleDef.AffineTransform = transform
		c.TextStyleDef.Gradient = gradient
		c.TextStyleDef.Features = features
	})

	shadow.BlurRadius, ring.Spread, transform.XX = 99, 99, 99
	gradient.Stops[0].Position = 99
	features.OpenTypeFeatures[0].Value = 99

	for name, ts := range map[string]TextStyle{
		"settings": got.Cfg.TextStyleDef, "theme": got.TextStyleDef, "role": got.TextStyleBody,
	} {
		if ts.AffineTransform.XX != 1 || ts.Gradient.Stops[0].Position != 0 ||
			ts.Features.OpenTypeFeatures[0].Value != 0 {
			t.Errorf("%s: a write to the app's object changed the text style", name)
		}
	}
	if got.Cfg.ShadowPopover.BlurRadius != 5 || got.dialogStyle.Shadow.BlurRadius != 5 ||
		got.focusRing.Spread != 2 {
		t.Error("a write to the app's shadow changed the theme")
	}
}

// TestReplacedThemeIsFreed checks that nothing holds on to a theme that
// is no longer used, neither the themes derived from it nor the window.
func TestReplacedThemeIsFreed(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{Content: []View{
			Button(ButtonCfg{ID: "b", Label: "b"}),
			Input(InputCfg{ID: "i"}),
			Select(SelectCfg{ID: "s", Items: []string{"a"}}),
		}})
	})
	const n = 20
	var themes [n]weak.Pointer[Theme]
	var shadows [n]weak.Pointer[BoxShadow]
	th := ThemeDark
	for i := range n {
		old := new(Theme)
		*old = th.WithChanges(func(c *ThemeCfg) { c.Radius = float32(i) })
		themes[i], shadows[i] = weak.Make(old), weak.Make(old.Cfg.ShadowPopover)
		w.SetTheme(*old)
		w.TestRender(nil)
		th = *old
	}
	runtime.GC()
	runtime.GC()
	// The last theme is still the current one.
	for i := range n - 1 {
		if themes[i].Value() != nil || shadows[i].Value() != nil {
			t.Errorf("theme %d is still in memory: theme %v, shadow %v",
				i, themes[i].Value() != nil, shadows[i].Value() != nil)
		}
	}
	runtime.KeepAlive(w)
	runtime.KeepAlive(&th)
}
