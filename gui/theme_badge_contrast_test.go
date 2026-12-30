package gui

import "testing"

// A badge drew its label in a hardcoded White whatever it filled with.
// Every light preset fills a neutral badge with ColorActive — a
// near-white — so the label landed on it at contrast 1.26 to 1.32:
// invisible, not merely low. The theme already owned the pairing rule
// (textOnFor, the same one behind ColorTextOnAccent); the badge just
// was not asking.

// badgeVariantCases is every fill a badge can paint.
var badgeVariantCases = []struct {
	name    string
	variant BadgeVariant
}{
	{"neutral", BadgeDefault},
	{"info", BadgeInfo},
	{"success", BadgeSuccess},
	{"warning", BadgeWarning},
	{"error", BadgeError},
}

// badgeLabelOn builds a badge under theme and returns the fill and the
// label color a frame would paint.
func badgeLabelOn(t *testing.T, variant BadgeVariant) (fill, label Color) {
	t.Helper()
	view := Badge(BadgeCfg{Label: "128", Variant: variant})
	layout := generateViewLayout(view, &Window{})
	if len(layout.Children) != 1 {
		t.Fatalf("badge has %d children, want 1", len(layout.Children))
	}
	return layout.Shape.Color, layout.Children[0].Shape.TC.TextStyle.Color
}

// TestBadgeLabelPairsWithFill is the rule: across every registered
// preset and every variant, the label is the theme's paired foreground
// for the fill the badge actually paints. Fails on the old White for
// every light fill.
func TestBadgeLabelPairsWithFill(t *testing.T) {
	restore := CurrentTheme()
	defer applyTheme(&restore)

	for _, name := range ThemeRegisteredNames() {
		theme, ok := ThemeGet(name)
		if !ok {
			t.Fatalf("theme %q registered but not retrievable", name)
		}
		applyTheme(&theme)
		for _, v := range badgeVariantCases {
			fill, label := badgeLabelOn(t, v.variant)
			if want := textOnFor(fill); !label.Eq(want) {
				t.Errorf("%s/%s: label %v on fill %v, want %v",
					name, v.name, label, fill, want)
			}
		}
	}
}

// TestBadgeNeutralLabelReadable is the consequence worth stating as a
// number. The neutral fill is a theme surface color, so the pairing
// clears AA on it in every preset — that is the case the hardcoded
// White broke outright, at 1.26 to 1.32.
//
// Only the neutral fill. The semantic fills are brand colors at
// mid-luminance, where neither black nor white reaches 4.5 (macOS
// warning #FF9500 tops out at 2.20 against white and 2.62 against
// black). Raising those is a palette decision across all eight
// presets, not a pairing one; see the note in theme_maker.go.
func TestBadgeNeutralLabelReadable(t *testing.T) {
	const wantAA = 4.5
	restore := CurrentTheme()
	defer applyTheme(&restore)

	for _, name := range ThemeRegisteredNames() {
		theme, ok := ThemeGet(name)
		if !ok {
			t.Fatalf("theme %q registered but not retrievable", name)
		}
		applyTheme(&theme)
		fill, label := badgeLabelOn(t, BadgeDefault)
		if got := contrastRatio(label, fill); got < wantAA {
			t.Errorf("%s: neutral badge label %v on %v is contrast "+
				"%.2f, want >= %.2f", name, label, fill, got, wantAA)
		}
	}
}

// TestBadgeLabelPairsWithCallerFill covers the other half: a caller
// that states a fill and no text style gets the paired label, not the
// theme's label for a fill it is not using.
func TestBadgeLabelPairsWithCallerFill(t *testing.T) {
	view := Badge(BadgeCfg{Label: "9", Color: RGB(250, 250, 250)})
	layout := generateViewLayout(view, &Window{})
	got := layout.Children[0].Shape.TC.TextStyle.Color
	if !got.Eq(RGB(0, 0, 0)) {
		t.Errorf("label on a near-white caller fill = %v, want black",
			got)
	}
}

// TestBadgePartialTextStylePairsColor is the size-only case: a caller
// that states a size but no color keeps the size and still gets the
// paired label, not the unset (transparent) color.
func TestBadgePartialTextStylePairsColor(t *testing.T) {
	view := Badge(BadgeCfg{
		Label:     "9",
		Variant:   BadgeError,
		TextStyle: TextStyle{Size: 20},
	})
	layout := generateViewLayout(view, &Window{})
	if len(layout.Children) != 1 {
		t.Fatalf("badge has %d children, want 1", len(layout.Children))
	}
	got := layout.Children[0].Shape.TC.TextStyle
	if got.Size != 20 {
		t.Errorf("size = %v, want 20", got.Size)
	}
	if want := textOnFor(layout.Shape.Color); !got.Color.Eq(want) {
		t.Errorf("label = %v on fill %v, want paired %v",
			got.Color, layout.Shape.Color, want)
	}
}

// TestBadgeLabelKeepsCallerTextStyle guards the pairing: a caller that
// states a text style keeps it, fill or no fill.
func TestBadgeLabelKeepsCallerTextStyle(t *testing.T) {
	want := RGB(200, 0, 200)
	view := Badge(BadgeCfg{
		Label:     "9",
		Color:     RGB(250, 250, 250),
		TextStyle: TextStyle{Size: 11, Color: want},
	})
	layout := generateViewLayout(view, &Window{})
	if got := layout.Children[0].Shape.TC.TextStyle.Color; !got.Eq(want) {
		t.Errorf("caller text color = %v, want %v", got, want)
	}
}

// tintedBadge builds a tinted badge under the current theme and returns the
// fill and the label color a frame paints.
func tintedBadge(t *testing.T, cfg BadgeCfg) (fill, label Color) {
	t.Helper()
	cfg.Fill = BadgeFillTinted
	layout := generateViewLayout(Badge(cfg), &Window{})
	if len(layout.Children) != 1 {
		t.Fatalf("badge has %d children, want 1", len(layout.Children))
	}
	return layout.Shape.Color, layout.Children[0].Shape.TC.TextStyle.Color
}

// checkTinted states the contract of the tinted form: an opaque fill, so
// the surface below cannot change the contrast, and a label that reads.
func checkTinted(t *testing.T, name string, fill, label Color) {
	t.Helper()
	if fill.A != 255 || label.A != 255 {
		t.Errorf("%s: fill %v / label %v, want both opaque", name, fill, label)
	}
	if got := contrastRatio(label, fill); got < contrastText {
		t.Errorf("%s: label %v on %v is contrast %.2f, want >= %.2f",
			name, label, fill, got, contrastText)
	}
}

// The status text roles are solved against the page and the panel, not
// against a tint over them, so the badge needs its own correction
// (issue #1719).
func TestBadgeTintedReadable(t *testing.T) {
	restore := CurrentTheme()
	defer applyTheme(&restore)

	custom := []Color{
		RGB(250, 240, 180), RGB(10, 20, 60), RGB(128, 128, 128),
		RGB(255, 0, 200), RGBA(40, 160, 90, 120),
	}
	for _, name := range ThemeRegisteredNames() {
		theme, ok := ThemeGet(name)
		if !ok {
			t.Fatalf("theme %q registered but not retrievable", name)
		}
		applyTheme(&theme)
		for _, v := range badgeVariantCases {
			if v.variant == BadgeDefault {
				continue
			}
			fill, label := tintedBadge(t, BadgeCfg{Label: "x", Variant: v.variant})
			checkTinted(t, name+"/"+v.name, fill, label)
		}
		for _, c := range custom {
			fill, label := tintedBadge(t, BadgeCfg{Label: "x", Color: c})
			checkTinted(t, name+"/"+c.String(), fill, label)
			// The fill is always opaque, so a translucent c alone never
			// matches it. Compare with c's opaque form too.
			if fill.Eq(c) || fill.Eq(RGB(c.R, c.G, c.B)) {
				t.Errorf("%s: %v was not tinted", name, c)
			}
		}
	}
}

// A ThemeCfg built from nothing states no surfaces. The tint still needs
// an opaque base to be measured against.
func TestBadgeTintedBareThemeCfg(t *testing.T) {
	restore := CurrentTheme()
	defer applyTheme(&restore)

	for _, text := range []Color{White, Black} {
		theme := ThemeMaker(ThemeCfg{
			TextStyleDef: TextStyle{Color: text, Size: sizeTextMedium},
		})
		applyTheme(&theme)
		fill, label := tintedBadge(t, BadgeCfg{Label: "x", Variant: BadgeWarning})
		checkTinted(t, "bare "+text.String(), fill, label)
	}
}

// The theme's subtle token is the override seam for the tint.
func TestBadgeTintedUsesSubtleToken(t *testing.T) {
	restore := CurrentTheme()
	defer applyTheme(&restore)

	cfg := baseCfg()
	cfg.ColorSuccessSubtle = RGB(20, 60, 30)
	theme := ThemeMaker(cfg)
	applyTheme(&theme)
	fill, _ := tintedBadge(t, BadgeCfg{Label: "x", Variant: BadgeSuccess})
	if !fill.Eq(cfg.ColorSuccessSubtle) {
		t.Errorf("fill = %v, want the stated subtle %v",
			fill, cfg.ColorSuccessSubtle)
	}
}
