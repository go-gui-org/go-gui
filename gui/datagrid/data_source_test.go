package datagrid

import (
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	gg "github.com/go-gui-org/go-gui/gui"
)

func makeTestRows(n int) []GridRow {
	rows := make([]GridRow, n)
	for i := range rows {
		rows[i] = GridRow{
			ID: string(rune('a' + i)),
			Cells: map[string]string{
				"name": string(rune('A' + i)),
				"val":  string(rune('0' + i)),
			},
		}
	}
	return rows
}

func TestInMemoryFetchAll(t *testing.T) {
	t.Parallel()
	src := NewInMemoryDataSource(makeTestRows(5))
	res, err := src.FetchData(GridDataRequest{
		Page: GridCursorPageReq{Limit: 100},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ReceivedCount != 5 {
		t.Fatalf("count = %d, want 5", res.ReceivedCount)
	}
	if res.HasMore {
		t.Fatal("HasMore should be false")
	}
	if res.RowCount != 5 {
		t.Fatalf("RowCount = %d, want 5", res.RowCount)
	}
}

func TestInMemoryFetchPaginationCursor(t *testing.T) {
	t.Parallel()
	src := NewInMemoryDataSource(makeTestRows(5))
	res, err := src.FetchData(GridDataRequest{
		Page: GridCursorPageReq{Limit: 2},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ReceivedCount != 2 {
		t.Fatalf("count = %d, want 2", res.ReceivedCount)
	}
	if !res.HasMore {
		t.Fatal("HasMore should be true")
	}
	if res.NextCursor == "" {
		t.Fatal("NextCursor should be set")
	}
	// Fetch next page.
	res2, err := src.FetchData(GridDataRequest{
		Page: GridCursorPageReq{
			Cursor: res.NextCursor, Limit: 2,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res2.ReceivedCount != 2 {
		t.Fatalf("page2 count = %d, want 2", res2.ReceivedCount)
	}
	if res2.Rows[0].ID != "c" {
		t.Fatalf("page2[0].ID = %q, want c", res2.Rows[0].ID)
	}
}

// Going back shows the pages that going forward showed. From a short
// last page, the page before started at a wrong row: one page length
// back is the page size, not the number of rows on the last page
// (#1578).
func TestInMemoryCursorBackFromShortPage(t *testing.T) {
	src := NewInMemoryDataSource(makeTestRows(7))
	fetch := func(cursor string) (firstID string, res GridDataResult) {
		t.Helper()
		res, err := src.FetchData(GridDataRequest{
			Page: GridCursorPageReq{Cursor: cursor, Limit: 3}})
		if err != nil || len(res.Rows) == 0 {
			t.Fatalf("fetch %q: %d rows, error %v", cursor, len(res.Rows), err)
		}
		return res.Rows[0].ID, res
	}
	first, res := fetch("")
	forward := []string{first}
	for res.NextCursor != "" {
		first, res = fetch(res.NextCursor)
		forward = append(forward, first)
	}
	if len(forward) != 3 || len(res.Rows) != 1 {
		t.Fatalf("7 rows by 3: %d pages, %d rows on the last, want 3 and 1",
			len(forward), len(res.Rows))
	}
	back := []string{first}
	for res.PrevCursor != "" {
		first, res = fetch(res.PrevCursor)
		back = append(back, first)
	}
	slices.Reverse(back)
	if !slices.Equal(back, forward) {
		t.Errorf("first rows going back = %v, going forward = %v", back, forward)
	}
}

func TestInMemoryFetchPaginationOffset(t *testing.T) {
	t.Parallel()
	src := NewInMemoryDataSource(makeTestRows(5))
	res, err := src.FetchData(GridDataRequest{
		Page: GridOffsetPageReq{StartIndex: 1, EndIndex: 3},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ReceivedCount != 2 {
		t.Fatalf("count = %d, want 2", res.ReceivedCount)
	}
	if res.Rows[0].ID != "b" {
		t.Fatalf("rows[0].ID = %q, want b", res.Rows[0].ID)
	}
}

func TestInMemoryFetchQuickFilter(t *testing.T) {
	t.Parallel()
	src := NewInMemoryDataSource(makeTestRows(5))
	res, err := src.FetchData(GridDataRequest{
		Query: GridQueryState{QuickFilter: "c"},
		Page:  GridCursorPageReq{Limit: 100},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ReceivedCount != 1 {
		t.Fatalf("count = %d, want 1", res.ReceivedCount)
	}
}

func TestInMemoryFetchSort(t *testing.T) {
	t.Parallel()
	src := NewInMemoryDataSource(makeTestRows(5))
	res, err := src.FetchData(GridDataRequest{
		Query: GridQueryState{
			Sorts: []GridSort{{ColID: "name", Dir: GridSortDesc}},
		},
		Page: GridCursorPageReq{Limit: 100},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Rows[0].Cells["name"] != "E" {
		t.Fatalf("first = %q, want E",
			res.Rows[0].Cells["name"])
	}
}

func TestInMemoryFetchMultiSort(t *testing.T) {
	t.Parallel()
	rows := []GridRow{
		{ID: "1", Cells: map[string]string{"a": "x", "b": "2"}},
		{ID: "2", Cells: map[string]string{"a": "x", "b": "1"}},
		{ID: "3", Cells: map[string]string{"a": "y", "b": "1"}},
	}
	src := NewInMemoryDataSource(rows)
	res, err := src.FetchData(GridDataRequest{
		Query: GridQueryState{
			Sorts: []GridSort{
				{ColID: "a", Dir: GridSortAsc},
				{ColID: "b", Dir: GridSortAsc},
			},
		},
		Page: GridCursorPageReq{Limit: 100},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Rows[0].ID != "2" {
		t.Fatalf("first = %q, want 2", res.Rows[0].ID)
	}
	if res.Rows[1].ID != "1" {
		t.Fatalf("second = %q, want 1", res.Rows[1].ID)
	}
}

func TestInMemoryFetchSortStableTies(t *testing.T) {
	t.Parallel()
	rows := []GridRow{
		{ID: "2", Cells: map[string]string{"name": "A"}},
		{ID: "1", Cells: map[string]string{"name": "A"}},
		{ID: "3", Cells: map[string]string{"name": "B"}},
	}
	src := NewInMemoryDataSource(rows)
	res, err := src.FetchData(GridDataRequest{
		Query: GridQueryState{
			Sorts: []GridSort{{ColID: "name", Dir: GridSortAsc}},
		},
		Page: GridCursorPageReq{Limit: 100},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Rows[0].ID != "2" || res.Rows[1].ID != "1" {
		t.Fatalf("tie order changed: got [%s %s], want [2 1]",
			res.Rows[0].ID, res.Rows[1].ID)
	}
}

func TestInMemoryFetchFilterEquals(t *testing.T) {
	t.Parallel()
	src := NewInMemoryDataSource(makeTestRows(5))
	res, err := src.FetchData(GridDataRequest{
		Query: GridQueryState{
			Filters: []GridFilter{
				{ColID: "name", Op: "equals", Value: "c"},
			},
		},
		Page: GridCursorPageReq{Limit: 100},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ReceivedCount != 1 {
		t.Fatalf("count = %d, want 1", res.ReceivedCount)
	}
	if res.Rows[0].ID != "c" {
		t.Fatalf("ID = %q, want c", res.Rows[0].ID)
	}
}

func TestInMemoryFetchFilterStartsWith(t *testing.T) {
	t.Parallel()
	rows := []GridRow{
		{ID: "1", Cells: map[string]string{"name": "Alpha"}},
		{ID: "2", Cells: map[string]string{"name": "Beta"}},
		{ID: "3", Cells: map[string]string{"name": "Apex"}},
	}
	src := NewInMemoryDataSource(rows)
	res, err := src.FetchData(GridDataRequest{
		Query: GridQueryState{
			Filters: []GridFilter{
				{ColID: "name", Op: "starts_with", Value: "al"},
			},
		},
		Page: GridCursorPageReq{Limit: 100},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ReceivedCount != 1 {
		t.Fatalf("count = %d, want 1", res.ReceivedCount)
	}
}

func TestInMemoryFetchFilterEndsWith(t *testing.T) {
	t.Parallel()
	rows := []GridRow{
		{ID: "1", Cells: map[string]string{"name": "Alpha"}},
		{ID: "2", Cells: map[string]string{"name": "Beta"}},
	}
	src := NewInMemoryDataSource(rows)
	res, err := src.FetchData(GridDataRequest{
		Query: GridQueryState{
			Filters: []GridFilter{
				{ColID: "name", Op: "ends_with", Value: "ta"},
			},
		},
		Page: GridCursorPageReq{Limit: 100},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ReceivedCount != 1 {
		t.Fatalf("count = %d, want 1", res.ReceivedCount)
	}
}

func TestInMemoryMutateCreate(t *testing.T) {
	t.Parallel()
	src := NewInMemoryDataSource(makeTestRows(3))
	res, err := src.MutateData(GridMutationRequest{
		Kind: GridMutationCreate,
		Rows: []GridRow{
			{ID: "new1", Cells: map[string]string{"name": "New"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Created) != 1 {
		t.Fatalf("created = %d, want 1", len(res.Created))
	}
	if len(src.Rows) != 4 {
		t.Fatalf("rows = %d, want 4", len(src.Rows))
	}
}

func TestInMemoryMutateCreateAutoID(t *testing.T) {
	t.Parallel()
	src := NewInMemoryDataSource(makeTestRows(2))
	res, err := src.MutateData(GridMutationRequest{
		Kind: GridMutationCreate,
		Rows: []GridRow{
			{Cells: map[string]string{"name": "Auto"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Created[0].ID == "" {
		t.Fatal("auto-generated ID should be non-empty")
	}
}

func TestInMemoryMutateUpdate(t *testing.T) {
	t.Parallel()
	src := NewInMemoryDataSource(makeTestRows(3))
	_, err := src.MutateData(GridMutationRequest{
		Kind: GridMutationUpdate,
		Rows: []GridRow{
			{ID: "b", Cells: map[string]string{"name": "Updated"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if src.Rows[1].Cells["name"] != "Updated" {
		t.Fatalf("name = %q", src.Rows[1].Cells["name"])
	}
}

func TestInMemoryMutateUpdateWithEdits(t *testing.T) {
	t.Parallel()
	src := NewInMemoryDataSource(makeTestRows(3))
	_, err := src.MutateData(GridMutationRequest{
		Kind: GridMutationUpdate,
		Edits: []GridCellEdit{
			{RowID: "a", ColID: "name", Value: "Edited"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if src.Rows[0].Cells["name"] != "Edited" {
		t.Fatalf("name = %q", src.Rows[0].Cells["name"])
	}
}

func TestInMemoryMutateUpdateWithEditsDeterministicOrder(t *testing.T) {
	t.Parallel()
	src := NewInMemoryDataSource(makeTestRows(3))
	res, err := src.MutateData(GridMutationRequest{
		Kind: GridMutationUpdate,
		Edits: []GridCellEdit{
			{RowID: "c", ColID: "name", Value: "Edited-C"},
			{RowID: "a", ColID: "name", Value: "Edited-A"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Updated) != 2 {
		t.Fatalf("updated len = %d, want 2", len(res.Updated))
	}
	if res.Updated[0].ID != "a" || res.Updated[1].ID != "c" {
		t.Fatalf("updated order = [%s %s], want [a c]",
			res.Updated[0].ID, res.Updated[1].ID)
	}
}

func TestInMemoryMutateDelete(t *testing.T) {
	t.Parallel()
	src := NewInMemoryDataSource(makeTestRows(5))
	res, err := src.MutateData(GridMutationRequest{
		Kind:   GridMutationDelete,
		RowIDs: []string{"b", "d"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.DeletedIDs) != 2 {
		t.Fatalf("deleted = %d, want 2", len(res.DeletedIDs))
	}
	if len(src.Rows) != 3 {
		t.Fatalf("rows = %d, want 3", len(src.Rows))
	}
}

func TestAbortSignal(t *testing.T) {
	t.Parallel()
	ctrl := gg.NewGridAbortController()
	if ctrl.Signal.IsAborted() {
		t.Fatal("should not be aborted initially")
	}
	ctrl.Abort()
	if !ctrl.Signal.IsAborted() {
		t.Fatal("should be aborted after Abort()")
	}
}

func TestAbortSignalNil(t *testing.T) {
	t.Parallel()
	var s *gg.GridAbortSignal
	if s.IsAborted() {
		t.Fatal("nil signal should not be aborted")
	}
}

func TestAbortCheckFetch(t *testing.T) {
	t.Parallel()
	src := NewInMemoryDataSource(makeTestRows(3))
	ctrl := gg.NewGridAbortController()
	ctrl.Abort()
	_, err := src.FetchData(GridDataRequest{
		Page:   GridCursorPageReq{Limit: 100},
		Signal: ctrl.Signal,
	})
	if err == nil {
		t.Fatal("expected abort error")
	}
}

func TestGridQuerySignatureStability(t *testing.T) {
	t.Parallel()
	q := GridQueryState{
		QuickFilter: "test",
		Sorts: []GridSort{
			{ColID: "name", Dir: GridSortAsc},
		},
		Filters: []GridFilter{
			{ColID: "status", Op: "equals", Value: "active"},
		},
	}
	h1 := gridQuerySignature(q)
	h2 := gridQuerySignature(q)
	if h1 != h2 {
		t.Fatalf("unstable: %d != %d", h1, h2)
	}
}

func TestGridQuerySignatureFilterOrderIndependent(t *testing.T) {
	t.Parallel()
	q1 := GridQueryState{
		Filters: []GridFilter{
			{ColID: "a", Op: "eq", Value: "1"},
			{ColID: "b", Op: "eq", Value: "2"},
		},
	}
	q2 := GridQueryState{
		Filters: []GridFilter{
			{ColID: "b", Op: "eq", Value: "2"},
			{ColID: "a", Op: "eq", Value: "1"},
		},
	}
	if gridQuerySignature(q1) != gridQuerySignature(q2) {
		t.Fatal("filter order should not affect signature")
	}
}

func TestGridQuerySignatureSortOrderDependent(t *testing.T) {
	t.Parallel()
	q1 := GridQueryState{
		Sorts: []GridSort{
			{ColID: "a"}, {ColID: "b"},
		},
	}
	q2 := GridQueryState{
		Sorts: []GridSort{
			{ColID: "b"}, {ColID: "a"},
		},
	}
	if gridQuerySignature(q1) == gridQuerySignature(q2) {
		t.Fatal("sort order should affect signature")
	}
}

// The in-memory source reads its own cursors and no others: digits may
// be a row ID of the app (#1578).
func TestInMemoryCursorsOfItsOwn(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		cursor string
		want   int
		ok     bool
	}{
		{dataGridSourceCursorFromIndex(42), 42, true},
		{"", 0, true},
		{"640", 0, false},
		{"id:640", 0, false},
		{"i:", 0, false},
		{"i:x", 0, false},
	} {
		got, ok := dataGridSourceCursorToIndexOpt(tc.cursor)
		if got != tc.want || ok != tc.ok {
			t.Errorf("cursor %q = %d, %v, want %d, %v", tc.cursor, got, ok, tc.want, tc.ok)
		}
		_, err := NewInMemoryDataSource(makeTestRows(50)).FetchData(
			GridDataRequest{Page: GridCursorPageReq{Cursor: tc.cursor, Limit: 3}})
		if (err == nil) != tc.ok {
			t.Errorf("fetch from cursor %q: error %v", tc.cursor, err)
		}
	}
}

func TestDataGridRowID(t *testing.T) {
	t.Parallel()
	r := GridRow{ID: "x"}
	if dataGridRowID(r, 5) != "x" {
		t.Fatal("should use ID")
	}
	r2 := GridRow{}
	if dataGridRowID(r2, 5) != "5" {
		t.Fatal("should use index")
	}
}

func TestRowCountUnknown(t *testing.T) {
	t.Parallel()
	src := NewInMemoryDataSource(makeTestRows(3))
	src.RowCountKnown = false
	res, err := src.FetchData(GridDataRequest{
		Page: GridCursorPageReq{Limit: 100},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.RowCount != -1 {
		t.Fatalf("RowCount = %d, want -1", res.RowCount)
	}
}

func TestInMemoryConcurrentFetchMutate(t *testing.T) {
	t.Parallel()
	src := NewInMemoryDataSource(makeTestRows(20))
	var stop atomic.Bool
	var wg sync.WaitGroup
	wg.Go(func() {
		for !stop.Load() {
			_, err := src.FetchData(GridDataRequest{
				Page: GridCursorPageReq{Limit: 10},
			})
			if err != nil {
				t.Errorf("fetch error: %v", err)
				return
			}
			runtime.Gosched()
		}
	})

	wg.Go(func() {
		for i := range 200 {
			_, err := src.MutateData(GridMutationRequest{
				Kind: GridMutationUpdate,
				Edits: []GridCellEdit{
					{RowID: "a", ColID: "name", Value: strconv.Itoa(i)},
				},
			})
			if err != nil {
				t.Errorf("mutate error: %v", err)
				return
			}
		}
		stop.Store(true)
	})

	wg.Wait()
}

// --- GridPageRequest interface ---

func TestGridPageRequestInterface(t *testing.T) {
	t.Parallel()
	// Compile-time check: both types satisfy GridPageRequest.
	var _ GridPageRequest = GridCursorPageReq{}
	var _ GridPageRequest = GridOffsetPageReq{}
}

// --- dataGridSourceSleepWithAbort ---

func TestSourceSleepWithAbortZeroMs(t *testing.T) {
	t.Parallel()
	// 0 ms → immediate abort check; returns nil when no signal.
	err := dataGridSourceSleepWithAbort(nil, 0)
	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestSourceSleepWithAbortNilSignal(t *testing.T) {
	t.Parallel()
	err := dataGridSourceSleepWithAbort(nil, 1)
	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

// --- dataGridSourceSleepWithAbort latency cap ---

func TestSourceSleepWithAbort_ExcessiveLatencyCapped(t *testing.T) {
	t.Parallel()
	// ms=120_000 should be capped to 60_000 internally.
	// Use an aborted signal so the loop exits immediately.
	ctrl := gg.NewGridAbortController()
	ctrl.Abort()
	start := time.Now()
	err := dataGridSourceSleepWithAbort(ctrl.Signal, 120_000)
	elapsed := time.Since(start)
	if err == nil {
		t.Error("expected errGridAborted, got nil")
	}
	// Capped — should return almost immediately via abort check.
	if elapsed > time.Second {
		t.Errorf("sleep took %v, expected <1s", elapsed)
	}
}

// --- GridPageRequest nil handling ---

func TestInMemoryDataSource_NilPageRequest(t *testing.T) {
	t.Parallel()
	ds := NewInMemoryDataSource([]GridRow{
		{ID: "a", Cells: map[string]string{"x": "1"}},
	})
	result, err := ds.FetchData(GridDataRequest{
		Page: nil, // nil interface
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(result.Rows))
	}
}

// --- GridAggregateOp.String ---

func TestGridAggregateOp_String(t *testing.T) {
	t.Parallel()
	cases := []struct {
		op   GridAggregateOp
		want string
	}{
		{GridAggregateCount, "count"},
		{GridAggregateSum, "sum"},
		{GridAggregateAvg, "avg"},
		{GridAggregateMin, "min"},
		{GridAggregateMax, "max"},
		{GridAggregateOp(99), "unknown"},
	}
	for _, c := range cases {
		got := c.op.String()
		if got != c.want {
			t.Errorf("GridAggregateOp(%d).String() = %q, want %q",
				c.op, got, c.want)
		}
	}
}

func TestApplyQueryCapsFilterCount(t *testing.T) {
	rows := []GridRow{{ID: "r", Cells: map[string]string{"a": "x"}}}
	filters := make([]GridFilter, 0, dataGridMaxLocalFilterCount+1)
	for range dataGridMaxLocalFilterCount {
		filters = append(filters, GridFilter{ColID: "a", Op: "contains", Value: "x"})
	}
	// 101st filter rejects the row: honored, it would filter
	// everything out; capped, the row survives.
	filters = append(filters, GridFilter{ColID: "a", Op: "equals", Value: "zzz"})
	got := dataGridSourceApplyQuery(rows, GridQueryState{Filters: filters})
	if len(got) != 1 {
		t.Fatalf("capped query matched %d rows, want 1", len(got))
	}
}

func TestApplyQueryTruncatesLongQuickFilter(t *testing.T) {
	cell := strings.Repeat("y", dataGridMaxQuickFilterLen)
	rows := []GridRow{{ID: "r", Cells: map[string]string{"a": cell}}}
	// 600-char needle truncated to the 500-char cell: contains
	// matches. Untruncated, the longer needle could never match.
	got := dataGridSourceApplyQuery(rows, GridQueryState{
		QuickFilter: strings.Repeat("y", dataGridMaxQuickFilterLen+100),
	})
	if len(got) != 1 {
		t.Fatalf("truncated query matched %d rows, want 1", len(got))
	}
}

func TestApplyUpdateErrorMentionsPosition(t *testing.T) {
	rows := &[]GridRow{{ID: "r", Cells: map[string]string{"a": "1"}}}
	_, err := dataGridSourceApplyUpdate(rows, nil,
		[]GridCellEdit{{RowID: "", ColID: "a", Value: "v"}})
	if err == nil {
		t.Fatal("expected error for empty row id")
	}
	if !strings.Contains(err.Error(), "edit 0") {
		t.Errorf("error %q should name the edit position", err.Error())
	}
}
