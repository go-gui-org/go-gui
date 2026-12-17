package gui

import (
	"math"
	"testing"
)

func TestSliderDefaultLayout(t *testing.T) {
	t.Parallel()
	v := Slider(SliderCfg{
		ID:       "rs",
		Value:    50,
		OnChange: func(_ float32, ctx EventCtx) {},
	})
	layout := generateViewLayout(v, &Window{})
	// Wrapper container with 1 child (track)
	if len(layout.Children) != 1 {
		t.Fatalf("children: got %d, want 1", len(layout.Children))
	}
	track := layout.Children[0]
	// Track has fill bar + thumb
	if len(track.Children) != 2 {
		t.Fatalf("track children: got %d, want 2",
			len(track.Children))
	}
}

func TestSliderA11Y(t *testing.T) {
	t.Parallel()
	v := Slider(SliderCfg{
		ID:       "rs",
		Value:    30,
		Min:      0,
		Max:      100,
		OnChange: func(_ float32, ctx EventCtx) {},
	})
	layout := generateViewLayout(v, &Window{})
	if layout.Shape.A11YRole != AccessRoleSlider {
		t.Errorf("role = %d, want Slider", layout.Shape.A11YRole)
	}
	a := layout.Shape.a11Y
	if a == nil {
		t.Fatal("a11y should be set")
	}
	if a.ValueNum != 30 {
		t.Errorf("value_num = %f, want 30", a.ValueNum)
	}
	if a.ValueMin != 0 || a.ValueMax != 100 {
		t.Errorf("range = %f-%f, want 0-100",
			a.ValueMin, a.ValueMax)
	}
}

func TestSliderMinMaxValidation(t *testing.T) {
	t.Parallel()
	v := Slider(SliderCfg{
		ID:       "rs",
		Min:      50,
		Max:      50, // invalid: min >= max
		OnChange: func(_ float32, ctx EventCtx) {},
	})
	layout := generateViewLayout(v, &Window{})
	// Should auto-adjust max to min+1
	if layout.Shape.a11Y.ValueMax != 51 {
		t.Errorf("adjusted max = %f, want 51",
			layout.Shape.a11Y.ValueMax)
	}
}

func TestSliderKeyDown(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		key  KeyCode
		want float32
	}{
		{"home", KeyHome, 0},
		{"end", KeyEnd, 100},
		{"right", KeyRight, 51},
		{"left", KeyLeft, 49},
		{"up", KeyUp, 51},
		{"down", KeyDown, 49},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got float32
			onChange := func(v float32, ctx EventCtx) { got = v }
			e := &Event{KeyCode: tt.key}
			sliderOnKeyDown(e, &Window{},
				onChange, 50, 0, 100, 1, false, SoundNone)
			if got != tt.want {
				t.Errorf("key %d: got %f, want %f",
					tt.key, got, tt.want)
			}
		})
	}
}

func TestSliderMouseScroll(t *testing.T) {
	t.Parallel()
	var got float32
	onChange := func(v float32, ctx EventCtx) { got = v }
	e := &Event{ScrollY: 5}
	sliderOnMouseScroll(e, &Window{}, onChange, "s",
		50, 0, 100, 2, false)
	if got != 52 {
		t.Errorf("scroll: got %f, want 52", got)
	}
	if !e.IsHandled {
		t.Error("scroll should mark handled")
	}
}

func TestSliderVertical(t *testing.T) {
	t.Parallel()
	v := Slider(SliderCfg{
		ID:       "rs",
		Value:    50,
		Vertical: true,
		OnChange: func(_ float32, ctx EventCtx) {},
	})
	layout := generateViewLayout(v, &Window{})
	if layout.Shape.Axis != axisTopToBottom {
		t.Error("vertical slider should use top-to-bottom axis")
	}
}

func TestSliderRoundValue(t *testing.T) {
	t.Parallel()
	var got float32
	onChange := func(v float32, ctx EventCtx) { got = v }
	e := &Event{ScrollY: 0.1}
	sliderOnMouseScroll(e, &Window{}, onChange, "s",
		50, 0, 100, 0.7, true)
	if got != float32(math.Round(50.7)) {
		t.Errorf("rounded: got %f, want %f",
			got, float32(math.Round(50.7)))
	}
}

func TestSliderNonZeroMin(t *testing.T) {
	t.Parallel()
	// B1: percent calc with non-zero Min
	t.Run("percent", func(t *testing.T) {
		t.Parallel()
		value := float32(60)
		w := NewTestWindow(t, WindowCfg{})
		w.TestRender(stockSlider(&value, SliderCfg{Min: 10, Max: 110, Width: 200}))
		_, track, fill, thumb := stockSliderParts(t, w)
		assertSliderFill(t, false, track, fill, thumb)
		// 60 is 50% of [10,110]: at the half-way value the thumb center
		// is the middle of the track.
		if end, mid := fill.X+fill.Width, track.X+track.Width/2; !f32AreClose(end, mid) {
			t.Errorf("fill ends at %v, want the middle of the track %v", end, mid)
		}
	})
	// B2: mouse value with non-zero Min
	t.Run("mouse_value", func(t *testing.T) {
		t.Parallel()
		value := float32(10)
		w := NewTestWindow(t, WindowCfg{})
		w.TestRender(stockSlider(&value, SliderCfg{Min: 10, Max: 110, Width: 200}))
		wrap, _, _, _ := stockSliderParts(t, w)
		pressSlider(w, wrap.X+wrap.Width/2, wrap.Y+wrap.Height/2)
		// 50% of [10,110] → 60
		if value != 60 {
			t.Errorf("mouse value = %v, want 60", value)
		}
	})
}

func TestSliderKeyDownHandled(t *testing.T) {
	t.Parallel()
	onChange := func(_ float32, ctx EventCtx) {}
	// Recognized key sets IsHandled
	e := &Event{KeyCode: KeyRight}
	sliderOnKeyDown(e, &Window{},
		onChange, 50, 0, 100, 1, false, SoundNone)
	if !e.IsHandled {
		t.Error("arrow key should set IsHandled")
	}
	// Unrecognized key does not set IsHandled
	e2 := &Event{KeyCode: KeyA}
	sliderOnKeyDown(e2, &Window{},
		onChange, 50, 0, 100, 1, false, SoundNone)
	if e2.IsHandled {
		t.Error("unrecognized key should not set IsHandled")
	}
}

// A press that maps to the current value does not call OnChange.
func TestSliderVerticalMouseDedup(t *testing.T) {
	t.Parallel()
	callCount := 0
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(*Window) View {
		return Slider(SliderCfg{
			ID:         "sl",
			Value:      50,
			Vertical:   true,
			RoundValue: true,
			Height:     200,
			Sizing:     FixedFixed,
			OnChange:   func(float32, EventCtx) { callCount++ },
		})
	})
	wrap, _, _, _ := stockSliderParts(t, w)
	pressSlider(w, wrap.X+wrap.Width/2, wrap.Y+wrap.Height/2)
	if callCount != 0 {
		t.Errorf("onChange called %d times, want 0 (value unchanged)",
			callCount)
	}
	// The same press one quarter down does call it, so the press above
	// reached the slider.
	pressSlider(w, wrap.X+wrap.Width/2, wrap.Y+wrap.Height/4)
	if callCount != 1 {
		t.Errorf("onChange called %d times, want 1", callCount)
	}
}

// sliderTestLayout builds the wrapper → track → [leftBar, thumb]
// tree sliderAmendLayoutSlide navigates, with the geometry a laid-out
// slider would have.
func sliderTestLayout() Layout {
	track := Layout{
		Shape: &Shape{Width: 200, Height: 20},
		Children: []Layout{
			{Shape: &Shape{}},
			{Shape: &Shape{}},
		},
	}
	return Layout{
		Shape:    &Shape{ID: "rs", Width: 200, Height: 20},
		Children: []Layout{track},
	}
}

func TestSliderAmendLayoutSlideHorizontal(t *testing.T) {
	layout := sliderTestLayout()
	onChange := func(float32, EventCtx) {}
	sliderAmendLayoutSlide(&layout, nil,
		onChange, 50, 0, 100, 1, 20, 2, 12, false,
		RGB(255, 0, 0), RGB(0, 0, 255), false, false, nil)

	leftBar := &layout.Children[0].Children[0]
	// The thumb center is at 6 + 50% of (200-12) = 100. The fill starts
	// inside the 2 px border: 98 long. Height = size - 2*border = 16.
	if leftBar.Shape.X != 2 || leftBar.Shape.Width != 98 {
		t.Errorf("left bar x %v width %v, want 2 and 98",
			leftBar.Shape.X, leftBar.Shape.Width)
	}
	if leftBar.Shape.Height != 16 {
		t.Errorf("left bar height = %v, want 16", leftBar.Shape.Height)
	}
	// A scroll handler must have been attached.
	if layout.Shape.events == nil || layout.Shape.events.OnMouseScroll == nil {
		t.Error("slider shape should carry an OnMouseScroll handler")
	}
}

func TestSliderAmendLayoutSlideVertical(t *testing.T) {
	layout := sliderTestLayout()
	sliderAmendLayoutSlide(&layout, nil, nil,
		25, 0, 100, 1, 20, 2, 12, true,
		RGB(255, 0, 0), RGB(0, 0, 255), false, false, nil)

	leftBar := &layout.Children[0].Children[0]
	// The thumb center is at 6 + 25% of (20-12) = 8. The fill starts
	// inside the 2 px border: 6 long. Width = size - 2*border = 16.
	if leftBar.Shape.Y != 2 || leftBar.Shape.Height != 6 {
		t.Errorf("left bar y %v height %v, want 2 and 6",
			leftBar.Shape.Y, leftBar.Shape.Height)
	}
	if leftBar.Shape.Width != 16 {
		t.Errorf("left bar width = %v, want 16", leftBar.Shape.Width)
	}
}

func TestSliderAmendLayoutSlideClamps(t *testing.T) {
	layout := sliderTestLayout()
	// Value above max ends at the thumb's last center, 200-6, and not
	// past it. The fill starts 2 px in.
	sliderAmendLayoutSlide(&layout, nil, nil,
		250, 0, 100, 1, 20, 2, 12, false,
		RGB(255, 0, 0), RGB(0, 0, 255), false, false, nil)
	leftBar := &layout.Children[0].Children[0]
	if leftBar.Shape.Width != 192 {
		t.Errorf("left bar width = %v, want 192 (clamped)", leftBar.Shape.Width)
	}

	// Value below min ends at the thumb's first center, 6.
	layout2 := sliderTestLayout()
	sliderAmendLayoutSlide(&layout2, nil, nil,
		-50, 0, 100, 1, 20, 2, 12, false,
		RGB(255, 0, 0), RGB(0, 0, 255), false, false, nil)
	leftBar2 := &layout2.Children[0].Children[0]
	if leftBar2.Shape.Width != 4 {
		t.Errorf("left bar width = %v, want 4 (clamped)", leftBar2.Shape.Width)
	}
}

func TestSliderAmendLayoutSlideFocused(t *testing.T) {
	w := &Window{}
	layout := sliderTestLayout()
	sliderAmendLayoutSlide(&layout, w, nil,
		50, 0, 100, 1, 20, 2, 12, false,
		RGB(255, 0, 0), RGB(0, 0, 255), false, false, nil)

	// Not focused yet: thumb keeps its original color.
	thumb := &layout.Children[0].Children[1]
	if thumb.Shape.Color == RGB(255, 0, 0) {
		t.Error("thumb should not be focus-colored before focus")
	}

	w.SetFocus("rs")
	sliderAmendLayoutSlide(&layout, w, nil,
		50, 0, 100, 1, 20, 2, 12, false,
		RGB(255, 0, 0), RGB(0, 0, 255), false, false, nil)
	if thumb.Shape.Color != RGB(255, 0, 0) {
		t.Error("thumb should be focus-colored while focused")
	}
}

func TestSliderAmendLayoutSlidePressed(t *testing.T) {
	w := &Window{}
	layout := sliderTestLayout()
	// Press state is keyed by the shape's idKey.
	ps := StateMap[string, bool](w, nsSliderPress, capModerate)
	ps.Set(layout.Shape.idKey(), true)

	sliderAmendLayoutSlide(&layout, w, nil,
		50, 0, 100, 1, 20, 2, 12, false,
		RGB(255, 0, 0), RGB(0, 0, 255), false, false, nil)
	thumb := &layout.Children[0].Children[1]
	if thumb.Shape.Color != RGB(0, 0, 255) {
		t.Error("thumb should be press-colored while pressed")
	}
}

func TestSliderAmendLayoutSlideDisabled(t *testing.T) {
	w := &Window{}
	w.SetFocus("rs")
	layout := sliderTestLayout()
	// A non-nil ring proves the disabled guard skips it: no effects
	// record may appear on the thumb.
	ring := &BoxShadow{Color: RGB(0, 122, 255), BlurRadius: 3}
	sliderAmendLayoutSlide(&layout, w, nil,
		50, 0, 100, 1, 20, 2, 12, false,
		RGB(255, 0, 0), RGB(0, 0, 255), true, false, ring)

	thumb := &layout.Children[0].Children[1]
	if thumb.Shape.Color == RGB(255, 0, 0) {
		t.Error("disabled slider must not paint the focus color")
	}
	if thumb.Shape.fx != nil {
		t.Error("disabled slider must not draw the focus ring")
	}
}

// A held drag keeps the ring: it is applied before the pressed branch,
// matching the wrapper ring it replaced (#1577).
func TestSliderAmendLayoutSlidePressedKeepsRing(t *testing.T) {
	w := makeWindowWithScratch()
	w.SetFocus("rs")
	layout := sliderTestLayout()
	ps := StateMap[string, bool](w, nsSliderPress, capModerate)
	ps.Set(layout.Shape.idKey(), true)
	ring := &BoxShadow{Color: RGB(0, 122, 255), BlurRadius: 3}

	sliderAmendLayoutSlide(&layout, w, nil,
		50, 0, 100, 1, 20, 2, 12, false,
		RGB(255, 0, 0), RGB(0, 0, 255), false, false, ring)

	thumb := &layout.Children[0].Children[1]
	if thumb.Shape.Color != RGB(0, 0, 255) {
		t.Error("thumb should be press-colored while pressed")
	}
	if thumb.Shape.fx == nil || thumb.Shape.fx.Shadow != ring {
		t.Error("a focused drag keeps the ring on the thumb")
	}
}

func TestSliderAmendLayoutSlideDegenerate(t *testing.T) {
	// Empty and short layouts are no-ops, not panics.
	sliderAmendLayoutSlide(&Layout{Shape: &Shape{}}, nil, nil,
		50, 0, 100, 1, 20, 2, 12, false,
		RGB(255, 0, 0), RGB(0, 0, 255), false, false, nil)
	sliderAmendLayoutSlide(&Layout{
		Shape:    &Shape{},
		Children: []Layout{{Shape: &Shape{}}},
	}, nil, nil,
		50, 0, 100, 1, 20, 2, 12, false,
		RGB(255, 0, 0), RGB(0, 0, 255), false, false, nil)
}

func TestSliderAmendLayoutThumbHorizontal(t *testing.T) {
	parent := &Layout{Shape: &Shape{X: 10, Y: 5, Width: 200, Height: 20}}
	thumb := Layout{Shape: &Shape{X: 10, Y: 5}, Parent: parent}
	sliderAmendLayoutThumb(&thumb, nil, 50, 0, 100, 12, false)

	// Thumb radius = 6. Center at 6 + 50% of (200-12) = 100 →
	// x = 10+100-6 = 104, as the middle does not move with the inset;
	// y centered on the track: 5 + 10 - 6 = 9.
	if thumb.Shape.X != 104 {
		t.Errorf("thumb X = %v, want 104", thumb.Shape.X)
	}
	if thumb.Shape.Y != 9 {
		t.Errorf("thumb Y = %v, want 9", thumb.Shape.Y)
	}
}

func TestSliderAmendLayoutThumbVertical(t *testing.T) {
	parent := &Layout{Shape: &Shape{X: 10, Y: 5, Width: 200, Height: 20}}
	thumb := Layout{Shape: &Shape{X: 10, Y: 5}, Parent: parent}
	sliderAmendLayoutThumb(&thumb, nil, 50, 0, 100, 12, true)

	// Vertical: center at 6 + 50% of (20-12) = 10 → y = 5+10-6 = 9; x on
	// parent width: 10 + 100 - 6 = 104.
	if thumb.Shape.Y != 9 {
		t.Errorf("thumb Y = %v, want 9", thumb.Shape.Y)
	}
	if thumb.Shape.X != 104 {
		t.Errorf("thumb X = %v, want 104", thumb.Shape.X)
	}
}

func TestSliderAmendLayoutThumbClamped(t *testing.T) {
	parent := &Layout{Shape: &Shape{X: 0, Y: 0, Width: 100, Height: 10}}
	thumb := Layout{Shape: &Shape{X: 0, Y: 0}, Parent: parent}
	// Value above max: the thumb's far edge is on the track's far edge.
	sliderAmendLayoutThumb(&thumb, nil, 999, 0, 100, 10, false)
	if thumb.Shape.X != 90 {
		t.Errorf("thumb X = %v, want 90 (edge minus thumb size)", thumb.Shape.X)
	}

	// A track no longer than the thumb leaves its center no travel, so
	// the thumb sits at the start whatever the value (#1593).
	short := &Layout{Shape: &Shape{X: 0, Y: 0, Width: 4, Height: 40}}
	shortThumb := Layout{Shape: &Shape{X: 99, Y: 0}, Parent: short}
	sliderAmendLayoutThumb(&shortThumb, nil, 50, 0, 100, 16, false)
	if shortThumb.Shape.X != 0 {
		t.Errorf("thumb X = %v, want 0 (no travel, at the start)",
			shortThumb.Shape.X)
	}
}

func TestSliderAmendLayoutThumbNoParent(t *testing.T) {
	thumb := Layout{Shape: &Shape{}}
	sliderAmendLayoutThumb(&thumb, nil, 50, 0, 100, 12, false)
	if thumb.Shape.X != 0 || thumb.Shape.Y != 0 {
		t.Error("thumb without parent must be left untouched")
	}
}

// The wheel moves a slider by one Step per event, in the sign of ScrollY,
// on the stock slider and on a Look slider. ScrollY is lines for a wheel
// and points for a trackpad (see Event), so its size must not matter: a
// 0..1 slider with Step 0.1 must not reach an end on one wheel notch
// (#668).
func TestSliderWheelMovesByStep(t *testing.T) {
	tests := []struct {
		name    string
		look    bool
		precise bool
		scrollY float32
		round   bool
		start   float32
		step    float32
		want    float32
	}{
		{name: "wheel up", scrollY: 3, start: 0.5, step: 0.1, want: 0.6},
		{name: "wheel down", scrollY: -3, start: 0.5, step: 0.1, want: 0.4},
		{name: "trackpad points", precise: true, scrollY: 40, start: 0.5,
			step: 0.1, want: 0.6},
		{name: "clamps at max", scrollY: 3, start: 0.95, step: 0.1, want: 1},
		{name: "zero delta", scrollY: 0, start: 0.5, step: 0.1, want: 0.5},
		{name: "look slider", look: true, scrollY: -3, start: 0.5, step: 0.1,
			want: 0.4},
		{name: "default step", scrollY: 3, start: 0, step: 0, want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := tt.start
			cfg := SliderCfg{
				ID:    "vol",
				Value: value,
				Min:   0,
				Max:   1,
				Step:  tt.step,
				Width: 200,
				OnChange: func(v float32, ctx EventCtx) {
					value = v
					ctx.Consume()
				},
			}
			if tt.look {
				cfg.Look = func(SliderLookState) SliderParts {
					return SliderParts{Track: Row(ContainerCfg{ID: "track",
						Height: 6, Sizing: FillFixed, SizeBorder: NoBorder})}
				}
			}
			w := NewTestWindow(t, WindowCfg{})
			w.TestRender(func(*Window) View {
				c := cfg
				c.Value = value
				return Column(ContainerCfg{SizeBorder: NoBorder,
					Padding: PadAll(10), Content: []View{Slider(c)}})
			})
			ly, err := w.testTarget("vol")
			if err != nil {
				t.Fatal(err)
			}
			x, y, err := testHitPoint(ly, "vol")
			if err != nil {
				t.Fatal(err)
			}
			e := Event{Type: EventMouseScroll, ScrollPrecise: tt.precise,
				MouseX: x, MouseY: y, ScrollY: tt.scrollY}
			w.EventFn(&e)
			if d := value - tt.want; d > 1e-5 || d < -1e-5 {
				t.Errorf("value %v, want %v", value, tt.want)
			}
		})
	}
}

// Precise deltas add up: ten events of 0.3 lines (one notch) move one
// Step, not ten.
func TestSliderWheelPreciseAccumulates(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	steps := 0
	onChange := func(float32, EventCtx) { steps++ }
	for range 5 {
		e := &Event{ScrollY: 0.3, ScrollPrecise: true}
		sliderOnMouseScroll(e, w, onChange, "s", 50, 0, 100, 1, false)
	}
	if steps != 0 {
		t.Fatalf("after 5 events %d steps, want 0", steps)
	}
	for range 5 {
		e := &Event{ScrollY: 0.3, ScrollPrecise: true}
		sliderOnMouseScroll(e, w, onChange, "s", 50, 0, 100, 1, false)
	}
	if steps != 1 {
		t.Fatalf("after 10 events %d steps, want 1", steps)
	}
}

// A zero or non-finite delta is declined, not marked handled.
func TestSliderWheelZeroDeltaNotHandled(t *testing.T) {
	for _, dy := range []float32{0, float32(math.NaN())} {
		e := &Event{ScrollY: dy}
		sliderOnMouseScroll(e, &Window{}, func(float32, EventCtx) {},
			"s", 50, 0, 100, 1, false)
		if e.IsHandled {
			t.Errorf("dy=%v: marked handled", dy)
		}
	}
}

// sliderThumbOf walks a generated slider to its thumb shape:
// wrapper -> track -> [leftBar, thumb].
func sliderThumbOf(t *testing.T, layout Layout) (*Layout, *Layout) {
	t.Helper()
	if len(layout.Children) != 1 {
		t.Fatalf("children: got %d, want 1 (the track)", len(layout.Children))
	}
	track := &layout.Children[0]
	if len(track.Children) != 2 {
		t.Fatalf("track children: got %d, want 2 (fill, thumb)",
			len(track.Children))
	}
	return track, &track.Children[1]
}

// The thumb styling fields land on the thumb shape alone (#1577): the
// track keeps its own border, width and radius.
func TestSliderThumbStylingFields(t *testing.T) {
	t.Parallel()
	v := Slider(SliderCfg{
		ID:               "rs-style",
		ThumbSize:        20,
		ColorThumbBorder: RGB(9, 8, 7),
		SizeBorderThumb:  BorderPx(3),
		RadiusThumb:      RadiusPx(4),
		OnChange:         func(_ float32, ctx EventCtx) {},
	})
	layout := generateViewLayout(v, &Window{})
	track, thumb := sliderThumbOf(t, layout)
	if thumb.Shape.ColorBorder != RGB(9, 8, 7) {
		t.Errorf("thumb border color = %v, want RGB(9,8,7)",
			thumb.Shape.ColorBorder)
	}
	if thumb.Shape.SizeBorder != 3 {
		t.Errorf("thumb border width = %v, want 3", thumb.Shape.SizeBorder)
	}
	if thumb.Shape.Radius != 4 {
		t.Errorf("thumb radius = %v, want 4", thumb.Shape.Radius)
	}
	if track.Shape.SizeBorder == 3 {
		t.Error("track border width followed the thumb override")
	}
	if track.Shape.Radius == 4 {
		t.Error("track radius followed the thumb override")
	}
	if track.Shape.ColorBorder == RGB(9, 8, 7) {
		t.Error("track border color followed the thumb override")
	}
}

// The self-flagging zero values are honoured, not read as unset: NoBorder
// drops the thumb's edge without touching the track's, NoRadius squares
// it, and a role radius resolves against the active theme (#1577).
func TestSliderThumbStylingExplicitZerosAndRoles(t *testing.T) {
	t.Parallel()
	v := Slider(SliderCfg{
		ID:              "rs-zero",
		SizeBorderThumb: NoBorder,
		RadiusThumb:     NoRadius,
		OnChange:        func(_ float32, ctx EventCtx) {},
	})
	layout := generateViewLayout(v, &Window{})
	track, thumb := sliderThumbOf(t, layout)
	if thumb.Shape.SizeBorder != 0 {
		t.Errorf("NoBorder thumb width = %v, want 0", thumb.Shape.SizeBorder)
	}
	if track.Shape.SizeBorder == 0 {
		t.Error("track border followed the thumb's NoBorder")
	}
	if thumb.Shape.Radius != 0 {
		t.Errorf("NoRadius thumb radius = %v, want 0", thumb.Shape.Radius)
	}

	v2 := Slider(SliderCfg{
		ID:          "rs-role",
		RadiusThumb: RadiusSmall,
		OnChange:    func(_ float32, ctx EventCtx) {},
	})
	layout2 := generateViewLayout(v2, &Window{})
	_, thumb2 := sliderThumbOf(t, layout2)
	if want := guiTheme.RadiusSmall; thumb2.Shape.Radius != want {
		t.Errorf("role thumb radius = %v, want the theme's RadiusSmall (%v)",
			thumb2.Shape.Radius, want)
	}

	// An oversized radius is clamped to half the thumb, not handed to
	// the backends: Metal forwards it where soft and web clamp, so an
	// over-round thumb would vanish on one backend and not the others
	// (#1594 review).
	v3 := Slider(SliderCfg{
		ID:          "rs-over",
		ThumbSize:   20,
		RadiusThumb: RadiusPx(100),
		OnChange:    func(_ float32, ctx EventCtx) {},
	})
	layout3 := generateViewLayout(v3, &Window{})
	_, thumb3 := sliderThumbOf(t, layout3)
	if thumb3.Shape.Radius != 10 {
		t.Errorf("oversized thumb radius = %v, want half the thumb (10)",
			thumb3.Shape.Radius)
	}
}

// Unset thumb fields fall back to the slider's own values, so a caller
// that never heard of them keeps the thumb exactly as it drew before
// (#1577): the track's border color and width, and a radius of half
// the thumb — the circle the rounded rect renders at that radius.
func TestSliderThumbStylingDefaults(t *testing.T) {
	t.Parallel()
	v := Slider(SliderCfg{
		ID:        "rs-def",
		ThumbSize: 20,
		OnChange:  func(_ float32, ctx EventCtx) {},
	})
	layout := generateViewLayout(v, &Window{})
	track, thumb := sliderThumbOf(t, layout)
	if !thumb.Shape.ColorBorder.Eq(track.Shape.ColorBorder) {
		t.Errorf("default thumb border = %v, want the track's %v",
			thumb.Shape.ColorBorder, track.Shape.ColorBorder)
	}
	if thumb.Shape.SizeBorder != track.Shape.SizeBorder {
		t.Errorf("default thumb border width = %v, want the track's %v",
			thumb.Shape.SizeBorder, track.Shape.SizeBorder)
	}
	if thumb.Shape.Radius != 10 {
		t.Errorf("default thumb radius = %v, want half the thumb (10)",
			thumb.Shape.Radius)
	}
	if thumb.Shape.shapeType != shapeRectangle {
		t.Errorf("thumb shapeType = %d, want shapeRectangle (%d)",
			thumb.Shape.shapeType, shapeRectangle)
	}
}

// stockSlider renders cfg as slider "sl" in a parent that clips, with
// *value as its value. The parent has no border or padding, so the part
// of a thumb that leaves the slider would be cut.
func stockSlider(value *float32, cfg SliderCfg) func(*Window) View {
	return func(*Window) View {
		c := cfg
		c.ID = "sl"
		c.Sizing = FixedFixed // exactly Width by Height
		c.Value = *value
		c.OnChange = func(v float32, ctx EventCtx) {
			*value = v
			ctx.Consume()
		}
		return Column(ContainerCfg{
			Clip:       true,
			SizeBorder: NoBorder,
			Padding:    NoPadding,
			Content:    []View{Slider(c)},
		})
	}
}

// stockSliderParts returns the arranged shapes of slider "sl".
func stockSliderParts(t *testing.T, w *Window) (wrap, track, fill, thumb *Shape) {
	t.Helper()
	ly, err := w.testTarget("sl")
	if err != nil {
		t.Fatal(err)
	}
	tr, th := sliderThumbOf(t, *ly)
	return ly.Shape, tr.Shape, tr.Children[0].Shape, th.Shape
}

// pressSlider sends a press and a release at a window position.
func pressSlider(w *Window, x, y float32) {
	w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft, MouseX: x, MouseY: y})
	w.EventFn(&Event{Type: EventMouseUp, MouseButton: MouseLeft, MouseX: x, MouseY: y})
}

// assertSliderFill checks the fill geometry this rework pins (#1593):
// the fill starts inside the track's border and ends at the thumb
// center. vertical picks the axis the value runs along.
func assertSliderFill(t *testing.T, vertical bool, track, fill, thumb *Shape) {
	t.Helper()
	axis := func(s *Shape) (float32, float32) {
		if vertical {
			return s.Y, s.Height
		}
		return s.X, s.Width
	}
	trackStart, _ := axis(track)
	fillStart, fillLen := axis(fill)
	thumbStart, thumbLen := axis(thumb)
	if fillStart != trackStart+track.SizeBorder {
		t.Errorf("fill starts at %v, want %v",
			fillStart, trackStart+track.SizeBorder)
	}
	if end, center := fillStart+fillLen, thumbStart+thumbLen/2; !f32AreClose(end, center) {
		t.Errorf("fill ends at %v, want the thumb center %v", end, center)
	}
}

// stockSliderAxes runs f for a 200 px slider on each axis.
func stockSliderAxes(t *testing.T, f func(t *testing.T, cfg SliderCfg)) {
	t.Helper()
	t.Run("horizontal", func(t *testing.T) {
		f(t, SliderCfg{Width: 200})
	})
	t.Run("vertical", func(t *testing.T) {
		f(t, SliderCfg{Height: 200, Vertical: true})
	})
}

// At Min and Max the whole thumb is inside the slider, so a parent that
// clips does not cut it (#1593). The fill ends at the thumb center.
func TestSliderThumbStaysInside(t *testing.T) {
	stockSliderAxes(t, func(t *testing.T, cfg SliderCfg) {
		for _, v := range []float32{0, 25, 100} {
			value := v
			w := NewTestWindow(t, WindowCfg{})
			w.TestRender(stockSlider(&value, cfg))
			wrap, track, fill, thumb := stockSliderParts(t, w)
			if thumb.X < wrap.X || thumb.Y < wrap.Y ||
				thumb.X+thumb.Width > wrap.X+wrap.Width ||
				thumb.Y+thumb.Height > wrap.Y+wrap.Height {
				t.Errorf("value %v: thumb %v,%v %vx%v leaves slider %v,%v %vx%v", v,
					thumb.X, thumb.Y, thumb.Width, thumb.Height,
					wrap.X, wrap.Y, wrap.Width, wrap.Height)
			}
			assertSliderFill(t, cfg.Vertical, track, fill, thumb)
		}
	})
}

// A press on the center of the drawn thumb gives the value the thumb is
// drawn for, and a press at the slider's outer edges gives the bounds
// (#1593).
func TestSliderPressMatchesThumb(t *testing.T) {
	stockSliderAxes(t, func(t *testing.T, cfg SliderCfg) {
		value := float32(0)
		w := NewTestWindow(t, WindowCfg{})
		// press starts from a value far from want, so a press that does
		// nothing cannot pass.
		press := func(x, y, want, tolerance float32) {
			t.Helper()
			value = 60
			w.TestRender(nil)
			pressSlider(w, x, y)
			// Negated so that NaN fails.
			if d := value - want; !(d <= tolerance && d >= -tolerance) {
				t.Errorf("press at %v,%v: value %v, want %v", x, y, value, want)
			}
		}
		w.TestRender(stockSlider(&value, cfg))
		for _, v := range []float32{0, 25, 100} {
			value = v
			w.TestRender(nil)
			_, _, _, thumb := stockSliderParts(t, w)
			tolerance := float32(0)
			if v == 25 {
				tolerance = 0.01
			}
			press(thumb.X+thumb.Width/2, thumb.Y+thumb.Height/2, v, tolerance)
		}
		wrap, _, _, _ := stockSliderParts(t, w)
		midX, midY := wrap.X+wrap.Width/2, wrap.Y+wrap.Height/2
		if cfg.Vertical {
			press(midX, wrap.Y+0.5, 0, 0)
			press(midX, wrap.Y+wrap.Height-0.5, 100, 0)
		} else {
			press(wrap.X+0.5, midY, 0, 0)
			press(wrap.X+wrap.Width-0.5, midY, 100, 0)
		}
	})
}

// A track no longer than the handle leaves the handle no travel. A press
// then maps over the whole slider: every value stays reachable and none
// is NaN (#1593).
func TestSliderPressWithoutTravel(t *testing.T) {
	stockSliderAxes(t, func(t *testing.T, cfg SliderCfg) {
		// shrink cuts the slider to 10 px, with a 16 px thumb. The shapes
		// are changed after arrange: arrange keeps a stock track longer
		// than its thumb by the theme's spacing.
		shrink := func(size float32, s *Shape) {
			if cfg.Vertical {
				s.Y, s.Height = 0, size
			} else {
				s.X, s.Width = 0, size
			}
		}
		value := float32(0)
		w := NewTestWindow(t, WindowCfg{})
		w.TestRender(stockSlider(&value, cfg))
		wrap, track, _, _ := stockSliderParts(t, w)
		press := func(pos float32) float32 {
			got := float32(-1)
			sliderMouseMove(&w.layout, &Event{MouseX: pos, MouseY: pos}, w, "sl",
				func(v float32, _ EventCtx) { got = v },
				50, 0, 100, cfg.Vertical, false, sliderLookSlots{})
			return got
		}
		shrink(10, wrap)
		shrink(10, track)
		for _, tt := range []struct{ pos, want float32 }{{0, 0}, {7.5, 75}, {10, 100}} {
			if got := press(tt.pos); got != tt.want {
				t.Errorf("press at %v: value %v, want %v", tt.pos, got, tt.want)
			}
		}
		// No size at all: no position means a value, so none is reported.
		shrink(0, wrap)
		shrink(0, track)
		if got := press(5); got != -1 {
			t.Errorf("press on an empty slider reported %v, want no call", got)
		}
	})

	// The Look arm of the same fallback: a handle wider than its track
	// leaves the handle no travel, so a press maps over the whole
	// slider (#1593).
	t.Run("look", func(t *testing.T) {
		// Wrapper -> [track 8 long, handle 10 wide]: the handle center
		// span is negative, so the press falls back to the whole 8 px
		// slider, which starts at the wrapper's X.
		sl := &Layout{Shape: &Shape{ID: "sl", X: 3, Y: 0, Width: 8, Height: 20},
			Children: []Layout{
				{Shape: &Shape{X: 3, Y: 7, Width: 8, Height: 6}},
				{Shape: &Shape{X: 0, Y: 0, Width: 10, Height: 10}},
			}}
		slots := sliderLookSlots{on: true, track: 0, handle: 1}
		w := &Window{}
		press := func(pos float32) float32 {
			got := float32(-1)
			sliderMouseMove(sl, &Event{MouseX: pos, MouseY: 10}, w, "sl",
				func(v float32, _ EventCtx) { got = v },
				50, 0, 100, false, false, slots)
			return got
		}
		for _, tt := range []struct{ pos, want float32 }{{3, 0}, {5, 25}, {11, 100}} {
			if got := press(tt.pos); got != tt.want {
				t.Errorf("press at %v: value %v, want %v", tt.pos, got, tt.want)
			}
		}
	})
}

// The value runs from left to right in a right-to-left layout too, so the
// fill starts at the left end of the track there, not where a
// right-to-left row puts its first child (#1593).
func TestSliderFillStartsAtTrackInRTL(t *testing.T) {
	value := float32(25)
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(vw *Window) View {
		return Column(ContainerCfg{
			TextDir: TextDirRTL,
			Content: []View{stockSlider(&value, SliderCfg{Width: 200})(vw)},
		})
	})
	_, track, fill, thumb := stockSliderParts(t, w)
	assertSliderFill(t, false, track, fill, thumb)
}

// A drag that leaves the value it started from and comes back reports
// that value again. The drag's handlers live from press to release, so
// they compare with the last value they reported, not with the value at
// the press (#1593).
func TestSliderDragBackToStart(t *testing.T) {
	value := float32(0)
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(stockSlider(&value, SliderCfg{Width: 200}))
	wrap, _, _, _ := stockSliderParts(t, w)
	y := wrap.Y + wrap.Height/2
	left, mid := wrap.X+0.5, wrap.X+wrap.Width/2

	w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft, MouseX: left, MouseY: y})
	w.TestRender(nil)
	w.EventFn(&Event{Type: EventMouseMove, MouseX: mid, MouseY: y})
	w.TestRender(nil)
	if value != 50 {
		t.Fatalf("drag to the middle: value %v, want 50", value)
	}
	w.EventFn(&Event{Type: EventMouseMove, MouseX: left, MouseY: y})
	if value != 0 {
		t.Errorf("drag back to the start: value %v, want 0", value)
	}
	w.EventFn(&Event{Type: EventMouseUp, MouseButton: MouseLeft, MouseX: left, MouseY: y})
}

// Two sliders with the same leaf ID in different scopes each drag over
// their own track (#1593).
func TestSliderDragUsesOwnTrack(t *testing.T) {
	var a, b float32
	// stockSlider's column carries no ID, so it opens no scope: the
	// slider's leaf stays "sl", joined to the scope column alone.
	slider := func(scope string, value *float32, width float32) func(*Window) View {
		return func(vw *Window) View {
			return Column(ContainerCfg{
				ID:         scope,
				SizeBorder: NoBorder,
				Padding:    NoPadding,
				Content:    []View{stockSlider(value, SliderCfg{Width: width})(vw)},
			})
		}
	}
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(vw *Window) View {
		return Column(ContainerCfg{Content: []View{
			slider("one", &a, 100)(vw), slider("two", &b, 300)(vw),
		}})
	})
	s := lookShape(t, w, "two:sl")
	y := s.Y + s.Height/2
	w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft, MouseX: s.X + 1, MouseY: y})
	w.EventFn(&Event{Type: EventMouseMove, MouseX: s.X + s.Width/2, MouseY: y})
	w.EventFn(&Event{Type: EventMouseUp, MouseButton: MouseLeft, MouseX: s.X + s.Width/2, MouseY: y})
	if b != 50 || a != 0 {
		t.Errorf("values %v and %v, want 0 and 50", a, b)
	}
}
