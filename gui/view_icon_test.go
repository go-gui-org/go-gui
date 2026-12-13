package gui

import (
	"math"
	"testing"
)

// textStyleOf returns the style of the first text shape in layout whose
// text is text.
func textStyleOf(layout Layout, text string) (TextStyle, bool) {
	if layout.Shape != nil && layout.Shape.TC != nil &&
		layout.Shape.TC.TextStyle != nil && layout.Shape.TC.Text == text {
		return *layout.Shape.TC.TextStyle, true
	}
	for i := range layout.Children {
		if s, ok := textStyleOf(layout.Children[i], text); ok {
			return s, true
		}
	}
	return TextStyle{}, false
}

// svgShapeOf returns the first SVG shape in layout.
func svgShapeOf(layout Layout) *Shape {
	if layout.Shape != nil && layout.Shape.shapeType == shapeSVG {
		return layout.Shape
	}
	for i := range layout.Children {
		if s := svgShapeOf(layout.Children[i]); s != nil {
			return s
		}
	}
	return nil
}

// A list-core row draws its icon in the theme icon family, marked as a
// glyph. Feather codepoints sit in the Private Use Area: in the row's
// body face they draw as tofu (#1476, #1415 item 20).
func TestListCoreItemIconUsesIconFamily(t *testing.T) {
	item := listCoreItem{
		ID: "a", Label: "Alpha", Icon: IconCfg{Glyph: IconPlus},
	}
	cfg := listCoreCfg{
		TextStyle:   DefaultTextStyle,
		PaddingItem: PaddingSmall,
		ShowIcons:   true,
	}
	layout := generateViewLayout(
		listCoreItemView(item, 0, false, false, cfg, nil), &Window{})
	style, ok := textStyleOf(layout, IconPlus)
	if !ok {
		t.Fatal("row has no icon text")
	}
	if style.Family != guiTheme.TextStyleIconMedium.Family {
		t.Errorf("icon family = %q, want icon family %q",
			style.Family, guiTheme.TextStyleIconMedium.Family)
	}
	if !style.glyphRole {
		t.Error("icon style lacks glyphRole")
	}
	// The icon matches the row's text size and color.
	if style.Size != DefaultTextStyle.Size {
		t.Errorf("icon size = %v, want row size %v",
			style.Size, DefaultTextStyle.Size)
	}
	if !style.Color.Eq(DefaultTextStyle.Color) {
		t.Errorf("icon color = %v, want row color %v",
			style.Color, DefaultTextStyle.Color)
	}
}

// Unset fields take the TextStyleIconMedium role; a glyph is marked
// glyphRole.
func TestIconDefaultsToThemeIconRole(t *testing.T) {
	layout := generateViewLayout(Icon(IconCfg{Glyph: IconPalette}), &Window{})
	style, ok := textStyleOf(layout, IconPalette)
	if !ok {
		t.Fatal("no icon text")
	}
	want := guiTheme.TextStyleIconMedium
	if style.Family != want.Family || style.Size != want.Size ||
		!style.Color.Eq(want.Color) {
		t.Errorf("style = %+v, want icon medium %+v", style, want)
	}
	if !style.glyphRole {
		t.Error("icon style lacks glyphRole")
	}
}

// A custom family keeps glyphRole: a caller-built TextStyle cannot set
// it, so without the factory a custom icon face centres on a cap band
// it does not have.
func TestIconCustomFamilyKeepsGlyphRole(t *testing.T) {
	c := RGB(10, 20, 30)
	layout := generateViewLayout(Icon(IconCfg{
		Glyph: "\ue000", Family: "myicons", Size: 31, Color: c,
	}), &Window{})
	style, ok := textStyleOf(layout, "\ue000")
	if !ok {
		t.Fatal("no icon text")
	}
	if style.Family != "myicons" {
		t.Errorf("family = %q, want myicons", style.Family)
	}
	if style.Size != 31 {
		t.Errorf("size = %v, want 31", style.Size)
	}
	if !style.Color.Eq(c) {
		t.Errorf("color = %v, want %v", style.Color, c)
	}
	if !style.glyphRole {
		t.Error("custom family lost glyphRole")
	}
}

// SvgData wins over Glyph, and the SVG is square at the slot size.
func TestIconSvgWinsOverGlyph(t *testing.T) {
	const src = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10">` +
		`<rect width="10" height="10"/></svg>`
	w := &Window{}
	w.SetSvgParser(&mockSvgParser{width: 10, height: 10})
	layout := generateViewLayout(Icon(IconCfg{
		Glyph: IconPalette, SvgData: src, Size: 24,
	}), w)
	if _, ok := textStyleOf(layout, IconPalette); ok {
		t.Error("glyph drawn although SvgData is set")
	}
	s := svgShapeOf(layout)
	if s == nil {
		t.Fatal("no svg shape")
	}
	if s.Width != 24 || s.Height != 24 {
		t.Errorf("svg size = %vx%v, want 24x24", s.Width, s.Height)
	}
}

// The zero IconCfg is the "widget default" sentinel.
func TestIconCfgIsZero(t *testing.T) {
	if !(IconCfg{}).isZero() {
		t.Error("zero IconCfg not isZero")
	}
	if (IconCfg{Size: 1}).isZero() {
		t.Error("IconCfg with Size reported isZero")
	}
}

// A Combobox option's icon reaches its list-core row, changes the
// options hash, and widens the dropdown floor (#1476).
func TestComboboxOptionIcon(t *testing.T) {
	plain := []SelectOption{{Label: "Go", Value: "go"}}
	withIcon := []SelectOption{{Label: "Go", Value: "go",
		Icon: IconCfg{Glyph: IconCode}}}

	if comboboxOptionsHash(nil, plain) == comboboxOptionsHash(nil, withIcon) {
		t.Error("options hash ignores the icon")
	}
	recolored := []SelectOption{{Label: "Go", Value: "go",
		Icon: IconCfg{Glyph: IconCode, Color: RGB(1, 2, 3)}}}
	if comboboxOptionsHash(nil, withIcon) == comboboxOptionsHash(nil, recolored) {
		t.Error("options hash ignores the icon color")
	}

	items := comboboxCoreItems(nil, nil, withIcon)
	if len(items) != 1 || items[0].Icon.Glyph != IconCode {
		t.Fatalf("core items = %+v, want the option's icon", items)
	}
	w := &Window{}
	plainW := comboboxWidestLabel(
		comboboxCoreItems(nil, nil, plain), DefaultTextStyle, w)
	iconW := comboboxWidestLabel(items, DefaultTextStyle, w)
	if iconW <= plainW {
		t.Error("an icon row does not widen the dropdown floor")
	}
	// The floor grows by exactly the drawn icon plus the row gap: a
	// +1px stub or a dropped gap still passes a wider-only check.
	want := plainW + iconSlotWidth(withIcon[0].Icon,
		textIconStyle(DefaultTextStyle), w) + defaultContainerStyle.Spacing
	if diff := iconW - want; diff < -0.001 || diff > 0.001 {
		t.Errorf("icon floor = %v, want %v (plain + icon + gap)", iconW, want)
	}
}

// A Select option row draws its icon between the check mark and the
// label, in the icon family at the label's size (#1476).
func TestSelectOptionIcon(t *testing.T) {
	cfg := &SelectCfg{TextStyle: DefaultTextStyle}
	opt := SelectOption{Label: "Go", Value: "go",
		Icon: IconCfg{Glyph: IconCode}}
	views := selectOptionContent(cfg, opt, ColorTransparent, 0)
	if len(views) != 3 {
		t.Fatalf("row content = %d views, want 3", len(views))
	}
	style, ok := textStyleOf(generateViewLayout(views[1], &Window{}), IconCode)
	if !ok {
		t.Fatal("icon not drawn second")
	}
	if style.Family != guiTheme.TextStyleIconMedium.Family || !style.glyphRole {
		t.Errorf("icon style = %+v, want icon family with glyphRole", style)
	}
	if style.Size != DefaultTextStyle.Size {
		t.Errorf("icon size = %v, want label size %v",
			style.Size, DefaultTextStyle.Size)
	}
	if n := len(selectOptionContent(cfg,
		SelectOption{Label: "Go", Value: "go"}, ColorTransparent, 0)); n != 2 {
		t.Errorf("plain row content = %d views, want 2", n)
	}
}

// ExpandPanel keeps the triangle by default; a set disclosure icon
// replaces it for that state only (#1476).
func TestExpandPanelDisclosureIcons(t *testing.T) {
	cfg := ExpandPanelCfg{
		DisclosureOpen:   IconCfg{Glyph: IconMinus},
		DisclosureClosed: IconCfg{Glyph: IconPlus},
	}
	w := &Window{}
	style, ok := textStyleOf(generateViewLayout(expandPanelArrow(&cfg), w), IconPlus)
	if !ok {
		t.Fatal("closed panel does not draw DisclosureClosed")
	}
	if !style.glyphRole || style.Family != guiTheme.TextStyleIconMedium.Family {
		t.Errorf("style = %+v, want icon family with glyphRole", style)
	}
	cfg.Open = true
	if _, ok = textStyleOf(generateViewLayout(expandPanelArrow(&cfg), w), IconMinus); !ok {
		t.Error("open panel does not draw DisclosureOpen")
	}
	plain := ExpandPanelCfg{}
	if _, ok = textStyleOf(generateViewLayout(expandPanelArrow(&plain), w), "▼"); !ok {
		t.Error("default panel lost the triangle")
	}
}

// A non-finite IconCfg size falls back like an unset one, rather than
// spreading Inf into layout (#1476, harden).
func TestIconNonFiniteSizeFallback(t *testing.T) {
	base := guiTheme.TextStyleIconMedium
	for _, size := range []float32{
		float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)),
	} {
		if got := iconStyle(IconCfg{Glyph: IconPlus, Size: size}, base); got.Size != base.Size {
			t.Errorf("iconStyle size %v = %v, want base %v", size, got.Size, base.Size)
		}
		if got := textIconStyle(TextStyle{Size: size}); got.Size != base.Size {
			t.Errorf("textIconStyle size %v = %v, want base %v", size, got.Size, base.Size)
		}
		w := &Window{}
		if got := iconSlotWidth(IconCfg{SvgData: "<svg></svg>", Size: size}, base, w); !f32IsFinite(got) {
			t.Errorf("iconSlotWidth size %v = %v, want finite", size, got)
		}
	}
}

func TestIconSlotHeight(t *testing.T) {
	if got := iconSlotHeight(IconCfg{SvgData: "<svg/>", Size: 40}, DefaultTextStyle, nil); got != 40 {
		t.Errorf("svg height = %v, want 40", got)
	}
	small := iconSlotHeight(IconCfg{Glyph: IconPlus}, DefaultTextStyle, nil)
	big := iconSlotHeight(IconCfg{Glyph: IconPlus, Size: 80}, DefaultTextStyle, nil)
	if big <= small {
		t.Errorf("big glyph height = %v, want > %v", big, small)
	}
}

func TestComboboxIconRowHeight(t *testing.T) {
	plain := []listCoreItem{{ID: "a", Label: "a"}}
	if got := comboboxIconRowHeight(plain, DefaultTextStyle, PaddingSmall, nil); got != 0 {
		t.Errorf("no icons = %v, want 0", got)
	}
	tall := []listCoreItem{
		{ID: "a", Label: "a"},
		{ID: "b", Label: "b", Icon: IconCfg{SvgData: "<svg/>", Size: 50}},
	}
	want := 50 + PaddingSmall.Height()
	if got := comboboxIconRowHeight(tall, DefaultTextStyle, PaddingSmall, nil); got != want {
		t.Errorf("tall icon = %v, want %v", got, want)
	}
}
