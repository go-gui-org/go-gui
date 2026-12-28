package datagrid

import gg "github.com/go-gui-org/go-gui/gui"

// --- Internal state structs ---

type dataGridResizeState struct {
	ColID          string
	LastClickColID string
	// LastClickFocus is the focused widget at that press. A filter input
	// that has the focus now, and did not then, was pressed in between.
	LastClickFocus string
	StartMouseX    float32
	StartWidth     float32
	Active         bool
}

type dataGridColWidths struct {
	Widths map[string]float32
	// Fixed holds the columns the user sized by hand. A flex column
	// among them keeps that width and takes no share of the free width
	// (#1457).
	Fixed map[string]bool
}

type dataGridPresentationCache struct {
	DataToDisplay map[int]int
	GroupRanges   map[string]int
	Rows          []dataGridDisplayRow
	GroupCols     []string
	Details       []int
	Signature     uint64
}

type dataGridRangeState struct {
	anchorRowID string
}

type dataGridEditState struct {
	EditingRowID   string
	LastClickRowID string
	LastClickColID string // "" when the click hit no cell
	// LastClickFocus is the focused widget after that press, which
	// OnSelectionChange may have moved. A filter input that has the focus at
	// the next press, and did not then, was pressed in between.
	LastClickFocus string
	// FocusLeft: the focus was outside the editing row's editors in
	// the last frame, which kept them for their blur commits (#1489).
	FocusLeft bool
	// OrigRowID and OrigCells keep the editing row's cells as they
	// were when its edit started, for Escape to put back (#1490).
	OrigRowID string
	OrigCells map[string]string
	// OrigDirty: the CRUD working copy had the row as changed already
	// when its edit started.
	OrigDirty bool
	// OrigCarried: the copy was kept when an edit ended, for a restart
	// before the next frame, and no build has checked it since. It can
	// hold writes the app has not taken yet.
	OrigCarried bool
	// CarriedBefore holds, for each cell of a carried copy that has a
	// write no build showed yet, the cell as the last build showed it.
	CarriedBefore map[string]string
	// Written holds the last value each column's editor wrote since
	// the edit started. Escape in an untouched cell writes nothing.
	Written map[string]string
	// BuiltRowID and BuiltCells are the editing row as the last build
	// saw it: what the app holds, or the CRUD working copy. BuiltCRUD:
	// that build used CRUD. A working copy stays stored after an app
	// turns CRUD off, so only this says whether it counts.
	BuiltRowID string
	BuiltCells map[string]string
	BuiltCRUD  bool
	// Build counts the grid's builds. Batch holds what editors wrote
	// to row BatchRowID after build BatchBuild, before the next build
	// shows it (dataGridLatestCellValue). The row matters: a blur
	// commit from the row an edit just left runs after the build that
	// shows the next row's editors.
	Build      uint64
	BatchBuild uint64
	BatchRowID string
	Batch      map[string]string
}

type dataGridCrudState struct {
	DirtyRowIDs   map[string]bool
	DraftRowIDs   map[string]bool
	DeletedRowIDs map[string]bool
	// KeptRows are the changed rows that are not on the page shown
	// (dataGridCrudShowPage). They are in DirtyRowIDs too.
	KeptRows        map[string]dataGridCrudKeptRow
	SaveError       string
	CommittedRows   []GridRow
	WorkingRows     []GridRow
	SourceSignature uint64
	NextDraftSeq    int
	Saving          bool
	SourceChanged   bool
	// PageShown: SourceSignature is that of a page of a source, also
	// when it is 0, the signature of a page without rows.
	PageShown bool
	// PageStale: a save failed, perhaps because someone else changed a
	// row. Cancel then loads the page again. It stays set when a later
	// edit clears SaveError.
	PageStale   bool
	ActiveAbort *gg.GridAbortController
	RequestID   uint64
	// CloneVersion guards ClonedRows: the published copy of
	// WorkingRows, reused across frames while neither the app
	// input nor the working copy changed, so CRUD grids do not
	// deep-copy every cell map per frame. Every site that
	// assigns or mutates WorkingRows bumps WorkingVersion.
	CloneVersion   uint64
	WorkingVersion uint64
	ClonedRows     []GridRow
}

type dataGridSourceState struct {
	RowCount    *int
	ActiveAbort *gg.GridAbortController
	// exportaudit:keep — caller-facing config (issue #372)
	LoadError      string
	RequestKey     string
	CurrentCursor  string
	nextCursor     string
	prevCursor     string
	ConfigCursor   string
	Rows           []GridRow
	RequestID      uint64
	QuerySignature uint64
	OffsetStart    int
	ReceivedCount  int
	RequestCount   int
	CancelledCount int
	StaleDropCount int
	PendingJumpRow int
	RowsSignature  uint64
	CachedCaps     GridDataCapabilities
	Loading        bool
	HasLoaded      bool
	hasMore        bool
	PaginationKind GridPaginationKind
	CapsCached     bool
	RowsDirty      bool
	// ConfigPageIdx is the cfg.PageIndex last seen, as ConfigCursor is
	// the cfg.Cursor. Only a change moves the grid, so its own moves
	// persist (dataGridSourceFollowApp, #1603).
	ConfigPageIdx int
	// Page numbers of a grid that pages by cursor. The grid counts the
	// steps and does not read the cursors: those belong to the source.
	// 0 is a page the grid is not sure of (#1578).
	requestPage  int  // page of CurrentCursor
	requestLimit int  // rows per page in the last request
	shownPage    int  // page of Rows; stays as it is while a page loads
	shownLimit   int  // rows per page in the request that brought Rows
	pageCount    int  // pages in all, 0 if the total is not known
	givesPrev    bool // the source has returned a PrevCursor before
	// shownStart is the position of the first row of Rows in a grid
	// that pages by position. OffsetStart is that of the page asked
	// for, which differs after a page failed to load. requestLimit
	// and shownLimit above count there too (#1604).
	shownStart int
	// source is the DataSource the rows come from. Another one starts
	// the grid over (dataGridSourceForget).
	source DataGridDataSource
	// The page and the cursor the app knows: the last it gave, or the
	// last the grid told it (#1603, dataGridSourceFollowApp).
	knownCursor string
	knownPage   int
	// cursorSeen says ConfigCursor holds a Cfg.Cursor the grid has
	// seen. A new grid has seen none, so it opens at Cfg.Cursor.
	cursorSeen bool
}
