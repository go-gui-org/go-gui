package gui

import (
	"slices"

	"github.com/go-gui-org/go-glyph"
)

// One setter for every theme setting.
//
// A theme is built from its settings (ThemeCfg) and never changes
// afterwards. WithChanges copies the settings, lets the caller change
// as many as it wants, and builds a new theme from the copy. The
// settings are the only source: no style value is written past them,
// so nothing has to be remembered, replayed or undone.

// WithChanges returns a new theme with changed settings. t stays as it
// is, and nothing changes on screen until the result is installed with
// SetTheme:
//
//	big := gui.ThemeDark.WithChanges(func(c *gui.ThemeCfg) {
//		c.SizeBorder = 0                    // no borders
//		c.TextStyleDef.Size = 16            // scales all text
//		c.ColorAccent = gui.RGB(0, 150, 90) // selection and focus follow
//		c.Button.Radius = gui.RadiusPx(2)   // buttons only
//	})
//	gui.SetTheme(big)
//
// c is a private copy, valid only during the call. All changes made in
// one call build one theme, so put changes that belong together in one
// call. A setting that is unset follows the one it derives from; a
// setting that is stated stays. The built-in themes state one accent
// color and one text size and leave the rest of both unset.
//
// The shadows, FocusRing and the gradient, transform and features of
// TextStyleDef are pointers. c has its own copies, so writing through
// them does not touch t. They are nil where the theme has none, such as
// FocusRing in the GNOME themes: assign a new value to be safe
// (c.FocusRing = &gui.BoxShadow{…}). The theme keeps a copy of it.
//
// The result carries the extensions of t (WithExt). A value written to
// a field of a built Theme instead of its settings is not kept.
//
// exportaudit:keep — the setter for all theme settings.
func (t Theme) WithChanges(change func(c *ThemeCfg)) Theme {
	cfg := t.Cfg
	// ThemeMaker isolates these too, but only after change ran.
	isolateThemeShadows(&cfg)
	isolateTextStyle(&cfg.TextStyleDef)
	change(&cfg)
	out := ThemeMaker(cfg)
	out.ext = t.ext
	return out
}

// isolateTextStyle gives s its own copy of everything it points at.
func isolateTextStyle(s *TextStyle) {
	if s.AffineTransform != nil {
		dup := *s.AffineTransform
		s.AffineTransform = &dup
	}
	if s.Gradient != nil {
		s.Gradient = &glyph.GradientConfig{
			Stops:     slices.Clone(s.Gradient.Stops),
			Direction: s.Gradient.Direction,
		}
	}
	if s.Features != nil {
		s.Features = &glyph.FontFeatures{
			OpenTypeFeatures: slices.Clone(s.Features.OpenTypeFeatures),
			VariationAxes:    slices.Clone(s.Features.VariationAxes),
		}
	}
}

// WidgetShape is the padding, border width and corner radius of one
// widget class. An unset field keeps the theme's value. A NaN, infinite
// or negative length counts as 0.
//
// exportaudit:keep — type of the per-widget settings of ThemeCfg.
type WidgetShape struct {
	Padding    Padding
	SizeBorder Border
	Radius     Radius
}

// MenuShape is WidgetShape for every menu surface, with the settings of
// the menu items.
//
// exportaudit:keep — type of ThemeCfg.Menu.
type MenuShape struct {
	// Padding is the inset of a menu pane.
	Padding Padding
	// PaddingMenuItem is the inset of each item.
	PaddingMenuItem Padding
	// SizeBorder is the border width of panes and of the menubar strip.
	SizeBorder Border
	// Radius rounds a menu pane.
	Radius Radius
	// RadiusMenuItem rounds each item.
	RadiusMenuItem Radius
	// SpacingItems is the gap between items.
	SpacingItems Spacing
}

// applyWidgetShapes writes the per-widget settings over the styles
// ThemeMaker built from the theme-wide ones.
func (t *Theme) applyWidgetShapes(c *ThemeCfg) {
	// The four button variants share one geometry.
	for _, s := range [...]*buttonStyle{&t.buttonStyle, &t.buttonStylePrimary,
		&t.buttonStyleGhost, &t.buttonStyleDanger} {
		c.Button.apply(t, &s.Padding, &s.SizeBorder, &s.Radius)
	}
	c.Input.apply(t, &t.inputStyle.Padding, &t.inputStyle.SizeBorder, &t.inputStyle.Radius)
	if c.Input.SizeBorder.IsSet() {
		// A grid's filter row has the border of every other input (#1507).
		t.dataGridStyle.SizeBorderFilter = t.inputStyle.SizeBorder
	}
	c.Select.apply(t, &t.selectStyle.Padding, &t.selectStyle.SizeBorder, &t.selectStyle.Radius)
	c.Dialog.apply(t, &t.dialogStyle.Padding, &t.dialogStyle.SizeBorder, &t.dialogStyle.Radius)
	c.Container.apply(t, &t.containerStyle.Padding, &t.containerStyle.SizeBorder,
		&t.containerStyle.Radius)
	c.Menu.apply(t, &t.menubarStyle)
}

func (g WidgetShape) apply(t *Theme, padding *Padding, sizeBorder, radius *float32) {
	if g.Padding.IsSet() {
		*padding = shapePadding(g.Padding)
	}
	if g.SizeBorder.IsSet() {
		*sizeBorder = shapeLength(g.SizeBorder.resolve(t))
	}
	if g.Radius.IsSet() {
		*radius = shapeLength(g.Radius.resolve(t))
	}
}

// apply targets the pane for Padding and Radius: that is what a popup
// menu and a submenu draw. The bar keeps its own, but shares SizeBorder.
func (m MenuShape) apply(t *Theme, s *menubarStyle) {
	WidgetShape{m.Padding, m.SizeBorder, m.Radius}.
		apply(t, &s.paddingSubmenu, &s.SizeBorder, &s.radiusSubmenu)
	if m.PaddingMenuItem.IsSet() {
		s.paddingMenuItem = shapePadding(m.PaddingMenuItem)
	}
	if m.RadiusMenuItem.IsSet() {
		s.radiusMenuItem = shapeLength(m.RadiusMenuItem.resolve(t))
	}
	if m.SpacingItems.IsSet() {
		s.spacingSubmenu = shapeLength(m.SpacingItems.resolve(t))
	}
}

func shapePadding(p Padding) Padding {
	return NewPadding(shapeLength(p.Top), shapeLength(p.Right),
		shapeLength(p.Bottom), shapeLength(p.Left))
}

// shapeLength maps a NaN, infinite or negative length to 0.
func shapeLength(v float32) float32 {
	if !f32IsFinite(v) || v < 0 {
		return 0
	}
	return v
}
