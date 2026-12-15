package datagrid

import (
	"fmt"
	"slices"

	gg "github.com/go-gui-org/go-gui/gui"
)

// dataGridHeaderRow builds the header row with all column
// header cells.
// handleColID is the column whose resize handle is under the pointer.
func dataGridHeaderRow(cfg *DataGridCfg, columns []GridColumnCfg, columnWidths map[string]float32, focusID string, hoveredColID, handleColID, resizingColID, focusedColID string) gg.View {
	cells := newDataGridRowCells(cfg, len(columns))
	for idx, col := range columns {
		width := dataGridColumnWidthFor(col, columnWidths)
		showControls := dataGridShowHeaderControls(col.ID, hoveredColID, resizingColID, focusedColID)
		// The handle of a column's end border reaches into the next
		// cell, when that cell sits next to it: a pinned part ends at
		// the pin edge.
		var lead dataGridResizeLead
		if idx > 0 && columns[idx-1].Resizable &&
			dataGridPinPart(&cfg.pins, idx-1) == dataGridPinPart(&cfg.pins, idx) {
			prev := &columns[idx-1]
			lead = dataGridResizeLead{
				col:   prev,
				width: dataGridColumnWidthFor(*prev, columnWidths),
			}
		}
		// The strip paints only while the pointer is on either zone of
		// the column's handle (and in the drag color while it is
		// resized): a strip for a focused or hovered column stayed beside
		// the one under the pointer, two strips at once.
		stripShown := col.ID == handleColID
		cells.add(dataGridHeaderCell(cfg, col, idx, len(columns), width, focusID, showControls, stripShown, resizingColID, lead))
	}
	cells.addTail()
	return gg.Row(gg.ContainerCfg{
		Height:      dataGridHeaderHeight(cfg),
		Sizing:      gg.FillFixed,
		Color:       gg.ColorTransparent,
		ColorBorder: cfg.ColorsRow.Border,
		SizeBorder:  gg.NoBorder,
		Padding:     gg.NoPadding,
		Spacing:     gg.SpacingPx(-cfg.SizeBorder.Or(0)),
		Content:     cells.views(),
	})
}

// dataGridResizeLead is the column whose end border is a header cell's
// start border, when the cell holds part of that column's resize
// handle.
type dataGridResizeLead struct {
	col   *GridColumnCfg // nil: no handle at the cell's start
	width float32
}

func dataGridHeaderCell(cfg *DataGridCfg, col GridColumnCfg, colIdx, colCount int, width float32, focusID string, showControls, stripShown bool, resizingColID string, lead dataGridResizeLead) gg.View {
	hasReorder := showControls && cfg.OnColumnOrderChange != nil && col.Reorderable
	hasPin := showControls && cfg.OnColumnPinChange != nil
	headerFocusID := dataGridHeaderCellID(cfg.ID, col.ID)

	// A resize handle sits on the border between two cells: one zone at
	// the end of the column it resizes, one at the start of the next
	// cell. A zone takes the place of the padding on its side; padding
	// wider than the zone stays as a gap, so the label does not move,
	// and padding narrower than the zone gives up label room. On a side
	// with a zone the cell's padding is minus its border: the content
	// box, and with it the clip, then reaches the cell's edge, and the
	// zone covers the border too. The divider is part of the handle.
	pad := cfg.PaddingHeader.Or(gg.PaddingNone)
	border := cfg.SizeBorder.Or(0)
	zones := dataGridHeaderZoneLayout(width, border, pad, lead.col != nil, col.Resizable)
	cellPad, contentPad := dataGridHeaderCellPads(pad, border, zones, lead.col != nil, col.Resizable)
	headerControls := dataGridHeaderControlState(width, contentPad, hasReorder, hasPin)

	content := make([]gg.View, 0, 7)
	if lead.col != nil {
		content = append(content, dataGridResizeHandle(cfg, *lead.col, lead.width, zones.zone,
			gg.ScopeID(cfg.ID, dataGridResizeLeadScope, lead.col.ID), true, false, resizingColID))
		if zones.leadGap > 0 {
			content = append(content, dataGridHeaderGap(zones.leadGap))
		}
	}
	indicator := dataGridHeaderIndicator(cfg.Query, col.ID)

	labelContent := make([]gg.View, 0, 2)
	labelContent = append(labelContent, gg.Text(gg.TextCfg{
		Text:      col.Title,
		Mode:      gg.TextModeSingleLine,
		TextStyle: cfg.TextStyleHeader,
	}))
	if indicator != "" {
		labelContent = append(labelContent, gg.Text(gg.TextCfg{
			Text:      indicator,
			Mode:      gg.TextModeSingleLine,
			TextStyle: dataGridIndicatorTextStyle(cfg.TextStyleHeader),
		}))
	}

	if headerControls.showLabel {
		content = append(content, gg.Row(gg.ContainerCfg{
			Sizing:     gg.FillFill,
			Clip:       true,
			Padding:    gg.NoPadding,
			SizeBorder: gg.NoBorder, // or it takes room from the label's line
			HAlign:     col.Align,
			VAlign:     gg.VAlignMiddle,
			Spacing:    gg.SpacingPx(6),
			Content:    labelContent,
		}))
	} else {
		content = append(content, gg.Row(gg.ContainerCfg{
			Sizing:     gg.FillFill,
			Padding:    gg.NoPadding,
			SizeBorder: gg.NoBorder, // or it takes room from a resize zone in a narrow cell
		}))
	}
	if headerControls.showReorder {
		content = append(content, dataGridReorderControls(cfg, col))
	}
	if headerControls.showPin {
		content = append(content, dataGridPinControl(cfg, col))
	}
	if col.Resizable {
		if zones.trailGap > 0 {
			content = append(content, dataGridHeaderGap(zones.trailGap))
		}
		content = append(content, dataGridResizeHandle(cfg, col, width, zones.zone,
			gg.ScopeID(cfg.ID, dataGridResizeScope, col.ID), false, stripShown, resizingColID))
	}

	onQueryChange := cfg.OnQueryChange
	query := cfg.Query
	multiSort := boolDefault(cfg.MultiSort, true)
	colSortable := col.Sortable
	colID := col.ID
	var headerHover gg.HoverStyle
	if colSortable {
		headerHover = gg.HoverStyle{
			Color:  cfg.ColorsHeader.Hover,
			Cursor: gg.CursorPointingHand,
		}
	}
	headerSorted := dataGridSortIndex(query.Sorts, colID) >= 0
	headerA11YState := gg.AccessStateNone
	if headerSorted {
		headerA11YState = gg.AccessStateSelected
	}

	headerSound := gg.SoundNone
	if colSortable && onQueryChange != nil {
		headerSound = cfg.sounds.selection
	}

	return gg.Row(gg.ContainerCfg{
		ID:          dataGridHeaderCellID(cfg.ID, col.ID),
		A11YRole:    gg.AccessRoleGridCell,
		A11YCfg:     gg.A11YCfg{A11YLabel: col.Title},
		A11YState:   headerA11YState,
		Width:       width,
		Sizing:      gg.FixedFill,
		Padding:     cellPad,
		Clip:        true,
		Color:       cfg.ColorsHeader.Base,
		ColorBorder: cfg.ColorsRow.Border,
		SizeBorder:  cfg.SizeBorder,
		Radius:      gg.NoRadius, // square: borders collapse into grid lines; a round corner notches them
		SnapAsRule:  dataGridCellSnap(cfg),
		Spacing:     gg.NoSpacing,
		// Sorting picks one of the column's orders, so the selection
		// role. A non-sortable column has nothing to pick and stays
		// silent (issue #467).
		Sound: headerSound,
		OnClick: func(ctx gg.EventCtx) {
			ctx.Consume()
			if colSortable && onQueryChange != nil {
				shiftSort := multiSort && ctx.Event.Modifiers.Has(gg.ModShift)
				next := dataGridToggleSort(query, colID, multiSort, shiftSort)
				onQueryChange(next, gg.EventCtx{Layout: nil, Event: ctx.Event, Window: ctx.Window})
			}
			if headerFocusID != "" {
				ctx.Window.SetFocus(headerFocusID)
			} else if focusID != "" {
				ctx.Window.SetFocus(focusID)
			}
		},
		// Painted by gui, not an OnHover closure: a pointer move inside
		// the cell then needs no rebuild (#977). A disabled grid
		// disables the cell too, and gui skips hover on it.
		Hover:     headerHover,
		Focusable: true,
		Content:   content,
	})
}

func dataGridReorderControls(cfg *DataGridCfg, col GridColumnCfg) gg.View {
	onColumnOrderChange := cfg.OnColumnOrderChange
	baseOrder, _ := dataGridColumnOrderAndMap(cfg.Columns, cfg.ColumnOrder)
	hidden := cfg.HiddenColumnIDs
	colID := col.ID
	leftArrow := "\u25C0"  // ◀
	rightArrow := "\u25B6" // ▶
	if cfg.rtl() {
		leftArrow, rightArrow = rightArrow, leftArrow
	}

	reorderCB := func(delta int) func(*gg.Event, *gg.Window) {
		return func(e *gg.Event, w *gg.Window) {
			if onColumnOrderChange == nil {
				e.IsHandled = true
				return
			}
			nextOrder := dataGridColumnOrderMove(baseOrder, colID, delta, hidden)
			if len(nextOrder) == len(baseOrder) && slices.Equal(nextOrder, baseOrder) {
				e.IsHandled = true
				return
			}
			onColumnOrderChange(nextOrder, gg.EventCtx{Layout: nil, Event: e, Window: w})
			e.IsHandled = true
		}
	}

	return gg.Row(gg.ContainerCfg{
		Padding:    gg.NoPadding,
		SizeBorder: gg.NoBorder,
		Spacing:    gg.SpacingPx(dataGridHeaderReorderSpacing),
		Width:      dataGridHeaderControlsWidth(true, false),
		Sizing:     gg.FixedFill,
		Content: []gg.View{
			dataGridOrderButton(gg.ScopeID(cfg.ID, dataGridReorderLeftScope, colID), leftArrow, cfg.TextStyleHeader, cfg.ColorsHeader.Hover, cfg.sounds.selection, reorderCB(-1)),
			dataGridOrderButton(gg.ScopeID(cfg.ID, dataGridReorderRightScope, colID), rightArrow, cfg.TextStyleHeader, cfg.ColorsHeader.Hover, cfg.sounds.selection, reorderCB(1)),
		},
	})
}

func dataGridOrderButton(id, label string, baseStyle gg.TextStyle, hoverColor gg.Color, cue gg.SoundCue, cb func(*gg.Event, *gg.Window)) gg.View {
	return dataGridIndicatorButton(id, label, baseStyle, hoverColor, false, dataGridHeaderControlWidth, cue,
		func(ctx gg.EventCtx) {
			cb(ctx.Event, ctx.Window)
		})
}

// dataGridIndicatorButton builds one header/toolbar control.
//
// id is a parameter rather than derived from label because label is a
// locale string (gg.CurrentLocale().StrAdd and friends). An ID that
// tracked the label would change identity on a locale switch, moving
// the button's focus and per-widget state with it.
// cue is a parameter rather than read from a Cfg here: this helper is
// shared by the header, the toolbar and both pagers, and each of those
// already knows which role its control takes (issue #467).
func dataGridIndicatorButton(id, label string, baseStyle gg.TextStyle, hoverColor gg.Color, disabled bool, width float32, cue gg.SoundCue, onClick func(gg.EventCtx)) gg.View {
	sizing := gg.FitFill
	if width > 0 {
		sizing = gg.FixedFill
	}
	return gg.Button(gg.ButtonCfg{
		ID:         id,
		Width:      width,
		Sizing:     sizing,
		Padding:    gg.NoPadding,
		SizeBorder: gg.NoBorder,
		Radius:     gg.NoRadius,
		Color:      gg.ColorTransparent,
		Colors:     gg.ColorSet{Base: gg.ColorTransparent, Hover: hoverColor, Click: hoverColor, Focus: gg.ColorTransparent, Border: gg.ColorTransparent, BorderFocus: gg.ColorTransparent},
		Disabled:   disabled,
		// SoundDisabled as well as Sound: gg.ButtonCfg resolves its
		// own precedence, and a resolved gg.SoundNone reads there as
		// "unset" and falls back to the theme. Saying both makes
		// silence stick (issue #467).
		Sound:         cue,
		SoundDisabled: cue == gg.SoundNone,
		// Wrapped rather than passed through: every toolbar control
		// sits inside the focusable grid, which takes focus on any
		// click that reaches it. The consume-class pre-mark stops that
		// today; consuming here keeps it stopped if spec §4.3b removes
		// the pre-mark, and does it once for all eight controls.
		OnClick: func(ctx gg.EventCtx) {
			onClick(ctx)
			ctx.Consume()
		},
		Content: []gg.View{
			gg.Text(gg.TextCfg{
				Text:      label,
				Mode:      gg.TextModeSingleLine,
				TextStyle: dataGridIndicatorTextStyle(baseStyle),
			}),
		},
	})
}

func dataGridPinControl(cfg *DataGridCfg, col GridColumnCfg) gg.View {
	leftArrow := "\u21A4"  // ↤
	rightArrow := "\u21A6" // ↦
	// A left-pinned column is at the start of the row, on the right
	// under RTL.
	if cfg.rtl() {
		leftArrow, rightArrow = rightArrow, leftArrow
	}
	var label string
	switch col.Pin {
	case GridColumnPinNone:
		label = "\u2022" // •
	case GridColumnPinLeft:
		label = leftArrow
	case GridColumnPinRight:
		label = rightArrow
	}
	onColumnPinChange := cfg.OnColumnPinChange
	colID := col.ID
	colPin := col.Pin

	return dataGridIndicatorButton(gg.ScopeID(cfg.ID, dataGridPinScope, col.ID), label, cfg.TextStyleHeader, cfg.ColorsHeader.Hover,
		false, dataGridHeaderControlWidth, cfg.sounds.selection, func(ctx gg.EventCtx) {
			if onColumnPinChange == nil {
				return
			}
			nextPin := dataGridColumnNextPin(colPin)
			onColumnPinChange(colID, nextPin, ctx)
			ctx.Consume()
		})
}

func dataGridFilterRow(cfg *DataGridCfg, columns []GridColumnCfg, columnWidths map[string]float32) gg.View {
	cells := newDataGridRowCells(cfg, len(columns))
	for _, col := range columns {
		cells.add(dataGridFilterCell(cfg, col, dataGridColumnWidthFor(col, columnWidths)))
	}
	cells.addTail()
	// The cells pad their inputs with PaddingFilter. Padding the row at
	// the top or bottom too would move the cells' lines off the lines of
	// the rows above and below, which overlap them (#1450).
	pf := cfg.PaddingFilter.Or(gg.PaddingNone)
	return gg.Row(gg.ContainerCfg{
		Height:      dataGridFilterHeight(cfg),
		Sizing:      gg.FillFixed,
		Color:       cfg.ColorFilter,
		ColorBorder: cfg.ColorsRow.Border,
		SizeBorder:  gg.NoBorder,
		Padding:     gg.NewPadding(0, pf.Right, 0, pf.Left),
		Spacing:     gg.SpacingPx(-cfg.SizeBorder.Or(0)),
		Content:     cells.views(),
	})
}

func dataGridFilterCell(cfg *DataGridCfg, col GridColumnCfg, width float32) gg.View {
	query := cfg.Query
	value := dataGridQueryFilterValue(query, col.ID)
	inputID := gg.ScopeID(cfg.ID, "filter", col.ID)
	onQueryChange := cfg.OnQueryChange
	colID := col.ID
	var placeholder string
	if col.Filterable {
		placeholder = gg.CurrentLocale().StrFilter
	}
	disabled := !col.Filterable || onQueryChange == nil
	look := dataGridFilterInputLook(cfg, !disabled)

	return gg.Row(gg.ContainerCfg{
		ID:          gg.ScopeID(cfg.ID, "filter_cell", col.ID),
		Width:       width,
		Sizing:      gg.FixedFill,
		Padding:     look.cellPadding,
		Color:       gg.ColorTransparent,
		ColorBorder: cfg.ColorsRow.Border,
		SizeBorder:  cfg.SizeBorder,
		Radius:      gg.NoRadius, // square: borders collapse into grid lines; a round corner notches them
		SnapAsRule:  dataGridCellSnap(cfg),
		Spacing:     gg.NoSpacing,
		Content: []gg.View{
			gg.Input(gg.InputCfg{
				ID:               inputID,
				Text:             value,
				Placeholder:      placeholder,
				PlaceholderStyle: dataGridPlaceholderStyle(cfg),
				Disabled:         disabled,
				Sizing:           gg.FillFill,
				// The cell is fixed at the column width, which is
				// often narrower than the theme field floor. The
				// floor is for standalone form fields; here it
				// would push the fill-sized input over the next
				// column (issue #640).
				NoMinWidthFloor: true,
				Padding:         gg.NewPadding(0, cfg.PaddingCell.Or(gg.PaddingNone).Right, 0, cfg.PaddingCell.Or(gg.PaddingNone).Left), // text lines up with the cells below
				SizeBorder:      look.border,
				Radius:          look.radius,
				Color:           cfg.ColorFilter,
				Colors:          look.colors,
				TextStyle:       cfg.TextStyleFilter,
				OnTextChanged: func(text string, ctx gg.EventCtx) {
					if onQueryChange == nil {
						return
					}
					next := dataGridQuerySetFilter(query, colID, text)
					e := &gg.Event{}
					onQueryChange(next, gg.EventCtx{Layout: nil, Event: e, Window: ctx.Window})
				},
			}),
		},
	})
}

// dataGridFilterLook is how the inputs of the filter row look.
type dataGridFilterLook struct {
	cellPadding gg.Padding
	border      gg.Border
	radius      gg.Radius
	colors      gg.ColorSet
}

// dataGridFilterInputLook gives each filter input the border of
// SizeBorderFilter, a small gap to the cell's lines and the theme's
// corners and focus border. With no border, and for an input that takes
// no text (a column that cannot be filtered), the input is a plain
// cell, its fill reaching the cell's lines (issue #1451).
func dataGridFilterInputLook(cfg *DataGridCfg, enabled bool) dataGridFilterLook {
	colors := gg.ColorSet{Hover: cfg.ColorFilter, Border: cfg.ColorsRow.Border}
	if !enabled || cfg.SizeBorderFilter.Or(0) <= 0 {
		return dataGridFilterLook{
			cellPadding: cfg.PaddingFilter,
			border:      gg.NoBorder,
			radius:      gg.NoRadius,
			colors:      colors,
		}
	}
	pf := cfg.PaddingFilter.Or(gg.PaddingNone)
	if cfg.filterFit.dropBorder {
		return dataGridFilterLook{
			cellPadding: cfg.PaddingFilter,
			border:      gg.NoBorder,
			radius:      gg.NoRadius,
			colors:      colors,
		}
	}
	// Setting Border alone would pin the focus border to it too.
	colors.BorderFocus = gg.CurrentTheme().ColorBorderFocus
	in := dataGridBarInset
	if cfg.filterFit.dropInset {
		in = 0
	}
	return dataGridFilterLook{
		cellPadding: gg.NewPadding(pf.Top+in, pf.Right+in, pf.Bottom+in, pf.Left+in),
		border:      cfg.SizeBorderFilter,
		colors:      colors,
	}
}

// dataGridFilterFit is what the bordered inputs of the filter row give
// up when the row is too short for their text: first the gap around
// them, then the border. The zero value gives up nothing. Since #1456
// dataGridFitHeights grows the header to hold the text and the border,
// so a grid built by New gives up only the gap; dropBorder is a guard
// for a cfg that was not fitted.
type dataGridFilterFit struct {
	dropInset  bool
	dropBorder bool
}

// newDataGridFilterFit measures the filter row's room against the line
// height of its text. Without a text measurer the line is the text size.
func newDataGridFilterFit(cfg *DataGridCfg, w *gg.Window) dataGridFilterFit {
	if !cfg.ShowFilterRow {
		return dataGridFilterFit{}
	}
	line := dataGridLineHeight(cfg.TextStyleFilter, w)
	// The cell's own border takes room too, at its top and bottom.
	room := dataGridFilterHeight(cfg) - 2*cfg.SizeBorder.Or(0) -
		cfg.PaddingFilter.Or(gg.PaddingNone).Height() - 2*cfg.SizeBorderFilter.Or(0)
	switch {
	case room-2*dataGridBarInset >= line:
		return dataGridFilterFit{}
	case room >= line:
		return dataGridFilterFit{dropInset: true}
	default:
		return dataGridFilterFit{dropInset: true, dropBorder: true}
	}
}

// dataGridStartResize leaves the focus where it is, at the start and on
// release: a focused header cell keeps its controls shown, so a focus
// move left the handle and the pin and reorder buttons up after the
// drag, and a click on a column's edge does not select the column
// (#1474).
func dataGridStartResize(gridID string, width float32, rows []GridRow, textStyleHeader, textStyle gg.TextStyle, paddingCell gg.Padding, col GridColumnCfg, startMouseX float32, e *gg.Event, w *gg.Window) {
	dgRS := gg.StateMap[string, dataGridResizeState](w, nsDgResize, capModerate)
	// Default zero state: absent entry means no resize in progress.
	runtime := dgRS.GetOr(gridID, dataGridResizeState{})

	if runtime.LastClickColID == col.ID && runtime.LastClickFrame > 0 &&
		e.FrameCount-runtime.LastClickFrame <= dataGridResizeDoubleClickFrames {
		fitWidth := dataGridAutoFitWidth(rows, textStyleHeader, textStyle, paddingCell, col, w)
		dataGridSetColumnWidth(gridID, col, fitWidth, w)
		runtime.Active = false
		runtime.LastClickFrame = 0
		runtime.LastClickColID = ""
		dgRS.Set(gridID, runtime)
		e.IsHandled = true
		return
	}

	runtime.Active = true
	runtime.ColID = col.ID
	runtime.StartMouseX = startMouseX
	// The width on screen: a flex column shows more than its base (#1457).
	runtime.StartWidth = width
	runtime.LastClickFrame = e.FrameCount
	runtime.LastClickColID = col.ID
	dgRS.Set(gridID, runtime)

	w.MouseLock(gg.MouseLockCfg{
		MouseMove: func(ctx gg.EventCtx) {
			dataGridResizeDrag(gridID, col, ctx.Event, ctx.Window)
		},
		MouseUp: func(ctx gg.EventCtx) {
			dataGridEndResize(gridID, ctx.Window)
			ctx.Window.MouseUnlock()
		},
		Cancel: func(w *gg.Window) {
			// Clear the active flag so the header stops drawing the
			// resize affordance. The column keeps its dragged width,
			// as it would on release.
			dataGridEndResize(gridID, w)
		},
	})
	e.IsHandled = true
}

func dataGridResizeDrag(gridID string, col GridColumnCfg, e *gg.Event, w *gg.Window) {
	dgRS := gg.StateMap[string, dataGridResizeState](w, nsDgResize, capModerate)
	runtime, ok := dgRS.Get(gridID)
	if !ok || !runtime.Active || runtime.ColID != col.ID {
		return
	}
	delta := e.MouseX - runtime.StartMouseX
	nextWidth := runtime.StartWidth + delta
	dataGridSetColumnWidth(gridID, col, nextWidth, w)
	w.SetMouseCursorEW()
	e.IsHandled = true
}

func dataGridEndResize(gridID string, w *gg.Window) {
	dgRS := gg.StateMap[string, dataGridResizeState](w, nsDgResize, capModerate)
	runtime, ok := dgRS.Get(gridID)
	if !ok {
		return
	}
	runtime.Active = false
	dgRS.Set(gridID, runtime)
}

func dataGridAutoFitWidth(rows []GridRow, textStyleHeader, textStyle gg.TextStyle, paddingCell gg.Padding, col GridColumnCfg, w *gg.Window) float32 {
	if w.TextMeasurer() == nil {
		// The same 600 as below: a flex column's Width has no cap (#1457).
		return dataGridClampWidth(col, min(dataGridColumnWidthFor(col, nil), col.MaxWidth.Get(600)))
	}
	longest := w.TextMeasurer().TextWidth(dataGridOneLine(col.Title), textStyleHeader)
	style := textStyle
	if col.TextStyle != nil {
		style = *col.TextStyle
	}
	// A date column fits the dates it shows, not the stored ones.
	dateFormat := dataGridDateFormat([]GridColumnCfg{col})
	sample := rows
	if len(rows) > dataGridAutofitMaxRows {
		sample = rows[:dataGridAutofitMaxRows]
	}
	for _, row := range sample {
		value := dataGridShownValue(&col, row.Cells[col.ID], dateFormat)
		width := w.TextMeasurer().TextWidth(dataGridOneLine(value), style)
		if width > longest {
			longest = width
		}
	}
	// A flex column with no MaxWidth keeps the 600 default here: one long cell must not make it huge (#1457).
	return dataGridClampWidth(col, min(longest+paddingCell.Width()+dataGridAutofitPadding, col.MaxWidth.Get(600)))
}

func dataGridHeaderIndicator(query GridQueryState, colID string) string {
	idx := dataGridSortIndex(query.Sorts, colID)
	if idx < 0 {
		return ""
	}
	sort := query.Sorts[idx]
	dir := "\u25B2" // ▲
	if sort.Dir != GridSortAsc {
		dir = "\u25BC" // ▼
	}
	if len(query.Sorts) > 1 {
		return fmt.Sprintf("%d%s", idx+1, dir)
	}
	return dir
}

func dataGridActiveResizeColID(gridID string, w *gg.Window) string {
	dgRS := gg.StateMap[string, dataGridResizeState](w, nsDgResize, capModerate)
	if runtime, ok := dgRS.Get(gridID); ok && runtime.Active {
		return runtime.ColID
	}
	return ""
}

func dataGridHeaderFocusedColID(cfg *DataGridCfg, columns []GridColumnCfg, focusID string) string {
	colID := dataGridHeaderColIDFromLayoutID(cfg.ID, focusID)
	if colID == "" {
		return ""
	}
	for _, c := range columns {
		if c.ID == colID {
			return colID
		}
	}
	return ""
}

func dataGridShowHeaderControls(colID, hoveredColID, resizingColID, focusedColID string) bool {
	return colID != "" &&
		(colID == hoveredColID || colID == resizingColID || colID == focusedColID)
}

// dataGridHeaderScope namespaces a header cell's ID under its grid.
// Composition (dataGridHeaderCellID) and the reverse prefix scan
// (dataGridHeaderPrefix) both derive from it, so the two cannot drift.
const dataGridHeaderScope = "header"

// dataGridHeaderCellID is the ID of one column's header cell.
func dataGridHeaderCellID(gridID, colID string) string {
	return gg.ScopeID(gridID, dataGridHeaderScope, colID)
}

// dataGridHeaderPrefix is what a header cell's ID starts with. The
// remainder is the column ID, recovered verbatim: header cell IDs are
// composed, never escaped, so the suffix needs no decoding. The
// trailing separator completes the ScopeID above for prefix
// matching; both derive from dataGridHeaderScope (the #519
// absolute-ID exception), so forward build and reverse parse stay
// spelled the same.
func dataGridHeaderPrefix(gridID string) string {
	return gg.ScopeID(gridID, dataGridHeaderScope) + gg.IDSep
}

// dataGridHoveredColID returns the column whose header the pointer is
// over, or "". It reads the hover target the last arrange recorded
// (gg.Window.IsHovered) instead of hit-testing the pointer in an
// OnMouseMove: a position handler on the grid made every pointer move
// over it rebuild the layout (#977). A change of hover target asks
// for one more layout pass in the same frame, so the answer is never
// a frame behind.
//
// The header controls (pin, reorder) have absolute IDs, so a
// pointer over one does not make the cell hovered. Their column is
// found from the control IDs instead; otherwise the controls would
// hide under the pointer and show again on the next frame. Only the
// columns that can show controls are checked: the one hovered last
// frame, the focused one and the one being resized.
//
// Each check composes an ID, so the walk is gated on the grid being
// hovered and the cells on the header scope being hovered: a frame
// with the pointer elsewhere composes nothing.
//
// handleColID is the column whose resize handle is under the pointer. A
// zone of the handle counts as hovering the cell that holds it, so the
// zone in the next cell keeps that cell's controls shown (#1474). With
// no cell hovered, dataGridHoveredZone composes its two scope IDs, and
// a column's ID only with the pointer on a zone.
func dataGridHoveredColID(w *gg.Window, gridID string, columns []GridColumnCfg,
	focusedColID, resizingColID string) (colID, handleColID string) {
	dgHH := gg.StateMap[string, string](w, nsDgHeaderHover, capModerate)
	if !w.IsHovered(gridID) {
		dgHH.Delete(gridID)
		return "", ""
	}
	// Default "": absent entry means no column was hovered.
	prev := dgHH.GetOr(gridID, "")
	if w.IsHovered(gg.ScopeID(gridID, dataGridHeaderScope)) {
		for i := range columns {
			if w.IsHovered(dataGridHeaderCellID(gridID, columns[i].ID)) {
				colID = columns[i].ID
				break
			}
		}
	}
	if colID == "" {
		colID, handleColID = dataGridHoveredZone(w, gridID, columns)
	}
	if colID == "" {
		for _, c := range [...]string{prev, focusedColID, resizingColID} {
			if c != "" && dataGridHeaderControlHovered(w, gridID, c) {
				colID = c
				break
			}
		}
	}
	if colID == "" {
		dgHH.Delete(gridID)
	} else {
		dgHH.Set(gridID, colID)
	}
	return colID, handleColID
}

// Scopes of the header controls, whose IDs are gridID:<scope>:<colID>.
// dataGridResizeHandle, dataGridPinControl and dataGridReorderControls
// compose with them, and dataGridHeaderControlHovered matches with
// them, so the two cannot drift.
const (
	dataGridResizeScope       = "resize"
	dataGridResizeLeadScope   = "resize_lead"
	dataGridPinScope          = "pin"
	dataGridReorderLeftScope  = "reorder_left"
	dataGridReorderRightScope = "reorder_right"
)

// The resize zones are found by dataGridHoveredZone instead: the zone
// of column X's handle in the next cell counts as that cell's.
var dataGridHeaderControlScopes = [...]string{
	dataGridPinScope,
	dataGridReorderLeftScope, dataGridReorderRightScope,
}

// dataGridHeaderControlHovered reports whether the pointer is over one
// of column colID's header controls.
func dataGridHeaderControlHovered(w *gg.Window, gridID, colID string) bool {
	for _, scope := range dataGridHeaderControlScopes {
		if w.IsHovered(gg.ScopeID(gridID, scope, colID)) {
			return true
		}
	}
	return false
}

func dataGridHeaderColIDFromLayoutID(gridID, layoutID string) string {
	prefix := dataGridHeaderPrefix(gridID)
	if len(layoutID) <= len(prefix) || layoutID[:len(prefix)] != prefix {
		return ""
	}
	return layoutID[len(prefix):]
}

type dataGridHeaderControlResult struct {
	showLabel   bool
	showReorder bool
	showPin     bool
}

// dataGridHeaderControlState progressive disclosure:
// controls shown only if they fit. Dropped in priority
// order (pin, reorder). Label hidden if controls
// alone exceed width. The resize handle is not a control: it sits in
// the cell's padding, which padding counts.
func dataGridHeaderControlState(width float32, padding gg.Padding, hasReorder, hasPin bool) dataGridHeaderControlResult {
	available := f32Max(0, width-padding.Width())
	var reorderW, pinW float32
	if hasReorder {
		reorderW = dataGridHeaderControlWidth*2 + dataGridHeaderReorderSpacing
	}
	if hasPin {
		pinW = dataGridHeaderControlWidth
	}
	state := dataGridHeaderControlResult{
		showLabel:   true,
		showReorder: hasReorder,
		showPin:     hasPin,
	}
	controlsWidth := reorderW + pinW
	if available < controlsWidth+dataGridHeaderLabelMinWidth {
		state.showLabel = false
	}
	if state.showPin && available < controlsWidth {
		state.showPin = false
		controlsWidth -= pinW
	}
	if state.showReorder && available < controlsWidth {
		state.showReorder = false
		controlsWidth -= reorderW
	}
	if available >= controlsWidth+dataGridHeaderLabelMinWidth {
		state.showLabel = true
	}
	return state
}

func dataGridHeaderControlsWidth(showReorder, showPin bool) float32 {
	width := float32(0)
	if showReorder {
		width += dataGridHeaderControlWidth*2 + dataGridHeaderReorderSpacing
	}
	if showPin {
		width += dataGridHeaderControlWidth
	}
	return width
}
