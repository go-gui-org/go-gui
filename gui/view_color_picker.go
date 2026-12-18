package gui

// colorPickerState holds the picker's live HSLA across frames.
//
// The public API is RGBA in and RGBA out, and RGBA cannot represent
// hue at S=0 or at the lightness extremes. Without this, dragging
// lightness to the bottom would discard the hue and the control would
// come back red on the way up. It is a lossy-conversion guard for the
// back-compat surface, not a second color model: the components below
// all speak HSLA directly.
type colorPickerState struct {
	hsla HSLA
	// color is the Color the stored hsla was derived from, so a
	// caller changing Color out from under the picker is detected and
	// wins, while a round-trip of the picker's own output does not
	// clobber the hue it is holding.
	color Color
}

// ColorPickerCfg configures a color picker view.
type ColorPickerCfg struct {
	// Label names this field. Empty renders exactly as before: no
	// wrapper and no extra shape. Set, it stacks above the field in
	// the theme's label role, and fills A11YLabel when that is unset.
	// See gui/field_label.go for the convention and why it is one.
	Label string
	// Style overrides the look. The zero value takes the theme's.
	Style ColorPickerStyle
	// OnColorChange runs with the new color on every edit. The picker
	// keeps its own hue and alpha between edits, so set Color from this
	// value and pass it back: a Color the picker did not produce replaces
	// the picker's value.
	OnColorChange func(Color, EventCtx)
	ID            string `gui:"auto"`

	A11YCfg
	// FocusDisabled opts out of the default-on focus.
	FocusDisabled bool
	Width         float32
	Height        float32

	// Color is the color shown. Unset shows Red.
	Color  Color
	Sizing Sizing

	// ShowHSV shows the hue/saturation/lightness input row.
	//
	// Deprecated: the picker edits HSL, not HSV. Use ShowHSL, which
	// names what the row actually contains. Both set the same flag.
	//
	// exportaudit:keep — back-compat for callers outside this repo; the
	// in-repo examples all moved to ShowHSL.
	ShowHSV bool
	// ShowHSL shows the hue/saturation/lightness input row.
	ShowHSL bool
}

type colorPickerView struct {
	cfg ColorPickerCfg
}

// ColorPicker creates a color picker with a saturation × lightness
// plane, hue and alpha sliders, a preview swatch and channel inputs.
//
// It is a composition of the color components — ColorPlane,
// ColorChannelSlider, ColorSwatch, ColorFields — assembled into the
// arrangement most callers want. Reach for those directly to lay the
// same controls out differently, add a ColorWheel, or drive several
// controls from one HSLA value in app state.
func ColorPicker(cfg ColorPickerCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go.
	if cfg.ID == "" {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("colorpicker")
			return ColorPicker(autoCfg)
		})
	}
	applyColorPickerDefaults(&cfg)
	cfg.A11YLabel = a11yProseLabel(cfg.A11YLabel, cfg.Label)
	return labelledField(
		cfg.Label, TextStyle{}, HAlignLeft, cfg.Sizing,
		&colorPickerView{cfg: cfg})
}

func applyColorPickerDefaults(cfg *ColorPickerCfg) {
	d := &defaultColorPickerStyle
	if cfg.Style == (ColorPickerStyle{}) {
		cfg.Style = *d
	}
	if !cfg.Color.IsSet() {
		cfg.Color = Red
	}
}

func (cv *colorPickerView) GenerateLayout(w *Window) Layout {
	cfg := &cv.cfg

	// One resolved identity for every key below; see (*Window).EffID.
	cfg.ID = w.EffID(cfg.ID)
	style := cfg.Style
	v := cpValue(w, cfg.ID, cfg.Color)

	// Every child reports an HSLA; the picker stores it, converts it
	// once, and hands the caller the Color its API promises.
	onChange := func(next HSLA, ctx EventCtx) {
		cpStore(ctx.Window, cfg.ID, next)
		if cfg.OnColorChange != nil {
			cfg.OnColorChange(next.Color(), ctx)
		}
	}

	// The plane row must match the fields row's width. The
	// fields row grows with the theme's body size (GNOME at
	// 15, or an AdjustFontSize bump), so measure the same
	// field width here rather than using the fixed block
	// width.
	pad := colorFieldPadding(w, style.TextStyle)
	colW := colorFieldColumnWidth(w, style.TextStyle, pad, 0)
	blockWidth := colorFieldsBlockWidthFor(colW)
	planeSize := colorPickerPlaneSizeFor(style, blockWidth)
	content := []View{
		// Plane first, then the two channel sliders stood on end beside
		// it: the sliders are as tall as the plane, so the picker is
		// squarer than a stack of full-width tracks would make it.
		Row(ContainerCfg{
			Padding: NoPadding,
			// Structural: a bordered theme would otherwise give this
			// row a border of its own, widening it past the fields.
			SizeBorder: NoBorder,
			Spacing:    colorPickerPlaneGap,
			Content: []View{
				ColorPlane(ColorPlaneCfg{
					ID:            ScopeID(cfg.ID, "plane"),
					Value:         v,
					Size:          planeSize,
					FocusDisabled: cfg.FocusDisabled,
					OnChange:      onChange,
					// The picker's padding holds the marker
					// (colorPickerPadding). Below the plane, the
					// row gap (SpacingSmall, 6 px in both stock
					// themes) is less than half a marker (8 px):
					// at lightness 0 the marker reaches 2 px into
					// the fields row, drawn after it, so the hex
					// field's top edge lies over the marker's
					// lowest edge. Kept on purpose: a wider gap
					// would move every picker's fields down
					// (#1244).
					noKnobRoom: true,
				}),
				ColorChannelSlider(ColorChannelSliderCfg{
					ID:            ScopeID(cfg.ID, "hue"),
					Channel:       ChannelHue,
					Value:         v,
					Vertical:      true,
					Height:        planeSize,
					FocusDisabled: cfg.FocusDisabled,
					OnChange:      onChange,
				}),
				ColorChannelSlider(ColorChannelSliderCfg{
					ID:            ScopeID(cfg.ID, "alpha"),
					Channel:       ChannelAlpha,
					Value:         v,
					Vertical:      true,
					Height:        planeSize,
					FocusDisabled: cfg.FocusDisabled,
					OnChange:      onChange,
				}),
			},
		}),
		// The swatch rides in the fields block, beside the hex value it
		// previews, rather than standing to the left of the whole
		// numeric column.
		ColorFields(ColorFieldsCfg{
			ID:         ScopeID(cfg.ID, "fields"),
			Value:      v,
			ShowHSL:    cfg.ShowHSL || cfg.ShowHSV,
			ShowSwatch: true,
			SwatchSize: colorPickerSwatchSize,
			TextStyle:  style.TextStyle,
			OnChange:   onChange,
		}),
	}

	ccfg := ContainerCfg{
		ID:       cfg.ID,
		A11YRole: AccessRoleColorWell,
		A11YCfg: A11YCfg{
			A11YLabel:       a11yProseLabel(cfg.A11YLabel, CurrentLocale().StrColorPicker),
			A11YDescription: cfg.A11YDescription,
		},
		Color:       style.Colors.Base,
		ColorBorder: style.Colors.Border,
		SizeBorder:  BorderPx(style.SizeBorder),
		Radius:      RadiusPx(style.Radius),
		Spacing:     SpacingSmall,
		Sizing:      cfg.Sizing,
		Width:       cfg.Width,
		Height:      cfg.Height,
		axis:        axisTopToBottom,
	}
	if p, raised := colorPickerPadding(style.SizeBorder); raised {
		ccfg.Padding = p
	}
	return generateViewLayout(&containerView{
		cfg:     ccfg,
		content: content,
	}, w)
}

// colorPickerPadding returns the picker's padding: the theme's container
// padding, raised where needed so that, with the border, it holds half a
// marker. The plane in the picker has no knob room (noKnobRoom), so this
// padding is what keeps a marker on the plane's edge inside the picker;
// with less (Theme.WithPadding(false)) a clip around the picker would
// cut the marker in half. raised reports whether the theme's padding
// was too small; a theme with enough keeps its own.
func colorPickerPadding(border float32) (p Padding, raised bool) {
	p = defaultContainerStyle.Padding
	least := defaultColorPickerStyle.indicatorSize/2 - border
	if p.Top >= least && p.Right >= least && p.Bottom >= least && p.Left >= least {
		return p, false
	}
	return NewPadding(max(p.Top, least), max(p.Right, least),
		max(p.Bottom, least), max(p.Left, least)), true
}

// colorPickerSwatchSize is the preview swatch's edge length.
const colorPickerSwatchSize = 32

// colorPickerPlaneGap separates the plane from the two vertical
// sliders beside it. Wider than the picker's usual small spacing: the
// sliders carry their own imagery, so at small spacing they read as
// part of the plane's edge rather than as separate controls.
//
// colorPickerPlaneSizeFor subtracts it, so widening the gap narrows
// the plane and the row's total width does not move.
var colorPickerPlaneGap = SpacingMedium

// colorPickerMinPlane floors the derived plane size. A theme with wide
// sliders and narrow fields could otherwise drive the plane down to
// something unusable; below this the picker stops shrinking and simply
// runs wider than its fields.
//
// The floor must sit under the default theme's own derivation (118 with
// the refreshed spacing ladder) or the picker's two rows stop agreeing
// on width for a geometry reason, not a design one.
const colorPickerMinPlane = 112

// colorPickerPlaneSizeFor derives the plane's edge length instead of
// taking the theme's sVSize directly.
//
// The picker is as wide as its widest row, and that row is the four
// RGBA fields. A plane at the full sVSize makes the top row — plane
// plus the two vertical sliders — wider than the fields, which shows
// up as dead space to the right of the alpha input. Subtract exactly
// what the sliders occupy so the two rows come out the same width.
//
// Row alignment is the invariant; sVSize only seeds a standalone
// ColorPlane's default. The two do not cap one another: a theme
// asking for a small plane is not grown to fill the row, and fields
// widened by a measured font (GNOME at 15, an AdjustFontSize bump)
// grow the plane past sVSize rather than reintroduce the dead space.
func colorPickerPlaneSizeFor(style ColorPickerStyle, blockWidth float32) float32 {
	sliderThick := f32Max(style.sliderHeight, style.indicatorSize)
	size := blockWidth - 2*(sliderThick+colorPickerPlaneGap.Or(0))
	return f32Max(size, colorPickerMinPlane)
}

// cpValue returns the picker's live HSLA for this frame.
//
// The stored value wins while the caller keeps handing back the Color
// the picker produced — that is a round trip, and re-deriving from it
// would drop the hue at the extremes. A Color the picker did not
// produce is a caller setting the value, and it wins instead.
func cpValue(w *Window, id string, c Color) HSLA {
	sm := StateMap[string, colorPickerState](
		w, nsColorPicker, capModerate)
	if st, ok := sm.Get(id); ok && st.color == c {
		return st.hsla
	}
	v := ColorToHSLA(c)
	sm.Set(id, colorPickerState{hsla: v, color: c})
	return v
}

// cpStore records the value a child just produced, along with the
// Color the caller will see, so the next frame recognizes the round
// trip.
func cpStore(w *Window, id string, v HSLA) {
	sm := StateMap[string, colorPickerState](
		w, nsColorPicker, capModerate)
	sm.Set(id, colorPickerState{hsla: v, color: v.Color()})
}
