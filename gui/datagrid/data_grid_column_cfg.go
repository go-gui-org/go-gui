package datagrid

import gg "github.com/go-gui-org/go-gui/gui"

// GridCellEditorKind specifies the type of inline cell editor.
// exportaudit:keep — caller-facing config (issue #372)
type GridCellEditorKind uint8

// GridCellEditorKind values.
const (
	// GridCellEditorText is a text input. It writes the text as typed.
	// exportaudit:keep — caller-facing config (issue #372)
	GridCellEditorText GridCellEditorKind = iota
	// GridCellEditorSelect is a list of the column's EditorOptions. It
	// writes the option picked.
	GridCellEditorSelect
	// GridCellEditorDate is a date field with a calendar. It writes the
	// date as M/D/YYYY, and reads M/D/YYYY, YYYY-MM-DD and RFC 3339. Its
	// column is a date column (#1522): cells, group headers and the date
	// field show the active locale's short date. A column has no date
	// format of its own. InMemoryDataSource filters by the stored
	// or the shown date and sorts by day. A GridFilter with Op "equals"
	// whose text is a shown date finds that day only, however the cell
	// stores it. Ascending, values that are not
	// dates come after all dates; descending reverses the whole order.
	// Rows group by day, so one date stored in two spellings, or with a
	// time, is one group. A grid given plain Rows leaves filtering and
	// sorting to the app; with loc := gui.CurrentLocale(),
	// loc.FormatDate(t, loc.Date.ShortDate) gives the text a cell shows.
	GridCellEditorDate
	// GridCellEditorCheckbox is a checkbox. It writes the column's
	// EditorTrueValue or EditorFalseValue.
	GridCellEditorCheckbox
)

// GridColumnCfg configures a single data grid column.
type GridColumnCfg struct {
	// TextStyle overrides the grid's TextStyle for this column's
	// cells. Nil takes the grid's. A shown column's style counts
	// when the grid fits the row height.
	TextStyle *gg.TextStyle
	ID        string
	Title     string
	// EditorTrueValue and EditorFalseValue are what a checkbox editor
	// writes when checked and unchecked: "true" and "false" when empty.
	// A cell shows checked when it holds EditorTrueValue and unchecked
	// when it holds EditorFalseValue, ignoring case and surrounding
	// spaces. Any other value shows checked when it is 1, true, yes, y
	// or on (#1533).
	// exportaudit:keep — caller-facing config (issue #372)
	EditorTrueValue string
	// EditorFalseValue is the unchecked half of the pair above.
	// exportaudit:keep — caller-facing config (issue #372)
	EditorFalseValue string
	// DefaultValue is the column's value in a row the toolbar's add
	// button creates.
	DefaultValue string
	// EditorOptions lists the choices of a select editor. With none, the
	// list holds only the cell's current value.
	EditorOptions []string
	// Width is the column's starting width. Unset takes 120,
	// clamped by MinWidth and MaxWidth. A user resize replaces it
	// for the session; a Flex column reads it as its narrowest.
	Width gg.Opt[float32]
	// MinWidth is the narrowest the column resizes or clamps to.
	// Unset takes 60.
	MinWidth gg.Opt[float32]
	// MaxWidth is the widest the column resizes or clamps to.
	// Unset takes 600, except on a Flex column, which grows
	// without limit until the user resizes it by hand.
	MaxWidth gg.Opt[float32]
	// Flex lets the column grow into the width the columns leave free
	// in the grid. Columns with a Flex above 0 share that width in
	// proportion to it: a column with Flex 2 gets twice the share of one
	// with Flex 1. Width is the narrowest the column gets: the grid
	// scrolls sideways only when the Widths do not fit. A flex column
	// with no MaxWidth grows without limit; a double-click auto-fit
	// still stops at 600, as for other columns. When the user resizes a
	// flex column by hand, it keeps that width and stops growing. A grid
	// sized to its content (Fit width), or inside a container that is,
	// shares the width its toolbar, a pager, MinWidth or a wider
	// neighbour give it past its columns; the shares do not make it any
	// wider (#1457).
	Flex float32
	// Resizable shows the column's resize handle. Opt-in: false
	// (the zero value) fixes the width.
	// exportaudit:keep — caller-facing config (issue #372)
	Resizable bool
	// Reorderable lets the user drag the column to a new position.
	// Opt-in, and it also needs DataGridCfg.OnColumnOrderChange.
	Reorderable bool
	// Sortable lets a header click sort by this column. Opt-in: a
	// data source or the in-memory sorter ignores sorts on columns
	// that are not sortable.
	Sortable bool
	// Filterable enables this column's filter-row input. Opt-in,
	// and it also needs DataGridCfg.OnQueryChange; without either,
	// the input renders disabled.
	Filterable bool
	// Editable lets the column's cells open Editor on edit.
	// Opt-in: false cells never enter edit mode.
	Editable bool
	// Editor is the editor an Editable column opens on its cells: text
	// (the default), select, date or checkbox. See GridCellEditorKind's
	// values for what each one reads and writes.
	Editor GridCellEditorKind
	// Pin pins the column to the row's start (Left) or end (Right)
	// while other columns scroll sideways. Zero is unpinned. Under
	// RTL, Left and Right swap sides.
	// exportaudit:keep — caller-facing config (issue #372)
	Pin GridColumnPin
	// Align aligns the column's cell content. Zero is HAlignStart,
	// the natural default; no distinct unset behaviour.
	Align gg.HorizontalAlign // ergonomics-audit:opt-plain — zero (HAlignStart) is the natural default; no distinct unset behavior
}
