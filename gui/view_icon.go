package gui

// IconCfg describes one icon: a glyph from an icon font, or a small
// inline SVG. Widgets that show an icon take an IconCfg field
// (ThemePickerCfg.Icon, SelectOption.Icon, TreeCfg.DisclosureOpen, …),
// and the Icon factory draws one on its own.
//
// The zero value means "the default icon". On a widget field that is
// the widget's own icon. Icon draws nothing for it.
//
// IconCfg is a plain comparable value, so an option type that holds
// one (SelectOption) stays comparable and hashable.
type IconCfg struct {
	// Glyph is the codepoint to draw, for example IconPalette.
	Glyph string
	// Family is the font that holds Glyph. Empty takes the theme icon
	// family (ThemeCfg.IconFontFamily). Register a custom icon font
	// with RegisterAppFontBytes first. The web backend loads only the
	// bundled icon font.
	Family string
	// SvgData is inline SVG source. When set, it wins over Glyph.
	SvgData string
	// Size is the icon size in logical pixels. 0 takes the size of the
	// slot the icon sits in.
	Size float32 // ergonomics-audit:opt-plain — a zero-size icon is meaningless; 0 takes the slot size
	// Color tints the icon. Unset takes the color of the slot. An SVG
	// takes the tint only when Color is set, so a multicolor SVG keeps
	// its own colors by default. ColorTransparent is a set color and
	// hides an SVG icon (#1479).
	Color Color
}

// isZero reports whether cfg names no icon, so a widget draws its own
// default.
func (c IconCfg) isZero() bool { return c == IconCfg{} }

// orGlyph fills in glyph when cfg names no icon of its own (no Glyph
// and no SvgData). Size, Family and Color stay, so a caller can resize
// or recolor a widget's default icon without naming it.
func (c IconCfg) orGlyph(glyph string) IconCfg {
	if c.Glyph == "" && c.SvgData == "" {
		c.Glyph = glyph
	}
	return c
}

// iconStyle resolves the text style of a glyph icon. base is the
// slot's themed style; Family, Size and Color override it.
//
// The result is always marked as a glyph (glyphRole). Optical
// centring then centres the run on its own ink, not on a cap band a
// custom icon face does not have. The caller cannot set the mark, so
// this is the one place it is set for an IconCfg.
func iconStyle(cfg IconCfg, base TextStyle) TextStyle {
	if cfg.Family != "" {
		base.Family = cfg.Family
	}
	if cfg.Size > 0 && f32IsFinite(cfg.Size) {
		base.Size = cfg.Size
	}
	if cfg.Color.IsSet() {
		base.Color = cfg.Color
	}
	return glyphStyle(base)
}

// iconSlot builds the view for one icon slot. base is the slot's
// themed style: it gives the default family, size and color. minWidth
// reserves a column width, so icons of different widths line up; 0
// reserves none.
func iconSlot(cfg IconCfg, base TextStyle, minWidth float32) View {
	if cfg.SvgData != "" {
		size := cfg.Size
		if !(size > 0 && f32IsFinite(size)) {
			size = base.Size
		}
		if !f32IsFinite(size) {
			size = guiTheme.TextStyleIconMedium.Size
		}
		svg := Svg(SvgCfg{
			SvgData: cfg.SvgData,
			Width:   size,
			Height:  size,
			Color:   cfg.Color,
		})
		if minWidth <= size {
			return svg
		}
		// The SVG is square at the slot size. A fixed-size Svg keeps
		// its width, padding included, so a borderless wrapper reserves
		// the rest of the column, the way MinWidth does for a glyph.
		return Row(ContainerCfg{
			MinWidth:   minWidth,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Spacing:    NoSpacing,
			VAlign:     VAlignMiddle,
			Content:    []View{svg},
		})
	}
	return Text(TextCfg{
		Text:      cfg.Glyph,
		TextStyle: iconStyle(cfg, base),
		MinWidth:  minWidth,
	})
}

// Icon draws one icon on its own: a glyph from the theme icon font
// (or IconCfg.Family), or an inline SVG. Unset fields take the theme's
// TextStyleIconMedium role, read when the view is generated, so the
// icon follows a theme change.
func Icon(cfg IconCfg) View {
	return &iconView{cfg: cfg}
}

type iconView struct {
	cfg IconCfg
}

func (iv *iconView) GenerateLayout(w *Window) Layout {
	return generateViewLayout(
		iconSlot(iv.cfg, guiTheme.TextStyleIconMedium, 0), w)
}

// decorativeIcon draws an icon slot that assistive technology does not
// see. Use it where the icon sits beside text that already names the
// widget, as on a button: a glyph from an icon font is a private-use
// codepoint, and Windows joins a button's static-text children into
// its name, so "Save" would read as "<glyph> Save" (#1483).
func decorativeIcon(cfg IconCfg, base TextStyle) View {
	return &decorativeIconView{cfg: cfg, base: base}
}

type decorativeIconView struct {
	cfg  IconCfg
	base TextStyle
}

func (dv *decorativeIconView) GenerateLayout(w *Window) Layout {
	l := generateViewLayout(iconSlot(dv.cfg, dv.base, 0), w)
	hideFromA11Y(&l)
	return l
}

// hideFromA11Y drops a subtree from the accessibility tree. a11yCollect
// skips a shape with AccessRoleNone and walks on into its children, so
// every shape in the subtree is cleared.
func hideFromA11Y(l *Layout) {
	if l.Shape != nil {
		l.Shape.A11YRole = AccessRoleNone
		l.Shape.a11Y = nil
	}
	for i := range l.Children {
		hideFromA11Y(&l.Children[i])
	}
}

// fnvIconCfg mixes every field of c into h, so a cache keyed on an
// option list misses when only an option's icon changes.
func fnvIconCfg(h uint64, c IconCfg) uint64 {
	h = Fnv64Str(h, c.Glyph)
	h = Fnv64Byte(h, fnvUnitSep)
	h = Fnv64Str(h, c.Family)
	h = Fnv64Byte(h, fnvUnitSep)
	h = Fnv64Str(h, c.SvgData)
	h = Fnv64Byte(h, fnvUnitSep)
	h = fnvU64(h, uint64(normFloat32Bits(c.Size)))
	var set uint64
	if c.Color.set {
		set = 1
	}
	return fnvU64(h, uint64(c.Color.R)|uint64(c.Color.G)<<8|
		uint64(c.Color.B)<<16|uint64(c.Color.A)<<24|set<<32)
}

// iconSlotWidth is the width iconSlot draws cfg at, with no minWidth:
// the glyph's advance, or the SVG's square size. A non-finite size is
// app error; it falls back like an unset one rather than spreading Inf
// into a dropdown width floor.
func iconSlotWidth(cfg IconCfg, base TextStyle, w *Window) float32 {
	if cfg.SvgData != "" {
		if cfg.Size > 0 && f32IsFinite(cfg.Size) {
			return cfg.Size
		}
		if f32IsFinite(base.Size) {
			return base.Size
		}
		return guiTheme.TextStyleIconMedium.Size
	}
	return w.TextWidth(cfg.Glyph, iconStyle(cfg, base))
}

// iconSlotHeight returns the height an icon slot takes in a row.
// Row height estimates use it so an icon taller than the text does
// not make virtualized rows taller than the estimate.
func iconSlotHeight(cfg IconCfg, base TextStyle, w *Window) float32 {
	if cfg.SvgData != "" {
		return iconSlotWidth(cfg, base, w)
	}
	style := iconStyle(cfg, base)
	if w != nil && w.textMeasurer != nil {
		return w.textMeasurer.FontHeight(style)
	}
	return fallbackLineHeight(style)
}
