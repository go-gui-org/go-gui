package datagrid

import (
	"strconv"
	"time"

	gg "github.com/go-gui-org/go-gui/gui"
)

// Data grid constants.
const (
	dataGridVirtualBufferRows    = 2
	dataGridResizeZone           = float32(4) // each side of a column border
	dataGridAutofitPadding       = float32(18)
	dataGridAutofitMaxRows       = 1000
	dataGridHeaderControlWidth   = float32(12)
	dataGridHeaderReorderSpacing = float32(1)
	dataGridHeaderLabelMinWidth  = float32(24)
	dataGridGroupIndentStep      = float32(14)
	dataGridDetailIndentGap      = float32(4)
	dataGridRecordSep            = "\x1e"
	dataGridUnitSep              = "\x1f"
	dataGridGroupSep             = "\x1d"
	dataGridDefaultRowHeight     = float32(30)
	dataGridDefaultHeaderHeight  = float32(34)
	dataGridMaxAutoColumns       = 1_000 // safety cap for auto-gen columns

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
	s := gg.CurrentDataGridStyle()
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
	showPager := boolDefault(resolvedCfg.ShowPager, true)
	pagerEnabled := showPager && dataGridPagerEnabled(&resolvedCfg, pageCount)
	sourcePagerEnabled := showPager && hasSource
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

	gridID := resolvedCfg.ID
	return gg.Column(gg.ContainerCfg{
		ID:        resolvedCfg.ID,
		Focusable: !resolvedCfg.FocusDisabled,
		A11YRole:  gg.AccessRoleGrid,
		A11YCfg:   resolvedCfg.A11YCfg,
		OnKeyDown: dataGridMakeOnKeydown(&resolvedCfg, columns, geom,
			staticTop, gridHeight, scrollID, pageIndices, frozenTopIDs, presentation.DataToDisplay),
		OnChar: dataGridMakeOnChar(&resolvedCfg, columns),
		// A press that no child takes hit the background or a band row,
		// which are no double-click targets. Not consumed, so it goes on as
		// it did.
		OnClick:     func(ctx gg.EventCtx) { dataGridForgetClicks(gridID, ctx.Window) },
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
