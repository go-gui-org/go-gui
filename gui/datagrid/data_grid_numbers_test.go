package datagrid

import (
	"strconv"
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// numberedRows returns n rows in one group, each with the given value.
func numberedRows(n int, value string) []GridRow {
	rows := make([]GridRow, n)
	for i := range rows {
		rows[i] = GridRow{
			ID:    strconv.Itoa(i),
			Cells: map[string]string{"g": "a", "v": value},
		}
	}
	return rows
}

// Every count the grid shows takes the locale's grouping, the total
// behind the slash too. An unknown total stays "?".
func TestDataGridCountsFollowLocale(t *testing.T) {
	useLocale(t, "de-DE")
	total := 12345
	rows := numberedRows(1500, "0.5")
	source := NewInMemoryDataSource(nil)
	for _, c := range []struct{ name, got, want string }{
		{"pager", dataGridPagerRowsText(1000, 1050, total), "Zeilen 1.001-1.050/12.345"},
		{"source pager", dataGridSourceFormatRows(1000, 50, &total), "Zeilen 1.001-1.050/12.345"},
		{"source pager, no rows", dataGridSourceFormatRows(0, 0, &total), "Zeilen 0/12.345"},
		{"source pager, unknown total", dataGridSourceFormatRows(1000, 50, nil), "Zeilen 1.001-1.050/?"},
		{"cursor pager", dataGridSourceRowsText(GridPaginationCursor,
			dataGridSourceState{shownPage: 1000, pageCount: 1235, RowCount: &total}), "Seite 1.000/1.235"},
		{"cursor pager, page not known", dataGridSourceRowsText(GridPaginationCursor,
			dataGridSourceState{RowCount: &total}), "Zeilen: 12.345"},
		{"matches", dataGridQuickFilterMatchesText(&DataGridCfg{Rows: rows}), "Treffer 1.500"},
		{"matches, known total", dataGridQuickFilterMatchesText(
			&DataGridCfg{Rows: rows, RowCount: &total}), "Treffer 1.500/12.345"},
		{"matches, unknown total", dataGridQuickFilterMatchesText(
			&DataGridCfg{Rows: rows, DataSource: source}), "Treffer 1.500/?"},
	} {
		if c.got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, c.got, c.want)
		}
	}
}

// The page number and the page count take the grouping.
func TestDataGridPageTextFollowsLocale(t *testing.T) {
	useLocale(t, "de-DE")
	w := gg.NewTestWindow(t, gg.WindowCfg{Width: 900, Height: 300})
	layout := w.TestRender(func(w *gg.Window) gg.View {
		return New(w, DataGridCfg{
			ID:       "g",
			Columns:  []GridColumnCfg{{ID: "v", Title: "V"}},
			Rows:     numberedRows(1500, "0.5"),
			PageSize: 1, PageIndex: 1000,
		})
	})
	if want := "Seite 1.001/1.500"; !layoutHasText(layout, want, false) {
		t.Errorf("no %q, page texts %q", want, layoutTexts(layout, "Seite", nil))
	}
}

// The edit toolbar's counts take the grouping too.
func TestDataGridToolbarCountsFollowLocale(t *testing.T) {
	useLocale(t, "de-DE")
	ids := func(n int) map[string]bool {
		m := make(map[string]bool, n)
		for i := range n {
			m[strconv.Itoa(i)] = true
		}
		return m
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{Width: 900, Height: 300})
	cfg := &DataGridCfg{ID: "g", ShowCRUDToolbar: true,
		Selection: GridSelection{SelectedRowIDs: ids(1001)}}
	state := dataGridCrudState{DraftRowIDs: ids(1002), DirtyRowIDs: ids(1003), DeletedRowIDs: ids(1004)}
	layout := w.TestRender(func(*gg.Window) gg.View {
		return dataGridCrudGroup(cfg, state, GridDataCapabilities{}, false, "", "")
	})
	loc := gg.CurrentLocale()
	for _, want := range []string{
		loc.StrSelected + " 1.001",
		loc.StrDraft + " 1.002 " + loc.StrDirty + " 1.003 " + loc.StrDelete + " 1.004",
	} {
		if !layoutHasText(layout, want, false) {
			t.Errorf("toolbar does not show %q", want)
		}
	}
}

// A group header's count and totals follow the locale, and a language
// switch reaches a grid that is already open: the totals are cached as
// text.
func TestDataGridGroupTotalsFollowLocaleSwitch(t *testing.T) {
	useLocale(t, "en-US")
	rows := numberedRows(2469, "0.5")
	grid := func(w *gg.Window) gg.View {
		return New(w, DataGridCfg{
			ID:      "g",
			Columns: []GridColumnCfg{{ID: "g", Title: "G"}, {ID: "v", Title: "V"}},
			Rows:    rows,
			GroupBy: []string{"g"},
			Aggregates: []GridAggregateCfg{
				{Op: GridAggregateSum, ColID: "v", Label: "S"},
				{Op: GridAggregateCount, Label: "N"},
			},
			MaxHeight: 200,
		})
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{Width: 600, Height: 300})
	w.TestRender(grid)
	for _, c := range []struct{ locale, want string }{
		{"en-US", "G: a (2,469)  S: 1,234.5  N: 2,469"},
		{"de-DE", "G: a (2.469)  S: 1.234,5  N: 2.469"},
		{"en-US", "G: a (2,469)  S: 1,234.5  N: 2,469"},
	} {
		if err := gg.SetLocaleID(c.locale); err != nil {
			t.Fatal(err)
		}
		// nil keeps the view and the grid's caches.
		layout := w.TestRender(nil)
		if !layoutHasText(layout, c.want, false) {
			t.Errorf("%s: no group header %q, texts %q", c.locale, c.want, layoutTexts(layout, "G: ", nil))
		}
	}
}

// Each field of the number format counts on its own: two locales can
// differ in one of them.
func TestDataGridTotalsCacheReadsNumberFormat(t *testing.T) {
	useLocale(t, "en-US")
	w := &gg.Window{}
	cfg := &DataGridCfg{
		ID: "g", Rows: numberedRows(2469, "-0.5"), GroupBy: []string{"g"},
		Aggregates: []GridAggregateCfg{{Op: GridAggregateSum, ColID: "v", Label: "S"}},
	}
	cols := []GridColumnCfg{{ID: "g"}, {ID: "v"}}
	total := func() string {
		return dataGridCachedPresentation(cfg, cols, nil, w).Rows[0].AggregateText
	}
	if got := total(); got != "S: -1,234.5" {
		t.Fatalf("en-US total = %q", got)
	}
	base := gg.CurrentLocale()
	for _, c := range []struct {
		name   string
		change func(*gg.NumberFormat)
		want   string
	}{
		{"decimal separator", func(n *gg.NumberFormat) { n.DecimalSep = ';' }, "S: -1,234;5"},
		{"group separator", func(n *gg.NumberFormat) { n.GroupSep = '\'' }, "S: -1'234.5"},
		{"group sizes", func(n *gg.NumberFormat) { n.GroupSizes = [2]int{2} }, "S: -12,34.5"},
		{"minus sign", func(n *gg.NumberFormat) { n.MinusSign = '−' }, "S: −1,234.5"},
	} {
		gg.SetLocale(base)
		_ = total()
		l := base
		c.change(&l.Number)
		gg.SetLocale(l)
		if got := total(); got != c.want {
			t.Errorf("%s: total = %q, want %q", c.name, got, c.want)
		}
	}
}

// SetLocale may run on another goroutine while the grid builds its rows.
// The totals must take the locale that the cache key was made from, not
// the app's locale at that moment.
func TestDataGridTotalsUseLocaleOfCacheKey(t *testing.T) {
	useLocale(t, "de-DE")
	cfg := &DataGridCfg{Rows: numberedRows(2469, "0.5"), Aggregates: []GridAggregateCfg{
		{Op: GridAggregateSum, ColID: "v", Label: "S"},
		{Op: GridAggregateCount, Label: "N"},
	}}
	p := dataGridPresentationRowsWithGroupRanges(cfg, nil, testIdxRange(0, 2468),
		[]string{"g"}, map[string]int{dataGridGroupRangeKey(0, 0): 2468}, nil, gg.LocaleEnUS)
	if got, want := p.Rows[0].AggregateText, "S: 1,234.5  N: 2,469"; got != want {
		t.Errorf("totals = %q, want %q", got, want)
	}
	key := func(loc gg.Locale) uint64 {
		return dataGridPresentationSignature(cfg, nil, testIdxRange(0, 2468), []string{"g"}, []string{"v"}, nil, loc)
	}
	if key(gg.LocaleEnUS) == key(gg.LocaleDeDE) {
		t.Error("the cache key is the same for two number formats")
	}
}

// Totals round to 4 decimals and drop trailing zeros. A sum that rounds
// to zero has no minus sign.
func TestDataGridTotalDecimals(t *testing.T) {
	useLocale(t, "en-US")
	sum := GridAggregateCfg{Op: GridAggregateSum, ColID: "v"}
	for _, c := range []struct{ value, want string }{
		{"42", "42"},
		{"5.0", "5"},
		{"3.14", "3.14"},
		{"1.23456789", "1.2346"},
		{"-0.00001", "0"},
		{"-1234.5", "-1,234.5"},
		{"1200", "1,200"},
	} {
		rows := []GridRow{{Cells: map[string]string{"v": c.value}}}
		if got, ok := dataGridAggregateValue(rows, []int{0}, sum, gg.CurrentLocale()); !ok || got != c.want {
			t.Errorf("total of %s = %q, want %q", c.value, got, c.want)
		}
	}
}
