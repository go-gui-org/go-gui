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
		v := Slider(SliderCfg{
			ID:       "rs",
			Value:    60,
			Min:      10,
			Max:      110,
			OnChange: func(_ float32, ctx EventCtx) {},
		})
		layout := generateViewLayout(v, &Window{})
		track := layout.Children[0]
		leftBar := track.Children[0]
		// value=60, min=10, max=110 → 50% of track width
		want := track.Shape.Width * 0.5
		if diff := leftBar.Shape.Width - want; diff > 1 || diff < -1 {
			t.Errorf("left bar width = %f, want ~%f",
				leftBar.Shape.Width, want)
		}
	})
	// B2: mouse value with non-zero Min
	t.Run("mouse_value", func(t *testing.T) {
		t.Parallel()
		var got float32
		onChange := func(v float32, ctx EventCtx) { got = v }
		v := Slider(SliderCfg{
			ID:       "rs-nz",
			Value:    10,
			Min:      10,
			Max:      110,
			Sizing:   FixedFit,
			Width:    100,
			OnChange: onChange,
		})
		w := &Window{}
		layout := generateViewLayout(v, w)
		// Simulate click at 50% along the slider
		e := &Event{
			MouseX: layout.Shape.X + layout.Shape.Width/2,
			MouseY: layout.Shape.Y + layout.Shape.Height/2,
		}
		sliderMouseMove(&layout, e, w,
			"rs-nz", onChange, 10, 10, 110, false, false, sliderLookSlots{})
		// 50% of [10,110] → 60
		if got < 59 || got > 61 {
			t.Errorf("mouse value = %f, want ~60", got)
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

func TestSliderVerticalMouseDedup(t *testing.T) {
	t.Parallel()
	callCount := 0
	onChange := func(_ float32, ctx EventCtx) { callCount++ }
	v := Slider(SliderCfg{
		ID:       "rs-vd",
		Value:    50,
		Vertical: true,
		OnChange: onChange,
	})
	w := &Window{}
	layout := generateViewLayout(v, w)
	// Mouse position that maps to curValue=50 (50% of 100)
	e := &Event{
		MouseX: layout.Shape.X,
		MouseY: layout.Shape.Y + layout.Shape.Height/2,
	}
	sliderMouseMove(&layout, e, w,
		"rs-vd", onChange, 50, 0, 100, true, true, sliderLookSlots{})
	if callCount != 0 {
		t.Errorf("onChange called %d times, want 0 (value unchanged)",
			callCount)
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
		onChange, 50, 0, 100, 1, 20, 2, false,
		RGB(255, 0, 0), RGB(0, 0, 255), false, "rs", false, nil)

	leftBar := &layout.Children[0].Children[0]
	// 50% of 200 width = 100; height = size - 2*border = 16.
	if leftBar.Shape.Width != 100 {
		t.Errorf("left bar width = %v, want 100", leftBar.Shape.Width)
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
		25, 0, 100, 1, 20, 2, true,
		RGB(255, 0, 0), RGB(0, 0, 255), false, "rs", false, nil)

	leftBar := &layout.Children[0].Children[0]
	// 25% of 20 height = 5; width = size - 2*border = 16.
	if leftBar.Shape.Height != 5 {
		t.Errorf("left bar height = %v, want 5", leftBar.Shape.Height)
	}
	if leftBar.Shape.Width != 16 {
		t.Errorf("left bar width = %v, want 16", leftBar.Shape.Width)
	}
}

func TestSliderAmendLayoutSlideClamps(t *testing.T) {
	layout := sliderTestLayout()
	// Value above max must not overflow the track.
	sliderAmendLayoutSlide(&layout, nil, nil,
		250, 0, 100, 1, 20, 2, false,
		RGB(255, 0, 0), RGB(0, 0, 255), false, "rs", false, nil)
	leftBar := &layout.Children[0].Children[0]
	if leftBar.Shape.Width != 200 {
		t.Errorf("left bar width = %v, want 200 (clamped)", leftBar.Shape.Width)
	}

	// Value below min clamps to zero.
	layout2 := sliderTestLayout()
	sliderAmendLayoutSlide(&layout2, nil, nil,
		-50, 0, 100, 1, 20, 2, false,
		RGB(255, 0, 0), RGB(0, 0, 255), false, "rs", false, nil)
	leftBar2 := &layout2.Children[0].Children[0]
	if leftBar2.Shape.Width != 0 {
		t.Errorf("left bar width = %v, want 0 (clamped)", leftBar2.Shape.Width)
	}
}

func TestSliderAmendLayoutSlideFocused(t *testing.T) {
	w := &Window{}
	layout := sliderTestLayout()
	sliderAmendLayoutSlide(&layout, w, nil,
		50, 0, 100, 1, 20, 2, false,
		RGB(255, 0, 0), RGB(0, 0, 255), false, "rs", false, nil)

	// Not focused yet: thumb keeps its original color.
	thumb := &layout.Children[0].Children[1]
	if thumb.Shape.Color == RGB(255, 0, 0) {
		t.Error("thumb should not be focus-colored before focus")
	}

	w.SetFocus("rs")
	sliderAmendLayoutSlide(&layout, w, nil,
		50, 0, 100, 1, 20, 2, false,
		RGB(255, 0, 0), RGB(0, 0, 255), false, "rs", false, nil)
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
		50, 0, 100, 1, 20, 2, false,
		RGB(255, 0, 0), RGB(0, 0, 255), false, "rs", false, nil)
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
		50, 0, 100, 1, 20, 2, false,
		RGB(255, 0, 0), RGB(0, 0, 255), true, "rs", false, ring)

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
		50, 0, 100, 1, 20, 2, false,
		RGB(255, 0, 0), RGB(0, 0, 255), false, "rs", false, ring)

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
		50, 0, 100, 1, 20, 2, false,
		RGB(255, 0, 0), RGB(0, 0, 255), false, "", false, nil)
	sliderAmendLayoutSlide(&Layout{
		Shape:    &Shape{},
		Children: []Layout{{Shape: &Shape{}}},
	}, nil, nil,
		50, 0, 100, 1, 20, 2, false,
		RGB(255, 0, 0), RGB(0, 0, 255), false, "", false, nil)
}

func TestSliderAmendLayoutThumbHorizontal(t *testing.T) {
	parent := &Layout{Shape: &Shape{X: 10, Y: 5, Width: 200, Height: 20}}
	thumb := Layout{Shape: &Shape{X: 10, Y: 5}, Parent: parent}
	sliderAmendLayoutThumb(&thumb, nil, 50, 0, 100, 12, false)

	// Thumb radius = 6. Center at 50% of 200 → x = 10+100-6 = 104;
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

	// Vertical: y = parent.Y + 50% of 20 - 6 = 9; x centered on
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
	// Value above max must clamp to the far edge, not overflow.
	sliderAmendLayoutThumb(&thumb, nil, 999, 0, 100, 10, false)
	if thumb.Shape.X != 95 {
		t.Errorf("thumb X = %v, want 95 (edge minus radius)", thumb.Shape.X)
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
