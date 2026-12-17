package gui

// view_slider_look.go — the SliderCfg.Look hook (#664,
// docs/specs/slider-look-hook.md).
//
// The stock slider is built in view_slider.go; this file holds only
// the machinery a Look needs: the deferred view that calls the hook,
// the part slots it fills, and the post-arrange pass that places the
// Fill and Handle on the track.

// sliderLookSlots records which children of a Look slider hold which
// part. A nil part is left out, so the indexes vary; -1 is absent. The
// zero value, on false, is the stock slider.
type sliderLookSlots struct {
	on                  bool
	track, fill, handle int
}

// part returns the child in slot i, or nil when the slot is absent or the
// tree does not have that child.
func (s sliderLookSlots) part(layout *Layout, i int) *Layout {
	if i < 0 || i >= len(layout.Children) {
		return nil
	}
	return &layout.Children[i]
}

// sliderLookView defers a Look to layout generation, where the effective
// ID, and so the interaction state, can be read. Slider has computed the
// defaults and the wrapper size before this runs.
type sliderLookView struct {
	cfg           SliderCfg
	width, height float32
	axis          Axis
	rejectCue     SoundCue
}

func (v sliderLookView) GenerateLayout(w *Window) Layout {
	cfg := v.cfg
	pct := (f32Clamp(cfg.Value, cfg.Min, cfg.Max) - cfg.Min) / (cfg.Max - cfg.Min)
	parts := cfg.Look(SliderLookState{
		InteractionState: w.interactionState(w.EffID(cfg.ID)),
		Pct:              pct,
	})

	slots := sliderLookSlots{on: true, track: -1, fill: -1, handle: -1}
	content := make([]View, 0, 3)
	if parts.Track != nil {
		slots.track = len(content)
		content = append(content, parts.Track)
	}
	if parts.Fill != nil {
		slots.fill = len(content)
		content = append(content, parts.Fill)
	}
	if parts.Handle != nil {
		slots.handle = len(content)
		content = append(content, parts.Handle)
	}

	onChange := cfg.OnChange
	value, minVal, maxVal := cfg.Value, cfg.Min, cfg.Max
	step, roundValue, vertical := cfg.Step, cfg.RoundValue, cfg.Vertical
	rejectCue := v.rejectCue
	field := container(ContainerCfg{
		ID:        cfg.ID,
		Focusable: !cfg.FocusDisabled,
		A11YRole:  AccessRoleSlider,
		a11Y: w.allocAccessInfo(accessInfo{
			Label:       a11yLabel(cfg.A11YLabel, cfg.ID),
			Description: cfg.A11YDescription,
			ValueNum:    cfg.Value,
			ValueMin:    cfg.Min,
			ValueMax:    cfg.Max,
		}),
		Width:      v.width,
		Height:     v.height,
		Disabled:   cfg.Disabled,
		Invisible:  cfg.Invisible,
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Sizing:     cfg.Sizing,
		HAlign:     HAlignCenter,
		VAlign:     VAlignMiddle,
		axis:       v.axis,
		// As on the stock slider (#1226).
		touchDragAxis: sliderDragAxis(vertical),
		OnClick: sliderPressHandler(onChange, value,
			minVal, maxVal, vertical, roundValue, slots),
		AmendLayout: func(ctx EventCtx) {
			sliderAmendLayoutLook(ctx.Layout, slots, pct, vertical)
		},
		OnHover: func(ctx EventCtx) {
			ctx.Window.SetMouseCursorPointingHand()
		},
		OnKeyDown: func(ctx EventCtx) {
			sliderOnKeyDown(ctx.Event, ctx.Window,
				onChange, value, minVal, maxVal, step, roundValue,
				rejectCue)
		},
		OnMouseScroll: func(ctx EventCtx) {
			sliderOnMouseScroll(ctx.Event, ctx.Window, onChange,
				ctx.Layout.Shape.idKey(),
				value, minVal, maxVal, step, roundValue)
		},
		Content: content,
	})
	layout := generateViewLayout(field, w)
	// Fill and Handle leave the flow here, after generation, because a
	// View has no field for it. Sizing runs later, in arrange, so the
	// track is sized as if they were not there.
	if c := slots.part(&layout, slots.fill); c != nil {
		c.Shape.outOfFlow = true
	}
	if c := slots.part(&layout, slots.handle); c != nil {
		c.Shape.outOfFlow = true
	}
	return layout
}

// sliderLookBar returns the layout a Look slider's span, handle center
// and fill are measured against: the track part, or the slider itself
// without one. One helper, so the span and the drawing cannot disagree
// on which bar they read.
func sliderLookBar(layout *Layout, slots sliderLookSlots) *Layout {
	if t := slots.part(layout, slots.track); t != nil {
		return t
	}
	return layout
}

// sliderLookSpan returns where the handle center travels along the main
// axis: the track, or the whole slider without one, inset by half the
// handle at each end.
func sliderLookSpan(layout *Layout, slots sliderLookSlots, vertical bool) (start, length float32) {
	bar := sliderLookBar(layout, slots)
	half := float32(0)
	if h := slots.part(layout, slots.handle); h != nil {
		half = h.Shape.Width / 2
		if vertical {
			half = h.Shape.Height / 2
		}
	}
	return sliderSpan(bar.Shape, half, vertical)
}

// sliderAmendLayoutLook places Fill and Handle on the arranged track. It
// runs after the parts' own AmendLayout (layoutAmend is post-order) and
// before clips are computed, so moved parts get clips for where they
// end up.
func sliderAmendLayoutLook(layout *Layout, slots sliderLookSlots, pct float32, vertical bool) {
	bar := sliderLookBar(layout, slots)
	start, length := sliderLookSpan(layout, slots, vertical)
	center := sliderSpanCenter(start, length, pct)
	// Cross-axis center of the track: both parts sit on it.
	crossMid := bar.Shape.Y + bar.Shape.Height/2
	if vertical {
		crossMid = bar.Shape.X + bar.Shape.Width/2
	}

	if f := slots.part(layout, slots.fill); f != nil {
		if vertical {
			layoutShift(f, crossMid-f.Shape.Width/2-f.Shape.X, bar.Shape.Y-f.Shape.Y)
			f.Shape.Height = f32Max(center-bar.Shape.Y, 0)
		} else {
			layoutShift(f, bar.Shape.X-f.Shape.X, crossMid-f.Shape.Height/2-f.Shape.Y)
			f.Shape.Width = f32Max(center-bar.Shape.X, 0)
		}
	}
	if h := slots.part(layout, slots.handle); h != nil {
		if vertical {
			layoutShift(h, crossMid-h.Shape.Width/2-h.Shape.X, center-h.Shape.Height/2-h.Shape.Y)
		} else {
			layoutShift(h, center-h.Shape.Width/2-h.Shape.X, crossMid-h.Shape.Height/2-h.Shape.Y)
		}
	}
}
