package datagrid

import (
	"maps"
	"strings"

	gg "github.com/go-gui-org/go-gui/gui"
)

func dataGridGroupHeaderRowView(cfg *DataGridCfg, entry dataGridDisplayRow, rowHeight float32, afterRow bool) gg.View {
	depthPad := float32(entry.GroupDepth) * dataGridGroupIndentStep
	label := entry.GroupColTitle + ": " + dataGridShownGroupValue(cfg, entry)
	if boolDefault(cfg.ShowGroupCounts, true) {
		label += " (" + gg.CurrentLocale().FormatInt(entry.GroupCount) + ")"
	}
	if entry.AggregateText != "" {
		label += "  " + entry.AggregateText
	}
	pc := cfg.PaddingCell.Or(gg.PaddingNone)
	return dataGridBandRow(cfg, rowHeight, afterRow, gg.ContainerCfg{
		Color:       cfg.ColorFilter,
		ColorBorder: cfg.ColorsRow.Border,
		Padding:     gg.NewPadding(pc.Top, pc.Right, pc.Bottom, pc.Left+depthPad),
		Spacing:     gg.SpacingPx(-cfg.SizeBorder.Or(0)),
		Content: []gg.View{
			gg.Text(gg.TextCfg{
				Text:      label,
				Mode:      gg.TextModeSingleLine,
				TextStyle: cfg.TextStyleHeader,
			}),
		},
	})
}

func dataGridDetailRowView(dctx dataGridCtx, rowData GridRow, rowIdx int) gg.View {
	cfg := dctx.cfg
	if cfg.DetailRowView == nil {
		return gg.Rectangle(gg.RectangleCfg{
			Height: dctx.RowHeight,
			Sizing: gg.FillFixed,
			Color:  gg.ColorTransparent,
		})
	}
	rowID := dataGridRowID(rowData, rowIdx)
	detailView := cfg.DetailRowView(rowData, dctx.w)
	focusID := dctx.focusID
	gridID := cfg.ID
	padding := dataGridDetailPadding(cfg)
	// The rows above and below overlap this row's edges by one border
	// (#1450). Padding that much more keeps the content as far from the
	// lines as before.
	overlap := dataGridRowOverlap(cfg, dctx.RowHeight)
	padding.Top += overlap
	padding.Bottom += overlap
	// The row is as wide as a data row, its padding inside: a wider one
	// would reach past the data rows and add to the scroll range, also
	// in a grid whose flex columns fill it (#1457). Padding wider than
	// the row gives up its right side, then its left, so the content
	// keeps 1 px: a Fixed width of 0 sizes the row to its content.
	if over := padding.Width() + 1 - dctx.rowWidth; over > 0 {
		cut := min(over, padding.Right)
		padding.Right -= cut
		padding.Left = max(padding.Left-(over-cut), 0)
	}
	contentWidth := max(dctx.rowWidth-padding.Width(), 1)
	// The row is as high as its content, and RowHeight at least. The
	// amend hook records that height for the scroll math.
	var amend func(gg.EventCtx)
	if dctx.detailHeights != nil {
		amend = dataGridDetailAmend(dctx.detailHeights, rowID, dctx.RowHeight)
	}
	return gg.Row(gg.ContainerCfg{
		ID:          gg.ScopeID(cfg.ID, "detail", rowID),
		MinHeight:   dctx.RowHeight,
		MinWidth:    cfg.pins.rowMin,
		Sizing:      gg.FillFit,
		AmendLayout: amend,
		// Transparent over the body, which paints ColorBackground: the
		// row overlaps the bottom line of the row above (#1450), and a
		// fill would hide that line.
		Color:       gg.ColorTransparent,
		ColorBorder: cfg.ColorsRow.Border,
		SizeBorder:  gg.NoBorder,
		Padding:     padding,
		Spacing:     gg.SpacingPx(-cfg.SizeBorder.Or(0)),
		Content: []gg.View{
			cfg.pins.scrollWhole(gg.Row(gg.ContainerCfg{
				Width: contentWidth,
				// A view that fills the height stretches over a
				// row of one RowHeight.
				MinHeight:   f32Max(0, dctx.RowHeight-padding.Height()),
				Sizing:      gg.FixedFit,
				Padding:     gg.NoPadding,
				Color:       gg.ColorTransparent,
				ColorBorder: gg.ColorTransparent,
				SizeBorder:  gg.NoBorder,
				Content:     []gg.View{detailView},
			}), contentWidth),
		},
		OnClick: func(ctx gg.EventCtx) {
			dataGridForgetClicks(gridID, ctx.Window)
			if focusID != "" {
				ctx.Window.SetFocus(focusID)
			}
			ctx.Consume()
		},
	})
}

// dataGridRowClickCtx is the part of a row's OnClick that is the same
// for every row of a frame. dataGridBuild makes it once, so a row's
// closure captures one pointer, the row index and the row ID instead of
// a dozen values, and the editor focus base ID is built once per frame
// instead of once per row.
type dataGridRowClickCtx struct {
	rows              []GridRow
	selection         GridSelection
	gridID            string
	onSelectionChange func(GridSelection, gg.EventCtx)
	editorFocusBase   string
	focusID           string
	columns           []GridColumnCfg
	multiSelect       bool
	rangeSelect       bool
	editEnabled       bool
	blocked           dataGridBlocked
	focusDisabled     bool
}

func newDataGridRowClickCtx(dctx dataGridCtx) *dataGridRowClickCtx {
	cfg := dctx.cfg
	return &dataGridRowClickCtx{
		rows:              cfg.Rows,
		selection:         cfg.Selection,
		gridID:            cfg.ID,
		onSelectionChange: cfg.OnSelectionChange,
		editorFocusBase:   dataGridCellEditorFocusBaseID(cfg, len(dctx.columns)),
		focusID:           dctx.focusID,
		columns:           dctx.columns,
		multiSelect:       boolDefault(cfg.MultiSelect, true),
		rangeSelect:       boolDefault(cfg.RangeSelect, true),
		editEnabled:       dataGridEditingEnabled(cfg),
		blocked:           cfg.blocked,
		focusDisabled:     cfg.FocusDisabled,
	}
}

func dataGridRowView(dctx dataGridCtx, rowData GridRow, rowIdx int, showDeleteAction bool) gg.View {
	cfg := dctx.cfg
	rc := dctx.rowClick
	if rc == nil {
		rc = newDataGridRowClickCtx(dctx)
	}
	rowID := dataGridRowID(rowData, rowIdx)
	isSelected := cfg.Selection.SelectedRowIDs[rowID]
	isEditingRow := dctx.editingRowID == rowID && rc.editEnabled

	cells := dataGridBuildRowCells(dctx, rowData, rowIdx, isEditingRow)
	if showDeleteAction {
		cells.addDelete(dataGridRowDeleteButton(dctx, rowID))
	}

	// Selection paints the subtle wash, not the full accent slab;
	// focus is the ring, not a second fill (visual-refresh §4.3).
	rowColor := dataGridRowFill(cfg, rowIdx, isSelected, false)
	rowHoverColor := dataGridRowFill(cfg, rowIdx, isSelected, true)

	return gg.Row(gg.ContainerCfg{
		ID:     gg.ScopeID(cfg.ID, "row", rowID),
		Height: dctx.RowHeight,
		// The fill ends at the last column: a grid wider than its
		// columns shows its background past them, not a stretched
		// selection or hover (#1449). Pinned columns can still narrow
		// the row.
		MaxWidth:    dctx.rowWidth,
		Sizing:      gg.FillFixed,
		Color:       rowColor,
		ColorBorder: cfg.ColorsRow.Border,
		SizeBorder:  gg.NoBorder,
		Radius:      gg.NoRadius, // square: borders collapse into grid lines; a round corner notches them
		Padding:     gg.NoPadding,
		Spacing:     gg.SpacingPx(-cfg.SizeBorder.Or(0)),
		// Clicking a row selects it, which is the same activation a
		// button makes — the grid's own click role (issue #467).
		Sound: cfg.sounds.click,
		OnClick: func(ctx gg.EventCtx) {
			canEdit := rc.editEnabled && !rc.blocked.row(rc.gridID, rowID, ctx.Window)
			// Before the click moves the focus to the grid. Not for a
			// FocusDisabled grid, which cannot keep the focus, so where it
			// lands says nothing about what was pressed.
			if !rc.focusDisabled {
				dgES := gg.StateMap[string, dataGridEditState](ctx.Window, nsDgEdit, capModerate)
				last := dgES.GetOr(rc.gridID, dataGridEditState{})
				if dataGridFilterPressed(rc.gridID, rc.columns, last.LastClickFocus, ctx.Window) {
					dataGridForgetCellClick(rc.gridID, ctx.Window)
				}
			}
			dataGridRowClick(rc.rows, rc.selection, rc.gridID, rc.multiSelect,
				rc.rangeSelect, rc.onSelectionChange, canEdit,
				rc.editorFocusBase, len(rc.columns), rowIdx, rowID, rc.focusID,
				rc.columns, ctx.Layout, ctx.Event, ctx.Window)
			ctx.Consume()
		},
		// Painted by gui, not an OnHover closure: a pointer move inside
		// the row then needs no rebuild, and the row allocates no hover
		// closure (#977). A selected row reacts to hover too: Pick
		// moves the wash one lightness step (#741). A disabled grid
		// disables the row too, and gui skips hover on it.
		Hover: gg.HoverStyle{
			Color:  rowHoverColor,
			Cursor: gg.CursorPointingHand,
		},
		Content: cells.views(),
	})
}

// dataGridBuildRowCells builds one display cell per column, swapping
// in the editor for editable cells of the editing row.
func dataGridBuildRowCells(dctx dataGridCtx, rowData GridRow, rowIdx int, isEditingRow bool) dataGridRowCells {
	cfg := dctx.cfg
	columns := dctx.columns
	columnWidths := dctx.columnWidths
	focusID := dctx.focusID
	w := dctx.w
	rowID := dataGridRowID(rowData, rowIdx)
	detailEnabled := cfg.DetailRowView != nil
	detailToggleEnabled := cfg.OnDetailExpandedChange != nil
	detailExpanded := dataGridDetailRowExpanded(cfg, rowID)

	cells := newDataGridRowCells(cfg, len(columns))
	// One backing array holds every cell's content (at most a detail
	// toggle and the value), and one string holds every cell's ID, so
	// a row pays two allocations for these instead of two per cell.
	content := make([]gg.View, 2*len(columns))
	cellIDs := newDataGridCellIDs(cfg.ID, rowID, columns)
	for colIdx, col := range columns {
		value := rowData.Cells[col.ID]
		baseTextStyle := cfg.TextStyle
		if col.TextStyle != nil {
			baseTextStyle = *col.TextStyle
		}
		textStyle := baseTextStyle
		cellColor := gg.ColorTransparent
		if cfg.CellFormat != nil {
			cellFormat := cfg.CellFormat(rowData, rowIdx, col, value, w)
			textStyle, cellColor = dataGridResolveCellFormat(baseTextStyle, cellFormat)
		}
		isEditingCell := isEditingRow && col.Editable
		// The full slice expression caps the cell at its own two
		// slots, so an append can never reach the next cell's.
		cellContent := content[2*colIdx : 2*colIdx : 2*colIdx+2]
		if colIdx == 0 && detailEnabled {
			cellContent = append(cellContent, dataGridDetailToggleControl(cfg, rowID, detailExpanded, detailToggleEnabled, focusID))
		}
		if isEditingCell {
			editorFocusID := dataGridCellEditorFocusID(cfg, len(columns), rowIdx, colIdx)
			// The editor gets the cell's width less the detail toggle's
			// beside it: an editing cell has no spacing.
			editorWidth := dataGridColumnWidthFor(col, columnWidths)
			if colIdx == 0 && detailEnabled {
				editorWidth -= dataGridHeaderControlWidth
			}
			cellContent = append(cellContent, dataGridCellEditorView(cfg, rowID, rowIdx, col, value, baseTextStyle, editorWidth, editorFocusID, focusID, w))
		} else {
			cellContent = append(cellContent, gg.Text(gg.TextCfg{
				Text:      dataGridShownValue(&columns[colIdx], value, dctx.cfg.dateFormat),
				Mode:      gg.TextModeSingleLine,
				TextStyle: textStyle,
			}))
		}

		cellPadding := cfg.PaddingCell
		cellSpacing := float32(4)
		cellHAlign := col.Align
		if isEditingCell {
			cellPadding = gg.NoPadding
			cellSpacing = 0
		}
		if colIdx == 0 && detailEnabled {
			cellHAlign = gg.HAlignStart
		}

		cells.add(gg.Row(gg.ContainerCfg{
			ID:       cellIDs.next(col.ID),
			A11YRole: gg.AccessRoleGridCell,
			Width:    dataGridColumnWidthFor(col, columnWidths),
			Sizing:   gg.FixedFill,
			// A committed value wider than its column would paint over
			// the next cell, so a display cell clips its contents. An
			// editing cell must not: the editor fills the cell exactly
			// (NoPadding above) and the theme draws focus as a glow
			// *outside* the control (applyFocusRingShadow), so a clip
			// here cuts the focus ring off the cell being edited. The
			// editor constrains its own text already.
			Clip:        !isEditingCell,
			Padding:     cellPadding,
			Color:       cellColor,
			ColorBorder: cfg.ColorsRow.Border,
			SizeBorder:  cfg.SizeBorder,
			Radius:      gg.NoRadius, // square: borders collapse into grid lines; a round corner notches them
			SnapAsRule:  dataGridCellSnap(cfg),
			HAlign:      cellHAlign,
			VAlign:      gg.VAlignMiddle,
			Spacing:     gg.SpacingPx(cellSpacing),
			Content:     cellContent,
		}))
	}
	return cells
}

// dataGridCellIDs hands out the ID of each cell in a row, in column
// order. Each is the string gg.ScopeID(gridID, "cell", rowID, col.ID)
// returns, but all of them are substrings of one string built for the
// row: one allocation per row for the IDs instead of one per cell. The
// substrings keep that string alive only as long as the row's shapes.
type dataGridCellIDs struct {
	all       string
	prefixLen int
	off       int
}

func newDataGridCellIDs(gridID, rowID string, columns []GridColumnCfg) dataGridCellIDs {
	// The prefix is gridID:cell:rowID with ScopeID's rule that an
	// empty part is dropped. It holds at least "cell", so it is never
	// empty, and an empty column ID leaves the cell ID equal to it.
	prefixLen := len("cell")
	for _, part := range [2]string{gridID, rowID} {
		if part != "" {
			prefixLen += len(gg.IDSep) + len(part)
		}
	}
	size := 0
	for _, col := range columns {
		size += prefixLen
		if col.ID != "" {
			size += len(gg.IDSep) + len(col.ID)
		}
	}
	var b strings.Builder
	b.Grow(size)
	for _, col := range columns {
		if gridID != "" {
			b.WriteString(gridID)
			b.WriteString(gg.IDSep)
		}
		b.WriteString("cell")
		if rowID != "" {
			b.WriteString(gg.IDSep)
			b.WriteString(rowID)
		}
		if col.ID != "" {
			b.WriteString(gg.IDSep)
			b.WriteString(col.ID)
		}
	}
	return dataGridCellIDs{all: b.String(), prefixLen: prefixLen}
}

// next returns the ID of the next cell, whose column ID is colID. The
// caller asks for every column of the row, in order.
func (c *dataGridCellIDs) next(colID string) string {
	n := c.prefixLen
	if colID != "" {
		n += len(gg.IDSep) + len(colID)
	}
	id := c.all[c.off : c.off+n]
	c.off += n
	return id
}

// dataGridRowDeleteWidth is the width of the CRUD row-delete button at
// the end of a row. The frozen header band counts it too (#1293).
const dataGridRowDeleteWidth = dataGridHeaderControlWidth + 10

// dataGridRowDeleteButton builds the CRUD row-delete button.
func dataGridRowDeleteButton(dctx dataGridCtx, rowID string) gg.View {
	cfg := dctx.cfg
	// Copy what the closure needs: retaining the whole frame
	// context per row would pin the config, columns, widths and
	// window for the button lifetime.
	gridID := cfg.ID
	selection := cfg.Selection
	onSelectionChange := cfg.OnSelectionChange
	focusID := dctx.focusID
	return gg.Button(gg.ButtonCfg{
		ID:      gg.ScopeID(gridID, "row-delete", rowID),
		A11YCfg: gg.A11YCfg{A11YLabel: gg.CurrentLocale().StrDelete},
		// No list of new rows: the buttons are left out when only new
		// rows can be deleted (rowDeleteEnabled).
		Disabled:   !cfg.blocked.deletes(rowID, nil),
		Width:      dataGridRowDeleteWidth,
		Sizing:     gg.FixedFill,
		Padding:    gg.NoPadding,
		SizeBorder: gg.NoBorder,
		Radius:     gg.NoRadius,
		Color:      gg.ColorTransparent,
		Colors:     gg.ColorSet{Base: gg.ColorTransparent, Hover: cfg.ColorsHeader.Hover, Click: cfg.ColorsHeader.Hover, Focus: gg.ColorTransparent, Border: cfg.ColorsRow.Border, BorderFocus: cfg.ColorsRow.Border},
		// SoundDisabled as well as Sound: a resolved gg.SoundNone
		// reads as "unset" inside gg.ButtonCfg (issue #467).
		Sound:         cfg.sounds.click,
		SoundDisabled: cfg.sounds.click == gg.SoundNone,
		OnClick: func(ctx gg.EventCtx) {
			dataGridForgetClicks(gridID, ctx.Window)
			dataGridCrudDeleteRows(gridID, selection, onSelectionChange, []string{rowID}, focusID, ctx.Event, ctx.Window)
			ctx.Consume()
		},
		Content: []gg.View{
			gg.Text(gg.TextCfg{
				Text:      "\u00D7", // ×
				Mode:      gg.TextModeSingleLine,
				TextStyle: dataGridIndicatorTextStyle(cfg.TextStyleFilter),
			}),
		},
	})
}

func dataGridResolveCellFormat(base gg.TextStyle, format GridCellFormat) (gg.TextStyle, gg.Color) {
	textStyle := base
	if format.HasTextColor {
		textStyle.Color = format.TextColor
	}
	bgColor := gg.ColorTransparent
	if format.HasBGColor {
		bgColor = format.BGColor
	}
	return textStyle, bgColor
}

func dataGridRowClick(rows []GridRow, selection GridSelection, gridID string, multiSelect, rangeSelect bool, onSelectionChange func(GridSelection, gg.EventCtx), editEnabled bool, editorFocusBase string, colCount, rowIdx int, rowID string, focusID string, columns []GridColumnCfg, row *gg.Layout, e *gg.Event, w *gg.Window) {
	if focusID != "" {
		w.SetFocus(focusID)
	}
	if rowIdx < 0 || rowIdx >= len(rows) {
		return
	}
	dataGridForgetHandleClick(gridID, w)
	if onSelectionChange != nil {
		next := dataGridComputeRowSelection(rows, selection, gridID, multiSelect, rangeSelect, rowID, e, w)
		onSelectionChange(next, gg.EventCtx{Layout: nil, Event: e, Window: w})
	}
	dataGridTrackRowEditClick(gridID, editEnabled, editorFocusBase, colCount, columns, row, rowID, focusID, e, w)
	e.IsHandled = true
}

func dataGridToggleSelectedRowIDs(selectedRowIDs map[string]bool, rowID string) map[string]bool {
	next := make(map[string]bool, len(selectedRowIDs)+1)
	if selectedRowIDs[rowID] {
		for id, enabled := range selectedRowIDs {
			if id != rowID && enabled {
				next[id] = true
			}
		}
		return next
	}
	for id, enabled := range selectedRowIDs {
		if enabled {
			next[id] = true
		}
	}
	next[rowID] = true
	return next
}

func dataGridSelectionIsSingleRow(selectedRowIDs map[string]bool, rowID string) bool {
	return rowID != "" && len(selectedRowIDs) == 1 && selectedRowIDs[rowID]
}

func dataGridComputeRowSelection(rows []GridRow, selection GridSelection, gridID string, multiSelect, rangeSelect bool, rowID string, e *gg.Event, w *gg.Window) GridSelection {
	isShift := e.Modifiers.Has(gg.ModShift)
	isToggle := e.Modifiers.Has(gg.ShortcutModifier())

	if multiSelect && rangeSelect && isShift {
		anchor := dataGridAnchorRowIDEx(selection, gridID, rows, w, rowID)
		start, end := dataGridRangeIndices(rows, anchor, rowID)
		selected := make(map[string]bool, max(end-start+1, 1))
		if start >= 0 && end >= start {
			for idx := start; idx <= end; idx++ {
				selected[dataGridRowID(rows[idx], idx)] = true
			}
		} else {
			selected[rowID] = true
		}
		dataGridSetAnchor(gridID, anchor, w)
		return GridSelection{
			AnchorRowID:    anchor,
			ActiveRowID:    rowID,
			SelectedRowIDs: selected,
		}
	} else if multiSelect && isToggle {
		selected := dataGridToggleSelectedRowIDs(selection.SelectedRowIDs, rowID)
		dataGridSetAnchor(gridID, rowID, w)
		return GridSelection{
			AnchorRowID:    rowID,
			ActiveRowID:    rowID,
			SelectedRowIDs: selected,
		}
	}
	dataGridSetAnchor(gridID, rowID, w)
	if dataGridSelectionIsSingleRow(selection.SelectedRowIDs, rowID) {
		return GridSelection{
			AnchorRowID:    rowID,
			ActiveRowID:    rowID,
			SelectedRowIDs: selection.SelectedRowIDs,
		}
	}
	return GridSelection{
		AnchorRowID:    rowID,
		ActiveRowID:    rowID,
		SelectedRowIDs: map[string]bool{rowID: true},
	}
}

func dataGridAnchorRowIDEx(selection GridSelection, gridID string, rows []GridRow, w *gg.Window, fallback string) string {
	dgRange := gg.StateMap[string, dataGridRangeState](w, nsDgRange, capModerate)
	if st, ok := dgRange.Get(gridID); ok && st.anchorRowID != "" && dataGridHasRowID(rows, st.anchorRowID) {
		return st.anchorRowID
	}
	if selection.AnchorRowID != "" && dataGridHasRowID(rows, selection.AnchorRowID) {
		return selection.AnchorRowID
	}
	return fallback
}

func dataGridSetAnchor(gridID, rowID string, w *gg.Window) {
	dgRange := gg.StateMap[string, dataGridRangeState](w, nsDgRange, capModerate)
	dgRange.Set(gridID, dataGridRangeState{anchorRowID: rowID})
}

func dataGridRangeIndices(rows []GridRow, anchorID, targetID string) (int, int) {
	anchorIdx := -1
	targetIdx := -1
	for idx, row := range rows {
		id := dataGridRowID(row, idx)
		if id == anchorID {
			anchorIdx = idx
		}
		if id == targetID {
			targetIdx = idx
		}
		if anchorIdx >= 0 && targetIdx >= 0 {
			break
		}
	}
	if anchorIdx < 0 || targetIdx < 0 {
		return -1, -1
	}
	if anchorIdx <= targetIdx {
		return anchorIdx, targetIdx
	}
	return targetIdx, anchorIdx
}

// --- Detail expansion ---

func dataGridDetailToggleControl(cfg *DataGridCfg, rowID string, expanded, enabled bool, focusID string) gg.View {
	label := "\u25B6" // ▶
	if expanded {
		label = "\u25BC" // ▼
	}
	style := dataGridIndicatorTextStyle(cfg.TextStyle)
	if !enabled {
		return gg.Row(gg.ContainerCfg{
			Width:      dataGridHeaderControlWidth,
			Sizing:     gg.FixedFill,
			Padding:    gg.NoPadding,
			SizeBorder: gg.NoBorder,
			Content: []gg.View{
				gg.Text(gg.TextCfg{
					Text:      label,
					Mode:      gg.TextModeSingleLine,
					TextStyle: style,
				}),
			},
		})
	}
	onDetailExpandedChange := cfg.OnDetailExpandedChange
	detailExpandedRowIDs := cfg.DetailExpandedRowIDs
	gridID := cfg.ID
	name := gg.CurrentLocale().StrExpand
	if expanded {
		name = gg.CurrentLocale().StrCollapse
	}
	return gg.Button(gg.ButtonCfg{
		ID:            gg.ScopeID(cfg.ID, "detail_toggle", rowID),
		A11YCfg:       gg.A11YCfg{A11YLabel: name},
		Width:         dataGridHeaderControlWidth,
		Sizing:        gg.FixedFill,
		Padding:       gg.NoPadding,
		SizeBorder:    gg.NoBorder,
		Radius:        gg.NoRadius,
		Color:         gg.ColorTransparent,
		Colors:        gg.ColorSet{Base: gg.ColorTransparent, Hover: cfg.ColorsRow.Hover, Click: cfg.ColorsRow.Hover, Focus: gg.ColorTransparent, Border: gg.ColorTransparent, BorderFocus: gg.ColorTransparent},
		Sound:         cfg.sounds.click,
		SoundDisabled: cfg.sounds.click == gg.SoundNone,
		OnClick: func(ctx gg.EventCtx) {
			if rowID == "" || onDetailExpandedChange == nil {
				// Nothing to toggle: pass the click on
				return
			}
			dataGridForgetClicks(gridID, ctx.Window)
			next := dataGridNextDetailExpandedMap(detailExpandedRowIDs, rowID)
			onDetailExpandedChange(next, gg.EventCtx{Layout: nil, Event: ctx.Event, Window: ctx.Window})
			if focusID != "" {
				ctx.Window.SetFocus(focusID)
			}
			// Expanding the detail is the click; the row beneath must
			// not also select.
			ctx.Consume()
		},
		Content: []gg.View{
			gg.Text(gg.TextCfg{
				Text:      label,
				Mode:      gg.TextModeSingleLine,
				TextStyle: style,
			}),
		},
	})
}

func dataGridNextDetailExpandedMap(expanded map[string]bool, rowID string) map[string]bool {
	next := make(map[string]bool, len(expanded))
	maps.Copy(next, expanded)
	if rowID == "" {
		return next
	}
	if next[rowID] {
		delete(next, rowID)
	} else {
		next[rowID] = true
	}
	return next
}

// dataGridDetailPadding insets a detail row's content.
func dataGridDetailPadding(cfg *DataGridCfg) gg.Padding {
	pc := cfg.PaddingCell.Or(gg.PaddingNone)
	return gg.NewPadding(pc.Top, pc.Right, pc.Bottom, pc.Left+dataGridDetailIndent())
}

func dataGridDetailIndent() float32 {
	return dataGridHeaderControlWidth + dataGridDetailIndentGap
}

// --- Scrollbar helpers ---

func dataGridScrollPadding(cfg *DataGridCfg) gg.Padding {
	if cfg.Scrollbar == gg.ScrollbarHidden {
		return gg.PaddingNone
	}
	return gg.NewPadding(0, dataGridScrollGutter(), 0, 0)
}

// dataGridBodyPadding is the scroll body's padding: the side strip of
// dataGridScrollPadding for the vertical scrollbar, and one at the bottom
// for the horizontal one, so neither covers a cell.
func dataGridBodyPadding(cfg *DataGridCfg) gg.Padding {
	p := dataGridScrollPadding(cfg)
	return gg.NewPadding(0, p.Right, dataGridBodyStrip(cfg), 0)
}

// dataGridBodyStrip is the height of the strip under the rows that the
// horizontal scrollbar takes.
func dataGridBodyStrip(cfg *DataGridCfg) float32 {
	if cfg.Scrollbar == gg.ScrollbarHidden {
		return 0
	}
	return dataGridScrollGutter()
}

func dataGridScrollGutter() float32 {
	style := gg.CurrentTheme().ScrollbarStyle
	return style.Size + style.GapEdge + style.GapEnd
}

// --- Frozen top rows ---

// dataGridFrozenTopZone is a band above the scrolling rows: the header or
// the frozen top rows. It follows the rows' X offset through ScrollLinkX,
// which reads the offset after this frame's clamp, so the band never lags
// the rows during a resize (#1293). It is a Column with the body's
// padding, like the body, so both place their content at the same x,
// under RTL too.
//
// With pinned columns its rows stay in place like the body's, so they
// are as wide as the band and no wider. Its rows reach overlap over the
// one above, as in the body.
func dataGridFrozenTopZone(cfg *DataGridCfg, rowViews []gg.View, zoneHeight, overlap, totalWidth float32, scrollID string) gg.View {
	sizing := gg.FixedFill
	if cfg.pins.on {
		totalWidth, sizing = 0, gg.FillFill
	}
	return dataGridTopBand(cfg, zoneHeight, scrollID, gg.Column(gg.ContainerCfg{
		Width:       totalWidth,
		MinWidth:    cfg.pins.rowMin,
		Sizing:      sizing,
		Color:       gg.ColorTransparent,
		ColorBorder: gg.ColorTransparent,
		SizeBorder:  gg.NoBorder,
		Padding:     gg.NoPadding,
		Spacing:     gg.SpacingPx(-overlap),
		Content:     rowViews,
	}))
}

// dataGridTopBand is the container of a band above the scrolling rows,
// which follows the container named linkX, if any.
func dataGridTopBand(cfg *DataGridCfg, height float32, linkX string, content gg.View) gg.View {
	return gg.Column(gg.ContainerCfg{
		Height:      height,
		Sizing:      gg.FillFixed,
		Clip:        true,
		ScrollLinkX: linkX,
		FitWidth:    dataGridFitWidth(cfg, dataGridScrollPadding(cfg)),
		Color:       cfg.ColorBackground,
		ColorBorder: cfg.ColorsRow.Border,
		SizeBorder:  gg.NoBorder,
		Padding:     dataGridScrollPadding(cfg),
		Spacing:     gg.NoSpacing,
		Content:     []gg.View{content},
	})
}

func dataGridFrozenTopViews(dctx dataGridCtx, frozenTopIndices []int, showDeleteAction bool) ([]gg.View, int) {
	cfg := dctx.cfg
	if len(frozenTopIndices) == 0 {
		return nil, 0
	}
	views := make([]gg.View, 0, len(frozenTopIndices)*2)
	displayRows := 0
	for _, rowIdx := range frozenTopIndices {
		if rowIdx < 0 || rowIdx >= len(cfg.Rows) {
			continue
		}
		rowData := cfg.Rows[rowIdx]
		rowID := dataGridRowID(rowData, rowIdx)
		views = append(views, dataGridRowView(dctx, rowData, rowIdx, showDeleteAction))
		displayRows++
		if cfg.DetailRowView != nil && dataGridDetailRowExpanded(cfg, rowID) {
			views = append(views, dataGridDetailRowView(dctx, rowData, rowIdx))
			displayRows++
		}
	}
	return views, displayRows
}

// dataGridFrozenTopDisplayRowCount counts the rows dataGridFrozenTopViews
// emits for frozenTopIndices, detail rows included, without building
// the views.
func dataGridFrozenTopDisplayRowCount(cfg *DataGridCfg, frozenTopIndices []int) int {
	n := 0
	for _, rowIdx := range frozenTopIndices {
		if rowIdx < 0 || rowIdx >= len(cfg.Rows) {
			continue
		}
		n++
		if cfg.DetailRowView != nil &&
			dataGridDetailRowExpanded(cfg, dataGridRowID(cfg.Rows[rowIdx], rowIdx)) {
			n++
		}
	}
	return n
}

func dataGridFrozenTopIDSet(cfg *DataGridCfg) map[string]bool {
	if len(cfg.FrozenTopRowIDs) == 0 {
		return nil
	}
	out := make(map[string]bool, len(cfg.FrozenTopRowIDs))
	for _, rowID := range cfg.FrozenTopRowIDs {
		trimmed := strings.TrimSpace(rowID)
		if trimmed != "" {
			out[trimmed] = true
		}
	}
	return out
}

func dataGridSplitFrozenTopIndices(cfg *DataGridCfg, rowIndices []int) (frozenTop, body []int) {
	visibleIndices := dataGridVisibleRowIndices(len(cfg.Rows), rowIndices)
	frozenIDs := dataGridFrozenTopIDSet(cfg)
	if len(visibleIndices) == 0 || len(frozenIDs) == 0 {
		return nil, visibleIndices
	}
	frozenTop = make([]int, 0, len(visibleIndices))
	body = make([]int, 0, len(visibleIndices))
	seen := map[string]bool{}
	for _, rowIdx := range visibleIndices {
		if rowIdx < 0 || rowIdx >= len(cfg.Rows) {
			continue
		}
		rowID := dataGridRowID(cfg.Rows[rowIdx], rowIdx)
		if rowID != "" && frozenIDs[rowID] && !seen[rowID] {
			seen[rowID] = true
			frozenTop = append(frozenTop, rowIdx)
			continue
		}
		body = append(body, rowIdx)
	}
	return
}
