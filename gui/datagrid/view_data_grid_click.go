package datagrid

import (
	"slices"
	"strings"

	gg "github.com/go-gui-org/go-gui/gui"
)

// The grid's two double-click targets, a cell (starts an edit) and a resize
// handle (auto-fits the column), each pair the second press with a record of
// the first. Event.ClickCount says only that two presses were quick and close,
// not that nothing came between them, and a record has no age. So a press on
// one thing in the grid must drop the records of the others, or a later press
// within a few pixels counts as the first half of a double-click.

// dataGridFilterPressed reports whether a filter input of the grid was pressed
// since a click that left the focus on recorded. Such an input takes its own
// press, so the focus is how the grid learns of it. Only a move to a filter
// input counts: the focus can move for reasons that have nothing to do with a
// press, such as OnSelectionChange.
func dataGridFilterPressed(gridID string, columns []GridColumnCfg, recorded string, w *gg.Window) bool {
	focus := w.FocusID()
	if focus == "" || focus == recorded {
		return false
	}
	return slices.ContainsFunc(columns, func(c GridColumnCfg) bool {
		return focus == gg.ScopeID(gridID, "filter", c.ID)
	})
}

// dataGridForgetCellClick drops the recorded cell.
func dataGridForgetCellClick(gridID string, w *gg.Window) {
	dgES := gg.StateMap[string, dataGridEditState](w, nsDgEdit, capModerate)
	// Write only when there is a record: most presses have none to drop.
	if state, ok := dgES.Get(gridID); ok && state.LastClickRowID != "" {
		state.LastClickRowID = ""
		state.LastClickColID = ""
		dgES.Set(gridID, state)
	}
}

// dataGridForgetHandleClick drops the recorded resize handle.
func dataGridForgetHandleClick(gridID string, w *gg.Window) {
	dgRS := gg.StateMap[string, dataGridResizeState](w, nsDgResize, capModerate)
	if state, ok := dgRS.Get(gridID); ok && state.LastClickColID != "" {
		state.LastClickColID = ""
		dgRS.Set(gridID, state)
	}
}

// dataGridForgetClicks drops both records, for a press on something that is
// no double-click target.
func dataGridForgetClicks(gridID string, w *gg.Window) {
	dataGridForgetCellClick(gridID, w)
	dataGridForgetHandleClick(gridID, w)
}

// dataGridTrackRowEditClick starts editing a row on a double-click on
// one of its editable cells, with the cursor in that cell's editor. A
// double-click is two clicks on the same cell. On a cell that cannot be
// edited it starts nothing, and ends the edit when that row was open.
// Two clicks that hit no cell, such as on the divider beside pinned
// columns, count as a double-click there too: a divider belongs to no
// cell, so it ends the edit as well.
func dataGridTrackRowEditClick(gridID string, editEnabled bool, editorFocusBase string, colCount int, columns []GridColumnCfg, row *gg.Layout, rowID string, gridFocusID string, e *gg.Event, w *gg.Window) {
	// A blocked row is a different target from the recorded cell.
	if !editEnabled {
		dataGridForgetCellClick(gridID, w)
		return
	}
	if dataGridFirstEditableColumnIndexEx(columns) < 0 {
		return
	}
	dgES := gg.StateMap[string, dataGridEditState](w, nsDgEdit, capModerate)
	// Default zero state: absent entry means no prior row-click recorded.
	state := dgES.GetOr(gridID, dataGridEditState{})

	// A modifier click selects, and is no half of a double-click. It
	// still counts in Event.ClickCount, so forget the recorded cell, or a
	// quick plain click after it would pair with an older one.
	if dataGridHasKeyboardModifiers(e) {
		dataGridForgetCellClick(gridID, w)
		return
	}

	colID, hit := dataGridClickedColID(row, gridID, rowID, e)
	// The count says the presses were quick and close. The record says
	// they hit the same cell.
	isDoubleClick := e.ClickCount >= 2 &&
		state.LastClickRowID == rowID && state.LastClickColID == colID
	if isDoubleClick {
		state.LastClickRowID = ""
		state.LastClickColID = ""
		col := -1
		if hit {
			col = slices.IndexFunc(columns, func(c GridColumnCfg) bool { return c.ID == colID })
		}
		if col < 0 || !columns[col].Editable {
			// The row click has already moved the focus to the grid.
			state.EditingRowID = ""
			dataGridKeepEndedEdit(&state, gridID, w)
			dgES.Set(gridID, state)
			return
		}
		state.EditingRowID = rowID
		dgES.Set(gridID, state)
		editorFocusID := dataGridEditorFocusTarget(
			dataGridEditorFocusIDFromBase(editorFocusBase, colCount, col), columns, col)
		if editorFocusID != "" {
			w.SetFocus(editorFocusID)
		} else if gridFocusID != "" {
			w.SetFocus(gridFocusID)
		}
		return
	}
	if state.EditingRowID != "" && state.EditingRowID != rowID {
		state.EditingRowID = ""
		dataGridKeepEndedEdit(&state, gridID, w)
	}
	state.LastClickRowID = rowID
	state.LastClickColID = colID
	state.LastClickFocus = w.FocusID()
	dgES.Set(gridID, state)
}

// dataGridClickedColID is the column ID of the row's cell under the
// pointer, and false when the pointer is on no cell. A cell has no click
// handler of its own, which would cost a closure per cell, so the row
// finds it by the cells' visible areas: a cell scrolled under a pinned
// column is hit only where it shows. In OnClick the pointer is relative
// to the row. It runs on every row click of an editable grid, so it
// allocates nothing.
//
// Known limit: neighbouring cells overlap by the border width, so on a
// shared border both match, and the earlier cell wins although the
// later one is drawn on top. Nobody aims at a border to edit a cell, so
// it is left so.
func dataGridClickedColID(row *gg.Layout, gridID, rowID string, e *gg.Event) (string, bool) {
	if row == nil || row.Shape == nil || e == nil {
		return "", false
	}
	return dataGridCellAt(row, row.Shape.X+e.MouseX, row.Shape.Y+e.MouseY, gridID, rowID, 0)
}

// dataGridCellAt walks a row's layout for the cell that holds the
// point x, y. A row holds its cells directly or in the scroll window of
// pinned columns, so the walk stays shallow; it does not look inside a
// cell.
func dataGridCellAt(ly *gg.Layout, x, y float32, gridID, rowID string, depth int) (string, bool) {
	if ly.Shape != nil {
		if colID, ok := dataGridCellColID(ly.Shape.ID, gridID, rowID); ok {
			return colID, ly.Shape.PointInShape(x, y)
		}
	}
	if depth >= 4 {
		return "", false
	}
	for i := range ly.Children {
		if colID, ok := dataGridCellAt(&ly.Children[i], x, y, gridID, rowID, depth+1); ok {
			return colID, true
		}
	}
	return "", false
}

// dataGridCellColID reads the column ID out of a cell ID, the string
// gg.ScopeID(gridID, "cell", rowID, colID) builds, without building
// it: an empty part is left out, as ScopeID leaves it out.
func dataGridCellColID(id, gridID, rowID string) (string, bool) {
	rest, first := id, true
	var ok bool
	for _, part := range [...]string{gridID, "cell", rowID} {
		if part == "" {
			continue
		}
		if !first {
			if rest, ok = strings.CutPrefix(rest, gg.IDSep); !ok {
				return "", false
			}
		}
		if rest, ok = strings.CutPrefix(rest, part); !ok {
			return "", false
		}
		first = false
	}
	if rest == "" {
		return "", true // a column with an empty ID
	}
	colID, ok := strings.CutPrefix(rest, gg.IDSep)
	if !ok || colID == "" || strings.Contains(colID, gg.IDSep) {
		return "", false
	}
	return colID, true
}
