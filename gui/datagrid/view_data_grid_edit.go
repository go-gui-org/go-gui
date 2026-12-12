package datagrid

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"

	gg "github.com/go-gui-org/go-gui/gui"
)

// --- Cell editors ---

// dataGridCommitCellEdit applies one editor value to the CRUD
// working copy (and the OnCellEdit callback), skipping rows or
// columns without identity.
func dataGridCommitCellEdit(gridID string, crudEnabled bool, onCellEdit func(GridCellEdit, gg.EventCtx), rowID string, rowIdx int, colID, value string, e *gg.Event, w *gg.Window) {
	if rowID == "" || colID == "" {
		return
	}
	dataGridCrudApplyCellEdit(gridID, crudEnabled, onCellEdit, GridCellEdit{
		RowID:  rowID,
		RowIdx: rowIdx,
		ColID:  colID,
		Value:  value,
	}, e, w)
}

func dataGridCellEditorView(cfg *DataGridCfg, rowID string, rowIdx int, col GridColumnCfg, value string, editorFocusID, gridFocusID string, _ *gg.Window) gg.View {
	editorID := editorFocusID
	colID := col.ID
	gridID := cfg.ID
	crudEnabled := dataGridCrudEnabled(cfg)
	onCellEdit := cfg.OnCellEdit

	var editor gg.View
	switch col.Editor {
	case GridCellEditorSelect:
		options := make([]string, len(col.EditorOptions))
		copy(options, col.EditorOptions)
		if len(options) == 0 && value != "" {
			options = []string{value}
		}
		var selectVal []string
		if value != "" {
			selectVal = []string{value}
		}
		editor = gg.Select(gg.SelectCfg{
			ID:         editorID,
			Selected:   selectVal,
			Items:      options,
			Sizing:     gg.FillFill,
			Padding:    gg.NoPadding,
			SizeBorder: gg.NoBorder,
			Radius:     gg.NoRadius,
			OnSelect: func(selected []string, ctx gg.EventCtx) {
				nextValue := ""
				if len(selected) > 0 {
					nextValue = selected[0]
				}
				dataGridCommitCellEdit(gridID, crudEnabled, onCellEdit, rowID, rowIdx, colID, nextValue, ctx.Event, ctx.Window)
			},
		})
	case GridCellEditorDate:
		date := dataGridParseEditorDate(value)
		editor = gg.InputDate(gg.InputDateCfg{
			ID:      editorID,
			Date:    date,
			Sizing:  gg.FillFill,
			Padding: gg.NoPadding,
			OnSelect: func(dates []time.Time, ctx gg.EventCtx) {
				if len(dates) == 0 {
					return
				}
				nextValue := dates[0].Format("1/2/2006")
				dataGridCommitCellEdit(gridID, crudEnabled, onCellEdit, rowID, rowIdx, colID, nextValue, ctx.Event, ctx.Window)
			},
		})
	case GridCellEditorCheckbox:
		checked := dataGridEditorBoolValue(value)
		editorTrueValue := cmp.Or(col.EditorTrueValue, "true")
		editorFalseValue := cmp.Or(col.EditorFalseValue, "false")
		editor = gg.Checkbox(gg.CheckboxCfg{
			ID:       editorID,
			Selected: checked,
			Padding:  gg.NoPadding,
			// Forwarded, not resolved: Toggle picks the on/off role
			// from its own state (issue #467).
			Sound:         cfg.Sound,
			SoundDisabled: cfg.SoundDisabled,
			OnClick: func(ctx gg.EventCtx) {
				nextValue := editorFalseValue
				if !checked {
					nextValue = editorTrueValue
				}
				dataGridCommitCellEdit(gridID, crudEnabled, onCellEdit, rowID, rowIdx, colID, nextValue, ctx.Event, ctx.Window)
			},
		})
	default: // GridCellEditorText
		editor = gg.Input(gg.InputCfg{
			ID:         editorID,
			Text:       value,
			Sizing:     gg.FillFill,
			Padding:    gg.NoPadding,
			SizeBorder: gg.NoBorder,
			Radius:     gg.NoRadius,
			OnTextChanged: func(text string, ctx gg.EventCtx) {
				e := &gg.Event{}
				dataGridCommitCellEdit(gridID, crudEnabled, onCellEdit, rowID, rowIdx, colID, text, e, ctx.Window)
			},
			OnEnter: func(ctx gg.EventCtx) {
				dataGridClearEditingRow(gridID, ctx.Window)
				if gridFocusID != "" {
					ctx.Window.SetFocus(gridFocusID)
				}
				ctx.Consume()
			},
		})
	}

	return gg.Row(gg.ContainerCfg{
		Sizing:  gg.FillFill,
		Padding: gg.NoPadding,
		Spacing: gg.NoSpacing,
		Content: []gg.View{editor},
	})
}

// dataGridEditFocusGone reports that the editing row's edit ends: the
// focus is outside its editors, and was already in the last frame. The
// editors stay for that one frame, because an editor that writes its
// value on blur does so from its own layout hook: a date typed into a
// date editor is written when the focus leaves it. The frame asks for
// the next one, so the edit ends without waiting for an event.
func dataGridEditFocusGone(gridID string, w *gg.Window) bool {
	dgES := gg.StateMap[string, dataGridEditState](w, nsDgEdit, capModerate)
	// Default zero state: absent entry means the focus has not left.
	state := dgES.GetOr(gridID, dataGridEditState{})
	if dataGridFocusKeepsEdit(gridID, w.FocusID()) {
		if state.FocusLeft {
			state.FocusLeft = false
			dgES.Set(gridID, state)
		}
		return false
	}
	if !state.FocusLeft {
		state.FocusLeft = true
		dgES.Set(gridID, state)
		w.InvalidateLayout()
		return false
	}
	state.FocusLeft = false
	dgES.Set(gridID, state)
	return true
}

// dataGridFocusKeepsEdit reports whether the focus focus keeps a row in
// edit mode: it is in one of the grid's editors, an editor's own popup
// (a date picker) included. Anywhere else, the grid itself too, the
// edit ends; the values stay, as each change is written at once
// (#1489). It runs each frame a row is in edit mode, so it allocates
// nothing.
func dataGridFocusKeepsEdit(gridID, focus string) bool {
	rest, ok := strings.CutPrefix(focus, gridID)
	if !ok {
		return false
	}
	rest, ok = strings.CutPrefix(rest, gg.IDSep+dataGridEditFocusScope+gg.IDSep)
	return ok && rest != ""
}

// dataGridTrackRowEditClick starts editing a row on a double-click on
// one of its editable cells, with the cursor in that cell's editor. A
// double-click is two clicks on the same cell. On a cell that cannot be
// edited it starts nothing, and ends the edit when that row was open.
// Two clicks that hit no cell, such as on the divider beside pinned
// columns, count as a double-click there too: a divider belongs to no
// cell, so it ends the edit as well.
func dataGridTrackRowEditClick(gridID string, editEnabled bool, editorFocusBase string, colCount int, columns []GridColumnCfg, row *gg.Layout, rowID string, gridFocusID string, e *gg.Event, w *gg.Window) {
	if !editEnabled || dataGridHasKeyboardModifiers(e) {
		return
	}
	if dataGridFirstEditableColumnIndexEx(columns) < 0 {
		return
	}
	dgES := gg.StateMap[string, dataGridEditState](w, nsDgEdit, capModerate)
	// Default zero state: absent entry means no prior row-click recorded.
	state := dgES.GetOr(gridID, dataGridEditState{})

	colID, hit := dataGridClickedColID(row, gridID, rowID, e)
	isDoubleClick := state.LastClickRowID == rowID && state.LastClickColID == colID &&
		state.LastClickFrame > 0 && e.FrameCount-state.LastClickFrame <= dataGridEditDoubleClickFrames
	if isDoubleClick {
		state.LastClickRowID = ""
		state.LastClickColID = ""
		state.LastClickFrame = 0
		col := -1
		if hit {
			col = slices.IndexFunc(columns, func(c GridColumnCfg) bool { return c.ID == colID })
		}
		if col < 0 || !columns[col].Editable {
			// The row click has already moved the focus to the grid.
			state.EditingRowID = ""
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
	}
	state.LastClickRowID = rowID
	state.LastClickColID = colID
	state.LastClickFrame = e.FrameCount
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

// hasAnyModifiers checks if the event has any of the specified keyboard modifiers
func hasAnyModifiers(e *gg.Event, modifiers ...gg.Modifier) bool {
	return slices.ContainsFunc(modifiers, e.Modifiers.Has)
}

func dataGridHasKeyboardModifiers(e *gg.Event) bool {
	return hasAnyModifiers(e, gg.ModShift, gg.ModCtrl, gg.ModAlt, gg.ModSuper)
}

func dataGridFirstEditableColumnIndex(cfg *DataGridCfg, columns []GridColumnCfg) int {
	if !dataGridEditingEnabled(cfg) {
		return -1
	}
	return dataGridFirstEditableColumnIndexEx(columns)
}

func dataGridFirstEditableColumnIndexEx(columns []GridColumnCfg) int {
	for idx, col := range columns {
		if col.Editable {
			return idx
		}
	}
	return -1
}

// dataGridEditFocusScope namespaces editor-cell focus IDs under their
// grid. Composition and the base-prefix form both derive from it, so
// the two cannot drift apart.
const dataGridEditFocusScope = "efocus"

// dataGridCellEditorFocusBaseID returns the focus-ID prefix for
// editor cells. Each cell appends its column index.
// The prefix is completed only by dataGridEditorFocusIDFromBase,
// which appends exactly as ScopeIDN would; both derive from
// dataGridEditFocusScope, so the forward build and the key-handler
// lookup cannot drift apart (the #519 absolute-ID exception).
func dataGridCellEditorFocusBaseID(cfg *DataGridCfg, colCount int) string {
	if colCount <= 0 {
		return ""
	}
	return gg.ScopeID(cfg.ID, dataGridEditFocusScope) + gg.IDSep
}

func dataGridCellEditorFocusID(cfg *DataGridCfg, colCount, rowIdx, colIdx int) string {
	if colCount <= 0 || rowIdx < 0 || colIdx < 0 || colIdx >= colCount {
		return ""
	}
	return gg.ScopeIDN(cfg.ID, dataGridEditFocusScope, colIdx)
}

func dataGridEditorFocusIDFromBase(base string, colCount, colIdx int) string {
	if base == "" || colCount <= 0 || colIdx < 0 || colIdx >= colCount {
		return ""
	}
	return base + strconv.Itoa(colIdx)
}

// dataGridEditorFocusTarget returns the ID to focus to edit in the
// editor editorID of columns[col]. A date editor takes typing in its
// text field, which InputDate scopes as "input" under its own ID;
// focus on the date field itself takes no typing.
func dataGridEditorFocusTarget(editorID string, columns []GridColumnCfg, col int) string {
	if editorID == "" || col < 0 || col >= len(columns) ||
		columns[col].Editor != GridCellEditorDate {
		return editorID
	}
	return gg.ScopeID(editorID, "input")
}

func dataGridEditingRowID(gridID string, w *gg.Window) string {
	dgES := gg.StateMap[string, dataGridEditState](w, nsDgEdit, capModerate)
	if state, ok := dgES.Get(gridID); ok {
		return state.EditingRowID
	}
	return ""
}

func dataGridSetEditingRow(gridID, rowID string, w *gg.Window) {
	dgES := gg.StateMap[string, dataGridEditState](w, nsDgEdit, capModerate)
	// Default zero state: absent entry means no editing row was set yet.
	state := dgES.GetOr(gridID, dataGridEditState{})
	state.EditingRowID = rowID
	dgES.Set(gridID, state)
}

func dataGridClearEditingRow(gridID string, w *gg.Window) {
	dgES := gg.StateMap[string, dataGridEditState](w, nsDgEdit, capModerate)
	// Default zero state: absent entry means no editing row to clear.
	state := dgES.GetOr(gridID, dataGridEditState{})
	state.EditingRowID = ""
	dgES.Set(gridID, state)
}

func dataGridEditorBoolValue(value string) bool {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "1", "true", "yes", "y", "on":
		return true
	}
	return false
}

func dataGridParseEditorDate(value string) time.Time {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return time.Time{}
	}
	for _, layout := range []string{
		"1/2/2006",
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02 15:04:05",
		"2006-01-02",
		time.RFC3339,
	} {
		if parsed, err := time.Parse(layout, trimmed); err == nil {
			return parsed
		}
	}
	// Unparseable stays empty: inventing today would write a date
	// the user never typed on confirm. InputDate renders zero as
	// no selection.
	return time.Time{}
}
