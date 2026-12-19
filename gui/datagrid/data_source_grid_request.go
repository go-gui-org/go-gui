package datagrid

import (
	"strconv"

	gg "github.com/go-gui-org/go-gui/gui"
)

func dataGridSourceRequestKey(cfg *DataGridCfg, state dataGridSourceState, kind GridPaginationKind, querySig uint64) string {
	limit := dataGridPageLimit(cfg)
	var key string
	switch kind {
	case GridPaginationCursor:
		key = "k:cursor|cursor:" + state.CurrentCursor + "|limit:" + strconv.Itoa(limit) + "|q:" + strconv.FormatUint(querySig, 10)
	default: // offset
		end := state.OffsetStart + limit
		key = "k:offset|start:" + strconv.Itoa(state.OffsetStart) + "|end:" + strconv.Itoa(end) + "|q:" + strconv.FormatUint(querySig, 10)
	}
	return key
}

// dataGridSourceQuerySig is the signature of what a fetch asks for:
// the query, and with a date column the date format and the date
// column IDs, because InMemoryDataSource filters and sorts date columns
// by the dates they show (#1522). A change fetches again from the first
// page, as a new query does.
func dataGridSourceQuerySig(cfg *DataGridCfg) uint64 {
	h := gridQuerySignature(cfg.Query)
	if cfg.dateFormat == "" {
		return h
	}
	h = gg.Fnv64Byte(h, 0x1e)
	h = gg.Fnv64Str(h, cfg.dateFormat)
	for i := range cfg.Columns {
		if cfg.Columns[i].Editor == GridCellEditorDate {
			h = gg.Fnv64Byte(h, 0x1f)
			h = gg.Fnv64Str(h, cfg.Columns[i].ID)
		}
	}
	return h
}

// dataGridSourcePagesNeitherWay is the LoadError of a grid whose source
// says it pages neither by position nor by cursor.
const dataGridSourcePagesNeitherWay = "datagrid: the data source pages neither by position nor by cursor: " +
	"set SupportsOffsetPagination or SupportsCursorPagination in its Capabilities"

func dataGridSourceStartRequest(cfg DataGridCfg, caps GridDataCapabilities, kind GridPaginationKind, requestKey string, state *dataGridSourceState, w *gg.Window) {
	source := cfg.DataSource
	if source == nil {
		return
	}
	dataGridSourceCancelActive(state)
	if kind == GridPaginationNone {
		// The source can answer neither request (#1604).
		state.RequestID++
		state.Loading = false
		state.LoadError = dataGridSourcePagesNeitherWay
		state.RequestKey = requestKey
		state.ActiveAbort = nil
		if onLoadError := cfg.OnLoadError; onLoadError != nil {
			dataGridQueueAppCallback(w, func(ctx gg.EventCtx) { onLoadError(dataGridSourcePagesNeitherWay, ctx) })
		}
		return
	}
	limit := dataGridPageLimit(&cfg)
	controller := gg.NewGridAbortController()
	nextRequestID := state.RequestID + 1
	var page GridPageRequest
	switch kind {
	case GridPaginationCursor:
		// A new page size keeps the first row, which then need not be
		// the first row of a page. On the first page it still is.
		if state.requestPage > 1 && limit != state.requestLimit {
			state.requestPage = 0
		}
		page = GridCursorPageReq{
			Cursor: state.CurrentCursor,
			Limit:  limit,
		}
	default:
		page = GridOffsetPageReq{
			StartIndex: state.OffsetStart,
			EndIndex:   state.OffsetStart + limit,
		}
	}
	req := GridDataRequest{
		GridID: cfg.ID,
		// Deep-copy: cfg.Query is app-owned and stays live under
		// further keystrokes while the fetch runs.
		Query:     cfg.Query.Clone(),
		Page:      page,
		Signal:    controller.Signal,
		RequestID: nextRequestID,
		dates:     newDataGridDateQuery(cfg.Columns, cfg.dateFormat),
	}
	state.requestLimit = limit
	state.Loading = true
	state.LoadError = ""
	state.RequestID = nextRequestID
	state.RequestKey = requestKey
	state.ActiveAbort = controller
	state.RequestCount++
	state.PaginationKind = kind
	// The app's view may have read Loading and LoadError before this
	// frame's grid asked; one more frame shows the load (#1603). From
	// the queue: this frame's Update clears a request made now.
	w.QueueCommand(func(w *gg.Window) { w.InvalidateLayout() })

	gridID := cfg.ID
	onLoadError := cfg.OnLoadError
	go func() {
		if req.Signal.IsAborted() {
			return
		}
		result, err := source.FetchData(req)
		if req.Signal.IsAborted() {
			return
		}
		if err != nil {
			errMsg := err.Error()
			w.QueueCommand(func(w *gg.Window) {
				dataGridSourceApplyError(gridID, nextRequestID, controller, errMsg, onLoadError, w)
			})
			return
		}
		w.QueueCommand(func(w *gg.Window) {
			dataGridSourceApplySuccess(gridID, nextRequestID, controller, result, caps, w)
		})
	}()
}

// dataGridSourceDropIfStale reports whether a fetch result is stale, and
// counts it. requestID and run are the fetch's number and controller. The
// number alone is not enough: the grid's state can have been evicted and
// created again since the fetch started, and the count starts over with
// it. The controller is unique to the fetch (#1597).
func dataGridSourceDropIfStale(requestID uint64, run *gg.GridAbortController, state *dataGridSourceState, w *gg.Window, gridID string) bool {
	if requestID != state.RequestID || run != state.ActiveAbort {
		state.StaleDropCount++
		dgSrc := gg.StateMap[string, dataGridSourceState](w, nsDgSource, capModerate)
		dgSrc.Set(gridID, *state)
		return true
	}
	return false
}

func dataGridSourceApplySuccess(gridID string, requestID uint64, run *gg.GridAbortController, result GridDataResult, caps GridDataCapabilities, w *gg.Window) {
	dgSrc := gg.StateMap[string, dataGridSourceState](w, nsDgSource, capModerate)
	state, ok := dgSrc.Get(gridID)
	if !ok {
		return
	}
	if dataGridSourceDropIfStale(requestID, run, &state, w, gridID) {
		return
	}
	if state.PaginationKind != GridPaginationCursor {
		state.shownStart = state.OffsetStart
		state.shownLimit = state.requestLimit
		// A page with more rows than asked for has all rows, from
		// the first one: the source does not page (#1607). So has a
		// page with as many rows as its total: rows from a later
		// position cannot add up to the total.
		received := result.ReceivedCount
		if received <= 0 {
			received = len(result.Rows)
		}
		allRows := state.requestLimit > 0 && received > state.requestLimit
		if received > 0 && received == result.RowCount {
			allRows = true
		}
		if allRows {
			state.shownStart = 0
		}
	}
	result.Rows = dataGridSourceRowsWithStableIDs(result.Rows, state.PaginationKind, state)
	state.Loading = false
	state.LoadError = ""
	state.HasLoaded = true
	state.RowsSignature = dataGridRowsSignature(result.Rows, nil)
	state.RowsDirty = true
	state.Rows = result.Rows
	state.nextCursor = result.NextCursor
	state.prevCursor = result.PrevCursor
	state.hasMore = result.HasMore
	if result.ReceivedCount > 0 {
		state.ReceivedCount = result.ReceivedCount
	} else {
		state.ReceivedCount = len(result.Rows)
	}
	if result.RowCount >= 0 {
		rc := result.RowCount
		state.RowCount = &rc
	} else if !caps.RowCountKnown {
		state.RowCount = nil
	}
	if state.PaginationKind == GridPaginationCursor {
		dataGridSourceCountPage(&state)
	}
	state.ActiveAbort = nil
	dgSrc.Set(gridID, state)
	w.InvalidateLayout()
}

func dataGridSourceRowsWithStableIDs(rows []GridRow, kind GridPaginationKind, state dataGridSourceState) []GridRow {
	if len(rows) == 0 {
		return rows
	}
	needsClone := false
	for _, row := range rows {
		if row.ID == "" {
			needsClone = true
			break
		}
	}
	if !needsClone {
		return rows
	}
	out := cloneRows(rows)
	for localIdx := range out {
		if out[localIdx].ID != "" {
			continue
		}
		out[localIdx].ID = dataGridSourceSyntheticRowID(kind, state, localIdx)
	}
	return out
}

func dataGridSourceSyntheticRowID(kind GridPaginationKind, state dataGridSourceState, localIdx int) string {
	localIdx = max(localIdx, 0)
	switch kind {
	case GridPaginationOffset:
		absIdx := max(0, state.shownStart) + localIdx
		// A row key, not a scope: it becomes a part of the grid's row
		// IDs, so it must not contain the ID separator.
		return dataGridSourceOffsetRowPrefix + strconv.Itoa(absIdx) // ergonomics-audit:id-part
	default:
		// The cursor belongs to the source: hash it, do not read it.
		h := gg.Fnv64Str(gg.Fnv64Offset, state.CurrentCursor)
		return dataGridSourceCursorRowPrefix + zeroPadHex16(h) + "_" + strconv.Itoa(localIdx) // ergonomics-audit:id-part
	}
}

// dataGridSourceApplyError shows a failed fetch, and tells the app
// through onLoadError, the OnLoadError of the cfg that asked (#1619).
func dataGridSourceApplyError(gridID string, requestID uint64, run *gg.GridAbortController, errMsg string, onLoadError func(string, gg.EventCtx), w *gg.Window) {
	dgSrc := gg.StateMap[string, dataGridSourceState](w, nsDgSource, capModerate)
	state, ok := dgSrc.Get(gridID)
	if !ok {
		return
	}
	if dataGridSourceDropIfStale(requestID, run, &state, w, gridID) {
		return
	}
	state.Loading = false
	state.LoadError = errMsg
	state.ActiveAbort = nil
	dgSrc.Set(gridID, state)
	w.InvalidateLayout()
	if onLoadError != nil {
		onLoadError(errMsg, gg.EventCtx{Layout: nil, Event: &gg.Event{}, Window: w})
	}
}
