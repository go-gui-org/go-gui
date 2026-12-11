package gui

// selectScrollTo scrolls the open dropdown so option idx is in view.
// It runs from the key handler, after generation (#1476).
func selectScrollTo(cfg *SelectCfg, scrollID string, idx int, w *Window) {
	// Called from the key handler, after generation: read the window's
	// theme rather than the frame-scoped style mirror.
	theme := w.Theme()
	rows := newSelectRowHeights(cfg, &theme, w)
	var top float32
	for i := range idx {
		top += rows.at(i)
	}
	bottom := top + rows.at(idx)
	listH := selectDropdownMaxH - 2*cfg.SizeBorder.Or(
		theme.selectStyle.SizeBorder)
	scrollEnsureSpanVisible(scrollID, top, bottom, listH, w)
}

// selectRowHeights gives the laid-out height of each dropdown row, so
// keyboard scroll matches the rows that selectOptionView builds.
type selectRowHeights struct {
	cfg      *SelectCfg
	w        *Window
	iconBase TextStyle
	rowH     float32 // a row with no icon
	insets   float32 // vertical padding and borders around the content
	n        int
}

func newSelectRowHeights(cfg *SelectCfg, theme *Theme, w *Window) selectRowHeights {
	// A row is two nested Rows (selectOptionView). The inner one has
	// PadVH(2, 0). Neither sets SizeBorder, so each takes the theme's
	// container border at the top and at the bottom. A bordered theme
	// (ThemeDark) adds 4 px per row this way.
	insets := 4 + 4*theme.containerStyle.SizeBorder
	// Measure when possible so keyboard scroll tracks the laid-out
	// rows under custom sizes; fall back to the nominal size with no
	// measurer (tests).
	textH := cfg.TextStyle.Size
	if w != nil && w.textMeasurer != nil {
		textH = w.textMeasurer.FontHeight(cfg.TextStyle)
	}
	return selectRowHeights{
		cfg:      cfg,
		w:        w,
		iconBase: textIconStyleFrom(theme.TextStyleIconMedium, cfg.TextStyle),
		rowH:     textH + insets,
		insets:   insets,
		n:        cfg.optionCount(),
	}
}

// at returns the height of row i. Rows are content-sized: a row whose
// option icon is taller than the label (IconCfg.Size) is taller than
// the rest (#1476). optionAt ignores Options when Items is set, and an
// Items row has no icon.
func (r *selectRowHeights) at(i int) float32 {
	if i >= r.n {
		return r.rowH
	}
	if icon := r.cfg.optionAt(i).Icon; !icon.isZero() {
		return max(r.rowH, iconSlotHeight(icon, r.iconBase, r.w)+r.insets)
	}
	return r.rowH
}
