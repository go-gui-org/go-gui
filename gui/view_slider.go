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
	Label string
	// OnChange runs with the new value on each pointer move of a drag,
	// on a click on the track, on an arrow, Home or End key, and on a
	// mouse wheel step. The slider keeps no value: set Value from it, or
	// the thumb snaps back. Without OnChange the slider ignores input.
	// The EventCtx has no Layout.
	OnChange func(float32, EventCtx)
	ID       string `gui:"auto"`

	// Accessibility
	A11YCfg
	// Padding insets the track inside the control. Unset takes the theme
	// default.
	Padding Padding
	// SizeBorder is the track's border width. Unset takes the theme
	// default.
	SizeBorder Border
	// Radius rounds the track. Unset takes the theme default.
	Radius Radius
	// RadiusBorder overrides the track border radius. Unset falls
	// back to the theme.
	// exportaudit:keep — caller-facing config (issue #372)
	RadiusBorder Radius
	// Value is the current value. The app owns it. It is clamped to
	// Min..Max for drawing.
	Value float32
	// Min and Max are the range. With both 0 the range is 0 to 100. A
	// Max not above Min is logged and set to Min+1.
	Min float32
	Max float32
	// Step is how far an arrow key or a wheel notch moves the value. 0 is
	// 1. A drag and a click are not snapped to it: they give any value in
	// the range, or whole numbers with RoundValue.
	Step float32
	// Width and Height set the control's size on that axis. Unset takes
	// Size and ThumbSize for the cross axis and the parent's space (or
	// Sizing) for the length.
	Width  float32
	Height float32
	// Size is the track thickness. 0 takes the theme default.
	Size float32 // ergonomics-audit:opt-plain — a zero-size slider is meaningless; 0 falls back to the theme
	// ThumbSize is the width and height of the thumb. 0 takes the theme
	// default. The thumb stays inside the slider: its center travels the
	// track less half a thumb at each end, and a press maps to a value
	// over the same span. A track not longer than the thumb cannot hold
	// it: the thumb sits at the track's start and overhangs the far end.
	ThumbSize float32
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
	// Sizing is the control's size mode.
	Sizing Sizing
	// RoundValue rounds the value to whole numbers, for a drag, a click
	// and the keys. Off by default.
	// exportaudit:keep — caller-facing config (issue #372)
	RoundValue bool
	// Vertical renders the slider top-to-bottom instead of
	// left-to-right.
	// exportaudit:keep — caller-facing config (issue #372)
	Vertical bool
	// Disabled stops all input.
	Disabled bool
	// Invisible drops the slider: it takes no space and draws nothing.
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
		OnClick: sliderPressHandler(onChange, value,
			minVal, maxVal, vertical, roundValue, sliderLookSlots{}),
		// One hook now: the ring is applied to the thumb inside
		// sliderAmendLayoutSlide (#1577), so the amendAll composition
		// the wrapper ring needed is gone.
		AmendLayout: func(ctx EventCtx) {
			sliderAmendLayoutSlide(ctx.Layout, ctx.Window,
				onChange, value, minVal, maxVal, step, size, szBorder,
				thumbSize, vertical, colors.Focus, colorLeft, disabled,
				roundValue, ring)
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
	onChange func(float32, EventCtx),
	value, minVal, maxVal float32,
	vertical, roundValue bool, slots sliderLookSlots,
) func(EventCtx) {
	return func(ctx EventCtx) {
		// The wrapper's effective ID, read off the shape because Slider
		// builds its tree with no Window in hand. It keys the press
		// state, as sliderAmendLayoutSlide reads it, and finds this
		// slider again during the drag.
		pressID := ctx.Layout.Shape.idKey()
		ps := StateMap[string, bool](ctx.Window, nsSliderPress, capModerate)
		ps.Set(pressID, true)
		ev := *ctx.Event
		ev.MouseX = ctx.Event.MouseX + ctx.Layout.Shape.X
		ev.MouseY = ctx.Event.MouseY + ctx.Layout.Shape.Y
		// The last value this press reported. The drag keeps these
		// handlers until release, so value stays the one at the press;
		// compared with that, a drag back to it would report nothing.
		last := sliderMouseMove(ctx.Layout, &ev, ctx.Window,
			pressID, onChange, value,
			minVal, maxVal, vertical, roundValue, slots)
		ctx.Window.MouseLock(MouseLockCfg{
			MouseMove: func(ctx EventCtx) {
				last = sliderMouseMove(ctx.Layout, ctx.Event, ctx.Window,
					pressID, onChange, last,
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

// sliderStockTree returns the track and thumb of a stock slider tree:
// wrapper -> track -> [fill, thumb]. Either is nil when the tree does
// not have them. The draw path and the press path read the tree through
// this one probe, so a change to the stock tree's shape cannot move one
// and leave the other behind — a wrong draw shows, while a press that
// misses the tree silently falls back to a whole-slider span.
func sliderStockTree(sl *Layout) (track, thumb *Layout) {
	if sl == nil || len(sl.Children) == 0 {
		return nil, nil
	}
	track = &sl.Children[0]
	if len(track.Children) < 2 {
		return nil, nil
	}
	return track, &track.Children[1]
}

// sliderAmendLayoutSlide wires the wheel handler on the wrapper, sizes
// the filled side of the track, and paints the interaction states on
// the thumb: the focus ring (#1577 — on the thumb, not the wrapper, so
// the glow follows the handle the arrows move), the accent fill on
// focus, and the pressed color during a drag.
func sliderAmendLayoutSlide(
	layout *Layout, w *Window,
	onChange func(float32, EventCtx),
	value, minVal, maxVal, step, size, sizeBorder, thumbSize float32,
	vertical bool, colorFocus, colorLeft Color,
	disabled bool, roundValue bool,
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

	track, thumb := sliderStockTree(layout)
	if track == nil {
		return
	}
	leftBar := &track.Children[0]

	// The fill runs from the inner edge of the track border to the thumb
	// center. Its start is set here, not left to arrange: a right-to-left
	// row puts its first child at the right, but the value always runs
	// from the left.
	center := sliderThumbCenter(track.Shape, value, minVal, maxVal,
		thumbSize, vertical)
	if vertical {
		leftBar.Shape.Y = track.Shape.Y + sizeBorder
		leftBar.Shape.Height = f32Max(center-leftBar.Shape.Y, 0)
		leftBar.Shape.Width = size - sizeBorder*2
	} else {
		leftBar.Shape.X = track.Shape.X + sizeBorder
		leftBar.Shape.Width = f32Max(center-leftBar.Shape.X, 0)
		leftBar.Shape.Height = size - sizeBorder*2
	}

	if disabled {
		return
	}
	if w != nil {
		focused := w.focusCue(layout.Shape.idKey())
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

// sliderSpan returns the span a handle center travels along bar on the
// main axis: the bar inset by half a handle at each end, so the handle
// stays inside it. length is negative when the bar is shorter than the
// handle. The stock slider and a Look share it.
func sliderSpan(bar *Shape, half float32, vertical bool) (start, length float32) {
	start, length = bar.X, bar.Width
	if vertical {
		start, length = bar.Y, bar.Height
	}
	return start + half, length - 2*half
}

// sliderSpanCenter maps pct onto the span sliderSpan returned: where a
// handle's center sits at pct of the range. A span with no travel pins
// the center at its start. The stock slider and a Look share it, so the
// two cannot drift on where a handle sits.
func sliderSpanCenter(start, length, pct float32) float32 {
	return start + f32Max(length, 0)*pct
}

// sliderThumbCenter returns where the stock thumb's center sits on the
// main axis, in window coordinates. The thumb and the fill both read it,
// so the fill always ends at the thumb center.
func sliderThumbCenter(
	track *Shape, value, minVal, maxVal, thumbSize float32, vertical bool,
) float32 {
	pct := (f32Clamp(value, minVal, maxVal) - minVal) / (maxVal - minVal)
	start, length := sliderSpan(track, thumbSize/2, vertical)
	return sliderSpanCenter(start, length, pct)
}

// sliderAmendLayoutThumb centers the thumb on the value along the track,
// and on the track across it.
func sliderAmendLayoutThumb(
	layout *Layout, _ *Window,
	value, minVal, maxVal, thumbSize float32, vertical bool,
) {
	if layout.Parent == nil {
		return
	}
	track := layout.Parent.Shape
	radius := thumbSize / 2
	center := sliderThumbCenter(track, value, minVal, maxVal, thumbSize, vertical)
	if vertical {
		layout.Shape.Y = center - radius
		layout.Shape.X = track.X + track.Width/2 - radius
	} else {
		layout.Shape.X = center - radius
		layout.Shape.Y = track.Y + track.Height/2 - radius
	}
}

// sliderPressSpan returns the span a press maps over: the span the
// handle center travels, so a press on the handle where it is drawn gives
// the value it is drawn for. A track no longer than the handle leaves no
// travel; the whole slider is used then, so every value stays reachable
// and the mapping does not divide by zero (trackFraction does the same).
func sliderPressSpan(sl *Layout, slots sliderLookSlots, vertical bool) (start, length float32) {
	if slots.on {
		start, length = sliderLookSpan(sl, slots, vertical)
	} else if track, thumb := sliderStockTree(sl); track != nil {
		// The thumb is square, so its width is its length on either
		// axis.
		start, length = sliderSpan(track.Shape,
			thumb.Shape.Width/2, vertical)
	}
	if length <= 0 {
		return sliderSpan(sl.Shape, 0, vertical)
	}
	return start, length
}

// sliderMouseMove reports the value under the pointer when it differs
// from curValue, and returns the value the slider then has. effID is the
// slider's effective ID: a drag searches from the window root, where the
// leaf alone can also name a slider in another scope.
func sliderMouseMove(
	layout *Layout, e *Event, w *Window,
	effID string,
	onChange func(float32, EventCtx),
	curValue, minVal, maxVal float32,
	vertical, roundValue bool, slots sliderLookSlots,
) float32 {
	if onChange == nil {
		return curValue
	}
	sl, ok := layout.FindLayout(func(n Layout) bool {
		return n.Shape.idKey() == effID
	})
	if !ok {
		return curValue
	}
	w.SetMouseCursorPointingHand()
	start, length := sliderPressSpan(sl, slots, vertical)
	if length <= 0 {
		// A slider with no size, as when its parent collapses during a
		// drag: no position means a value, so the value stays.
		return curValue
	}
	pos := e.MouseX
	if vertical {
		pos = e.MouseY
	}
	v := minVal + (maxVal-minVal)*f32Clamp((pos-start)/length, 0, 1)
	if roundValue {
		v = float32(math.Round(float64(v)))
	}
	if v != curValue {
		onChange(v, EventCtx{nil, e, w})
	}
	return v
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
