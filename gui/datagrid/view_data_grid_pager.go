package datagrid

import (
	gg "github.com/go-gui-org/go-gui/gui"
)

// --- Pager ---

type dataGridPagerContext struct {
	cfg           *DataGridCfg
	dataToDisplay map[int]int
	jumpText      string
	pageIndex     int
	pageCount     int
	pageStart     int
	pageEnd       int
	totalRows     int
	focusID       string
	viewportH     float32
	geom          dataGridRowGeom
	staticTop     float32
	scrollID      string
}

func dataGridPagerRow(cfg *DataGridCfg, focusID string, pageIndex, pageCount, pageStart, pageEnd, totalRows int, viewportH float32, geom dataGridRowGeom, staticTop float32, scrollID string, dataToDisplay map[int]int, jumpText string) gg.View {
	return dataGridBuildPagerRow(dataGridPagerContext{
		cfg: cfg, focusID: focusID, pageIndex: pageIndex, pageCount: pageCount,
		pageStart: pageStart, pageEnd: pageEnd, totalRows: totalRows,
		viewportH: viewportH, geom: geom, staticTop: staticTop,
		scrollID: scrollID, dataToDisplay: dataToDisplay, jumpText: jumpText,
	})
}

func dataGridBuildPagerRow(pctx dataGridPagerContext) gg.View {
	return dataGridPagerShell(pctx.cfg, gg.ScopeID(pctx.cfg.ID, "pager"),
		dataGridPagerContent(pctx))
}

// dataGridBarScrollbarX and dataGridBarScrollbarY style the scrollbars
// of a bar row (pager, CRUD toolbar). The row scrolls only sideways, and
// its bar shows only under the pointer, so it does not cover the
// buttons. appendScrollbar copies them, so sharing them is safe and
// costs no allocation per frame.
var (
	dataGridBarScrollbarX = gg.ScrollbarCfg{Overflow: gg.ScrollbarOnHover}
	dataGridBarScrollbarY = gg.ScrollbarCfg{Overflow: gg.ScrollbarHidden}
)

// dataGridBarRow is the container of a bar row above or below the grid
// body: the CRUD toolbar and both pagers. Its texts are single-line
// and its buttons have a fixed width, so as a plain row its width was
// the grid's smallest width: the grid stuck out of a narrow parent, and
// the end of the bar and the vertical scrollbar could not be reached
// (#1368). The row scrolls sideways instead. A Scrollable Fill row
// drops its content's minimum (scrollFillResetMin in gui), so the grid
// takes its parent's width and the hidden part of the bar scrolls into
// view. The height stays fixed, because dataGridScrollViewportHeight
// subtracts it.
func dataGridBarRow(cfg *DataGridCfg, id string, height float32, content []gg.View) gg.View {
	return gg.Row(gg.ContainerCfg{
		ID:            id,
		Scrollable:    true,
		ScrollMode:    gg.ScrollHorizontalOnly,
		ScrollbarCfgX: &dataGridBarScrollbarX,
		ScrollbarCfgY: &dataGridBarScrollbarY,
		Height:        height,
		Sizing:        gg.FillFixed,
		Color:         cfg.ColorFilter,
		ColorBorder:   cfg.ColorsRow.Border,
		SizeBorder:    gg.NoBorder,
		Padding:       dataGridPagerPadding(cfg),
		Spacing:       gg.SpacingPx(6),
		VAlign:        gg.VAlignMiddle,
		Content:       content,
	})
}

// dataGridPagerShell is the shared pager container both the local
// and the source pager rows render inside, so the two shells
// cannot drift apart. id differs per pager: a source grid with a
// PageSize can show both.
func dataGridPagerShell(cfg *DataGridCfg, id string, content []gg.View) gg.View {
	return dataGridBarRow(cfg, id, dataGridPagerHeight(cfg), content)
}

func dataGridPagerContent(pctx dataGridPagerContext) []gg.View {
	cfg := pctx.cfg
	onPageChange := cfg.OnPageChange
	isFirst := pctx.pageIndex <= 0
	isLast := pctx.pageIndex >= pctx.pageCount-1
	loc := gg.CurrentLocale()
	pageText := dataGridPageText(loc, pctx.pageIndex+1, pctx.pageCount)
	rowsText := dataGridPagerRowsText(pctx.pageStart, pctx.pageEnd, pctx.totalRows)
	jumpCtx := dataGridJumpContextFromPager(pctx)
	jumpEnabled := dataGridJumpEnabledLocal(len(cfg.Rows), cfg.OnSelectionChange, cfg.OnPageChange, cfg.PageSize, pctx.totalRows)
	jumpInputID := gg.ScopeID(cfg.ID, "jump")
	jumpFocusID := jumpInputID
	prevArrow, nextArrow := dataGridPagerArrows(cfg)

	content := make([]gg.View, 0, 9)
	content = append(content, dataGridPagerPrevButton(cfg, onPageChange, pctx.pageIndex, pctx.focusID, isFirst, prevArrow))
	content = append(content, gg.Text(gg.TextCfg{
		Text:      pageText,
		Mode:      gg.TextModeSingleLine,
		TextStyle: cfg.TextStyleFilter,
	}))
	content = append(content, dataGridPagerNextButton(cfg, onPageChange, pctx.pageIndex, pctx.pageCount, pctx.focusID, isLast, nextArrow))
	content = append(content, dataGridPagerSpacer())
	content = append(content, dataGridPagerRowsStatus(cfg, rowsText))
	content = append(content, dataGridPagerJumpLabel(cfg))
	content = append(content, dataGridPagerJumpInput(cfg, jumpInputID, jumpFocusID, pctx.jumpText, jumpEnabled, jumpCtx, pctx.focusID))
	return content
}

func dataGridPagerRowsText(pageStart, pageEnd, totalRows int) string {
	loc := gg.CurrentLocale()
	if totalRows == 0 || pageEnd <= pageStart {
		return loc.StrRows + " 0/0"
	}
	return dataGridRowRangeText(loc, pageStart+1, pageEnd, &totalRows)
}

func dataGridPagerArrows(cfg *DataGridCfg) (string, string) {
	prev := "◀" // ◀
	next := "▶" // ▶
	if cfg.rtl() {
		prev, next = next, prev
	}
	return prev, next
}

func dataGridPagerPrevButton(cfg *DataGridCfg, onPageChange func(int, gg.EventCtx), pageIndex int, focusID string, isFirst bool, prevArrow string) gg.View {
	return dataGridIndicatorButton(gg.ScopeID(cfg.ID, "pager_prev"), prevArrow, gg.CurrentLocale().StrPrevPage, cfg.TextStyleHeader, cfg.ColorsHeader.Hover,
		onPageChange == nil || isFirst, dataGridHeaderControlWidth+10, cfg.sounds.click,
		func(ctx gg.EventCtx) {
			if onPageChange == nil {
				return
			}
			next := max(0, pageIndex-1)
			onPageChange(next, gg.EventCtx{Layout: nil, Event: ctx.Event, Window: ctx.Window})
			if focusID != "" {
				ctx.Window.SetFocus(focusID)
			}
			ctx.Consume()
		})
}

func dataGridPagerNextButton(cfg *DataGridCfg, onPageChange func(int, gg.EventCtx), pageIndex, pageCount int, focusID string, isLast bool, nextArrow string) gg.View {
	return dataGridIndicatorButton(gg.ScopeID(cfg.ID, "pager_next"), nextArrow, gg.CurrentLocale().StrNextPage, cfg.TextStyleHeader, cfg.ColorsHeader.Hover,
		onPageChange == nil || isLast, dataGridHeaderControlWidth+10, cfg.sounds.click,
		func(ctx gg.EventCtx) {
			if onPageChange == nil {
				return
			}
			next := min(pageCount-1, pageIndex+1)
			onPageChange(next, gg.EventCtx{Layout: nil, Event: ctx.Event, Window: ctx.Window})
			if focusID != "" {
				ctx.Window.SetFocus(focusID)
			}
			ctx.Consume()
		})
}

func dataGridPagerSpacer() gg.View {
	return gg.Row(gg.ContainerCfg{Sizing: gg.FillFill, Padding: gg.NoPadding, SizeBorder: gg.NoBorder})
}

// dataGridPageText is a pager's page number: "Page 2/5", or "Page 2"
// when the number of pages is not known (0).
func dataGridPageText(loc gg.Locale, page, pageCount int) string {
	text := loc.StrPage + " " + loc.FormatInt(page)
	if pageCount > 0 {
		text += "/" + loc.FormatInt(pageCount)
	}
	return text
}

func dataGridPagerRowsStatus(cfg *DataGridCfg, rowsText string) gg.View {
	return gg.Row(gg.ContainerCfg{
		Sizing: gg.FitFill,
		// Role, not a Theme copy: SpacingSmall.Or resolves against
		// the frame theme with no copy (see Spacing.Or).
		Padding:    gg.NewPadding(0, gg.SpacingSmall.Or(6), 0, 0),
		SizeBorder: gg.NoBorder, // a wrapper: a border would add to the pager's height
		VAlign:     gg.VAlignMiddle,
		Content: []gg.View{
			gg.Text(gg.TextCfg{
				Text:      rowsText,
				Mode:      gg.TextModeSingleLine,
				TextStyle: dataGridIndicatorTextStyle(cfg.TextStyleFilter),
			}),
		},
	})
}

func dataGridPagerJumpLabel(cfg *DataGridCfg) gg.View {
	return gg.Text(gg.TextCfg{
		Text:      gg.CurrentLocale().StrJump,
		Mode:      gg.TextModeSingleLine,
		TextStyle: dataGridIndicatorTextStyle(cfg.TextStyleFilter),
	})
}

func dataGridJumpContextFromPager(pctx dataGridPagerContext) dataGridJumpContext {
	cfg := pctx.cfg
	return dataGridJumpContext{
		rows:              cfg.Rows,
		onSelectionChange: cfg.OnSelectionChange,
		onPageChange:      cfg.OnPageChange,
		pageSize:          cfg.PageSize,
		totalRows:         pctx.totalRows,
		pageIndex:         pctx.pageIndex,
		viewportH:         pctx.viewportH,
		geom:              pctx.geom,
		staticTop:         pctx.staticTop,
		scrollID:          pctx.scrollID,
		dataToDisplay:     pctx.dataToDisplay,
		gridID:            cfg.ID,
	}
}

func dataGridPagerJumpInput(cfg *DataGridCfg, inputID string, focusID string, jumpText string, jumpEnabled bool, jumpCtx dataGridJumpContext, gridFocusID string) gg.View {
	return gg.Input(gg.InputCfg{
		ID:               inputID,
		Text:             jumpText,
		Placeholder:      "#",
		PlaceholderStyle: dataGridPlaceholderStyle(cfg),
		Disabled:         !jumpEnabled,
		Width:            dataGridJumpInputWidth,
		Sizing:           gg.FixedFill,
		Padding:          gg.NoPadding,
		SizeBorder:       gg.NoBorder,
		Radius:           gg.NoRadius,
		Color:            cfg.ColorFilter,
		Colors:           gg.ColorSet{Hover: cfg.ColorFilter, Border: cfg.ColorsRow.Border},
		TextStyle:        cfg.TextStyleFilter,
		// Typing only keeps the digits; Enter jumps. A jump per
		// keystroke selected rows on the way: "120" selected row 1,
		// then row 12 (#1608).
		OnTextChanged: func(inputText string, ctx gg.EventCtx) {
			digits := dataGridJumpDigits(inputText)
			dgJI := gg.StateMap[string, string](ctx.Window, nsDgJump, capModerate)
			dgJI.Set(jumpCtx.gridID, digits)
		},
		OnEnter: func(ectx gg.EventCtx) {
			ctx := jumpCtx
			ctx.focusID = gridFocusID
			dataGridSubmitLocalJump(ctx, ectx.Event, ectx.Window)
			// Enter belongs to the jump box even when the row is not
			// valid: it must not also submit a Form around the grid.
			ectx.Consume()
		},
	})
}

// dataGridBarInset is the gap between a band's edge and the controls in
// it.
const dataGridBarInset = float32(3)

// dataGridBarPadding pads a band of controls above the rows (the quick
// filter, the column chooser): the cells' side padding, and a small gap
// above and below so the controls' borders clear the band's edges.
func dataGridBarPadding(cfg *DataGridCfg) gg.Padding {
	pc := cfg.PaddingCell.Or(gg.PaddingNone)
	return gg.NewPadding(dataGridBarInset, pc.Right, dataGridBarInset, pc.Left)
}

// dataGridBarControlPadding keeps the sides of a control's theme inset
// and drops its top and bottom: the band, one header high, sets the
// control's height.
func dataGridBarControlPadding(p gg.Padding) gg.Padding {
	return gg.NewPadding(0, p.Right, 0, p.Left)
}

// dataGridBarButton is a button in a band of controls: the theme's
// button, as high as the band allows.
func dataGridBarButton(id, label string, style gg.TextStyle, disabled bool, cue gg.SoundCue, onClick func(gg.EventCtx)) gg.View {
	return gg.Button(gg.ButtonCfg{
		ID:            id,
		Sizing:        gg.FitFill,
		Padding:       dataGridBarControlPadding(gg.CurrentTheme().PaddingButton),
		Disabled:      disabled,
		Sound:         cue,
		SoundDisabled: cue == gg.SoundNone,
		OnClick: func(ctx gg.EventCtx) {
			onClick(ctx)
			ctx.Consume()
		},
		Content: []gg.View{
			gg.Text(gg.TextCfg{
				Text:      label,
				Mode:      gg.TextModeSingleLine,
				TextStyle: style,
			}),
		},
	})
}
