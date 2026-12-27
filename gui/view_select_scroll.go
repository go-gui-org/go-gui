package gui

// selectScrollTo scrolls the open dropdown so option idx is in view.
// It runs from the key handler, after generation (#1476).
func selectScrollTo(cfg *SelectCfg, scrollID string, idx int, w *Window) {
	// The open dropdown was laid out in the last frame, so its rows
	// have their real heights there: icons, section headings, and the
	// border of whatever theme built them (a Themed subtree too).
	if top, bottom, listH, ok := selectArrangedSpan(cfg, scrollID, idx, w); ok {
		scrollEnsureSpanVisible(scrollID, top, bottom, listH, w)
		return
	}
	// No laid-out dropdown yet: estimate the rows. Called from the key
	// handler, after generation: read the window's theme rather than
	// the frame-scoped style mirror.
	theme := w.Theme()
	rows := newSelectRowHeights(cfg, &theme, w)
	var top float32
	for i := range idx {
		top += rows.at(i)
	}
	bottom := top + rows.at(idx)
	scrollEnsureSpanVisible(scrollID, top, bottom,
		selectEstimatedListH(cfg, &theme), w)
}

// selectEstimatedListH is the visible height of a dropdown at its
// maximum height, for one not laid out yet: the height less its border
// and padding, as selectArrangedSpan measures a laid-out one. Without
// the padding the estimate was 12 px too tall, and a row scrolled to
// the bottom (type-ahead on a closed select) ended up clipped.
func selectEstimatedListH(cfg *SelectCfg, theme *Theme) float32 {
	return selectDropdownMaxH -
		2*cfg.SizeBorder.Or(theme.selectStyle.SizeBorder) -
		selectDropdownPadding(theme).Height()
}

// selectArrangedSpan reads row idx from the dropdown the last frame laid
// out. top and bottom are measured from the first row, so the current
// scroll offset, which moves every row by the same amount, cancels out.
// listH is the dropdown's inner height. ok is false when there is no
// such dropdown or row.
func selectArrangedSpan(
	cfg *SelectCfg, scrollID string, idx int, w *Window,
) (top, bottom, listH float32, ok bool) {
	if w == nil || idx < 0 || idx >= cfg.optionCount() {
		return 0, 0, 0, false
	}
	// A probe: the dropdown is absent until a frame lays it out.
	dd, found := w.layout.findByID(scrollID)
	if !found || dd.Shape == nil || idx >= len(dd.Children) {
		return 0, 0, 0, false
	}
	// The dropdown holds one child per option, in option order, with
	// section headings in place (selectView.GenerateLayout).
	first, row := dd.Children[0].Shape, dd.Children[idx].Shape
	if first == nil || row == nil {
		return 0, 0, 0, false
	}
	top = row.Y - first.Y
	bottom = top + row.Height
	s := dd.Shape
	listH = s.Height - s.Padding.Height() - 2*s.SizeBorder
	return top, bottom, listH, true
}

// selectRowHeights estimates the height of each dropdown row, for a
// dropdown not laid out yet. It matches the rows selectOptionView builds
// in the window's theme; section headings count as plain rows.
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
