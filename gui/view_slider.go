package gui

import (
	"log"
	"math"
)

// SliderCfg configures a slider view.
type SliderCfg struct {
	// Label names this field. Empty renders exactly as before: no
	// wrapper and no extra shape. Set, it stacks above the field in
	// the theme's label role, and fills A11YLabel when that is unset.
	// See gui/field_label.go for the convention and why it is one.
	Label    string
	OnChange func(float32, EventCtx)
	ID       string `gui:"auto"`

	// Accessibility
	A11YCfg
	Padding    Padding
	SizeBorder Border
	Radius     Radius
	// RadiusBorder overrides the track border radius. Unset falls
	// back to the theme.
	// exportaudit:keep — caller-facing config (issue #372)
	RadiusBorder Radius
	Value        float32
	Min          float32
	Max          float32
	Step         float32
	Width        float32
	Height       float32
	Size         float32 // ergonomics-audit:opt-plain — a zero-size slider is meaningless; 0 falls back to the theme
	ThumbSize    float32
	// FocusDisabled opts out of the default-on focus.
	FocusDisabled bool

	// SoundDisabled suppresses the slider's sound regardless of the
	// theme. There is no Sound field to pair with it: a slider has
	// no activation moment to sound at — arrow movement and drag are
	// both deliberately silent — so Theme.Sounds.Error on an arrow
	// key already at Min or Max is the only cue it emits (#468).
	// exportaudit:keep — caller-facing config (issue #468)
	SoundDisabled bool

	Color Color
	// ColorThumb paints the thumb. Unset takes the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorThumb Color
	// ColorLeft paints the filled (value) side of the track. Unset
	// takes the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorLeft Color
	// ColorThumbBorder paints the thumb's border. Unset takes the
	// slider's border, the same color the track draws.
	// exportaudit:keep — caller-facing config (issue #1577)
	ColorThumbBorder Color
	// SizeBorderThumb is the thumb's border width. Unset takes the
	// slider's SizeBorder, the width the track draws.
	// exportaudit:keep — caller-facing config (issue #1577)
	SizeBorderThumb Border
	// RadiusThumb rounds the thumb's corners. Unset takes half the
	// thumb size, which renders the circle the thumb has always drawn;
	// a larger value is clamped to half the thumb size, so the thumb
	// stays a circle rather than vanishing on backends that do not
	// clamp an oversized radius themselves (#1594 review).
	// exportaudit:keep — caller-facing config (issue #1577)
	RadiusThumb Radius
	// Colors sets the per-state colors. Color above sets only the resting
	// fill and wins over Base. Hover/Click/Focus use Colors.Base, else the theme.
	Colors ColorSet
	Sizing Sizing
	// RoundValue snaps the thumb and reported value to integer
	// steps. Off by default.
	// exportaudit:keep — caller-facing config (issue #372)
	RoundValue bool
	// Vertical renders the slider top-to-bottom instead of
	// left-to-right.
	// exportaudit:keep — caller-facing config (issue #372)
	Vertical  bool
	Disabled  bool
	Invisible bool

	// Look draws the slider from parts the app builds, in place of the
	// stock track and thumb. The slider keeps its behavior: drag, keys,
	// wheel, rounding, vertical mode, focus and the screen reader value.
	// Look runs during layout generation, under the frame lock, with the
	// interaction state and the value as a fraction of the range.
	//
	// Track stays in the layout flow and sets its own size, usually
	// FillFixed (FixedFill when Vertical). Fill and Handle sit outside
	// the flow: give them a fixed or fit size across the track. After
	// arrange the slider centers both on the track, moves the Handle so
	// its center is at the value, and sets the Fill length from the start
	// of the track to that center. The Handle center stays inside the
	// track, half a handle from each end, and a press maps to a value
	// over the same span. A nil part is left out.
	//
	// With Look set, the color, border, radius, thumb size, the thumb
	// styling fields (ColorThumbBorder, SizeBorderThumb, RadiusThumb)
	// and the focus ring are not used; the look draws them. Width and
	// Height still size the slider (#664,
	// docs/specs/slider-look-hook.md).
	Look func(SliderLookState) SliderParts
}

// SliderLookState is what a slider Look gets to pick its appearance.
type SliderLookState struct {
	InteractionState
	// Pct is the value as a fraction of the range, 0 to 1.
	Pct float32
}

// SliderParts are the views a slider Look returns. See [SliderCfg.Look].
type SliderParts struct {
	// Track is the bar the value runs along. It stays in the layout flow.
	Track View
	// Fill runs from the start of the track to the handle center.
	Fill View
	// Handle is centered on the value. Its children move with it.
	Handle View
}

// Slider creates a slider view.
func Slider(cfg SliderCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go.
	if cfg.ID == "" {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("slider")
			return Slider(autoCfg)
		})
	}
	// Invisible maps to the singleton before the label wraps:
	// labelledField does not read Invisible, so a hidden field would
	// still draw its label above an empty slot (#1549).
	// The check sits after the auto-ID branch on purpose: a hidden
	// field with no ID must still take its count, or hiding it would
	// renumber every later field of its kind and move their state.
	// The Look does not run, so an ID-less widget it builds takes no
	// count; such a widget needs an explicit ID (#1549 review).
	if cfg.Invisible {
		return invisibleContainerView()
	}
	applySliderDefaults(&cfg)
	sizeBorder := cfg.SizeBorder.Or(guiTheme.sliderStyle.SizeBorder)
	if cfg.Size == 0 {
		cfg.Size = guiTheme.sliderStyle.Size
	}
	if cfg.ThumbSize == 0 {
		cfg.ThumbSize = guiTheme.sliderStyle.ThumbSize
	}
	radius := cfg.Radius.Or(guiTheme.sliderStyle.Radius)
	radiusBorder := cfg.RadiusBorder.Or(radius)
	// Thumb styling (#1577). No new theme slots: every default is a
	// value already resolved above, so a theme that never heard of the
	// thumb keeps drawing it as it always did — and a custom ThumbSize
	// still rounds to that size, which a fixed theme slot would not.
	// The radius is clamped to half the thumb here, not left to the
	// renderers: the Metal path forwards an oversized radius where the
	// soft and web paths clamp it, so an over-round thumb would draw
	// differently per backend (#1594 review).
	colorThumbBorder := colorOr(cfg.ColorThumbBorder, cfg.Colors.Border)
	sizeBorderThumb := cfg.SizeBorderThumb.Or(sizeBorder)
	radiusThumb := f32Min(cfg.RadiusThumb.Or(cfg.ThumbSize/2), cfg.ThumbSize/2)
	if cfg.Max == 0 && cfg.Min == 0 {
		cfg.Max = 100
	}
	if cfg.Step == 0 {
		cfg.Step = 1
	}

	if cfg.Min >= cfg.Max {
		log.Printf("slider: min (%f) >= max (%f); adjusting",
			cfg.Min, cfg.Max)
		cfg.Max = cfg.Min + 1
	}

	wrapperWidth := cfg.Size
	wrapperHeight := f32Max(cfg.Size, cfg.ThumbSize)
	trackWidth := float32(0)
	trackHeight := cfg.Size

	if cfg.Vertical {
		wrapperWidth = f32Max(cfg.Size, cfg.ThumbSize)
		wrapperHeight = cfg.Size
		trackWidth = cfg.Size
		trackHeight = 0
	}
	if cfg.Width > 0 {
		wrapperWidth = cfg.Width
	}
	if cfg.Height > 0 {
		wrapperHeight = cfg.Height
	}

	sliderID := cfg.ID
	onChange := cfg.OnChange
	value := cfg.Value
	minVal := cfg.Min
	maxVal := cfg.Max
	step := cfg.Step
	vertical := cfg.Vertical
	roundValue := cfg.RoundValue
	// Resolved at generation time and captured by value: the key
	// handler reports a refused move, which dispatch never sees
	// because nothing was activated (issue #468).
	rejectCue := resolveSoundCue(
		guiTheme.Sounds.Error, SoundNone, cfg.SoundDisabled)
	// The focus ring lands on the thumb (#1577). Captured here, like
	// every theme read in this factory: the amend runs under the frame
	// lock, where guiTheme may have left a Themed scope
	// (focusRingAmend captures it the same way).
	ring := guiTheme.focusRing
	size := cfg.Size
	szBorder := sizeBorder
	thumbSize := cfg.ThumbSize
	colors := cfg.Colors
	disabled := cfg.Disabled
	// A local, not cfg.ColorLeft, in the AmendLayout closure: capturing
	// cfg moves the whole SliderCfg to the heap on every call.
	colorLeft := cfg.ColorLeft

	trackSizing := FillFixed
	if cfg.Vertical {
		trackSizing = FixedFill
	}

	trackAxis := axisLeftToRight
	if cfg.Vertical {
		trackAxis = axisTopToBottom
	}

	wrapperAxis := axisLeftToRight
	if cfg.Vertical {
		wrapperAxis = axisTopToBottom
	}

	cfg.A11YLabel = a11yProseLabel(cfg.A11YLabel, cfg.Label)
	if cfg.Look != nil {
		look := sliderLookView{
			cfg: cfg, width: wrapperWidth, height: wrapperHeight,
			axis: wrapperAxis, rejectCue: rejectCue,
		}
		return labelledField(cfg.Label, TextStyle{}, HAlignLeft, cfg.Sizing, look)
	}
	field := container(ContainerCfg{
		ID:        cfg.ID,
		Focusable: !cfg.FocusDisabled,
		A11YRole:  AccessRoleSlider,
		a11Y: &accessInfo{
			Label:       a11yLabel(cfg.A11YLabel, cfg.ID),
			Description: cfg.A11YDescription,
			ValueNum:    cfg.Value,
			ValueMin:    cfg.Min,
			ValueMax:    cfg.Max,
		},
		Width:     wrapperWidth,
		Height:    wrapperHeight,
		Disabled:  cfg.Disabled,
		Invisible: cfg.Invisible,
		Padding:   NoPadding,
		Sizing:    cfg.Sizing,
		HAlign:    HAlignCenter,
		VAlign:    VAlignMiddle,
		axis:      wrapperAxis,
		// A touch pan along the track drags, also in a page that
		// scrolls on that axis (#1226).
		touchDragAxis: sliderDragAxis(vertical),
		OnClick: sliderPressHandler(sliderID, onChange, value,
			minVal, maxVal, vertical, roundValue, sliderLookSlots{}),
		// One hook now: the ring is applied to the thumb inside
		// sliderAmendLayoutSlide (#1577), so the amendAll composition
		// the wrapper ring needed is gone.
		AmendLayout: func(ctx EventCtx) {
			sliderAmendLayoutSlide(ctx.Layout, ctx.Window,
				onChange, value, minVal, maxVal, step, size, szBorder,
				vertical, colors.Focus, colorLeft, disabled,
				ctx.Layout.Shape.idKey(), roundValue, ring)
		},
		OnHover: func(ctx EventCtx) {
			ctx.Window.SetMouseCursorPointingHand()
			if len(ctx.Layout.Children) > 0 {
				// The track border carries the hover cue; the track
				// fill stays resting. Hover comes from the set.
				ctx.Layout.Children[0].Shape.ColorBorder = colors.Hover
			}
		},
		OnKeyDown: func(ctx EventCtx) {
			sliderOnKeyDown(ctx.Event, ctx.Window,
				onChange, value, minVal, maxVal, step, roundValue,
				rejectCue)
		},
		Content: []View{
			container(ContainerCfg{
				Width:       trackWidth,
				Height:      trackHeight,
				Sizing:      trackSizing,
				Color:       colors.Base,
				ColorBorder: colors.Border,
				SizeBorder:  BorderPx(sizeBorder),
				Radius:      RadiusPx(radiusBorder),
				Padding:     NoPadding,
				axis:        trackAxis,
				Content: []View{
					Rectangle(RectangleCfg{
						Sizing:      FillFill,
						Color:       cfg.ColorLeft,
						ColorBorder: cfg.ColorLeft,
					}),
					// A rounded rect, not a Circle: the default radius
					// (half the thumb) renders the circle the thumb has
					// always drawn, and a set RadiusThumb can now square
					// its corners (#1577).
					container(ContainerCfg{
						Sizing:      FixedFixed,
						Width:       cfg.ThumbSize,
						Height:      cfg.ThumbSize,
						Color:       cfg.ColorThumb,
						ColorBorder: colorThumbBorder,
						SizeBorder:  BorderPx(sizeBorderThumb),
						Radius:      RadiusPx(radiusThumb),
						Padding:     NoPadding,
						AmendLayout: func(ctx EventCtx) {
							sliderAmendLayoutThumb(
								ctx.Layout, ctx.Window, value,
								minVal, maxVal, thumbSize,
								vertical)
						},
					}),
				},
			}),
		},
	})
	return labelledField(cfg.Label, TextStyle{}, HAlignLeft, cfg.Sizing, field)
}

// sliderDragAxis is the axis a slider's handle moves along.
func sliderDragAxis(vertical bool) ScrollbarOrientation {
	if vertical {
		return ScrollbarVertical
	}
	return ScrollbarHorizontal
}

// sliderPressHandler sets the value under a press and starts the drag.
// The stock slider and a Look share it; slots is zero for the stock one.
func sliderPressHandler(
	sliderID string,
	onChange func(float32, EventCtx),
	value, minVal, maxVal float32,
	vertical, roundValue bool, slots sliderLookSlots,
) func(EventCtx) {
	return func(ctx EventCtx) {
		// Press state is keyed by the wrapper's effective ID — the
		// same key sliderAmendLayoutSlide reads off the shape. The
		// captured sliderID is only a leaf: Slider builds its tree
		// with no Window in hand.
		pressID := ctx.Layout.Shape.idKey()
		ps := StateMap[string, bool](ctx.Window, nsSliderPress, capModerate)
		ps.Set(pressID, true)
		ev := *ctx.Event
		ev.MouseX = ctx.Event.MouseX + ctx.Layout.Shape.X
		ev.MouseY = ctx.Event.MouseY + ctx.Layout.Shape.Y
		sliderMouseMove(ctx.Layout, &ev, ctx.Window,
			sliderID, onChange, value,
			minVal, maxVal, vertical, roundValue, slots)
		ctx.Window.MouseLock(MouseLockCfg{
			MouseMove: func(ctx EventCtx) {
				sliderMouseMove(ctx.Layout, ctx.Event, ctx.Window,
					sliderID, onChange, value,
					minVal, maxVal, vertical, roundValue, slots)
			},
			MouseUp: func(ctx EventCtx) {
				ps := StateMap[string, bool](ctx.Window, nsSliderPress, capModerate)
				ps.Set(pressID, false)
				ctx.Window.MouseUnlock()
			},
			Cancel: func(w *Window) {
				// Clear the pressed look; the value keeps
				// whatever the last move set, as on release.
				ps := StateMap[string, bool](w, nsSliderPress, capModerate)
				ps.Set(pressID, false)
			},
		})
		// A press on the track sets the value and starts a drag.
		// Consume it: a slider nested in a focusable container (the
		// color picker's alpha slider inside "picker") would
		// otherwise hand that container the focus once spec §4.3b
		// removes the pre-mark.
		ctx.Consume()
	}
}

// layoutShift moves a shape and its whole subtree, so a part's children
// stay where they were drawn inside it.
func layoutShift(layout *Layout, dx, dy float32) {
	layoutShiftDepth(layout, dx, dy, 0)
}

func layoutShiftDepth(layout *Layout, dx, dy float32, depth int) {
	if overMaxDepth(depth) || (dx == 0 && dy == 0) {
		return
	}
	layout.Shape.X += dx
	layout.Shape.Y += dy
	for i := range layout.Children {
		layoutShiftDepth(&layout.Children[i], dx, dy, depth+1)
	}
}

// sliderAmendLayoutSlide wires the wheel handler on the wrapper, sizes
// the filled side of the track, and paints the interaction states on
// the thumb: the focus ring (#1577 — on the thumb, not the wrapper, so
// the glow follows the handle the arrows move), the accent fill on
// focus, and the pressed color during a drag.
func sliderAmendLayoutSlide(
	layout *Layout, w *Window,
	onChange func(float32, EventCtx),
	value, minVal, maxVal, step, size, sizeBorder float32,
	vertical bool, colorFocus, colorLeft Color,
	disabled bool, focusID string, roundValue bool,
	ring *BoxShadow,
) {
	if layout.Shape.events == nil {
		layout.Shape.events = &eventHandlers{}
	}
	layout.Shape.events.OnMouseScroll = func(ctx EventCtx) {
		sliderOnMouseScroll(ctx.Event, ctx.Window, onChange,
			ctx.Layout.Shape.idKey(),
			value, minVal, maxVal, step, roundValue)
	}

	if len(layout.Children) == 0 {
		return
	}
	track := &layout.Children[0]
	if len(track.Children) < 2 {
		return
	}
	leftBar := &track.Children[0]
	thumb := &track.Children[1]

	clamped := f32Clamp(value, minVal, maxVal)
	percent := (clamped - minVal) / (maxVal - minVal)

	if vertical {
		h := track.Shape.Height
		y := f32Min(h*percent, h)
		leftBar.Shape.Height = y
		leftBar.Shape.Width = size - sizeBorder*2
	} else {
		wd := track.Shape.Width
		x := f32Min(wd*percent, wd)
		leftBar.Shape.Width = x
		leftBar.Shape.Height = size - sizeBorder*2
	}

	if disabled {
		return
	}
	if w != nil {
		focused := w.IsFocus(focusID)
		// Before the pressed branch, so a held drag keeps the ring as
		// the wrapper ring it replaced did. applyFocusRingShadow is
		// inert under a theme with no ring and never displaces a
		// shadow a shape already owns.
		//
		// The thumb's arranged flag, not the captured cfg.Disabled:
		// a disabled ancestor stamps the shape after generation, and
		// layoutDisables runs before this hook, so a slider disabled
		// only by inheritance draws no ring on the frame it loses
		// focus in (#1594 review). The old wrapper hook read the
		// same flag (focusRingAmendRing).
		if focused && !thumb.Shape.Disabled {
			applyFocusRingShadow(thumb.Shape, w, ring)
		}
		ps := StateMapRead[string, bool](w, nsSliderPress)
		if ps != nil {
			if pressed, ok := ps.Get(layout.Shape.idKey()); ok && pressed {
				thumb.Shape.Color = colorLeft
				return
			}
		}
		if focused && !thumb.Shape.Disabled {
			thumb.Shape.Color = colorFocus
		}
	}
}

func sliderAmendLayoutThumb(
	layout *Layout, _ *Window,
	value, minVal, maxVal, thumbSize float32, vertical bool,
) {
	if layout.Parent == nil {
		return
	}
	clamped := f32Clamp(value, minVal, maxVal)
	percent := (clamped - minVal) / (maxVal - minVal)
	radius := thumbSize / 2

	if vertical {
		h := layout.Parent.Shape.Height
		y := f32Min(h*percent, h)
		layout.Shape.Y = layout.Parent.Shape.Y + y - radius
		layout.Shape.X = layout.Parent.Shape.X +
			layout.Parent.Shape.Width/2 - radius
	} else {
		wd := layout.Parent.Shape.Width
		x := f32Min(wd*percent, wd)
		layout.Shape.X = layout.Parent.Shape.X + x - radius
		layout.Shape.Y = layout.Parent.Shape.Y +
			layout.Parent.Shape.Height/2 - radius
	}
}

func sliderMouseMove(
	layout *Layout, e *Event, w *Window,
	sliderID string,
	onChange func(float32, EventCtx),
	curValue, minVal, maxVal float32,
	vertical, roundValue bool, slots sliderLookSlots,
) {
	if onChange == nil {
		return
	}
	sl, ok := layout.FindLayout(func(n Layout) bool {
		return n.Shape.ID == sliderID
	})
	if !ok {
		return
	}
	w.SetMouseCursorPointingHand()
	shape := sl.Shape
	if slots.on {
		// A Look maps the press over the span the handle center travels,
		// so a press on the handle's rest position at either end is the
		// bound, as the handle is drawn.
		start, length := sliderLookSpan(sl, slots, vertical)
		pos := e.MouseX
		if vertical {
			pos = e.MouseY
		}
		pct := float32(0)
		if length > 0 {
			pct = f32Clamp((pos-start)/length, 0, 1)
		}
		v := minVal + (maxVal-minVal)*pct
		if roundValue {
			v = float32(math.Round(float64(v)))
		}
		if v != curValue {
			onChange(v, EventCtx{nil, e, w})
		}
		return
	}
	if vertical {
		h := shape.Height
		pct := f32Clamp((e.MouseY-shape.Y)/h, 0, 1)
		val := minVal + (maxVal-minVal)*pct
		v := f32Clamp(val, minVal, maxVal)
		if roundValue {
			v = float32(math.Round(float64(v)))
		}
		if v != curValue {
			onChange(v, EventCtx{nil, e, w})
		}
	} else {
		wd := shape.Width
		pct := f32Clamp((e.MouseX-shape.X)/wd, 0, 1)
		val := minVal + (maxVal-minVal)*pct
		v := f32Clamp(val, minVal, maxVal)
		if roundValue {
			v = float32(math.Round(float64(v)))
		}
		if v != curValue {
			onChange(v, EventCtx{nil, e, w})
		}
	}
}

// sliderOnKeyDown moves the value by one step, or to a bound.
//
// rejectCue sounds when the key was understood but the value could not
// move — an arrow already at Min or Max. Movement itself is silent by
// decision: a held arrow key would machine-gun the cue (issue #468).
func sliderOnKeyDown(
	e *Event, w *Window,
	onChange func(float32, EventCtx),
	curValue, minVal, maxVal, step float32, roundValue bool,
	rejectCue SoundCue,
) {
	if onChange == nil || e.Modifiers != ModNone {
		return
	}
	v := curValue
	switch e.KeyCode {
	case KeyHome:
		v = minVal
	case KeyEnd:
		v = maxVal
	case KeyLeft, KeyDown:
		v = f32Clamp(v-step, minVal, maxVal)
	case KeyRight, KeyUp:
		v = f32Clamp(v+step, minVal, maxVal)
	default:
		return
	}
	e.IsHandled = true
	if roundValue {
		v = float32(math.Round(float64(v)))
	}
	if v != curValue {
		onChange(v, EventCtx{nil, e, w})
		return
	}
	playSoundCue(rejectCue, w)
}

// applySliderDefaults fills zero-value color fields from the theme.
func applySliderDefaults(cfg *SliderCfg) {
	d := &defaultSliderStyle
	cfg.Colors = cfg.Colors.resolved(cfg.Color, d.Colors)
	if !cfg.ColorThumb.IsSet() {
		cfg.ColorThumb = d.colorThumb
	}
	if !cfg.ColorLeft.IsSet() {
		cfg.ColorLeft = d.colorLeft
	}
}

func sliderOnMouseScroll(
	e *Event, w *Window,
	onChange func(float32, EventCtx), id string,
	curValue, minVal, maxVal, step float32, roundValue bool,
) {
	// A zero or non-finite delta (horizontal-only or phase event) is
	// not acted on, so it is not marked handled either.
	if e.ScrollY == 0 || !f32IsFinite(e.ScrollY) {
		return
	}
	e.IsHandled = true
	if onChange == nil || e.Modifiers != ModNone {
		return
	}
	// A discrete wheel moves one Step per event, in the sign of
	// ScrollY: its size means nothing here. A precise source (trackpad,
	// smooth-scroll mouse, momentum) sends many small events per
	// gesture, so those add up until one notch is reached, then move
	// one Step. NumericInput steps by sign only.
	if e.ScrollPrecise && !wheelAccumulate(w, wheelKey{id: id}, e.ScrollY) {
		return
	}
	var v float32
	switch {
	case e.ScrollY > 0:
		v = f32Clamp(curValue+step, minVal, maxVal)
	case e.ScrollY < 0:
		v = f32Clamp(curValue-step, minVal, maxVal)
	default:
		return
	}
	if roundValue {
		v = float32(math.Round(float64(v)))
	}
	if v != curValue {
		onChange(v, EventCtx{nil, e, w})
	}
}
