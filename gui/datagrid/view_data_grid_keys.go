package datagrid

import (
	"slices"

	gg "github.com/go-gui-org/go-gui/gui"
)

// --- Copy ---

func dataGridMakeOnChar(cfg *DataGridCfg, columns []GridColumnCfg) func(gg.EventCtx) {
	rows := cfg.Rows
	selection := cfg.Selection
	onCopyRows := cfg.OnCopyRows
	return func(ctx gg.EventCtx) {
		if !dataGridCharIsCopy(ctx.Event) {
			// Only the copy chord is ours
			return
		}
		selectedRows := dataGridSelectedRows(rows, selection)
		if len(selectedRows) == 0 {
			// Nothing selected: nothing to copy
			return
		}
		var payload string
		if onCopyRows != nil {
			text, ok := onCopyRows(selectedRows, ctx)
			if ok {
				payload = text
			} else {
				payload = gridRowsToTSV(columns, selectedRows)
			}
		} else {
			payload = gridRowsToTSV(columns, selectedRows)
		}
		if payload == "" {
			// Produced nothing: leave the chord to others
			return
		}
		ctx.Window.SetClipboard(payload)
		ctx.Consume()
	}
}

// dataGridCharIsCopy and dataGridIsSelectAllShortcut match the
// platform shortcut modifier (Cmd on macOS, Ctrl elsewhere), the same
// one the text widgets use (#969).
func dataGridCharIsCopy(e *gg.Event) bool {
	return e.Modifiers.Has(gg.ShortcutModifier()) && e.CharCode == 3
}

func dataGridIsSelectAllShortcut(e *gg.Event) bool {
	return e.Modifiers.Has(gg.ShortcutModifier()) && e.KeyCode == gg.KeyA
}

// --- Header keyboard handler ---

// --- Main grid keyboard handler ---

type dataGridKeydownContext struct {
	selection         GridSelection
	onSelectionChange func(GridSelection, gg.EventCtx)
	onRowActivate     func(GridRow, gg.EventCtx)
	onPageChange      func(int, gg.EventCtx)
	frozenTopIDs      map[string]bool
	dataToDisplay     map[int]int
	gridID            string
	rows              []GridRow
	columns           []GridColumnCfg
	pageIndices       []int
	pageSize          int
	pageIndex         int
	pageRows          int
	firstEditColIdx   int
	colCount          int
	viewportH         float32
	editorFocusBase   string
	geom              dataGridRowGeom
	staticTop         float32
	scrollID          string
	multiSelect       bool
	rangeSelect       bool
	editEnabled       bool
	crudEnabled       bool
	blocked           dataGridBlocked
	// A grid with a DataSource pages by its own state, in pages of
	// pageLimit rows (#1603).
	source    bool
	pageLimit int
}

func dataGridMakeOnKeydown(cfg *DataGridCfg, columns []GridColumnCfg, geom dataGridRowGeom, staticTop, viewportH float32, scrollID string, pageIndices []int, frozenTopIDs map[string]bool, dataToDisplay map[int]int) func(gg.EventCtx) {
	keyCtx := dataGridKeydownContext{
		gridID:            cfg.ID,
		rows:              cfg.Rows,
		columns:           columns,
		selection:         cfg.Selection,
		multiSelect:       boolDefault(cfg.MultiSelect, true),
		rangeSelect:       boolDefault(cfg.RangeSelect, true),
		onSelectionChange: cfg.OnSelectionChange,
		onRowActivate:     cfg.OnRowActivate,
		onPageChange:      cfg.OnPageChange,
		source:            cfg.DataSource != nil,
		pageLimit:         cfg.PageLimit,
		editEnabled:       dataGridEditingEnabled(cfg),
		crudEnabled:       dataGridCrudEnabled(cfg),
		blocked:           cfg.blocked,
		pageSize:          cfg.PageSize,
		pageIndex:         cfg.PageIndex,
		viewportH:         viewportH,
		pageRows:          dataGridPageRows(viewportH, geom.rowHeight),
		firstEditColIdx:   dataGridFirstEditableColumnIndex(cfg, columns),
		editorFocusBase:   dataGridCellEditorFocusBaseID(cfg, len(columns)),
		colCount:          len(columns),
		geom:              geom,
		staticTop:         staticTop,
		scrollID:          scrollID,
		pageIndices:       pageIndices,
		frozenTopIDs:      frozenTopIDs,
		dataToDisplay:     dataToDisplay,
	}
	return func(ctx gg.EventCtx) {
		if dataGridOnKeydown(keyCtx, ctx.Event, ctx.Window) {
			ctx.Consume()
		}
	}
}

func dataGridOnKeydown(kc dataGridKeydownContext, e *gg.Event, w *gg.Window) bool {
	if dataGridHandleEscapeKey(kc, e, w) {
		return true
	}
	if dataGridHandleCrudKeys(kc, e, w) {
		return true
	}
	if dataGridHandleEditStartKey(kc, e, w) {
		return true
	}
	if dataGridHandlePageShortcut(kc, e, w) {
		return true
	}
	if len(kc.rows) == 0 {
		return false
	}
	visibleIndices := dataGridVisibleRowIndices(len(kc.rows), kc.pageIndices)
	if len(visibleIndices) == 0 {
		return false
	}
	if dataGridHandleSelectAllShortcut(kc, e, w) {
		return true
	}
	if dataGridHandleEnterKey(kc, e, w) {
		return true
	}
	return dataGridHandleRowNavigationKeys(kc, visibleIndices, e, w)
}

// dataGridKeyboardMods is gui's keyboard-modifier mask. The X11 and
// Wayland backends also put held mouse buttons in a key event's
// Modifiers, so a key check that compares all of Modifiers ignores a
// key pressed while a button is held.
const dataGridKeyboardMods = gg.ModShift | gg.ModCtrl | gg.ModAlt | gg.ModSuper | gg.ModAltGr

func dataGridHandleEscapeKey(kc dataGridKeydownContext, e *gg.Event, w *gg.Window) bool {
	if e.Modifiers&dataGridKeyboardMods != 0 || e.KeyCode != gg.KeyEscape {
		return false
	}
	if dataGridEditingRowID(kc.gridID, w) != "" {
		dataGridClearEditingRow(kc.gridID, w)
		e.IsHandled = true
		return true
	}
	// Escape takes back only the cell being edited, in its editor
	// (#1490). On the grid it discards nothing: that is the Cancel
	// button's job. Left unhandled, it still reaches a parent dialog.
	return false
}

func dataGridHandleCrudKeys(kc dataGridKeydownContext, e *gg.Event, w *gg.Window) bool {
	if !kc.crudEnabled || e.Modifiers&dataGridKeyboardMods != 0 {
		return false
	}
	switch e.KeyCode {
	case gg.KeyInsert:
		if kc.blocked.add {
			return false
		}
		// The cursor goes to the new row's first editor, which keeps
		// the row in edit mode (#1489), as with the Add button. When
		// the new row is not shown, the focus stays on the grid.
		addFocusID := dataGridEditorFocusTarget(
			dataGridEditorFocusIDFromBase(kc.editorFocusBase, kc.colCount, kc.firstEditColIdx),
			kc.columns, kc.firstEditColIdx)
		dataGridCrudAddRow(kc.gridID, kc.columns, kc.onSelectionChange, addFocusID, "", kc.scrollID, kc.pageSize, kc.pageIndex, kc.onPageChange, e, w)
		e.IsHandled = true
		return true
	case gg.KeyDelete:
		// Nothing to delete: leave the key alone.
		state, _ := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate).Get(kc.gridID)
		if !kc.blocked.deletesSelected(kc.selection, state.DraftRowIDs) {
			return false
		}
		dataGridCrudDeleteSelected(kc.gridID, kc.selection, kc.blocked, kc.onSelectionChange, "", e, w)
		e.IsHandled = true
		return true
	}
	return false
}

func dataGridHandleEditStartKey(kc dataGridKeydownContext, e *gg.Event, w *gg.Window) bool {
	if e.Modifiers&dataGridKeyboardMods != 0 || e.KeyCode != gg.KeyF2 {
		return false
	}
	if kc.editEnabled && len(kc.rows) > 0 && kc.firstEditColIdx >= 0 {
		rowIdx := dataGridActiveRowIndex(kc.rows, kc.selection)
		if rowIdx >= 0 && rowIdx < len(kc.rows) {
			rowID := dataGridRowID(kc.rows[rowIdx], rowIdx)
			if kc.blocked.row(kc.gridID, rowID, w) {
				return false
			}
			dataGridSetEditingRow(kc.gridID, rowID, w)
			editorFocusID := dataGridEditorFocusTarget(
				dataGridEditorFocusIDFromBase(kc.editorFocusBase, kc.colCount, kc.firstEditColIdx),
				kc.columns, kc.firstEditColIdx)
			if editorFocusID != "" {
				w.SetFocus(editorFocusID)
			}
			e.IsHandled = true
			return true
		}
	}
	// A no-op F2 must not swallow the key.
	return false
}

func dataGridHandlePageShortcut(kc dataGridKeydownContext, e *gg.Event, w *gg.Window) bool {
	if kc.source {
		return dataGridSourcePageKey(kc.gridID, kc.pageLimit, e, w)
	}
	if kc.onPageChange == nil || kc.pageSize <= 0 {
		return false
	}
	_, _, pageIdx, pageCount := dataGridPageBounds(len(kc.rows), kc.pageSize, kc.pageIndex)
	if pageCount <= 1 {
		return false
	}
	nextPageIdx, ok := dataGridNextPageIndexForKey(pageIdx, pageCount, e)
	if !ok {
		return false
	}
	if nextPageIdx != pageIdx {
		kc.onPageChange(nextPageIdx, gg.EventCtx{Layout: nil, Event: e, Window: w})
	}
	e.IsHandled = true
	return true
}

func dataGridHandleSelectAllShortcut(kc dataGridKeydownContext, e *gg.Event, w *gg.Window) bool {
	if !dataGridIsSelectAllShortcut(e) || !kc.multiSelect {
		return false
	}
	if len(kc.rows) == 0 {
		return false
	}
	selected := make(map[string]bool, len(kc.rows))
	for rowIdx, rowData := range kc.rows {
		selected[dataGridRowID(rowData, rowIdx)] = true
	}
	nextSelection := GridSelection{
		AnchorRowID:    dataGridRowID(kc.rows[0], 0),
		ActiveRowID:    dataGridRowID(kc.rows[len(kc.rows)-1], len(kc.rows)-1),
		SelectedRowIDs: selected,
	}
	dataGridSetAnchor(kc.gridID, nextSelection.AnchorRowID, w)
	if kc.onSelectionChange != nil {
		kc.onSelectionChange(nextSelection, gg.EventCtx{Layout: nil, Event: e, Window: w})
	}
	e.IsHandled = true
	return true
}

func dataGridHandleEnterKey(kc dataGridKeydownContext, e *gg.Event, w *gg.Window) bool {
	if e.KeyCode != gg.KeyEnter {
		return false
	}
	if dataGridEditingRowID(kc.gridID, w) != "" {
		dataGridClearEditingRow(kc.gridID, w)
		e.IsHandled = true
		return true
	}
	// No activation configured: Enter is not ours.
	if kc.onRowActivate == nil {
		return false
	}
	rowIdx := dataGridActiveRowIndex(kc.rows, kc.selection)
	if rowIdx >= 0 && rowIdx < len(kc.rows) {
		kc.onRowActivate(kc.rows[rowIdx], gg.EventCtx{Layout: nil, Event: e, Window: w})
		e.IsHandled = true
		return true
	}
	return false
}

// dataGridPageTarget is the position PageUp (dir -1) or PageDown (dir 1)
// moves to from position from. With uniform rows that is pageRows data
// rows. An expanded detail row can be much taller (#1403), so with details
// the step stops before the distance passes one page, and it is one row at
// least. The result can be out of range; the caller clamps it.
func dataGridPageTarget(kc dataGridKeydownContext, visibleIndices []int, from, dir int) int {
	if len(kc.geom.details) == 0 || from >= len(visibleIndices) {
		return from + dir*kc.pageRows
	}
	// A frozen row has no display index: it is outside the scroll body.
	start, inBody := kc.dataToDisplay[visibleIndices[from]]
	if !inBody {
		return from + dir*kc.pageRows
	}
	page := float32(kc.pageRows) * kc.geom.rowHeight
	target := from + dir
	for next := target + dir; next >= 0 && next < len(visibleIndices) &&
		dir*(next-from) <= kc.pageRows; next += dir {
		d, ok := kc.dataToDisplay[visibleIndices[next]]
		if !ok || float32(dir)*(kc.geom.top(d)-kc.geom.top(start)) > page {
			break
		}
		target = next
	}
	return target
}

func dataGridHandleRowNavigationKeys(kc dataGridKeydownContext, visibleIndices []int, e *gg.Event, w *gg.Window) bool {
	isShift := e.Modifiers.Has(gg.ModShift)
	if e.Modifiers&dataGridKeyboardMods != 0 && !isShift {
		return false
	}
	currentIdx := dataGridActiveRowIndex(kc.rows, kc.selection)
	currentPos := slices.Index(visibleIndices, currentIdx)
	targetPos := max(currentPos, 0)

	switch e.KeyCode {
	case gg.KeyUp:
		targetPos--
	case gg.KeyDown:
		targetPos++
	case gg.KeyHome:
		targetPos = 0
	case gg.KeyEnd:
		targetPos = len(visibleIndices) - 1
	case gg.KeyPageUp:
		targetPos = dataGridPageTarget(kc, visibleIndices, targetPos, -1)
	case gg.KeyPageDown:
		targetPos = dataGridPageTarget(kc, visibleIndices, targetPos, 1)
	default:
		return false
	}
	// No selection callback: the keypress selects nothing, so it
	// stays unconsumed for whoever is above us.
	if kc.onSelectionChange == nil {
		return false
	}
	targetPos = max(0, min(len(visibleIndices)-1, targetPos))
	targetIdx := visibleIndices[targetPos]
	targetRowID := dataGridRowID(kc.rows[targetIdx], targetIdx)
	nextSelection := dataGridSelectionForTargetRow(kc, targetRowID, isShift, w)
	kc.onSelectionChange(nextSelection, gg.EventCtx{Layout: nil, Event: e, Window: w})
	if kc.frozenTopIDs[targetRowID] {
		e.IsHandled = true
		return true
	}
	displayIdx, ok := kc.dataToDisplay[targetIdx]
	if !ok || displayIdx < 0 {
		e.IsHandled = true
		return true
	}
	dataGridScrollRowIntoViewEx(kc.viewportH, displayIdx, kc.geom, kc.staticTop, kc.scrollID, w)
	e.IsHandled = true
	return true
}
