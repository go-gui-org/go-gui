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
// The app stores the value it is told and gives it back. That value is
// not a move: the grid shows it already, or it was told it a moment
// ago and has moved on since. Taken as a move, it would pull the grid
// back. By cursor it would also lose the page count, which a new
// cursor starts over.

// dataGridSourceFollowApp moves the grid to a PageIndex or Cursor the
// app changed.
func dataGridSourceFollowApp(state *dataGridSourceState, cfg *DataGridCfg) {
	if cfg.PageIndex != state.ConfigPageIdx {
		state.ConfigPageIdx = cfg.PageIndex
		limit := dataGridPageLimit(cfg)
		page := max(0, cfg.PageIndex)
		echo := page == state.OffsetStart/limit ||
			state.pageReported && page == state.reportedPage
		if state.PaginationKind == GridPaginationOffset && !echo {
			state.OffsetStart = page * limit
			state.RequestKey = ""
		}
	}
	if !state.cursorSeen || cfg.Cursor != state.ConfigCursor {
		state.cursorSeen = true
		state.ConfigCursor = cfg.Cursor
		echo := cfg.Cursor == state.CurrentCursor ||
			state.cursorReported && cfg.Cursor == state.reportedCursor
		if !echo {
			state.CurrentCursor = cfg.Cursor
			state.requestPage = dataGridSourceFirstPage(cfg.Cursor)
			state.RequestKey = ""
		}
	}
}

// dataGridSourceReport tells the app the page the grid asked for, once
// per move. It runs during view generation, under w.mu, so the app's
// callback runs after the frame.
func dataGridSourceReport(state *dataGridSourceState, cfg *DataGridCfg, w *gg.Window) {
	switch state.PaginationKind {
	case GridPaginationOffset:
		page := state.OffsetStart / dataGridPageLimit(cfg)
		if page == cfg.PageIndex {
			// The app knows it: a later move to another page and
			// back is news again.
			state.pageReported = false
			return
		}
		if cfg.OnPageChange == nil || state.pageReported && page == state.reportedPage {
			return
		}
		state.pageReported = true
		state.reportedPage = page
		onPageChange := cfg.OnPageChange
		w.QueueCommand(func(w *gg.Window) {
			onPageChange(page, gg.EventCtx{Layout: nil, Event: &gg.Event{}, Window: w})
		})
	case GridPaginationCursor:
		cursor := state.CurrentCursor
		if cursor == cfg.Cursor {
			state.cursorReported = false
			return
		}
		if cfg.OnCursorChange == nil || state.cursorReported && cursor == state.reportedCursor {
			return
		}
		state.cursorReported = true
		state.reportedCursor = cursor
		onCursorChange := cfg.OnCursorChange
		w.QueueCommand(func(w *gg.Window) {
			onCursorChange(cursor, gg.EventCtx{Layout: nil, Event: &gg.Event{}, Window: w})
		})
	}
}
