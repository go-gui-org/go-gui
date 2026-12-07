package gui

// Tests for the focus rings of #1430: outset around a Radio, inset inside a
// Button.

import "testing"

// outlineFrame renders one frame with focus on focusID under a theme
// built from cfg, and returns the strokes drawn in color c at width.
func outlineFrame(
	t *testing.T, cfg ThemeCfg, focusID string, view func() View,
	c Color, width float32,
) (all []RenderCmd, strokes []RenderCmd) {
	t.Helper()
	w := NewTestWindow(t, WindowCfg{State: new(int), Width: 320, Height: 240})
	// Without a parser a loading button's spinner draws as a "missing"
	// text, which no app shows.
	w.SetSvgParser(&mockSvgParser{width: 24, height: 24})
	w.SetTheme(ThemeMaker(cfg))
	w.SetView(wrapGoldenRoot(func(*Window) View { return view() }))
	if focusID != "" {
		w.SetFocus(focusID)
	}
	w.FrameFn()
	for _, r := range w.renderers {
		if r.Kind == RenderStrokeRect && r.Color == c && r.Thickness == width {
			strokes = append(strokes, r)
		}
	}
	return w.renderers, strokes
}

// outlineCfg is the dark preset with a focus color no other part of a
// control uses, so a stroke in it can only be a focus stroke.
func outlineCfg() ThemeCfg {
	cfg := ThemeDark.Cfg
	cfg.ColorBorderFocus = RGB(1, 2, 3)
	return cfg
}

// insetCfg is outlineCfg with label colors no other part of a control
// strokes with, and a ring width no theme border uses.
func insetCfg() ThemeCfg {
	cfg := outlineCfg()
	cfg.ColorTextOnAccent = RGB(7, 8, 9)
	cfg.TextStyleDef.Color = RGB(10, 11, 12)
	cfg.SizeFocusRing = SomeF(focusStrokeWidth)
	cfg.SizeFocusRingGap = SomeF(2)
	return cfg
}

// buttonBody is the 100x30 fill rect of variantButton.
func buttonBody(t *testing.T, all []RenderCmd) RenderCmd {
	t.Helper()
	for _, r := range all {
		if r.Kind == RenderRect && r.W == 100 && r.H == 30 {
			return r
		}
	}
	t.Fatal("button body not found")
	return RenderCmd{}
}

func outlineButton(disabled bool) func() View {
	return variantButton(ButtonPrimary, disabled)
}

func variantButton(v ButtonVariant, disabled bool) func() View {
	return func() View {
		return Button(ButtonCfg{
			ID: "b", Label: "Save", Variant: v,
			Width: 100, Height: 30, Sizing: FixedFixed,
			Disabled: disabled, OnClick: func(EventCtx) {},
		})
	}
}

func outlineRadio() View {
	return Radio(RadioCfg{
		ID: "r", Selected: true, Size: SomeF(16),
		OnClick: func(EventCtx) {},
	})
}

// focusStrokeWidth is a ring width no theme border uses.
const focusStrokeWidth = 3

func TestFocusOutlineButtonGeometry(t *testing.T) {
	for _, v := range []ButtonVariant{ButtonPrimary, ButtonDanger} {
		cfg := insetCfg()
		all, got := outlineFrame(t, cfg, "b", variantButton(v, false),
			cfg.ColorTextOnAccent, focusStrokeWidth)
		if len(got) != 1 {
			t.Fatalf("variant %v: ring strokes: got %d, want 1", v, len(got))
		}
		body := buttonBody(t, all)
		const gap = 2
		o := got[0]
		if o.X != body.X+gap || o.Y != body.Y+gap ||
			o.W != body.W-2*gap || o.H != body.H-2*gap {
			t.Errorf("ring rect: got %v,%v %vx%v in body %v,%v %vx%v",
				o.X, o.Y, o.W, o.H, body.X, body.Y, body.W, body.H)
		}
		if want := f32Max(body.Radius-gap, 0); o.Radius != want {
			t.Errorf("ring radius: got %v, want %v", o.Radius, want)
		}
	}
}

// A zero gap is a real choice: the ring sits on the button's edge.
func TestFocusOutlineZeroGap(t *testing.T) {
	cfg := insetCfg()
	cfg.SizeFocusRingGap = SomeF(0)
	_, got := outlineFrame(t, cfg, "b", outlineButton(false),
		cfg.ColorTextOnAccent, focusStrokeWidth)
	if len(got) != 1 || got[0].W != 100 {
		t.Fatalf("want one ring on the edge, got %+v", got)
	}
}

// A gap that leaves no room draws nothing, not a negative rect.
func TestFocusOutlineInsetNoRoom(t *testing.T) {
	cfg := insetCfg()
	cfg.SizeFocusRingGap = SomeF(40)
	_, got := outlineFrame(t, cfg, "b", outlineButton(false),
		cfg.ColorTextOnAccent, focusStrokeWidth)
	if len(got) != 0 {
		t.Fatalf("want no ring, got %+v", got)
	}
}

// A button with no filled variant takes the ring in the theme's text
// color, which is the color of its label.
func TestFocusOutlineUnfilledButtons(t *testing.T) {
	cfg := insetCfg()
	for _, v := range []ButtonVariant{ButtonSecondary, ButtonGhost} {
		_, got := outlineFrame(t, cfg, "b", variantButton(v, false),
			cfg.TextStyleDef.Color, focusStrokeWidth)
		if len(got) != 1 || got[0].W != 100-2*2 {
			t.Errorf("variant %v: want one inset ring, got %+v", v, got)
		}
	}
}

// With the width unset, a button's ring is thinner than a radio's.
func TestFocusOutlineDefaultWidths(t *testing.T) {
	cfg := insetCfg()
	cfg.SizeFocusRing = Opt[float32]{}
	_, button := outlineFrame(t, cfg, "b", outlineButton(false),
		cfg.ColorTextOnAccent, 1)
	_, radio := outlineFrame(t, cfg, "r", outlineRadio,
		cfg.ColorBorderFocus, 2)
	if len(button) != 1 || len(radio) != 1 {
		t.Errorf("rings: button %d at 1 px, radio %d at 2 px, want 1 and 1",
			len(button), len(radio))
	}
}

func TestFocusOutlineAbsent(t *testing.T) {
	base := insetCfg()
	base.SizeFocusRing = SomeF(focusStrokeWidth)
	off := base
	off.SizeFocusRing = SomeF(0)

	cases := []struct {
		name    string
		cfg     ThemeCfg
		focusID string
		view    func() View
	}{
		{"unfocused", base, "", outlineButton(false)},
		{"disabled", base, "b", outlineButton(true)},
		{"zero width", off, "b", outlineButton(false)},
		{"input group segment", base, "b", func() View {
			return Button(ButtonCfg{
				ID: "b", Label: "Go", noFocusRing: true,
				Variant: ButtonPrimary,
				OnClick: func(EventCtx) {},
			})
		}},
		{"unfocused radio", base, "", outlineRadio},
		{"disabled radio", base, "r", func() View {
			return Radio(RadioCfg{
				ID: "r", Selected: true, Disabled: true,
				OnClick: func(EventCtx) {},
			})
		}},
		{"button in disabled parent", base, "b", func() View {
			return Column(ContainerCfg{
				Disabled: true, Content: []View{outlineButton(false)()},
			})
		}},
		{"radio in disabled parent", base, "r", func() View {
			return Column(ContainerCfg{
				Disabled: true, Content: []View{outlineRadio()},
			})
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			all, _ := outlineFrame(t, c.cfg, c.focusID, c.view,
				c.cfg.ColorBorderFocus, focusStrokeWidth)
			// A stroke in a label color is a button ring at any width.
			// In the focus color, any width above the 1 px border is a
			// radio ring. A match on focusStrokeWidth alone would miss a
			// default-width ring drawn when zero is ignored.
			for _, r := range all {
				if r.Kind != RenderStrokeRect {
					continue
				}
				if r.Color == c.cfg.ColorTextOnAccent ||
					r.Color == c.cfg.TextStyleDef.Color ||
					(r.Color == c.cfg.ColorBorderFocus && r.Thickness > 1) {
					t.Errorf("unexpected outline stroke: %+v", r)
				}
			}
		})
	}
}

// The ring goes around the radio's circle, not its row.
func TestFocusOutlineSelectedRadio(t *testing.T) {
	cfg := outlineCfg()
	cfg.SizeFocusRing = SomeF(focusStrokeWidth)
	_, got := outlineFrame(t, cfg, "r", outlineRadio,
		cfg.ColorBorderFocus, focusStrokeWidth)
	if len(got) != 1 {
		t.Fatalf("outline strokes: got %d, want 1", len(got))
	}
	const out = focusStrokeWidth + 2 // default gap
	if o := got[0]; o.W != 16+2*out || o.H != 16+2*out || o.Radius != 8+out {
		t.Errorf("outline: got %vx%v r=%v", o.W, o.H, o.Radius)
	}
}

func TestThemeFocusOutlineResolution(t *testing.T) {
	cfg := ThemeDark.Cfg
	cfg.SizeFocusRing, cfg.SizeFocusRingGap = Opt[float32]{}, Opt[float32]{}
	th := ThemeMaker(cfg)
	if th.focusOutlineWidth != 2 || th.focusOutlineWidthButton != 1 ||
		th.focusOutlineGap != 2 {
		t.Errorf("defaults: got %v/%v/%v, want 2/1/2", th.focusOutlineWidth,
			th.focusOutlineWidthButton, th.focusOutlineGap)
	}
	var zero float32
	for _, bad := range []float32{-1, zero / zero, 1 / zero} {
		cfg.SizeFocusRing, cfg.SizeFocusRingGap = SomeF(bad), SomeF(bad)
		th = ThemeMaker(cfg)
		if th.focusOutlineWidth != 0 || th.focusOutlineWidthButton != 0 ||
			th.focusOutlineGap != 0 {
			t.Errorf("%v: got %v/%v/%v, want zeros", bad, th.focusOutlineWidth,
				th.focusOutlineWidthButton, th.focusOutlineGap)
		}
	}
}

// The scroll cull must count the ring: a theme may set one that reaches
// past cullMargin.
func TestFocusOutlineCullReach(t *testing.T) {
	clip := drawClip{Width: 100, Height: 100}
	s := &Shape{
		Y: 100 + cullMargin + 30, Width: 10, Height: 10,
		fx: &shapeEffects{focusOutline: focusOutline{
			width: 40, gap: 40, color: RGB(1, 2, 3),
		}},
	}
	if childClippedOut(s, clip) {
		t.Error("ring reaches into view: shape must not be culled")
	}
	s.Y = 100 + cullMargin + 81
	if !childClippedOut(s, clip) {
		t.Error("ring short of view: shape must be culled")
	}
}

// The label sits close enough to the circle to paint over the ring, so
// the ring is drawn after all of the radio row's children.
func TestFocusOutlineDrawnOverNeighbour(t *testing.T) {
	cfg := outlineCfg()
	cfg.SizeFocusRing = SomeF(focusStrokeWidth)
	all, _ := outlineFrame(t, cfg, "r", func() View {
		return Radio(RadioCfg{
			ID: "r", Label: "Next", Selected: true,
			OnClick: func(EventCtx) {},
		})
	}, cfg.ColorBorderFocus, focusStrokeWidth)
	ring, label := -1, -1
	for i, r := range all {
		switch {
		case r.Kind == RenderStrokeRect && r.Thickness == focusStrokeWidth:
			ring = i
		case r.Kind == RenderText && r.Text == "Next":
			label = i
		}
	}
	if ring < 0 || label < 0 || ring < label {
		t.Errorf("ring at %d, label at %d: ring must come after", ring, label)
	}
}

// The built-in presets keep the default ring geometry.
func TestFocusOutlinePresetGaps(t *testing.T) {
	for _, c := range []struct {
		name  string
		theme Theme
		gap   float32
	}{
		{"macos", themeMacOS, 2},
		{"macos-dark", themeMacOSDark, 2},
		{"dark", ThemeDark, 2},
		{"light", ThemeLight, 2},
	} {
		if got := c.theme.focusOutlineGap; got != c.gap {
			t.Errorf("%s gap: got %v, want %v", c.name, got, c.gap)
		}
		if got := c.theme.focusOutlineWidth; got != 2 {
			t.Errorf("%s width: got %v, want 2", c.name, got)
		}
		if got := c.theme.focusOutlineWidthButton; got != 1 {
			t.Errorf("%s button width: got %v, want 1", c.name, got)
		}
	}
}

// The ring takes the color the label is drawn in, which a caller's own
// text, or a selected tab, may set apart from the theme's text color.
func TestFocusOutlineFollowsLabelColor(t *testing.T) {
	cfg := insetCfg()
	own := RGB(13, 14, 15)
	_, got := outlineFrame(t, cfg, "b", func() View {
		style := DefaultTextStyle
		style.Color = own
		return Button(ButtonCfg{
			ID: "b", OnClick: func(EventCtx) {},
			Content: []View{Text(TextCfg{Text: "Own", TextStyle: style})},
		})
	}, own, focusStrokeWidth)
	if len(got) != 1 {
		t.Fatalf("ring in the label's color: got %d, want 1", len(got))
	}
}

// A caller's AmendLayout may recolor the label. The ring takes the color
// the label has after that hook.
func TestFocusOutlineFollowsAmendedLabelColor(t *testing.T) {
	cfg := insetCfg()
	amended := RGB(16, 17, 18)
	_, got := outlineFrame(t, cfg, "b", func() View {
		return Button(ButtonCfg{
			ID: "b", Label: "Amended", OnClick: func(EventCtx) {},
			AmendLayout: func(ctx EventCtx) {
				ctx.Layout.Children[0].Shape.TC.TextStyle.Color = amended
			},
		})
	}, amended, focusStrokeWidth)
	if len(got) != 1 {
		t.Fatalf("ring in the amended color: got %d, want 1", len(got))
	}
}

// Where the ring's color comes from when the first child is not a shown
// text: nested text counts, a button with no text and a loading button
// (its label is hidden) take the variant's label color.
func TestFocusOutlineColorSources(t *testing.T) {
	cfg := insetCfg()
	nested := RGB(19, 20, 21)
	blank := func(v ButtonVariant) ButtonCfg {
		return ButtonCfg{
			ID: "b", Variant: v, Width: 100, Height: 30,
			Sizing: FixedFixed, OnClick: func(EventCtx) {},
		}
	}
	nestedText := blank(ButtonSecondary)
	style := ThemeDark.Cfg.TextStyleDef
	style.Color = nested
	nestedText.Content = []View{Row(ContainerCfg{
		Content: []View{Text(TextCfg{Text: "In", TextStyle: style})},
	})}
	loading := blank(ButtonSecondary)
	loading.Content = []View{Text(TextCfg{Text: "Busy", TextStyle: style})}
	loading.Loading = true

	for _, c := range []struct {
		name string
		btn  ButtonCfg
		want Color
	}{
		{"nested text", nestedText, nested},
		{"no text", blank(ButtonSecondary), cfg.TextStyleDef.Color},
		{"no text, filled", blank(ButtonPrimary), cfg.ColorTextOnAccent},
		{"loading skips hidden label", loading, cfg.TextStyleDef.Color},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, got := outlineFrame(t, cfg, "b",
				func() View { return Button(c.btn) },
				c.want, focusStrokeWidth)
			if len(got) != 1 {
				t.Errorf("ring in %v: got %d, want 1", c.want, len(got))
			}
		})
	}
}

// The inset radius follows the button's: it never goes below zero, and a
// square button keeps a square ring.
func TestFocusOutlineInsetRadius(t *testing.T) {
	for _, c := range []struct {
		name              string
		radius, gap, want float32
	}{
		{"concentric", 6, 2, 4},
		{"gap past radius", 3, 5, 0},
		{"square", 0, 2, 0},
	} {
		cfg := insetCfg()
		cfg.SizeFocusRingGap = SomeF(c.gap)
		_, got := outlineFrame(t, cfg, "b", func() View {
			return Button(ButtonCfg{
				ID: "b", Label: "R", Variant: ButtonPrimary,
				Width: 100, Height: 30, Sizing: FixedFixed,
				Radius: RadiusPx(c.radius), OnClick: func(EventCtx) {},
			})
		}, cfg.ColorTextOnAccent, focusStrokeWidth)
		if len(got) != 1 || got[0].Radius != c.want {
			t.Errorf("%s: want radius %v, got %+v", c.name, c.want, got)
		}
	}
}

// An inset ring paints nothing past the bounds, so culling ignores it.
func TestFocusOutlineInsetReachIsZero(t *testing.T) {
	o := focusOutline{width: 4, gap: 4, color: RGB(1, 2, 3), inset: true}
	if got := o.reach(); got != 0 {
		t.Errorf("inset reach: got %v, want 0", got)
	}
}

// Empty text draws nothing, so it does not choose the ring's color.
func TestFocusOutlineSkipsEmptyText(t *testing.T) {
	cfg := insetCfg()
	empty, shown := RGB(22, 23, 24), RGB(25, 26, 27)
	_, got := outlineFrame(t, cfg, "b", func() View {
		first, second := DefaultTextStyle, DefaultTextStyle
		first.Color, second.Color = empty, shown
		return Button(ButtonCfg{
			ID: "b", OnClick: func(EventCtx) {},
			Content: []View{
				Text(TextCfg{TextStyle: first}),
				Text(TextCfg{Text: "Save", TextStyle: second}),
			},
		})
	}, shown, focusStrokeWidth)
	if len(got) != 1 {
		t.Fatalf("ring in the shown label's color: got %d, want 1", len(got))
	}
}

// A caller's OnHover runs after the amend pass and may recolor the label.
// The ring follows it.
func TestFocusOutlineFollowsHoverLabelColor(t *testing.T) {
	cfg := insetCfg()
	hovered := RGB(28, 29, 30)
	w := NewTestWindow(t, WindowCfg{State: new(int), Width: 320, Height: 240})
	w.SetTheme(ThemeMaker(cfg))
	w.SetView(wrapGoldenRoot(func(*Window) View {
		return Button(ButtonCfg{
			ID: "b", Label: "Hover", Width: 100, Height: 30,
			Sizing: FixedFixed, OnClick: func(EventCtx) {},
			OnHover: func(ctx EventCtx) {
				ctx.Layout.Children[0].Shape.TC.TextStyle.Color = hovered
			},
		})
	}))
	w.SetFocus("b")
	w.viewState.mousePosX, w.viewState.mousePosY = 40, 30
	w.pointerAt(40, 30)
	w.FrameFn()
	for _, r := range w.renderers {
		if r.Kind == RenderStrokeRect && r.Thickness == focusStrokeWidth {
			if r.Color != hovered {
				t.Errorf("ring color: got %v, want %v", r.Color, hovered)
			}
			return
		}
	}
	t.Fatal("no ring drawn")
}
