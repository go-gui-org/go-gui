package datagrid

import (
	"fmt"
	"maps"
	"strconv"
	"strings"

	gg "github.com/go-gui-org/go-gui/gui"
)

// dataGridCrudClearPendingChanges resets dirty/draft/deleted
// tracking maps to empty.
func dataGridCrudClearPendingChanges(state *dataGridCrudState) {
	state.DirtyRowIDs = map[string]bool{}
	state.DraftRowIDs = map[string]bool{}
	state.DeletedRowIDs = map[string]bool{}
	state.KeptRows = nil
}

func dataGridCrudHasUnsaved(state dataGridCrudState) bool {
	return len(state.DirtyRowIDs) > 0 || len(state.DraftRowIDs) > 0 ||
		len(state.DeletedRowIDs) > 0
}

// dataGridCrudHasUnsavedFor reports unsaved CRUD edits for a grid
// without mutating state. Missing state means nothing to cancel.
func dataGridCrudHasUnsavedFor(gridID string, w *gg.Window) bool {
	dgCrud := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate)
	state, ok := dgCrud.Get(gridID)
	if !ok {
		return false
	}
	return dataGridCrudHasUnsaved(state)
}

// dataGridRowsSignature computes an FNV-1a hash of all row
// IDs and cell values. colIDs is a pre-sorted column list;
// when empty, keys are extracted from the first row.
func dataGridRowsSignature(rows []GridRow, colIDs []string) uint64 {
	if len(rows) == 0 {
		return 0
	}
	h := uint64(gg.Fnv64Offset)
	fallbackKeys := colIDs
	if len(fallbackKeys) == 0 {
		keySet := map[string]bool{}
		for _, row := range rows {
			for key := range row.Cells {
				keySet[key] = true
			}
		}
		fallbackKeys = sortedMapKeys(keySet)
	}
	for idx, row := range rows {
		if idx > 0 {
			h = gg.Fnv64Str(h, dataGridGroupSep)
		}
		rowID := dataGridRowID(row, idx)
		h = gg.Fnv64Str(h, rowID)
		h = gg.Fnv64Str(h, dataGridRecordSep)
		keys := fallbackKeys
		for j, key := range keys {
			if j > 0 {
				h = gg.Fnv64Str(h, dataGridUnitSep)
			}
			h = gg.Fnv64Str(h, key)
			h = gg.Fnv64Byte(h, '=')
			h = gg.Fnv64Str(h, row.Cells[key])
		}
	}
	return h
}

// dataGridCrudResolveCfg syncs the CRUD working copy with the
// source data. Returns the effective cfg (with working rows)
// and the current crud state.
func dataGridCrudResolveCfg(cfg DataGridCfg, w *gg.Window) (DataGridCfg, dataGridCrudState) {
	dgCrud := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate)
	// Default zero state: absent entry means no CRUD state yet.
	state := dgCrud.GetOr(cfg.ID, dataGridCrudState{})

	// Compute signature. The full cell hash runs every frame on
	// the local-rows path: an ID/length shortcut would miss an
	// app-driven cell edit that keeps IDs and length, leaving
	// the working copy stale.
	var signature uint64
	dgSource := gg.StateMap[string, dataGridSourceState](w, nsDgSource, capModerate)
	if srcState, ok := dgSource.Get(cfg.ID); ok {
		signature = srcState.RowsSignature
	} else {
		signature = dataGridRowsSignature(cfg.Rows, nil)
	}

	hasUnsaved := dataGridCrudHasUnsaved(state)
	sourceChanged := state.SourceSignature != 0 && state.SourceSignature != signature
	committed, replaced := state.CommittedRows, false
	if cfg.DataSource != nil && hasUnsaved {
		if !state.PageShown || state.SourceSignature != signature {
			changed := len(state.DirtyRowIDs)
			dataGridCrudShowPage(&state, cfg.Rows)
			replaced = true
			state.SourceSignature = signature
			if len(state.DirtyRowIDs) != changed {
				// The page ended a change. The app's view may have read
				// GetCRUDStats before this grid; one more frame shows it
				// (#1629). From the queue: this frame's Update clears a
				// request made now.
				w.QueueCommand(func(w *gg.Window) { w.InvalidateLayout() })
			}
		}
	} else if (!hasUnsaved && (sourceChanged ||
		len(state.WorkingRows) != len(cfg.Rows))) ||
		(len(state.WorkingRows) == 0 && len(state.CommittedRows) == 0 && len(cfg.Rows) > 0) {
		state.CommittedRows = cloneRows(cfg.Rows)
		replaced = true
		state.WorkingRows = cloneRows(cfg.Rows)
		state.WorkingVersion++
		state.SourceSignature = signature
		state.SourceChanged = false
		dataGridCrudClearPendingChanges(&state)
	} else if hasUnsaved && sourceChanged {
		state.SourceChanged = true
	}
	if replaced {
		dataGridRenewEditStart(cfg.ID, committed, state.CommittedRows, w)
	}
	state.PageShown = cfg.DataSource != nil
	dgCrud.Set(cfg.ID, state)

	loadError := cfg.LoadError
	if state.SaveError != "" {
		loadError = state.SaveError
	}
	out := cfg
	// Publish a memoized copy of the working rows. WorkingVersion
	// bumps on every mutation of the working copy — grid-driven
	// edits and app-input refreshes alike — so a hit means the
	// published rows are still current.
	if state.ClonedRows != nil && state.CloneVersion == state.WorkingVersion {
		out.Rows = state.ClonedRows
	} else {
		out.Rows = cloneRows(state.WorkingRows)
		state.ClonedRows = out.Rows
		state.CloneVersion = state.WorkingVersion
		// Persist the memo: the caller keeps the returned state
		// for the toolbar but never writes it back.
		dgCrud.Set(cfg.ID, state)
	}
	out.LoadError = loadError
	out.Loading = cfg.Loading || state.Saving
	return out, state
}

// dataGridCrudGroup is the CRUD part of the toolbar: the Add, Delete,
// Save and Cancel buttons, the selection count and the save status.
// Add puts the focus on addFocusID: the new row's first editor, which
// keeps the row in edit mode (#1489), or the grid when it has none or
// the new row is not on the page shown.
func dataGridCrudGroup(cfg *DataGridCfg, state dataGridCrudState, caps GridDataCapabilities, hasSource bool, focusID, addFocusID string) gg.View {
	hasUnsaved := dataGridCrudHasUnsaved(state)
	canCreate := !cfg.blocked.add
	canDelete := cfg.blocked.deletesSelected(cfg.Selection, state.DraftRowIDs)
	blocked := cfg.blocked
	selectedCount := len(cfg.Selection.SelectedRowIDs)
	gridID := cfg.ID
	columns := cfg.Columns
	selection := cfg.Selection
	onSelectionChange := cfg.OnSelectionChange
	dataSource := cfg.DataSource
	query := cfg.Query
	onCRUDError := cfg.OnCRUDError
	errCue := cfg.sounds.err
	onRowsChange := cfg.OnRowsChange
	onPageChange := cfg.OnPageChange
	pageSize := cfg.PageSize
	pageIndex := cfg.PageIndex
	scrollID := dataGridScrollID(cfg)

	dirtyCount := len(state.DirtyRowIDs)
	draftCount := len(state.DraftRowIDs)
	deleteCount := len(state.DeletedRowIDs)

	loc := gg.CurrentLocale()
	var status string
	if state.Saving {
		status = loc.StrSaving
	} else if hasUnsaved {
		status = fmt.Sprintf("%s %s %s %s %s %s",
			loc.StrDraft, loc.FormatInt(draftCount),
			loc.StrDirty, loc.FormatInt(dirtyCount),
			loc.StrDelete, loc.FormatInt(deleteCount))
		if state.SourceChanged {
			status += " | " + loc.StrSourceChanged
		}
		// A failed save keeps the changes, so say both (#1630).
		if state.SaveError != "" {
			status = loc.StrSaveFailed + " | " + status
		}
	} else if state.SaveError != "" {
		status = loc.StrSaveFailed
	} else {
		status = loc.StrClean
	}

	// The toolbar line it sits in scrolls sideways, so the group cannot
	// make the grid wider than a narrow parent (#1368).
	return gg.Row(gg.ContainerCfg{
		ID:         gg.ScopeID(gridID, "crud"),
		Sizing:     gg.FitFill,
		Color:      gg.ColorTransparent,
		SizeBorder: gg.NoBorder,
		Padding:    gg.NoPadding,
		Spacing:    gg.SpacingSmall,
		VAlign:     gg.VAlignMiddle,
		Content: []gg.View{
			dataGridBarButton(gg.ScopeID(gridID, "crud_add"), loc.StrAdd, cfg.TextStyleFilter,
				!canCreate || state.Saving, cfg.sounds.click, func(ctx gg.EventCtx) {
					dataGridCrudAddRow(gridID, columns, onSelectionChange, addFocusID, focusID,
						scrollID, pageSize, pageIndex, onPageChange, ctx.Event, ctx.Window)
				}),
			dataGridBarButton(gg.ScopeID(gridID, "crud_delete"), loc.StrDelete, cfg.TextStyleFilter,
				!canDelete || state.Saving, cfg.sounds.click, func(ctx gg.EventCtx) {
					dataGridCrudDeleteSelected(gridID, selection, blocked, onSelectionChange,
						focusID, ctx.Event, ctx.Window)
				}),
			dataGridBarButton(gg.ScopeID(gridID, "crud_save"), loc.StrSave, cfg.TextStyleFilter,
				!hasUnsaved || state.Saving, cfg.sounds.click, func(ctx gg.EventCtx) {
					dataGridCrudSave(dataGridCrudSaveContext{
						gridID:            gridID,
						dataSource:        dataSource,
						query:             query,
						onCRUDError:       onCRUDError,
						onRowsChange:      onRowsChange,
						selection:         selection,
						onSelectionChange: onSelectionChange,
						hasSource:         hasSource,
						caps:              caps,
						focusID:           focusID,
						errCue:            errCue,
					}, ctx.Event, ctx.Window)
				}),
			dataGridBarButton(gg.ScopeID(gridID, "crud_cancel"), loc.StrCancel, cfg.TextStyleFilter,
				(!hasUnsaved && state.SaveError == "") || state.Saving, cfg.sounds.click, func(ctx gg.EventCtx) {
					// The new rows go, so they cannot stay selected.
					next := dataGridSelectionRemoveIDs(selection, state.DraftRowIDs)
					dataGridCrudCancel(gridID, focusID, ctx.Event, ctx.Window)
					if onSelectionChange != nil && len(next.SelectedRowIDs) != len(selection.SelectedRowIDs) {
						onSelectionChange(next, ctx)
					}
				}),
			gg.Text(gg.TextCfg{
				Text:      loc.StrSelected + " " + loc.FormatInt(selectedCount),
				Mode:      gg.TextModeSingleLine,
				TextStyle: dataGridIndicatorTextStyle(cfg.TextStyleFilter),
			}),
			gg.Text(gg.TextCfg{
				Text:      status,
				Mode:      gg.TextModeSingleLine,
				TextStyle: dataGridIndicatorTextStyle(cfg.TextStyleFilter),
			}),
		}})
}

func dataGridCrudDefaultCells(columns []GridColumnCfg) map[string]string {
	cells := make(map[string]string, len(columns))
	for _, col := range columns {
		if col.ID == "" {
			continue
		}
		cells[col.ID] = col.DefaultValue
	}
	return cells
}

// dataGridCrudAddRow adds a draft row at the top and focuses
// editorFocusID, the row's first editor. The draft is shown only on
// the first page: when the grid shows another one and cannot go there
// (no OnPageChange), the editor is not drawn, and focus goes to
// gridFocusID instead (an empty one leaves it where it is). The edit then ends, as with any focus
// that leaves the row (#1489).
func dataGridCrudAddRow(gridID string, columns []GridColumnCfg, onSelectionChange func(GridSelection, gg.EventCtx), editorFocusID, gridFocusID string, scrollID string, pageSize, pageIndex int, onPageChange func(int, gg.EventCtx), e *gg.Event, w *gg.Window) {
	dgCrud := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate)
	// Default zero state: absent entry means no rows added yet.
	state := dgCrud.GetOr(gridID, dataGridCrudState{})
	// The save commits WorkingRows when it finishes. A row added now
	// would be marked saved without ever reaching the source.
	if state.Saving {
		return
	}
	state.NextDraftSeq++
	draftID := dataGridDraftRowIDPrefix(gridID) + strconv.Itoa(state.NextDraftSeq)
	row := GridRow{
		ID:    draftID,
		Cells: dataGridCrudDefaultCells(columns),
	}
	state.WorkingRows = append([]GridRow{row}, state.WorkingRows...)
	state.WorkingVersion++
	if state.DraftRowIDs == nil {
		state.DraftRowIDs = map[string]bool{}
	}
	state.DraftRowIDs[draftID] = true
	if state.DirtyRowIDs == nil {
		state.DirtyRowIDs = map[string]bool{}
	}
	state.DirtyRowIDs[draftID] = true
	state.SaveError = ""
	dgCrud.Set(gridID, state)
	dataGridSetEditingRow(gridID, draftID, w)
	if onSelectionChange != nil {
		next := GridSelection{
			AnchorRowID:    draftID,
			ActiveRowID:    draftID,
			SelectedRowIDs: map[string]bool{draftID: true},
		}
		onSelectionChange(next, gg.EventCtx{Layout: nil, Event: e, Window: w})
	}
	focusID := editorFocusID
	if pageSize > 0 && pageIndex > 0 {
		if onPageChange != nil {
			dgPJ := gg.StateMap[string, int](w, nsDgPendingJump, capModerate)
			dgPJ.Set(gridID, 0)
			onPageChange(0, gg.EventCtx{Layout: nil, Event: e, Window: w})
		} else if _, _, shown, _ := dataGridPageBounds(len(state.WorkingRows), pageSize, pageIndex); shown > 0 {
			// A page past the end shows as the last page, which can
			// be the first one, with the new row on it.
			focusID = gridFocusID
		}
	}
	w.ScrollVerticalTo(scrollID, 0)
	if focusID != "" {
		w.SetFocus(focusID)
	}
	e.IsHandled = true
}

func dataGridCrudDeleteSelected(gridID string, selection GridSelection, blocked dataGridBlocked, onSelectionChange func(GridSelection, gg.EventCtx), focusID string, e *gg.Event, w *gg.Window) {
	if len(selection.SelectedRowIDs) == 0 {
		return
	}
	state, _ := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate).Get(gridID)
	ids := make([]string, 0, len(selection.SelectedRowIDs))
	for rowID, selected := range selection.SelectedRowIDs {
		if selected && rowID != "" && blocked.deletes(rowID, state.DraftRowIDs) {
			ids = append(ids, rowID)
		}
	}
	dataGridCrudDeleteRows(gridID, selection, onSelectionChange, ids, focusID, e, w)
}

// dataGridCrudDeleteRows marks rows as deleted. In a grid with a source
// they can be on any page: the user can select rows on one page and
// press Delete on another (#1578).
func dataGridCrudDeleteRows(gridID string, selection GridSelection, onSelectionChange func(GridSelection, gg.EventCtx), rowIDs []string, focusID string, e *gg.Event, w *gg.Window) {
	if len(rowIDs) == 0 {
		return
	}
	dgCrud := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate)
	// Default zero state: absent entry means nothing to delete.
	state := dgCrud.GetOr(gridID, dataGridCrudState{})
	deleteIDs := make(map[string]bool, len(rowIDs))
	for _, rowID := range rowIDs {
		// PageShown: only a source gets IDs made by the grid.
		madeByGrid := state.PageShown && dataGridSourceMadeRowID(rowID)
		if strings.TrimSpace(rowID) != "" && !madeByGrid {
			deleteIDs[rowID] = true
		}
	}
	if len(deleteIDs) == 0 {
		return
	}
	// Same as dataGridCrudAddRow: a delete made during a save would
	// be marked saved without ever reaching the source.
	if state.Saving {
		return
	}
	if state.DeletedRowIDs == nil {
		state.DeletedRowIDs = map[string]bool{}
	}
	kept := make([]GridRow, 0, len(state.WorkingRows))
	for idx, row := range state.WorkingRows {
		rowID := dataGridRowID(row, idx)
		if deleteIDs[rowID] {
			if state.DraftRowIDs[rowID] {
				delete(state.DraftRowIDs, rowID)
			} else {
				state.DeletedRowIDs[rowID] = true
			}
			delete(state.DirtyRowIDs, rowID)
			continue
		}
		kept = append(kept, row)
	}
	state.WorkingRows = kept
	if state.PageShown {
		for rowID := range deleteIDs {
			// New rows are on every page. A temporary ID that is not
			// there belongs to a row the user dropped, and the source
			// never had it.
			if dataGridIsDraftRowID(gridID, rowID) {
				continue
			}
			state.DeletedRowIDs[rowID] = true
			delete(state.DirtyRowIDs, rowID)
			delete(state.KeptRows, rowID)
		}
	}
	state.WorkingVersion++
	state.SaveError = ""
	// The last change is gone after a save that failed: Cancel has
	// nothing left to do, so load the page again here.
	reload := state.PageStale && !dataGridCrudHasUnsaved(state)
	if reload {
		state.PageStale = false
	}
	dgCrud.Set(gridID, state)
	if reload {
		dataGridSourceForceRefetch(gridID, w)
	}

	editingRow := dataGridEditingRowID(gridID, w)
	if editingRow != "" && deleteIDs[editingRow] {
		dataGridClearEditingRow(gridID, w)
	}
	if onSelectionChange != nil {
		nextSel := dataGridSelectionRemoveIDs(selection, deleteIDs)
		onSelectionChange(nextSel, gg.EventCtx{Layout: nil, Event: e, Window: w})
	}
	if focusID != "" {
		w.SetFocus(focusID)
	}
	e.IsHandled = true
}

func dataGridSelectionRemoveIDs(selection GridSelection, removeIDs map[string]bool) GridSelection {
	selected := make(map[string]bool, len(selection.SelectedRowIDs))
	for rowID, value := range selection.SelectedRowIDs {
		if value && !removeIDs[rowID] {
			selected[rowID] = true
		}
	}
	active := selection.ActiveRowID
	anchor := selection.AnchorRowID
	if removeIDs[active] {
		active = ""
	}
	if removeIDs[anchor] {
		anchor = ""
	}
	return GridSelection{
		AnchorRowID:    anchor,
		ActiveRowID:    active,
		SelectedRowIDs: selected,
	}
}

func dataGridCrudApplyCellEdit(gridID string, crudEnabled bool, onCellEdit func(GridCellEdit, gg.EventCtx), edit GridCellEdit, e *gg.Event, w *gg.Window) {
	if edit.RowID == "" || edit.ColID == "" {
		return
	}
	// Bound unbounded editor input (e.g. a pasted megabyte) before
	// it fans out into working-copy clones and signature hashes.
	edit.Value = dataGridTruncateRunes(edit.Value, dataGridMaxCellValueLen)
	dataGridCrudWriteCell(gridID, crudEnabled, onCellEdit, edit, e, w)
}

// dataGridCrudWriteCell writes edit.Value as given, with no length
// limit, to the CRUD working copy and sends it to OnCellEdit. Escape
// uses it to put back a value the row already had, which may be
// longer than the limit for new input (#1490).
func dataGridCrudWriteCell(gridID string, crudEnabled bool, onCellEdit func(GridCellEdit, gg.EventCtx), edit GridCellEdit, e *gg.Event, w *gg.Window) {
	if crudEnabled {
		dgCrud := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate)
		// Default zero state: absent entry means no edit has been applied.
		state := dgCrud.GetOr(gridID, dataGridCrudState{})
		// Refuse the edit while a save runs: the save commits
		// WorkingRows when it finishes and clears the dirty flags, so
		// this edit would be marked saved without reaching the source.
		if state.Saving {
			return
		}
		for idx, row := range state.WorkingRows {
			if dataGridRowID(row, idx) != edit.RowID {
				continue
			}
			cells := make(map[string]string, len(row.Cells))
			maps.Copy(cells, row.Cells)
			cells[edit.ColID] = edit.Value
			// Keep the identity the row was found by. A row without an
			// ID is keyed by a hash of its cells (dataGridRowAutoID), so
			// the edit would give it a new ID: the open editor would
			// lose its row and DirtyRowIDs would name a row that no
			// longer exists. Pinning edit.RowID keeps both valid.
			state.WorkingRows[idx] = GridRow{
				ID:    edit.RowID,
				Cells: cells,
			}
			state.WorkingVersion++
			if state.DirtyRowIDs == nil {
				state.DirtyRowIDs = map[string]bool{}
			}
			state.DirtyRowIDs[edit.RowID] = true
			state.SaveError = ""
			break
		}
		dgCrud.Set(gridID, state)
	}
	if onCellEdit != nil {
		onCellEdit(edit, gg.EventCtx{Layout: nil, Event: e, Window: w})
	}
}

func dataGridCrudCancel(gridID string, focusID string, e *gg.Event, w *gg.Window) {
	dgCrud := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate)
	// Default zero state: absent entry means no pending changes to cancel.
	state := dgCrud.GetOr(gridID, dataGridCrudState{})
	wasSaving := state.Saving
	failed := state.SaveError != "" || state.PageStale
	if wasSaving {
		// Stop the running save and make its result stale: bumping
		// RequestID makes dataGridCrudApplySaveResult drop it.
		if state.ActiveAbort != nil {
			state.ActiveAbort.Abort()
		}
		state.ActiveAbort = nil
		state.RequestID++
	}
	state.WorkingRows = cloneRows(state.CommittedRows)
	state.WorkingVersion++
	dataGridCrudClearPendingChanges(&state)
	state.SaveError = ""
	state.Saving = false
	state.SourceChanged = false
	state.PageStale = false // loaded again below
	state.ReloadAsked = false
	dgCrud.Set(gridID, state)
	dataGridClearEditingRow(gridID, w)
	if wasSaving || failed {
		// The source can hold other rows than the page shown: the save
		// may have gone through, or have failed because someone else
		// changed a row. Fetch again.
		dataGridSourceForceRefetch(gridID, w)
	}
	if focusID != "" {
		w.SetFocus(focusID)
	}
	e.IsHandled = true
}
