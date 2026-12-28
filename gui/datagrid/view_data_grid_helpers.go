package datagrid

import (
	"math"
	"slices"
	"strconv"
	"strings"

	gg "github.com/go-gui-org/go-gui/gui"
)

// --- Helper functions ---

// dataGridOneLine returns s as a single-line Text shows it, each CR and
// LF a space (#1452), so a width measured from it fits what the cell
// draws. The measurer breaks a line there and returns the widest line.
func dataGridOneLine(s string) string {
	if !strings.ContainsAny(s, "\r\n") {
		return s
	}
	return strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' {
			return ' '
		}
		return r
	}, s)
}

// dataGridPlaceholderStyle is the placeholder of the grid's inputs:
// TextStyleFilter with the placeholder role's alpha on its color. The
// hue stays the caller's, the amount of quiet is the theme's. Like the
// input's text, it takes the grid's text size, not the theme's, so it
// fits where that text fits (issue #1456).
func dataGridPlaceholderStyle(cfg *DataGridCfg) gg.TextStyle {
	return dataGridQuietStyle(cfg, cfg.TextStyleFilter)
}

// dataGridCheckboxFit is the edge of a checkbox editor's box in a cell
// width wide, and the inset beside it. The box is a line of the cell's
// text high: about the theme's box with the theme's text, and never
// taller than the row, which fits that line. It is never wider than the
// cell leaves inside its borders and insets either: an editing cell
// does not clip, so a wider box would cover the next cell. With no
// width left after the insets, the box drops them: a Fixed box of size
// 0 would fit its content instead. It is at least 1 px.
func dataGridCheckboxFit(cfg *DataGridCfg, line, width float32) (float32, gg.Padding) {
	pad := cfg.PaddingCell.Or(gg.PaddingNone)
	inner := width - 2*cfg.SizeBorder.Or(0)
	if inner-pad.Width() < 1 {
		pad = gg.NewPadding(pad.Top, 0, pad.Bottom, 0)
	}
	return max(1, min(line, inner-pad.Width())), pad
}

// dataGridCheckStyle is the style of the check in a checkbox box px
// wide: the theme's text, 4 px smaller than the box, as the theme sizes
// its own box (at least 1 px: a 0 size draws at a fixed 14 px).
func dataGridCheckStyle(box float32) gg.TextStyle {
	s := gg.CurrentTheme().TextStyleDef
	s.Size = max(1, box-4)
	return s
}

// dataGridEditorBoolValue reports whether the checkbox editor shows a
// check for value. The column's own true and false values come first,
// so a column that writes "ja" also reads it back (#1533). Any other
// value falls back to the common spellings, so cells that hold "true"
// or "1" keep working. Case and surrounding spaces are ignored.
func dataGridEditorBoolValue(value, trueValue, falseValue string) bool {
	v := strings.TrimSpace(value)
	if strings.EqualFold(v, strings.TrimSpace(trueValue)) {
		return true
	}
	if strings.EqualFold(v, strings.TrimSpace(falseValue)) {
		return false
	}
	switch strings.ToLower(v) {
	case "1", "true", "yes", "y", "on":
		return true
	}
	return false
}

// dataGridQuietStyle is s with the placeholder role's alpha on its
// color.
func dataGridQuietStyle(cfg *DataGridCfg, s gg.TextStyle) gg.TextStyle {
	c := s.Color
	s.Color = gg.RGBA(c.R, c.G, c.B, cfg.placeholderAlpha)
	return s
}

func dataGridIndicatorTextStyle(base gg.TextStyle) gg.TextStyle {
	s := base
	s.Color = dataGridDimColor(base.Color)
	return s
}

// dataGridDimColor quiets c to the theme's secondary-text role.
//
// A sort/filter indicator is supporting text beside the column name, so
// it takes the shared role rather than a grid-local alpha (issue #335).
// Only the alpha is borrowed: the caller's own text color survives.
func dataGridDimColor(c gg.Color) gg.Color {
	alpha := gg.CurrentTheme().TextStyleSecondary.Color.A
	return gg.RGBA(c.R, c.G, c.B, alpha)
}

func dataGridRowID(row GridRow, idx int) string {
	if row.ID != "" {
		return row.ID
	}
	autoID := dataGridRowAutoID(row)
	if autoID != "" {
		return autoID
	}
	return strconv.Itoa(idx)
}

func dataGridRowAutoID(row GridRow) string {
	if len(row.Cells) == 0 {
		return ""
	}
	keys := make([]string, 0, len(row.Cells))
	for k := range row.Cells {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	h := gg.Fnv64Offset
	for i, key := range keys {
		if i > 0 {
			h = gg.Fnv64Byte(h, dataGridUnitSep[0])
		}
		h = gg.Fnv64Str(h, key)
		h = gg.Fnv64Byte(h, '=')
		h = gg.Fnv64Str(h, row.Cells[key])
	}
	// A row key, not a scope: it becomes a part of composed row IDs.
	return "__auto_" + zeroPadHex16(h) // ergonomics-audit:id-part
}

func dataGridHeight(cfg *DataGridCfg) float32 {
	if cfg.Height > 0 {
		return cfg.Height
	}
	if cfg.MaxHeight > 0 {
		return cfg.MaxHeight
	}
	return 0
}

// dataGridScrollViewportHeight is the height the scroll body shows rows
// in: the grid height less the chrome stacked outside it (the toolbar's
// toolbarLines lines, frozen header, frozen-top rows, pager) and the strip for
// the horizontal scrollbar. It is computed from Height or MaxHeight, for
// a Fit grid and for the first frame of other grids; later frames use
// the arranged body (see dataGridViewportAmend). Returns 0 when neither
// is set. Using the whole grid height let the
// selected row scroll below the visible body before the grid moved.
func dataGridScrollViewportHeight(cfg *DataGridCfg, pagerShown bool, toolbarLines, frozenTopRows int, rowHeight float32) float32 {
	h := dataGridHeight(cfg)
	if h <= 0 {
		return 0
	}
	h -= float32(toolbarLines) * dataGridToolbarLineHeight(cfg)
	h -= dataGridFrozenHeaderHeight(cfg)
	if frozenTopRows > 0 && rowHeight > 0 {
		h -= dataGridFrozenRowsHeight(cfg, frozenTopRows, rowHeight, 0)
	}
	if pagerShown {
		h -= dataGridPagerHeight(cfg)
	}
	h -= dataGridBodyStrip(cfg)
	return f32Max(0, h)
}

func dataGridPagerEnabled(cfg *DataGridCfg, pageCount int) bool {
	return cfg.PageSize > 0 && pageCount > 1
}

// dataGridPagerHeight is one row, and at least what the pager's
// controls need (issue #1456).
func dataGridPagerHeight(cfg *DataGridCfg) float32 {
	if cfg.RowHeight > 0 {
		return f32Max(cfg.RowHeight, cfg.pagerMin)
	}
	return f32Max(dataGridHeaderHeight(cfg), cfg.pagerMin)
}

// dataGridLineHeight is the height of one line of text in style.
// Without a text measurer the line is the text size.
func dataGridLineHeight(style gg.TextStyle, w *gg.Window) float32 {
	if tm := w.TextMeasurer(); tm != nil {
		if fh := tm.FontHeight(style); fh > 0 {
			return fh
		}
	}
	return style.Size
}

// dataGridColumnLineHeight is the line height of a column's own
// TextStyle, 0 without one. An empty style is measured as gg.Text
// draws it: as the theme's text style.
func dataGridColumnLineHeight(col *GridColumnCfg, w *gg.Window) float32 {
	if col.TextStyle == nil {
		return 0
	}
	style := *col.TextStyle
	if style == (gg.TextStyle{}) {
		style = gg.CurrentTheme().TextStyleDef
	}
	return dataGridLineHeight(style, w)
}

// dataGridFitHeights makes the row and the header at least as high as
// one line of their text with its padding and the cell's border at the
// top and the bottom: a height the app sets, or the 30 and 34 px of an
// unset one, grows when the text needs more. The header fits its own
// text only when it is shown. With GroupBy, a row also fits a line of
// the header text, which group rows show; with the row delete button,
// a line of the filter text, which its × shows. The filter row
// takes the header's height, so with ShowFilterRow the header also fits
// a line of the filter text with PaddingFilter and the borders of the
// cell and of its input. It also works out what a line of controls
// needs: in the toolbar one line of their text, their border and the
// gap around them; in the pager, whose controls have no border, the
// taller line of its texts and arrows and PaddingFilter; in a source
// grid's loading or error band, one line of its text and PaddingFilter.
// Each height is rounded up to whole device pixels (issue #1456).
func dataGridFitHeights(cfg *DataGridCfg, w *gg.Window) {
	scale := w.BackingScale
	border := 2 * cfg.SizeBorder.Or(0)
	headerLine := dataGridLineHeight(cfg.TextStyleHeader, w)
	filterLine := dataGridLineHeight(cfg.TextStyleFilter, w)
	padFilter := cfg.PaddingFilter.Or(gg.PaddingNone).Height()
	// A shown column's own TextStyle replaces the grid's in its cells. A
	// group row is one row high and shows header text.
	line := dataGridLineHeight(cfg.TextStyle, w)
	shown := false
	for i := range cfg.Columns {
		col := &cfg.Columns[i]
		if col.ID == "" || cfg.HiddenColumnIDs[col.ID] {
			continue
		}
		shown = true
		line = f32Max(line, dataGridColumnLineHeight(col, w))
	}
	if !shown { // every column hidden: the grid still shows one
		for _, col := range dataGridEffectiveColumns(cfg.Columns, cfg.ColumnOrder, cfg.HiddenColumnIDs) {
			line = f32Max(line, dataGridColumnLineHeight(&col, w))
		}
	}
	if len(cfg.GroupBy) > 0 {
		line = f32Max(line, headerLine)
	}
	// A source grid shows the × only when its source deletes; the fit
	// runs before the source is read, so it counts the × whenever the
	// grid allows delete.
	if dataGridCrudEnabled(cfg) && boolDefault(cfg.AllowDelete, true) {
		line = f32Max(line, filterLine)
	}
	cfg.RowHeight = f32Max(cfg.RowHeight,
		dataGridCeilPx(line+cfg.PaddingCell.Or(gg.PaddingNone).Height()+border, scale))
	var header float32
	if boolDefault(cfg.ShowHeader, true) {
		header = headerLine + cfg.PaddingHeader.Or(gg.PaddingNone).Height() + border
	}
	if cfg.ShowFilterRow {
		header = f32Max(header, filterLine+padFilter+border+2*cfg.SizeBorderFilter.Or(0))
	}
	cfg.HeaderHeight = f32Max(cfg.HeaderHeight, dataGridCeilPx(header, scale))
	// One read of the theme: CurrentTheme copies the whole value.
	th := gg.CurrentTheme()
	cfg.placeholderAlpha = th.TextStylePlaceholder.Color.A
	toolbarBorder := th.Cfg.SizeBorder
	if cfg.ShowQuickFilter { // the toolbar's only input
		toolbarBorder = f32Max(toolbarBorder, gg.CurrentDataGridStyle().SizeBorderFilter)
	}
	cfg.toolbarMin = dataGridCeilPx(filterLine+2*toolbarBorder+2*dataGridBarInset, scale)
	cfg.pagerMin = dataGridCeilPx(f32Max(filterLine, headerLine)+padFilter, scale)
	cfg.statusMin = dataGridCeilPx(filterLine+padFilter, scale)
}

// dataGridCeilPx rounds a height up to whole device pixels, so the
// lines between rows and bands stay on pixel edges. A hair over a whole
// pixel, from float noise, does not round up.
func dataGridCeilPx(v, scale float32) float32 {
	if !(v > 0) || !(scale > 0) || math.IsInf(float64(scale), 1) {
		return v
	}
	return float32(math.Ceil(float64(v*scale)-1e-3)) / scale
}

func dataGridPagerPadding(cfg *DataGridCfg) gg.Padding {
	pc := cfg.PaddingCell.Or(gg.PaddingNone)
	pf := cfg.PaddingFilter.Or(gg.PaddingNone)
	left := f32Max(pf.Left, pc.Left)
	right := f32Max(pf.Right, pc.Right)
	return gg.NewPadding(pf.Top, right, pf.Bottom, left)
}

func dataGridHeaderHeight(cfg *DataGridCfg) float32 {
	if cfg.HeaderHeight > 0 {
		return cfg.HeaderHeight
	}
	return cfg.RowHeight
}

func dataGridFilterHeight(cfg *DataGridCfg) float32 {
	return dataGridHeaderHeight(cfg)
}

func dataGridRowHeight(cfg *DataGridCfg, _ *gg.Window) float32 {
	if cfg.RowHeight > 0 {
		return cfg.RowHeight
	}
	return cfg.TextStyle.Size + cfg.PaddingCell.Or(gg.PaddingNone).Height() + cfg.SizeBorder.Or(0)
}

// dataGridStaticTopHeight is where the first display row starts in the
// scroll body: below the header and the filter row when they scroll
// with the rows, each overlapped by the next one (dataGridRowOverlap).
func dataGridStaticTopHeight(cfg *DataGridCfg, rowHeight float32, includeHeader bool) float32 {
	overlap := dataGridRowOverlap(cfg, rowHeight)
	top := float32(0)
	if includeHeader {
		top += dataGridHeaderHeight(cfg) - overlap
	}
	if cfg.ShowFilterRow && !dataGridFreezeHeader(cfg) {
		top += dataGridFilterHeight(cfg) - overlap
	}
	return top
}

// dataGridFreezeHeader reports whether the header and the filter row
// stay in place above the scrolling rows. They do unless FreezeHeader
// says false (issue #1451).
func dataGridFreezeHeader(cfg *DataGridCfg) bool {
	return boolDefault(cfg.FreezeHeader, true)
}

// dataGridFrozenHeaderHeight is the height of the band that holds a
// frozen header and filter row: each one's height, less the overlap
// between them, as rows overlap in the body (#1450). 0 when the header
// scrolls or neither is shown.
func dataGridFrozenHeaderHeight(cfg *DataGridCfg) float32 {
	if !dataGridFreezeHeader(cfg) {
		return 0
	}
	var h float32
	n := 0
	if boolDefault(cfg.ShowHeader, true) {
		h += dataGridHeaderHeight(cfg)
		n++
	}
	if cfg.ShowFilterRow {
		h += dataGridFilterHeight(cfg)
		n++
	}
	if n == 2 {
		h -= dataGridFrozenHeaderOverlap(cfg)
	}
	return h
}

// dataGridFrozenHeaderOverlap is how far the filter row reaches over the
// header in the frozen band: the rows' overlap, but none when the
// shorter of the two would step less than dataGridMinRowStep, as rows
// do not overlap then either. Past that the band shrank to nothing, or
// the filter row covered the whole header (#1451).
func dataGridFrozenHeaderOverlap(cfg *DataGridCfg) float32 {
	o := dataGridRowOverlap(cfg, dataGridRowHeight(cfg, nil))
	if o > 0 && min(dataGridHeaderHeight(cfg), dataGridFilterHeight(cfg))-o < dataGridMinRowStep {
		return 0
	}
	return o
}

// dataGridRowOverlap is how far each row of the scroll body, and of the
// frozen top rows, reaches over the one above it: one border width. The
// bottom line of a row and the top line of the next then land on the
// same pixels and draw as one line, as the cells of a row already do
// sideways (#1450). Rows do not overlap when the step from one row to
// the next would be below dataGridMinRowStep. Nor do they when a band
// of the header's height scrolls with the rows and is that short: the
// rows would start above the top of the scroll body, and gg.ListHeights
// counts a StaticTop below 0 as 0.
func dataGridRowOverlap(cfg *DataGridCfg, rowHeight float32) float32 {
	b := cfg.SizeBorder.Or(0)
	shortest := rowHeight
	if dataGridHeaderHeightInBody(cfg) {
		if header := dataGridHeaderHeight(cfg); header > 0 {
			shortest = min(shortest, header)
		}
	}
	if b <= 0 || shortest-b < dataGridMinRowStep {
		return 0
	}
	return b
}

// dataGridHeaderHeightInBody reports whether a band of the header's
// height scrolls with the rows: the header or the filter row, when the
// header is not frozen.
func dataGridHeaderHeightInBody(cfg *DataGridCfg) bool {
	return (boolDefault(cfg.ShowHeader, true) || cfg.ShowFilterRow) &&
		!dataGridFreezeHeader(cfg)
}

// dataGridMinRowStep is the smallest row step that gg.ListHeights takes
// as it is: it counts a RowHeight below 1 as 1. A shorter step would put
// the rows of the index scroll APIs below the rows on screen.
const dataGridMinRowStep = float32(1)

// dataGridBandRow builds a row that spans the grid: a group header or a
// status row. inner holds its fill, padding and content. The band draws
// no lines: the lines above and below it are those of the rows around
// it, which end at the last column. It overlaps the bottom line of the
// row above, as every row does (#1450), so its fill starts one border
// lower and that line stays in view. afterRow is false for the first
// band of the scroll body: no line is drawn above it there, so its fill
// starts at its top.
func dataGridBandRow(cfg *DataGridCfg, rowHeight float32, afterRow bool, inner gg.ContainerCfg) gg.View {
	inner.Sizing = gg.FillFill
	inner.SizeBorder = gg.NoBorder
	var inset float32
	if afterRow {
		inset = dataGridRowOverlap(cfg, rowHeight)
	}
	gridID := cfg.ID
	return gg.Row(gg.ContainerCfg{
		Height:      rowHeight,
		MinWidth:    cfg.pins.rowMin,
		Sizing:      gg.FillFixed,
		Color:       gg.ColorTransparent,
		ColorBorder: gg.ColorTransparent,
		SizeBorder:  gg.NoBorder,
		Padding:     gg.NewPadding(inset, 0, 0, 0),
		// A band is no double-click target. Not consumed, so the press
		// goes on as it did.
		OnClick: func(ctx gg.EventCtx) {
			dataGridForgetClicks(gridID, ctx.Window)
		},
		Content: []gg.View{gg.Row(inner)},
	})
}

// dataGridFrozenRowsHeight is the height of n frozen top rows that
// overlap like the rows of the body, plus the extra height of their
// expanded detail rows.
func dataGridFrozenRowsHeight(cfg *DataGridCfg, n int, rowHeight, extra float32) float32 {
	if n <= 0 {
		return 0
	}
	overlap := dataGridRowOverlap(cfg, rowHeight)
	return float32(n)*(rowHeight-overlap) + overlap + extra
}

func dataGridFocusID(cfg *DataGridCfg) string {
	return cfg.ID
}

func dataGridScrollID(cfg *DataGridCfg) string {
	return ScrollID(cfg.ID)
}

// dataGridVisibleRangeForScroll converts scroll position to
// the range of row indices to render.
func dataGridVisibleRangeForScroll(scrollY, viewportHeight float32, geom dataGridRowGeom, rowCount int, staticTop float32, buffer int) (int, int) {
	rowHeight := geom.rowHeight
	if rowCount == 0 || rowHeight <= 0 || viewportHeight <= 0 {
		return 0, -1
	}
	bodyScroll := max(scrollY-staticTop, 0)
	var first, last int
	if len(geom.details) == 0 {
		first = int(bodyScroll / rowHeight)
		last = first + int(viewportHeight/rowHeight) + 1
	} else {
		first = geom.indexAt(bodyScroll, rowCount)
		last = geom.indexAt(bodyScroll+viewportHeight, rowCount) + 1
	}
	firstVisible := max(first-buffer, 0)
	lastVisible := min(last+buffer, rowCount-1)
	firstVisible = min(firstVisible, lastVisible)
	return firstVisible, lastVisible
}

func dataGridDetailRowExpanded(cfg *DataGridCfg, rowID string) bool {
	return rowID != "" && cfg.DetailExpandedRowIDs[rowID]
}

func dataGridHasSource(cfg *DataGridCfg) bool {
	return cfg.DataSource != nil
}

// --- Page bounds ---

func dataGridPageBounds(totalRows, pageSize, requestedPage int) (start, end, pageIndex, pageCount int) {
	if totalRows <= 0 {
		return 0, 0, 0, 1
	}
	if pageSize <= 0 {
		return 0, totalRows, 0, 1
	}
	ps := min(pageSize, totalRows)
	pageCount = max(1, (totalRows+ps-1)/ps)
	pageIndex = max(0, min(pageCount-1, requestedPage))
	start = pageIndex * ps
	end = min(totalRows, start+ps)
	return
}

func dataGridPageRowIndices(start, end int) []int {
	if end <= start || start < 0 {
		return nil
	}
	indices := make([]int, 0, end-start)
	for idx := start; idx < end; idx++ {
		indices = append(indices, idx)
	}
	return indices
}

// dataGridPageRowIndicesShared returns the same list as
// dataGridPageRowIndices, cut from one 0..n-1 list the window keeps.
// Building the list fresh cost 8 bytes per row per frame, 800 KB on a
// 100,000-row grid that shows 30 of them.
//
// The list is never written once made: a longer one replaces it, and
// a slice handed out earlier keeps the old array. So callers may hold
// the result past the frame (the key handler does). The result's
// capacity ends at end, so an append copies rather than writing into
// the shared array.
func dataGridPageRowIndicesShared(start, end int, w *gg.Window) []int {
	if end <= start || start < 0 {
		return nil
	}
	sm := gg.StateMap[string, []int](w, nsDgRowIndices, 1)
	all, _ := sm.Get("")
	if len(all) < end {
		all = make([]int, end)
		for i := range all {
			all[i] = i
		}
		sm.Set("", all)
	}
	return all[start:end:end]
}

// dataGridVisibleRowIndices returns pageIndices, or every row when
// pageIndices is nil. Only nil means "no page list": an empty,
// non-nil slice is a real empty list, for example the scroll body
// when every row on the page is frozen at the top. Treating it as
// "all rows" showed the frozen rows twice, with rows from other pages.
func dataGridVisibleRowIndices(rowCount int, pageIndices []int) []int {
	if pageIndices != nil {
		return pageIndices
	}
	return dataGridPageRowIndices(0, max(0, rowCount))
}

func dataGridHasRowID(rows []GridRow, rowID string) bool {
	if rowID == "" {
		return false
	}
	for idx, row := range rows {
		if dataGridRowID(row, idx) == rowID {
			return true
		}
	}
	return false
}

func dataGridActiveRowIndex(rows []GridRow, selection GridSelection) int {
	res := dataGridActiveRowIndexStrict(rows, selection)
	if res >= 0 {
		return res
	}
	if len(rows) > 0 {
		return 0
	}
	return -1
}

func dataGridActiveRowIndexStrict(rows []GridRow, selection GridSelection) int {
	if len(rows) == 0 {
		return -1
	}
	hasActive := selection.ActiveRowID != ""
	hasSelected := len(selection.SelectedRowIDs) > 0
	if !hasActive && !hasSelected {
		return -1
	}
	firstSelected := -1
	for idx, row := range rows {
		id := dataGridRowID(row, idx)
		if hasActive && id == selection.ActiveRowID {
			return idx
		}
		if firstSelected < 0 && hasSelected && selection.SelectedRowIDs[id] {
			firstSelected = idx
		}
	}
	return firstSelected
}

func dataGridSelectedRows(rows []GridRow, selection GridSelection) []GridRow {
	if len(selection.SelectedRowIDs) == 0 {
		return nil
	}
	var selected []GridRow
	for idx, row := range rows {
		if selection.SelectedRowIDs[dataGridRowID(row, idx)] {
			selected = append(selected, row)
		}
	}
	return selected
}

// dataGridPageRows is the PageUp/PageDown step: the rows that fit in
// the scroll body's viewport (see dataGridScrollViewportHeight).
func dataGridPageRows(viewportH, rowHeight float32) int {
	if rowHeight <= 0 {
		return 1
	}
	page := int(viewportH / rowHeight)
	if page < 1 {
		return 1
	}
	return page
}

func dataGridEditingEnabled(cfg *DataGridCfg) bool {
	if cfg.OnCellEdit == nil && !cfg.ShowCRUDToolbar {
		return false
	}
	for _, col := range cfg.Columns {
		if col.Editable {
			return true
		}
	}
	return false
}

func dataGridCrudEnabled(cfg *DataGridCfg) bool {
	return cfg.ShowCRUDToolbar
}

// dataGridLineWidth gives a line width that is a whole number of device
// pixels, at least one, as layout does for a shape with gg.SnapRule. The width
// passes through when the scale is not known or broken.
func dataGridLineWidth(v, scale float32) float32 {
	if !(v > 0) || !(scale > 0) || math.IsInf(float64(scale), 1) {
		return v
	}
	return float32(max(1, math.Floor(float64(v*scale)+0.5))) / scale
}

// dataGridSnapBorder gives the grid's border the width that layout will draw.
// Cells, their negative spacing and the column math must all use it (#1436).
func dataGridSnapBorder(cfg *DataGridCfg, scale float32) {
	if b := cfg.SizeBorder.Or(0); b > 0 {
		cfg.SizeBorder = gg.BorderPx(dataGridLineWidth(b, scale))
	}
}

// dataGridCellSnap is the rule of a header, filter or data cell. Cells of a
// row overlap by their border, so they share the line between them. A cell with
// no border is a plain box, not a line.
func dataGridCellSnap(cfg *DataGridCfg) gg.SnapRule {
	if cfg.SizeBorder.Or(0) > 0 {
		return gg.SnapRuleX
	}
	return gg.SnapRuleNone
}

// boolDefault returns *p if non-nil, else def.
func boolDefault(p *bool, def bool) bool {
	if p != nil {
		return *p
	}
	return def
}
