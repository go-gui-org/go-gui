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
}

// GetSourceStats returns async stats for the named grid.
//
// gridID is the grid's effective ID, the same form gg.FindByID and
// gg.SetFocus take: a grid with cfg.ID "catalog" inside a panel with ID
// "detail" answers to "detail:catalog". Compose it with gg.ScopeID. An
// unknown ID reads as a grid with no source, so a stale bare leaf
// returns a zero SourceStats rather than an error (issue #519).
func GetSourceStats(w *gg.Window, gridID string) SourceStats {
	dgSrc := gg.StateMapRead[string, dataGridSourceState](w, nsDgSource)
	if dgSrc == nil {
		return SourceStats{}
	}
	state, ok := dgSrc.Get(gridID)
	if !ok {
		return SourceStats{}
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
	}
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

	rowCount := cfg.RowCount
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
		dataGridSourceResetPagination(&state, cfg.Cursor)
		state.Rows = nil
		state.shownPage = 0
		// What described the rows goes with them (#1606).
		state.ReceivedCount = 0
		state.shownStart = 0
		state.shownLimit = 0
	}
	if cfg.Cursor != state.ConfigCursor {
		state.ConfigCursor = cfg.Cursor
		state.CurrentCursor = cfg.Cursor
		state.requestPage = dataGridSourceFirstPage(cfg.Cursor)
		state.RequestKey = ""
	}
	querySig := dataGridSourceQuerySig(&cfg)
	dataGridSourceApplyQueryReset(&state, &cfg, querySig)
	// Apply the app's PageIndex only when it changes. Applying it
	// every frame undid the source pager, which moves OffsetStart
	// without touching cfg.PageIndex. The step is the fetch size, so
	// the offset and the rows fetched stay on the same page grid.
	if cfg.PageIndex != state.ConfigPageIdx {
		state.ConfigPageIdx = cfg.PageIndex
		if kind == GridPaginationOffset && cfg.PageSize > 0 {
			desiredStart := max(0, cfg.PageIndex*dataGridPageLimit(&cfg))
			if desiredStart != state.OffsetStart {
				state.OffsetStart = desiredStart
				state.RequestKey = ""
			}
		}
	}
	requestKey := dataGridSourceRequestKey(&cfg, state, kind, querySig)
	if requestKey != state.RequestKey {
		dataGridSourceStartRequest(cfg, caps, kind, requestKey, &state, w)
	}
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
	gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate).Delete(cfg.ID)
	gg.StateMap[string, dataGridEditState](w, nsDgEdit, capModerate).Delete(cfg.ID)
	// The range anchor is part of the selection (#1606).
	gg.StateMap[string, dataGridRangeState](w, nsDgRange, capModerate).Delete(cfg.ID)
	sel := cfg.Selection
	if cfg.OnSelectionChange == nil || len(sel.SelectedRowIDs) == 0 && sel.ActiveRowID == "" && sel.AnchorRowID == "" {
		return
	}
	// This runs during view generation, under w.mu: the app's
	// callback runs after the frame.
	onSelectionChange := cfg.OnSelectionChange
	w.QueueCommand(func(w *gg.Window) {
		onSelectionChange(GridSelection{}, gg.EventCtx{Layout: nil, Event: &gg.Event{}, Window: w})
	})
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
	// This runs during view generation, under w.mu. The app's
	// callback may call window APIs that take w.mu (SetFocus, say),
	// so it runs from the command queue, after the frame.
	onSelectionChange := cfg.OnSelectionChange
	w.QueueCommand(func(w *gg.Window) {
		onSelectionChange(next, gg.EventCtx{Layout: nil, Event: &gg.Event{}, Window: w})
	})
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

func dataGridSourceApplyQueryReset(state *dataGridSourceState, cfg *DataGridCfg, querySig uint64) {
	if querySig == state.QuerySignature {
		return
	}
	state.QuerySignature = querySig
	dataGridSourceResetPagination(state, cfg.Cursor)
	state.PendingJumpRow = -1
}

func dataGridSourceResetPagination(state *dataGridSourceState, cursor string) {
	state.CurrentCursor = cursor
	state.requestPage = dataGridSourceFirstPage(cursor)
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
