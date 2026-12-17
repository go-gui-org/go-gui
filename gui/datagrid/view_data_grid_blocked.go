package datagrid

import (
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
	delete bool
	noID   bool // the cells of a row the source gave no ID
}

// newDataGridBlocked is the zero value without the toolbar: the app then
// takes the edits itself, through OnCellEdit.
func newDataGridBlocked(cfg *DataGridCfg, hasSource bool, caps GridDataCapabilities) dataGridBlocked {
	if !dataGridCrudEnabled(cfg) {
		return dataGridBlocked{}
	}
	return dataGridBlocked{
		add:    !boolDefault(cfg.AllowCreate, true) || hasSource && !caps.SupportsCreate,
		edit:   hasSource && !caps.SupportsUpdate,
		delete: !boolDefault(cfg.AllowDelete, true) || hasSource && !caps.SupportsDelete,
		noID:   hasSource,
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
// change to it means.
func dataGridSourceMadeRowID(rowID string) bool {
	return strings.HasPrefix(rowID, dataGridSourceOffsetRowPrefix) ||
		strings.HasPrefix(rowID, dataGridSourceCursorRowPrefix)
}

// dataGridSelectionDeletable reports whether the selection holds a row
// the Delete button can delete.
func dataGridSelectionDeletable(selection GridSelection) bool {
	for rowID, selected := range selection.SelectedRowIDs {
		if selected && !dataGridSourceMadeRowID(rowID) {
			return true
		}
	}
	return false
}
