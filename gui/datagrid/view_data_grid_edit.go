package datagrid

import (
	"cmp"
	"maps"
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
	value = dataGridTruncateRunes(value, dataGridMaxCellValueLen)
	dataGridMarkWritten(gridID, rowID, colID, value, w)
	dataGridCrudApplyCellEdit(gridID, crudEnabled, onCellEdit, GridCellEdit{
		RowID:  rowID,
		RowIdx: rowIdx,
		ColID:  colID,
		Value:  value,
	}, e, w)
}

// dataGridLatestCellValue is the cell's value now, for keys sent
// before the next frame shows what the ones before them changed. With
// CRUD it is the working copy, which every change goes through (an
// editor, Escape, the Cancel button). Without it, the value an editor
// wrote since the grid was last built; otherwise value, the cell as
// the last build saw it: that is what the app holds, which may differ
// from what was written if the app rejected or changed it.
func dataGridLatestCellValue(gridID string, crudEnabled bool, rowID, colID, value string, w *gg.Window) string {
	if crudEnabled {
		if current, ok := dataGridCrudCellValue(gridID, rowID, colID, w); ok {
			return current
		}
		return value
	}
	state, _ := gg.StateMap[string, dataGridEditState](w, nsDgEdit, capModerate).Get(gridID)
	if state.BatchBuild != state.Build || state.BatchRowID != rowID {
		return value
	}
	if written, ok := state.Batch[colID]; ok {
		return written
	}
	return value
}

// dataGridMarkWritten notes the value the editor of colID wrote: for
// this frame's later keys, and for Escape when the write belongs to
// the edit of rowID that the kept copy is for (#1490).
func dataGridMarkWritten(gridID, rowID, colID, value string, w *gg.Window) {
	dgES := gg.StateMap[string, dataGridEditState](w, nsDgEdit, capModerate)
	state, ok := dgES.Get(gridID)
	if !ok {
		return
	}
	dataGridBatchWrite(&state, rowID, colID, value)
	if state.OrigRowID == rowID {
		if state.Written == nil {
			state.Written = map[string]string{}
		}
		state.Written[colID] = value
	}
	dgES.Set(gridID, state)
}

// dataGridBatchWrite records value as written to the cell since the
// grid was last built, starting a new record after a build or for
// another row (dataGridLatestCellValue).
func dataGridBatchWrite(state *dataGridEditState, rowID, colID, value string) {
	if state.BatchBuild != state.Build || state.BatchRowID != rowID {
		state.BatchBuild, state.BatchRowID, state.Batch = state.Build, rowID, nil
	}
	if state.Batch == nil {
		state.Batch = map[string]string{}
	}
	state.Batch[colID] = value
}

// dataGridCellEditorView builds the editor of one cell of the editing
// row, width wide: the cell's width less what shares the cell. It looks like the cell it replaces (#1493):
// it draws in the font and size of the cell's textStyle, keeps the text
// inset by PaddingCell, takes no border of its own, fits the column
// however narrow, and sits in the middle of the row.
func dataGridCellEditorView(cfg *DataGridCfg, rowID string, rowIdx int, col GridColumnCfg, value string, textStyle gg.TextStyle, width float32, editorFocusID, gridFocusID string, w *gg.Window) gg.View {
	// An empty style draws as the theme's text in a cell (gg.Text), and
	// as an input's own text in an editor: give the editor the cell's.
	themeText := gg.CurrentTheme().TextStyleDef
	if textStyle == (gg.TextStyle{}) {
		textStyle = themeText
	}
	// An editor keeps the theme's field background, so it keeps the
	// theme's text color on it: the grid's color is for the grid's own
	// background, and white grid text would be white on a white field.
	textStyle.Color = themeText.Color
	// An empty editor measures and draws in its placeholder style, which
	// would otherwise be the theme's text size, not the cell's.
	placeholderStyle := dataGridQuietStyle(cfg, textStyle)
	editorID := editorFocusID
	colID := col.ID
	gridID := cfg.ID
	crudEnabled := dataGridCrudEnabled(cfg)
	onCellEdit := cfg.OnCellEdit

	// Enter ends the edit and keeps what was entered, as in a text
	// cell. A select keeps Enter for its list.
	onEnter := func(ctx gg.EventCtx) {
		dataGridClearEditingRow(gridID, ctx.Window)
		if gridFocusID != "" {
			ctx.Window.SetFocus(gridFocusID)
		}
		ctx.Consume()
	}
	onKeyDown := func(ctx gg.EventCtx) {
		// Keyboard modifiers only: some backends add held mouse
		// buttons to Modifiers.
		if ctx.Event == nil || ctx.Event.KeyCode != gg.KeyEscape ||
			ctx.Event.Modifiers&dataGridKeyboardMods != 0 {
			return
		}
		dataGridCancelCellEdit(gridID, crudEnabled, onCellEdit, rowID, rowIdx, colID, value, gridFocusID, ctx.Event, ctx.Window)
		ctx.Consume()
	}

	// A checkbox does not fill the cell, so the wrapper insets it as
	// the cell insets its text; the other editors inset their own text
	// and fill the cell.
	wrapperPadding := gg.NoPadding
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
			ID:               editorID,
			Selected:         selectVal,
			Items:            options,
			TextStyle:        textStyle,
			PlaceholderStyle: placeholderStyle,
			Sizing:           gg.FillFill,
			NoMinWidthFloor:  true,
			Padding:          cfg.PaddingCell,
			SizeBorder:       gg.NoBorder,
			Radius:           gg.NoRadius,
			OnKeyDown:        onKeyDown,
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
			ID:               editorID,
			Date:             date,
			TextStyle:        textStyle,
			PlaceholderStyle: placeholderStyle,
			Sizing:           gg.FillFill,
			NoMinWidthFloor:  true,
			Padding:          cfg.PaddingCell,
			// Square and borderless, like the other editors. The
			// calendar it opens takes the same border and corners, as
			// the list of a Select does.
			SizeBorder:   gg.NoBorder,
			RadiusBorder: gg.NoRadius,
			OnKeyDown:    onKeyDown,
			OnEnter:      onEnter,
			OnSelect: func(dates []time.Time, ctx gg.EventCtx) {
				if len(dates) == 0 {
					return
				}
				// A blur commits the text even when nothing was typed;
				// the same day is no edit, however the cell spells it.
				// Compared with the value written last: a pick before
				// the next frame may have changed it.
				current := dataGridLatestCellValue(gridID, crudEnabled, rowID, colID, value, ctx.Window)
				if dataGridSameDay(dates[0], dataGridParseEditorDate(current)) {
					return
				}
				nextValue := dates[0].Format("1/2/2006")
				dataGridCommitCellEdit(gridID, crudEnabled, onCellEdit, rowID, rowIdx, colID, nextValue, ctx.Event, ctx.Window)
			},
		})
	case GridCellEditorCheckbox:
		editorTrueValue := cmp.Or(col.EditorTrueValue, "true")
		editorFalseValue := cmp.Or(col.EditorFalseValue, "false")
		checked := dataGridEditorBoolValue(value, editorTrueValue, editorFalseValue)
		box, boxPad := dataGridCheckboxFit(cfg, dataGridLineHeight(textStyle, w), width)
		wrapperPadding = boxPad
		editor = gg.Checkbox(gg.CheckboxCfg{
			ID:       editorID,
			Selected: checked,
			Padding:  gg.NoPadding,
			Size:     gg.SomeF(box),
			// The check keeps the theme's 4 px to the box edge.
			TextStyle: dataGridCheckStyle(box),
			// Forwarded, not resolved: Toggle picks the on/off role
			// from its own state (issue #467).
			Sound:         cfg.Sound,
			SoundDisabled: cfg.SoundDisabled,
			OnKeyDown: func(ctx gg.EventCtx) {
				if ctx.Event != nil && ctx.Event.KeyCode == gg.KeyEnter &&
					ctx.Event.Modifiers&dataGridKeyboardMods == 0 {
					onEnter(ctx)
					return
				}
				onKeyDown(ctx)
			},
			OnClick: func(ctx gg.EventCtx) {
				// From the value written last, not checked: two
				// toggles before the next frame must cancel out.
				current := dataGridLatestCellValue(gridID, crudEnabled, rowID, colID, value, ctx.Window)
				nextValue := editorFalseValue
				if !dataGridEditorBoolValue(current, editorTrueValue, editorFalseValue) {
					nextValue = editorTrueValue
				}
				dataGridCommitCellEdit(gridID, crudEnabled, onCellEdit, rowID, rowIdx, colID, nextValue, ctx.Event, ctx.Window)
			},
		})
	default: // GridCellEditorText
		editor = gg.Input(gg.InputCfg{
			ID:               editorID,
			Text:             value,
			TextStyle:        textStyle,
			PlaceholderStyle: placeholderStyle,
			Sizing:           gg.FillFill,
			NoMinWidthFloor:  true,
			Padding:          cfg.PaddingCell,
			SizeBorder:       gg.NoBorder,
			Radius:           gg.NoRadius,
			OnTextChanged: func(text string, ctx gg.EventCtx) {
				e := &gg.Event{}
				dataGridCommitCellEdit(gridID, crudEnabled, onCellEdit, rowID, rowIdx, colID, text, e, ctx.Window)
			},
			OnKeyDown: onKeyDown,
			OnEnter:   onEnter,
		})
	}

	return gg.Row(gg.ContainerCfg{
		Sizing:     gg.FillFill,
		Padding:    wrapperPadding,
		SizeBorder: gg.NoBorder,
		Spacing:    gg.NoSpacing,
		VAlign:     gg.VAlignMiddle,
		Content:    []gg.View{editor},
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
	// The count says the presses were quick and close. The press number
	// says no other press came between them.
	isDoubleClick := e.ClickCount >= 2 && e.PressSeq == state.LastClickSeq+1 &&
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
	state.LastClickSeq = e.PressSeq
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
	// The copy an edit of this row kept when it ended in this frame is
	// the start of the new edit (dataGridKeepEndedEdit).
	if state.EditingRowID != rowID && state.OrigRowID != rowID {
		dataGridDropEditStart(&state)
	}
	state.EditingRowID = rowID
	dgES.Set(gridID, state)
}

// dataGridDropEditStart forgets the copy of the cells a row had when
// its edit started. An edit that ends and starts again before the next
// frame must not reuse it (#1490).
func dataGridDropEditStart(state *dataGridEditState) {
	state.OrigRowID = ""
	state.OrigCells = nil
	state.OrigDirty = false
	state.OrigCarried = false
	state.CarriedBefore = nil
	state.Written = nil
}

// dataGridKeepEditStart keeps a copy of the editing row's cells from
// the first frame of its edit, before any editor has written to it,
// for Escape to put back (#1490). It drops the copy once no row is
// edited. It runs on each build of the grid, and counts them.
func dataGridKeepEditStart(gridID string, rows []GridRow, editingRowID string, crudEnabled bool, w *gg.Window) {
	dgES := gg.StateMap[string, dataGridEditState](w, nsDgEdit, capModerate)
	state, ok := dgES.Get(gridID)
	if !ok {
		return
	}
	state.Build++
	var built map[string]string
	found := false
	if editingRowID != "" {
		for idx, row := range rows {
			if dataGridRowID(row, idx) == editingRowID {
				built, found = row.Cells, true
				break
			}
		}
	}
	// Not copied: the map is the app's, or the working copy's, which
	// an edit replaces rather than changes.
	state.BuiltRowID, state.BuiltCells, state.BuiltCRUD = editingRowID, built, crudEnabled
	if state.OrigRowID == editingRowID && state.OrigCarried && found {
		// The first build of an edit restarted on a copy carried over
		// from the edit before. The built row shows what the app took
		// of that edit's writes, and it replaces the copy. A cell the
		// restarted edit has written since keeps the copy's value: the
		// built row shows the later write. Only a copy value no build
		// showed yet gives way, if the built row still shows the cell
		// as it was before both writes: then the app took neither. An
		// app that changes a write, such as to upper case, gets the
		// copy's value back on Escape, and changes it again.
		cells := maps.Clone(built)
		if cells == nil {
			cells = make(map[string]string, len(state.Written))
		}
		for col, written := range state.Written {
			before, unbuilt := state.CarriedBefore[col]
			if !unbuilt || built[col] == written || built[col] != before {
				cells[col] = state.OrigCells[col]
			}
		}
		state.OrigCells = cells
		state.OrigCarried = false
		state.CarriedBefore = nil
	} else if state.OrigRowID == editingRowID && !crudEnabled && found {
		// Without CRUD the app can give new rows during the edit. A cell
		// no editor has written follows them; a written one can hold the
		// user's own text by now, so it keeps the value to go back to.
		cells := maps.Clone(built)
		for col := range state.Written {
			if cells == nil {
				cells = make(map[string]string, len(state.Written))
			}
			cells[col] = state.OrigCells[col]
		}
		state.OrigCells = cells
	}
	if state.OrigRowID != editingRowID {
		dataGridDropEditStart(&state)
		if found {
			crud, _ := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate).Get(gridID)
			state.OrigDirty = crud.DirtyRowIDs[editingRowID]
			state.OrigRowID = editingRowID
			state.OrigCells = maps.Clone(built)
		}
	}
	dgES.Set(gridID, state)
}

// dataGridCancelCellEdit is Escape in an editor: it puts back the
// value the cell had when the row's edit started, if its editor wrote
// a different one, ends the edit and gives the focus to the grid
// (#1490). Other cells of the row keep their changes.
func dataGridCancelCellEdit(gridID string, crudEnabled bool, onCellEdit func(GridCellEdit, gg.EventCtx), rowID string, rowIdx int, colID, value, gridFocusID string, e *gg.Event, w *gg.Window) {
	dgES := gg.StateMap[string, dataGridEditState](w, nsDgEdit, capModerate)
	state := dgES.GetOr(gridID, dataGridEditState{})
	if _, written := state.Written[colID]; written && state.OrigRowID == rowID {
		// value is the cell as this frame built it. A key typed since
		// then has already been written, so the working copy is asked
		// when there is one; without it (OnCellEdit), orig is always
		// sent back, as the app may hold a newer value. orig goes back
		// whole: the length limit is for new input only.
		orig := state.OrigCells[colID]
		current, known := value, false
		if crudEnabled {
			current, known = dataGridCrudCellValue(gridID, rowID, colID, w)
		}
		if !known || current != orig {
			dataGridCrudWriteCell(gridID, crudEnabled, onCellEdit, GridCellEdit{
				RowID:  rowID,
				RowIdx: rowIdx,
				ColID:  colID,
				Value:  orig,
			}, e, w)
		}
		// The cell is back to orig: an edit restarted before the
		// next frame starts from it, and so do this frame's later
		// keys (dataGridLatestCellValue).
		delete(state.Written, colID)
		dataGridBatchWrite(&state, rowID, colID, orig)
		dgES.Set(gridID, state)
	}
	if state.OrigRowID == rowID && crudEnabled && !state.OrigDirty {
		dataGridCrudUnmarkIfUnchanged(gridID, rowID, state.OrigCells, w)
	}
	dataGridClearEditingRow(gridID, w)
	if gridFocusID != "" {
		w.SetFocus(gridFocusID)
	}
}

// dataGridCrudUnmarkIfUnchanged clears the row's changed mark when its
// cells in the working copy are back to orig, the cells it had when
// its edit started, before which it was not marked. A new row was
// marked when it was added, so the caller never unmarks it here.
func dataGridCrudUnmarkIfUnchanged(gridID, rowID string, orig map[string]string, w *gg.Window) {
	dgCrud := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate)
	state, ok := dgCrud.Get(gridID)
	if !ok || !state.DirtyRowIDs[rowID] {
		return
	}
	for idx, row := range state.WorkingRows {
		if dataGridRowID(row, idx) != rowID {
			continue
		}
		if !dataGridCellsEqual(row.Cells, orig) {
			return
		}
		delete(state.DirtyRowIDs, rowID)
		dgCrud.Set(gridID, state)
		return
	}
}

// dataGridCrudCellValue is the cell's value in the CRUD working copy;
// false when the row is not there.
func dataGridCrudCellValue(gridID, rowID, colID string, w *gg.Window) (string, bool) {
	state, ok := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate).Get(gridID)
	if !ok {
		return "", false
	}
	for idx, row := range state.WorkingRows {
		if dataGridRowID(row, idx) == rowID {
			return row.Cells[colID], true
		}
	}
	return "", false
}

// dataGridCellsEqual compares two rows' cells; a missing cell is
// empty, as the grid shows it.
func dataGridCellsEqual(a, b map[string]string) bool {
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	for k, v := range b {
		if a[k] != v {
			return false
		}
	}
	return true
}

func dataGridClearEditingRow(gridID string, w *gg.Window) {
	dgES := gg.StateMap[string, dataGridEditState](w, nsDgEdit, capModerate)
	// Default zero state: absent entry means no editing row to clear.
	state := dgES.GetOr(gridID, dataGridEditState{})
	state.EditingRowID = ""
	dataGridKeepEndedEdit(&state, gridID, w)
	dgES.Set(gridID, state)
}

// dataGridKeepEndedEdit turns the copy kept for an edit that ends into
// the row as the edit left it. Keys sent before the next frame can
// start the same row's edit again, and its editors, still on screen,
// can write before any frame keeps a new copy; Escape there must go
// back to this. The next frame drops the copy if no edit started.
func dataGridKeepEndedEdit(state *dataGridEditState, gridID string, w *gg.Window) {
	if state.OrigRowID == "" {
		return
	}
	// The row as it is now, not as the editors wrote it: the CRUD
	// working copy, which a Cancel has already reset; without CRUD,
	// the row as the last build saw it, which leaves out writes the
	// app rejected, plus what was written since that build.
	crud, _ := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate).Get(gridID)
	var cells, before map[string]string
	inCrud := false
	if state.BuiltCRUD {
		for idx, row := range crud.WorkingRows {
			if dataGridRowID(row, idx) == state.OrigRowID {
				cells, inCrud = maps.Clone(row.Cells), true
				break
			}
		}
	}
	if !inCrud {
		base := state.OrigCells
		if state.BuiltRowID == state.OrigRowID {
			base = state.BuiltCells
		}
		cells = maps.Clone(base)
		if state.BatchBuild == state.Build && state.BatchRowID == state.OrigRowID {
			if cells == nil {
				cells = make(map[string]string, len(state.Batch))
			}
			before = make(map[string]string, len(state.Batch))
			for col, value := range state.Batch {
				before[col] = cells[col]
				cells[col] = value
			}
		}
	}
	state.OrigCells = cells
	state.CarriedBefore = before
	state.OrigDirty = crud.DirtyRowIDs[state.OrigRowID]
	state.OrigCarried = true
	state.Written = nil
}

// dataGridSameDay reports two set dates on the same calendar day.
func dataGridSameDay(a, b time.Time) bool {
	if a.IsZero() || b.IsZero() {
		return false
	}
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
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
