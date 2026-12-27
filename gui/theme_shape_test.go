package gui

import (
	"math"
	"reflect"
	"testing"
)

// Per-widget theme settings (issue #754): each one changes one widget
// class only.

func TestButtonShapeRadius(t *testing.T) {
	base := ThemeMaker(themeDarkCfg)
	patched := base.WithChanges(func(c *ThemeCfg) { c.Button = WidgetShape{Radius: RadiusPx(2)} })

	if patched.id == base.id {
		t.Error("WithChanges reused the parent theme id")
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

func TestButtonShapeLeavesOtherWidgets(t *testing.T) {
	base := ThemeMaker(themeDarkCfg)
	patched := base.WithChanges(func(c *ThemeCfg) { c.Button = WidgetShape{Radius: RadiusPx(2)} })

	if patched.inputStyle != base.inputStyle {
		t.Error("Button settings moved inputStyle")
	}
	// DeepEqual: each build owns its shadows, so the pointers differ.
	if !reflect.DeepEqual(patched.selectStyle, base.selectStyle) {
		t.Error("Button settings moved selectStyle")
	}
	if !reflect.DeepEqual(patched.dialogStyle, base.dialogStyle) {
		t.Error("Button settings moved dialogStyle")
	}
	if patched.containerStyle != base.containerStyle {
		t.Error("Button settings moved containerStyle")
	}
	if patched.inputStyle.Radius != base.inputStyle.Radius {
		t.Errorf("input radius = %v, want %v",
			patched.inputStyle.Radius, base.inputStyle.Radius)
	}
}

func TestZeroShapeKeepsStyles(t *testing.T) {
	base := ThemeMaker(themeDarkCfg)
	patched := base.WithChanges(func(c *ThemeCfg) { c.Button = WidgetShape{} })

	if patched.buttonStyle != base.buttonStyle {
		t.Error("zero Button settings moved buttonStyle")
	}
	if patched.id == base.id {
		t.Error("WithChanges reused the parent theme id")
	}
}

// A NaN, infinite or negative length becomes 0 in the applied style,
// and stays 0 through a rebuild.
func TestShapeSanitizesLengths(t *testing.T) {
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	patched := ThemeMaker(themeDarkCfg).WithChanges(func(c *ThemeCfg) {
		c.Input = WidgetShape{
			Padding:    NewPadding(nan, -4, inf, 5),
			SizeBorder: BorderPx(-1),
			Radius:     RadiusPx(nan),
		}
	})
	want := NewPadding(0, 0, 0, 5)
	for name, theme := range map[string]Theme{
		"changed": patched,
		"rebuilt": patched.WithChanges(func(*ThemeCfg) {}),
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
}

func TestContainerShape(t *testing.T) {
	base := ThemeMaker(themeDarkCfg)
	patched := base.WithChanges(func(c *ThemeCfg) {
		c.Container = WidgetShape{
			Padding:    PadAll(3),
			SizeBorder: NoBorder,
			Radius:     RadiusPx(9),
		}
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
		t.Error("Container settings moved buttonStyle")
	}
}

func TestInputSelectDialogShape(t *testing.T) {
	base := ThemeMaker(themeDarkCfg)

	patchedInput := base.WithChanges(func(c *ThemeCfg) {
		c.Input = WidgetShape{
			Padding:    PadAll(3),
			SizeBorder: NoBorder,
			Radius:     RadiusPx(7),
		}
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
		t.Error("Input settings moved buttonStyle")
	}

	patchedSelect := base.WithChanges(func(c *ThemeCfg) { c.Select = WidgetShape{Radius: RadiusSmall} })
	if patchedSelect.selectStyle.Radius != 4 {
		t.Errorf("select radius = %v, want 4", patchedSelect.selectStyle.Radius)
	}
	if patchedSelect.inputStyle != base.inputStyle {
		t.Error("Select settings moved inputStyle")
	}

	patchedDialog := base.WithChanges(func(c *ThemeCfg) { c.Dialog = WidgetShape{Radius: RadiusMedium} })
	if patchedDialog.dialogStyle.Radius != 6 {
		t.Errorf("dialog radius = %v, want 6", patchedDialog.dialogStyle.Radius)
	}
	if patchedDialog.containerStyle != base.containerStyle {
		t.Error("Dialog settings moved containerStyle")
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
		patched := th.theme.WithChanges(func(c *ThemeCfg) { c.Button = WidgetShape{Radius: RadiusPx(2)} })
		name := c.name + "." + th.name
		t.Run(name, func(t *testing.T) {
			got := renderGolden(t, patched, c)
			checkGoldenFile(t, goldenDir, name, got)
		})
	}
}

// ThemeCfg.Menu (issue #1445) restyles every menu surface, so
// the test reads the shared menubarStyle the surfaces fill from.

func TestMenuShapeMovesMenubarStyle(t *testing.T) {
	base := ThemeMaker(themeDarkCfg)
	patched := base.WithChanges(func(c *ThemeCfg) {
		c.Menu = MenuShape{
			Padding:         PadAll(7),
			PaddingMenuItem: NewPadding(1, 2, 3, 4),
			SizeBorder:      BorderPx(3),
			Radius:          RadiusPx(9),
			RadiusMenuItem:  RadiusPx(5),
			SpacingItems:    SpacingPx(6),
		}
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
		t.Error("Menu settings moved the menubar strip's own radius or padding")
	}
	if patched.containerStyle != base.containerStyle {
		t.Error("Menu settings moved containerStyle")
	}
	if patched.id == base.id {
		t.Error("WithChanges reused the parent theme id")
	}
	if base.menubarStyle.radiusSubmenu == 9 {
		t.Error("patch leaked into the parent theme")
	}
}

func TestMenuShapeSanitizes(t *testing.T) {
	nan := float32(math.NaN())
	p := ThemeMaker(themeDarkCfg).WithChanges(func(c *ThemeCfg) {
		c.Menu = MenuShape{
			Padding:         NewPadding(nan, -1, 2, 2),
			PaddingMenuItem: NewPadding(-4, 0, 0, 0),
			SizeBorder:      BorderPx(-1),
			Radius:          RadiusPx(nan),
			RadiusMenuItem:  RadiusPx(-3),
			SpacingItems:    SpacingPx(nan),
		}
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

func TestMenuShapeZeroKeepsStyle(t *testing.T) {
	base := ThemeMaker(themeDarkCfg)
	if !reflect.DeepEqual(base.WithChanges(func(c *ThemeCfg) { c.Menu = MenuShape{} }).menubarStyle, base.menubarStyle) {
		t.Error("zero Menu settings moved menubarStyle")
	}
}

// installMenuShape installs a theme with the menu settings m as the app
// default and restores the prior one when the test ends.
func installMenuShape(t *testing.T, m MenuShape) {
	t.Helper()
	prior := currentDefaultTheme()
	t.Cleanup(func() { SetTheme(prior) })
	SetTheme(prior.WithChanges(func(c *ThemeCfg) { c.Menu = m }))
}

// Menubar fills its frame, border and pane radius from the patched
// style; a Cfg field still wins for that one bar.
func TestMenuShapeReachesMenubarDefaults(t *testing.T) {
	installMenuShape(t, MenuShape{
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
func TestMenuShapeReachesContextMenuDefaults(t *testing.T) {
	installMenuShape(t, MenuShape{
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
func TestMenuShapePaneRadiusAndOverride(t *testing.T) {
	installMenuShape(t, MenuShape{Radius: RadiusPx(11)})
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

// ContextMenuCfg.Radius rounds the top pane and every nested pane, so
// one Cfg value beats the theme for the whole menu.
func TestContextMenuRadiusReachesSubmenuPane(t *testing.T) {
	installMenuShape(t, MenuShape{Radius: RadiusPx(11)})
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

// A role in the settings resolves against the theme's own ladder, not a
// px frozen when the setting was made.
func TestMenuShapeRolesFollowLadder(t *testing.T) {
	th := ThemeMaker(themeDarkCfg).WithChanges(func(c *ThemeCfg) {
		c.Menu = MenuShape{
			Radius: RadiusLarge, RadiusMenuItem: RadiusMedium,
			SpacingItems: SpacingMedium,
		}
	})
	m := th.menubarStyle
	if m.radiusSubmenu != th.RadiusLarge || m.radiusMenuItem != th.RadiusMedium ||
		m.spacingSubmenu != th.SpacingMedium {
		t.Errorf("roles not resolved: %+v", m)
	}
}

// The border of ThemeCfg.Input reaches DataGridStyle.SizeBorderFilter so a grid's
// filter-row inputs match every other input, while leaving the grid's own
// cell border, filter padding and radius alone (issue #1507).
func TestInputShapeMovesDataGridFilterBorder(t *testing.T) {
	base := ThemeMaker(themeDarkCfg)
	patched := base.WithChanges(func(c *ThemeCfg) { c.Input = WidgetShape{SizeBorder: BorderPx(4)} })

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

	// NoBorder clears the filter input border; settings without SizeBorder
	// keeps the theme's border; a negative length sanitizes to 0.
	if got := base.WithChanges(func(c *ThemeCfg) { c.Input = WidgetShape{SizeBorder: NoBorder} }).dataGridStyle.SizeBorderFilter; got != 0 {
		t.Errorf("NoBorder: SizeBorderFilter = %v, want 0", got)
	}
	if got := base.WithChanges(func(c *ThemeCfg) { c.Input = WidgetShape{Padding: PadAll(3), Radius: RadiusPx(7)} }).dataGridStyle.SizeBorderFilter; got != base.dataGridStyle.SizeBorderFilter {
		t.Errorf("unset SizeBorder moved SizeBorderFilter to %v, want %v",
			got, base.dataGridStyle.SizeBorderFilter)
	}
	if got := base.WithChanges(func(c *ThemeCfg) { c.Input = WidgetShape{SizeBorder: BorderPx(-1)} }).dataGridStyle.SizeBorderFilter; got != 0 {
		t.Errorf("negative SizeBorder: SizeBorderFilter = %v, want 0", got)
	}

	// BorderThin resolves against the theme's own border ladder.
	thin := base.WithChanges(func(c *ThemeCfg) { c.Input = WidgetShape{SizeBorder: BorderThin} })
	if thin.dataGridStyle.SizeBorderFilter != thin.SizeBorder {
		t.Errorf("BorderThin: SizeBorderFilter = %v, want %v",
			thin.dataGridStyle.SizeBorderFilter, thin.SizeBorder)
	}
	if got := thin.WithChanges(func(c *ThemeCfg) { c.SizeBorder = 0 }).dataGridStyle.SizeBorderFilter; got != 0 {
		t.Errorf("BorderThin in a borderless theme: SizeBorderFilter = %v, want 0", got)
	}
}
