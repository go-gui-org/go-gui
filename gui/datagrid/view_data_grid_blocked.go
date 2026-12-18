package datagrid

import (
	"strconv"
	"strings"

	gg "github.com/go-gui-org/go-gui/gui"
)

// dataGridBlocked is what the user cannot do in a grid with the CRUD
// toolbar, because the app turned it off or the source cannot save it.
// The zero value blocks nothing. Buttons, keys and the double-click all
// ask here, so a change that cannot be saved cannot be made (#1578).
type dataGridBlocked struct {
	add    bool
	edit   bool // cells of rows that exist; a new row can always be filled in
	delete bool // any row: the app turned deleting off
	// deleteSaved: rows the source has, as it cannot delete. A new row
	// is not in the source yet, so the user can still drop it.
	deleteSaved bool
	noID        bool // a row the source gave no ID
}

// newDataGridBlocked is the zero value without the toolbar: the app then
// takes the edits itself, through OnCellEdit.
func newDataGridBlocked(cfg *DataGridCfg, hasSource bool, caps GridDataCapabilities) dataGridBlocked {
	if !dataGridCrudEnabled(cfg) {
		return dataGridBlocked{}
	}
	return dataGridBlocked{
		add:         !boolDefault(cfg.AllowCreate, true) || hasSource && !caps.SupportsCreate,
		edit:        hasSource && !caps.SupportsUpdate,
		delete:      !boolDefault(cfg.AllowDelete, true),
		deleteSaved: hasSource && !caps.SupportsDelete,
		noID:        hasSource,
	}
}

// row reports whether the cells of this row cannot be edited.
func (b dataGridBlocked) row(gridID, rowID string, w *gg.Window) bool {
	if b.noID && dataGridSourceMadeRowID(rowID) {
		return true
	}
	if !b.edit {
		return false
	}
	state, _ := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate).Get(gridID)
	return !state.DraftRowIDs[rowID]
}

const (
	dataGridSourceOffsetRowPrefix = "__src_o_"
	dataGridSourceCursorRowPrefix = "__src_cx_"
)

// dataGridSourceMadeRowID reports whether the grid made this ID, as the
// source gave the row none (dataGridSourceSyntheticRowID). It names a
// place on a page and not a row, so the source cannot know which row a
// change to it means. Only the exact form counts: an ID of the app's own
// may begin like one.
func dataGridSourceMadeRowID(rowID string) bool {
	if idx, ok := strings.CutPrefix(rowID, dataGridSourceOffsetRowPrefix); ok {
		return dataGridIsNumber(idx)
	}
	rest, ok := strings.CutPrefix(rowID, dataGridSourceCursorRowPrefix)
	if !ok {
		return false
	}
	hash, idx, ok := strings.Cut(rest, "_")
	if !ok || len(hash) != 16 || !dataGridIsNumber(idx) {
		return false
	}
	_, err := strconv.ParseUint(hash, 16, 64)
	return err == nil
}

// dataGridDraftRowIDPrefix starts the temporary IDs of a grid's new
// rows; a number follows. A row key, not a scope: it becomes a part of
// composed row IDs, so the grid ID is flattened first. An effective ID
// carries ":" separators that a key part must not contain.
func dataGridDraftRowIDPrefix(gridID string) string {
	return "__draft_" + strings.ReplaceAll(gridID, ":", "_") + "_" // ergonomics-audit:id-part
}

// dataGridIsDraftRowID reports whether rowID has the form of a temporary
// ID of this grid.
func dataGridIsDraftRowID(gridID, rowID string) bool {
	seq, ok := strings.CutPrefix(rowID, dataGridDraftRowIDPrefix(gridID))
	return ok && dataGridIsNumber(seq)
}

func dataGridIsNumber(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return s != ""
}

// deletes reports whether the user can delete this row. drafts are the
// grid's new rows, dataGridCrudState.DraftRowIDs.
func (b dataGridBlocked) deletes(rowID string, drafts map[string]bool) bool {
	switch {
	case b.delete:
		return false
	case b.noID && dataGridSourceMadeRowID(rowID):
		return false
	case b.deleteSaved:
		return drafts[rowID]
	}
	return true
}

// deletesSelected reports whether the selection holds a row the user
// can delete.
func (b dataGridBlocked) deletesSelected(selection GridSelection, drafts map[string]bool) bool {
	for rowID, selected := range selection.SelectedRowIDs {
		if selected && b.deletes(rowID, drafts) {
			return true
		}
	}
	return false
}
