package datagrid

import (
	"strconv"

	gg "github.com/go-gui-org/go-gui/gui"
)

func dataGridSourceRowsText(kind GridPaginationKind, state dataGridSourceState) string {
	if kind == GridPaginationOffset {
		return dataGridSourceFormatRows(state.shownStart, state.ReceivedCount, state.RowCount)
	}
	loc := gg.CurrentLocale()
	switch {
	case state.shownPage > 0:
		return dataGridPageText(loc, state.shownPage, state.pageCount)
	case state.RowCount != nil:
		return loc.StrRows + ": " + loc.FormatInt(*state.RowCount)
	default:
		return ""
	}
}

// dataGridSourceFirstPage is the page number of the cursor a grid starts
// with. Without one that is page 1. With one from the app it is not
// known.
func dataGridSourceFirstPage(cursor string) int {
	if cursor == "" {
		return 1
	}
	return 0
}

// dataGridSourceCountPage sets the page number of the page that just
// arrived. When the count does not fit what the source says, for example
// because rows were deleted meanwhile, the number is not known until the
// user is back on the first page (#1578).
func dataGridSourceCountPage(state *dataGridSourceState) {
	hasNext := state.nextCursor != ""
	page := state.requestPage
	if state.prevCursor != "" {
		state.givesPrev = true
		if page == 1 && state.CurrentCursor != "" {
			page = 0 // not the first page: there is one before it
		}
	} else if state.CurrentCursor == "" || state.givesPrev {
		// No page before this one. A source that never returns a
		// PrevCursor says nothing with an empty one.
		page = 1
	}
	state.pageCount = 0
	if state.RowCount != nil {
		limit := max(1, state.requestLimit)
		state.pageCount = max(0, *state.RowCount-1)/limit + 1
		short := state.ReceivedCount < limit
		if page > state.pageCount || hasNext != (page < state.pageCount) || hasNext && short {
			page = 0
		}
	}
	state.requestPage = page
	state.shownPage = page
	state.shownLimit = state.requestLimit
}

func dataGridSourceFormatRows(start, count int, total *int) string {
	loc := gg.CurrentLocale()
	first, last := dataGridSourceRowRange(start, count, total)
	if first == 0 {
		return loc.StrRows + " 0/" + dataGridTotalText(loc, total)
	}
	return dataGridRowRangeText(loc, first, last, total)
}

// dataGridSourceRowRange is the first and last row shown, from 1, as
// the bar and SourceStats give them; the last stops at a total inside
// the page. A total below the first row, from a source that counted
// while rows were deleted, does not turn the range around: the rows
// shown stay as they are. Both are 0 with no rows (#1623).
func dataGridSourceRowRange(start, count int, total *int) (first, last int) {
	if count <= 0 {
		return 0, 0
	}
	last = start + count
	if total != nil && last > *total && *total > start {
		last = *total
	}
	return start + 1, last
}

// dataGridRowRangeText is a pager's row range: "Rows 1-50/12,345".
func dataGridRowRangeText(loc gg.Locale, first, last int, total *int) string {
	return loc.StrRows + " " + loc.FormatInt(first) + "-" + loc.FormatInt(last) + "/" + dataGridTotalText(loc, total)
}

// dataGridTotalText is a row total, or "?" when it is not known.
func dataGridTotalText(loc gg.Locale, total *int) string {
	if total == nil {
		return "?"
	}
	return loc.FormatInt(*total)
}

func dataGridSourceCanPrev(kind GridPaginationKind, state dataGridSourceState, pageLimit int) bool {
	if kind == GridPaginationCursor {
		return state.prevCursor != ""
	}
	return state.shownStart > 0 && pageLimit > 0
}

func dataGridSourceCanNext(kind GridPaginationKind, state dataGridSourceState, pageLimit int) bool {
	if kind == GridPaginationCursor {
		return state.nextCursor != ""
	}
	if state.RowCount != nil {
		return state.shownStart+state.ReceivedCount < *state.RowCount
	}
	// Without a total only the source knows whether rows follow; the
	// grid does not guess from a full page (#1617).
	return state.hasMore
}

func dataGridSourcePrevPage(gridID string, kind GridPaginationKind, pageLimit int, w *gg.Window) {
	dgSrc := gg.StateMap[string, dataGridSourceState](w, nsDgSource, capModerate)
	state, ok := dgSrc.Get(gridID)
	if !ok {
		return
	}
	if state.Loading {
		return
	}
	if kind == GridPaginationCursor {
		if state.prevCursor == "" {
			return
		}
		// The cursors are those of the page shown, so count from it:
		// after a page that failed, CurrentCursor is one further.
		state.CurrentCursor = state.prevCursor
		state.requestPage = max(0, state.shownPage-1)
		if pageLimit != state.shownLimit {
			state.requestPage = 0 // see dataGridSourceNextPage
		}
	} else {
		if pageLimit <= 0 {
			return
		}
		// From the rows shown, as by cursor: after a page that
		// failed, OffsetStart is that of the failed page (#1604).
		state.OffsetStart = max(0, state.shownStart-pageLimit)
	}
	state.RequestKey = ""
	state.LoadError = ""
	dgSrc.Set(gridID, state)
	w.InvalidateLayout()
}

func dataGridSourceNextPage(gridID string, kind GridPaginationKind, pageLimit int, w *gg.Window) {
	dgSrc := gg.StateMap[string, dataGridSourceState](w, nsDgSource, capModerate)
	state, ok := dgSrc.Get(gridID)
	if !ok {
		return
	}
	if state.Loading {
		return
	}
	if kind == GridPaginationCursor {
		if state.nextCursor == "" {
			return
		}
		state.CurrentCursor = state.nextCursor
		state.requestPage = 0
		// The cursors belong to the page shown. With another page size,
		// which can be left from a request that failed, the page they
		// lead to need not start where a page of that size starts.
		if state.shownPage > 0 && pageLimit == state.shownLimit {
			state.requestPage = state.shownPage + 1
		}
	} else {
		// Right after the rows shown, as by cursor. After a page size
		// that failed they are of the old size: rows 1-10, then 50 a
		// page, gives rows 11-60, and rows 81-90 of 100 gives 91-100.
		state.OffsetStart = state.shownStart + state.ReceivedCount
		if state.ReceivedCount == 0 {
			state.OffsetStart = state.shownStart + max(1, pageLimit)
			if state.RowCount != nil && pageLimit > 0 {
				state.OffsetStart = min(state.OffsetStart, dataGridSourceLastStart(*state.RowCount, pageLimit))
			}
		}
	}
	state.RequestKey = ""
	state.LoadError = ""
	dgSrc.Set(gridID, state)
	w.InvalidateLayout()
}

// dataGridSourceLastStart is the first row of the last page. Not the
// last row: total-1 lands mid-page (99 with limit 10).
func dataGridSourceLastStart(total, pageLimit int) int {
	if total <= 0 || pageLimit <= 0 {
		return 0
	}
	return ((total - 1) / pageLimit) * pageLimit
}

// dataGridSourcePageKey pages a source grid by the page keys, as ◀ and
// ▶ do (#1603). Alt+Home goes to the first page, and Alt+End to the
// last by position when the total is known. By cursor the grid has no
// cursor of the last page, so Alt+End does nothing there. A key with
// nothing to do lets the event go on, as on a grid of one page.
func dataGridSourcePageKey(gridID string, pageLimit int, e *gg.Event, w *gg.Window) bool {
	key := dataGridPageKeyOf(e)
	if key == dataGridPageKeyNone {
		return false
	}
	dgSrc := gg.StateMap[string, dataGridSourceState](w, nsDgSource, capModerate)
	state, ok := dgSrc.Get(gridID)
	if !ok {
		return false
	}
	kind := state.PaginationKind
	canPrev := dataGridSourceCanPrev(kind, state, pageLimit)
	canNext := dataGridSourceCanNext(kind, state, pageLimit)
	switch key {
	case dataGridPageKeyPrev:
		if !canPrev && !canNext {
			return false
		}
		if canPrev {
			dataGridSourcePrevPage(gridID, kind, pageLimit, w)
		}
	case dataGridPageKeyNext:
		if !canPrev && !canNext {
			return false
		}
		if canNext {
			dataGridSourceNextPage(gridID, kind, pageLimit, w)
		}
	case dataGridPageKeyFirst:
		// The page asked for, not the one shown: after a page that
		// failed, the first page is shown and the failed one asked for.
		first := state.OffsetStart == 0
		if kind == GridPaginationCursor {
			first = state.CurrentCursor == ""
		}
		if first && !canNext {
			return false
		}
		if !first && !state.Loading {
			state.CurrentCursor = ""
			state.requestPage = 1
			state.OffsetStart = 0
			dataGridSourceGo(gridID, state, w)
		}
	case dataGridPageKeyLast:
		if kind != GridPaginationOffset || state.RowCount == nil || pageLimit <= 0 {
			return false
		}
		if !canPrev && !canNext {
			return false
		}
		// The page asked for, as with First.
		last := dataGridSourceLastStart(*state.RowCount, pageLimit)
		if state.OffsetStart != last && !state.Loading {
			state.OffsetStart = last
			dataGridSourceGo(gridID, state, w)
		}
	default:
		return false
	}
	e.IsHandled = true
	return true
}

// dataGridSourceGo asks for the page state now names.
func dataGridSourceGo(gridID string, state dataGridSourceState, w *gg.Window) {
	state.RequestKey = ""
	state.LoadError = ""
	gg.StateMap[string, dataGridSourceState](w, nsDgSource, capModerate).Set(gridID, state)
	w.InvalidateLayout()
}

func dataGridSourceJumpToRow(gridID string, targetIdx, pageLimit int, w *gg.Window) {
	if pageLimit <= 0 || targetIdx < 0 {
		return
	}
	dgSrc := gg.StateMap[string, dataGridSourceState](w, nsDgSource, capModerate)
	state, ok := dgSrc.Get(gridID)
	if !ok {
		return
	}
	state.PendingJumpRow = targetIdx
	pageStart := (targetIdx / pageLimit) * pageLimit
	// A row on the screen needs no page: it is selected from the rows
	// shown, which can be all rows of a source that does not page
	// (#1607).
	onScreen := !state.Loading && state.LoadError == "" &&
		targetIdx >= state.shownStart && targetIdx < state.shownStart+state.ReceivedCount
	if !onScreen && pageStart != state.OffsetStart {
		// A newer jump replaces a fetch still in flight: an Enter
		// while a page loads, after ▶ or an earlier jump, must not
		// be ignored. Bumping RequestID makes the aborted
		// fetch's result stale, even one already queued: applied, it
		// would show the old page and the jump would select from it.
		dataGridSourceCancelActive(&state)
		state.RequestID++
		state.Loading = false
		state.ActiveAbort = nil
		state.OffsetStart = pageStart
		state.RequestKey = ""
		state.LoadError = ""
	}
	dgSrc.Set(gridID, state)
	w.InvalidateLayout()
}

func dataGridSourceJumpEnabled(onSelectionChange func(GridSelection, gg.EventCtx), rowCount *int, loadError string, kind GridPaginationKind, pageLimit int) bool {
	if onSelectionChange == nil || pageLimit <= 0 {
		return false
	}
	// Loading does not disable the jump: dataGridSourceJumpToRow
	// replaces an in-flight fetch. Disabling the input mid-fetch
	// dropped keystrokes typed while a page loaded.
	if kind != GridPaginationOffset || loadError != "" {
		return false
	}
	if rowCount != nil {
		return *rowCount > 0
	}
	return false
}

func dataGridSourceSubmitJump(onSelectionChange func(GridSelection, gg.EventCtx), rowCount *int, loadError string, kind GridPaginationKind, pageLimit int, gridID string, focusID string, e *gg.Event, w *gg.Window) {
	if !dataGridSourceJumpEnabled(onSelectionChange, rowCount, loadError, kind, pageLimit) {
		return
	}
	if rowCount == nil {
		return
	}
	total := *rowCount
	dgJI := gg.StateMap[string, string](w, nsDgJump, capModerate)
	// Default "": absent entry means no jump text typed yet.
	jumpText := dgJI.GetOr(gridID, "")
	targetIdx, ok := dataGridParseJumpTarget(jumpText, total)
	if !ok {
		return
	}
	dgJI.Set(gridID, strconv.Itoa(targetIdx+1))
	dataGridSourceJumpToRow(gridID, targetIdx, pageLimit, w)
	if focusID != "" {
		w.SetFocus(focusID)
	}
	e.IsHandled = true
}

func dataGridSourceRetry(gridID string, w *gg.Window) {
	dgSrc := gg.StateMap[string, dataGridSourceState](w, nsDgSource, capModerate)
	state, ok := dgSrc.Get(gridID)
	if !ok {
		return
	}
	state.RequestKey = ""
	state.LoadError = ""
	dgSrc.Set(gridID, state)
	w.InvalidateLayout()
}

func dataGridSourcePagerRow(cfg *DataGridCfg, focusID string, state dataGridSourceState, caps GridDataCapabilities, jumpText string) gg.View {
	kind := dataGridSourceEffectivePaginationKind(cfg.PaginationKind, caps)
	pageLimit := dataGridPageLimit(cfg)
	content := make([]gg.View, 0, 10)
	content = append(content, dataGridSourcePagerNav(cfg, focusID, kind, pageLimit, state)...)
	if retry := dataGridSourcePagerRetry(cfg, focusID, state); retry != nil {
		content = append(content, retry)
	}
	if text := dataGridSourceRowsText(kind, state); text != "" {
		content = append(content, dataGridPagerRowsStatus(cfg, text))
	}
	if jump := dataGridSourcePagerJump(cfg, focusID, state, caps, kind, pageLimit, jumpText); jump != nil {
		content = append(content, jump...)
	}
	return dataGridPagerShell(cfg, gg.ScopeID(cfg.ID, "src_pager"), content)
}

// dataGridSourcePagerNav builds the prev and next buttons, the load state
// while there is one, and the spacer that pushes the row counts right. The
// load state comes after both buttons: between them it would push the next
// button away under the pointer each time a page loads.
func dataGridSourcePagerNav(cfg *DataGridCfg, focusID string, kind GridPaginationKind, pageLimit int, state dataGridSourceState) []gg.View {
	gridID := cfg.ID
	hasPrev := dataGridSourceCanPrev(kind, state, pageLimit)
	hasNext := dataGridSourceCanNext(kind, state, pageLimit)
	var status string
	if state.Loading {
		status = gg.CurrentLocale().StrLoading
	} else if state.LoadError != "" {
		status = gg.CurrentLocale().StrError
	}
	// Shared arrows: the local pager swaps them for RTL direction
	// (a container TextDir, else the locale).
	prevArrow, nextArrow := dataGridPagerArrows(cfg)
	views := make([]gg.View, 0, 4)
	views = append(views,
		dataGridIndicatorButton(gg.ScopeID(gridID, "src_prev"), prevArrow, gg.CurrentLocale().StrPrevPage, cfg.TextStyleHeader, cfg.ColorsHeader.Hover,
			state.Loading || !hasPrev, dataGridHeaderControlWidth+10, cfg.sounds.click, func(ctx gg.EventCtx) {
				dataGridSourcePrevPage(gridID, kind, pageLimit, ctx.Window)
				if focusID != "" {
					ctx.Window.SetFocus(focusID)
				}
				ctx.Consume()
			}),
		dataGridIndicatorButton(gg.ScopeID(gridID, "src_next"), nextArrow, gg.CurrentLocale().StrNextPage, cfg.TextStyleHeader, cfg.ColorsHeader.Hover,
			state.Loading || !hasNext, dataGridHeaderControlWidth+10, cfg.sounds.click, func(ctx gg.EventCtx) {
				dataGridSourceNextPage(gridID, kind, pageLimit, ctx.Window)
				if focusID != "" {
					ctx.Window.SetFocus(focusID)
				}
				ctx.Consume()
			}))
	if status != "" {
		views = append(views, gg.Text(gg.TextCfg{
			Text:      status,
			Mode:      gg.TextModeSingleLine,
			TextStyle: cfg.TextStyleFilter,
		}))
	}
	return append(views, dataGridPagerSpacer())
}

// dataGridSourcePagerRetry builds the error retry button, or nil
// when there is no load error.
func dataGridSourcePagerRetry(cfg *DataGridCfg, focusID string, state dataGridSourceState) gg.View {
	if state.LoadError == "" {
		return nil
	}
	gridID := cfg.ID
	return gg.Button(gg.ButtonCfg{
		ID:         gg.ScopeID(gridID, "src_retry"),
		Sizing:     gg.FitFill,
		Padding:    gg.NoPadding,
		SizeBorder: gg.NoBorder,
		Radius:     gg.NoRadius,
		Color:      gg.ColorTransparent,
		Colors:     gg.ColorSet{Base: gg.ColorTransparent, Hover: cfg.ColorsHeader.Hover, Click: cfg.ColorsHeader.Hover, Focus: gg.ColorTransparent, Border: gg.ColorTransparent, BorderFocus: gg.ColorTransparent},
		OnClick: func(ctx gg.EventCtx) {
			dataGridSourceRetry(gridID, ctx.Window)
			if focusID != "" {
				ctx.Window.SetFocus(focusID)
			}
			ctx.Consume()
		},
		Content: []gg.View{
			gg.Text(gg.TextCfg{
				Text:      gg.CurrentLocale().StrRetry,
				Mode:      gg.TextModeSingleLine,
				TextStyle: dataGridIndicatorTextStyle(cfg.TextStyleFilter),
			}),
		},
	})
}

// dataGridSourcePagerJump builds the jump label and input for offset
// mode, or nil otherwise.
func dataGridSourcePagerJump(cfg *DataGridCfg, focusID string, state dataGridSourceState, caps GridDataCapabilities, kind GridPaginationKind, pageLimit int, jumpText string) []gg.View {
	if kind != GridPaginationOffset {
		return nil
	}
	gridID := cfg.ID
	onSelectionChange := cfg.OnSelectionChange
	rowCount := state.RowCount
	loadError := state.LoadError
	jumpEnabled := dataGridSourceJumpEnabled(onSelectionChange, rowCount, loadError, kind, pageLimit)
	jumpInputID := gg.ScopeID(gridID, "jump")
	return []gg.View{
		dataGridPagerJumpLabel(cfg),
		gg.Input(gg.InputCfg{
			ID:               jumpInputID,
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
			// keystroke selected rows on the way and asked the source
			// for their pages (#1608).
			OnTextChanged: func(text string, ctx gg.EventCtx) {
				digits := dataGridJumpDigits(text)
				dgJI := gg.StateMap[string, string](ctx.Window, nsDgJump, capModerate)
				dgJI.Set(gridID, digits)
			},
			OnEnter: func(ctx gg.EventCtx) {
				dataGridSourceSubmitJump(onSelectionChange, rowCount,
					loadError, kind, pageLimit, gridID, focusID, ctx.Event, ctx.Window)
				// Enter belongs to the jump box even when the row is not
				// valid: it must not also submit a Form around the grid.
				ctx.Consume()
			},
		}),
	}
}

// dataGridSourceStatusRow is the band that says a source grid with no
// rows is loading or failed. It is one row high, and at least what its
// text needs. After another row it overlaps that row's bottom line and
// starts its fill below it, so it needs that line's width more (issue
// #1456).
func dataGridSourceStatusRow(cfg *DataGridCfg, message string, afterRow bool) gg.View {
	need := cfg.statusMin
	if afterRow {
		need += dataGridRowOverlap(cfg, need)
	}
	return dataGridBandRow(cfg, f32Max(dataGridRowHeight(cfg, nil), need), afterRow, gg.ContainerCfg{
		Color:       cfg.ColorFilter,
		ColorBorder: cfg.ColorsRow.Border,
		Padding:     cfg.PaddingFilter,
		VAlign:      gg.VAlignMiddle,
		Content: []gg.View{
			gg.Text(gg.TextCfg{
				Text:      message,
				Mode:      gg.TextModeSingleLine,
				TextStyle: dataGridIndicatorTextStyle(cfg.TextStyleFilter),
			}),
		},
	})
}
