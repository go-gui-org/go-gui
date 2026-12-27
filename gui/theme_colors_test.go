package gui

import "testing"

func TestRecolorNilPreservesDefaults(t *testing.T) {
	theme := ThemeDark
	updated := theme.WithChanges(func(c *ThemeCfg) {})
	if updated.ColorBackground != theme.ColorBackground {
		t.Error("nil override should preserve background")
	}
	if updated.buttonStyle.Colors.Base != theme.buttonStyle.Colors.Base {
		t.Error("nil override should preserve button color")
	}
}

func TestRecolorOverridesBackground(t *testing.T) {
	theme := ThemeDark
	newBg := Red
	updated := theme.WithChanges(func(c *ThemeCfg) { c.ColorBackground = newBg })
	if updated.ColorBackground != Red {
		t.Error("background should be overridden")
	}
}

func TestRecolorOverridesPropagates(t *testing.T) {
	theme := ThemeDark
	newInterior := Blue
	updated := theme.WithChanges(func(c *ThemeCfg) { c.ColorInterior = newInterior })
	if updated.buttonStyle.Colors.Base != Blue {
		t.Error("interior override should propagate to button color")
	}
	if updated.inputStyle.Colors.Base != Blue {
		t.Error("interior override should propagate to input color")
	}
	if updated.dataGridStyle.ColorBackground != Blue {
		t.Error("interior override should propagate to data grid background")
	}
}

func TestRecolorOverridesBorder(t *testing.T) {
	theme := ThemeDark
	newBorder := Green
	updated := theme.WithChanges(func(c *ThemeCfg) { c.ColorBorder = newBorder })
	if updated.ColorBorder != Green {
		t.Error("border should be overridden on theme")
	}
	if updated.buttonStyle.Colors.Border != Green {
		t.Error("border should propagate to button")
	}
	if updated.rectangleStyle.ColorBorder != Green {
		t.Error("border should propagate to rectangle")
	}
}

func TestRecolorSelectPropagates(t *testing.T) {
	theme := ThemeDark
	newSel := RGBA(255, 0, 255, 255)
	updated := theme.WithChanges(func(c *ThemeCfg) { c.ColorSelect = newSel })
	if updated.ColorSelect != newSel {
		t.Error("select should be overridden on theme")
	}
	if updated.radioStyle.Colors.Focus != newSel {
		t.Error("select should propagate to radio focus")
	}
}

// colorTextOnSelectByStyle collects the token across every style
// that draws text over a full select fill. One place to update when a
// style adopts the token. The list-like widgets paint the subtle wash
// now and need no paired text (visual-refresh §4.3); only the menu
// surface and the date picker's selected day still fill with the
// accent.
func colorTextOnSelectByStyle(t Theme) map[string]Color {
	return map[string]Color{
		"MenubarStyle":    t.menubarStyle.ColorTextOnSelect,
		"DatePickerStyle": t.datePickerStyle.ColorTextOnSelect,
	}
}

func TestRecolorTextOnSelectPropagates(t *testing.T) {
	theme := ThemeDark
	newTxt := RGBA(10, 20, 30, 255)
	updated := theme.WithChanges(func(c *ThemeCfg) { c.ColorTextOnSelect = newTxt })
	if updated.ColorTextOnSelect != newTxt {
		t.Error("text-on-select should be overridden on theme")
	}
	for name, got := range colorTextOnSelectByStyle(updated) {
		if got != newTxt {
			t.Errorf("%s.ColorTextOnSelect = %v, want %v",
				name, got, newTxt)
		}
	}
}

// An unset border-focus override keeps the theme's current value. Before
// the fix the fallback was ColorSelect, so any unrelated
// recolor clobbered a theme with an explicit focus border.
func TestRecolorPreservesBorderFocusWithoutOverride(t *testing.T) {
	cfg := baseDarkCfg()
	cfg.ColorSelect = RGBA(10, 20, 30, 255)
	cfg.ColorBorderFocus = RGBA(200, 100, 50, 255)
	theme := ThemeMaker(cfg)
	newBg := Red
	updated := theme.WithChanges(func(c *ThemeCfg) { c.ColorBackground = newBg })
	if updated.buttonStyle.Colors.BorderFocus != cfg.ColorBorderFocus {
		t.Errorf("ButtonStyle.ColorBorderFocus = %v, want %v",
			updated.buttonStyle.Colors.BorderFocus, cfg.ColorBorderFocus)
	}
	if updated.inputStyle.Colors.BorderFocus != cfg.ColorBorderFocus {
		t.Errorf("InputStyle.ColorBorderFocus = %v, want %v",
			updated.inputStyle.Colors.BorderFocus, cfg.ColorBorderFocus)
	}
}

// WithChanges stamps a fresh id like every with*Style helper, so the
// install fast path reinstalls instead of keeping stale mirrors.
func TestRecolorStampsFreshID(t *testing.T) {
	theme := ThemeMaker(baseDarkCfg())
	updated := theme.WithChanges(func(c *ThemeCfg) {})
	if updated.id == 0 {
		t.Error("id = 0, want a fresh stamped id")
	}
	if updated.id == theme.id {
		t.Error("WithChanges reused the parent id, want a fresh one")
	}
}

// An explicit fully-transparent override stays honorable instead of
// reading as "unset".
func TestRecolorTransparentOverrideWins(t *testing.T) {
	theme := ThemeMaker(baseDarkCfg())
	updated := theme.WithChanges(func(c *ThemeCfg) { c.ColorBorderFocus = ColorTransparent })
	if updated.buttonStyle.Colors.BorderFocus != ColorTransparent {
		t.Errorf("border focus = %v, want transparent %v",
			updated.buttonStyle.Colors.BorderFocus, ColorTransparent)
	}
}

// Semantic overrides fan out to the toast, badge and danger button;
// an explicit subtle wash wins over the re-derived one.
func TestRecolorSemanticFanOut(t *testing.T) {
	theme := ThemeMaker(baseDarkCfg())
	newErr := RGB(200, 30, 30)
	updated := theme.WithChanges(func(c *ThemeCfg) { c.ColorError = newErr })
	if updated.toastStyle.ColorError != newErr {
		t.Errorf("toast error = %v, want %v",
			updated.toastStyle.ColorError, newErr)
	}
	if updated.badgeStyle.ColorError != newErr {
		t.Errorf("badge error = %v, want %v",
			updated.badgeStyle.ColorError, newErr)
	}
	if updated.buttonStyleDanger.Colors.Base != newErr {
		t.Errorf("danger button = %v, want %v",
			updated.buttonStyleDanger.Colors.Base, newErr)
	}
	if updated.ColorErrorSubtle == theme.ColorErrorSubtle {
		t.Error("error subtle did not re-derive from the new error color")
	}

	explicit := RGBA(1, 2, 3, 40)
	updated = theme.WithChanges(func(c *ThemeCfg) {
		c.ColorError = newErr
		c.ColorErrorSubtle = explicit
	})
	if updated.ColorErrorSubtle != explicit {
		t.Errorf("error subtle = %v, want explicit %v",
			updated.ColorErrorSubtle, explicit)
	}
}

// The data grid's resize handle paints nothing by default: only the
// cursor shows it. A recolor keeps it transparent (#1474).
func TestDataGridResizeHandleTransparent(t *testing.T) {
	for name, theme := range map[string]Theme{
		"dark":           ThemeDark,
		"light":          ThemeLight,
		"dark recolored": ThemeDark.WithChanges(func(c *ThemeCfg) { c.ColorBorder, c.ColorSelect = Green, Blue }),
	} {
		got := theme.dataGridStyle.ColorsResize
		if got.Base != ColorTransparent || got.Click != ColorTransparent {
			t.Errorf("%s: ColorsResize Base %v, Click %v, want transparent",
				name, got.Base, got.Click)
		}
	}
}
