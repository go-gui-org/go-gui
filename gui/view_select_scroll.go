package gui

// selectScrollTo scrolls the open dropdown so option idx is in view.
// It runs from the key handler, after generation (#1476).
func selectScrollTo(cfg *SelectCfg, scrollID string, idx int, w *Window) {
	// Mirror the dropdown row's vertical insets (inner PadVH(2, 0)):
	// the laid-out row is text height + 4. Measure when possible so
	// keyboard scroll tracks the laid-out rows under custom sizes;
	// fall back to the nominal size with no measurer (tests).
	rowH := cfg.TextStyle.Size + 4
	if w != nil && w.textMeasurer != nil {
		rowH = w.textMeasurer.FontHeight(cfg.TextStyle) + 4
	}
	// Called from the key handler, after generation: read the window's
	// theme rather than the frame-scoped style mirror.
	theme := w.Theme()
	// Rows are content-sized: a row whose option icon is taller than
	// the label (IconCfg.Size) is taller than the rest (#1476). Add up
	// each row's own height. optionAt ignores Options when Items is
	// set, and an Items row has no icon.
	iconBase := textIconStyleFrom(theme.TextStyleIconMedium, cfg.TextStyle)
	n := cfg.optionCount()
	optionH := func(i int) float32 {
		if i >= n {
			return rowH
		}
		if icon := cfg.optionAt(i).Icon; !icon.isZero() {
			return max(rowH, iconSlotHeight(icon, iconBase, w)+4)
		}
		return rowH
	}
	var top float32
	for i := range idx {
		top += optionH(i)
	}
	bottom := top + optionH(idx)
	listH := selectDropdownMaxH - 2*cfg.SizeBorder.Or(
		theme.selectStyle.SizeBorder)
	scrollEnsureSpanVisible(scrollID, top, bottom, listH, w)
}
