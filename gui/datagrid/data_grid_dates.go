package datagrid

import (
	"cmp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	gg "github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/internal/datefmt"
	"github.com/go-gui-org/go-gui/gui/internal/textfold"
)

// A column with Editor GridCellEditorDate is a date column (#1522). Its
// cells store M/D/YYYY, what the date editor writes. The grid shows them
// in the locale's short date, and InMemoryDataSource filters them by
// what is shown and sorts them by day. The stored value never changes:
// the editor, CellFormat, export and copy all see it.

// dataGridDateFormat returns the locale's short date format when one of
// columns is a date column, else "". Read it once per frame, not per
// cell, so every cell of a frame shows the same format.
func dataGridDateFormat(columns []GridColumnCfg) string {
	for i := range columns {
		if columns[i].Editor == GridCellEditorDate {
			return gg.CurrentLocale().Date.ShortDate
		}
	}
	return ""
}

// dataGridShownValue is the text a cell of col shows for its stored
// value. A date column shows its date in format; a value that is not a
// date, and any other column, shows as stored. format "" means the grid
// has no date column.
func dataGridShownValue(col *GridColumnCfg, value, format string) string {
	if format == "" || col.Editor != GridCellEditorDate {
		return value
	}
	t := dataGridParseEditorDate(value)
	if t.IsZero() {
		return value
	}
	return gg.CurrentLocale().FormatDate(t, format)
}

// dataGridShownGroupValue is what a group header shows for its value:
// formatted like the group column's cells.
func dataGridShownGroupValue(cfg *DataGridCfg, entry dataGridDisplayRow) string {
	if cfg.dateFormat == "" {
		return entry.GroupValue
	}
	for i := range cfg.Columns {
		if cfg.Columns[i].ID == entry.GroupColID {
			return dataGridShownValue(&cfg.Columns[i], entry.GroupValue, cfg.dateFormat)
		}
	}
	return entry.GroupValue
}

// dataGridDateQuery tells InMemoryDataSource which columns hold dates
// and how the grid shows them. The grid fills it on each fetch request;
// a request built anywhere else has none, and its dates stay text.
type dataGridDateQuery struct {
	colIDs []string
	// formats is the locale's short date without and with leading
	// zeros, then the locale's own format when it is neither, such as
	// DD.M.YYYY: that is what the cell shows. The date editor shows
	// the padded one. A filter matches any of them.
	formats [3]string
}

// newDataGridDateQuery names the date columns of columns. format is
// the grid's DataGridCfg.dateFormat, the locale's short date this frame.
func newDataGridDateQuery(columns []GridColumnCfg, format string) dataGridDateQuery {
	var q dataGridDateQuery
	for i := range columns {
		if columns[i].Editor == GridCellEditorDate {
			q.colIDs = append(q.colIDs, columns[i].ID)
		}
	}
	if len(q.colIDs) == 0 {
		return q
	}
	q.formats = [3]string{
		datefmt.Unpad(format),
		datefmt.Pad(format),
	}
	if format != q.formats[0] && format != q.formats[1] {
		q.formats[2] = format
	}
	return q
}

func (q *dataGridDateQuery) isDateCol(colID string) bool {
	return slices.Contains(q.colIDs, colID)
}

// filterDay reads an equals filter's folded text on a date column as a
// day in the shown format, so the filter finds that day only. It returns zero
// for another op, another column, or text that is not a shown date:
// the filter then stays a text match.
func (q *dataGridDateQuery) filterDay(colID, op, needle string) time.Time {
	if op != "equals" || !q.isDateCol(colID) {
		return time.Time{}
	}
	// The plain format reads the padded spelling too: a D or M
	// token takes one or two digits. A word in the format, such as
	// the "г." of D.M.YYYY г., is folded like the needle.
	format := strings.Map(foldDateLiteral, q.formats[0])
	t, err := datefmt.Parse(strings.TrimSpace(needle), format)
	if err != nil {
		return time.Time{}
	}
	return t
}

// foldDateLiteral folds a letter of a date format that is not ASCII.
// ASCII stays as it is: date tokens are made of it, and folding could
// turn a word into a token, such as SS into the seconds ss.
func foldDateLiteral(r rune) rune {
	if r < utf8.RuneSelf {
		return r
	}
	return textfold.Rune(r)
}

// dataGridDateMatcher matches filter text against the shown spellings
// of date cells. It keeps the spellings and the day of each stored
// value it has seen, so a date shared by many rows is read once per
// query.
type dataGridDateMatcher struct {
	q     *dataGridDateQuery
	shown map[string]dataGridDateForms
}

// dataGridDateForms is one stored value's date in each of the query's
// formats, and its day. All are zero when the value is not a date; a
// text is empty for an empty format.
type dataGridDateForms struct {
	text [3]string
	day  time.Time
}

// newDataGridDateMatcher returns nil when q has no date column.
func newDataGridDateMatcher(q *dataGridDateQuery) *dataGridDateMatcher {
	if len(q.colIDs) == 0 {
		return nil
	}
	return &dataGridDateMatcher{q: q, shown: map[string]dataGridDateForms{}}
}

// forms returns value's date in each of the query's formats, and false
// when value is not a date.
func (m *dataGridDateMatcher) forms(value string) ([3]string, bool) {
	f := m.lookup(value)
	return f.text, f.text[0] != ""
}

// day returns the day of value, zero when it is not a date.
func (m *dataGridDateMatcher) day(value string) time.Time {
	return m.lookup(value).day
}

func (m *dataGridDateMatcher) lookup(value string) dataGridDateForms {
	if f, ok := m.shown[value]; ok {
		return f
	}
	var f dataGridDateForms
	if t := dataGridParseEditorDate(value); !t.IsZero() {
		for i, format := range m.q.formats {
			if format != "" {
				f.text[i] = gg.CurrentLocale().FormatDate(t, format)
			}
		}
		f.day = dataGridDay(t)
	}
	m.shown[value] = f
	return f
}

// matches reports whether a shown spelling of the date cell value
// passes the filter op with needle. needle must already be folded.
// The stored spelling is the caller's to test.
func (m *dataGridDateMatcher) matches(value, op, needle string) bool {
	f, ok := m.forms(value)
	if !ok {
		return false
	}
	for _, text := range f {
		if text != "" && gridFilterMatch(op, text, needle) {
			return true
		}
	}
	return false
}

// dataGridSortKey holds one sort column's values for the rows being
// sorted. when is set for a date column only: the day of each value,
// zero for a value that is not a date. A time in the value is dropped,
// so the sort puts rows in the same days as dataGridGroupKey does.
type dataGridSortKey struct {
	text []string
	when []time.Time
}

func newDataGridSortKey(rows []GridRow, colID string, isDate bool) dataGridSortKey {
	k := dataGridSortKey{text: make([]string, len(rows))}
	for i, row := range rows {
		k.text[i] = row.Cells[colID]
	}
	if isDate {
		k.when = make([]time.Time, len(rows))
		for i, v := range k.text {
			k.when[i] = dataGridDay(dataGridParseEditorDate(v))
		}
	}
	return k
}

// compare orders rows a and b ascending. Dates go by day, before every
// value that is not a date; the rest go by text. Two values of one day
// are equal however they are spelled, so the next sort column decides,
// as it does for the cells, which show the same date.
func (k *dataGridSortKey) compare(a, b int) int {
	if k.when != nil {
		ta, tb := k.when[a], k.when[b]
		switch {
		case !ta.IsZero() && !tb.IsZero():
			return ta.Compare(tb)
		case !ta.IsZero():
			return -1
		case !tb.IsZero():
			return 1
		}
	}
	return cmp.Compare(k.text[a], k.text[b])
}

// dataGridGroupDateCols reports for each group column whether it is a
// date column, or returns nil when none is.
func dataGridGroupDateCols(groupCols []string, columns []GridColumnCfg) []bool {
	var isDate []bool
	for depth, colID := range groupCols {
		if dataGridIsDateCol(columns, colID) {
			if isDate == nil {
				isDate = make([]bool, len(groupCols))
			}
			isDate[depth] = true
		}
	}
	return isDate
}

// dataGridIsDateCol reports whether colID is a date column of columns.
func dataGridIsDateCol(columns []GridColumnCfg, colID string) bool {
	for i := range columns {
		if columns[i].ID == colID {
			return columns[i].Editor == GridCellEditorDate
		}
	}
	return false
}

// dataGridGroupKey is what the rows of one group share in group column
// depth. A date column groups by day, so one date stored in two
// spellings (3/4/2023 written by the editor, 2023-03-04 loaded by the
// app) is one group, and a time in the value does not split it. Any
// other value groups by its stored text.
func dataGridGroupKey(row GridRow, colID string, isDate []bool, depth int) string {
	v := row.Cells[colID]
	if depth >= len(isDate) || !isDate[depth] {
		return v
	}
	t := dataGridParseEditorDate(v)
	if t.IsZero() {
		return v
	}
	return t.Format("2006-01-02")
}

// dataGridDay returns t's calendar date, in t's own offset, as midnight
// UTC; zero stays zero. The date is the one a cell shows and a group
// header names.
func dataGridDay(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
