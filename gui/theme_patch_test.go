package gui

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

// Per-widget theme overrides (issue #754). A patch changes one widget
// class, keeps a fresh theme id, and survives every rebuild path.

func TestThemeWithButtonRadius(t *testing.T) {
	base := ThemeMaker(themeDarkCfg)
	patched := base.With(ButtonPatch{Radius: RadiusPx(2)})

	if patched.id == base.id {
		t.Error("With reused the parent theme id")
	}
	for name, got := range map[string]float32{
		"buttonStyle":        patched.buttonStyle.Radius,
		"buttonStylePrimary": patched.buttonStylePrimary.Radius,
		"buttonStyleGhost":   patched.buttonStyleGhost.Radius,
		"buttonStyleDanger":  patched.buttonStyleDanger.Radius,
	} {
		if got != 2 {
			t.Errorf("%s.Radius = %v, want 2", name, got)
		}
	}
}

func TestThemeWithIsolation(t *testing.T) {
	base := ThemeMaker(themeDarkCfg)
	patched := base.With(ButtonPatch{Radius: RadiusPx(2)})

	if patched.inputStyle != base.inputStyle {
		t.Error("ButtonPatch moved inputStyle")
	}
	if patched.selectStyle != base.selectStyle {
		t.Error("ButtonPatch moved selectStyle")
	}
	if patched.dialogStyle != base.dialogStyle {
		t.Error("ButtonPatch moved dialogStyle")
	}
	if patched.containerStyle != base.containerStyle {
		t.Error("ButtonPatch moved containerStyle")
	}
	if patched.inputStyle.Radius != base.inputStyle.Radius {
		t.Errorf("input radius = %v, want %v",
			patched.inputStyle.Radius, base.inputStyle.Radius)
	}
}

func TestThemeWithZeroPatchKeepsStyles(t *testing.T) {
	base := ThemeMaker(themeDarkCfg)
	patched := base.With(ButtonPatch{})

	if patched.buttonStyle != base.buttonStyle {
		t.Error("zero ButtonPatch moved buttonStyle")
	}
	if patched.id == base.id {
		t.Error("With reused the parent theme id")
	}
}

func TestThemeWithPanicsOnUnknown(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("With did not panic on unknown patch type")
		}
	}()
	ThemeMaker(themeDarkCfg).With(themeExtSample{Tag: "x"})
}

// The panic names the wrong type, so the message points at the
// misspelled override. A nil patch panics too, not a nil deref.
func TestThemeWithPanicNamesType(t *testing.T) {
	for _, tc := range []struct {
		patch any
		want  string
	}{
		{themeExtSample{Tag: "x"}, "gui.themeExtSample"},
		{&ButtonPatch{}, "*gui.ButtonPatch"},
		{nil, "<nil>"},
	} {
		func() {
			defer func() {
				msg, _ := recover().(string)
				if !strings.Contains(msg, tc.want) {
					t.Errorf("panic = %q, want it to name %s", msg, tc.want)
				}
			}()
			ThemeMaker(themeDarkCfg).With(tc.patch)
		}()
	}
}

// A NaN, infinite or negative length becomes 0, both in the applied
// style and in the stored patch that rebuild paths re-apply.
func TestThemeWithSanitizesLengths(t *testing.T) {
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	patched := ThemeMaker(themeDarkCfg).With(InputPatch{
		Padding:    NewPadding(nan, -4, inf, 5),
		SizeBorder: BorderPx(-1),
		Radius:     RadiusPx(nan),
	})
	want := NewPadding(0, 0, 0, 5)
	for name, theme := range map[string]Theme{
		"With":        patched,
		"WithBorders": patched.WithBorders(true),
	} {
		st := theme.inputStyle
		if st.Padding != want {
			t.Errorf("%s: padding = %v, want %v", name, st.Padding, want)
		}
		if st.SizeBorder != 0 {
			t.Errorf("%s: border = %v, want 0", name, st.SizeBorder)
		}
		if st.Radius != 0 {
			t.Errorf("%s: radius = %v, want 0", name, st.Radius)
		}
	}
	stored, ok := Ext[InputPatch](patched)
	if !ok {
		t.Fatal("InputPatch not stored")
	}
	if r := stored.Radius.Or(-1); r != 0 {
		t.Errorf("stored radius = %v, want 0", r)
	}
}

func TestThemeWithOverwriteSameType(t *testing.T) {
	base := ThemeMaker(themeDarkCfg)
	first := base.With(ButtonPatch{Radius: RadiusPx(2)})
	second := first.With(ButtonPatch{Radius: RadiusPx(5)})

	if second.buttonStyle.Radius != 5 {
		t.Errorf("second radius = %v, want 5", second.buttonStyle.Radius)
	}
	if first.buttonStyle.Radius != 2 {
		t.Errorf("first radius = %v, want 2 (clone on write)", first.buttonStyle.Radius)
	}
}

func TestThemeWithReplacementRestoresOmittedGeometry(t *testing.T) {
	first := patchGeometry{Padding: PadAll(23), SizeBorder: BorderPx(12), Radius: RadiusPx(17)}
	next := patchGeometry{SizeBorder: NoBorder}
	base := ThemeMaker(themeDarkCfg)
	for _, tc := range []struct {
		name        string
		first, next any
		style       func(Theme) any
	}{
		{"button", ButtonPatch(first), ButtonPatch(next), func(t Theme) any {
			return [4]buttonStyle{t.buttonStyle, t.buttonStylePrimary, t.buttonStyleGhost, t.buttonStyleDanger}
		}},
		{"input", InputPatch(first), InputPatch(next), func(t Theme) any { return t.inputStyle }},
		{"select", SelectPatch(first), SelectPatch(next), func(t Theme) any { return t.selectStyle }},
		{"dialog", DialogPatch(first), DialogPatch(next), func(t Theme) any { return t.dialogStyle }},
		{"container", ContainerPatch(first), ContainerPatch(next), func(t Theme) any { return t.containerStyle }},
		{"menu", MenuPatch{
			Padding: first.Padding, SizeBorder: first.SizeBorder, Radius: first.Radius,
			PaddingMenuItem: PadAll(24), RadiusMenuItem: RadiusPx(18), SpacingItems: SpacingPx(19),
		}, MenuPatch{SizeBorder: next.SizeBorder}, func(t Theme) any { return t.menubarStyle }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parent := base.With(tc.first)
			replaced := parent.With(tc.next)
			direct := base.With(tc.next)
			if got, want := tc.style(replaced), tc.style(direct); !reflect.DeepEqual(got, want) {
				t.Errorf("replacement style = %+v, want %+v", got, want)
			}
			if got, want := tc.style(replaced.WithPadding(true)), tc.style(direct); !reflect.DeepEqual(got, want) {
				t.Errorf("rebuilt replacement style = %+v, want %+v", got, want)
			}
			if got, want := tc.style(parent), tc.style(base.With(tc.first)); !reflect.DeepEqual(got, want) {
				t.Errorf("parent style = %+v, want %+v", got, want)
			}
		})
	}
}

func TestThemeWithReplacementAfterRebuild(t *testing.T) {
	base := ThemeMaker(themeDarkCfg)
	patched := base.With(ButtonPatch{Padding: PadAll(10), SizeBorder: BorderPx(4), Radius: RadiusPx(12)}).
		With(InputPatch{Radius: RadiusPx(9)})
	colored := patched.WithColors(ColorOverrides{ColorInterior: Red})
	replacement := ButtonPatch{Padding: PadAll(3)}
	if got, want := colored.With(replacement).buttonStyle, base.
		WithColors(ColorOverrides{ColorInterior: Red}).With(replacement).buttonStyle; got != want {
		t.Errorf("replacement after recolor = %+v, want %+v", got, want)
	}

	for _, tc := range []struct {
		name string
		edit func(Theme) Theme
	}{
		{"padding", func(t Theme) Theme { return t.WithPadding(false) }},
		{"borders", func(t Theme) Theme { return t.WithBorders(false) }},
		{"font size", func(th Theme) Theme {
			out, err := th.AdjustFontSize(2, 1, 100)
			if err != nil {
				t.Fatal(err)
			}
			return out
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.edit(patched).With(replacement)
			want := tc.edit(base).With(replacement)
			if got.buttonStyle != want.buttonStyle {
				t.Errorf("button style = %+v, want %+v", got.buttonStyle, want.buttonStyle)
			}
			if got.inputStyle.Radius != 9 {
				t.Errorf("coexisting input radius = %v, want 9", got.inputStyle.Radius)
			}
		})
	}
	if got := patched.With(replacement).buttonStyle; got != base.With(replacement).buttonStyle {
		t.Error("rebuild changed the original theme's replacement baseline")
	}
}

func TestThemeWithEmptyReplacementRestoresCustomGeometry(t *testing.T) {
	base := ThemeDark.withInputStyle(inputStyle{SizeBorder: 7, Radius: 9})
	replaced := base.With(InputPatch{Padding: PadAll(11), SizeBorder: NoBorder, Radius: RadiusPx(2)}).
		With(InputPatch{})
	if replaced.inputStyle != base.inputStyle {
		t.Errorf("input style = %+v, want original %+v", replaced.inputStyle, base.inputStyle)
	}
}

func TestThemeWithCoexistingTypes(t *testing.T) {
	patched := ThemeMaker(themeDarkCfg).With(ButtonPatch{Radius: RadiusPx(2)}).
		With(InputPatch{Radius: RadiusPx(7)})

	if patched.buttonStyle.Radius != 2 {
		t.Errorf("button radius = %v, want 2", patched.buttonStyle.Radius)
	}
	if patched.inputStyle.Radius != 7 {
		t.Errorf("input radius = %v, want 7", patched.inputStyle.Radius)
	}
}

func TestThemeWithSurvivesRebuilds(t *testing.T) {
	base := ThemeMaker(themeDarkCfg).With(ButtonPatch{Radius: RadiusPx(2)})

	sized, err := base.AdjustFontSize(1, 1, 100)
	if err != nil {
		t.Fatalf("AdjustFontSize = %v", err)
	}
	rebuilt := []struct {
		name  string
		theme Theme
	}{
		{"WithColors", base.WithColors(ColorOverrides{})},
		{"WithPadding", base.WithPadding(false)},
		{"WithBorders", base.WithBorders(false)},
		{"AdjustFontSize", sized},
	}

	for _, r := range rebuilt {
		if r.theme.buttonStyle.Radius != 2 {
			t.Errorf("%s button radius = %v, want 2",
				r.name, r.theme.buttonStyle.Radius)
		}
		if r.theme.id == base.id {
			t.Errorf("%s reused the parent theme id", r.name)
		}
	}
}

func TestThemeWithSurvivesPaddingRestore(t *testing.T) {
	base := ThemeMaker(themeDarkCfg).With(ButtonPatch{Radius: RadiusPx(2)})
	restored := base.WithPadding(false).WithPadding(true)

	if restored.buttonStyle.Radius != 2 {
		t.Errorf("restored button radius = %v, want 2",
			restored.buttonStyle.Radius)
	}
}

func TestThemeWithContainerPatch(t *testing.T) {
	base := ThemeMaker(themeDarkCfg)
	patched := base.With(ContainerPatch{
		Padding:    PadAll(3),
		SizeBorder: NoBorder,
		Radius:     RadiusPx(9),
	})

	if patched.containerStyle.Padding != PadAll(3) {
		t.Errorf("container padding = %v, want %v",
			patched.containerStyle.Padding, PadAll(3))
	}
	if patched.containerStyle.SizeBorder != 0 {
		t.Errorf("container border = %v, want 0", patched.containerStyle.SizeBorder)
	}
	if patched.containerStyle.Radius != 9 {
		t.Errorf("container radius = %v, want 9", patched.containerStyle.Radius)
	}
	if patched.buttonStyle != base.buttonStyle {
		t.Error("ContainerPatch moved buttonStyle")
	}
}

func TestThemeWithOtherPatches(t *testing.T) {
	base := ThemeMaker(themeDarkCfg)

	patchedInput := base.With(InputPatch{
		Padding:    PadAll(3),
		SizeBorder: NoBorder,
		Radius:     RadiusPx(7),
	})
	if patchedInput.inputStyle.Padding != PadAll(3) {
		t.Errorf("input padding = %v, want %v",
			patchedInput.inputStyle.Padding, PadAll(3))
	}
	if patchedInput.inputStyle.SizeBorder != 0 {
		t.Errorf("input border = %v, want 0", patchedInput.inputStyle.SizeBorder)
	}
	if patchedInput.inputStyle.Radius != 7 {
		t.Errorf("input radius = %v, want 7", patchedInput.inputStyle.Radius)
	}
	if patchedInput.buttonStyle != base.buttonStyle {
		t.Error("InputPatch moved buttonStyle")
	}

	patchedSelect := base.With(SelectPatch{Radius: RadiusSmall})
	if patchedSelect.selectStyle.Radius != 4 {
		t.Errorf("select radius = %v, want 4", patchedSelect.selectStyle.Radius)
	}
	if patchedSelect.inputStyle != base.inputStyle {
		t.Error("SelectPatch moved inputStyle")
	}

	patchedDialog := base.With(DialogPatch{Radius: RadiusMedium})
	if patchedDialog.dialogStyle.Radius != 6 {
		t.Errorf("dialog radius = %v, want 6", patchedDialog.dialogStyle.Radius)
	}
	if patchedDialog.containerStyle != base.containerStyle {
		t.Error("DialogPatch moved containerStyle")
	}
}

// TestGoldenWidgetPatch records a patched button in both themes. The
// radius override must reach the rendered commands under dark and
// light alike.
func TestGoldenWidgetPatch(t *testing.T) {
	// renderGolden installs each theme globally through the frame
	// pipeline, so restore the theme afterwards: later tests read
	// the installed mirrors against ThemeDark.
	restoreTheme(t)
	build := func(*Window) View {
		return Button(ButtonCfg{
			ID:      "btn",
			Content: []View{Text(TextCfg{Text: "Save"})},
			OnClick: func(EventCtx) {},
		})
	}
	c := goldenCase{name: "button_patch", build: build}
	for _, th := range goldenThemes() {
		patched := th.theme.With(ButtonPatch{Radius: RadiusPx(2)})
		name := c.name + "." + th.name
		t.Run(name, func(t *testing.T) {
			got := renderGolden(t, patched, c)
			checkGoldenFile(t, goldenDir, name, got)
		})
	}
}

// MenuPatch (issue #1445). One patch restyles every menu surface, so
// the test reads the shared menubarStyle the surfaces fill from.

func TestThemeWithMenuPatchMovesMenubarStyle(t *testing.T) {
	base := ThemeMaker(themeDarkCfg)
	patched := base.With(MenuPatch{
		Padding:         PadAll(7),
		PaddingMenuItem: NewPadding(1, 2, 3, 4),
		SizeBorder:      BorderPx(3),
		Radius:          RadiusPx(9),
		RadiusMenuItem:  RadiusPx(5),
		SpacingItems:    SpacingPx(6),
	})

	s := patched.menubarStyle
	if s.paddingSubmenu != PadAll(7) {
		t.Errorf("paddingSubmenu = %v, want 7 all round", s.paddingSubmenu)
	}
	if s.paddingMenuItem != NewPadding(1, 2, 3, 4) {
		t.Errorf("paddingMenuItem = %v", s.paddingMenuItem)
	}
	if s.SizeBorder != 3 {
		t.Errorf("SizeBorder = %v, want 3", s.SizeBorder)
	}
	if s.radiusSubmenu != 9 {
		t.Errorf("radiusSubmenu = %v, want 9", s.radiusSubmenu)
	}
	if s.radiusMenuItem != 5 {
		t.Errorf("radiusMenuItem = %v, want 5", s.radiusMenuItem)
	}
	if s.spacingSubmenu != 6 {
		t.Errorf("spacingSubmenu = %v, want 6", s.spacingSubmenu)
	}
	if s.radiusBorder != base.menubarStyle.radiusBorder ||
		s.Padding != base.menubarStyle.Padding {
		t.Error("MenuPatch moved the menubar strip's own radius or padding")
	}
	if patched.containerStyle != base.containerStyle {
		t.Error("MenuPatch moved containerStyle")
	}
	if patched.id == base.id {
		t.Error("With reused the parent theme id")
	}
	if base.menubarStyle.radiusSubmenu == 9 {
		t.Error("patch leaked into the parent theme")
	}
}

func TestThemeWithMenuPatchSurvivesRebuilds(t *testing.T) {
	base := ThemeMaker(themeDarkCfg).With(MenuPatch{
		Padding:         PadAll(7),
		PaddingMenuItem: NewPadding(1, 2, 3, 4),
		SizeBorder:      BorderPx(3),
		Radius:          RadiusPx(9),
		RadiusMenuItem:  RadiusPx(5),
		SpacingItems:    SpacingPx(6),
	})
	sized, err := base.AdjustFontSize(1, 1, 100)
	if err != nil {
		t.Fatalf("AdjustFontSize = %v", err)
	}
	for name, th := range map[string]Theme{
		"WithColors":     base.WithColors(ColorOverrides{}),
		"WithPadding":    base.WithPadding(false),
		"WithBorders":    base.WithBorders(false),
		"AdjustFontSize": sized,
	} {
		m := th.menubarStyle
		if m.radiusMenuItem != 5 || m.radiusSubmenu != 9 ||
			m.SizeBorder != 3 || m.spacingSubmenu != 6 ||
			m.paddingSubmenu != PadAll(7) ||
			m.paddingMenuItem != NewPadding(1, 2, 3, 4) {
			t.Errorf("%s lost the menu patch: %+v", name, m)
		}
	}
}

func TestThemeWithMenuPatchSanitizes(t *testing.T) {
	nan := float32(math.NaN())
	p := ThemeMaker(themeDarkCfg).With(MenuPatch{
		Padding:         NewPadding(nan, -1, 2, 2),
		PaddingMenuItem: NewPadding(-4, 0, 0, 0),
		SizeBorder:      BorderPx(-1),
		Radius:          RadiusPx(nan),
		RadiusMenuItem:  RadiusPx(-3),
		SpacingItems:    SpacingPx(nan),
	})
	s := p.menubarStyle
	if s.paddingSubmenu != NewPadding(0, 0, 2, 2) {
		t.Errorf("paddingSubmenu = %v", s.paddingSubmenu)
	}
	if s.paddingMenuItem.Top != 0 {
		t.Errorf("paddingMenuItem.Top = %v, want 0", s.paddingMenuItem.Top)
	}
	if s.SizeBorder != 0 || s.radiusSubmenu != 0 || s.radiusMenuItem != 0 ||
		s.spacingSubmenu != 0 {
		t.Errorf("bad lengths not zeroed: %+v", s)
	}
}

func TestThemeWithMenuPatchZeroKeepsStyle(t *testing.T) {
	base := ThemeMaker(themeDarkCfg)
	if base.With(MenuPatch{}).menubarStyle != base.menubarStyle {
		t.Error("zero MenuPatch moved menubarStyle")
	}
}

// installMenuPatch installs a theme carrying p as the app default and
// restores the prior one when the test ends.
func installMenuPatch(t *testing.T, p MenuPatch) {
	t.Helper()
	prior := currentDefaultTheme()
	t.Cleanup(func() { SetTheme(prior) })
	SetTheme(prior.With(p))
}

// Menubar fills its frame, border and pane radius from the patched
// style; a Cfg field still wins for that one bar.
func TestMenuPatchReachesMenubarDefaults(t *testing.T) {
	installMenuPatch(t, MenuPatch{
		SizeBorder: BorderPx(3), Radius: RadiusPx(11),
		PaddingMenuItem: NewPadding(1, 2, 3, 4),
	})

	var cfg MenubarCfg
	applyMenubarDefaults(&cfg)
	if cfg.SizeBorder.Or(-1) != 3 {
		t.Errorf("bar SizeBorder = %v, want 3", cfg.SizeBorder.Or(-1))
	}
	if cfg.RadiusSubmenu.Or(-1) != 11 {
		t.Errorf("RadiusSubmenu = %v, want 11", cfg.RadiusSubmenu.Or(-1))
	}
	if cfg.PaddingMenuItem != NewPadding(1, 2, 3, 4) {
		t.Errorf("PaddingMenuItem = %v", cfg.PaddingMenuItem)
	}

	over := MenubarCfg{SizeBorder: BorderPx(1), RadiusSubmenu: RadiusPx(2)}
	applyMenubarDefaults(&over)
	if over.SizeBorder.Or(-1) != 1 || over.RadiusSubmenu.Or(-1) != 2 {
		t.Errorf("Cfg did not beat the patch: border=%v radius=%v",
			over.SizeBorder.Or(-1), over.RadiusSubmenu.Or(-1))
	}
}

// ContextMenu fills pane radius, item radius and spacing from the
// patched style; a Cfg field still wins.
func TestMenuPatchReachesContextMenuDefaults(t *testing.T) {
	installMenuPatch(t, MenuPatch{
		Radius: RadiusPx(11), RadiusMenuItem: RadiusPx(6),
		SpacingItems: SpacingPx(5),
	})

	var cfg ContextMenuCfg
	applyContextMenuDefaults(&cfg)
	if cfg.Radius.Or(-1) != 11 || cfg.RadiusMenuItem.Or(-1) != 6 ||
		cfg.SpacingSubmenu.Or(-1) != 5 {
		t.Errorf("radius=%v item=%v spacing=%v, want 11 6 5",
			cfg.Radius.Or(-1), cfg.RadiusMenuItem.Or(-1),
			cfg.SpacingSubmenu.Or(-1))
	}

	over := ContextMenuCfg{Radius: RadiusPx(2), RadiusMenuItem: RadiusPx(1)}
	applyContextMenuDefaults(&over)
	if over.Radius.Or(-1) != 2 || over.RadiusMenuItem.Or(-1) != 1 {
		t.Errorf("Cfg did not beat the patch: radius=%v item=%v",
			over.Radius.Or(-1), over.RadiusMenuItem.Or(-1))
	}
}

// A standalone menu pane takes the patched pane radius, and a Cfg
// RadiusBorder beats it.
func TestMenuPatchPaneRadiusAndOverride(t *testing.T) {
	installMenuPatch(t, MenuPatch{Radius: RadiusPx(11)})
	w := NewTestWindow(t, WindowCfg{})
	items := []MenuItemCfg{{ID: "a", Text: "A"}}

	for name, tc := range map[string]struct {
		cfg  MenubarCfg
		want float32
	}{
		"patch":    {MenubarCfg{ID: "m", Items: items}, 11},
		"override": {MenubarCfg{ID: "m", Items: items, RadiusBorder: RadiusPx(2)}, 2},
	} {
		got := menu(w, tc.cfg).GenerateLayout(w).Shape.Radius
		if got != tc.want {
			t.Errorf("%s: pane radius = %v, want %v", name, got, tc.want)
		}
	}
}

// A second MenuPatch replaces the first and a patch of another type
// coexists with it, like every other patch type.
func TestThemeWithMenuPatchReplaceAndCoexist(t *testing.T) {
	th := ThemeMaker(themeDarkCfg).
		With(MenuPatch{RadiusMenuItem: RadiusPx(5)}).
		With(ButtonPatch{Radius: RadiusPx(2)}).
		With(MenuPatch{RadiusMenuItem: RadiusPx(8)})

	if th.menubarStyle.radiusMenuItem != 8 {
		t.Errorf("radiusMenuItem = %v, want 8", th.menubarStyle.radiusMenuItem)
	}
	if th.buttonStyle.Radius != 2 {
		t.Errorf("button radius = %v, want 2", th.buttonStyle.Radius)
	}
}

// ContextMenuCfg.Radius rounds the top pane and every nested pane, so
// one Cfg value beats the patched theme for the whole menu.
func TestContextMenuRadiusReachesSubmenuPane(t *testing.T) {
	installMenuPatch(t, MenuPatch{Radius: RadiusPx(11)})
	w := NewTestWindow(t, WindowCfg{})
	cfg := ContextMenuCfg{
		ID:     "cm",
		Radius: RadiusPx(2),
		Items: []MenuItemCfg{
			{ID: "parent", Text: "Parent", Submenu: []MenuItemCfg{
				{ID: "child", Text: "Child"},
			}},
		},
	}
	applyContextMenuDefaults(&cfg)

	root := w.TestRender(func(w *Window) View {
		// Open the submenu: the menu's selection names its parent item.
		// Set inside the frame, which is where view state is live.
		popupID := w.EffID(ScopeID(cfg.ID, "popup"))
		StateMap[string, string](w, nsMenu, capModerate).Set(popupID, "parent")
		return contextMenuPopup(w, cfg, 0, 0)
	})
	var radii []float32
	var walk func(l *Layout)
	walk = func(l *Layout) {
		if l.Shape.Float && l.Shape.Radius > 0 && l.Shape.Color.IsSet() {
			radii = append(radii, l.Shape.Radius)
		}
		for i := range l.Children {
			walk(&l.Children[i])
		}
	}
	walk(root)
	if len(radii) < 2 {
		t.Fatalf("found %d floating panes, want the pane and its submenu: %v",
			len(radii), radii)
	}
	for _, r := range radii {
		if r != 2 {
			t.Errorf("pane radius = %v, want 2 (all panes: %v)", r, radii)
		}
	}
}

// A role in the patch resolves against the theme's own ladder, not a
// px frozen when the patch was made.
func TestThemeWithMenuPatchRolesFollowLadder(t *testing.T) {
	th := ThemeMaker(themeDarkCfg).With(MenuPatch{
		Radius: RadiusLarge, RadiusMenuItem: RadiusMedium,
		SpacingItems: SpacingMedium,
	})
	m := th.menubarStyle
	if m.radiusSubmenu != th.RadiusLarge || m.radiusMenuItem != th.RadiusMedium ||
		m.spacingSubmenu != th.SpacingMedium {
		t.Errorf("roles not resolved: %+v", m)
	}
}

// An InputPatch border reaches DataGridStyle.SizeBorderFilter so a grid's
// filter-row inputs match every other input, while leaving the grid's own
// cell border, filter padding and radius alone (issue #1507).
func TestThemeWithInputPatchMovesDataGridFilterBorder(t *testing.T) {
	base := ThemeMaker(themeDarkCfg)
	patched := base.With(InputPatch{SizeBorder: BorderPx(4)})

	if patched.inputStyle.SizeBorder != 4 {
		t.Fatalf("inputStyle.SizeBorder = %v, want 4", patched.inputStyle.SizeBorder)
	}
	if patched.dataGridStyle.SizeBorderFilter != 4 {
		t.Errorf("dataGridStyle.SizeBorderFilter = %v, want 4", patched.dataGridStyle.SizeBorderFilter)
	}
	if patched.dataGridStyle.SizeBorder != base.dataGridStyle.SizeBorder {
		t.Errorf("dataGridStyle.SizeBorder = %v, want %v",
			patched.dataGridStyle.SizeBorder, base.dataGridStyle.SizeBorder)
	}
	if patched.dataGridStyle.PaddingFilter != base.dataGridStyle.PaddingFilter {
		t.Errorf("dataGridStyle.PaddingFilter = %v, want %v",
			patched.dataGridStyle.PaddingFilter, base.dataGridStyle.PaddingFilter)
	}
	if patched.dataGridStyle.Radius != base.dataGridStyle.Radius {
		t.Errorf("dataGridStyle.Radius = %v, want %v",
			patched.dataGridStyle.Radius, base.dataGridStyle.Radius)
	}
	if base.dataGridStyle.SizeBorderFilter != 1 {
		t.Errorf("patch leaked into parent theme: SizeBorderFilter = %v, want 1",
			base.dataGridStyle.SizeBorderFilter)
	}

	// NoBorder clears the filter input border; a patch without SizeBorder
	// keeps the theme's border; a negative length sanitizes to 0.
	if got := base.With(InputPatch{SizeBorder: NoBorder}).dataGridStyle.SizeBorderFilter; got != 0 {
		t.Errorf("NoBorder: SizeBorderFilter = %v, want 0", got)
	}
	if got := base.With(InputPatch{Padding: PadAll(3), Radius: RadiusPx(7)}).dataGridStyle.SizeBorderFilter; got != base.dataGridStyle.SizeBorderFilter {
		t.Errorf("unset SizeBorder moved SizeBorderFilter to %v, want %v",
			got, base.dataGridStyle.SizeBorderFilter)
	}
	if got := base.With(InputPatch{SizeBorder: BorderPx(-1)}).dataGridStyle.SizeBorderFilter; got != 0 {
		t.Errorf("negative SizeBorder: SizeBorderFilter = %v, want 0", got)
	}

	// BorderThin resolves against the theme's own border ladder.
	thin := base.With(InputPatch{SizeBorder: BorderThin})
	if thin.dataGridStyle.SizeBorderFilter != thin.SizeBorder {
		t.Errorf("BorderThin: SizeBorderFilter = %v, want %v",
			thin.dataGridStyle.SizeBorderFilter, thin.SizeBorder)
	}
	if got := thin.WithBorders(false).dataGridStyle.SizeBorderFilter; got != 0 {
		t.Errorf("BorderThin + WithBorders(false): SizeBorderFilter = %v, want 0", got)
	}

	// A fixed-px InputPatch border survives every theme rebuild path.
	sized, err := patched.AdjustFontSize(1, 1, 100)
	if err != nil {
		t.Fatalf("AdjustFontSize = %v", err)
	}
	for name, th := range map[string]Theme{
		"WithColors":     patched.WithColors(ColorOverrides{}),
		"WithPadding":    patched.WithPadding(false),
		"WithBorders":    patched.WithBorders(false),
		"AdjustFontSize": sized,
	} {
		if th.dataGridStyle.SizeBorderFilter != 4 {
			t.Errorf("%s lost dataGridStyle.SizeBorderFilter = %v, want 4",
				name, th.dataGridStyle.SizeBorderFilter)
		}
	}

	// Replacing InputPatch updates SizeBorderFilter without mutating the prior theme.
	replaced := patched.With(InputPatch{SizeBorder: BorderPx(2)})
	if replaced.dataGridStyle.SizeBorderFilter != 2 {
		t.Errorf("replaced SizeBorderFilter = %v, want 2", replaced.dataGridStyle.SizeBorderFilter)
	}
	if patched.dataGridStyle.SizeBorderFilter != 4 {
		t.Errorf("replaced patch leaked into prior theme: %v", patched.dataGridStyle.SizeBorderFilter)
	}
}

// An InputPatch that leaves SizeBorder unset gives the filter row its
// original border back when it replaces one that set it, at once and
// after a rebuild (issues #1507, #1703).
func TestThemeWithInputPatchReplacementRestoresFilterBorder(t *testing.T) {
	base := ThemeDark
	want := base.dataGridStyle.SizeBorderFilter
	next := InputPatch{Padding: PadAll(3)}
	first := base.With(InputPatch{SizeBorder: BorderPx(4)})
	for name, th := range map[string]Theme{
		"replaced":                 first.With(next),
		"replaced, then rebuilt":   first.With(next).WithPadding(true),
		"rebuilt, then replaced":   first.WithPadding(true).With(next),
		"recolored, then replaced": first.WithColors(ColorOverrides{ColorInterior: Red}).With(next),
	} {
		if got := th.dataGridStyle.SizeBorderFilter; got != want {
			t.Errorf("%s: SizeBorderFilter = %v, want %v", name, got, want)
		}
	}
}
