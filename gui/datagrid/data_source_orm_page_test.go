package datagrid

import (
	"reflect"
	"strings"
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// ormPageSource is a source that writes down what its functions receive.
func ormPageSource(t *testing.T, byPosition, byCursor bool, got *[]any) *GridOrmDataSource {
	t.Helper()
	cfg := GridOrmDataSource{Columns: testColumns(), DefaultLimit: 40}
	if byPosition {
		cfg.FetchByPosition = func(spec GridOrmPositionSpec, _ *gg.GridAbortSignal) (GridOrmPositionPage, error) {
			*got = append(*got, spec)
			return GridOrmPositionPage{Rows: makeTestRows(2), RowCount: 7, HasMore: true}, nil
		}
	}
	if byCursor {
		cfg.FetchByCursor = func(spec GridOrmCursorSpec, _ *gg.GridAbortSignal) (GridOrmCursorPage, error) {
			*got = append(*got, spec)
			return GridOrmCursorPage{Rows: makeTestRows(2), RowCount: 7, NextCursor: "640", PrevCursor: "12"}, nil
		}
	}
	src, err := NewGridOrmDataSource(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return src
}

// The app says how it finds a page by the function it sets, and the grid
// asks only that way (#1578).
func TestGridOrmPagesAsTheAppSays(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		byPosition, byCursor bool
		asked                GridPaginationKind
		want                 GridPaginationKind
	}{
		{"by position", true, false, GridPaginationNone, GridPaginationOffset},
		{"by position, cursor asked for", true, false, GridPaginationCursor, GridPaginationOffset},
		{"by cursor", false, true, GridPaginationNone, GridPaginationCursor},
		{"by cursor, position asked for", false, true, GridPaginationOffset, GridPaginationCursor},
		{"both, position asked for", true, true, GridPaginationOffset, GridPaginationOffset},
		{"both, cursor asked for", true, true, GridPaginationCursor, GridPaginationCursor},
	} {
		caps := ormPageSource(t, tc.byPosition, tc.byCursor, new([]any)).Capabilities()
		if caps.SupportsOffsetPagination != tc.byPosition || caps.SupportsCursorPagination != tc.byCursor {
			t.Errorf("%s: capabilities %+v", tc.name, caps)
		}
		if got := dataGridSourceEffectivePaginationKind(tc.asked, caps); got != tc.want {
			t.Errorf("%s: the grid pages by %v, want %v", tc.name, got, tc.want)
		}
	}
}

// Each function receives what belongs to its way and nothing else. A
// cursor arrives as the app made it, also one of digits: it was taken
// for a row position and skipped that many rows (#1578).
func TestGridOrmFetchReceives(t *testing.T) {
	for _, tc := range []struct {
		page GridPageRequest
		want any
	}{
		{GridOffsetPageReq{StartIndex: 50, EndIndex: 75}, GridOrmPositionSpec{Offset: 50, Limit: 25}},
		{GridOffsetPageReq{StartIndex: 5, EndIndex: 5}, GridOrmPositionSpec{Offset: 5, Limit: 40}},
		{GridOffsetPageReq{EndIndex: 99999}, GridOrmPositionSpec{Limit: dataGridSourceMaxPageLimit}},
		{GridCursorPageReq{Limit: 25}, GridOrmCursorSpec{Limit: 25}},
		{GridCursorPageReq{Cursor: "640", Limit: 25}, GridOrmCursorSpec{Cursor: "640", Limit: 25}},
		{GridCursorPageReq{Cursor: "i:3"}, GridOrmCursorSpec{Cursor: "i:3", Limit: 40}},
		{GridCursorPageReq{Cursor: " any text "}, GridOrmCursorSpec{Cursor: " any text ", Limit: 40}},
		{nil, GridOrmPositionSpec{Limit: 40}},
	} {
		var got []any
		if _, err := ormPageSource(t, true, true, &got).FetchData(GridDataRequest{Page: tc.page}); err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || !reflect.DeepEqual(got[0], tc.want) {
			t.Errorf("%#v: the app received %#v, want %#v", tc.page, got, tc.want)
		}
	}
}

// The source passes the app's cursors on and makes none of its own.
func TestGridOrmFetchReturns(t *testing.T) {
	src := ormPageSource(t, true, true, new([]any))
	byPosition, err := src.FetchData(GridDataRequest{Page: GridOffsetPageReq{StartIndex: 50, EndIndex: 52}})
	if err != nil {
		t.Fatal(err)
	}
	byCursor, err := src.FetchData(GridDataRequest{Page: GridCursorPageReq{Cursor: "310", Limit: 2}})
	if err != nil {
		t.Fatal(err)
	}
	want := GridDataResult{Rows: makeTestRows(2), RowCount: 7, HasMore: true, ReceivedCount: 2}
	if !reflect.DeepEqual(byPosition, want) {
		t.Errorf("by position = %+v, want %+v", byPosition, want)
	}
	want.NextCursor, want.PrevCursor = "640", "12"
	if !reflect.DeepEqual(byCursor, want) {
		t.Errorf("by cursor = %+v, want %+v", byCursor, want)
	}
}

// A request the app has no function for is an error, not a wrong page.
func TestGridOrmFetchWithoutFunction(t *testing.T) {
	for _, tc := range []struct {
		src  *GridOrmDataSource
		page GridPageRequest
		want string
	}{
		{ormPageSource(t, true, false, new([]any)), GridCursorPageReq{Limit: 3}, "FetchByCursor is not set"},
		{ormPageSource(t, false, true, new([]any)), GridOffsetPageReq{EndIndex: 3}, "FetchByPosition is not set"},
		{&GridOrmDataSource{Columns: testColumns()}, nil, "FetchByCursor is not set"},
	} {
		_, err := tc.src.FetchData(GridDataRequest{Page: tc.page})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%#v: error %v, want %q", tc.page, err, tc.want)
		}
	}
}

// The app appends its own values to Params, once for each query. The two
// queries must not write into the same array.
func TestGridOrmBuildSQLParamsAppend(t *testing.T) {
	parts, err := testOrmSource(t).BuildSQL(GridQueryState{QuickFilter: "x", Filters: []GridFilter{
		{ColID: "status", Op: "equals", Value: "active"}}})
	if err != nil {
		t.Fatal(err)
	}
	values := func(own ...any) []any { return append(parts.Params, own...) }
	page, before := values(640, 3), values(12, 4)
	n := len(parts.Params)
	if page[n] != 640 || before[n] != 12 {
		t.Errorf("first query has %v, second %v", page[n:], before[n:])
	}
	if n != strings.Count(parts.WhereSQL, "?") {
		t.Errorf("%d values for %q", n, parts.WhereSQL)
	}
}
