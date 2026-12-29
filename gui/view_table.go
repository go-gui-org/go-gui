package gui

import (
	"encoding/csv"
	"maps"
	"strings"
)

// TableBorderStyle controls which borders are drawn in a table.
type TableBorderStyle uint8

// TableBorderStyle constants.
const (
	TableBorderNone       TableBorderStyle = iota // no borders
	TableBorderAll                                // full grid
	TableBorderHorizontal                         // horizontal lines between rows
	TableBorderHeaderOnly                         // single line under header row
)

// TableRowCfg configures a table row.
type TableRowCfg struct {
	// OnClick runs when the row is clicked, before TableCfg.OnSelect.
	OnClick func(EventCtx)
	ID      string
	Cells   []TableCellCfg
}

// TableCellCfg configures a table cell.
type TableCellCfg struct {
	// Content replaces the text. It is not measured for the column
	// width: set Value too, or give the column a width through the
	// widest other cell. RichText wins over Content.
	Content View
	// HAlign overrides the cell's alignment. Unset takes AlignHead for a
	// header cell, else the column's entry in ColumnAlignments.
	HAlign *HorizontalAlign
	// TextStyle overrides the cell's text style. Unset takes
	// TextStyleHead for a header cell, else TextStyle.
	TextStyle *TextStyle
	// RichText replaces Value and Content with styled runs.
	RichText *RichText
	// OnClick runs when the cell is clicked. A cell with it shows a
	// pointing-hand cursor and the hover color.
	OnClick func(EventCtx)
	ID      string
	// Value is the cell text. It sets the column width.
	Value string
	// HeadCell marks a header cell: it takes TextStyleHead and AlignHead.
	// Use TH for a header cell and TD for a data cell.
	HeadCell bool
}

// TableCfg configures a table layout.
type TableCfg struct {
	// TextStyle styles the body cells. Zero takes the theme default.
	TextStyle TextStyle
	// TextStyleHead styles the header cells. Zero takes the theme default.
	TextStyleHead TextStyle
	// ColorRowAlt is the fill of every second row (the odd indices of
	// Data, so the first body row when Data[0] is the header). Nil leaves
	// the rows unfilled.
	ColorRowAlt *Color
	// AlignHead overrides the header alignment. Unset takes the
	// theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	AlignHead *HorizontalAlign
	// Selected holds the selected row indices, as indices of Data. The
	// app owns it: the table does not change it. Pass back what OnSelect
	// reports.
	Selected map[int]bool
	// OnSelect runs on a row click, and on Enter or Space with the
	// keyboard, with the new selection and the row index. The map is
	// new for each call, so keep it. A click on a selected row clears
	// it. Without MultiSelect a click selects that row alone; with it the
	// click toggles the row and keeps the others. Rows show the hover
	// cursor only when OnSelect is set.
	OnSelect func(map[int]bool, int, EventCtx)
	ID       string `gui:"auto"`
	A11YCfg
	// ColumnAlignments per-column horizontal alignment, in display
	// order. Shorter than the column count leaves the tail at the
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	ColumnAlignments []HorizontalAlign
	// ColumnFlex lets columns grow into the width the columns leave free
	// in the table, one weight per column in display order. Columns with
	// a weight above 0 share that width in proportion: a weight of 2
	// takes twice the share of 1. The measured width is the narrowest the
	// column gets, and the table scrolls sideways only when those do not
	// fit. A missing, negative or non-finite weight is 0. The table takes
	// its width from the last frame, so a resize settles one frame later.
	// A table of Fit width grows to its columns, so it shares only the
	// room MinWidth gives it. A table with no ID (only through
	// Window.Table) ignores it.
	// exportaudit:keep — caller-facing config (issue #1744)
	ColumnFlex []float32
	// RawData is a convenience field for CSV-style data. First row
	// is treated as the header. When set, RawData takes precedence
	// over Data.
	// exportaudit:keep — caller-facing config (issue #372)
	RawData [][]string
	// Data are the rows. Row 0 is the header when its cells are
	// HeadCell. Row indices in Selected and OnSelect are indices of Data,
	// so they count the header row.
	Data []TableRowCfg

	// CellPadding insets every cell. Unset takes the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	CellPadding Padding
	// ColumnWidthDefault is the fallback width for columns without
	// an explicit width. Zero takes the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	ColumnWidthDefault float32
	// ColumnWidthMin is the narrowest any column may size. Zero
	// takes the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	ColumnWidthMin float32
	// SizeBorder is the width of the lines BorderStyle draws. It has no
	// theme default: 0 draws nothing, so set it (1 is usual) when
	// BorderStyle is not TableBorderNone.
	SizeBorder float32 // ergonomics-audit:opt-plain — 0 = no borders, applied as-is; public API kept plain
	// SizeBorderHeader is the width of the line under the header row.
	// 0 uses SizeBorder.
	SizeBorderHeader float32 // ergonomics-audit:opt-plain — 0 = no header separator; public API kept plain

	// Width and Height fix the table's size. A Height or MaxHeight above
	// 0 turns on virtualization: only the rows in view are built.
	Width     float32
	Height    float32
	MinWidth  float32
	MaxWidth  float32
	MinHeight float32
	MaxHeight float32
	// ColorSelect is a deprecated alias for Colors.Selected: when
	// Colors.Selected is unset, a set ColorSelect becomes the
	// selected row fill. Prefer Colors.Selected directly.
	ColorSelect Color
	// Colors sets the per-state colors. Table has no base fill, so
	// Base is unused and Hover/Border are the live slots.
	Colors ColorSet

	// Focusable opts the table into the tab order. When set, focus
	// lands on the table itself and Up/Down/Home/End move an active
	// row — tinted with the hover color — which follows the mouse
	// click and drives selection when OnSelect is set (Shift extends
	// a range under MultiSelect). Enter/Space activate the active
	// row the way a click would. Opt-in, not default: a table is a
	// display surface until its rows are navigable.
	Focusable bool

	// Sound overrides the theme's selection cue for keyboard row
	// activation. SoundNone (the zero value) takes
	// Theme.Sounds.Selection, itself silent unless the app opted in.
	// exportaudit:keep — caller-facing config (issue #468)
	Sound SoundCue

	// SoundDisabled suppresses this table's sound regardless of the
	// theme and of Sound above.
	// exportaudit:keep — caller-facing config (issue #468)
	SoundDisabled bool

	// RowHeader adds a narrow selector cell in front of every row, as
	// in a WinForms DataGridView. A click on it selects the row; Ctrl
	// (Cmd on macOS) toggles the row and Shift selects a range under
	// MultiSelect. On a header row (every cell HeadCell) the cell is
	// the corner, and a click there selects every data row under
	// MultiSelect. The row that was clicked or moved to last shows a
	// marker. A focusable row header table also answers Shift+Space
	// (select the current row) and Escape (clear the selection). The
	// cell is not part of Data, so column widths and alignments do not
	// count it. Selection goes through Selected and OnSelect.
	// exportaudit:keep — caller-facing config (issue #1156)
	RowHeader bool

	// RowHeaderWidth is the row header cell width. Zero takes a
	// default that fits the marker glyph.
	// exportaudit:keep — caller-facing config (issue #1156)
	RowHeaderWidth float32

	// RowHeaderTextStyle styles the row header glyphs: the current-row
	// marker and the corner. Zero keeps the defaults: the marker takes
	// TextStyle and the corner takes TextStyleHead. Use it when
	// TextStyle is large to set the row height and the marker must stay
	// small. The cell centres the glyph vertically, so a smaller style
	// does not change the row height. A taller one makes every row
	// taller, and the virtualized row estimate counts it.
	// exportaudit:keep — caller-facing config (issue #1156)
	RowHeaderTextStyle TextStyle

	// RowHeaderMarker is the glyph the current row shows in its row
	// header cell. Empty takes "▶". A glyph wider than the default cell
	// needs a larger RowHeaderWidth.
	// exportaudit:keep — caller-facing config (issue #1156)
	RowHeaderMarker string

	// CurrentRow, when set, is the cfg.Data index that shows the row
	// header marker. It wins over the row a click or arrow key went to
	// last, so an app whose keyboard navigation lives outside the table
	// can move the marker. -1, or an index outside Data, shows no
	// marker. Unset keeps the table's own current row. It moves only
	// the marker: a focusable table's active row and arrow-key position
	// stay its own.
	// exportaudit:keep — caller-facing config (issue #1156)
	CurrentRow Opt[int]

	// Sizing sizes the table. Unset takes FillFit: the table is as
	// wide as its parent allows and scrolls sideways when its columns
	// are wider. A Fit width grows the table to its columns instead.
	Sizing Sizing
	// BorderStyle picks the lines drawn. The zero value is
	// TableBorderNone. The lines need SizeBorder above 0.
	BorderStyle TableBorderStyle
	// MultiSelect lets a click add a row to the selection, or remove
	// it, instead of replacing the selection.
	MultiSelect bool
	// Scrollbar sets when both scrollbars show. ScrollbarAuto is the
	// default.
	Scrollbar ScrollbarOverflow
	// FreezeHeader keeps the header row at the top while the body
	// scrolls. It needs a Data of more than one row.
	FreezeHeader bool

	// FreezeRowHeader keeps the row header in place while the columns
	// scroll sideways. It needs RowHeader.
	// exportaudit:keep — caller-facing config (issue #1363)
	FreezeRowHeader bool

	// FreezeColumns is how many leading columns stay in place while the
	// others scroll sideways: the left-most ones, or the right-most under
	// RTL. It counts data columns only, and the row header, when there is
	// one, stays in place with them. 0 freezes none. So does a count that
	// covers every column, because nothing is left to scroll. A table too
	// narrow for its frozen columns scrolls them away first, so every
	// column can be reached.
	// exportaudit:keep — caller-facing config (issue #1363)
	FreezeColumns int
}

func applyTableDefaults(cfg *TableCfg) {
	s := &defaultTableStyle
	// Colors.Selected unset + a set ColorSelect means the caller
	// used the deprecated alias, so it becomes the selected fill.
	// Read before resolved fills Selected from the theme, after
	// which caller-set and theme-set no longer differ.
	callerSelected := cfg.Colors.Selected.IsSet()
	cfg.Colors = cfg.Colors.resolved(Color{}, s.Colors)
	if !callerSelected && cfg.ColorSelect.IsSet() {
		cfg.Colors.Selected = cfg.ColorSelect
	}
	if !cfg.ColorSelect.IsSet() {
		cfg.ColorSelect = s.ColorSelect
	}
	if !cfg.CellPadding.IsSet() {
		cfg.CellPadding = s.cellPadding
	}
	if cfg.TextStyle == (TextStyle{}) {
		cfg.TextStyle = s.TextStyle
	}
	if cfg.TextStyleHead == (TextStyle{}) {
		cfg.TextStyleHead = s.TextStyleHead
	}
	if cfg.AlignHead == nil {
		cfg.AlignHead = &s.alignHead
	}
	if cfg.ColumnWidthDefault == 0 {
		cfg.ColumnWidthDefault = s.columnWidthDefault
	}
	if cfg.ColumnWidthMin == 0 {
		cfg.ColumnWidthMin = s.columnWidthMin
	}
	// The header and body zones inside are already FillFit/FillFill,
	// so a Fit outer only makes the table hug its columns and leaves
	// row backgrounds short of the row they sit in.
	cfg.Sizing = cfg.Sizing.Or(FillFit)
}

// tableColWidthCache stores measured column widths keyed by
// content hash.
type tableColWidthCache struct {
	widths []float32
	hash   uint64
}

// Table generates a table from the given TableCfg. Column widths
// are auto-sized when a Window is available during layout.
func Table(cfg TableCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go.
	if cfg.ID == "" {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("table")
			return Table(autoCfg)
		})
	}
	return deferCfg(cfg, tableBuild)
}

// tableBuild is tableView in the argument order deferCfg calls.
func tableBuild(w *Window, cfg TableCfg) View { return tableView(cfg, w) }

// Table generates a table with text measurement, column width
// caching, and optional virtualization.
//
// The build is deferred to layout generation, like the package-level
// [Table]. It is load-bearing rather than a style choice: tableView
// resolves cfg.ID with (*Window).EffID and keys scroll offset, focus
// and row heights on the result, and the generation-time ID scope is
// only live while generateViewLayout descends the View tree. Building
// here instead would resolve against an empty scope, so a table inside
// an ID-bearing panel would key its state on the bare leaf. See issue
// #518.
func (*Window) Table(cfg TableCfg) View {
	return deferCfg(cfg, tableBuild)
}

// tableHeaderFrozen reports whether row 0 is built in a zone of its own above
// the body. A header needs a body row to freeze above.
func tableHeaderFrozen(cfg *TableCfg) bool {
	return cfg.FreezeHeader && len(cfg.Data) > 1
}

// tableScrollID returns the scroll key for a table. The freeze path
// scrolls an inner body container that needs its own identity; the
// non-freeze path scrolls the outer Column, which carries cfg.ID.
func tableScrollID(cfg *TableCfg, freeze bool) string {
	if freeze {
		return ScopeID(cfg.ID, "scroll") // inner bodyCfg carries it
	}
	return cfg.ID // outerCfg carries it
}

// tableActiveRow returns the keyboard position for a focusable
// table, or -1 for one that never joins the tab order (so its rows
// take no active-row tint).
func tableActiveRow(cfg *TableCfg, w *Window) int {
	if !cfg.Focusable {
		return -1
	}
	return StateReadOr(w, nsTableFocus, cfg.ID, 0)
}

// tableEmptyView is the bare container an empty table resolves to.
// It still carries the tab stop and ring when focusable, so a
// keyboard user lands on it instead of skipping past a control with
// nothing to navigate yet.
func tableEmptyView(cfg *TableCfg) View {
	fw := tableFocusWiring(cfg, nil, false, nil, "", 0, 0, 0)
	return Column(ContainerCfg{
		ID:          cfg.ID,
		Focusable:   fw.focusable,
		AmendLayout: fw.ring,
		Padding:     NoPadding,
	})
}

// tableGutter is the room a table keeps on the right for its vertical
// scrollbar and at the bottom for its horizontal one.
func tableGutter() float32 { return defaultScrollbarStyle.Size + PadXSmall }

func tableView(cfg TableCfg, w *Window) View {
	if len(cfg.RawData) > 0 {
		n := min(len(cfg.RawData), maxDataConvLen)
		cfg.Data = TableCfgFromData(cfg.RawData[:n]).Data
	}
	applyTableDefaults(&cfg)

	// One resolved identity for every key below; see (*Window).EffID.
	cfg.ID = w.EffID(cfg.ID)

	// Keyboard focus state (issue #345): the active row is the
	// position arrow keys move and Enter/Space activate. -1 disables
	// the highlight for a table that never joins the tab order.
	activeRowIdx := tableActiveRow(&cfg, w)
	// Row clicks sync the keyboard position so arrow keys continue
	// from where the mouse went — but only a focusable table, or a row
	// header that marks the current row, ever reads it back, so leave
	// the key empty and skip the per-click write for the others.
	navKey := cfg.ID
	if !cfg.Focusable && !cfg.RowHeader {
		navKey = ""
	}
	rh := tableRowHeaderOf(&cfg, activeRowIdx, w)

	if len(cfg.Data) == 0 {
		return tableEmptyView(&cfg)
	}

	lastRowIdx := len(cfg.Data) - 1

	// The cells, their negative spacing and the column math must use the
	// same width as the lines that layout snaps (#1436).
	cfg.SizeBorder = snapLineWidth(cfg.SizeBorder, w.BackingScale)
	cfg.SizeBorderHeader = snapLineWidth(cfg.SizeBorderHeader, w.BackingScale)

	// Cell-level borders for BorderAll; negative spacing
	// collapses doubled borders between cells and rows.
	var cellBorder, rowSpacing float32
	if cfg.BorderStyle == TableBorderAll {
		cellBorder = cfg.SizeBorder
		rowSpacing = -cfg.SizeBorder
	}

	columnWidths := tableColumnWidths(&cfg, w)
	// FreezeHeader no longer depends on a Scrollable opt-in (#504): the
	// table always scrolls, so the caller's intent is the whole
	// condition. A header still needs a body row to freeze above.
	freeze := tableHeaderFrozen(&cfg)
	// Derived once per view: the freeze path's concatenation must not
	// be repeated at each use (virtualization read + bodyCfg literal).
	scrollID := tableScrollID(&cfg, freeze)
	fz := tableFreezeOf(&cfg, w, columnWidths, cellBorder, rh, scrollID)

	// Share the free width between the flex columns (#1744). The frozen
	// layout is derived again from the shared widths.
	var flexAmend func(EventCtx)
	var flexBase float32
	if w != nil && cfg.ID != "" && tableHasFlex(&cfg, len(columnWidths)) {
		flexBase = tableRowWidth(columnWidths, cellBorder, rh)
		// The separators are as narrow as the measured rows; they fill
		// the rest, as they do without flex.
		sepWidth := tableSeparatorWidth(columnWidths, cellBorder, rh, &fz)
		// Room beside the rows that the outer container's own padding
		// does not show: the frozen-header body holds the gutter, and a
		// frozen table may draw an edge line.
		var taken float32
		if freeze {
			taken = tableGutter()
		}
		if fz.on {
			taken += fz.rowWidth - flexBase
			flexBase = fz.rowWidth
		}
		var shared []float32
		shared, flexAmend = tableFlex(&cfg, w, columnWidths,
			cellBorder, rh, taken)
		if fz.on {
			fz = tableFreezeOf(&cfg, w, shared, cellBorder, rh, scrollID)
		}
		columnWidths = shared
		fz.flexBase, fz.flexSep = flexBase, sepWidth
	}

	// Hoist loop-invariant values.
	onSelect := cfg.OnSelect
	selected := cfg.Selected
	multiSelect := cfg.MultiSelect

	// Virtualization.
	listHeight := cfg.Height
	if listHeight <= 0 {
		listHeight = cfg.MaxHeight
	}

	dataStart := 0
	dataCount := len(cfg.Data)
	if freeze {
		dataStart = 1
		dataCount = len(cfg.Data) - 1
	}

	virtualize := listHeight > 0 && dataCount > 0 && w != nil
	rowHeight := float32(0)
	first, last := dataStart, lastRowIdx
	if virtualize {
		rowHeight = tableEstimateRowHeight(&cfg, w)
		// Default 0: unscrolled position when no offset recorded yet.
		scrollY := w.scrollY().GetOr(scrollID, 0)
		vFirst, vLast := listCoreVisibleRange(
			dataCount, rowHeight, listHeight, scrollY)
		first = vFirst + dataStart
		last = vLast + dataStart
		// Index space: cfg.Data. With Freeze, data row 0 is the frozen
		// header and sits outside the scrollable, which is what
		// indexBase records.
		listHeightRegisterUniform(w, scrollID, dataCount,
			rowHeight, 0, dataStart)
	}

	rows := tableBuildRows(&cfg, columnWidths, cellBorder,
		selected, multiSelect, onSelect,
		activeRowIdx, navKey, rh, &fz, first, last, lastRowIdx, dataStart,
		rowHeight, virtualize)

	// Keyboard focus wiring for the outer container, shared by the
	// freeze and non-freeze layouts (issue #345).
	fw := tableFocusWiring(&cfg, selected, multiSelect, onSelect,
		scrollID, rowHeight, listHeight, freezeBodyOffset(freeze))

	// The room on the right for the vertical scrollbar and at the bottom
	// for the horizontal one, as in the frozen-header layout (#1293).
	gutter := tableGutter()
	if freeze {
		return tableFreezeLayout(&cfg, columnWidths, cellBorder,
			rowSpacing, selected, multiSelect,
			onSelect, rows, scrollID, activeRowIdx, navKey, rh, &fz, fw,
			flexAmend)
	}

	outerCfg := ContainerCfg{
		ID:        cfg.ID,
		A11YRole:  AccessRoleGrid,
		A11YCfg:   A11YCfg{A11YLabel: cfg.A11YLabel, A11YDescription: cfg.A11YDescription},
		Color:     ColorTransparent,
		Padding:   NoPadding,
		Spacing:   SpacingPx(rowSpacing),
		Radius:    NoRadius,
		Sizing:    cfg.Sizing,
		Width:     cfg.Width,
		Height:    cfg.Height,
		MinWidth:  cfg.MinWidth,
		MaxWidth:  cfg.MaxWidth,
		MinHeight: cfg.MinHeight,
		MaxHeight: cfg.MaxHeight,
		Content:   rows,
	}

	// Focus wiring is a no-op for a non-focusable table: the zero
	// state carries false/nil/nil, which is what outerCfg already is.
	tableWireFocus(&outerCfg, fw)
	outerCfg.AmendLayout = tableJoinAmend(outerCfg.AmendLayout, flexAmend)

	// The table always scrolls now that #504 removed the Scrollable
	// opt-in -- but scroll state is keyed by ID, so an ID-less table has
	// nothing to key and must not join the scroll system. Table gives an
	// ID-less call a generated leaf (#881), so only a table built past
	// the factory reaches here without one. Declining here beats a
	// scroll slot shared by every such table.
	outerCfg.Scrollable = cfg.ID != ""
	if fz.on {
		outerCfg.ScrollExtentX = fz.rowWidth
		outerCfg.ScrollExtentMin = fz.rowMin
	}
	outerCfg.Padding = NewPadding(0, gutter, gutter, 0)
	if cfg.Scrollbar != ScrollbarAuto {
		outerCfg.ScrollbarCfgX = &ScrollbarCfg{
			Overflow: cfg.Scrollbar,
		}
		outerCfg.ScrollbarCfgY = &ScrollbarCfg{
			Overflow: cfg.Scrollbar,
		}
	}

	return Column(outerCfg)
}

// TR creates a table row from the given cells.
func TR(cols []TableCellCfg) TableRowCfg {
	return TableRowCfg{Cells: cols}
}

// TH creates a header cell. It sets no TextStyle, so the cell takes the
// table's TextStyleHead like any header cell without a style of its
// own. A style here would win over TextStyleHead.
// exportaudit:keep — documented API (showcase docs/widget_table.md)
func TH(value string) TableCellCfg {
	return TableCellCfg{Value: value, HeadCell: true}
}

// TD creates a data cell.
// exportaudit:keep — documented API (showcase docs/widget_table.md)
func TD(value string) TableCellCfg {
	return TableCellCfg{Value: value}
}

// TableCfgFromData creates a TableCfg from [][]string.
// First row is treated as a header row.
func TableCfgFromData(data [][]string) TableCfg {
	rows := make([]TableRowCfg, 0, len(data))
	for i, r := range data {
		cells := make([]TableCellCfg, 0, len(r))
		for _, cell := range r {
			if i == 0 {
				cells = append(cells, TH(cell))
			} else {
				cells = append(cells, TD(cell))
			}
		}
		rows = append(rows, TableRowCfg{Cells: cells})
	}
	return TableCfg{Data: rows}
}

// TableCfgFromCSV parses CSV data into a TableCfg. First row
// is treated as a header row.
// exportaudit:keep — documented API (showcase docs/widget_table.md)
func TableCfgFromCSV(data string) (TableCfg, error) {
	reader := csv.NewReader(strings.NewReader(data))
	records, err := reader.ReadAll()
	if err != nil {
		return TableCfg{}, err
	}
	return TableCfgFromData(records), nil
}

// TableFromCSV parses CSV data and returns a table view.
// On parse error, returns an error table.
func (w *Window) TableFromCSV(data string) View {
	cfg, err := TableCfgFromCSV(data)
	if err != nil {
		return w.Table(TableCfgError(err.Error()))
	}
	return w.Table(cfg)
}

// TableCfgError creates a TableCfg with an error message.
// exportaudit:keep — documented API (showcase docs/widget_table.md)
func TableCfgError(message string) TableCfg {
	return TableCfg{Data: []TableRowCfg{TR([]TableCellCfg{TD(message)})}}
}

func copySelected(m map[int]bool) map[int]bool {
	if m == nil {
		return make(map[int]bool)
	}
	cp := make(map[int]bool, len(m))
	maps.Copy(cp, m)
	return cp
}
