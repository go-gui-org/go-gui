package gui

import "testing"

func TestSkeletonDefaultLayout(t *testing.T) {
	v := Skeleton(SkeletonCfg{ID: "s1"})
	layout := generateViewLayout(v, &Window{})
	if layout.Shape.Axis != axisLeftToRight {
		t.Error("default should be horizontal (row)")
	}
}

func TestSkeletonCircleVariant(t *testing.T) {
	v := Skeleton(SkeletonCfg{
		ID:      "s2",
		Variant: SkeletonCircle,
	})
	layout := generateViewLayout(v, &Window{})
	if layout.Shape.shapeType != shapeCircle {
		t.Errorf("shapeType = %d, want shapeCircle (%d)",
			layout.Shape.shapeType, shapeCircle)
	}
}

func TestSkeletonA11YRole(t *testing.T) {
	v := Skeleton(SkeletonCfg{ID: "s3"})
	layout := generateViewLayout(v, &Window{})
	if layout.Shape.A11YRole != AccessRoleProgressBar {
		t.Errorf("role = %d, want ProgressBar",
			layout.Shape.A11YRole)
	}
}

func TestSkeletonA11YState(t *testing.T) {
	v := Skeleton(SkeletonCfg{ID: "s4"})
	layout := generateViewLayout(v, &Window{})
	want := AccessStateBusy | AccessStateLive
	if layout.Shape.A11YState != want {
		t.Errorf("state = %d, want %d",
			layout.Shape.A11YState, want)
	}
}

func TestSkeletonA11YLabel(t *testing.T) {
	v := Skeleton(SkeletonCfg{
		ID:      "s5",
		A11YCfg: A11YCfg{A11YLabel: "avatar"},
	})
	layout := generateViewLayout(v, &Window{})
	if layout.Shape.a11Y == nil {
		t.Fatal("a11y nil")
	}
	if layout.Shape.a11Y.Label != "avatar" {
		t.Errorf("label = %q, want %q",
			layout.Shape.a11Y.Label, "avatar")
	}
}

func TestSkeletonA11YLabelDefault(t *testing.T) {
	v := Skeleton(SkeletonCfg{ID: "s6"})
	layout := generateViewLayout(v, &Window{})
	if layout.Shape.a11Y == nil {
		t.Fatal("a11y nil")
	}
	if layout.Shape.a11Y.Label != "Loading..." {
		t.Errorf("label = %q, want %q",
			layout.Shape.a11Y.Label, "Loading...")
	}
}

func TestSkeletonThemeColor(t *testing.T) {
	v := Skeleton(SkeletonCfg{ID: "s7"})
	layout := generateViewLayout(v, &Window{})
	want := guiTheme.skeletonStyle.Colors.Base
	if layout.Shape.Color != want {
		t.Errorf("color = %v, want %v",
			layout.Shape.Color, want)
	}
}

func TestSkeletonCustomColor(t *testing.T) {
	c := RGBA(200, 50, 50, 255)
	v := Skeleton(SkeletonCfg{ID: "s8", Color: c})
	layout := generateViewLayout(v, &Window{})
	if layout.Shape.Color != c {
		t.Errorf("color = %v, want %v",
			layout.Shape.Color, c)
	}
}

func TestSkeletonRadiusZeroOverride(t *testing.T) {
	v := Skeleton(SkeletonCfg{
		ID:     "s9",
		Radius: NoRadius,
	})
	layout := generateViewLayout(v, &Window{})
	if layout.Shape.Radius != 0 {
		t.Errorf("radius = %f, want 0", layout.Shape.Radius)
	}
}

func TestSkeletonSizeBorderNone(t *testing.T) {
	v := Skeleton(SkeletonCfg{ID: "s10"})
	layout := generateViewLayout(v, &Window{})
	if layout.Shape.SizeBorder != 0 {
		t.Errorf("SizeBorder = %f, want 0",
			layout.Shape.SizeBorder)
	}
}

func TestSkeletonInvisible(t *testing.T) {
	v := Skeleton(SkeletonCfg{
		ID:        "s11",
		Invisible: true,
	})
	layout := generateViewLayout(v, &Window{})
	// Invisible containers return a disabled, zero-size view.
	if !layout.Shape.Disabled {
		t.Error("invisible skeleton should be disabled")
	}
}

func TestSkeletonDisabled(t *testing.T) {
	v := Skeleton(SkeletonCfg{
		ID:       "s12",
		Disabled: true,
	})
	layout := generateViewLayout(v, &Window{})
	if !layout.Shape.Disabled {
		t.Error("Disabled not propagated")
	}
}

func TestSkeletonAnimationIsViewBound(t *testing.T) {
	v := Skeleton(SkeletonCfg{ID: "sk1"})
	w := &Window{}
	layout := generateViewLayout(v, w)
	if layout.Shape.events == nil || layout.Shape.events.AmendLayout == nil {
		t.Fatal("AmendLayout not set")
	}
	layout.Shape.events.AmendLayout(EventCtx{&layout, nil, w})
	if w.animViewBound == nil {
		t.Fatal("animViewBound nil after skeleton AmendLayout — animation not view-bound")
	}
	if _, ok := w.animViewBound["skeleton:sk1"]; !ok {
		t.Error("skeleton animation not registered as view-bound")
	}
}

func TestSkeletonHighlightVisibleOnLightTheme(t *testing.T) {
	base := ThemeLight.skeletonStyle.Colors.Base
	hl := ThemeLight.skeletonStyle.ColorHighlight
	if base == hl {
		t.Fatalf("light highlight = base %v: shimmer band "+
			"renders identical, animation invisible", base)
	}
	if hl.R >= base.R || hl.G >= base.G || hl.B >= base.B {
		t.Errorf("light highlight %v not darker than base %v: "+
			"lighten clamps on a white fill", hl, base)
	}
	if hl.A != base.A {
		t.Errorf("highlight alpha = %d, want %d (base)",
			hl.A, base.A)
	}
}

func TestSkeletonHighlightLighterOnDarkTheme(t *testing.T) {
	base := ThemeDark.skeletonStyle.Colors.Base
	hl := ThemeDark.skeletonStyle.ColorHighlight
	if base == hl {
		t.Fatalf("dark highlight = base %v", base)
	}
	if hl.R <= base.R || hl.G <= base.G || hl.B <= base.B {
		t.Errorf("dark highlight %v not lighter than base %v",
			hl, base)
	}
}

func TestSkeletonHighlightRecolorTracksPolarity(t *testing.T) {
	light := ThemeDark.WithChanges(func(c *ThemeCfg) { c.ColorInterior = RGB(255, 255, 255) })
	lb := light.skeletonStyle.Colors.Base
	lh := light.skeletonStyle.ColorHighlight
	if lb == lh {
		t.Fatalf("recolored-to-white highlight = base %v", lb)
	}
	if lh.R >= lb.R || lh.G >= lb.G || lh.B >= lb.B {
		t.Errorf("recolored-to-white highlight %v not darker "+
			"than base %v", lh, lb)
	}
}

func TestSkeletonAmendLayoutSetsGradient(t *testing.T) {
	v := Skeleton(SkeletonCfg{ID: "s13"})
	w := &Window{}
	layout := generateViewLayout(v, w)
	if layout.Shape.events == nil ||
		layout.Shape.events.AmendLayout == nil {
		t.Fatal("AmendLayout not set")
	}
	layout.Shape.events.AmendLayout(EventCtx{&layout, nil, w})
	if layout.Shape.fx == nil {
		t.Fatal("fx nil after AmendLayout")
	}
	if layout.Shape.fx.Gradient == nil {
		t.Fatal("Gradient nil after AmendLayout")
	}
	if len(layout.Shape.fx.Gradient.Stops) != 5 {
		t.Errorf("gradient stops = %d, want 5",
			len(layout.Shape.fx.Gradient.Stops))
	}
	if layout.Shape.fx.Gradient.Direction != GradientToRight {
		t.Error("gradient direction should be ToRight")
	}
}
