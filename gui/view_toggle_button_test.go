package gui

import "testing"

// A toggle button is a button to assistive technology, with the
// checked bit standing for ARIA's aria-pressed (#1483).
func TestToggleButtonA11YState(t *testing.T) {
	w := &Window{}
	off := generateViewLayout(ToggleButton(ToggleButtonCfg{
		ID: "bold", Label: "Bold", OnClick: noop}), w)
	if off.Shape.A11YRole != AccessRoleToggleButton {
		t.Errorf("role = %d, want AccessRoleToggleButton", off.Shape.A11YRole)
	}
	if off.Shape.A11YState&AccessStateChecked != 0 {
		t.Error("unselected toggle button reports checked")
	}
	on := generateViewLayout(ToggleButton(ToggleButtonCfg{
		ID: "bold", Label: "Bold", OnClick: noop, Selected: true}), w)
	if on.Shape.A11YState&AccessStateChecked == 0 {
		t.Error("selected toggle button does not report checked")
	}
}

// Selected paints the selected fill; unset takes the theme's subtle
// accent, so a ghost toolbar button shows its state with no caller color.
func TestToggleButtonSelectedFill(t *testing.T) {
	restoreTheme(t)
	w := &Window{}
	on := generateViewLayout(ToggleButton(ToggleButtonCfg{
		ID: "b", Label: "B", OnClick: noop, Selected: true,
		Variant: ButtonGhost}), w)
	if on.Shape.Color != guiTheme.ColorAccentSubtle {
		t.Errorf("selected fill = %v, want ColorAccentSubtle %v",
			on.Shape.Color, guiTheme.ColorAccentSubtle)
	}
	off := generateViewLayout(ToggleButton(ToggleButtonCfg{
		ID: "b", Label: "B", OnClick: noop, Variant: ButtonGhost}), w)
	if off.Shape.Color == guiTheme.ColorAccentSubtle {
		t.Error("unselected ghost toggle button paints the selected fill")
	}

	custom := RGB(10, 20, 30)
	mine := generateViewLayout(ToggleButton(ToggleButtonCfg{
		ID: "b", Label: "B", OnClick: noop, Selected: true,
		Colors: ColorSet{Selected: custom}}), w)
	if mine.Shape.Color != custom {
		t.Errorf("caller Selected = %v, want %v", mine.Shape.Color, custom)
	}
}

// The cue names what the click does, as on Checkbox and Switch.
func TestToggleButtonSoundCue(t *testing.T) {
	restoreTheme(t)
	spy := &soundSpy{}
	w := NewTestWindow(t, WindowCfg{})
	w.SetTheme(soundingTheme(t))
	w.SetSoundPlayer(spy)

	selected := false
	w.TestRender(func(*Window) View {
		return ToggleButton(ToggleButtonCfg{
			ID: "tb", Label: "Bold", Selected: selected,
			OnClick: func(ctx EventCtx) {
				selected = !selected
				ctx.Consume()
			},
		})
	})
	for i := range 2 {
		if err := w.TestClick("tb"); err != nil {
			t.Fatalf("click %d: %v", i, err)
		}
		w.TestRender(nil)
	}
	want := []SoundCue{SoundToggleOn, SoundToggleOff}
	if len(spy.cues) != 2 ||
		spy.cues[0] != want[0] || spy.cues[1] != want[1] {
		t.Errorf("cues = %v, want %v", spy.cues, want)
	}
}

// A theme that sounds clicks but not toggles leaves the toggle button
// silent: it must not fall back to Button's Click cue.
func TestToggleButtonSilentToggleCueStaysSilent(t *testing.T) {
	restoreTheme(t)
	cfg := themeDarkCfg
	cfg.Name = "click-only"
	cfg.Sounds = SoundSet{Click: SoundClick}
	spy := &soundSpy{}
	w := NewTestWindow(t, WindowCfg{})
	w.SetTheme(ThemeMaker(cfg))
	w.SetSoundPlayer(spy)
	w.TestRender(func(*Window) View {
		return ToggleButton(ToggleButtonCfg{ID: "tb", Label: "B",
			OnClick: func(ctx EventCtx) { ctx.Consume() }})
	})
	if err := w.TestClick("tb"); err != nil {
		t.Fatal(err)
	}
	if len(spy.cues) != 0 {
		t.Errorf("cues = %v, want none", spy.cues)
	}
}

// The icon comes before the label; with no label the button holds the
// icon alone.
func TestToggleButtonIconOrder(t *testing.T) {
	w := &Window{}
	both := generateViewLayout(ToggleButton(ToggleButtonCfg{
		ID: "b", Label: "Bold", Icon: IconCfg{Glyph: IconBold},
		OnClick: noop}), w)
	if len(both.Children) != 2 {
		t.Fatalf("children = %d, want 2", len(both.Children))
	}
	if got := both.Children[0].Shape.TC.Text; got != IconBold {
		t.Errorf("first child = %q, want the icon", got)
	}
	if got := both.Children[1].Shape.TC.Text; got != "Bold" {
		t.Errorf("second child = %q, want the label", got)
	}

	iconOnly := generateViewLayout(ToggleButton(ToggleButtonCfg{
		ID: "b", Icon: IconCfg{Glyph: IconBold},
		A11YCfg: A11YCfg{A11YLabel: "Bold"}, OnClick: noop}), w)
	if len(iconOnly.Children) != 1 {
		t.Fatalf("icon-only children = %d, want 1", len(iconOnly.Children))
	}
	if iconOnly.Shape.a11Y == nil || iconOnly.Shape.a11Y.Label != "Bold" {
		t.Error("icon-only button lost its A11YLabel")
	}
}

// Two anonymous toggle buttons take distinct IDs of their own kind and
// do not shift a plain button's generated ID.
func TestToggleButtonAutoIDKind(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{ID: "bar", Content: []View{
			ToggleButton(ToggleButtonCfg{Label: "A", OnClick: noop}),
			Button(ButtonCfg{Label: "Plain", OnClick: noop}),
			ToggleButton(ToggleButtonCfg{Label: "B", OnClick: noop}),
		}})
	})
	if dups := w.TestDuplicateIDs(); len(dups) != 0 {
		t.Fatalf("duplicate IDs: %v", dups)
	}
	for _, id := range []string{
		"bar:~togglebutton0", "bar:~togglebutton1", "bar:~button0",
	} {
		if err := w.TestFocus(id); err != nil {
			t.Errorf("focus %s: %v", id, err)
		}
	}
}

// ButtonCfg.Icon on a filled variant takes the on-accent label color.
func TestButtonIconTakesVariantLabelColor(t *testing.T) {
	restoreTheme(t)
	w := &Window{}
	l := generateViewLayout(Button(ButtonCfg{
		ID: "save", Label: "Save", Icon: IconCfg{Glyph: IconCheck},
		Variant: ButtonPrimary, OnClick: noop}), w)
	icon := l.Children[0].Shape
	if icon.TC.Text != IconCheck {
		t.Fatalf("first child = %q, want the icon", icon.TC.Text)
	}
	if icon.TC.TextStyle.Color != guiTheme.ColorTextOnAccent {
		t.Errorf("icon color = %v, want ColorTextOnAccent",
			icon.TC.TextStyle.Color)
	}

	tinted := RGB(200, 0, 0)
	l = generateViewLayout(Button(ButtonCfg{
		ID: "save", Icon: IconCfg{Glyph: IconCheck, Color: tinted},
		Variant: ButtonPrimary, OnClick: noop}), w)
	if c := l.Children[0].Shape.TC.TextStyle.Color; c != tinted {
		t.Errorf("IconCfg.Color = %v, want %v", c, tinted)
	}
}

// A selected toggle button on a filled variant drops the on-accent
// label color: the fill is Colors.Selected, not the accent.
func TestToggleButtonSelectedFilledVariantLabel(t *testing.T) {
	restoreTheme(t)
	w := &Window{}
	l := generateViewLayout(ToggleButton(ToggleButtonCfg{
		ID: "b", Label: "B", Variant: ButtonPrimary, Selected: true,
		OnClick: noop}), w)
	if c := l.Children[0].Shape.TC.TextStyle.Color; c != defaultTextStyle.Color {
		t.Errorf("selected label color = %v, want the default text color", c)
	}
}

// A button with neither Icon nor Label keeps its Content slice: no
// rebuild, no allocation for the plain path.
func TestButtonContentOnlyUnchanged(t *testing.T) {
	content := []View{Text(TextCfg{Text: "x"})}
	got := buttonLabelContent(ButtonCfg{Content: content}, Color{})
	if len(got) != 1 || &got[0] != &content[0] {
		t.Error("Content-only button rebuilt its content slice")
	}
}

// Disabled and FocusDisabled reach the underlying button: a disabled
// toggle button reports Disabled, and an opted-out one leaves the tab
// order. Without this a ToggleButton would look togglable while Button
// refuses the click.
func TestToggleButtonDisabledForwarded(t *testing.T) {
	w := &Window{}
	dis := generateViewLayout(ToggleButton(ToggleButtonCfg{
		ID: "b", Label: "B", Disabled: true, OnClick: noop}), w)
	if !dis.Shape.Disabled {
		t.Error("disabled toggle button does not report Disabled")
	}
	nofocus := generateViewLayout(ToggleButton(ToggleButtonCfg{
		Label: "B", FocusDisabled: true, OnClick: noop}), w)
	if nofocus.Shape.Focusable {
		t.Error("FocusDisabled toggle button stays focusable")
	}
}

// An explicit Sound overrides the theme's toggle cue.
func TestToggleButtonSoundOverride(t *testing.T) {
	restoreTheme(t)
	spy := &soundSpy{}
	w := NewTestWindow(t, WindowCfg{})
	w.SetTheme(soundingTheme(t))
	w.SetSoundPlayer(spy)
	w.TestRender(func(*Window) View {
		return ToggleButton(ToggleButtonCfg{ID: "tb", Label: "B",
			Sound:   SoundClick,
			OnClick: func(ctx EventCtx) { ctx.Consume() }})
	})
	if err := w.TestClick("tb"); err != nil {
		t.Fatal(err)
	}
	if len(spy.cues) != 1 || spy.cues[0] != SoundClick {
		t.Errorf("cues = %v, want [SoundClick]", spy.cues)
	}
}

// With Icon, Label and Content, the caller's Content comes after the
// icon and the label.
func TestButtonIconLabelContentOrder(t *testing.T) {
	w := &Window{}
	l := generateViewLayout(Button(ButtonCfg{
		ID: "b", Label: "L", Icon: IconCfg{Glyph: IconBold},
		Content: []View{Text(TextCfg{Text: "C"})},
		OnClick: noop}), w)
	if len(l.Children) != 3 {
		t.Fatalf("children = %d, want 3", len(l.Children))
	}
	if got := l.Children[0].Shape.TC.Text; got != IconBold {
		t.Errorf("first child = %q, want the icon", got)
	}
	if got := l.Children[1].Shape.TC.Text; got != "L" {
		t.Errorf("second child = %q, want the label", got)
	}
	if got := l.Children[2].Shape.TC.Text; got != "C" {
		t.Errorf("third child = %q, want the caller Content", got)
	}
}

// buildToggleButtonStates is the shared build for the two toggle
// button golden cases (golden_cases_test.go). Labels stay short: the
// golden window is 320 wide.
func buildToggleButtonStates(_ *Window) View {
	return Row(ContainerCfg{
		Sizing:  FitFit,
		Spacing: SpacingPx(8),
		Content: []View{
			ToggleButton(ToggleButtonCfg{ID: "tb_off", Label: "Off",
				Variant: ButtonGhost, OnClick: func(EventCtx) {}}),
			ToggleButton(ToggleButtonCfg{ID: "tb_on", Label: "On",
				Variant: ButtonGhost, Selected: true,
				OnClick: func(EventCtx) {}}),
			ToggleButton(ToggleButtonCfg{ID: "tb_icon", Label: "B",
				Icon: IconCfg{Glyph: IconBold}, Selected: true,
				OnClick: func(EventCtx) {}}),
			ToggleButton(ToggleButtonCfg{ID: "tb_only",
				Icon:    IconCfg{Glyph: IconItalic},
				A11YCfg: A11YCfg{A11YLabel: "Italic"},
				OnClick: func(EventCtx) {}}),
		},
	})
}

// A button's icon is decoration: the a11y tree must not hold it as
// static text. Windows joins a button's static-text children into its
// name (uiaNameFromContent), so "Save" would read as "<glyph> Save".
func TestButtonIconHiddenFromA11Y(t *testing.T) {
	w := &Window{}
	l := generateViewLayout(Button(ButtonCfg{
		ID: "save", Label: "Save", Icon: IconCfg{Glyph: IconCheck},
		OnClick: noop}), w)
	var nodes []A11yNode
	var live []liveNode
	a11yCollect(&l, -1, &nodes, "", &live)
	for _, n := range nodes {
		if n.Role == AccessRoleStaticText && n.Label == IconCheck {
			t.Fatal("icon glyph is in the a11y tree as static text")
		}
	}
	var sawLabel bool
	for _, n := range nodes {
		if n.Role == AccessRoleStaticText && n.Label == "Save" {
			sawLabel = true
		}
	}
	if !sawLabel {
		t.Error("label text is missing from the a11y tree")
	}
}

// Padding, SizeBorder and Radius reach the button shape, with an
// explicit ID and with a generated one (#1707). Unset values take the
// same defaults as a plain Button.
func TestToggleButtonStylingFields(t *testing.T) {
	for _, id := range []string{"b", ""} {
		t.Run("id="+id, func(t *testing.T) {
			w := &Window{}
			got := generateViewLayout(ToggleButton(ToggleButtonCfg{
				ID: id, Label: "B", OnClick: noop,
				Padding:    PadAll(3),
				SizeBorder: BorderPx(4),
				Radius:     RadiusPx(5),
			}), w)
			if got.Shape.Padding != PadAll(3) {
				t.Errorf("Padding = %v", got.Shape.Padding)
			}
			if got.Shape.SizeBorder != 4 {
				t.Errorf("SizeBorder = %v, want 4", got.Shape.SizeBorder)
			}
			if got.Shape.Radius != 5 {
				t.Errorf("Radius = %v, want 5", got.Shape.Radius)
			}

			plain := generateViewLayout(Button(ButtonCfg{
				ID: "p", Label: "B", OnClick: noop}), w)
			unset := generateViewLayout(ToggleButton(ToggleButtonCfg{
				ID: id, Label: "B", OnClick: noop}), w)
			if unset.Shape.Padding != plain.Shape.Padding ||
				unset.Shape.SizeBorder != plain.Shape.SizeBorder ||
				unset.Shape.Radius != plain.Shape.Radius {
				t.Errorf("unset = %v/%v/%v, plain Button = %v/%v/%v",
					unset.Shape.Padding, unset.Shape.SizeBorder,
					unset.Shape.Radius, plain.Shape.Padding,
					plain.Shape.SizeBorder, plain.Shape.Radius)
			}
		})
	}
}
