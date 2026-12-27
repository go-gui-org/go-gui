package gui

import (
	"testing"

	"github.com/go-gui-org/go-glyph"
)

func TestThemeMaker(t *testing.T) {
	t.Parallel()
	cfg := ThemeCfg{
		Name:             "test",
		ColorBackground:  RGB(48, 48, 48),
		ColorPanel:       RGB(64, 64, 64),
		ColorInterior:    RGB(74, 74, 74),
		ColorHover:       RGB(84, 84, 84),
		ColorFocus:       RGB(94, 94, 94),
		ColorActive:      RGB(104, 104, 104),
		ColorBorder:      RGB(100, 100, 100),
		ColorSelect:      RGB(65, 105, 225),
		TextStyleDef:     TextStyle{Color: RGB(225, 225, 225), Size: 16},
		PaddingSmall:     PaddingSmall,
		PaddingMedium:    PaddingMedium,
		PaddingLarge:     PaddingLarge,
		Padding:          PaddingMedium,
		Radius:           radiusMedium,
		RadiusSmall:      radiusSmall,
		RadiusMedium:     radiusMedium,
		RadiusLarge:      radiusLarge,
		SpacingTight:     gapTight,
		SpacingSmall:     gapSmall,
		SpacingMedium:    gapMedium,
		SpacingLarge:     gapLarge,
		SizeTextTiny:     sizeTextTiny,
		SizeTextXSmall:   sizeTextXSmall,
		SizeTextSmall:    sizeTextSmall,
		SizeTextMedium:   sizeTextMedium,
		SizeTextLarge:    sizeTextLarge,
		SizeTextXLarge:   sizeTextXLarge,
		SizeScrollbar:    7,
		SizeScrollbarMin: 20,
		SizeRadio:        15,
		SizeSwitchWidth:  34,
		SizeSwitchHeight: 20,
		ScrollMultiplier: 20,
		ScrollDeltaLine:  1,
		ScrollDeltaPage:  10,
	}
	theme := ThemeMaker(cfg)
	if theme.Name != "test" {
		t.Errorf("name = %q", theme.Name)
	}
	if theme.buttonStyle.Colors.Base != cfg.ColorInterior {
		t.Error("button color mismatch")
	}
	if theme.TextStyleDisplay.Size != sizeTextXLarge {
		t.Errorf("Display.Size = %f", theme.TextStyleDisplay.Size)
	}
}

// The tight tier must actually drive the composite-control gaps it was
// invented for (issue #344, audit §4): the tab header, submenu items and
// calendar cells fold their old private 2/1/2 into cfg.SpacingTight, and
// the toast stack folds its 8 into cfg.SpacingMedium. A future edit that
// hardcodes one of those values would silently regress the ladder, so
// pin the mapping.
func TestThemeMakerSpacingTierWiring(t *testing.T) {
	cfg := ThemeCfg{
		SpacingTight:  4,
		SpacingMedium: 20,
	}
	theme := ThemeMaker(cfg)

	if theme.SpacingTight != cfg.SpacingTight {
		t.Errorf("Theme.SpacingTight = %v, want %v", theme.SpacingTight, cfg.SpacingTight)
	}
	if theme.tabControlStyle.spacingHeader != cfg.SpacingTight {
		t.Errorf("tab spacingHeader = %v, want %v", theme.tabControlStyle.spacingHeader, cfg.SpacingTight)
	}
	if theme.menubarStyle.spacingSubmenu != cfg.SpacingTight {
		t.Errorf("submenu spacing = %v, want %v", theme.menubarStyle.spacingSubmenu, cfg.SpacingTight)
	}
	if theme.datePickerStyle.cellSpacing != cfg.SpacingTight {
		t.Errorf("calendar cellSpacing = %v, want %v", theme.datePickerStyle.cellSpacing, cfg.SpacingTight)
	}
	if theme.toastStyle.Spacing != cfg.SpacingMedium {
		t.Errorf("toast Spacing = %v, want %v", theme.toastStyle.Spacing, cfg.SpacingMedium)
	}
}

func TestSetTheme(t *testing.T) {
	saved := guiTheme
	t.Cleanup(func() { SetTheme(saved) })

	theme := Theme{
		buttonStyle: buttonStyle{Colors: ColorSet{Base: Red}},
		treeStyle:   treeStyle{Colors: ColorSet{Hover: Blue}},
	}
	SetTheme(theme)
	if defaultButtonStyle.Colors.Base != Red {
		t.Error("SetTheme should update DefaultButtonStyle")
	}
	if defaultTreeStyle.Colors.Hover != Blue {
		t.Error("SetTheme should update DefaultTreeStyle")
	}
}

func TestThemeMakerBadgeStyle(t *testing.T) {
	t.Parallel()
	cfg := baseDarkCfg()
	theme := ThemeMaker(cfg)
	// baseDarkCfg states no ColorSelect; it resolves to the accent,
	// and the accent-role slots follow the resolved value.
	if theme.badgeStyle.colorInfo != theme.ColorSelect {
		t.Error("badge info color should match the resolved select")
	}
	if theme.badgeStyle.dotSize != 8 {
		t.Errorf("dot size = %f, want 8", theme.badgeStyle.dotSize)
	}
}

func TestThemeMakerProgressBarStyle(t *testing.T) {
	t.Parallel()
	cfg := baseDarkCfg()
	theme := ThemeMaker(cfg)
	if theme.progressBarStyle.Size != cfg.SizeProgressBar {
		t.Errorf("size = %f, want %f",
			theme.progressBarStyle.Size, cfg.SizeProgressBar)
	}
	if theme.progressBarStyle.colorBar != theme.ColorSelect {
		t.Error("bar color should match the resolved select")
	}
}

func TestRecolorBadge(t *testing.T) {
	t.Parallel()
	theme := ThemeMaker(baseDarkCfg())
	sel := RGB(100, 200, 50)
	updated := theme.WithChanges(func(c *ThemeCfg) { c.ColorSelect = sel })
	if updated.badgeStyle.colorInfo != sel {
		t.Error("badge info not propagated from select")
	}
}

func TestThemeBoldTypeface(t *testing.T) {
	t.Parallel()
	theme := ThemeMaker(baseDarkCfg())
	bold := []struct {
		name  string
		style TextStyle
	}{
		{"Display", theme.TextStyleDisplay},
		{"Title", theme.TextStyleTitle},
		{"TitleSmall", theme.TextStyleTitleSmall},
		{"BodySmall.Bold", theme.TextStyleBodySmall.Bold()},
		{"Caption.Bold", theme.TextStyleCaption.Bold()},
		{"CaptionSmall.Bold", theme.TextStyleCaptionSmall.Bold()},
	}
	for _, s := range bold {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()
			if s.style.Typeface != glyph.TypefaceBold {
				t.Errorf("%s.Typeface = %d, want TypefaceBold(%d)",
					s.name, s.style.Typeface, glyph.TypefaceBold)
			}
		})
	}
	normal := []struct {
		name  string
		style TextStyle
	}{
		{"Display.Regular", theme.TextStyleDisplay.Regular()},
		{"BodyLarge", theme.TextStyleBodyLarge},
		{"Body", theme.TextStyleBody},
		{"BodySmall", theme.TextStyleBodySmall},
		{"Caption", theme.TextStyleCaption},
		{"CaptionSmall", theme.TextStyleCaptionSmall},
	}
	for _, s := range normal {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()
			if s.style.Typeface != 0 {
				t.Errorf("%s.Typeface = %d, want 0 (regular)",
					s.name, s.style.Typeface)
			}
		})
	}
}

func TestRecolorSlider(t *testing.T) {
	t.Parallel()
	theme := ThemeMaker(baseDarkCfg())
	// The slider's edge and its hover cue derive from the border
	// (see controlEdgeFor), so a border override moves both.
	border := RGB(200, 60, 60)
	updated := theme.WithChanges(func(c *ThemeCfg) { c.ColorBorder = border })
	bg, panel := updated.ColorBackground, updated.ColorPanel
	edge := controlEdgeFor(border, bg, panel)
	if updated.sliderStyle.Colors.Border != edge {
		t.Errorf("slider border = %v, want %v", updated.sliderStyle.Colors.Border, edge)
	}
	if want := controlEdgeActiveFor(edge, bg, panel); updated.sliderStyle.Colors.Hover != want {
		t.Errorf("slider hover = %v, want %v", updated.sliderStyle.Colors.Hover, want)
	}
}

func TestThemeMakerTreeStyle(t *testing.T) {
	t.Parallel()
	cfg := baseDarkCfg()
	theme := ThemeMaker(cfg)
	if theme.treeStyle.Colors.Hover != cfg.ColorHover {
		t.Errorf("TreeStyle.ColorHover = %v, want %v",
			theme.treeStyle.Colors.Hover, cfg.ColorHover)
	}
	if theme.treeStyle.indent != 25 {
		t.Errorf("TreeStyle.Indent = %f, want 25",
			theme.treeStyle.indent)
	}
}
