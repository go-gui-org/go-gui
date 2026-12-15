package datagrid

import (
	"math"
	"slices"
	"strconv"
	"strings"

	gg "github.com/go-gui-org/go-gui/gui"
)

// --- FNV-1a helpers (64-bit, presentation cache) ---

// dataGridFnv64U64 mixes val into h as one 64-bit word: one xor and one
// multiply, not eight byte steps. The presentation signature calls it once
// per visible row, so at 100k rows the byte-wise form was about a third of
// the frame. The digest only keys an in-memory cache, so it does not need to
// match byte-wise FNV-1a; it only needs to change when the index changes.
func dataGridFnv64U64(h, val uint64) uint64 {
	return (h ^ val) * gg.Fnv64Prime
}

func dataGridFnv64NumberFormat(h uint64, n gg.NumberFormat) uint64 {
	for _, r := range [...]rune{n.DecimalSep, n.GroupSep, n.MinusSign} {
		h = dataGridFnv64U64(h, uint64(r))
	}
	for _, size := range n.GroupSizes {
		h = dataGridFnv64U64(h, uint64(size))
	}
	return h
}

// --- Presentation building ---

func dataGridCachedPresentation(cfg *DataGridCfg, columns []GridColumnCfg, rowIndices []int, w *gg.Window) dataGridPresentation {
	groupCols := dataGridGroupColumns(cfg.GroupBy, columns)
	valueCols := dataGridPresentationValueCols(groupCols, cfg.Aggregates)
	visibleIndices := dataGridVisibleRowIndices(len(cfg.Rows), rowIndices)
	// Titles only feed the grouped/aggregated signature slow path:
	// building the map before the hit check below would tax every
	// cache hit with an allocation it never uses.
	var groupTitles map[string]string
	if len(groupCols) > 0 || len(cfg.Aggregates) > 0 {
		groupTitles = dataGridGroupTitles(columns)
	}
	// One read for the signature and the totals. Any goroutine may switch
	// the locale: a second read could store the totals of one locale under
	// the signature of another, and they would stay.
	loc := gg.CurrentLocale()
	signature := dataGridPresentationSignature(cfg, columns, visibleIndices, groupCols, valueCols, groupTitles, loc)
	dgPC := gg.StateMap[string, dataGridPresentationCache](w, nsDgPresentation, capModerate)
	if cached, ok := dgPC.Get(cfg.ID); ok {
		if cached.Signature == signature {
			return dataGridPresentation{
				Rows:          cached.Rows,
				DataToDisplay: cached.DataToDisplay,
				Details:       cached.Details,
			}
		}
	}
	var groupRanges map[string]int
	if len(groupCols) > 0 && len(visibleIndices) > 0 {
		groupRanges = dataGridGroupRanges(cfg.Rows, visibleIndices, groupCols,
			dataGridGroupDateCols(groupCols, columns))
	} else {
		groupRanges = map[string]int{}
	}
	pres := dataGridPresentationRowsWithGroupRanges(cfg, columns, visibleIndices, groupCols, groupRanges, groupTitles, loc)
	dgPC.Set(cfg.ID, dataGridPresentationCache{
		Signature:     signature,
		Rows:          pres.Rows,
		DataToDisplay: pres.DataToDisplay,
		Details:       pres.Details,
		GroupRanges:   groupRanges,
		GroupCols:     groupCols,
	})
	return pres
}

func dataGridPresentationSignature(cfg *DataGridCfg, columns []GridColumnCfg, visibleIndices []int, groupCols []string, valueCols []string, groupTitles map[string]string, loc gg.Locale) uint64 {
	h := gg.Fnv64Offset
	if len(groupCols) == 0 && len(cfg.Aggregates) == 0 && cfg.DetailRowView == nil {
		h = gg.Fnv64Str(h, cfg.ID)
		h = gg.Fnv64Byte(h, 0x1e)
		for _, idx := range visibleIndices {
			h = dataGridFnv64U64(h, uint64(idx))
			h = gg.Fnv64Byte(h, 0x1f)
			row := cfg.Rows[idx]
			if row.ID != "" {
				h = gg.Fnv64Str(h, row.ID)
			}
			h = gg.Fnv64Byte(h, 0x1f)
		}
		return h
	}
	h = gg.Fnv64Str(h, cfg.ID)
	h = gg.Fnv64Byte(h, 0x1e)
	for _, idx := range visibleIndices {
		h = dataGridFnv64U64(h, uint64(idx))
		h = gg.Fnv64Byte(h, 0x1f)
	}
	h = gg.Fnv64Byte(h, 0x1e)
	for _, colID := range groupCols {
		h = gg.Fnv64Str(h, colID)
		h = gg.Fnv64Byte(h, 0x1f)
		h = gg.Fnv64Str(h, groupTitles[colID])
		h = gg.Fnv64Byte(h, 0x1f)
		// A date column groups by day: a column that becomes one, or
		// stops being one, groups its rows anew.
		if dataGridIsDateCol(columns, colID) {
			h = gg.Fnv64Byte(h, 'd')
		}
	}
	h = gg.Fnv64Byte(h, 0x1e)
	for _, agg := range cfg.Aggregates {
		h = gg.Fnv64Str(h, agg.ColID)
		h = gg.Fnv64Byte(h, 0x1f)
		h = gg.Fnv64Byte(h, byte(agg.Op))
		h = gg.Fnv64Byte(h, 0x1f)
		name, title := dataGridAggregateNames(agg, cfg.Columns, loc)
		h = gg.Fnv64Str(h, name)
		h = gg.Fnv64Byte(h, 0x1f)
		h = gg.Fnv64Str(h, title)
		h = gg.Fnv64Byte(h, 0x1f)
	}
	// The cached rows hold the totals as text, with their names, so
	// another language, column title or number format makes them anew.
	if len(cfg.Aggregates) > 0 {
		h = dataGridFnv64NumberFormat(h, loc.Number)
	}
	detailEnabled := cfg.DetailRowView != nil
	if detailEnabled {
		h = gg.Fnv64Byte(h, '1')
	} else {
		h = gg.Fnv64Byte(h, '0')
	}
	for _, rowIdx := range visibleIndices {
		row := cfg.Rows[rowIdx]
		rowID := dataGridRowID(row, rowIdx)
		h = gg.Fnv64Byte(h, 0x1e)
		h = dataGridFnv64U64(h, uint64(rowIdx))
		h = gg.Fnv64Byte(h, 0x1f)
		h = gg.Fnv64Str(h, rowID)
		h = gg.Fnv64Byte(h, 0x1f)
		if detailEnabled && dataGridDetailRowExpanded(cfg, rowID) {
			h = gg.Fnv64Byte(h, '1')
		} else {
			h = gg.Fnv64Byte(h, '0')
		}
		for _, colID := range valueCols {
			h = gg.Fnv64Byte(h, 0x1f)
			h = gg.Fnv64Str(h, colID)
			h = gg.Fnv64Byte(h, '=')
			h = gg.Fnv64Str(h, row.Cells[colID])
		}
	}
	return h
}

func dataGridPresentationValueCols(groupCols []string, aggregates []GridAggregateCfg) []string {
	seen := map[string]bool{}
	cols := make([]string, 0, len(groupCols)+len(aggregates))
	for _, colID := range groupCols {
		if colID == "" || seen[colID] {
			continue
		}
		seen[colID] = true
		cols = append(cols, colID)
	}
	for _, agg := range aggregates {
		if agg.Op == GridAggregateCount || agg.ColID == "" || seen[agg.ColID] {
			continue
		}
		seen[agg.ColID] = true
		cols = append(cols, agg.ColID)
	}
	slices.Sort(cols)
	return cols
}

func dataGridPresentationRows(cfg *DataGridCfg, columns []GridColumnCfg, rowIndices []int) dataGridPresentation {
	visibleIndices := dataGridVisibleRowIndices(len(cfg.Rows), rowIndices)
	groupCols := dataGridGroupColumns(cfg.GroupBy, columns)
	groupTitles := dataGridGroupTitles(columns)
	var groupRanges map[string]int
	if len(groupCols) > 0 && len(visibleIndices) > 0 {
		groupRanges = dataGridGroupRanges(cfg.Rows, visibleIndices, groupCols,
			dataGridGroupDateCols(groupCols, columns))
	} else {
		groupRanges = map[string]int{}
	}
	return dataGridPresentationRowsWithGroupRanges(cfg, columns, visibleIndices, groupCols, groupRanges, groupTitles, gg.CurrentLocale())
}

func dataGridPresentationRowsWithGroupRanges(cfg *DataGridCfg, columns []GridColumnCfg, visibleIndices []int, groupCols []string, groupRanges map[string]int, groupTitles map[string]string, loc gg.Locale) dataGridPresentation {
	rows := make([]dataGridDisplayRow, 0, len(visibleIndices)+8)
	dataToDisplay := make(map[int]int, len(visibleIndices))
	var details []int
	if len(groupCols) == 0 || len(visibleIndices) == 0 {
		for _, rowIdx := range visibleIndices {
			row := cfg.Rows[rowIdx]
			dataToDisplay[rowIdx] = len(rows)
			rows = append(rows, dataGridDisplayRow{
				Kind:       dataGridDisplayRowData,
				DataRowIdx: rowIdx,
			})
			if cfg.DetailRowView != nil && dataGridDetailRowExpanded(cfg, dataGridRowID(row, rowIdx)) {
				details = append(details, len(rows))
				rows = append(rows, dataGridDisplayRow{
					Kind:       dataGridDisplayRowDetail,
					DataRowIdx: rowIdx,
				})
			}
		}
		return dataGridPresentation{Rows: rows, DataToDisplay: dataToDisplay, Details: details}
	}

	// A group header shows the value of its group's first row; rows
	// stay in one group while their keys match (dataGridGroupKey).
	isDate := dataGridGroupDateCols(groupCols, columns)
	prevKeys := make([]string, len(groupCols))
	keys := make([]string, len(groupCols))
	values := make([]string, len(groupCols))
	hasPrev := false

	for localIdx, rowIdx := range visibleIndices {
		row := cfg.Rows[rowIdx]
		for i, colID := range groupCols {
			values[i] = row.Cells[colID]
			keys[i] = dataGridGroupKey(row, colID, isDate, i)
		}
		changeDepth := -1
		if !hasPrev {
			changeDepth = 0
		} else {
			for depth, key := range keys {
				if key != prevKeys[depth] {
					changeDepth = depth
					break
				}
			}
		}
		if changeDepth >= 0 {
			for depth := changeDepth; depth < len(groupCols); depth++ {
				colID := groupCols[depth]
				rangeEndLocal, ok := groupRanges[dataGridGroupRangeKey(depth, localIdx)]
				if !ok {
					rangeEndLocal = localIdx
				}
				// groupRanges can come from the presentation cache; keep
				// the slice below in bounds even if it disagrees.
				rangeEndLocal = max(localIdx, min(rangeEndLocal, len(visibleIndices)-1))
				count := max(0, rangeEndLocal-localIdx+1)
				rows = append(rows, dataGridDisplayRow{
					Kind:          dataGridDisplayRowGroupHeader,
					GroupColID:    colID,
					GroupValue:    values[depth],
					GroupColTitle: groupTitles[colID],
					GroupDepth:    depth,
					GroupCount:    count,
					// Aggregate the group's visible rows, not the data
					// range rowIdx..rangeEnd: frozen-top rows are cut out
					// of visibleIndices and must not be counted.
					AggregateText: dataGridGroupAggregateText(cfg, visibleIndices[localIdx:rangeEndLocal+1], loc),
				})
			}
		}
		dataToDisplay[rowIdx] = len(rows)
		rows = append(rows, dataGridDisplayRow{
			Kind:       dataGridDisplayRowData,
			DataRowIdx: rowIdx,
		})
		if cfg.DetailRowView != nil && dataGridDetailRowExpanded(cfg, dataGridRowID(row, rowIdx)) {
			details = append(details, len(rows))
			rows = append(rows, dataGridDisplayRow{
				Kind:       dataGridDisplayRowDetail,
				DataRowIdx: rowIdx,
			})
		}
		copy(prevKeys, keys)
		hasPrev = true
	}
	return dataGridPresentation{Rows: rows, DataToDisplay: dataToDisplay, Details: details}
}

func dataGridGroupColumns(groupBy []string, columns []GridColumnCfg) []string {
	if len(groupBy) == 0 {
		return nil
	}
	available := map[string]bool{}
	for _, col := range columns {
		if col.ID != "" {
			available[col.ID] = true
		}
	}
	seen := map[string]bool{}
	cols := make([]string, 0, len(groupBy))
	for _, colID := range groupBy {
		if colID == "" || seen[colID] || !available[colID] {
			continue
		}
		seen[colID] = true
		cols = append(cols, colID)
	}
	return cols
}

func dataGridGroupTitles(columns []GridColumnCfg) map[string]string {
	titles := make(map[string]string, len(columns))
	for _, col := range columns {
		if col.ID != "" {
			titles[col.ID] = col.Title
		}
	}
	return titles
}

func dataGridGroupRangeKey(depth, startIdx int) string {
	return strconv.Itoa(depth) + ":" + strconv.Itoa(startIdx)
}

// dataGridGroupRanges maps each group's start to its last row. isDate,
// from dataGridGroupDateCols, marks the group columns that group by day.
func dataGridGroupRanges(rows []GridRow, indices []int, groupCols []string, isDate []bool) map[string]int {
	ranges := map[string]int{}
	if len(indices) == 0 || len(groupCols) == 0 {
		return ranges
	}
	starts := make([]int, len(groupCols))
	values := make([]string, len(groupCols))
	for depth, colID := range groupCols {
		values[depth] = dataGridGroupKey(rows[indices[0]], colID, isDate, depth)
	}
	for i := 1; i < len(indices); i++ {
		row := rows[indices[i]]
		changeDepth := -1
		for depth, colID := range groupCols {
			if dataGridGroupKey(row, colID, isDate, depth) != values[depth] {
				changeDepth = depth
				break
			}
		}
		if changeDepth < 0 {
			continue
		}
		for depth := len(groupCols) - 1; depth >= changeDepth; depth-- {
			ranges[dataGridGroupRangeKey(depth, starts[depth])] = i - 1
		}
		for dep := changeDepth; dep < len(groupCols); dep++ {
			starts[dep] = i
			values[dep] = dataGridGroupKey(row, groupCols[dep], isDate, dep)
		}
	}
	last := len(indices) - 1
	for depth := range slices.Backward(groupCols) {
		ranges[dataGridGroupRangeKey(depth, starts[depth])] = last
	}
	return ranges
}

func dataGridGroupAggregateText(cfg *DataGridCfg, indices []int, loc gg.Locale) string {
	if len(cfg.Aggregates) == 0 || len(indices) == 0 {
		return ""
	}
	for _, idx := range indices {
		if idx < 0 || idx >= len(cfg.Rows) {
			return ""
		}
	}
	parts := make([]string, 0, len(cfg.Aggregates))
	for _, agg := range cfg.Aggregates {
		value, ok := dataGridAggregateValue(cfg.Rows, indices, agg, loc)
		if !ok {
			continue
		}
		parts = append(parts, dataGridAggregateLabel(agg, cfg.Columns, loc)+": "+value)
	}
	return strings.Join(parts, "  ")
}

// dataGridAggregateLabel names a total in a group header: its Label, or
// what it computes and the column's title, such as "sum Price".
func dataGridAggregateLabel(agg GridAggregateCfg, columns []GridColumnCfg, loc gg.Locale) string {
	name, title := dataGridAggregateNames(agg, columns, loc)
	if title == "" {
		return name
	}
	return name + " " + title
}

// dataGridAggregateNames returns the two parts of dataGridAggregateLabel.
// The presentation signature reads them too, without joining them. A
// column that has no title, or is not in columns, is named by its ID.
func dataGridAggregateNames(agg GridAggregateCfg, columns []GridColumnCfg, loc gg.Locale) (name, title string) {
	if agg.Label != "" {
		return agg.Label, ""
	}
	switch agg.Op {
	case GridAggregateCount:
		return loc.StrCount, ""
	case GridAggregateSum:
		name = loc.StrSum
	case GridAggregateAvg:
		name = loc.StrAvg
	case GridAggregateMin:
		name = loc.StrMin
	case GridAggregateMax:
		name = loc.StrMax
	default:
		name = agg.Op.String()
	}
	for i := range columns {
		if columns[i].ID == agg.ColID && columns[i].Title != "" {
			return name, columns[i].Title
		}
	}
	return name, agg.ColID
}

// dataGridAggregateValue aggregates agg over rows[indices]. Callers
// check that every index is in range.
func dataGridAggregateValue(rows []GridRow, indices []int, agg GridAggregateCfg, loc gg.Locale) (string, bool) {
	if agg.Op == GridAggregateCount {
		return loc.FormatInt(len(indices)), true
	}
	if agg.ColID == "" {
		return "", false
	}
	var values []float64
	for _, idx := range indices {
		raw := rows[idx].Cells[agg.ColID]
		n, ok := dataGridParseNumber(raw)
		if !ok {
			continue
		}
		values = append(values, n)
	}
	if len(values) == 0 {
		return "", false
	}
	var result float64
	switch agg.Op {
	case GridAggregateSum, GridAggregateAvg:
		for _, v := range values {
			result += v
		}
		if agg.Op == GridAggregateAvg {
			result /= float64(len(values))
		}
	case GridAggregateMin:
		result = values[0]
		for _, v := range values[1:] {
			if v < result {
				result = v
			}
		}
	case GridAggregateMax:
		result = values[0]
		for _, v := range values[1:] {
			if v > result {
				result = v
			}
		}
	}
	// Up to 4 decimals: sums of cell values carry float noise.
	return loc.FormatNumber(result, 0, 4), true
}

func dataGridParseNumber(value string) (float64, bool) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return 0, false
	}
	n, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return 0, false
	}
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, false
	}
	return n, true
}

// --- Assembly functions ---

// dataGridLoadErrorText is the sourced-grid error status. Generic
// by design: the raw backend error (table names, DSN fragments,
// paths) stays in state and callbacks, never in screenshots.
func dataGridLoadErrorText() string {
	return gg.CurrentLocale().StrLoadError
}

func dataGridScrollBodyRows(
	dctx dataGridCtx,
	presentation dataGridPresentation,
	rowDeleteEnabled bool,
	headerInScrollBody bool,
	headerView gg.View, hasSource, virtualize bool,
	firstVisible, lastVisible int,
) []gg.View {
	cfg := dctx.cfg
	// Size by the rows this frame builds, not by every row: a
	// virtualized grid of 100,000 rows builds about 30, and a slice
	// sized for all of them was 1.5 MB per frame. The 8 extra slots
	// hold the header, filter, status rows and two spacers.
	// An empty window (lastVisible < firstVisible) makes built <= 0.
	built := min(lastVisible, len(presentation.Rows)-1) - max(firstVisible, 0) + 1
	rows := make([]gg.View, 0, max(built, 0)+8)
	if headerInScrollBody {
		rows = append(rows, headerView)
	}
	if cfg.ShowFilterRow && !dataGridFreezeHeader(cfg) {
		rows = append(rows,
			dataGridFilterRow(cfg, dctx.columns, dctx.columnWidths))
	}
	if hasSource && cfg.Loading && len(presentation.Rows) == 0 {
		rows = append(rows,
			dataGridSourceStatusRow(cfg, gg.CurrentLocale().StrLoading, len(rows) > 0))
	}
	if hasSource && cfg.LoadError != "" && len(presentation.Rows) == 0 {
		rows = append(rows,
			dataGridSourceStatusRow(cfg, dataGridLoadErrorText(), len(rows) > 0))
	}
	lastRowIdx := len(presentation.Rows) - 1
	if virtualize && firstVisible > 0 {
		rows = append(rows, gg.Rectangle(gg.RectangleCfg{
			Color:  gg.ColorTransparent,
			Height: dctx.geom.spacer(0, firstVisible),
			Sizing: gg.FillFixed,
		}))
	}

	for rowIdx := firstVisible; rowIdx <= lastVisible; rowIdx++ {
		if rowIdx < 0 || rowIdx >= len(presentation.Rows) {
			continue
		}
		entry := presentation.Rows[rowIdx]
		if entry.Kind == dataGridDisplayRowGroupHeader {
			rows = append(rows,
				dataGridGroupHeaderRowView(cfg, entry, dctx.RowHeight, len(rows) > 0))
			continue
		}
		if entry.Kind == dataGridDisplayRowDetail {
			if entry.DataRowIdx < 0 ||
				entry.DataRowIdx >= len(cfg.Rows) {
				continue
			}
			rows = append(rows, dataGridDetailRowView(dctx,
				cfg.Rows[entry.DataRowIdx], entry.DataRowIdx))
			continue
		}
		if entry.DataRowIdx < 0 ||
			entry.DataRowIdx >= len(cfg.Rows) {
			continue
		}
		rows = append(rows, dataGridRowView(dctx,
			cfg.Rows[entry.DataRowIdx], entry.DataRowIdx,
			rowDeleteEnabled))
	}

	if virtualize && lastVisible < lastRowIdx {
		rows = append(rows, gg.Rectangle(gg.RectangleCfg{
			Color:  gg.ColorTransparent,
			Height: dctx.geom.spacer(lastVisible+1, lastRowIdx+1),
			Sizing: gg.FillFixed,
		}))
	}
	return rows
}

func dataGridFinalContent(
	dctx dataGridCtx,
	scrollBody, headerView gg.View, headerHeight, totalWidth float32,
	gridHeight, staticTop float32,
	frozenTopViews []gg.View, frozenTopDisplayRows int,
	crudEnabled bool, toolbarLines int,
	crudState dataGridCrudState,
	sourceCaps GridDataCapabilities,
	hasSource bool,
	pagerEnabled, sourcePagerEnabled bool,
	pageIndex, pageCount, pageStart, pageEnd int,
	presentation dataGridPresentation,
	sourceState dataGridSourceState,
) []gg.View {
	cfg := dctx.cfg
	content := make([]gg.View, 0, 6)
	if toolbarLines > 0 {
		var crud gg.View
		if crudEnabled {
			addFocusID := dctx.focusID
			if col := dataGridFirstEditableColumnIndex(cfg, dctx.columns); col >= 0 {
				addFocusID = dataGridEditorFocusTarget(
					dataGridCellEditorFocusID(cfg, len(dctx.columns), 0, col), dctx.columns, col)
			}
			crud = dataGridCrudGroup(cfg, crudState, sourceCaps, hasSource, dctx.focusID, addFocusID)
		}
		content = append(content, dataGridToolbar(cfg, dctx.w, toolbarLines, crud, dctx.focusID))
	}
	if h := dataGridFrozenHeaderHeight(cfg); h > 0 {
		// The filter row stays with the header (issue #1451).
		band := make([]gg.View, 0, 2)
		if boolDefault(cfg.ShowHeader, true) {
			band = append(band, headerView)
		}
		if cfg.ShowFilterRow {
			band = append(band, dataGridFilterRow(cfg, dctx.columns, dctx.columnWidths))
		}
		content = append(content, dataGridFrozenTopZone(cfg,
			band, h, dataGridFrozenHeaderOverlap(cfg), totalWidth, dctx.scrollID))
	}
	if frozenTopDisplayRows > 0 {
		frozenHeight := dataGridFrozenRowsHeight(cfg, frozenTopDisplayRows, dctx.RowHeight, dctx.frozenExtra)
		content = append(content, dataGridFrozenTopZone(cfg,
			frozenTopViews, frozenHeight, dataGridRowOverlap(cfg, dataGridRowHeight(cfg, nil)),
			totalWidth, dctx.scrollID))
	}
	// The frozen bands and the body do not overlap, unlike the rows in
	// each of them (#1450). Rows scroll under the line at the bottom of a
	// frozen band, so that line must stay in view: a body pulled up over
	// it would paint over it while scrolled. The line between a frozen
	// band and the first body row is therefore two borders thick while
	// the body is scrolled to its top.
	content = append(content, scrollBody)
	if pagerEnabled {
		totalRows := len(cfg.Rows)
		if cfg.RowCount != nil {
			totalRows = *cfg.RowCount
		}
		dgJump := gg.StateMap[string, string](dctx.w, nsDgJump, capModerate)
		// Default "": absent entry means no jump text typed yet.
		jumpText := dgJump.GetOr(cfg.ID, "")
		content = append(content, dataGridPagerRow(cfg, dctx.focusID,
			pageIndex, pageCount, pageStart, pageEnd, totalRows,
			gridHeight, dctx.geom, staticTop, dctx.scrollID,
			presentation.DataToDisplay, jumpText))
	}
	if sourcePagerEnabled {
		dgJump := gg.StateMap[string, string](dctx.w, nsDgJump, capModerate)
		// Default "": absent entry means no jump text for source pager.
		jumpText := dgJump.GetOr(cfg.ID, "")
		content = append(content, dataGridSourcePagerRow(cfg,
			dctx.focusID, sourceState, sourceCaps, jumpText))
	}
	return content
}
