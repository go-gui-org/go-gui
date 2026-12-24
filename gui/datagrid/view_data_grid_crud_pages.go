package datagrid

import (
	"cmp"
	"maps"
	"slices"

	gg "github.com/go-gui-org/go-gui/gui"
)

// The working copy of a source grid holds one page. Unsaved changes
// belong to rows, not to pages: when another page arrives, from the page
// bar, a search, a sort or a reload, they are carried over by row ID
// (#1578).
//
//   - A changed row that is not on the new page waits in KeptRows. Its
//     cells are written again when a page with the row arrives.
//   - A deleted row stays in DeletedRowIDs and out of every page.
//   - New rows stay at the top of every page until they are saved.

// dataGridCrudKeptRow is a changed row that is not on the page shown.
type dataGridCrudKeptRow struct {
	row   GridRow // as a whole, with its changes
	edits []GridCellEdit
}

// dataGridCrudShowPage makes rows, a page the source returned, the
// working copy, with the unsaved changes on top.
func dataGridCrudShowPage(state *dataGridCrudState, rows []GridRow) {
	kept := dataGridCrudKeepChanges(state)
	state.CommittedRows = cloneRows(rows)
	working := make([]GridRow, 0, len(rows)+len(state.DraftRowIDs))
	for _, row := range state.WorkingRows {
		if state.DraftRowIDs[row.ID] {
			working = append(working, row)
		}
	}
	for idx, row := range cloneRows(rows) {
		rowID := dataGridRowID(row, idx)
		if state.DeletedRowIDs[rowID] {
			continue
		}
		if change, ok := kept[rowID]; ok {
			changed := false
			for _, edit := range change.edits {
				changed = changed || row.Cells[edit.ColID] != edit.Value
				row.Cells[edit.ColID] = edit.Value
			}
			if !changed {
				// The source has these values already.
				delete(state.DirtyRowIDs, rowID)
			}
			delete(kept, rowID)
		}
		working = append(working, row)
	}
	state.WorkingRows = working
	state.KeptRows = kept
	state.PageStale = false
	state.WorkingVersion++
}

// dataGridRenewEditStart brings the copy kept for Escape up to date when
// a page replaces the rows the grid had from its source: before and after
// are those rows. A cell the user had not changed when the edit started
// takes its new value, or Escape would write the old one back as a change.
// A change made before the edit stays in the copy (#1672).
func dataGridRenewEditStart(gridID string, before, after []GridRow, w *gg.Window) {
	dgES := gg.StateMap[string, dataGridEditState](w, nsDgEdit, capModerate)
	state, ok := dgES.Get(gridID)
	if !ok || state.OrigRowID == "" {
		return
	}
	was, inBefore := dataGridCellsOf(before, state.OrigRowID)
	now, inAfter := dataGridCellsOf(after, state.OrigRowID)
	if !inBefore || !inAfter {
		return
	}
	cells := maps.Clone(now)
	for _, edit := range dataGridCrudCellEdits(state.OrigRowID, was, state.OrigCells) {
		if cells == nil {
			cells = make(map[string]string)
		}
		cells[edit.ColID] = edit.Value
	}
	state.OrigCells = cells
	state.OrigDirty = state.OrigDirty && !dataGridCellsEqual(cells, now)
	dgES.Set(gridID, state)
}

func dataGridCellsOf(rows []GridRow, rowID string) (map[string]string, bool) {
	for idx, row := range rows {
		if dataGridRowID(row, idx) == rowID {
			return row.Cells, true
		}
	}
	return nil, false
}

// dataGridCrudKeepChanges returns the changed rows of all pages: those
// kept from pages before, and those of the working copy.
func dataGridCrudKeepChanges(state *dataGridCrudState) map[string]dataGridCrudKeptRow {
	kept := maps.Clone(state.KeptRows)
	if len(state.DirtyRowIDs) == 0 {
		return kept
	}
	if kept == nil {
		kept = make(map[string]dataGridCrudKeptRow)
	}
	before := dataGridCrudCommittedCells(state)
	for idx, row := range state.WorkingRows {
		rowID := dataGridRowID(row, idx)
		if !state.DirtyRowIDs[rowID] || state.DraftRowIDs[rowID] {
			continue
		}
		edits := dataGridCrudCellEdits(rowID, before[rowID], row.Cells)
		if len(edits) == 0 {
			delete(state.DirtyRowIDs, rowID) // changed and changed back
			continue
		}
		kept[rowID] = dataGridCrudKeptRow{row: row, edits: edits}
	}
	return kept
}

// dataGridCrudCommittedCells maps the rows as the source returned them
// to their cells.
func dataGridCrudCommittedCells(state *dataGridCrudState) map[string]map[string]string {
	cells := make(map[string]map[string]string, len(state.CommittedRows))
	for idx, row := range state.CommittedRows {
		cells[dataGridRowID(row, idx)] = row.Cells
	}
	return cells
}

// dataGridCrudCellEdits lists the cells that differ, by column ID. A
// missing cell is empty, as the grid shows it.
func dataGridCrudCellEdits(rowID string, before, after map[string]string) []GridCellEdit {
	var edits []GridCellEdit
	for colID, value := range after {
		if before[colID] != value {
			edits = append(edits, GridCellEdit{RowID: rowID, ColID: colID, Value: value})
		}
	}
	for colID, value := range before {
		if _, ok := after[colID]; !ok && value != "" {
			edits = append(edits, GridCellEdit{RowID: rowID, ColID: colID})
		}
	}
	slices.SortFunc(edits, func(a, b GridCellEdit) int {
		return cmp.Compare(a.ColID, b.ColID)
	})
	return edits
}

// dataGridCrudBuildPayload lists what a save sends: new rows, changed
// rows with their changed cells, and the IDs of deleted rows.
func dataGridCrudBuildPayload(state dataGridCrudState) (createRows, updateRows []GridRow, updateEdits []GridCellEdit, deleteIDs []string) {
	before := dataGridCrudCommittedCells(&state)
	for idx, row := range state.WorkingRows {
		rowID := dataGridRowID(row, idx)
		if state.DraftRowIDs[rowID] {
			createRows = append(createRows, row)
			continue
		}
		if !state.DirtyRowIDs[rowID] {
			continue
		}
		if edits := dataGridCrudCellEdits(rowID, before[rowID], row.Cells); len(edits) > 0 {
			updateRows = append(updateRows, row)
			updateEdits = append(updateEdits, edits...)
		}
	}
	for _, rowID := range sortedMapKeys(state.KeptRows) {
		kept := state.KeptRows[rowID]
		updateRows = append(updateRows, kept.row)
		updateEdits = append(updateEdits, kept.edits...)
	}
	return createRows, updateRows, updateEdits, sortedMapKeys(state.DeletedRowIDs)
}
