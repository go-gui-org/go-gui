package datagrid

import (
	"strconv"
	"time"

	gg "github.com/go-gui-org/go-gui/gui"
)

// Data grid constants.
const (
	dataGridVirtualBufferRows       = 2
	dataGridResizeDoubleClickFrames = uint64(24) // ~400ms at 60fps
	dataGridEditDoubleClickFrames   = uint64(36) // ~600ms at 60fps
	dataGridResizeZone              = float32(4) // each side of a column border
	dataGridAutofitPadding          = float32(18)
	dataGridAutofitMaxRows          = 1000
	dataGridHeaderControlWidth      = float32(12)
	dataGridHeaderReorderSpacing    = float32(1)
	dataGridHeaderLabelMinWidth     = float32(24)
	dataGridGroupIndentStep         = float32(14)
	dataGridDetailIndentGap         = float32(4)
	dataGridRecordSep               = "\x1e"
	dataGridUnitSep                 = "\x1f"
	dataGridGroupSep                = "\x1d"
	dataGridDefaultRowHeight        = float32(30)
	dataGridDefaultHeaderHeight     = float32(34)
	dataGridMaxAutoColumns          = 1_000 // safety cap for auto-gen columns

	// maxDataConvLen caps convenience-field slice conversions
	// (RowsData→Rows, Items→Options, RawData→Data, ItemPaths→Nodes)
	// to prevent OOM from unbounded inputs.
	maxDataConvLen           = 100_000
	dataGridDefaultPageLimit = 100
	dataGridJumpInputWidth   = float32(68)
)

// dataGridColumnsFromMap builds column definitions from the keys
// of the first RowsData entry. Keys are sorted for deterministic
// output; capped at dataGridMaxAutoColumns.
func dataGridColumnsFromMap(row map[string]string) []GridColumnCfg {
	keys := sortedMapKeys(row)
	if len(keys) > dataGridMaxAutoColumns {
		keys = keys[:dataGridMaxAutoColumns]
	}
	cols := make([]GridColumnCfg, len(keys))
	for i, k := range keys {
		cols[i] = GridColumnCfg{
			ID:       k,
			Title:    k,
			Sortable: true,
		}
	}
	return cols
}

// GridColumnPin specifies column pinning position. A pinned column stays
// in place while the others scroll sideways. Left is the start of a row
// and Right its end, so under RTL they are the other way around.
// exportaudit:keep — caller-facing config (issue #372)
type GridColumnPin uint8

// GridColumnPin values.
const (
	// exportaudit:keep — caller-facing config (issue #372)
	GridColumnPinNone GridColumnPin = iota
	// exportaudit:keep — caller-facing config (issue #372)
	GridColumnPinLeft
	// exportaudit:keep — caller-facing config (issue #372)
	GridColumnPinRight
)

// dataGridDisplayRowKind classifies display rows.
type dataGridDisplayRowKind uint8

const (
	dataGridDisplayRowData dataGridDisplayRowKind = iota
	dataGridDisplayRowGroupHeader
	dataGridDisplayRowDetail
)

// dataGridMaxFlex is the largest GridColumnCfg.Flex. A larger weight
// changes no share a user can see.
const dataGridMaxFlex = float32(1e6)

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
	// RowCount is the total row count for the pager, for a source
	// that does not report one. Nil means unknown; a count the
	// source reports wins over this one.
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
	// the new 0-based page index: pass it back as PageIndex.
	// exportaudit:keep — caller-facing config (issue #372)
	OnPageChange func(int, gg.EventCtx)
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
	// set: store it as Rows. A failed save runs OnCRUDError
	// instead; a cancelled save runs neither.
	// exportaudit:keep — caller-facing config (issue #372)
	OnRowsChange func([]GridRow, gg.EventCtx)
	// OnCRUDError runs when a CRUD save fails. It receives the
	// error message. The event context has a nil Layout.
	OnCRUDError func(string, gg.EventCtx)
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
	// data source. Changing it resets pagination to that cursor.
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
	// its first fetch at PageIndex.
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
	// counts the theme's base border for them: with input or button
	// borders a theme patch makes thicker, set a HeaderHeight that fits
	// them (issue #1507).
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

// dataGridSounds holds the grid's cues after resolution. Two
// interaction roles — a control either activates (click) or picks one
// of several (selection) — plus the error role a failed CRUD save
// emits, which has no control of its own (issue #469).
type dataGridSounds struct {
	click     gg.SoundCue
	selection gg.SoundCue
	err       gg.SoundCue
}

// rtl reports whether the grid lays out right to left: the direction
// resolved from the generation scope, else the locale's.
func (cfg *DataGridCfg) rtl() bool {
	if cfg.textDir != gg.TextDirAuto {
		return cfg.textDir == gg.TextDirRTL
	}
	return (*gg.Window)(nil).TextDir() == gg.TextDirRTL
}

// applyDataGridDefaults fills zero-valued fields with theme
// defaults and sensible fallbacks.
func applyDataGridDefaults(cfg *DataGridCfg) {
	s := gg.DefaultDataGridStyle
	// One theme read for the whole grid. Every control downstream
	// takes its cue from this struct rather than resolving its own.
	sounds := gg.CurrentTheme().Sounds
	cfg.sounds = dataGridSounds{
		click: gg.ResolveSoundCue(
			sounds.Click, cfg.Sound, cfg.SoundDisabled),
		selection: gg.ResolveSoundCue(
			sounds.Selection, cfg.Sound, cfg.SoundDisabled),
		// cfg.Sound names an activation, never a refusal, so the error
		// role takes the theme's cue alone — the same rule gui's
		// resolveSoundCues keeps for its reject cue (issue #469).
		err: gg.ResolveSoundCue(
			sounds.Error, gg.SoundNone, cfg.SoundDisabled),
	}
	cfg.Sizing = cfg.Sizing.Or(gg.FillFill)
	if cfg.RowHeight == 0 {
		cfg.RowHeight = dataGridDefaultRowHeight
	}
	if cfg.HeaderHeight == 0 {
		cfg.HeaderHeight = dataGridDefaultHeaderHeight
	}
	if cfg.ColumnChooserMaxHeight <= 0 {
		cfg.ColumnChooserMaxHeight = dataGridDefaultColumnChooserMaxHeight
	}
	// PageLimit stays 0 when unset: dataGridPageLimit falls back to
	// PageSize, then to dataGridDefaultPageLimit. A default written
	// here would hide PageSize from a source grid's fetch size.
	// Debounce only pays off when filtering triggers async fetches;
	// on in-memory grids it just delays the query round-trip. A
	// negative value opts a sourced grid out of debouncing (the
	// handler treats <= 0 as immediate).
	if cfg.QuickFilterDebounce == 0 && dataGridHasSource(cfg) {
		cfg.QuickFilterDebounce = 200 * time.Millisecond
	}
	if !cfg.ColorBackground.IsSet() {
		cfg.ColorBackground = s.ColorBackground
	}
	cfg.ColorsHeader = cfg.ColorsHeader.Resolved(s.ColorsHeader)
	if !cfg.ColorFilter.IsSet() {
		cfg.ColorFilter = s.ColorFilter
	}
	if !cfg.ColorQuickFilter.IsSet() {
		cfg.ColorQuickFilter = s.ColorQuickFilter
	}
	if !cfg.ColorRowAlt.IsSet() {
		cfg.ColorRowAlt = s.ColorRowAlt
	}
	cfg.ColorsRow = cfg.ColorsRow.Resolved(s.ColorsRow)
	cfg.ColorsResize = cfg.ColorsResize.Resolved(s.ColorsResize)
	if !cfg.PaddingCell.IsSet() {
		cfg.PaddingCell = s.PaddingCell
	}
	if !cfg.PaddingHeader.IsSet() {
		cfg.PaddingHeader = s.PaddingHeader
	}
	if cfg.TextStyle == (gg.TextStyle{}) {
		cfg.TextStyle = s.TextStyle
	}
	if cfg.TextStyleHeader == (gg.TextStyle{}) {
		cfg.TextStyleHeader = s.TextStyleHeader
	}
	if cfg.TextStyleFilter == (gg.TextStyle{}) {
		cfg.TextStyleFilter = s.TextStyleFilter
	}
	if !cfg.PaddingFilter.IsSet() {
		cfg.PaddingFilter = s.PaddingFilter
	}
	if !cfg.Radius.IsSet() {
		cfg.Radius = gg.RadiusPx(s.Radius)
	}
	if !cfg.SizeBorder.IsSet() {
		cfg.SizeBorder = gg.BorderPx(s.SizeBorder)
	}
	if !cfg.SizeBorderFilter.IsSet() {
		cfg.SizeBorderFilter = gg.BorderPx(s.SizeBorderFilter)
	}
	// Columns get no defaults here: the slice shares its array with
	// the app's, so a value written here would show up in the app's
	// columns. Each default applies where the grid reads the field
	// (dataGridInitialWidth, dataGridClampWidth, dataGridFlexWeight,
	// the checkbox editor; #1480).
}

// dataGridView defers the grid build to layout generation.
//
// It is load-bearing rather than a style choice. dataGridBuild resolves
// cfg.ID with (*gg.Window).EffID and derives every state key, every
// child ID and the header reverse-parse prefix from the result, and the
// generation-time ID scope is only live while the framework descends
// the View tree. A build at New time would resolve against an empty
// scope, so two grids sharing a cfg.ID under different panels would
// share one set of column widths, presentation cache, CRUD working copy
// and data-source state. See issue #519.
type dataGridView struct {
	cfg DataGridCfg
}

// GenerateLayout builds the grid under the scope of the panel it sits
// in, then hands the assembled View back to the framework.
func (v *dataGridView) GenerateLayout(w *gg.Window) gg.Layout {
	return gg.GenerateViewLayout(dataGridBuild(w, v.cfg), w)
}

// New creates a controlled, virtualized data grid view.
//
// The grid's identity is its effective ID: the leaf joined to the IDs
// of its ID-bearing ancestors. Every ID the grid publishes is built
// from that, so a grid with ID "catalog" inside a panel with ID
// "detail" answers to "detail:catalog" and its rows to
// "detail:catalog:row:<key>". Public APIs that name a grid or one of
// its parts — gg.SetFocus, gg.FindByID, [GetSourceStats] — take that
// form. Compose it with gg.ScopeID, never by hand.
func New(w *gg.Window, cfg DataGridCfg) gg.View {
	// Eager, so an empty ID fails at the call site rather than a frame
	// later with no clue which grid is at fault.
	gg.RequireID("DataGrid", cfg.ID)
	return &dataGridView{cfg: cfg}
}

// dataGridResolveInputCfg applies theme defaults, resolves the
// grid ID into its panel scope, and expands RowsData convenience
// input. Resolve happens once, here, before anything reads cfg.ID:
// everything below flows from this string — the state keys,
// focusID, scrollID, the child IDs and the header prefix that
// dataGridHeaderColIDFromLayoutID trims back off. Resolving in one
// place keeps the forward build and the reverse parse spelling the
// same name.
func dataGridResolveInputCfg(w *gg.Window, cfg DataGridCfg) DataGridCfg {
	applyDataGridDefaults(&cfg)
	cfg.textDir = w.TextDir()
	dataGridSnapBorder(&cfg, w.BackingScale)
	dataGridFitHeights(&cfg, w)
	cfg.dateFormat = dataGridDateFormat(cfg.Columns)
	cfg.ID = w.EffID(cfg.ID)
	if len(cfg.RowsData) > 0 && cfg.DataSource == nil {
		n := min(len(cfg.RowsData), maxDataConvLen)
		// Auto-generate columns from sorted keys of first row
		// when Columns is empty.
		if len(cfg.Columns) == 0 && len(cfg.RowsData[0]) > 0 {
			cfg.Columns = dataGridColumnsFromMap(cfg.RowsData[0])
		}
		cfg.Rows = make([]GridRow, n)
		for i := range n {
			cfg.Rows[i] = GridRow{ID: strconv.Itoa(i),
				Cells: cfg.RowsData[i]}
		}
	}
	return cfg
}

// dataGridResolveSourceCrud overlays the async source rows and the
// CRUD working copy onto the input config.
func dataGridResolveSourceCrud(w *gg.Window, cfg DataGridCfg) (DataGridCfg, dataGridSourceState, bool, GridDataCapabilities, dataGridCrudState, bool) {
	// Resolve data source and apply pending jump/selection.
	resolvedCfg, sourceState, hasSource, sourceCaps := dataGridResolveSourceCfg(cfg, w)
	if hasSource {
		dataGridSourceApplyPendingJumpSelection(&resolvedCfg, sourceState, w)
	}

	// Overlay CRUD working copy.
	var crudState dataGridCrudState
	crudEnabled := dataGridCrudEnabled(&resolvedCfg)
	if crudEnabled {
		var nextCrudState dataGridCrudState
		resolvedCfg, nextCrudState = dataGridCrudResolveCfg(resolvedCfg, w)
		crudState = nextCrudState
		if hasSource {
			dgSrc := gg.StateMap[string, dataGridSourceState](w, nsDgSource, capModerate)
			if latestState, ok := dgSrc.Get(resolvedCfg.ID); ok {
				sourceState = latestState
			}
		}
	}
	return resolvedCfg, sourceState, hasSource, sourceCaps, crudState, crudEnabled
}

// dataGridBuild assembles the grid. It runs at layout generation time,
// under the ID scope of the enclosing panel.
func dataGridBuild(w *gg.Window, cfg DataGridCfg) gg.View {
	cfg = dataGridResolveInputCfg(w, cfg)
	resolvedCfg, sourceState, hasSource, sourceCaps, crudState, crudEnabled :=
		dataGridResolveSourceCrud(w, cfg)

	// Interaction state.
	resolvedCfg.blocked = newDataGridBlocked(&resolvedCfg, hasSource, sourceCaps)
	// Without the row buttons when the source cannot delete: only new
	// rows could use them, and Delete drops those too.
	rowDeleteEnabled := crudEnabled && !resolvedCfg.blocked.delete && !resolvedCfg.blocked.deleteSaved
	focusID := dataGridFocusID(&resolvedCfg)
	scrollID := dataGridScrollID(&resolvedCfg)
	resizingColID := dataGridActiveResizeColID(resolvedCfg.ID, w)

	// Height/layout waterfall.
	rowHeight := dataGridRowHeight(&resolvedCfg, w)
	headerInScrollBody := boolDefault(resolvedCfg.ShowHeader, true) && !dataGridFreezeHeader(&resolvedCfg)
	staticTop := dataGridStaticTopHeight(&resolvedCfg, rowHeight, headerInScrollBody)
	toolbarLines := dataGridToolbarLines(w, &resolvedCfg, crudEnabled)
	pageStart, pageEnd, pageIndex, pageCount := dataGridPageBounds(len(resolvedCfg.Rows),
		resolvedCfg.PageSize, resolvedCfg.PageIndex)
	pageIndices := dataGridPageRowIndicesShared(pageStart, pageEnd, w)
	frozenTopIndices, bodyPageIndices := dataGridSplitFrozenTopIndices(&resolvedCfg, pageIndices)
	frozenTopIDs := dataGridFrozenTopIDSet(&resolvedCfg)
	pagerEnabled := dataGridPagerEnabled(&resolvedCfg, pageCount)
	sourcePagerEnabled := hasSource
	// gridHeight is the scroll body's viewport, not the whole grid:
	// keyboard scroll-into-view, jump scroll and virtualization all
	// measure against it. This figure comes from Height or MaxHeight.
	gridHeight := dataGridScrollViewportHeight(&resolvedCfg,
		pagerEnabled || sourcePagerEnabled, toolbarLines,
		dataGridFrozenTopDisplayRowCount(&resolvedCfg, frozenTopIndices), rowHeight)
	// Expanded detail rows can be taller than RowHeight. Their heights
	// come from the arranged layout of earlier frames.
	detailHeights := dataGridDetailHeights(&resolvedCfg, w)
	frozenExtra := dataGridFrozenTopExtra(&resolvedCfg, frozenTopIndices,
		detailHeights, rowHeight)
	// Keep one row at least: a viewport of 0 means "no fixed height"
	// and would turn virtualization off.
	if dataGridHeight(&resolvedCfg) > 0 {
		gridHeight = f32Max(rowHeight, gridHeight-frozenExtra)
	}
	// The arranged body of the last frame replaces that figure.
	gridHeight, bodyAmend := dataGridViewport(w, &resolvedCfg, gridHeight, rowHeight)
	virtualize := gridHeight > 0 && len(resolvedCfg.Rows) > 0
	scrollY := float32(0)
	if virtualize {
		if v, ok := w.ScrollY().Get(scrollID); ok {
			scrollY = -v
		}
	}

	// Build columns and presentation.
	columns := dataGridEffectiveColumns(resolvedCfg.Columns, resolvedCfg.ColumnOrder,
		resolvedCfg.HiddenColumnIDs)
	presentation := dataGridCachedPresentation(&resolvedCfg, columns, bodyPageIndices, w)
	geom := newDataGridRowGeom(&resolvedCfg, presentation, detailHeights, rowHeight)
	dataGridRegisterHeights(w, scrollID, len(presentation.Rows), geom, staticTop)
	// Source grids use the same slot: dataGridSourceApplyPendingJumpSelection
	// sets it to the jump target's index within the fetched page.
	dataGridApplyPendingLocalJumpScroll(&resolvedCfg, gridHeight, geom,
		staticTop, scrollID, presentation.DataToDisplay, w)

	// Clear stale editing state, and end the edit once the focus has
	// left the row's editors (#1489).
	editingRowID := dataGridEditingRowID(resolvedCfg.ID, w)
	if editingRowID != "" && (!dataGridHasRowID(resolvedCfg.Rows, editingRowID) ||
		dataGridEditFocusGone(resolvedCfg.ID, w)) {
		dataGridClearEditingRow(resolvedCfg.ID, w)
		editingRowID = ""
	}
	dataGridKeepEditStart(resolvedCfg.ID, resolvedCfg.Rows, editingRowID, crudEnabled, w)
	focusedColID := dataGridHeaderFocusedColID(&resolvedCfg, columns, w.FocusID())
	hoveredColID, handleColID := dataGridHoveredColID(w, resolvedCfg.ID, columns,
		focusedColID, resizingColID)

	// Column widths and header. Flex columns take the width the rows
	// leave free in the body (#1457); with pinned columns that is the
	// room past the pinned rows' extent.
	columnWidths := dataGridColumnWidths(resolvedCfg.ID, resolvedCfg.Columns, w)
	flexRoom, flexAmend := dataGridFlexRoom(w, &resolvedCfg, columns)
	resolvedCfg.pins = newDataGridPins(&resolvedCfg, columns, columnWidths, rowDeleteEnabled, scrollID, w)
	totalWidth := dataGridRowWidth(&resolvedCfg, columns, columnWidths, rowDeleteEnabled)
	if flexAmend != nil {
		resolvedCfg.flexBase = resolvedCfg.pins.rowMaxWidth(totalWidth)
	}
	if flexed, ok := dataGridFlexWidths(resolvedCfg.ID, columns, columnWidths,
		flexRoom-resolvedCfg.pins.rowMaxWidth(totalWidth), w); ok {
		columnWidths = flexed
		resolvedCfg.pins = newDataGridPins(&resolvedCfg, columns, columnWidths, rowDeleteEnabled, scrollID, w)
		totalWidth = dataGridRowWidth(&resolvedCfg, columns, columnWidths, rowDeleteEnabled)
	}
	dctx := dataGridCtx{
		cfg:          &resolvedCfg,
		columns:      columns,
		columnWidths: columnWidths,
		RowHeight:    rowHeight,
		focusID:      focusID,
		scrollID:     scrollID,
		editingRowID: editingRowID,
		w:            w,

		detailHeights: detailHeights,
		geom:          geom,
		frozenExtra:   frozenExtra,
	}
	dctx.rowClick = newDataGridRowClickCtx(dctx)
	resolvedCfg.filterFit = newDataGridFilterFit(&resolvedCfg, w)
	dctx.rowWidth = resolvedCfg.pins.rowMaxWidth(totalWidth)
	headerView := dataGridHeaderRow(&resolvedCfg, columns, columnWidths, focusID,
		hoveredColID, handleColID, resizingColID, focusedColID)
	headerHeight := dataGridHeaderHeight(&resolvedCfg)
	frozenTopViews, frozenTopDisplayRows := dataGridFrozenTopViews(dctx,
		frozenTopIndices, rowDeleteEnabled)

	// Visible range for virtualization.
	firstVisible, lastVisible := 0, len(presentation.Rows)-1
	if virtualize {
		firstVisible, lastVisible = dataGridVisibleRangeForScroll(scrollY, gridHeight,
			geom, len(presentation.Rows), staticTop, dataGridVirtualBufferRows)
	}

	// Assemble scroll body rows.
	rows := dataGridScrollBodyRows(dctx, presentation,
		rowDeleteEnabled, headerInScrollBody, headerView,
		hasSource, virtualize,
		firstVisible, lastVisible)

	// Scrollable body.
	scrollbarCfg := gg.ScrollbarCfg{Overflow: resolvedCfg.Scrollbar}
	scrollBody := gg.Column(gg.ContainerCfg{
		ID:            scrollID,
		Scrollable:    true,
		ScrollbarCfgX: &scrollbarCfg,
		ScrollbarCfgY: &scrollbarCfg,
		Color:         resolvedCfg.ColorBackground,
		Padding:       dataGridBodyPadding(&resolvedCfg),
		SizeBorder:    gg.NoBorder, // the bands above have none either
		Spacing:       gg.SpacingPx(-dataGridRowOverlap(&resolvedCfg, rowHeight)),
		Sizing:        gg.FillFill,
		Content:       rows,
		AmendLayout:   dataGridJoinAmend(bodyAmend, flexAmend),
		FitWidth:      dataGridFitWidth(&resolvedCfg, dataGridBodyPadding(&resolvedCfg)),
		// 0 without pinned columns, which leaves the body as it is.
		ScrollExtentX:   resolvedCfg.pins.extent,
		ScrollExtentMin: resolvedCfg.pins.rowMin,
	})

	// Final assembly.
	content := dataGridFinalContent(dctx, scrollBody, headerView,
		headerHeight, totalWidth, gridHeight, staticTop,
		frozenTopViews, frozenTopDisplayRows, crudEnabled, toolbarLines, crudState,
		sourceCaps, hasSource, pagerEnabled, sourcePagerEnabled,
		pageIndex, pageCount, pageStart, pageEnd, presentation,
		sourceState)

	return gg.Column(gg.ContainerCfg{
		ID:        resolvedCfg.ID,
		Focusable: !resolvedCfg.FocusDisabled,
		A11YRole:  gg.AccessRoleGrid,
		A11YCfg:   resolvedCfg.A11YCfg,
		OnKeyDown: dataGridMakeOnKeydown(&resolvedCfg, columns, geom,
			staticTop, gridHeight, scrollID, pageIndices, frozenTopIDs, presentation.DataToDisplay),
		OnChar:      dataGridMakeOnChar(&resolvedCfg, columns),
		Color:       resolvedCfg.ColorBackground,
		ColorBorder: resolvedCfg.ColorsRow.Border,
		SizeBorder:  resolvedCfg.SizeBorder,
		Radius:      resolvedCfg.Radius,
		Padding:     gg.NoPadding,
		Spacing:     gg.NoSpacing,
		Disabled:    resolvedCfg.Disabled,
		Invisible:   resolvedCfg.Invisible,
		Sizing:      resolvedCfg.Sizing,
		Width:       resolvedCfg.Width,
		Height:      resolvedCfg.Height,
		MinWidth:    resolvedCfg.MinWidth,
		MaxWidth:    resolvedCfg.MaxWidth,
		MinHeight:   resolvedCfg.MinHeight,
		MaxHeight:   resolvedCfg.MaxHeight,
		Content:     content,
	})
}
