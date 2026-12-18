package datagrid

import gg "github.com/go-gui-org/go-gui/gui"

// A grid with a DataSource moves its own page: ◀ ▶, Jump, the page
// keys, a search, another source. It reports each move, and follows a
// move of the app (#1603):
//
//   - By position, it reports the page to OnPageChange and follows
//     PageIndex.
//   - By cursor, it reports the cursor to OnCursorChange and follows
//     Cursor.
//
// The grid keeps what the app knows: the value the app last gave, or
// the one the grid last told it (knownPage, knownCursor). It reports a
// page that differs from that, also the way back to the app's own
// PageIndex. A value the app gives that it knows already is not a move:
// the app stores what it is told and gives it back, maybe a frame after
// the grid has moved on. Taken as a move, it would pull the grid back,
// and by cursor lose the page count, which a new cursor starts over.

// dataGridSourceFollowApp moves the grid to a PageIndex or Cursor the
// app changed.
func dataGridSourceFollowApp(state *dataGridSourceState, cfg *DataGridCfg) {
	if cfg.PageIndex != state.ConfigPageIdx {
		state.ConfigPageIdx = cfg.PageIndex
		limit := dataGridPageLimit(cfg)
		page := max(0, cfg.PageIndex)
		echo := page == state.OffsetStart/limit || page == state.knownPage
		state.knownPage = page
		if state.PaginationKind == GridPaginationOffset && !echo {
			state.OffsetStart = page * limit
			state.RequestKey = ""
		}
	}
	if !state.cursorSeen || cfg.Cursor != state.ConfigCursor {
		echo := cfg.Cursor == state.CurrentCursor ||
			state.cursorSeen && cfg.Cursor == state.knownCursor
		state.cursorSeen = true
		state.ConfigCursor = cfg.Cursor
		state.knownCursor = cfg.Cursor
		if !echo {
			state.CurrentCursor = cfg.Cursor
			state.requestPage = dataGridSourceFirstPage(cfg.Cursor)
			state.RequestKey = ""
		}
	}
}

// dataGridSourceReport tells the app the page the grid asked for, when
// the app does not know it.
func dataGridSourceReport(state *dataGridSourceState, cfg *DataGridCfg, w *gg.Window) {
	switch state.PaginationKind {
	case GridPaginationOffset:
		page := state.OffsetStart / dataGridPageLimit(cfg)
		if cfg.OnPageChange == nil || page == state.knownPage {
			return
		}
		state.knownPage = page
		onPageChange := cfg.OnPageChange
		dataGridQueueAppCallback(w, func(ctx gg.EventCtx) { onPageChange(page, ctx) })
	case GridPaginationCursor:
		cursor := state.CurrentCursor
		if cfg.OnCursorChange == nil || cursor == state.knownCursor {
			return
		}
		state.knownCursor = cursor
		onCursorChange := cfg.OnCursorChange
		dataGridQueueAppCallback(w, func(ctx gg.EventCtx) { onCursorChange(cursor, ctx) })
	}
}

// dataGridQueueAppCallback runs an app callback after the frame, for
// code that runs during view generation, under w.mu. The callback may
// change what the app shows, and a queued command builds no frame of
// its own (FrameFn), so it asks for one.
func dataGridQueueAppCallback(w *gg.Window, call func(gg.EventCtx)) {
	w.QueueCommand(func(w *gg.Window) {
		call(gg.EventCtx{Layout: nil, Event: &gg.Event{}, Window: w})
		w.InvalidateLayout()
	})
}
