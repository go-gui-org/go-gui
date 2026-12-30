package gui

import "testing"

// amendAll composes the one AmendLayout slot a shape has. The
// composition contract: nil hooks are dropped, nothing live means no
// hook at all, and a single live hook runs without a wrapper.
func TestAmendAllComposition(t *testing.T) {
	var order []string
	a := func(EventCtx) { order = append(order, "a") }
	b := func(EventCtx) { order = append(order, "b") }

	if got := amendAll(); got != nil {
		t.Error("empty call: want nil hook")
	}
	if got := amendAll(nil, nil); got != nil {
		t.Error("all-nil: want nil hook")
	}

	if got := amendAll(nil, a); got == nil {
		t.Fatal("one live hook: want non-nil")
	} else {
		got(EventCtx{})
	}
	if len(order) != 1 || order[0] != "a" {
		t.Errorf("single hook ran %v, want [a]", order)
	}

	order = nil
	h := amendAll(a, nil, b)
	if h == nil {
		t.Fatal("mixed hooks: want non-nil")
	}
	h(EventCtx{})
	if len(order) != 2 || order[0] != "a" || order[1] != "b" {
		t.Errorf("mixed hooks ran %v, want [a b] in call order", order)
	}
}

// focusRingAmend with both colors unset must produce no hook under a
// ringless theme, so a widget that never fills either keeps its plain
// AmendLayout slot there; under a theme whose FocusRing is set, the
// ring alone justifies the hook. Windows and GNOME build from baseCfg
// with no ring; the default presets carry one (visual-refresh § 5.4).
func TestFocusRingAmendUnsetIsNil(t *testing.T) {
	saved := guiTheme
	t.Cleanup(func() { guiTheme = saved })

	cfg := baseDarkCfg()
	cfg.Name = "ringless"
	cfg.FocusRing = nil
	guiTheme = ThemeMaker(cfg)

	if got := focusRingAmend(Color{}, Color{}); got != nil {
		t.Error("no ring, both colors unset: want nil hook")
	}
	if got := focusRingAmend(RGB(1, 2, 3), Color{}); got == nil {
		t.Error("no ring, fill set: want non-nil hook")
	}
	if got := focusRingAmend(Color{}, RGB(1, 2, 3)); got == nil {
		t.Error("no ring, border set: want non-nil hook")
	}

	guiTheme = ThemeDark
	if got := focusRingAmend(Color{}, Color{}); got == nil {
		t.Error("themed ring, colors unset: want ring-only hook")
	}
}

// applyFocusRingShadow is the whole focus-ring mechanism: it hangs a
// theme-owned shadow on the focused shape and allocates the effects
// record if the shape had none. The cases below are the ones that can
// silently corrupt shared state or lose a widget's own appearance.
func TestApplyFocusRingShadowAllocatesWhenAbsent(t *testing.T) {
	t.Parallel()
	w := makeWindowWithScratch()
	ring := &BoxShadow{Color: RGB(0, 122, 255), BlurRadius: 3}
	s := &Shape{shapeType: shapeRectangle}

	applyFocusRingShadow(s, w, ring)

	if s.fx == nil {
		t.Fatal("effects not allocated for a shape that had none")
	}
	if s.fx.Shadow != ring {
		t.Errorf("shadow: got %p, want the theme ring %p", s.fx.Shadow, ring)
	}
}

// A theme with no ring must leave the shape exactly as it found it —
// in particular it must not allocate an effects record, because that
// is a per-frame allocation for every focusable widget in the window.
func TestApplyFocusRingShadowNilRingIsInert(t *testing.T) {
	t.Parallel()
	w := makeWindowWithScratch()
	s := &Shape{shapeType: shapeRectangle}

	applyFocusRingShadow(s, w, nil)

	if s.fx != nil {
		t.Error("nil ring allocated an effects record")
	}
}

// A shape that already carries an effects record — a gradient, say —
// but no shadow of its own must still receive the ring, without
// losing the effects it does have.
func TestApplyFocusRingShadowFillsEmptyExistingEffects(t *testing.T) {
	t.Parallel()
	w := makeWindowWithScratch()
	ring := &BoxShadow{Color: RGB(0, 122, 255), BlurRadius: 3}
	s := &Shape{
		shapeType: shapeRectangle,
		fx:        &shapeEffects{Gradient: &GradientDef{}},
	}

	applyFocusRingShadow(s, w, ring)

	if s.fx.Shadow != ring {
		t.Errorf("shadow: got %p, want the theme ring %p", s.fx.Shadow, ring)
	}
	if s.fx.Gradient == nil {
		t.Error("existing effects lost when the ring was applied")
	}
}

// A widget that already paints its own shadow keeps it, and takes the
// ring in the second slot, so focus adds a glow without removing the
// elevation (#1748).
func TestApplyFocusRingShadowKeepsExistingShadow(t *testing.T) {
	t.Parallel()
	w := makeWindowWithScratch()
	own := &BoxShadow{Color: RGBA(0, 0, 0, 80), BlurRadius: 20}
	ring := &BoxShadow{Color: RGB(0, 122, 255), BlurRadius: 3}
	s := &Shape{shapeType: shapeRectangle, fx: &shapeEffects{Shadow: own}}

	applyFocusRingShadow(s, w, ring)

	if s.fx.Shadow != own {
		t.Errorf("shadow: got %p, want the widget's own %p", s.fx.Shadow, own)
	}
	if s.fx.focusRing != ring {
		t.Errorf("focusRing: got %p, want the ring %p", s.fx.focusRing, ring)
	}
}

// The ring is one value shared by every shape in the window. Writing
// through the pointer would restyle every other control at once, so
// the mechanism must only ever assign it.
func TestApplyFocusRingShadowDoesNotMutateTheme(t *testing.T) {
	t.Parallel()
	w := makeWindowWithScratch()
	ring := &BoxShadow{Color: RGB(0, 122, 255), BlurRadius: 3}
	before := *ring

	for range 3 {
		applyFocusRingShadow(&Shape{shapeType: shapeRectangle}, w, ring)
	}

	if *ring != before {
		t.Errorf("theme ring mutated: got %+v, want %+v", *ring, before)
	}
}

// Under a theme with a ring, only the focused shape gets one, and a
// disabled shape gets none even while it holds the focus key —
// matching the existing colour behaviour of the same hook.
// A nil Layout must be a no-op, not a panic: the sibling
// focusRingBorderAmend already guards it, and AmendLayout callers
// outside the frame pass (tests, future hooks) can hand one over.
func TestFocusRingAmendNilLayoutIsInert(t *testing.T) {
	t.Parallel()
	hook := focusRingAmend(RGB(1, 2, 3), RGB(4, 5, 6))
	if hook == nil {
		t.Skip("no hook without a themed ring or set colors")
	}
	w := makeWindowWithScratch()
	w.SetFocus("focused")
	hook(EventCtx{Window: w}) // must not panic
	hook(EventCtx{})          // must not panic
}

func TestFocusRingAmendAppliesShadowOnlyWhenFocused(t *testing.T) {
	saved := guiTheme
	t.Cleanup(func() { guiTheme = saved })

	ring := &BoxShadow{Color: RGB(0, 122, 255), BlurRadius: 3}
	cfg := baseDarkCfg()
	cfg.Name = "ring-test"
	cfg.FocusRing = ring
	guiTheme = ThemeMaker(cfg)

	hook := focusRingAmend(Color{}, RGB(1, 2, 3))
	if hook == nil {
		t.Fatal("themed ring: want a hook even with colours unset")
	}

	run := func(id string, disabled bool) *Shape {
		w := makeWindowWithScratch()
		w.SetFocus("focused")
		s := &Shape{shapeType: shapeRectangle, ID: id, Disabled: disabled}
		hook(EventCtx{Layout: &Layout{Shape: s}, Window: w})
		return s
	}

	if s := run("focused", false); s.fx == nil || s.fx.Shadow == nil || *s.fx.Shadow != *ring {
		t.Error("focused shape did not receive the ring")
	}
	if s := run("other", false); s.fx != nil {
		t.Error("unfocused shape received a ring")
	}
	if s := run("focused", true); s.fx != nil {
		t.Error("disabled shape received a ring")
	}
}

// The widgets wired in phase 5b (visual-refresh.md § 5.4) all attach
// their ring through focusRingAmend, but a hook contract test does not
// prove the hook is attached — each widget must actually emit the ring
// when focused and stay shadow-free when it is not. The list is the
// wiring inventory: a widget added or removed here is the diff review
// noticing the spec's wiring list changed.
func TestWiredFocusablesEmitRingWhenFocused(t *testing.T) {
	cases := []struct {
		name  string
		id    string
		build func() View
	}{
		{"combobox", "cb", func() View {
			return Combobox(ComboboxCfg{ID: "cb", Items: []string{"a"}})
		}},
		{"date_picker", "dp", func() View {
			return DatePicker(DatePickerCfg{ID: "dp"})
		}},
		{"input_date", "id", func() View {
			return InputDate(InputDateCfg{ID: "id"})
		}},
		{"numeric_input", "num", func() View {
			return NumericInput(NumericInputCfg{ID: "num"})
		}},
		{"tree", "tree", func() View {
			return Tree(TreeCfg{ID: "tree", Nodes: []TreeNodeCfg{{Text: "node"}}})
		}},
		{"radio", "radio", func() View {
			return Radio(RadioCfg{ID: "radio"})
		}},
		{"switch", "swt", func() View {
			return Switch(SwitchCfg{ID: "swt"})
		}},
		{"toggle", "tg", func() View {
			return Checkbox(CheckboxCfg{ID: "tg"})
		}},
		{"slider", "sld", func() View {
			return Slider(SliderCfg{ID: "sld"})
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			build := func(*Window) View { return tc.build() }
			if got := countShadows(frameCmds(t, ThemeDark, build, tc.id, nil)); got != 1 {
				t.Errorf("focused: emitted %d shadows, want 1 (the ring)", got)
			}
			if got := countShadows(frameCmds(t, ThemeDark, build, "", nil)); got != 0 {
				t.Errorf("unfocused: emitted %d shadows, want 0", got)
			}
		})
	}
}

// The slider's ring lands on the thumb, not around the whole control
// (#1577). The one shadow a focused slider emits must carry the thumb's
// arranged bounds — a ring left on the wrapper would glow around the
// track instead of the handle the arrows are about to move — and the
// thumb must hold the theme's own ring shadow, with the wrapper staying
// effects-free. Both orientations travel the same amend; a theme with no
// ring (GNOME, Windows) must leave the thumb with no effects at all.
func TestSliderFocusRingBoundsAreTheThumb(t *testing.T) {
	sliderFrame := func(theme Theme, focus, vertical bool) *Window {
		cfg := SliderCfg{ID: "sld", Value: 40, Sizing: FixedFit}
		if vertical {
			cfg.Vertical = true
			cfg.Height = 200
		} else {
			cfg.Width = 200
		}
		w := NewWindow(WindowCfg{State: new(int), Width: 400, Height: 300})
		t.Cleanup(w.WindowCleanup)
		w.viewGenerator = func(*Window) View {
			return Column(ContainerCfg{
				Sizing:  FillFill,
				Content: []View{Slider(cfg)},
			})
		}
		w.SetTheme(theme)
		if focus {
			w.SetFocus("sld")
		}
		w.markLayoutRefresh(refreshTest)
		w.FrameFn()
		return w
	}

	for _, vertical := range []bool{false, true} {
		name := "horizontal"
		if vertical {
			name = "vertical"
		}
		t.Run(name, func(t *testing.T) {
			w := sliderFrame(ThemeDark, true, vertical)
			// The slider wrapper, by its identity; then wrapper ->
			// track -> [leftBar, thumb].
			wrapper, ok := w.layout.findByID("sld")
			if !ok {
				t.Fatal("no shape for the slider's ID in the arranged tree")
			}
			if len(wrapper.Children) != 1 {
				t.Fatalf("wrapper children: got %d, want 1 (the track)",
					len(wrapper.Children))
			}
			track := &wrapper.Children[0]
			if len(track.Children) != 2 {
				t.Fatalf("track children: got %d, want 2 (fill, thumb)",
					len(track.Children))
			}
			thumb := &track.Children[1]

			if got := countShadows(w.renderers); got != 1 {
				t.Fatalf("focused: emitted %d shadows, want 1 (the ring)",
					got)
			}
			var shadow *RenderCmd
			for i := range w.renderers {
				if w.renderers[i].Kind == RenderShadow {
					shadow = &w.renderers[i]
				}
			}
			if shadow.X != thumb.Shape.X || shadow.Y != thumb.Shape.Y ||
				shadow.W != thumb.Shape.Width ||
				shadow.H != thumb.Shape.Height {
				t.Errorf("ring bounds = (%v,%v %vx%v), want the thumb's "+
					"(%v,%v %vx%v)",
					shadow.X, shadow.Y, shadow.W, shadow.H,
					thumb.Shape.X, thumb.Shape.Y,
					thumb.Shape.Width, thumb.Shape.Height)
			}
			if thumb.Shape.fx == nil ||
				thumb.Shape.fx.Shadow != ThemeDark.focusRing {
				t.Error("thumb does not carry the theme's ring shadow")
			}
			if wrapper.Shape.fx != nil {
				t.Error("wrapper carries an effects record; the ring must " +
					"sit on the thumb, not around the whole control")
			}
		})
	}

	if got := countShadows(sliderFrame(ThemeDark, false, false).renderers); got != 0 {
		t.Errorf("unfocused: emitted %d shadows, want 0", got)
	}

	// A theme that never decided a focus ring leaves the slider inert: no
	// shadow emitted, and no effects record allocated on the thumb.
	ringless := baseDarkCfg()
	ringless.Name = "slider-ringless"
	ringless.FocusRing = nil
	w := sliderFrame(ThemeMaker(ringless), true, false)
	if got := countShadows(w.renderers); got != 0 {
		t.Errorf("ringless theme: emitted %d shadows, want 0", got)
	}
	if wrapper, ok := w.layout.findByID("sld"); ok {
		thumb := &wrapper.Children[0].Children[1]
		if thumb.Shape.fx != nil {
			t.Error("ringless theme allocated effects on the thumb")
		}
	}

	// A slider disabled only by inheritance draws no ring on the frame
	// it loses focus in: layoutDisables stamps the thumb before the
	// amend runs, and the focus repair that follows does not remove an
	// already-attached shadow (#1594 review).
	w = NewWindow(WindowCfg{State: new(int), Width: 400, Height: 300})
	t.Cleanup(w.WindowCleanup)
	w.viewGenerator = func(*Window) View {
		return Column(ContainerCfg{
			Sizing:   FillFill,
			Disabled: true,
			Content: []View{Slider(SliderCfg{
				ID:     "sld",
				Value:  40,
				Width:  200,
				Sizing: FixedFit,
			})},
		})
	}
	w.SetTheme(ThemeDark)
	w.SetFocus("sld")
	w.markLayoutRefresh(refreshTest)
	w.FrameFn()
	if got := countShadows(w.renderers); got != 0 {
		t.Errorf("disabled ancestor: emitted %d shadows, want 0", got)
	}
	if wrapper, ok := w.layout.findByID("sld"); ok {
		thumb := &wrapper.Children[0].Children[1]
		if thumb.Shape.fx != nil {
			t.Error("a thumb disabled by inheritance carries a ring")
		}
	}
}

// focusRingBorderAmend returns nil when there is nothing to paint, so
// a caller that cannot hold focus pays no closure — the Listbox passes
// an empty key for an ID-less list, the colour picker relies on the
// width never being 0, and an unset colour means the theme never
// decided what focus looks like.
func TestFocusRingBorderAmendNilWhenNothingToPaint(t *testing.T) {
	color := RGB(1, 2, 3)
	if got := focusRingBorderAmend("", focusRingBorderWidth, color); got != nil {
		t.Error("empty key: want nil hook")
	}
	if got := focusRingBorderAmend("k", 0, color); got != nil {
		t.Error("zero width: want nil hook")
	}
	if got := focusRingBorderAmend("k", focusRingBorderWidth, Color{}); got != nil {
		t.Error("unset colour: want nil hook")
	}
	if got := focusRingBorderAmend("k", focusRingBorderWidth, color); got == nil {
		t.Error("full arguments: want a hook")
	}
}

// The hook strokes width + colour on the shape only while the keyed
// control holds focus; a disabled shape and a nil layout get nothing.
func TestFocusRingBorderAmendStrokesOnlyWhenFocused(t *testing.T) {
	t.Parallel()
	ringColor := RGB(1, 2, 3)
	hook := focusRingBorderAmend("cp", focusRingBorderWidth, ringColor)
	if hook == nil {
		t.Fatal("want a hook")
	}

	run := func(disabled bool, layoutNil bool) *Shape {
		w := makeWindowWithScratch()
		w.SetFocus("cp")
		s := &Shape{shapeType: shapeRectangle, Disabled: disabled}
		ctx := EventCtx{Layout: &Layout{Shape: s}, Window: w}
		if layoutNil {
			ctx.Layout = nil
		}
		hook(ctx)
		return s
	}

	if s := run(false, false); s.SizeBorder != focusRingBorderWidth ||
		s.ColorBorder != ringColor {
		t.Errorf("focused shape: border = %v/%v, want %v/%v",
			s.SizeBorder, s.ColorBorder, focusRingBorderWidth, ringColor)
	}
	if s := run(false, true); s.SizeBorder != 0 || s.ColorBorder.IsSet() {
		t.Error("nil layout: shape must be untouched")
	}
	if s := run(true, false); s.SizeBorder != 0 || s.ColorBorder.IsSet() {
		t.Error("disabled shape must not take a ring")
	}

	w := makeWindowWithScratch()
	s := &Shape{shapeType: shapeRectangle}
	hook(EventCtx{Layout: &Layout{Shape: s}, Window: w})
	if s.SizeBorder != 0 || s.ColorBorder.IsSet() {
		t.Error("unfocused window: shape must be untouched")
	}
}

// colorControlFocusRing is the colour picker's entry point to the
// border-ring mechanism: it sources the colour from the theme and
// composes the ring into any AmendLayout the control already carries,
// ring last so it wins any colour a prior hook set (amendAll's
// contract). A theme that never decided a focus colour must leave the
// control's hook alone entirely.
func TestColorControlFocusRingComposesAndSkipsUnset(t *testing.T) {
	savedTheme := guiTheme
	savedStyle := defaultColorPickerStyle
	t.Cleanup(func() {
		guiTheme = savedTheme
		defaultColorPickerStyle = savedStyle
	})

	// Composition under a theme that decides the focus colour.
	guiTheme = ThemeDark
	prior := func(ctx EventCtx) {
		ctx.Layout.Shape.ColorBorder = RGB(9, 9, 9)
	}
	cfg := ContainerCfg{AmendLayout: prior}
	colorControlFocusRing(&cfg, "cp")
	if cfg.AmendLayout == nil {
		t.Fatal("ring not composed into the control's AmendLayout")
	}
	w := makeWindowWithScratch()
	w.SetFocus("cp")
	shape := &Shape{shapeType: shapeRectangle}
	cfg.AmendLayout(EventCtx{Layout: &Layout{Shape: shape}, Window: w})
	if shape.SizeBorder != focusRingBorderWidth {
		t.Errorf("ring width = %v, want %v",
			shape.SizeBorder, focusRingBorderWidth)
	}
	if want := defaultColorPickerStyle.Colors.BorderFocus; shape.ColorBorder != want {
		t.Errorf("ring colour = %v, want the theme's %v", shape.ColorBorder, want)
	}

	// No focus colour decided: the control keeps its own hook, the
	// wrapper adds nothing.
	defaultColorPickerStyle = ColorPickerStyle{}
	cfg = ContainerCfg{AmendLayout: prior}
	colorControlFocusRing(&cfg, "cp")
	shape = &Shape{shapeType: shapeRectangle}
	cfg.AmendLayout(EventCtx{Layout: &Layout{Shape: shape}, Window: w})
	if shape.SizeBorder != 0 {
		t.Error("unset theme colour still installed a ring")
	}
	if shape.ColorBorder != RGB(9, 9, 9) {
		t.Error("prior hook lost: its colour stamp must survive")
	}
}

// The colour half of the colour-picker ring is theme-sourced; the
// width is a const (focusRingBorderWidth) so no preset can delete it.
// Every registered theme must still decide the colour, or a future
// borderless preset silently removes the indicator again (issue #390).
func TestRegisteredThemesCarryColorPickerFocusColor(t *testing.T) {
	names := ThemeRegisteredNames()
	if len(names) == 0 {
		t.Fatal("no registered themes")
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			th, ok := ThemeGet(name)
			if !ok {
				t.Fatalf("theme %q not found", name)
			}
			color := th.colorPickerStyle.Colors.BorderFocus
			if !color.IsSet() {
				t.Error("colorPickerStyle.ColorBorderFocus is unset")
			}
			if got := focusRingBorderAmend("k", focusRingBorderWidth, color); got == nil {
				t.Error("focus ring helper yielded no hook for this theme")
			}
		})
	}
}

// With no ring in the theme, the hook keeps its old contract: unset
// colours mean no hook at all. Covered by the ringless half of
// TestFocusRingAmendUnsetIsNil; this pins the ring-bearing default
// presets against losing the ring when the contract is next touched.
func TestFocusRingDefaultsCarryARing(t *testing.T) {
	if ThemeDark.focusRing == nil {
		t.Error("ThemeDark carries no focus ring (visual-refresh § 5.4)")
	}
	if ThemeLight.focusRing == nil {
		t.Error("ThemeLight carries no focus ring (visual-refresh § 5.4)")
	}
}
