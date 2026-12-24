package datagrid

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	gg "github.com/go-gui-org/go-gui/gui"
)

// dataGridCrudReplaceCreatedRows replaces draft rows with the rows the
// source returned. It returns the new ID of each draft, and a warning
// when a new row came back without one. Matching is by draft ID, not
// position, so a draft deleted or reordered while saving cannot misalign
// the rows.
func dataGridCrudReplaceCreatedRows(rows []GridRow, newRows, created []GridRow) (map[string]string, string) {
	replace := map[string]string{}
	byDraft := make(map[string]GridRow, len(newRows))
	withID := 0
	for idx, row := range created {
		if row.ID == "" {
			continue
		}
		withID++
		if idx < len(newRows) && newRows[idx].ID != "" {
			byDraft[newRows[idx].ID] = row
		}
	}
	for idx := range rows {
		draftID := rows[idx].ID
		if row, ok := byDraft[draftID]; ok {
			rows[idx] = row
			replace[draftID] = row.ID
			delete(byDraft, draftID)
		}
	}
	if withID != len(newRows) {
		return replace, fmt.Sprintf("grid: source returned %d created rows with an ID, expected %d", withID, len(newRows))
	}
	return replace, ""
}

func dataGridCrudRemapSelection(selection GridSelection, onSelectionChange func(GridSelection, gg.EventCtx), replaceIDs map[string]string, e *gg.Event, w *gg.Window) {
	if onSelectionChange == nil || len(replaceIDs) == 0 {
		return
	}
	selected := make(map[string]bool, len(selection.SelectedRowIDs))
	for rowID, value := range selection.SelectedRowIDs {
		if !value {
			continue
		}
		if nextID, ok := replaceIDs[rowID]; ok {
			selected[nextID] = true
		} else {
			selected[rowID] = true
		}
	}
	active := selection.ActiveRowID
	if id, ok := replaceIDs[active]; ok {
		active = id
	}
	anchor := selection.AnchorRowID
	if id, ok := replaceIDs[anchor]; ok {
		anchor = id
	}
	onSelectionChange(GridSelection{
		AnchorRowID:    anchor,
		ActiveRowID:    active,
		SelectedRowIDs: selected,
	}, gg.EventCtx{Layout: nil, Event: e, Window: w})
}

// dataGridCrudMutationResult holds the outcome of async
// mutation execution.
type dataGridCrudMutationResult struct {
	errMsg    string    // error message (empty on success)
	newRows   []GridRow // the new rows sent (for replace mapping)
	created   []GridRow // the same rows as the source returned them
	requestID uint64    // dataGridCrudState.RequestID the save ran under
	// run is the save's controller. It is unique to the save, while
	// requestID starts over when the grid's state is evicted and created
	// again (#1597).
	run *gg.GridAbortController
}

type dataGridCrudSaveContext struct {
	selection         GridSelection
	dataSource        DataGridDataSource
	onCRUDError       func(string, gg.EventCtx)
	onRowsChange      func([]GridRow, gg.EventCtx)
	onSelectionChange func(GridSelection, gg.EventCtx)
	query             GridQueryState
	gridID            string
	focusID           string
	errCue            gg.SoundCue
	caps              GridDataCapabilities
	hasSource         bool
}

func dataGridCrudSave(ctx dataGridCrudSaveContext, e *gg.Event, w *gg.Window) {
	gridID := ctx.gridID
	dgCrud := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate)
	// Default zero state: absent entry means nothing to save.
	state := dgCrud.GetOr(gridID, dataGridCrudState{})
	if state.Saving || !dataGridCrudHasUnsaved(state) {
		return
	}
	createRows, updateRows, updateEdits, deleteIDs := dataGridCrudBuildPayload(state)
	// Fail fast on unbounded batches instead of fanning one save
	// into an unbounded mutation storm that holds locks for ages.
	// The working copy is kept: nothing was attempted, so there is
	// nothing to roll back, and the user can shrink the batch and
	// retry.
	if len(createRows) > dataGridMaxMutationBatch ||
		len(updateRows) > dataGridMaxMutationBatch ||
		len(deleteIDs) > dataGridMaxMutationBatch {
		dataGridCrudSaveFailed(gridID, fmt.Sprintf("grid %s: mutation batch exceeds %d per kind", gridID, dataGridMaxMutationBatch),
			ctx.onCRUDError, ctx.errCue, e, w)
		return
	}
	state.Saving = true
	state.SaveError = ""
	dgCrud.Set(gridID, state)

	// A cell changed and changed back leaves nothing to send.
	unchanged := len(createRows) == 0 && len(updateEdits) == 0 && len(deleteIDs) == 0
	if ctx.hasSource && !unchanged {
		source := ctx.dataSource
		if source == nil {
			dataGridCrudSaveFailed(gridID, fmt.Sprintf("grid %s: data source unavailable", gridID),
				ctx.onCRUDError, ctx.errCue, e, w)
			return
		}
		// Pre-validate capabilities.
		if len(createRows) > 0 && !ctx.caps.SupportsCreate {
			dataGridCrudSaveFailed(gridID, "grid: create not supported", ctx.onCRUDError, ctx.errCue, e, w)
			return
		}
		if len(updateEdits) > 0 && !ctx.caps.SupportsUpdate {
			dataGridCrudSaveFailed(gridID, "grid: update not supported", ctx.onCRUDError, ctx.errCue, e, w)
			return
		}
		if len(deleteIDs) > 0 && !ctx.caps.SupportsDelete {
			dataGridCrudSaveFailed(gridID, "grid: delete not supported", ctx.onCRUDError, ctx.errCue, e, w)
			return
		}
		query := ctx.query
		onCRUDError := ctx.onCRUDError
		onRowsChange := ctx.onRowsChange
		selection := ctx.selection
		onSelectionChange := ctx.onSelectionChange
		focusID := ctx.focusID
		errCue := ctx.errCue
		wCtx := w.Ctx()
		// Cancel any prior in-flight save and set up abort for
		// this save so slow mutations can observe cancellation.
		if state.ActiveAbort != nil {
			state.ActiveAbort.Abort()
		}
		ctrl := gg.NewGridAbortController()
		state.ActiveAbort = ctrl
		state.RequestID++
		nextRequestID := state.RequestID
		dgCrud.Set(gridID, state)
		// Deep-copy the payload: WorkingRows cell maps stay live
		// under further keystrokes while the save runs, so the
		// goroutine must not share them.
		req := GridMutationRequest{
			GridID:     gridID,
			Query:      query,
			NewRows:    cloneRows(createRows),
			Edits:      slices.Clone(updateEdits),
			EditedRows: cloneRows(updateRows),
			DeletedIDs: slices.Clone(deleteIDs),
			Signal:     ctrl.Signal,
			RequestID:  nextRequestID,
		}
		// Close any open cell editor. Edits are refused while Saving
		// (see dataGridCrudApplyCellEdit), so an editor left open would
		// take keystrokes that go nowhere.
		dataGridClearEditingRow(gridID, w)
		// A load that still runs starts again after the save
		// (dataGridCrudSaving).
		if src, ok := dataGridSourceStateOf(w, gridID); ok && src.Loading {
			dataGridSourceForceRefetch(gridID, w)
		}
		go func() {
			result := dataGridCrudMutationResult{newRows: createRows, requestID: nextRequestID, run: ctrl}
			if res, err := source.MutateData(req); err != nil {
				result.errMsg = cmp.Or(err.Error(), "grid: save failed")
			} else {
				result.created = res.Created
			}
			if wCtx.Err() != nil {
				return
			}
			w.QueueCommand(func(w *gg.Window) {
				dataGridCrudApplySaveResult(gridID, result,
					onCRUDError, onRowsChange, selection, onSelectionChange,
					focusID, errCue, w)
			})
		}()
	} else {
		// Local-rows mode, or nothing to send: no I/O, apply immediately.
		dataGridCrudFinishSave(gridID, ctx.onRowsChange, ctx.hasSource, ctx.focusID, e, w)
	}
	e.IsHandled = true
}

// dataGridCrudSaving reports a running save. The grid loads nothing until
// it ends: a page loaded meanwhile can show what the save then takes back,
// and the grid would drop the change as saved (#1672).
func dataGridCrudSaving(gridID string, w *gg.Window) bool {
	dgCrud := gg.StateMapRead[string, dataGridCrudState](w, nsDgCrud)
	if dgCrud == nil {
		return false
	}
	state, _ := dgCrud.Get(gridID)
	return state.Saving
}

func dataGridCrudApplySaveResult(gridID string, result dataGridCrudMutationResult, onCRUDError func(string, gg.EventCtx), onRowsChange func([]GridRow, gg.EventCtx), selection GridSelection, onSelectionChange func(GridSelection, gg.EventCtx), focusID string, errCue gg.SoundCue, w *gg.Window) {
	e := &gg.Event{}
	// A result from a save that was cancelled (Escape) or replaced by
	// a newer save is stale. Applying it would restore or commit rows
	// the user has since discarded or changed, and clear the flags of
	// the save that now runs. dataGridCrudCancel and dataGridCrudSave
	// both bump RequestID, so a mismatch means the result is stale. So
	// does another controller: the grid's state was evicted and created
	// again, and a save of the new state has the old save's number.
	dgCrud := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate)
	if cur, ok := dgCrud.Get(gridID); !ok ||
		cur.RequestID != result.requestID || cur.ActiveAbort != result.run {
		return
	}
	if result.errMsg != "" {
		dataGridCrudSaveFailed(gridID, result.errMsg, onCRUDError, errCue, e, w)
		return
	}
	// Default zero state: absent entry means save was not in CRUD mode.
	state := dgCrud.GetOr(gridID, dataGridCrudState{})
	replaceIDs, createWarn := dataGridCrudReplaceCreatedRows(
		state.WorkingRows, result.newRows, result.created)
	// The source has saved everything, so the changes are done. A new
	// row it returned no ID for leaves the grid, or the next Save would
	// save it twice. The reload shows it.
	lost := map[string]bool{}
	for _, row := range result.newRows {
		if _, ok := replaceIDs[row.ID]; !ok && state.DraftRowIDs[row.ID] {
			lost[row.ID] = true
		}
	}
	if len(lost) > 0 {
		state.WorkingRows = slices.DeleteFunc(state.WorkingRows, func(row GridRow) bool { return lost[row.ID] })
		selection = dataGridSelectionRemoveIDs(selection, lost)
		if len(replaceIDs) == 0 && onSelectionChange != nil {
			onSelectionChange(selection, gg.EventCtx{Layout: nil, Event: e, Window: w})
		}
	}
	state.WorkingVersion++
	dgCrud.Set(gridID, state)
	dataGridCrudRemapSelection(selection, onSelectionChange, replaceIDs, e, w)
	dataGridCrudFinishSave(gridID, onRowsChange, true, focusID, e, w)
	if createWarn != "" {
		dataGridCrudSaveFailed(gridID, createWarn, onCRUDError, errCue, e, w)
	}
}

func dataGridCrudFinishSave(gridID string, onRowsChange func([]GridRow, gg.EventCtx), hasSource bool, focusID string, e *gg.Event, w *gg.Window) {
	dgCrud := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate)
	// Default zero state: absent entry means no CRUD state to finalize.
	state := dgCrud.GetOr(gridID, dataGridCrudState{})
	state.CommittedRows = cloneRows(state.WorkingRows)
	dataGridCrudClearPendingChanges(&state)
	state.WorkingVersion++
	state.Saving = false
	state.ActiveAbort = nil
	state.SaveError = ""
	state.PageStale = false // loaded again below
	state.SourceChanged = false
	state.SourceSignature = dataGridRowsSignature(state.CommittedRows, nil)
	dgCrud.Set(gridID, state)
	dataGridClearEditingRow(gridID, w)
	rowsCopy := cloneRows(state.WorkingRows)
	if onRowsChange != nil {
		onRowsChange(rowsCopy, gg.EventCtx{Layout: nil, Event: e, Window: w})
	}
	if hasSource {
		dataGridSourceApplyLocalMutation(gridID, rowsCopy, w)
		dataGridSourceForceRefetch(gridID, w)
	}
	if focusID != "" {
		w.SetFocus(focusID)
	}
}

// dataGridCrudSaveFailed ends a save that saved nothing. The unsaved
// changes stay, so the user can correct them and save again.
func dataGridCrudSaveFailed(gridID, errMsg string, onCRUDError func(string, gg.EventCtx), errCue gg.SoundCue, e *gg.Event, w *gg.Window) {
	dgCrud := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate)
	// Default zero state: absent entry means there is nothing to keep.
	state := dgCrud.GetOr(gridID, dataGridCrudState{})
	state.Saving = false
	state.ActiveAbort = nil
	state.SaveError = errMsg
	state.PageStale = true
	dgCrud.Set(gridID, state)
	w.InvalidateLayout()
	// Every CRUD failure funnels through here, so this is the one emit
	// site. Before the callback, like every other cue. datagrid is
	// outside gui/, so it goes through the exported seam rather than
	// the unexported playSoundCue (issue #469).
	w.PlaySoundCue(errCue)
	if onCRUDError != nil {
		onCRUDError(errMsg, gg.EventCtx{Layout: nil, Event: e, Window: w})
	}
}

// --- helpers ---

func cloneRows(rows []GridRow) []GridRow {
	if rows == nil {
		return nil
	}
	out := make([]GridRow, len(rows))
	for i, row := range rows {
		cells := make(map[string]string, len(row.Cells))
		maps.Copy(cells, row.Cells)
		out[i] = GridRow{ID: row.ID, Cells: cells}
	}
	return out
}

func sortedMapKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
