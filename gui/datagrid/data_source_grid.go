package datagrid

import (
	gg "github.com/go-gui-org/go-gui/gui"
)

// SourceStats provides runtime stats for a data-source-backed grid.
type SourceStats struct {
	RowCount       *int
	loadError      string
	RequestCount   int
	CancelledCount int
	StaleDropCount int
	ReceivedCount  int
	Loading        bool
	hasMore        bool
	// CanPrev and CanNext tell whether SourcePrevPage and
	// SourceNextPage would move the grid now, as ◀ and ▶ of its
	// page bar would: false while a page loads and at the ends
	// (#1603).
	CanPrev bool
	CanNext bool
	// FirstRow and LastRow are the rows on the screen by position,
	// counted from 1, as the page bar shows them: Rows 176-225/300.
	// LastRow stops at RowCount. They stay while a page loads and
	// after one that failed. Both are 0 with no rows and by cursor
	// (#1623).
	FirstRow int
	LastRow  int
	// Page and PageCount are what the page bar shows by cursor:
	// Page 2/8. Page is 0 when the grid cannot count the page, for
	// example when it starts at the app's Cursor; PageCount is 0
	// without a total. Both are 0 by position (#1623).
	Page      int
	PageCount int
}

// GetSourceStats returns async stats for the named grid.
//
// gridID is the grid's effective ID, the same form gg.FindByID and
// gg.SetFocus take: a grid with cfg.ID "catalog" inside a panel with ID
// "detail" answers to "detail:catalog". Compose it with gg.ScopeID. An
// unknown ID reads as a grid with no source, so a stale bare leaf
// returns a zero SourceStats rather than an error (issue #519). A grid
// that is gone, or now shows Rows, reads as it last was, until the window
// has shown 50 other grids since; then it reads as unknown.
func GetSourceStats(w *gg.Window, gridID string) SourceStats {
	state, ok := dataGridSourceStateOf(w, gridID)
	if !ok {
		return SourceStats{}
	}
	canPrev, canNext := dataGridSourceSteps(state)
	var first, last, page, pageCount int
	if state.PaginationKind == GridPaginationCursor {
		page, pageCount = state.shownPage, state.pageCount
	} else {
		first, last = dataGridSourceRowRange(state.shownStart, state.ReceivedCount, state.RowCount)
	}
	return SourceStats{
		Loading:        state.Loading,
		loadError:      state.LoadError,
		RequestCount:   state.RequestCount,
		CancelledCount: state.CancelledCount,
		StaleDropCount: state.StaleDropCount,
		hasMore:        state.hasMore,
		ReceivedCount:  state.ReceivedCount,
		RowCount:       state.RowCount,
		CanPrev:        canPrev,
		CanNext:        canNext,
		FirstRow:       first,
		LastRow:        last,
		Page:           page,
		PageCount:      pageCount,
	}
}

// dataGridSourceStateOf reads the source state of a grid, without
// making one for an unknown ID.
func dataGridSourceStateOf(w *gg.Window, gridID string) (dataGridSourceState, bool) {
	dgSrc := gg.StateMapRead[string, dataGridSourceState](w, nsDgSource)
	if dgSrc == nil {
		return dataGridSourceState{}, false
	}
	return dgSrc.Get(gridID)
}

// dataGridSourceSteps is what ◀ and ▶ of the page bar can do now. The
// page size is that of the last request, which ▶ steps by.
func dataGridSourceSteps(state dataGridSourceState) (canPrev, canNext bool) {
	if state.Loading {
		return false, false
	}
	kind, limit := state.PaginationKind, state.requestLimit
	return dataGridSourceCanPrev(kind, state, limit), dataGridSourceCanNext(kind, state, limit)
}

// SourceNextPage goes to the next page, as ▶ of the page bar does:
// from the rows shown, by position or by cursor, and the grid reports
// the move to OnPageChange or OnCursorChange. While a page loads, at
// the end, and for an ID no grid with a data source has had, it does
// nothing (see SourceStats.CanNext). A grid that is gone, or now shows
// Rows, keeps the page state it last had, and this moves it: the grid
// loads that page when the source comes back. After the window has
// shown 50 other grids, that state is gone and this does nothing.
// gridID is the effective ID, as for GetSourceStats. Call it when the
// user asks (#1603).
func SourceNextPage(w *gg.Window, gridID string) {
	state, ok := dataGridSourceStateOf(w, gridID)
	if _, canNext := dataGridSourceSteps(state); ok && canNext {
		dataGridSourceNextPage(gridID, state.PaginationKind, state.requestLimit, w)
	}
}

// SourcePrevPage goes to the page before, as ◀ of the page bar does;
// see SourceNextPage (#1603).
func SourcePrevPage(w *gg.Window, gridID string) {
	state, ok := dataGridSourceStateOf(w, gridID)
	if canPrev, _ := dataGridSourceSteps(state); ok && canPrev {
		dataGridSourcePrevPage(gridID, state.PaginationKind, state.requestLimit, w)
	}
}

// RetrySource asks again for the page that failed to load, as the
// Retry button of the page bar does. Without a load error it does
// nothing, so it never drops rows or edits the grid has. gridID is
// the effective ID, as for GetSourceStats. Call it when the user
// asks: a view that calls it whenever LoadError is set asks again
// after each failure, without end (#1603).
func RetrySource(w *gg.Window, gridID string) {
	if state, ok := dataGridSourceStateOf(w, gridID); ok && state.LoadError != "" {
		dataGridSourceRetry(gridID, w)
	}
}

// ReloadSource loads the page again, for data that has changed outside
// the grid: after a rollback, after SQL the app ran itself, or for a
// Refresh button. After a save and with another source the grid does it
// by itself. The grid stays on its page, and the selection and the
// changes the user has not saved stay, by the IDs of their rows. After a
// page that failed to load, it asks for that page, as RetrySource does.
// A load that still runs is given up, as its rows can be old. While a
// save runs, the reload waits for its end. For an ID no grid with a data
// source has had, it does nothing. gridID is the effective ID, as for
// GetSourceStats. Call it when the data has changed: a view that calls
// it on each frame loads without end (#1672).
func ReloadSource(w *gg.Window, gridID string) {
	dataGridSourceForceRefetch(gridID, w)
}

// LoadError reports the last backend fetch failure. Kept out of the
// grid's on-screen status (which shows a generic label) so table
// names and DSN fragments do not leak into screenshots; read it
// here for logs and diagnostics.
// exportaudit:keep — caller-facing diagnostics
func (s SourceStats) LoadError() string {
	return s.loadError
}

// HasMore reports whether the source holds further pages.
// exportaudit:keep — caller-facing diagnostics
func (s SourceStats) HasMore() bool {
	return s.hasMore
}

// dataGridSourceApplyLocalMutation shows the saved rows until the page
// is loaded again. The total stays as it was until then.
func dataGridSourceApplyLocalMutation(gridID string, rows []GridRow, w *gg.Window) {
	dgSrc := gg.StateMap[string, dataGridSourceState](w, nsDgSource, capModerate)
	// Default zero state: absent entry means no prior mutation state;
	// cancelActive no-ops, then state is fully overwritten below.
	state := dgSrc.GetOr(gridID, dataGridSourceState{})
	dataGridSourceCancelActive(&state)
	rows = dataGridSourceRowsWithStableIDs(rows, state.PaginationKind, state)
	state.RequestID++
	state.Rows = rows
	state.ReceivedCount = len(rows)
	state.HasLoaded = true
	state.Loading = false
	state.LoadError = ""
	state.RowsDirty = true
	state.RowsSignature = dataGridRowsSignature(rows, nil)
	state.ActiveAbort = nil
	dgSrc.Set(gridID, state)
}

func dataGridSourceCancelActive(state *dataGridSourceState) {
	if !state.Loading || state.ActiveAbort == nil {
		return
	}
	state.ActiveAbort.Abort()
	state.CancelledCount++
}

func dataGridSourceForceRefetch(gridID string, w *gg.Window) {
	dgSrc := gg.StateMap[string, dataGridSourceState](w, nsDgSource, capModerate)
	state, ok := dgSrc.Get(gridID)
	if !ok {
		return
	}
	dataGridSourceCancelActive(&state)
	// Make the cancelled fetch's result stale. One already queued
	// would otherwise match RequestID and overwrite the rows a
	// refetch was asked for (after a save, or Escape during one).
	state.RequestID++
	state.Loading = false
	state.RequestKey = ""
	state.LoadError = ""
	state.CapsCached = false
	state.ActiveAbort = nil
	dgSrc.Set(gridID, state)
	w.InvalidateLayout()
}

func dataGridResolveSourceCfg(cfg DataGridCfg, w *gg.Window) (DataGridCfg, dataGridSourceState, bool, GridDataCapabilities) {
	source := cfg.DataSource
	if source == nil {
		return cfg, dataGridSourceState{}, false, GridDataCapabilities{}
	}

	// Use cached capabilities when available.
	dgSrc := gg.StateMap[string, dataGridSourceState](w, nsDgSource, capModerate)
	// Default zero state: absent entry means CapsCached is false,
	// triggering fresh Capabilities() call.
	existing := dgSrc.GetOr(cfg.ID, dataGridSourceState{})
	old := existing
	replaced := existing.source != nil && !dataGridSameSource(existing.source, source)
	if replaced {
		dataGridSourceForget(&cfg, existing, w)
		existing = dataGridSourceState{}
	}
	var caps GridDataCapabilities
	if existing.CapsCached {
		caps = existing.CachedCaps
	} else {
		caps = source.Capabilities()
	}
	if replaced {
		dgSrc.Set(cfg.ID, dataGridSourceReplacedState(&cfg, old, caps))
	}
	wasDirty := existing.RowsDirty
	state := dataGridSourceResolveState(cfg, caps, dgSrc, w)

	// The total is the source's: cfg.RowCount is for Rows (#1617).
	var rowCount *int
	if state.RowCount != nil {
		rc := *state.RowCount
		rowCount = &rc
	}
	var rows []GridRow
	if wasDirty {
		rows = cloneRows(state.Rows)
	} else {
		rows = state.Rows
	}
	rows = dataGridSourceRowsWithStableIDs(rows, state.PaginationKind, state)
	resolved := cfg
	resolved.Rows = rows
	// Keep the fetch size before PageSize is zeroed: the pager's
	// Next/Prev/jump read dataGridPageLimit on this resolved cfg and
	// must step by the same size the fetch used.
	resolved.PageLimit = dataGridPageLimit(&cfg)
	resolved.PageSize = 0
	resolved.PageIndex = 0
	resolved.Loading = state.Loading
	resolved.LoadError = state.LoadError
	resolved.RowCount = rowCount
	return resolved, state, true, caps
}

func dataGridSourceResolveState(cfg DataGridCfg, caps GridDataCapabilities, dgSrc *gg.BoundedMap[string, dataGridSourceState], w *gg.Window) dataGridSourceState {
	state, ok := dgSrc.Get(cfg.ID)
	if !ok {
		state = dataGridSourceState{
			CurrentCursor:  cfg.Cursor,
			OffsetStart:    max(0, cfg.PageIndex*dataGridPageLimit(&cfg)),
			PaginationKind: cfg.PaginationKind,
			ConfigCursor:   cfg.Cursor,
			// -1 so the block below applies PageIndex on the first
			// frame too: the query reset that always runs on a new
			// state sets OffsetStart to 0.
			ConfigPageIdx: -1,
			requestPage:   dataGridSourceFirstPage(cfg.Cursor),
		}
	}
	state.source = cfg.DataSource
	if !state.CapsCached {
		state.CachedCaps = caps
		state.CapsCached = true
	}
	kind := dataGridSourceEffectivePaginationKind(cfg.PaginationKind, caps)
	if state.PaginationKind != kind {
		state.PaginationKind = kind
		dataGridSourceResetPagination(&state)
		state.Rows = nil
		state.shownPage = 0
		// What described the rows goes with them (#1606).
		state.ReceivedCount = 0
		state.shownStart = 0
		state.shownLimit = 0
	}
	querySig := dataGridSourceQuerySig(&cfg)
	dataGridSourceApplyQueryReset(&state, querySig)
	// After the reset, which starts on the first page: a new grid
	// opens on the app's PageIndex or Cursor.
	dataGridSourceFollowApp(&state, &cfg)
	requestKey := dataGridSourceRequestKey(&cfg, state, kind, querySig)
	switch {
	case requestKey == state.RequestKey:
		if state.ActiveAbort == nil {
			state.Loading = false // the page that waited is not needed now
		}
	case dataGridCrudSaving(cfg.ID, w):
		// The page waits for the save. It counts as loading, so ◀ and ▶
		// are off and Jump replaces it.
		if !state.Loading {
			state.Loading = true
			// One more frame, as when a load starts.
			w.QueueCommand(func(w *gg.Window) { w.InvalidateLayout() })
		}
	default:
		dataGridSourceStartRequest(cfg, caps, kind, requestKey, &state, w)
	}
	dataGridSourceReport(&state, &cfg, w)
	state.RowsDirty = false
	dgSrc.Set(cfg.ID, state)
	return state
}

// dataGridSameSource reports whether a and b are the same source. Go
// cannot compare some values, such as a struct that holds a map or a
// function, and panics when asked to. Such a source counts as the same,
// so the grid goes on as before #1604.
func dataGridSameSource(a, b DataGridDataSource) (same bool) {
	defer func() {
		if recover() != nil {
			same = true
		}
	}()
	return a == b
}

// dataGridSourceReplacedState is the state a grid starts with after the
// app gave it another source: the first page of the new source. The
// app's PageIndex and Cursor were for the old source, so they count as
// applied, and move the grid again only when they change. A grid that
// appears for the first time applies them (#1606).
func dataGridSourceReplacedState(cfg *DataGridCfg, old dataGridSourceState, caps GridDataCapabilities) dataGridSourceState {
	return dataGridSourceState{
		PaginationKind: dataGridSourceEffectivePaginationKind(cfg.PaginationKind, caps),
		CachedCaps:     caps,
		CapsCached:     true,
		ConfigCursor:   old.ConfigCursor,
		ConfigPageIdx:  old.ConfigPageIdx,
		cursorSeen:     true,
		// The app may store a cursor of the old source after the swap:
		// given back, it is no move, so the new source never gets it.
		knownCursor:    old.knownCursor,
		knownPage:      old.knownPage,
		QuerySignature: dataGridSourceQuerySig(cfg),
		PendingJumpRow: -1,
		requestPage:    1,
	}
}

// dataGridSourceForget starts a grid over when the app gives it another
// source: its rows, page, capabilities and unsaved changes belong to the
// old one, and so do the selection and its range anchor (#1604). A
// fetch of the old source stops. A save still running ends in the old
// source; its result finds no save state and is ignored.
func dataGridSourceForget(cfg *DataGridCfg, old dataGridSourceState, w *gg.Window) {
	dataGridSourceCancelActive(&old)
	gg.StateMap[string, dataGridSourceState](w, nsDgSource, capModerate).Delete(cfg.ID)
	dgCrud := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate)
	if crud, ok := dgCrud.Get(cfg.ID); ok && (crud.Saving || crud.SaveError != "" || dataGridCrudHasUnsaved(crud)) {
		// The app's view may have read GetCRUDStats before this grid;
		// one more frame shows the dropped state (#1629). From the
		// queue: this frame's Update clears a request made now.
		w.QueueCommand(func(w *gg.Window) { w.InvalidateLayout() })
	}
	dgCrud.Delete(cfg.ID)
	gg.StateMap[string, dataGridEditState](w, nsDgEdit, capModerate).Delete(cfg.ID)
	// The range anchor is part of the selection (#1606).
	gg.StateMap[string, dataGridRangeState](w, nsDgRange, capModerate).Delete(cfg.ID)
	sel := cfg.Selection
	if cfg.OnSelectionChange == nil || len(sel.SelectedRowIDs) == 0 && sel.ActiveRowID == "" && sel.AnchorRowID == "" {
		return
	}
	onSelectionChange := cfg.OnSelectionChange
	dataGridQueueAppCallback(w, func(ctx gg.EventCtx) { onSelectionChange(GridSelection{}, ctx) })
}

func dataGridSourceApplyPendingJumpSelection(cfg *DataGridCfg, state dataGridSourceState, w *gg.Window) {
	if cfg.OnSelectionChange == nil || state.PendingJumpRow < 0 {
		return
	}
	if state.Loading {
		return
	}
	// The rows shown start at shownStart, also when a page brought
	// all rows (#1607).
	localIdx := state.PendingJumpRow - state.shownStart
	if localIdx < 0 || localIdx >= len(cfg.Rows) {
		return
	}
	rowID := dataGridRowID(cfg.Rows[localIdx], localIdx)
	next := GridSelection{
		AnchorRowID:    rowID,
		ActiveRowID:    rowID,
		SelectedRowIDs: map[string]bool{rowID: true},
	}
	dataGridSetAnchor(cfg.ID, rowID, w)
	// The app's callback may call window APIs that take w.mu
	// (SetFocus, say), so it runs after the frame.
	onSelectionChange := cfg.OnSelectionChange
	dataGridQueueAppCallback(w, func(ctx gg.EventCtx) { onSelectionChange(next, ctx) })
	// Scroll the row into view this frame. The local pending-jump
	// slot is keyed by data index, and cfg.Rows is the fetched page,
	// so the local index is the right key.
	gg.StateMap[string, int](w, nsDgPendingJump, capModerate).Set(cfg.ID, localIdx)
	dgSrc := gg.StateMap[string, dataGridSourceState](w, nsDgSource, capModerate)
	nextState, ok := dgSrc.Get(cfg.ID)
	if !ok {
		return
	}
	nextState.PendingJumpRow = -1
	dgSrc.Set(cfg.ID, nextState)
}

func dataGridSourceApplyQueryReset(state *dataGridSourceState, querySig uint64) {
	if querySig == state.QuerySignature {
		return
	}
	state.QuerySignature = querySig
	dataGridSourceResetPagination(state)
	state.PendingJumpRow = -1
}

// dataGridSourceResetPagination goes to the first page. By cursor that
// is the cursor "", not the app's Cursor: the app stores the cursor the
// grid reports, so its Cursor can be any page (#1603).
func dataGridSourceResetPagination(state *dataGridSourceState) {
	state.CurrentCursor = ""
	state.requestPage = 1
	state.nextCursor = ""
	state.prevCursor = ""
	state.OffsetStart = 0
	state.RequestKey = ""
}

func dataGridSourceEffectivePaginationKind(preferred GridPaginationKind, caps GridDataCapabilities) GridPaginationKind {
	if preferred == GridPaginationCursor {
		if caps.SupportsCursorPagination {
			return GridPaginationCursor
		}
		if caps.SupportsOffsetPagination {
			return GridPaginationOffset
		}
		return GridPaginationNone
	}
	if caps.SupportsOffsetPagination {
		return GridPaginationOffset
	}
	if caps.SupportsCursorPagination {
		return GridPaginationCursor
	}
	return GridPaginationNone
}

func dataGridPageLimit(cfg *DataGridCfg) int {
	if cfg.PageLimit > 0 {
		return cfg.PageLimit
	}
	if cfg.PageSize > 0 {
		return cfg.PageSize
	}
	return dataGridDefaultPageLimit
}
