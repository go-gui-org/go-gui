package datagrid_test

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// These tests run the Go blocks of the guides widget_data_paging.md and
// widget_data_source.md, and check what the guides say about paging
// (#1578). When one fails after a change to the grid, the guides need
// the same change.

func guideRows(n int) []datagrid.GridRow {
	rows := make([]datagrid.GridRow, n)
	for i := range rows {
		id := strconv.Itoa(i + 1)
		rows[i] = datagrid.GridRow{ID: id, Cells: map[string]string{
			"number": "no-" + id, "model": "no-" + id, "name": "no-" + id,
		}}
	}
	return rows
}

// guideWindow shows view and waits until its grid has loaded.
func guideWindow(t *testing.T, state any, view func(*gui.Window) gui.View, gridID string) *gui.Window {
	t.Helper()
	w := gui.NewTestWindow(t, gui.WindowCfg{State: state, Width: 900, Height: 600})
	w.TestRender(view)
	guideLoad(t, w, gridID)
	return w
}

// guideLoad runs frames until the grid's source has answered. The fetch
// runs in a goroutine, so this waits on it.
func guideLoad(t *testing.T, w *gui.Window, gridID string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		w.FrameFn()
		w.TestRender(nil)
		if !datagrid.GetSourceStats(w, gridID).Loading {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("grid %q still loads after 10 s", gridID)
		}
		time.Sleep(time.Millisecond)
	}
}

func guideClick(t *testing.T, w *gui.Window, gridID, id string) {
	t.Helper()
	if err := w.TestClick(id); err != nil {
		t.Fatalf("click %s: %v", id, err)
	}
	guideLoad(t, w, gridID)
}

// guideTexts returns every text in the window.
func guideTexts(w *gui.Window) []string {
	var out []string
	var walk func(l *gui.Layout)
	walk = func(l *gui.Layout) {
		if l.Shape != nil && l.Shape.TC != nil && l.Shape.TC.Text != "" {
			out = append(out, l.Shape.TC.Text)
		}
		for i := range l.Children {
			walk(&l.Children[i])
		}
	}
	walk(w.TestRender(nil))
	return out
}

// guideWants checks that the window shows every one of these texts.
func guideWants(t *testing.T, w *gui.Window, when string, want ...string) {
	t.Helper()
	got := guideTexts(w)
	for _, text := range want {
		found := false
		for _, g := range got {
			found = found || g == text
		}
		if !found {
			t.Errorf("%s: no text %q in %q", when, text, got)
		}
	}
}

// guideDisabled reports whether the widget with this ID is disabled.
func guideDisabled(t *testing.T, w *gui.Window, id string) bool {
	t.Helper()
	l, ok := w.TestRender(nil).FindByID(id)
	if !ok {
		t.Fatalf("no widget %q", id)
	}
	return l.Shape.Disabled
}

func TestGuideSourcePaging(t *testing.T) {
	app := newOrdersApp(guideRows(120))
	w := guideWindow(t, app, ordersGrid, "orders")
	guideWants(t, w, "first page", "Rows 1-50/120", "no-1")
	if !guideDisabled(t, w, "orders:src_prev") {
		t.Error("first page: the back button is enabled")
	}
	guideClick(t, w, "orders", "orders:src_next")
	guideWants(t, w, "second page", "Rows 51-100/120", "no-51")
	guideClick(t, w, "orders", "orders:src_next")
	guideWants(t, w, "last page", "Rows 101-120/120", "no-101")
	if !guideDisabled(t, w, "orders:src_next") {
		t.Error("last page: the forward button is enabled")
	}
	guideClick(t, w, "orders", "orders:src_prev")
	guideWants(t, w, "back", "Rows 51-100/120")

	// Jump loads the page of the row and selects the row.
	if err := w.TestType("orders:jump", "7"); err != nil {
		t.Fatal(err)
	}
	guideLoad(t, w, "orders")
	w.FrameFn()
	guideWants(t, w, "after the jump", "Rows 1-50/120")
	if !app.Selection.SelectedRowIDs["7"] || len(app.Selection.SelectedRowIDs) != 1 {
		t.Errorf("jump to 7 selected %v", app.Selection.SelectedRowIDs)
	}
}

func TestGuideRowsPaging(t *testing.T) {
	app := &carsApp{Cars: guideRows(95)}
	w := guideWindow(t, app, carsPage, "cars")
	guideWants(t, w, "first page", "Page 1/5", "Rows 1-20/95", "no-1")
	guideClick(t, w, "cars", "cars:pager_next")
	if app.Page != 1 {
		t.Fatalf("after the grid's forward button: app page %d, want 1", app.Page)
	}
	guideClick(t, w, "cars", "last-page")
	guideWants(t, w, "last page", "Page 5/5", "Rows 81-95/95", "no-81")
	if !guideDisabled(t, w, "last-page") {
		t.Error("last page: the Last page button is enabled")
	}
	if err := w.TestKey("cars", gui.KeyPageUp, gui.ShortcutModifier()); err != nil {
		t.Fatal(err)
	}
	guideWants(t, w, "after the page key", "Page 4/5")
	if err := w.TestKey("cars", gui.KeyHome, gui.ModAlt); err != nil {
		t.Fatal(err)
	}
	guideWants(t, w, "after the first-page key", "Page 1/5")
}

// The local bar goes away when the rows fit on one page.
func TestGuideRowsPagingOnePage(t *testing.T) {
	w := guideWindow(t, &carsApp{Cars: guideRows(20)}, carsPage, "cars")
	if _, ok := w.TestRender(nil).FindByID("cars:pager"); ok {
		t.Error("20 rows on one page of 20 still show a page bar")
	}
}

// guideServer answers the ORM example from rows in memory.
type guideServer struct {
	rows  []datagrid.GridRow
	parts datagrid.GridOrmSQLBuilder
}

func (s *guideServer) People(parts datagrid.GridOrmSQLBuilder) ([]datagrid.GridRow, int, error) {
	s.parts = parts
	n := len(parts.Params)
	limit, errLimit := strconv.Atoi(parts.Params[n-2])
	offset, errOffset := strconv.Atoi(parts.Params[n-1])
	return s.rows[offset:min(offset+limit, len(s.rows))], len(s.rows), errors.Join(errLimit, errOffset)
}

// guideGrid is a grid "g" whose Cfg the test can change between frames.
func guideGrid(t *testing.T, cfg *datagrid.DataGridCfg) *gui.Window {
	t.Helper()
	cfg.Sizing = gui.FillFill
	cfg.Columns = []datagrid.GridColumnCfg{{ID: "name", Title: "Name"}}
	if cfg.ID == "" {
		cfg.ID = "g"
	}
	return guideWindow(t, nil, func(w *gui.Window) gui.View {
		return datagrid.New(w, *cfg)
	}, cfg.ID)
}

func TestGuideSourceByPosition(t *testing.T) {
	w := guideGrid(t, &datagrid.DataGridCfg{DataSource: nameSource{}, PageLimit: 3})
	guideWants(t, w, "first page", "Rows 1-3/7", "Ada", "Ben", "Cleo", "Jump")
	guideClick(t, w, "g", "g:src_next")
	guideWants(t, w, "second page", "Rows 4-6/7", "Dan", "Eva", "Finn")
	guideClick(t, w, "g", "g:src_next")
	guideWants(t, w, "last page", "Rows 7-7/7", "Gus")
	if !guideDisabled(t, w, "g:src_next") {
		t.Error("last page: the forward button is enabled")
	}
	// Without OnSelectionChange the field is there but off.
	if !guideDisabled(t, w, "g:jump") {
		t.Error("the Jump field is enabled without OnSelectionChange")
	}
}

// guideCustomers answers the two queries of customerSource from a list
// sorted by ID.
func guideCustomers(all []customer) func(string, ...any) ([]customer, error) {
	return func(query string, args ...any) ([]customer, error) {
		search := strings.Trim(args[0].(string), "%")
		start, limit := args[1].(int), args[2].(int)
		var out []customer
		for _, c := range all {
			if strings.Contains(c.Name, search) && (c.ID >= start) == strings.Contains(query, "id >= ?") {
				out = append(out, c)
			}
		}
		if strings.Contains(query, "DESC") {
			slices.Reverse(out)
		}
		return out[:min(limit, len(out))], nil
	}
}

func TestGuideSourceByCursor(t *testing.T) {
	// The people of the guide: IDs with gaps.
	all := []customer{{18, "Eva"}, {52, "Ben"}, {305, "Gus"}, {640, "Dan"},
		{1007, "Ada"}, {7731, "Finn"}, {9113, "Cleo"}}
	cfg := &datagrid.DataGridCfg{DataSource: customerSource{Query: guideCustomers(all)}, PageLimit: 3}
	w := guideGrid(t, cfg)
	guideWants(t, w, "first page", "Rows 1-3/?", "Eva", "Ben", "Gus")
	if !guideDisabled(t, w, "g:src_prev") {
		t.Error("first page: the back button is enabled")
	}
	guideClick(t, w, "g", "g:src_next")
	guideWants(t, w, "second page", "Rows 3/?", "Dan", "Ada", "Finn")
	guideClick(t, w, "g", "g:src_next")
	guideWants(t, w, "last page", "Rows 1/?", "Cleo")
	if !guideDisabled(t, w, "g:src_next") {
		t.Error("last page: the forward button is enabled")
	}
	guideClick(t, w, "g", "g:src_prev")
	guideWants(t, w, "back", "Dan", "Ada", "Finn")
	guideClick(t, w, "g", "g:src_prev")
	guideWants(t, w, "back at the start", "Eva", "Ben", "Gus")
	if _, ok := w.TestRender(nil).FindByID("g:jump"); ok {
		t.Error("pages by cursor show a Jump field")
	}
	// A search starts at the first page again.
	guideClick(t, w, "g", "g:src_next")
	cfg.Query.QuickFilter = "n"
	w.TestRender(nil)
	guideLoad(t, w, "g")
	guideWants(t, w, "search", "Ben", "Dan", "Finn")
}

// The grid takes a cursor of digits only, or of "i:" and digits, for a
// row position, so the guide tells to write "id:" in front of an ID.
func TestGuideCursorOfDigits(t *testing.T) {
	for next, want := range map[string]string{
		"640":    "Rows 641-643/?",
		"i:640":  "Rows 641-643/?",
		"id:640": "Rows 3/?",
	} {
		src := &guideFake{caps: datagrid.GridDataCapabilities{SupportsCursorPagination: true},
			fetch: func(datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
				return datagrid.GridDataResult{Rows: guideRows(3), RowCount: -1, NextCursor: next}, nil
			}}
		w := guideGrid(t, &datagrid.DataGridCfg{DataSource: src, PageLimit: 3})
		guideClick(t, w, "g", "g:src_next")
		guideWants(t, w, "cursor "+next, want)
	}
}

func TestGuideOrmSource(t *testing.T) {
	for _, kind := range []datagrid.GridPaginationKind{
		datagrid.GridPaginationOffset, datagrid.GridPaginationCursor,
	} {
		server := &guideServer{rows: guideRows(120)}
		src, err := newPeopleSource(server)
		if err != nil {
			t.Fatal(err)
		}
		w := guideGrid(t, &datagrid.DataGridCfg{
			DataSource: src, PaginationKind: kind, PageLimit: 50,
			Query: datagrid.GridQueryState{
				QuickFilter: "Ann",
				Sorts:       []datagrid.GridSort{{ColID: "name", Dir: datagrid.GridSortDesc}},
				// score is not Filterable, so this filter is left out.
				Filters: []datagrid.GridFilter{{ColID: "score", Op: "equals", Value: "5"}},
			}})
		guideWants(t, w, "first page", "Rows 1-50/120", "no-1")
		guideClick(t, w, "g", "g:src_next")
		guideWants(t, w, "second page", "Rows 51-100/120", "no-51")
		want := datagrid.GridOrmSQLBuilder{
			WhereSQL: `(lower(full_name) like ? escape '\')`,
			OrderSQL: "full_name desc",
			LimitSQL: "limit ?", OffsetSQL: "offset ?",
		}
		got := server.parts
		params := strings.Join(got.Params, "|")
		got.Params = nil
		if got.WhereSQL != want.WhereSQL || got.OrderSQL != want.OrderSQL ||
			got.LimitSQL != want.LimitSQL || got.OffsetSQL != want.OffsetSQL {
			t.Errorf("SQL parts = %+v, want %+v", got, want)
		}
		if params != "%ann%|50|50" {
			t.Errorf("params = %s, want %%ann%%|50|50", params)
		}
		guideClick(t, w, "g", "g:src_prev")
		guideWants(t, w, "back", "Rows 1-50/120")
	}
}

// guideFake is a source whose answers a test sets.
type guideFake struct {
	caps      datagrid.GridDataCapabilities
	capsCalls int
	fetch     func(datagrid.GridDataRequest) (datagrid.GridDataResult, error)
}

func (f *guideFake) Capabilities() datagrid.GridDataCapabilities {
	f.capsCalls++
	return f.caps
}

func (f *guideFake) FetchData(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
	return f.fetch(req)
}

func (f *guideFake) MutateData(datagrid.GridMutationRequest) (datagrid.GridMutationResult, error) {
	return datagrid.GridMutationResult{}, errors.New("read only")
}

// A source that can page both ways pages the way the grid asks for.
func TestGuideCapabilities(t *testing.T) {
	for _, tc := range []struct {
		kind datagrid.GridPaginationKind
		want any
	}{
		{datagrid.GridPaginationOffset, datagrid.GridOffsetPageReq{StartIndex: 0, EndIndex: 50}},
		{datagrid.GridPaginationCursor, datagrid.GridCursorPageReq{Cursor: "", Limit: 50}},
	} {
		var got any
		src := &guideFake{caps: customerCapabilities(), fetch: func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
			got = req.Page
			return datagrid.GridDataResult{Rows: guideRows(50), RowCount: 50}, nil
		}}
		guideGrid(t, &datagrid.DataGridCfg{DataSource: src, PageLimit: 50, PaginationKind: tc.kind})
		if got != tc.want {
			t.Errorf("the grid asked for %#v, want %#v", got, tc.want)
		}
	}
}

// The mistakes the guide warns about under "FetchData: what you return".
func TestGuideSourceMistakes(t *testing.T) {
	rows := guideRows(50)
	for _, tc := range []struct {
		name   string
		caps   datagrid.GridDataCapabilities
		result datagrid.GridDataResult
		status string
		button string
	}{
		{"no RowCount", datagrid.GridDataCapabilities{SupportsOffsetPagination: true},
			datagrid.GridDataResult{Rows: rows, HasMore: true}, "Rows 1-0/0", "g:src_next"},
		{"no NextCursor", datagrid.GridDataCapabilities{SupportsCursorPagination: true},
			datagrid.GridDataResult{Rows: rows, RowCount: 120, HasMore: true}, "Rows 1-50/120", "g:src_next"},
		{"no PrevCursor", datagrid.GridDataCapabilities{SupportsCursorPagination: true},
			datagrid.GridDataResult{Rows: rows, RowCount: 120, NextCursor: "b"}, "Rows 1-50/120", "g:src_prev"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := &guideFake{caps: tc.caps, fetch: func(datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
				return tc.result, nil
			}}
			w := guideGrid(t, &datagrid.DataGridCfg{DataSource: src, PageLimit: 50})
			guideWants(t, w, "first page", tc.status)
			if tc.button == "g:src_prev" {
				guideClick(t, w, "g", "g:src_next")
			}
			if !guideDisabled(t, w, tc.button) {
				t.Errorf("%s is enabled", tc.button)
			}
			if src.capsCalls != 1 {
				t.Errorf("Capabilities called %d times, want once", src.capsCalls)
			}
		})
	}
}

// A failed page shows Error and Retry but not the error's own text.
func TestGuideSourceError(t *testing.T) {
	// fail is only read by a fetch, and only set between fetches.
	fail := true
	src := &guideFake{
		caps: datagrid.GridDataCapabilities{SupportsOffsetPagination: true, RowCountKnown: true},
		fetch: func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
			if fail {
				return datagrid.GridDataResult{}, errors.New("secret table name")
			}
			p := req.Page.(datagrid.GridOffsetPageReq)
			return datagrid.GridDataResult{Rows: guideRows(120)[p.StartIndex:p.EndIndex], RowCount: 120}, nil
		},
	}
	w := guideGrid(t, &datagrid.DataGridCfg{DataSource: src, PageLimit: 50})
	guideWants(t, w, "first load", "Load error", "Error", "Retry")
	fail = false
	guideClick(t, w, "g", "g:src_retry")
	guideWants(t, w, "after a retry", "Rows 1-50/120", "no-1")
	fail = true
	guideClick(t, w, "g", "g:src_next")
	// The rows of the page before stay.
	guideWants(t, w, "second page", "Error", "Retry", "no-1")
	for _, text := range guideTexts(w) {
		if strings.Contains(text, "secret") {
			t.Errorf("the grid shows the error's own text: %q", text)
		}
	}
	if got := datagrid.GetSourceStats(w, "g").LoadError(); got != "secret table name" {
		t.Errorf("LoadError() = %q", got)
	}
	fail = false
	guideClick(t, w, "g", "g:src_retry")
	guideWants(t, w, "after the second retry", "Rows 51-100/120", "no-51")
}

// A grid does not notice another source: it needs another ID.
func TestGuideSourceSwap(t *testing.T) {
	cfg := &datagrid.DataGridCfg{PageLimit: 50,
		DataSource: datagrid.NewInMemoryDataSource(guideRows(120))}
	w := guideGrid(t, cfg)
	cfg.DataSource = datagrid.NewInMemoryDataSource(guideRows(70))
	guideLoad(t, w, "g")
	guideWants(t, w, "other source, same ID", "Rows 1-50/120")
	cfg.ID = "g2"
	w.TestRender(nil)
	guideLoad(t, w, "g2")
	guideWants(t, w, "other source, other ID", "Rows 1-50/70")
}

// What an app can and cannot do about the page of a source grid.
func TestGuideSourcePageIndex(t *testing.T) {
	calls := 0
	cfg := &datagrid.DataGridCfg{
		DataSource: datagrid.NewInMemoryDataSource(guideRows(300)),
		PageSize:   50, PageIndex: 2,
		PaginationKind: datagrid.GridPaginationOffset,
		OnPageChange:   func(int, gui.EventCtx) { calls++ },
	}
	w := guideGrid(t, cfg)
	guideWants(t, w, "opens on the third page", "Rows 101-150/300")
	guideClick(t, w, "g", "g:src_next")
	guideWants(t, w, "forward button", "Rows 151-200/300")
	if calls != 0 {
		t.Errorf("OnPageChange called %d times for a source grid", calls)
	}
	cfg.PageIndex = 0
	w.TestRender(nil)
	guideLoad(t, w, "g")
	guideWants(t, w, "PageIndex 0", "Rows 1-50/300")
	// A new page size keeps the first row.
	guideClick(t, w, "g", "g:src_next")
	cfg.PageSize = 25
	w.TestRender(nil)
	guideLoad(t, w, "g")
	guideWants(t, w, "smaller pages", "Rows 51-75/300")
	// A new query starts at the first page.
	cfg.Query.QuickFilter = "no-1"
	w.TestRender(nil)
	guideLoad(t, w, "g")
	guideWants(t, w, "a search", "Rows 1-25/111")
}
