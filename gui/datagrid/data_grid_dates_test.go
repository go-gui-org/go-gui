package datagrid

import (
	"slices"
	"strings"
	"testing"
	"time"

	gg "github.com/go-gui-org/go-gui/gui"
)

// useLocale switches the global locale for one test.
func useLocale(t *testing.T, id string) {
	t.Helper()
	l, ok := gg.LocaleGet(id)
	if !ok {
		t.Fatalf("locale %q not registered", id)
	}
	saved := gg.CurrentLocale()
	gg.SetLocale(l)
	t.Cleanup(func() { gg.SetLocale(saved) })
}

func TestDataGridShownValue(t *testing.T) {
	date := GridColumnCfg{ID: "d", Editor: GridCellEditorDate}
	text := GridColumnCfg{ID: "t"}
	cases := []struct {
		name, locale string
		col          *GridColumnCfg
		value, want  string
	}{
		{"english", "en-US", &date, "3/4/2023", "3/4/2023"},
		{"german", "de-DE", &date, "3/4/2023", "4.3.2023"},
		{"iso stored", "de-DE", &date, "2023-03-04", "4.3.2023"},
		{"not a date", "de-DE", &date, "soon", "soon"},
		{"empty", "de-DE", &date, "", ""},
		{"text column", "de-DE", &text, "3/4/2023", "3/4/2023"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			useLocale(t, c.locale)
			format := dataGridDateFormat([]GridColumnCfg{date})
			if got := dataGridShownValue(c.col, c.value, format); got != c.want {
				t.Fatalf("shown = %q, want %q", got, c.want)
			}
		})
	}
}

// No date column: no locale read, and every value shows as stored.
func TestDataGridDateFormatNoDateColumn(t *testing.T) {
	if got := dataGridDateFormat([]GridColumnCfg{{ID: "a"}}); got != "" {
		t.Fatalf("format = %q, want \"\"", got)
	}
}

func dateGridCfg() DataGridCfg {
	return DataGridCfg{
		ID: "g1",
		Columns: []GridColumnCfg{
			{ID: "name", Title: "Name"},
			{ID: "day", Title: "Day", Editor: GridCellEditorDate},
		},
		Rows: []GridRow{
			{ID: "r1", Cells: map[string]string{"name": "a", "day": "3/4/2023"}},
			{ID: "r2", Cells: map[string]string{"name": "b", "day": "later"}},
		},
	}
}

// layoutHasText reports whether a text shape in ly holds want, or
// contains it when sub is set.
func layoutHasText(ly *gg.Layout, want string, sub bool) bool {
	if ly.Shape != nil && ly.Shape.TC != nil {
		if ly.Shape.TC.Text == want || (sub && strings.Contains(ly.Shape.TC.Text, want)) {
			return true
		}
	}
	for i := range ly.Children {
		if layoutHasText(&ly.Children[i], want, sub) {
			return true
		}
	}
	return false
}

func TestDataGridDateCellShowsLocaleDate(t *testing.T) {
	useLocale(t, "de-DE")
	cfg := dateGridCfg()
	w := gg.NewTestWindow(t, gg.WindowCfg{})
	t.Cleanup(w.Close)
	root := w.TestRender(func(win *gg.Window) gg.View { return New(win, cfg) })
	if !layoutHasText(root, "4.3.2023", false) {
		t.Fatal("date cell does not show 4.3.2023")
	}
	if layoutHasText(root, "3/4/2023", false) {
		t.Fatal("date cell still shows the stored 3/4/2023")
	}
	if !layoutHasText(root, "later", false) {
		t.Fatal("a value that is not a date must show as stored")
	}
}

func TestDataGridDateGroupHeaderShowsLocaleDate(t *testing.T) {
	useLocale(t, "de-DE")
	cfg := dateGridCfg()
	cfg.GroupBy = []string{"day"}
	w := gg.NewTestWindow(t, gg.WindowCfg{})
	t.Cleanup(w.Close)
	root := w.TestRender(func(win *gg.Window) gg.View { return New(win, cfg) })
	if !layoutHasText(root, "Day: 4.3.2023", true) {
		t.Fatal("group header does not show Day: 4.3.2023")
	}
	if !layoutHasText(root, "Day: later", true) {
		t.Fatal("group header of a non-date value must show it as stored")
	}
}

func dateRows(days ...string) []GridRow {
	rows := make([]GridRow, len(days))
	for i, d := range days {
		rows[i] = GridRow{ID: d + "#" + string(rune('a'+i)), Cells: map[string]string{
			"day": d, "name": string(rune('a' + i)),
		}}
	}
	return rows
}

func rowDays(rows []GridRow) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.Cells["day"]
	}
	return out
}

var dateQuery = dataGridDateQuery{colIDs: []string{"day"}}

func TestDataGridDateSortByDay(t *testing.T) {
	rows := dateRows("1/12/2026", "", "10/1/2025", "soon", "2/5/2026", "3/4/2023", "2023-01-01")
	asc := dataGridSourceApplyQueryDates(rows, GridQueryState{
		Sorts: []GridSort{{ColID: "day", Dir: GridSortAsc}},
	}, &dateQuery)
	want := []string{"2023-01-01", "3/4/2023", "10/1/2025", "1/12/2026", "2/5/2026", "", "soon"}
	if got := rowDays(asc); !slices.Equal(got, want) {
		t.Fatalf("asc = %q, want %q", got, want)
	}
	desc := dataGridSourceApplyQueryDates(rows, GridQueryState{
		Sorts: []GridSort{{ColID: "day", Dir: GridSortDesc}},
	}, &dateQuery)
	slices.Reverse(want)
	if got := rowDays(desc); !slices.Equal(got, want) {
		t.Fatalf("desc = %q, want %q", got, want)
	}
	// Without the date column named, the same rows sort as text.
	text := dataGridSourceApplyQuery(rows, GridQueryState{
		Sorts: []GridSort{{ColID: "day", Dir: GridSortAsc}},
	})
	wantText := []string{"", "1/12/2026", "10/1/2025", "2/5/2026", "2023-01-01", "3/4/2023", "soon"}
	if got := rowDays(text); !slices.Equal(got, wantText) {
		t.Fatalf("text = %q, want %q", got, wantText)
	}
}

// A date column sorts by day also behind another sort column.
func TestDataGridDateSortSecondKey(t *testing.T) {
	rows := []GridRow{
		{ID: "1", Cells: map[string]string{"team": "x", "day": "10/1/2025"}},
		{ID: "2", Cells: map[string]string{"team": "x", "day": "2/5/2025"}},
		{ID: "3", Cells: map[string]string{"team": "a", "day": "12/1/2025"}},
	}
	got := dataGridSourceApplyQueryDates(rows, GridQueryState{Sorts: []GridSort{
		{ColID: "team", Dir: GridSortAsc},
		{ColID: "day", Dir: GridSortAsc},
	}}, &dateQuery)
	ids := []string{got[0].ID, got[1].ID, got[2].ID}
	if !slices.Equal(ids, []string{"3", "2", "1"}) {
		t.Fatalf("order = %q, want [3 2 1]", ids)
	}
}

func TestDataGridDateFilterMatchesShownDate(t *testing.T) {
	useLocale(t, "de-DE")
	q := newDataGridDateQuery([]GridColumnCfg{
		{ID: "day", Editor: GridCellEditorDate},
		{ID: "name"},
	}, gg.CurrentLocale().Date.ShortDate)
	rows := []GridRow{
		{ID: "1", Cells: map[string]string{"day": "3/4/2023", "name": "x"}},
		{ID: "2", Cells: map[string]string{"day": "3/14/2023", "name": "y"}},
		{ID: "3", Cells: map[string]string{"day": "5/6/2024", "name": "3/4/2023"}},
	}
	ids := func(got []GridRow) []string {
		out := make([]string, len(got))
		for i, r := range got {
			out[i] = r.ID
		}
		return out
	}
	cases := []struct {
		name  string
		query GridQueryState
		want  []string
	}{
		{"column, padded", GridQueryState{Filters: []GridFilter{{ColID: "day", Op: "contains", Value: "04.03"}}}, []string{"1"}},
		// A text match: 4.3 is also in 14.3.2023.
		{"column, plain", GridQueryState{Filters: []GridFilter{{ColID: "day", Op: "contains", Value: "4.3"}}}, []string{"1", "2"}},
		{"column, stored", GridQueryState{Filters: []GridFilter{{ColID: "day", Op: "contains", Value: "3/4"}}}, []string{"1"}},
		{"column, equals", GridQueryState{Filters: []GridFilter{{ColID: "day", Op: "equals", Value: "4.3.2023"}}}, []string{"1"}},
		{"column, starts", GridQueryState{Filters: []GridFilter{{ColID: "day", Op: "starts_with", Value: "06."}}}, []string{"3"}},
		// The text column's 3/4/2023 is text: no shown date for it.
		{"quick", GridQueryState{QuickFilter: "04.03.2023"}, []string{"1"}},
		{"quick, stored", GridQueryState{QuickFilter: "3/4/2023"}, []string{"1", "3"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ids(dataGridSourceApplyQueryDates(rows, c.query, &q))
			if !slices.Equal(got, c.want) {
				t.Fatalf("rows = %q, want %q", got, c.want)
			}
		})
	}
}

// capturingSource records the request the grid sends.
type capturingSource struct {
	got chan GridDataRequest
}

func (s *capturingSource) Capabilities() GridDataCapabilities {
	return GridDataCapabilities{SupportsOffsetPagination: true}
}

func (s *capturingSource) FetchData(req GridDataRequest) (GridDataResult, error) {
	s.got <- req
	return GridDataResult{}, nil
}

func (s *capturingSource) MutateData(GridMutationRequest) (GridMutationResult, error) {
	return GridMutationResult{}, nil
}

// The grid names its date columns on the fetch request, so
// InMemoryDataSource can treat them as dates.
func TestDataGridFetchRequestNamesDateColumns(t *testing.T) {
	src := &capturingSource{got: make(chan GridDataRequest, 1)}
	cfg := dateGridCfg()
	cfg.Rows = nil
	cfg.DataSource = src
	cfg.dateFormat = "D.M.YYYY"
	w := gg.NewTestWindow(t, gg.WindowCfg{})
	t.Cleanup(w.Close)
	var state dataGridSourceState
	dataGridSourceStartRequest(cfg, src.Capabilities(), GridPaginationOffset, "k", &state, w)
	select {
	case req := <-src.got:
		if !slices.Equal(req.dates.colIDs, []string{"day"}) {
			t.Fatalf("date columns = %q, want [day]", req.dates.colIDs)
		}
		if req.dates.formats != [3]string{"D.M.YYYY", "DD.MM.YYYY", ""} {
			t.Fatalf("formats = %q, want the grid's date format", req.dates.formats)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no fetch request")
	}
}

// Auto-fit measures the date a date column shows, not the stored one.
func TestDataGridDateAutoFitMeasuresShownDate(t *testing.T) {
	useLocale(t, "de-DE")
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 400, Height: 200})
	t.Cleanup(w.Close)
	w.SetTextMeasurer(lineBreakMeasurer{})
	// Stored with 10 characters, shown as 4.3.2023 with 8.
	rows := []GridRow{{ID: "1", Cells: map[string]string{"d": "2023-03-04"}}}
	fit := func(col GridColumnCfg) float32 {
		return dataGridAutoFitWidth(rows, gg.TextStyle{}, gg.TextStyle{}, gg.PaddingNone, col, w)
	}
	text := fit(GridColumnCfg{ID: "d", Title: "T"})
	date := fit(GridColumnCfg{ID: "d", Title: "T", Editor: GridCellEditorDate})
	if text-date != 16 {
		t.Fatalf("text column %v, date column %v: want the date column 2 characters (16) narrower", text, date)
	}
}

// A locale with another date format changes the query signature, so a
// source grid with a date column fetches again from the first page: its
// filter matches the dates the cells show. A grid without one keeps
// the query's own signature.
func TestDataGridQuerySigFollowsDateFormat(t *testing.T) {
	cfg := dateGridCfg()
	sig := func(format string) uint64 {
		cfg.dateFormat = format
		return dataGridSourceQuerySig(&cfg)
	}
	if sig("M/D/YYYY") == sig("D.M.YYYY") {
		t.Fatal("query signature does not change with the date format")
	}
	if sig("") != gridQuerySignature(cfg.Query) {
		t.Fatal("a grid without a date format must keep the query's signature")
	}
}

// A new signature puts a source grid back on its first page, so a
// locale switch that shrinks a filtered result does not leave it on an
// empty page.
func TestDataGridDateFormatChangeResetsPage(t *testing.T) {
	src := &capturingSource{got: make(chan GridDataRequest, 1)}
	cfg := dateGridCfg()
	cfg.Rows = nil
	cfg.DataSource = src
	cfg.dateFormat = "M/D/YYYY"
	w := gg.NewTestWindow(t, gg.WindowCfg{})
	t.Cleanup(w.Close)
	dgSrc := gg.NewBoundedMap[string, dataGridSourceState](4)
	state := dataGridSourceResolveState(cfg, src.Capabilities(), dgSrc, w)
	select {
	case <-src.got:
	case <-time.After(5 * time.Second):
		t.Fatal("no fetch request")
	}
	state.OffsetStart = 220
	dgSrc.Set(cfg.ID, state)
	cfg.dateFormat = "D.M.YYYY"
	state = dataGridSourceResolveState(cfg, src.Capabilities(), dgSrc, w)
	if state.OffsetStart != 0 {
		t.Fatalf("OffsetStart = %d after a date format change, want 0", state.OffsetStart)
	}
}

// layoutTexts collects the text of every text shape in ly that
// starts with prefix.
func layoutTexts(ly *gg.Layout, prefix string, out []string) []string {
	if ly.Shape != nil && ly.Shape.TC != nil && strings.HasPrefix(ly.Shape.TC.Text, prefix) {
		out = append(out, ly.Shape.TC.Text)
	}
	for i := range ly.Children {
		out = layoutTexts(&ly.Children[i], prefix, out)
	}
	return out
}

// A date column groups by day: one date in three spellings, one with a
// time, is one group with one header.
func TestDataGridDateGroupsByDay(t *testing.T) {
	useLocale(t, "de-DE")
	cfg := dateGridCfg()
	cfg.GroupBy = []string{"day"}
	cfg.Rows = []GridRow{
		{ID: "r1", Cells: map[string]string{"name": "a", "day": "3/4/2023"}},
		{ID: "r2", Cells: map[string]string{"name": "b", "day": "2023-03-04"}},
		{ID: "r3", Cells: map[string]string{"name": "c", "day": "2023-03-04T10:00:00Z"}},
		{ID: "r4", Cells: map[string]string{"name": "d", "day": "5/6/2024"}},
		{ID: "r5", Cells: map[string]string{"name": "e", "day": "later"}},
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{})
	t.Cleanup(w.Close)
	root := w.TestRender(func(win *gg.Window) gg.View { return New(win, cfg) })
	got := layoutTexts(root, "Day: ", nil)
	want := []string{"Day: 4.3.2023 (3)", "Day: 6.5.2024 (1)", "Day: later (1)"}
	if !slices.Equal(got, want) {
		t.Fatalf("group headers = %q, want %q", got, want)
	}
}

// A text column keeps grouping by its stored text.
func TestDataGridGroupKeyTextColumn(t *testing.T) {
	row := GridRow{Cells: map[string]string{"d": "2023-03-04", "t": "2023-03-04"}}
	isDate := dataGridGroupDateCols([]string{"t", "d"}, []GridColumnCfg{
		{ID: "t"}, {ID: "d", Editor: GridCellEditorDate},
	})
	if !slices.Equal(isDate, []bool{false, true}) {
		t.Fatalf("isDate = %v, want [false true]", isDate)
	}
	other := GridRow{Cells: map[string]string{"d": "3/4/2023", "t": "3/4/2023"}}
	if dataGridGroupKey(row, "t", isDate, 0) == dataGridGroupKey(other, "t", isDate, 0) {
		t.Fatal("a text column must group by its stored text")
	}
	if dataGridGroupKey(row, "d", isDate, 1) != dataGridGroupKey(other, "d", isDate, 1) {
		t.Fatal("a date column must group by day")
	}
	if dataGridGroupDateCols([]string{"t"}, []GridColumnCfg{{ID: "t"}}) != nil {
		t.Fatal("no date column: want nil")
	}
}

// Switching a group column to or from the date editor regroups the
// rows: the cached grouping knows which columns group by day.
func TestDataGridDateGroupingFollowsEditor(t *testing.T) {
	cfg := dateGridCfg()
	cfg.GroupBy = []string{"day"}
	cfg.Rows = []GridRow{
		{ID: "r1", Cells: map[string]string{"name": "a", "day": "3/4/2023"}},
		{ID: "r2", Cells: map[string]string{"name": "b", "day": "2023-03-04"}},
	}
	w := gg.NewTestWindow(t, gg.WindowCfg{})
	t.Cleanup(w.Close)
	// The view reads cur, so later frames render with TestRender(nil):
	// a new view would clear the window state, the cache with it.
	cur := cfg
	root := w.TestRender(func(win *gg.Window) gg.View { return New(win, cur) })
	if n := len(layoutTexts(root, "Day: ", nil)); n != 1 {
		t.Fatalf("date column: %d group headers, want 1", n)
	}
	cur.Columns = slices.Clone(cfg.Columns)
	cur.Columns[1].Editor = GridCellEditorText
	root = w.TestRender(nil)
	if n := len(layoutTexts(root, "Day: ", nil)); n != 2 {
		t.Fatalf("after switching to a text editor: %d group headers, want 2", n)
	}
	cur = cfg
	root = w.TestRender(nil)
	if n := len(layoutTexts(root, "Day: ", nil)); n != 1 {
		t.Fatalf("after switching back: %d group headers, want 1", n)
	}
}

// Sort and grouping agree on the day: a time late on March 4 in its own
// offset sorts with March 4, not after March 5. Values of one day are
// equal, so they keep their order, whatever their time or spelling.
func TestDataGridDateSortByCalendarDay(t *testing.T) {
	rows := dateRows("3/5/2023", "2023-03-04T23:00:00-05:00", "2023-03-04T01:00:00Z", "3/4/2023")
	got := rowDays(dataGridSourceApplyQueryDates(rows, GridQueryState{
		Sorts: []GridSort{{ColID: "day", Dir: GridSortAsc}},
	}, &dateQuery))
	want := []string{"2023-03-04T23:00:00-05:00", "2023-03-04T01:00:00Z", "3/4/2023", "3/5/2023"}
	if !slices.Equal(got, want) {
		t.Fatalf("asc = %q, want %q", got, want)
	}
}

// Another set of date columns changes the query signature, so the
// source filters and sorts the changed column the new way.
func TestDataGridQuerySigFollowsDateColumns(t *testing.T) {
	cfg := dateGridCfg()
	cfg.dateFormat = "M/D/YYYY"
	before := dataGridSourceQuerySig(&cfg)
	cfg.Columns = slices.Clone(cfg.Columns)
	cfg.Columns[0].Editor = GridCellEditorDate
	if dataGridSourceQuerySig(&cfg) == before {
		t.Fatal("query signature does not change when a second column becomes a date column")
	}
}

// Two spellings of one day leave the order to the next sort column, as
// the cells show the same date.
func TestDataGridDateSortSameDayNextKey(t *testing.T) {
	rows := []GridRow{
		{ID: "1", Cells: map[string]string{"day": "2023-03-04", "name": "b"}},
		{ID: "2", Cells: map[string]string{"day": "3/4/2023", "name": "a"}},
	}
	got := dataGridSourceApplyQueryDates(rows, GridQueryState{Sorts: []GridSort{
		{ColID: "day", Dir: GridSortAsc},
		{ColID: "name", Dir: GridSortAsc},
	}}, &dateQuery)
	if got[0].ID != "2" {
		t.Fatalf("order = [%s %s], want name a (row 2) first", got[0].ID, got[1].ID)
	}
}

// An equals filter on a date column reads a shown date as one day. In
// French, 3/4/2023 is April 3, so the row stored as 3/4/2023 (March 4)
// is not found, and April 3 is found in either stored spelling. Text
// that is not a shown date, and the other ops, stay text matches.
func TestDataGridDateEqualsFilterFindsShownDay(t *testing.T) {
	rows := []GridRow{
		{ID: "mar4", Cells: map[string]string{"day": "3/4/2023"}},
		{ID: "apr3", Cells: map[string]string{"day": "4/3/2023"}},
		{ID: "apr3iso", Cells: map[string]string{"day": "2023-04-03"}},
		{ID: "mar4iso", Cells: map[string]string{"day": "2023-03-04"}},
		{ID: "text", Cells: map[string]string{"day": "soon"}},
	}
	filter := func(op, value string) []string {
		q := newDataGridDateQuery([]GridColumnCfg{{ID: "day", Editor: GridCellEditorDate}},
			gg.CurrentLocale().Date.ShortDate)
		got := dataGridSourceApplyQueryDates(rows, GridQueryState{
			Filters: []GridFilter{{ColID: "day", Op: op, Value: value}},
		}, &q)
		ids := make([]string, len(got))
		for i, r := range got {
			ids[i] = r.ID
		}
		return ids
	}
	useLocale(t, "fr-FR")
	cases := []struct {
		op, value string
		want      []string
	}{
		{"equals", "3/4/2023", []string{"apr3", "apr3iso"}},
		{"equals", " 03/04/2023 ", []string{"apr3", "apr3iso"}},
		{"equals", "2023-03-04", []string{"mar4iso"}},
		{"equals", "soon", []string{"text"}},
		{"contains", "3/4", []string{"mar4", "apr3", "apr3iso"}},
	}
	for _, c := range cases {
		if got := filter(c.op, c.value); !slices.Equal(got, c.want) {
			t.Errorf("fr-FR %s %q = %q, want %q", c.op, c.value, got, c.want)
		}
	}
	useLocale(t, "en-US")
	if got := filter("equals", "3/4/2023"); !slices.Equal(got, []string{"mar4", "mar4iso"}) {
		t.Errorf("en-US equals 3/4/2023 = %q, want [mar4 mar4iso]", got)
	}
}

// A locale whose short date mixes padding, such as DD.M.YYYY, shows
// 04.3.2023. The filter finds the date as the cell shows it, besides
// the plain and the padded spelling.
func TestDataGridDateFilterMatchesMixedPadding(t *testing.T) {
	saved := gg.CurrentLocale()
	t.Cleanup(func() { gg.SetLocale(saved) })
	l := saved
	l.Date.ShortDate = "DD.M.YYYY"
	gg.SetLocale(l)
	q := newDataGridDateQuery([]GridColumnCfg{{ID: "day", Editor: GridCellEditorDate}},
		gg.CurrentLocale().Date.ShortDate)
	if q.formats != [3]string{"D.M.YYYY", "DD.MM.YYYY", "DD.M.YYYY"} {
		t.Fatalf("formats = %q", q.formats)
	}
	rows := []GridRow{
		{ID: "1", Cells: map[string]string{"day": "3/4/2023"}},
		{ID: "2", Cells: map[string]string{"day": "5/6/2024"}},
	}
	for _, needle := range []string{"04.3", "4.3", "04.03"} {
		got := dataGridSourceApplyQueryDates(rows, GridQueryState{QuickFilter: needle}, &q)
		if len(got) != 1 || got[0].ID != "1" {
			t.Errorf("quick filter %q found %d rows, want row 1", needle, len(got))
		}
	}
}
