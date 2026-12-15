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
	// exportaudit:keep — caller-facing config (issue #372)
	EditorFalseValue string
	// DefaultValue is the column's value in a row the toolbar's add
	// button creates.
	DefaultValue string
	// EditorOptions lists the choices of a select editor. With none, the
	// list holds only the cell's current value.
	EditorOptions []string
	Width         gg.Opt[float32]
	MinWidth      gg.Opt[float32]
	MaxWidth      gg.Opt[float32]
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
	// exportaudit:keep — caller-facing config (issue #372)
	Resizable   bool
	Reorderable bool
	Sortable    bool
	Filterable  bool
	Editable    bool
	// Editor is the editor an Editable column opens on its cells: text
	// (the default), select, date or checkbox. See GridCellEditorKind's
	// values for what each one reads and writes.
	Editor GridCellEditorKind
	// exportaudit:keep — caller-facing config (issue #372)
	Pin   GridColumnPin
	Align gg.HorizontalAlign // ergonomics-audit:opt-plain — zero (HAlignStart) is the natural default; no distinct unset behavior
}
