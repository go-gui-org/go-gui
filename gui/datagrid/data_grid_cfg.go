package datagrid

import (
	"time"

	gg "github.com/go-gui-org/go-gui/gui"
)

// GridAggregateCfg configures an aggregate operation.
// exportaudit:keep — caller-facing config (issue #372)
type GridAggregateCfg struct {
	ColID string
	Label string
	Op    GridAggregateOp
}

// gridCsvData holds parsed CSV data.
type gridCsvData struct {
	Columns []GridColumnCfg
	Rows    []GridRow
}

// gridExportCfg configures export behavior.
type gridExportCfg struct {
	SanitizeSpreadsheetFormulas bool
	XLSXAutoType                bool
}

// GridCellFormat describes conditional cell formatting.
// exportaudit:keep — caller-facing config (issue #372)
type GridCellFormat struct {
	HasBGColor   bool
	BGColor      gg.Color
	HasTextColor bool
	TextColor    gg.Color
}

// dataGridDisplayRow is a flat display entry (data, group
// header, or detail expansion).
type dataGridDisplayRow struct {
	GroupColID    string
	GroupValue    string
	GroupColTitle string
	AggregateText string
	DataRowIdx    int
	GroupDepth    int
	GroupCount    int
	Kind          dataGridDisplayRowKind
}

// DataGridCfg configures a data grid widget.
//
//nolint:revive // DataGrid prefix intentional
type DataGridCfg struct {
	// TextStyle styles body cell text. Unset takes the theme's grid
	// text style.
	TextStyle gg.TextStyle
	// TextStyleHeader styles header and group-header text. Unset
	// takes the theme's.
	TextStyleHeader gg.TextStyle
	// TextStyleFilter styles the filter-row inputs' text. Unset
	// takes the theme's.
	TextStyleFilter gg.TextStyle
	// Selection is the controlled selection state. The grid reads
	// it and reports every change through OnSelectionChange; store
	// that value and pass it back here, or the next frame resets
	// the selection.
	Selection GridSelection
	// DataSource fetches rows, filters, sorts and pages off the
	// grid (see DataGridDataSource). It takes precedence over
	// RowsData and Rows. Query, PageIndex, Cursor and
	// PaginationKind drive its requests. Another source starts the
	// grid over on its first page. Keep it as a pointer: Go cannot
	// compare a struct that holds a function or a map, and the grid
	// then does not notice another one (#1604).
	DataSource DataGridDataSource
	// RowCount is the total row count for the pager of a grid with
	// Rows, when the app holds only some of them. Nil counts the Rows.
	// A grid with a DataSource ignores it: the source reports its
	// total in GridDataResult.RowCount (#1617).
	RowCount *int
	// Tri-state flags: nil takes the documented default, so a zero
	// DataGridCfg is usable. Pointer (not Opt) is the long-standing
	// grid spelling; changing it would break every caller.
	// Defaults: AllowCreate/AllowDelete/MultiSort/MultiSelect/
	// RangeSelect/ShowHeader/ShowGroupCounts/FreezeHeader all true.
	// exportaudit:keep — caller-facing config (issue #372)
	AllowCreate *bool
	// AllowDelete enables the toolbar delete button. Unset is true.
	// exportaudit:keep — caller-facing config (issue #372)
	AllowDelete *bool
	// MultiSort lets several sort columns stack (shift-click adds).
	// Unset is true.
	// exportaudit:keep — caller-facing config (issue #372)
	MultiSort *bool
	// MultiSelect lets several rows be selected at once (ctrl/cmd-
	// click toggles, shift-click extends). Unset is true.
	MultiSelect *bool
	// RangeSelect lets a drag in the row gutter select a range of
	// rows. Unset is true; irrelevant when MultiSelect is false.
	// exportaudit:keep — caller-facing config (issue #372)
	RangeSelect *bool
	// ShowHeader shows the column header row. Unset is true.
	// exportaudit:keep — caller-facing config (issue #372)
	ShowHeader *bool
	// ShowPager shows the page bar under the rows: the page buttons,
	// the rows shown and Jump, and with a DataSource its load state
	// and Retry. Unset is true. A hidden bar leaves paging on: the
	// page keys, PageIndex and Cursor still move the grid. An app
	// that hides it shows its own buttons, reads the load state
	// with GetSourceStats and retries with RetrySource (#1603).
	ShowPager *bool
	// ShowGroupCounts shows the row count in group headers. Unset
	// is true; only visible while GroupBy groups the rows.
	// exportaudit:keep — caller-facing config (issue #372)
	ShowGroupCounts *bool
	// FreezeHeader keeps the header and the filter row in place while
	// the rows scroll. Unset is true; point it at false to let them
	// scroll away with the rows (issue #1451).
	FreezeHeader *bool
	// HiddenColumnIDs lists the columns hidden at start, by column
	// ID. The column chooser reports later changes through
	// OnHiddenColumnsChange.
	// exportaudit:keep — caller-facing config (issue #372)
	HiddenColumnIDs map[string]bool
	// DetailExpandedRowIDs lists the rows whose detail row starts
	// expanded, by row ID. Needs DetailRowView.
	// exportaudit:keep — caller-facing config (issue #372)
	DetailExpandedRowIDs map[string]bool
	// OnQueryChange runs when the quick filter, a column filter or
	// the sort changes. It receives the full new GridQueryState:
	// store it and pass it back as Query. A data source refetches
	// from the new query.
	OnQueryChange func(GridQueryState, gg.EventCtx)
	// OnSelectionChange runs when the selection changes. It
	// receives the new GridSelection: store it and pass it back as
	// Selection.
	OnSelectionChange func(GridSelection, gg.EventCtx)
	// OnColumnOrderChange runs after the user reorders columns. It
	// receives every column ID in the new display order.
	// exportaudit:keep — caller-facing config (issue #372)
	OnColumnOrderChange func([]string, gg.EventCtx)
	// OnColumnPinChange runs when the user pins or unpins a column.
	// It receives the column ID and its new pin state.
	// exportaudit:keep — caller-facing config (issue #372)
	OnColumnPinChange func(string, GridColumnPin, gg.EventCtx)
	// OnHiddenColumnsChange runs when the column chooser hides or
	// shows a column. It receives the full hidden set, by column ID.
	// exportaudit:keep — caller-facing config (issue #372)
	OnHiddenColumnsChange func(map[string]bool, gg.EventCtx)
	// OnPageChange runs when paging moves to another page (pager
	// buttons, PageUp/PageDown keys, CRUD add/delete). It receives
	// the new 0-based page index: pass it back as PageIndex. With
	// Rows the page stays until you do. A data source grid that
	// pages by position moves itself and reports the move, also after
	// Jump, a search or another source (#1603). One that pages by
	// cursor calls OnCursorChange instead.
	// exportaudit:keep — caller-facing config (issue #372)
	OnPageChange func(int, gg.EventCtx)
	// OnCursorChange runs when a data source grid that pages by
	// cursor moves to another page. It receives the cursor of that
	// page, "" for the first one: pass it back as Cursor (#1603).
	OnCursorChange func(string, gg.EventCtx)
	// OnDetailExpandedChange runs when detail rows expand or
	// collapse. It receives the full expanded set, by row ID.
	// exportaudit:keep — caller-facing config (issue #372)
	OnDetailExpandedChange func(map[string]bool, gg.EventCtx)
	// OnCellEdit runs after a committed cell edit (Enter or blur).
	// GridCellEdit carries RowID, ColID, the new Value and RowIdx
	// (the row's index in Rows). An Escape-cancelled edit does not
	// run it. With the CRUD toolbar, the edit also enters the
	// toolbar's working copy; see OnRowsChange.
	OnCellEdit func(GridCellEdit, gg.EventCtx)
	// OnRowsChange runs after a CRUD save commits an add, edit or
	// delete from the toolbar. It receives the full updated row
	// set: store it as Rows, or the grid goes back to the old Rows.
	// A grid with a DataSource has the rows in its source already.
	// A failed save runs OnCRUDError instead; Cancel runs neither.
	// GetCRUDStats tells at any time what is not saved (#1629).
	// exportaudit:keep — caller-facing config (issue #372)
	OnRowsChange func([]GridRow, gg.EventCtx)
	// OnCRUDError runs once when a CRUD save fails. It receives the
	// error message. The event context has a nil Layout. To show the
	// message until Cancel, the next change or a save, read
	// GetCRUDStats(...).SaveError instead of keeping a copy (#1629).
	OnCRUDError func(string, gg.EventCtx)
	// OnLoadError runs when a page of the DataSource fails to load,
	// once for each failed fetch: a retry that fails again with the
	// same text runs it again. A fetch the grid cancelled, or one a
	// newer fetch replaced, does not run it. It receives the error
	// text, which may name tables or servers: fit for a log, not for
	// the screen. The event context has a nil Layout. A callback that
	// calls RetrySource asks again after each failure, without end
	// (#1619).
	OnLoadError func(string, gg.EventCtx)
	// CellFormat decides a cell's background and text colors. It
	// receives the row, the column index, the column's config, the
	// stored cell value and the window. Return a zero
	// GridCellFormat for the theme default. A style it returns is
	// not measured when the grid fits the row height.
	// exportaudit:keep — caller-facing config (issue #372)
	CellFormat func(GridRow, int, GridColumnCfg, string, *gg.Window) GridCellFormat
	// DetailRowView builds the content of an expanded detail row. The
	// row takes the height of that view, and RowHeight at least. To
	// set a height, give the view a fixed Height.
	// exportaudit:keep — caller-facing config (issue #372)
	DetailRowView func(GridRow, *gg.Window) gg.View
	// OnCopyRows runs on the copy chord with the selected rows.
	// Return (text, true) to copy text. Return (_, false) to copy
	// the selected rows as tab-separated values in column order.
	// Empty text leaves the chord unconsumed.
	// exportaudit:keep — caller-facing config (issue #372)
	OnCopyRows func([]GridRow, gg.EventCtx) (string, bool)
	// OnRowActivate runs on Enter over the active row, when no cell
	// edit is open. It receives that row. Without it, Enter is not
	// the grid's.
	// exportaudit:keep — caller-facing config (issue #372)
	OnRowActivate func(GridRow, gg.EventCtx)
	// Query is the active query state: quick filter, sorts and
	// column filters. It is controlled like Selection: OnQueryChange
	// reports changes, and the next frame reads what you pass back.
	// A data source fetches by it.
	Query GridQueryState
	ID    string `gui:"required"`
	// Cursor is the initial cursor for cursor-based paging of a
	// data source. Changing it resets pagination to that cursor. The
	// cursor the grid reported to OnCursorChange, passed back, is no
	// change (#1603).
	Cursor string
	// LoadError is the error text the grid shows in its load-error
	// band, with a retry button. A data source replaces it with
	// its own fetch state.
	// exportaudit:keep — caller-facing config (issue #372)
	LoadError string
	// QuickFilterPlaceholder is the quick-filter input's
	// placeholder text. Empty takes the theme's.
	// exportaudit:keep — caller-facing config (issue #372)
	QuickFilterPlaceholder string
	gg.A11YCfg
	// Columns defines the columns in definition order. With
	// RowsData and no Columns, the grid generates them from the
	// first row's sorted keys (see RowsData).
	Columns []GridColumnCfg
	// ColumnOrder gives the initial display order by column ID.
	// Empty keeps Columns order. A user reorder reports through
	// OnColumnOrderChange; pass that order back here to keep it.
	// exportaudit:keep — caller-facing config (issue #372)
	ColumnOrder []string
	// GroupBy lists the column IDs the rows group by, outermost
	// first. Group headers (and their aggregates) appear between
	// the groups.
	// exportaudit:keep — caller-facing config (issue #372)
	GroupBy []string
	// Aggregates defines the aggregate values shown for groups
	// (count, sum, average, min, max over a column).
	// exportaudit:keep — caller-facing config (issue #372)
	Aggregates []GridAggregateCfg
	// RowsData is a convenience field for key-value row data.
	// Map keys must match Column IDs. When set, RowsData takes
	// precedence over Rows. If Columns is empty, column
	// definitions are auto-generated from sorted keys of the
	// first map entry (default width 150px).
	// exportaudit:keep — caller-facing config (issue #372)
	RowsData []map[string]string
	Rows     []GridRow
	// FrozenTopRowIDs lists rows held in a frozen band above the
	// scrolling body, in row order. IDs with no matching row are
	// ignored.
	// exportaudit:keep — caller-facing config (issue #372)
	FrozenTopRowIDs []string
	// PageLimit is the fetch size of a data source's page request.
	// 0 falls back to PageSize, then to the default (100). On a
	// Rows grid it does nothing; PageSize pages Rows.
	PageLimit int
	// PageSize pages a Rows grid: rows per page. 0 shows all rows
	// on one page. On a data source grid the source pages instead;
	// PageSize only sizes the fetch when PageLimit is 0.
	// exportaudit:keep — caller-facing config (issue #372)
	PageSize int
	// PageIndex is the current page, 0-based. Controlled like
	// Selection: paging reports through OnPageChange, and the next
	// frame reads what you pass back. A data source grid starts
	// its first fetch at PageIndex, counts it in pages of PageLimit
	// (else PageSize), and goes to a page when PageIndex changes;
	// the page it reported, passed back, is no change (#1603).
	// exportaudit:keep — caller-facing config (issue #372)
	PageIndex int
	// QuickFilterDebounce delays the quick filter query commit.
	// Defaults to 200ms on grids with a DataSource, 0 (immediate)
	// otherwise; negative opts a sourced grid out of debouncing.
	// exportaudit:keep — caller-facing config (issue #372)
	QuickFilterDebounce time.Duration
	// PaddingCell pads body cells. Unset takes the theme's grid
	// cell padding.
	PaddingCell gg.Padding
	// PaddingHeader pads the header cells. On a side where a column
	// resize handle sits, the label keeps at least 4 px from the
	// border, also with less padding: the handle takes that room
	// (#1474).
	PaddingHeader gg.Padding
	// PaddingFilter pads the filter-row inputs. Unset takes the
	// theme's.
	PaddingFilter gg.Padding
	Radius        gg.Radius
	SizeBorder    gg.Border
	// SizeBorderFilter is the border of each input in the filter row.
	// Unset takes the theme's, the border of its other inputs;
	// gg.NoBorder shows the inputs as plain cells (issue #1451).
	SizeBorderFilter gg.Border
	// RowHeight and HeaderHeight are the heights of a row and of the
	// header: unset 30 and 34 px. Either grows, in whole pixels, when
	// it is too short for one line of its text with its padding and the
	// border: TextStyle with PaddingCell for a row, TextStyleHeader with
	// PaddingHeader for a shown header. A row also fits a line of a
	// shown column's own TextStyle; with GroupBy a line of
	// TextStyleHeader, which group rows show; and with the row delete
	// button (ShowCRUDToolbar, AllowDelete) a line of TextStyleFilter,
	// which its × shows. A style CellFormat returns is not measured.
	// The filter row takes the header's height, so
	// with ShowFilterRow the header also fits a line of TextStyleFilter
	// with PaddingFilter and the input's border. A height the app sets
	// is a minimum in the same way (issue #1456).
	// The toolbar and the pager grow to hold their controls. The toolbar
	// counts the theme's base border for them and, with ShowQuickFilter,
	// the border of ThemeCfg.Input: with thicker borders in
	// ThemeCfg.Button, set a HeaderHeight that fits them (issue #1507).
	// exportaudit:keep — caller-facing config (issue #372)
	RowHeight       float32
	HeaderHeight    float32
	Width           float32
	Height          float32
	MinWidth        float32
	MaxWidth        float32
	MinHeight       float32
	MaxHeight       float32
	ColorBackground gg.Color
	// ColorsHeader themes the header cells: Base is the cell fill,
	// Hover tints the sort, reorder, pin and pager buttons.
	// The grid reads no other slot. There is no flat shorthand;
	// spell the set (issue #720).
	// exportaudit:keep — caller-facing config (issue #372)
	ColorsHeader     gg.ColorSet
	ColorFilter      gg.Color
	ColorQuickFilter gg.Color
	// ColorsRow themes the body rows: Hover is the row hover fill,
	// Selected the tint behind a selected row and Border the shared
	// grid border. The theme's Selected is the subtle wash, never the
	// full accent slab; focus is the ring, not a second fill
	// (visual-refresh §4.3). A selected row's hover is derived from
	// Selected by ColorSet.Pick (#741). The grid reads no other slot:
	// the resting fill is transparent or ColorRowAlt. There is no flat
	// shorthand; spell the set (issue #720).
	// exportaudit:keep — caller-facing config (issue #372)
	ColorsRow   gg.ColorSet
	ColorRowAlt gg.Color
	// ColorsResize themes the column-resize handles: Base is the
	// resting handle, Click the active drag. The grid reads no
	// other slot. There is no flat shorthand; spell the set
	// (issue #720). The theme leaves both transparent, so only the
	// cursor shows the handle; set them for a visible strip. It
	// paints on the column's side of its end border, while the
	// pointer is on the handle or the column is being resized (#1474).
	// exportaudit:keep — caller-facing config (issue #372)
	ColorsResize gg.ColorSet
	Sizing       gg.Sizing
	// PaginationKind selects how a data source pages: none (one
	// fetch), cursor-based, or offset-based. Zero is none.
	PaginationKind GridPaginationKind
	// Loading shows the loading band. A data source grid sets it
	// from its fetch state; setting it here has no effect there.
	Loading bool
	// ShowCRUDToolbar shows the toolbar with its add and delete
	// buttons. The buttons also need AllowCreate and AllowDelete.
	ShowCRUDToolbar bool
	// ShowFilterRow shows the per-column filter inputs under the
	// header.
	ShowFilterRow bool
	// ShowQuickFilter shows the quick-filter input above the grid.
	ShowQuickFilter bool
	// ShowColumnChooser shows the button that toggles column
	// visibility.
	ShowColumnChooser bool
	// ColumnChooserMaxHeight is the tallest the column chooser popup
	// grows; past it the popup scrolls. 0 takes 320 (issue #1451).
	ColumnChooserMaxHeight float32
	// Scrollbar selects when the body scrollbars appear.
	Scrollbar gg.ScrollbarOverflow
	Disabled  bool
	Invisible bool
	// FocusDisabled opts out of the default-on focus. Focus also
	// requires a non-empty ID; without one the grid is inert.
	FocusDisabled bool

	// Sound overrides the theme's cue for every control the grid
	// builds. Row activation, the toolbar and the pager take the
	// click role; sorting, pinning and reordering a column take the
	// selection role. SoundNone (the zero value) takes the theme's
	// cue for whichever applies, which is itself silent unless the
	// app opted in (issue #446).
	// exportaudit:keep — caller-facing config (issue #467)
	Sound gg.SoundCue

	// SoundDisabled suppresses every grid control's sound regardless
	// of the theme and of Sound above.
	// exportaudit:keep — caller-facing config (issue #467)
	SoundDisabled bool

	// sounds is Sound/SoundDisabled resolved against the theme once
	// per generate, in applyDataGridDefaults. datagrid is outside
	// gui/, so it cannot read the package-global guiTheme the way a
	// gui/ factory does; resolving per control would mean one
	// CurrentTheme() call per row (issue #467).
	sounds dataGridSounds

	// blocked is what the user cannot change, computed once per frame.
	blocked dataGridBlocked

	// pins is the pinned columns, computed once per frame.
	pins dataGridPins

	// textDir is the grid's direction from the generation scope
	// (gg.Window.TextDir), resolved once per frame in
	// dataGridResolveInputCfg. A TextDir set on a container around the
	// grid swaps its arrows (#1515). Auto (a cfg that never went through
	// resolve, as in a unit test) means the locale's direction.
	textDir gg.TextDirection

	// filterFit is what the filter row's inputs give up to keep their
	// text in a short row, computed once per frame.
	filterFit dataGridFilterFit

	// toolbarMin, pagerMin and statusMin are the heights a toolbar
	// line, the pager and a source grid's loading or error band need
	// for their content; placeholderAlpha is the theme's placeholder
	// alpha. dataGridFitHeights works them out once per frame.
	toolbarMin       float32
	pagerMin         float32
	statusMin        float32
	placeholderAlpha uint8

	// flexBase is the width of a row before flex columns take their
	// share, or 0 in a grid with no flex column. The body and the frozen
	// bands give it to a parent of Fit width (dataGridFitWidth).
	flexBase float32

	// dateFormat is the locale's short date when a column is a date
	// column, else "". Cells and group headers show dates in it (#1522).
	dateFormat string
}
