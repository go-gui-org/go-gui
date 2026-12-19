package datagrid

import (
	gg "github.com/go-gui-org/go-gui/gui"
)

// CRUDStats is the save state of a grid with the CRUD toolbar (#1629).
// Each unsaved row counts once, so New+Changed+Deleted above 0 means the
// grid has unsaved changes. The toolbar counts a new row as dirty too: its
// "Draft 1 Dirty 2 Delete 0" is New 1, New+Changed 2 and Deleted 0.
type CRUDStats struct {
	// Saving is true while a save runs.
	Saving bool
	// SaveError is the text of the last failed save, as OnCRUDError
	// received it. The grid clears it on Cancel, on the next Add,
	// Delete or cell edit, and when a save starts.
	SaveError string
	// New counts the added rows that are not saved yet.
	New int
	// Changed counts the existing rows with unsaved changes. A row
	// changed and changed back counts until the next page arrives.
	Changed int
	// Deleted counts the deleted rows that are not saved yet.
	Deleted int
}

// GetCRUDStats returns the save state of the named grid. A view can read
// it while it builds, before or after the grid. The grid also changes
// the state while it builds: a page that arrives can end a change, and
// another source drops all of it. It then asks for one more frame, so a
// view that read the state first shows the new one at once.
//
// gridID is the grid's effective ID, as for GetSourceStats. An unknown
// ID reads as a grid with nothing to save. A grid that is gone reads as
// it last was, until the window has shown 50 other grids since; then it
// reads as unknown.
func GetCRUDStats(w *gg.Window, gridID string) CRUDStats {
	dgCrud := gg.StateMapRead[string, dataGridCrudState](w, nsDgCrud)
	if dgCrud == nil {
		return CRUDStats{}
	}
	state, ok := dgCrud.Get(gridID)
	if !ok {
		return CRUDStats{}
	}
	changed := 0
	for rowID := range state.DirtyRowIDs {
		if !state.DraftRowIDs[rowID] {
			changed++
		}
	}
	return CRUDStats{
		Saving:    state.Saving,
		SaveError: state.SaveError,
		New:       len(state.DraftRowIDs),
		Changed:   changed,
		Deleted:   len(state.DeletedRowIDs),
	}
}
