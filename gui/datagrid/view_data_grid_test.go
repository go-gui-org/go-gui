package datagrid

import (
	"testing"

	"github.com/go-gui-org/go-glyph"

	gg "github.com/go-gui-org/go-gui/gui"
)

// --- boolDefault ---

func TestBoolDefaultNilReturnsDefault(t *testing.T) {
	t.Parallel()
	if got := boolDefault(nil, true); !got {
		t.Error("nil pointer should return default true")
	}
	if got := boolDefault(nil, false); got {
		t.Error("nil pointer should return default false")
	}
}

func TestBoolDefaultNonNilReturnsValue(t *testing.T) {
	t.Parallel()
	if got := boolDefault(new(bool), true); got {
		t.Error("non-nil false should return false")
	}
	v := true
	if got := boolDefault(&v, false); !got {
		t.Error("non-nil true should return true")
	}
}

// --- ColorSet.Resolved, as the grid uses it ---

func TestDataGridResolveSetBaseBacksStates(t *testing.T) {
	t.Parallel()
	base := gg.RGB(1, 0, 0)
	themeHover := gg.RGB(0, 1, 0)
	got := gg.ColorSet{Base: base}.Resolved(gg.ColorSet{Hover: themeHover})
	if got.Hover != base {
		t.Errorf("Hover = %v, want Base %v", got.Hover, base)
	}
	if got.Click != base {
		t.Errorf("Click = %v, want Base %v", got.Click, base)
	}
	if got.Focus != base {
		t.Errorf("Focus = %v, want Base %v", got.Focus, base)
	}
}

func TestDataGridResolveSetExplicitStateWinsOverBase(t *testing.T) {
	t.Parallel()
	base := gg.RGB(1, 0, 0)
	hover := gg.RGB(0, 0, 1)
	got := gg.ColorSet{Base: base, Hover: hover}.Resolved(gg.ColorSet{})
	if got.Hover != hover {
		t.Errorf("Hover = %v, want explicit %v", got.Hover, hover)
	}
}

func TestDataGridResolveSetBorderBacksBorderFocus(t *testing.T) {
	t.Parallel()
	border := gg.RGB(0, 1, 0)
	got := gg.ColorSet{Border: border}.Resolved(gg.ColorSet{})
	if got.BorderFocus != border {
		t.Errorf("BorderFocus = %v, want Border %v", got.BorderFocus, border)
	}
}

func TestDataGridResolveSetThemeFillsUnset(t *testing.T) {
	t.Parallel()
	themeHover := gg.RGB(0, 1, 0)
	got := gg.ColorSet{}.Resolved(gg.ColorSet{Hover: themeHover})
	if got.Hover != themeHover {
		t.Errorf("Hover = %v, want theme %v", got.Hover, themeHover)
	}
	if got.Base.IsSet() {
		t.Errorf("Base = %v, want unset", got.Base)
	}
}

// --- dataGridRowID ---

func TestDataGridRowIDExplicit(t *testing.T) {
	t.Parallel()
	row := GridRow{ID: "abc", Cells: map[string]string{"x": "1"}}
	if got := dataGridRowID(row, 5); got != "abc" {
		t.Errorf("got %q, want %q", got, "abc")
	}
}

func TestDataGridRowIDAutoHash(t *testing.T) {
	t.Parallel()
	row := GridRow{Cells: map[string]string{"col": "val"}}
	got := dataGridRowID(row, 7)
	if got == "7" {
		t.Error("should use auto-hash, not index fallback")
	}
	if len(got) < 10 {
		t.Errorf("auto ID too short: %q", got)
	}
}

func TestDataGridRowIDIndexFallback(t *testing.T) {
	t.Parallel()
	row := GridRow{}
	if got := dataGridRowID(row, 42); got != "42" {
		t.Errorf("got %q, want %q", got, "42")
	}
}

// --- dataGridRowAutoID ---

func TestDataGridRowAutoIDStable(t *testing.T) {
	t.Parallel()
	row := GridRow{Cells: map[string]string{"a": "1", "b": "2"}}
	id1 := dataGridRowAutoID(row)
	id2 := dataGridRowAutoID(row)
	if id1 != id2 {
		t.Errorf("unstable: %q != %q", id1, id2)
	}
	if id1 == "" {
		t.Error("should not be empty")
	}
}

func TestDataGridRowAutoIDEmpty(t *testing.T) {
	t.Parallel()
	row := GridRow{Cells: map[string]string{}}
	if got := dataGridRowAutoID(row); got != "" {
		t.Errorf("empty cells should return empty, got %q", got)
	}
}

func TestDataGridRowAutoIDDifferentData(t *testing.T) {
	t.Parallel()
	r1 := GridRow{Cells: map[string]string{"a": "1"}}
	r2 := GridRow{Cells: map[string]string{"a": "2"}}
	if dataGridRowAutoID(r1) == dataGridRowAutoID(r2) {
		t.Error("different data should produce different IDs")
	}
}

// --- dataGridPageBounds ---

func TestDataGridPageBoundsNoPagination(t *testing.T) {
	t.Parallel()
	start, end, pageIdx, pageCount := dataGridPageBounds(10, 0, 0)
	if start != 0 || end != 10 {
		t.Errorf("range: got [%d,%d), want [0,10)", start, end)
	}
	if pageIdx != 0 || pageCount != 1 {
		t.Errorf("page: got idx=%d count=%d, want 0,1",
			pageIdx, pageCount)
	}
}

func TestDataGridPageBoundsFirstPage(t *testing.T) {
	t.Parallel()
	start, end, pageIdx, _ := dataGridPageBounds(25, 10, 0)
	if start != 0 || end != 10 || pageIdx != 0 {
		t.Errorf("first page: got start=%d end=%d idx=%d",
			start, end, pageIdx)
	}
}

func TestDataGridPageBoundsLastPage(t *testing.T) {
	t.Parallel()
	start, end, pageIdx, pageCount := dataGridPageBounds(25, 10, 2)
	if start != 20 || end != 25 {
		t.Errorf("last page range: got [%d,%d), want [20,25)",
			start, end)
	}
	if pageIdx != 2 || pageCount != 3 {
		t.Errorf("page: got idx=%d count=%d, want 2,3",
			pageIdx, pageCount)
	}
}

func TestDataGridPageBoundsClampsBeyondLast(t *testing.T) {
	t.Parallel()
	_, _, pageIdx, pageCount := dataGridPageBounds(25, 10, 99)
	if pageIdx != pageCount-1 {
		t.Errorf("should clamp to last page: got %d, want %d",
			pageIdx, pageCount-1)
	}
}

func TestDataGridPageBoundsZeroRows(t *testing.T) {
	t.Parallel()
	start, end, _, pageCount := dataGridPageBounds(0, 10, 0)
	if start != 0 || end != 0 || pageCount != 1 {
		t.Errorf("zero rows: got start=%d end=%d pages=%d",
			start, end, pageCount)
	}
}

// --- dataGridVisibleRangeForScroll ---

func TestDataGridVisibleRangeTop(t *testing.T) {
	t.Parallel()
	first, last := dataGridVisibleRangeForScroll(
		0, 100, dataGridRowGeom{rowHeight: 20},
		50, 0, 0)
	if first != 0 {
		t.Errorf("first: got %d, want 0", first)
	}
	// visibleRows = int(100/20)+1 = 6, last = 0+6 = 6
	if last != 6 {
		t.Errorf("last: got %d, want 6", last)
	}
}

func TestDataGridVisibleRangeMiddle(t *testing.T) {
	t.Parallel()
	// scrollY=200, rowHeight=20 → first row index = 10
	first, last := dataGridVisibleRangeForScroll(
		200, 100, dataGridRowGeom{rowHeight: 20},
		50, 0, 2)
	if first != 8 { // 10-2 buffer
		t.Errorf("first: got %d, want 8", first)
	}
	// last = 10+6+2 = 18
	if last != 18 {
		t.Errorf("last: got %d, want 18", last)
	}
}

func TestDataGridVisibleRangeBottom(t *testing.T) {
	t.Parallel()
	// scrollY large enough to push past end; 20 rows total
	first, last := dataGridVisibleRangeForScroll(
		1000, 100, dataGridRowGeom{rowHeight: 20},
		20, 0, 0)
	if last != 19 {
		t.Errorf("last should clamp to 19, got %d", last)
	}
	if first > last {
		t.Error("first should not exceed last")
	}
}

func TestDataGridVisibleRangeEmpty(t *testing.T) {
	t.Parallel()
	first, last := dataGridVisibleRangeForScroll(
		0, 100, dataGridRowGeom{rowHeight: 20},
		0, 0, 0)
	if first != 0 || last != -1 {
		t.Errorf("empty: got [%d,%d], want [0,-1]", first, last)
	}
}

// --- dataGridPresentationSignature ---

func TestDataGridPresentationSignatureStable(t *testing.T) {
	t.Parallel()
	cfg := &DataGridCfg{
		ID:   "g1",
		Rows: []GridRow{{Cells: map[string]string{"a": "1"}}},
	}
	cols := []GridColumnCfg{{ID: "a", Title: "A"}}
	idx := []int{0}
	s1 := dataGridPresentationSignature(cfg, cols, idx, nil, nil, nil, gg.CurrentLocale())
	s2 := dataGridPresentationSignature(cfg, cols, idx, nil, nil, nil, gg.CurrentLocale())
	if s1 != s2 {
		t.Errorf("unstable: %d != %d", s1, s2)
	}
}

func TestDataGridPresentationSignatureDiffers(t *testing.T) {
	t.Parallel()
	cfg1 := &DataGridCfg{
		ID:      "g1",
		GroupBy: []string{"a"},
		Rows:    []GridRow{{Cells: map[string]string{"a": "1"}}},
	}
	cfg2 := &DataGridCfg{
		ID:      "g1",
		GroupBy: []string{"a"},
		Rows:    []GridRow{{Cells: map[string]string{"a": "2"}}},
	}
	cols := []GridColumnCfg{{ID: "a", Title: "A"}}
	idx := []int{0}
	groupCols := []string{"a"}
	valueCols := []string{"a"}
	groupTitles := map[string]string{"a": "A"}
	s1 := dataGridPresentationSignature(cfg1, cols, idx, groupCols, valueCols, groupTitles, gg.CurrentLocale())
	s2 := dataGridPresentationSignature(cfg2, cols, idx, groupCols, valueCols, groupTitles, gg.CurrentLocale())
	if s1 == s2 {
		t.Error("different data should produce different signature")
	}
}

func TestDataGridPresentationSignatureFlatIgnoresCellValues(t *testing.T) {
	t.Parallel()
	cfg1 := &DataGridCfg{
		ID:   "g1",
		Rows: []GridRow{{ID: "r1", Cells: map[string]string{"a": "1"}}},
	}
	cfg2 := &DataGridCfg{
		ID:   "g1",
		Rows: []GridRow{{ID: "r1", Cells: map[string]string{"a": "2"}}},
	}
	cols := []GridColumnCfg{{ID: "a", Title: "A"}}
	idx := []int{0}
	s1 := dataGridPresentationSignature(cfg1, cols, idx, nil, nil, nil, gg.CurrentLocale())
	s2 := dataGridPresentationSignature(cfg2, cols, idx, nil, nil, nil, gg.CurrentLocale())
	if s1 != s2 {
		t.Error("flat presentation signature should ignore cell value changes")
	}
}

// --- dataGridBuildPresentation (via dataGridPresentationRows) ---

func TestDataGridBuildPresentationFlat(t *testing.T) {
	t.Parallel()
	cfg := &DataGridCfg{
		Rows: []GridRow{
			{ID: "r0", Cells: map[string]string{"a": "x"}},
			{ID: "r1", Cells: map[string]string{"a": "y"}},
		},
	}
	cols := []GridColumnCfg{{ID: "a", Title: "A"}}
	pres := dataGridPresentationRows(cfg, cols, []int{0, 1})
	if len(pres.Rows) != 2 {
		t.Fatalf("rows: got %d, want 2", len(pres.Rows))
	}
	for i, r := range pres.Rows {
		if r.Kind != dataGridDisplayRowData {
			t.Errorf("row %d: kind %d, want data", i, r.Kind)
		}
	}
}

func TestDataGridBuildPresentationGrouped(t *testing.T) {
	t.Parallel()
	cfg := &DataGridCfg{
		GroupBy: []string{"dept"},
		Rows: []GridRow{
			{ID: "r0", Cells: map[string]string{"dept": "eng"}},
			{ID: "r1", Cells: map[string]string{"dept": "eng"}},
			{ID: "r2", Cells: map[string]string{"dept": "sales"}},
		},
	}
	cols := []GridColumnCfg{{ID: "dept", Title: "Dept"}}
	pres := dataGridPresentationRows(cfg, cols, []int{0, 1, 2})

	headers := 0
	data := 0
	for _, r := range pres.Rows {
		switch r.Kind {
		case dataGridDisplayRowGroupHeader:
			headers++
		case dataGridDisplayRowData:
			data++
		}
	}
	if headers != 2 {
		t.Errorf("group headers: got %d, want 2", headers)
	}
	if data != 3 {
		t.Errorf("data rows: got %d, want 3", data)
	}
}

func TestDataGridBuildPresentationDetail(t *testing.T) {
	t.Parallel()
	cfg := &DataGridCfg{
		Rows: []GridRow{
			{ID: "r0", Cells: map[string]string{"a": "1"}},
			{ID: "r1", Cells: map[string]string{"a": "2"}},
		},
		DetailExpandedRowIDs: map[string]bool{"r0": true},
		DetailRowView: func(GridRow, *gg.Window) gg.View {
			return nil
		},
	}
	cols := []GridColumnCfg{{ID: "a", Title: "A"}}
	pres := dataGridPresentationRows(cfg, cols, []int{0, 1})

	details := 0
	for _, r := range pres.Rows {
		if r.Kind == dataGridDisplayRowDetail {
			details++
		}
	}
	if details != 1 {
		t.Errorf("detail rows: got %d, want 1", details)
	}
	if len(pres.Rows) != 3 {
		t.Errorf("total rows: got %d, want 3 (2 data + 1 detail)",
			len(pres.Rows))
	}
}

// --- dataGridGroupRanges ---

func TestDataGridGroupRanges(t *testing.T) {
	t.Parallel()
	rows := []GridRow{
		{Cells: map[string]string{"g": "A"}},
		{Cells: map[string]string{"g": "A"}},
		{Cells: map[string]string{"g": "B"}},
		{Cells: map[string]string{"g": "B"}},
		{Cells: map[string]string{"g": "B"}},
	}
	indices := []int{0, 1, 2, 3, 4}
	groupCols := []string{"g"}
	ranges := dataGridGroupRanges(rows, indices, groupCols, nil)

	// Group "A" starts at local 0, ends at local 1.
	if end, ok := ranges["0:0"]; !ok || end != 1 {
		t.Errorf("group A end: got %d ok=%v, want 1", end, ok)
	}
	// Group "B" starts at local 2, ends at local 4.
	if end, ok := ranges["0:2"]; !ok || end != 4 {
		t.Errorf("group B end: got %d ok=%v, want 4", end, ok)
	}
}

func TestDataGridGroupRangesEmpty(t *testing.T) {
	t.Parallel()
	ranges := dataGridGroupRanges(nil, nil, []string{"g"}, nil)
	if len(ranges) != 0 {
		t.Errorf("should be empty, got %d entries", len(ranges))
	}
}

// --- dataGridAggregateValue (compute aggregates) ---

func TestDataGridAggregateCount(t *testing.T) {
	t.Parallel()
	rows := []GridRow{
		{Cells: map[string]string{"v": "10"}},
		{Cells: map[string]string{"v": "20"}},
		{Cells: map[string]string{"v": "30"}},
	}
	agg := GridAggregateCfg{Op: GridAggregateCount}
	val, ok := dataGridAggregateValue(rows, testIdxRange(0, 2), agg, gg.CurrentLocale())
	if !ok || val != "3" {
		t.Errorf("count: got %q ok=%v, want '3'", val, ok)
	}
}

func TestDataGridAggregateSum(t *testing.T) {
	t.Parallel()
	rows := []GridRow{
		{Cells: map[string]string{"v": "10"}},
		{Cells: map[string]string{"v": "20"}},
		{Cells: map[string]string{"v": "30"}},
	}
	agg := GridAggregateCfg{ColID: "v", Op: GridAggregateSum}
	val, ok := dataGridAggregateValue(rows, testIdxRange(0, 2), agg, gg.CurrentLocale())
	if !ok || val != "60" {
		t.Errorf("sum: got %q ok=%v, want '60'", val, ok)
	}
}

func TestDataGridAggregateAvg(t *testing.T) {
	t.Parallel()
	rows := []GridRow{
		{Cells: map[string]string{"v": "10"}},
		{Cells: map[string]string{"v": "20"}},
		{Cells: map[string]string{"v": "30"}},
	}
	agg := GridAggregateCfg{ColID: "v", Op: GridAggregateAvg}
	val, ok := dataGridAggregateValue(rows, testIdxRange(0, 2), agg, gg.CurrentLocale())
	if !ok || val != "20" {
		t.Errorf("avg: got %q ok=%v, want '20'", val, ok)
	}
}

func TestDataGridAggregateMin(t *testing.T) {
	t.Parallel()
	rows := []GridRow{
		{Cells: map[string]string{"v": "30"}},
		{Cells: map[string]string{"v": "10"}},
		{Cells: map[string]string{"v": "20"}},
	}
	agg := GridAggregateCfg{ColID: "v", Op: GridAggregateMin}
	val, ok := dataGridAggregateValue(rows, testIdxRange(0, 2), agg, gg.CurrentLocale())
	if !ok || val != "10" {
		t.Errorf("min: got %q ok=%v, want '10'", val, ok)
	}
}

func TestDataGridAggregateMax(t *testing.T) {
	t.Parallel()
	rows := []GridRow{
		{Cells: map[string]string{"v": "10"}},
		{Cells: map[string]string{"v": "30"}},
		{Cells: map[string]string{"v": "20"}},
	}
	agg := GridAggregateCfg{ColID: "v", Op: GridAggregateMax}
	val, ok := dataGridAggregateValue(rows, testIdxRange(0, 2), agg, gg.CurrentLocale())
	if !ok || val != "30" {
		t.Errorf("max: got %q ok=%v, want '30'", val, ok)
	}
}

func TestDataGridAggregateNonNumeric(t *testing.T) {
	t.Parallel()
	rows := []GridRow{
		{Cells: map[string]string{"v": "abc"}},
	}
	agg := GridAggregateCfg{ColID: "v", Op: GridAggregateSum}
	_, ok := dataGridAggregateValue(rows, testIdxRange(0, 0), agg, gg.CurrentLocale())
	if ok {
		t.Error("non-numeric should return ok=false")
	}
}

// --- dataGridActiveRowIndex ---

func TestDataGridActiveRowIndexFound(t *testing.T) {
	t.Parallel()
	rows := []GridRow{
		{ID: "a"}, {ID: "b"}, {ID: "c"},
	}
	sel := GridSelection{ActiveRowID: "b"}
	if got := dataGridActiveRowIndex(rows, sel); got != 1 {
		t.Errorf("got %d, want 1", got)
	}
}

func TestDataGridActiveRowIndexMissing(t *testing.T) {
	t.Parallel()
	rows := []GridRow{{ID: "a"}, {ID: "b"}}
	sel := GridSelection{ActiveRowID: "z"}
	// Falls back to 0 when rows exist.
	if got := dataGridActiveRowIndex(rows, sel); got != 0 {
		t.Errorf("got %d, want 0 (fallback)", got)
	}
}

func TestDataGridActiveRowIndexEmpty(t *testing.T) {
	t.Parallel()
	sel := GridSelection{ActiveRowID: "x"}
	if got := dataGridActiveRowIndex(nil, sel); got != -1 {
		t.Errorf("got %d, want -1", got)
	}
}

func TestDataGridActiveRowIndexStrict(t *testing.T) {
	t.Parallel()
	rows := []GridRow{{ID: "a"}, {ID: "b"}}
	sel := GridSelection{ActiveRowID: "z"}
	if got := dataGridActiveRowIndexStrict(rows, sel); got != -1 {
		t.Errorf("strict missing: got %d, want -1", got)
	}
}

func TestDataGridActiveRowIndexSelectedFallback(t *testing.T) {
	t.Parallel()
	rows := []GridRow{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	sel := GridSelection{
		SelectedRowIDs: map[string]bool{"b": true, "c": true},
	}
	if got := dataGridActiveRowIndex(rows, sel); got != 1 {
		t.Errorf("got %d, want 1 (first selected)", got)
	}
}

// --- dataGridHasRowID ---

func TestDataGridHasRowIDFound(t *testing.T) {
	t.Parallel()
	rows := []GridRow{{ID: "a"}, {ID: "b"}}
	if !dataGridHasRowID(rows, "b") {
		t.Error("should find 'b'")
	}
}

func TestDataGridHasRowIDNotFound(t *testing.T) {
	t.Parallel()
	rows := []GridRow{{ID: "a"}, {ID: "b"}}
	if dataGridHasRowID(rows, "z") {
		t.Error("should not find 'z'")
	}
}

func TestDataGridHasRowIDEmpty(t *testing.T) {
	t.Parallel()
	rows := []GridRow{{ID: "a"}}
	if dataGridHasRowID(rows, "") {
		t.Error("empty rowID should return false")
	}
}

// --- dataGridPagerEnabled ---

func TestDataGridPagerEnabledTrue(t *testing.T) {
	t.Parallel()
	cfg := &DataGridCfg{PageSize: 10}
	if !dataGridPagerEnabled(cfg, 3) {
		t.Error("should be enabled with pageCount>1 and pageSize>0")
	}
}

func TestDataGridPagerEnabledSinglePage(t *testing.T) {
	t.Parallel()
	cfg := &DataGridCfg{PageSize: 10}
	if dataGridPagerEnabled(cfg, 1) {
		t.Error("should not be enabled with pageCount=1")
	}
}

func TestDataGridPagerEnabledZeroPageSize(t *testing.T) {
	t.Parallel()
	cfg := &DataGridCfg{PageSize: 0}
	if dataGridPagerEnabled(cfg, 5) {
		t.Error("should not be enabled with pageSize=0")
	}
}

// --- dataGridIndicatorTextStyle ---

func TestDataGridIndicatorTextStyleDimsAlpha(t *testing.T) {
	t.Parallel()
	base := gg.TextStyle{
		Color: gg.RGBA(200, 100, 50, 255),
		Size:  14,
	}
	got := dataGridIndicatorTextStyle(base)
	if got.Color.A != gg.CurrentTheme().TextStyleSecondary.Color.A {
		t.Errorf("alpha: got %d, want %d",
			got.Color.A, gg.CurrentTheme().TextStyleSecondary.Color.A)
	}
	if got.Color.R != 200 || got.Color.G != 100 || got.Color.B != 50 {
		t.Error("RGB channels should be preserved")
	}
	if got.Size != 14 {
		t.Errorf("size: got %f, want 14", got.Size)
	}
}

// --- DataGrid Disabled/Invisible propagation ---

func TestDataGridDisabledPropagates(t *testing.T) {
	t.Parallel()
	w := &gg.Window{}
	v := New(w, DataGridCfg{
		ID:       "dg1",
		Disabled: true,
		Columns:  []GridColumnCfg{{ID: "a", Title: "A"}},
		Rows:     []GridRow{{ID: "r0", Cells: map[string]string{"a": "1"}}},
	})
	layout := gg.GenerateViewLayout(v, w)
	if !layout.Shape.Disabled {
		t.Error("outer container should be disabled")
	}
}

func TestDataGridInvisiblePropagates(t *testing.T) {
	t.Parallel()
	w := &gg.Window{}
	v := New(w, DataGridCfg{
		ID:        "dg2",
		Invisible: true,
		Columns:   []GridColumnCfg{{ID: "a", Title: "A"}},
		Rows:      []GridRow{{ID: "r0", Cells: map[string]string{"a": "1"}}},
	})
	layout := gg.GenerateViewLayout(v, w)
	if !layout.Shape.Disabled {
		t.Error("invisible should be disabled")
	}
	if !layout.Shape.OverDraw {
		t.Error("invisible should be overdraw")
	}
}

func TestDataGridRowsData(t *testing.T) {
	t.Parallel()
	w := &gg.Window{}
	v := New(w, DataGridCfg{
		ID: "dg-rowsdata",
		RowsData: []map[string]string{
			{"name": "Alice", "age": "30"},
			{"name": "Bob", "age": "25"},
		},
	})
	layout := gg.GenerateViewLayout(v, w)
	if len(layout.Children) == 0 {
		t.Fatal("expected children")
	}
}

func TestDataGridRowsDataAutoColumns(t *testing.T) {
	t.Parallel()
	w := &gg.Window{}
	v := New(w, DataGridCfg{
		ID:       "dg-autocol",
		PageSize: 10,
		RowsData: []map[string]string{
			{"name": "Alice", "age": "30"},
		},
	})
	layout := gg.GenerateViewLayout(v, w)
	if len(layout.Children) == 0 {
		t.Fatal("expected children")
	}
}

func TestDataGridRowsDataPrecedence(t *testing.T) {
	t.Parallel()
	// RowsData takes precedence over Rows. DataSource still
	// wins over both.
	w := &gg.Window{}
	v := New(w, DataGridCfg{
		ID: "dg-prec",
		RowsData: []map[string]string{
			{"col": "value"},
		},
		Rows: []GridRow{{ID: "ignored", Cells: map[string]string{"x": "y"}}},
	})
	layout := gg.GenerateViewLayout(v, w)
	if len(layout.Children) == 0 {
		t.Fatal("expected children")
	}
}

func TestDataGridRowsDataDataSourceWins(t *testing.T) {
	t.Parallel()
	// DataSource takes precedence over RowsData.
	ds := NewInMemoryDataSource([]GridRow{
		{ID: "ds1", Cells: map[string]string{"name": "FromDS"}},
	})
	w := &gg.Window{}
	v := New(w, DataGridCfg{
		ID:         "dg-ds-wins",
		Columns:    []GridColumnCfg{{ID: "name", Title: "Name"}},
		DataSource: ds,
		RowsData: []map[string]string{
			{"name": "FromRowsData"},
		},
	})
	layout := gg.GenerateViewLayout(v, w)
	if len(layout.Children) == 0 {
		t.Fatal("expected children from DataSource")
	}
}

func TestDataGridRowsDataEmptyFirstRow(t *testing.T) {
	t.Parallel()
	w := &gg.Window{}
	v := New(w, DataGridCfg{
		ID: "dg-empty-first",
		RowsData: []map[string]string{
			{},
		},
	})
	layout := gg.GenerateViewLayout(v, w)
	// Empty first-row map means no auto-generated columns,
	// but a row should still be created.
	if len(layout.Children) == 0 {
		t.Fatal("expected children (empty-first-row)")
	}
}

// --- ID scoping (issue #519) ---

// A grid inside an ID-bearing panel keys its state on the effective ID,
// not the leaf. The check is the audit rather than a hand-read of one
// namespace: the grid owns column widths, presentation, CRUD and
// data-source state, and a missed resolve in any of them is the defect.
func TestDataGridStateKeysResolveUnderScope(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{})
	w.SetView(func(_ *gg.Window) gg.View {
		return gg.Column(gg.ContainerCfg{
			ID:      "detail",
			Sizing:  gg.FillFill,
			Content: []gg.View{scopedTestGrid(w)},
		})
	})

	if found := w.TestFindings(gg.DebugAll); len(found) != 0 {
		t.Fatalf("scoped grid must leave no unresolved state key, got %q", found)
	}
}

// The grid's own shape answers to the scoped name, which is what
// SetFocus and FindByID must be given.
func TestDataGridRootResolvesToEffectiveID(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{})
	w.SetView(func(_ *gg.Window) gg.View {
		return gg.Column(gg.ContainerCfg{
			ID:      "detail",
			Sizing:  gg.FillFill,
			Content: []gg.View{scopedTestGrid(w)},
		})
	})
	root := w.TestRender(nil)
	if root == nil {
		t.Fatal("render produced no layout")
	}

	if _, ok := root.FindByID("detail:grid"); !ok {
		t.Fatal("grid must be addressable by its effective ID")
	}
	if _, ok := root.FindByID("grid"); ok {
		t.Fatal("the bare leaf must no longer name the grid")
	}
}

// Two grids sharing one cfg.ID under different panels are distinct
// identities, which is the case the unresolved key silently merged.
func TestDataGridTwoScopesAreDistinct(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{})
	w.SetView(func(_ *gg.Window) gg.View {
		return gg.Column(gg.ContainerCfg{
			Sizing: gg.FillFill,
			Content: []gg.View{
				gg.Column(gg.ContainerCfg{ID: "left",
					Content: []gg.View{scopedTestGrid(w)}}),
				gg.Column(gg.ContainerCfg{ID: "right",
					Content: []gg.View{scopedTestGrid(w)}}),
			},
		})
	})

	if found := w.TestFindings(gg.DebugAll); len(found) != 0 {
		t.Fatalf("two scoped grids must not collide, got %q", found)
	}
}

// scopedTestGrid builds the same small grid for every scoping test, so
// a change to the fixture cannot make one of them pass for the wrong
// reason.
func scopedTestGrid(w *gg.Window) gg.View {
	return New(w, DataGridCfg{
		ID: "grid",
		Columns: []GridColumnCfg{
			{ID: "name", Title: "Name"},
		},
		Rows: []GridRow{
			{ID: "r1", Cells: map[string]string{"name": "one"}},
		},
	})
}

// The grid spells its child IDs absolutely, from its own resolved ID,
// because dataGridHeaderColIDFromLayoutID recovers a column by trimming
// that prefix back off. Identity is stamped during generation now, so
// this checks the stamp leaves an absolute leaf alone rather than
// joining the enclosing scope onto a name that already carries it.
func TestDataGridChildIDsAreNotJoinedTwice(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{})
	w.SetView(func(_ *gg.Window) gg.View {
		return gg.Column(gg.ContainerCfg{
			ID:      "detail",
			Sizing:  gg.FillFill,
			Content: []gg.View{scopedTestGrid(w)},
		})
	})
	root := w.TestRender(nil)
	if root == nil {
		t.Fatal("render produced no layout")
	}

	const header = "detail:grid:header:name"
	if _, ok := root.FindByID(header); !ok {
		t.Fatalf("header cell must be addressable as %q", header)
	}
	if _, ok := root.FindByID("detail:" + header); ok {
		t.Fatal("the enclosing scope was joined onto an absolute ID")
	}
}

// --- Fit grid in a narrow Fill column (issue #642) ---

// Columns plus scrollbar gutter and borders sum past a narrow panel,
// and a Fit grid sticks out of the column around it. A Fill-width
// grid stays inside: the scroll body absorbs the excess instead.
func TestFillWidthGridStaysInsideNarrowPanel(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{})
	defer w.Close()
	cfg := DataGridCfg{
		ID:     "grid",
		Sizing: gg.FillFit,
		Columns: []GridColumnCfg{
			{ID: "name", Title: "Name", Width: gg.SomeF(180)},
			{ID: "team", Title: "Team", Width: gg.SomeF(140)},
			{ID: "status", Title: "Status", Width: gg.SomeF(120)},
		},
		Rows: []GridRow{
			{ID: "r1", Cells: map[string]string{
				"name": "Ada", "team": "Core", "status": "Open",
			}},
		},
		ShowQuickFilter: true,
		ShowCRUDToolbar: true,
	}
	// Narrower than the columns plus gutter, so a Fit grid must
	// overflow it. Unpadded, so only the grid under test can fail.
	w.TestRender(func(*gg.Window) gg.View {
		return gg.Column(gg.ContainerCfg{
			ID:         "panel",
			Sizing:     gg.FixedFit,
			Width:      420,
			Padding:    gg.NoPadding,
			SizeBorder: gg.NoBorder,
			Content: []gg.View{
				gg.Column(gg.ContainerCfg{
					Sizing:     gg.FillFit,
					Padding:    gg.NoPadding,
					SizeBorder: gg.NoBorder,
					Spacing:    gg.SpacingPx(10),
					Content: []gg.View{
						gg.Text(gg.TextCfg{Text: "loading=false"}),
						New(w, cfg),
						gg.Text(gg.TextCfg{Text: "- foo"}),
					},
				}),
			},
		})
	})

	if found := w.TestFindings(gg.DebugLayoutInvariants); len(found) != 0 {
		t.Fatalf("fill-width grid must stay inside a narrow panel, got %q", found)
	}
}

type dataGridRenderTextMeasurer struct{}

func (dataGridRenderTextMeasurer) TextWidth(text string, _ gg.TextStyle) float32 {
	return float32(len(text)) * 8
}

func (dataGridRenderTextMeasurer) TextHeight(_ string, _ gg.TextStyle) float32 {
	return 16
}

func (dataGridRenderTextMeasurer) FontHeight(_ gg.TextStyle) float32 {
	return 16
}

func (dataGridRenderTextMeasurer) FontAscent(_ gg.TextStyle) float32 {
	return 12
}

func (dataGridRenderTextMeasurer) LayoutText(_ string, _ gg.TextStyle, _ float32) (glyph.Layout, error) {
	return glyph.Layout{Height: 16}, nil
}

func TestDataGridLongCellTextRenderIsClippedAfterEditingEnds(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{Width: 360, Height: 180})
	defer w.Close()
	w.SetTextMeasurer(dataGridRenderTextMeasurer{})

	value := "short"
	view := func(win *gg.Window) gg.View {
		return New(win, DataGridCfg{
			ID: "grid",
			Columns: []GridColumnCfg{
				{ID: "first", Title: "First", Width: gg.SomeF(90), Editable: true},
				{ID: "second", Title: "Second", Width: gg.SomeF(90)},
			},
			Rows: []GridRow{{ID: "r1", Cells: map[string]string{
				"first": value, "second": "NEXT",
			}}},
			OnCellEdit: func(GridCellEdit, gg.EventCtx) {},
		})
	}

	w.TestRender(view)
	editorID := dataGridCellEditorFocusID(&DataGridCfg{ID: "grid"}, 2, 0, 0)
	dataGridSetEditingRow("grid", "r1", w)
	w.SetFocus(editorID) // as a double-click does; it keeps the edit (#1489)
	edited := w.TestRender(nil)
	if _, ok := edited.FindByID(editorID); !ok {
		t.Fatalf("editing frame: editor %q not found", editorID)
	}

	const longValue = "this committed value is much wider than its cell"
	value = longValue
	dataGridClearEditingRow("grid", w)
	root := w.TestRender(nil)
	if _, ok := root.FindByID(editorID); ok {
		t.Fatalf("display frame: editor %q still present", editorID)
	}

	firstCell, ok := root.FindByID(gg.ScopeID("grid", "cell", "r1", "first"))
	if !ok {
		t.Fatal("first cell not found")
	}
	secondCell, ok := root.FindByID(gg.ScopeID("grid", "cell", "r1", "second"))
	if !ok {
		t.Fatal("second cell not found")
	}

	var activeClip gg.RenderCmd
	var longFound, nextFound bool
	for _, cmd := range w.Renderers() {
		if cmd.Kind == gg.RenderClip {
			activeClip = cmd
			continue
		}
		switch cmd.Text {
		case longValue:
			longFound = true
			if cmd.TextWidth <= activeClip.W {
				t.Fatalf("fixture does not overflow: text width %v, clip width %v", cmd.TextWidth, activeClip.W)
			}
			assertDataGridRenderClipInsideCell(t, activeClip, firstCell.Shape)
		case "NEXT":
			nextFound = true
			assertDataGridRenderClipInsideCell(t, activeClip, secondCell.Shape)
		}
	}
	if !longFound {
		t.Fatal("long committed value was not rendered")
	}
	if !nextFound {
		t.Fatal("neighboring cell value was not rendered")
	}
}

func TestDataGridEditingCellFocusRingIsNotClipped(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{Width: 360, Height: 180})
	defer w.Close()
	w.SetTextMeasurer(dataGridRenderTextMeasurer{})
	w.SetTheme(gg.ThemeDark)

	view := func(win *gg.Window) gg.View {
		return New(win, DataGridCfg{
			ID: "grid",
			Columns: []GridColumnCfg{
				{ID: "first", Title: "First", Width: gg.SomeF(90), Editable: true},
				{ID: "second", Title: "Second", Width: gg.SomeF(90)},
			},
			Rows: []GridRow{{ID: "r1", Cells: map[string]string{
				"first": "short", "second": "NEXT",
			}}},
			OnCellEdit: func(GridCellEdit, gg.EventCtx) {},
		})
	}

	w.TestRender(view)
	dataGridSetEditingRow("grid", "r1", w)
	editorID := dataGridCellEditorFocusID(&DataGridCfg{ID: "grid"}, 2, 0, 0)
	w.SetFocus(editorID)
	root := w.TestRender(nil)
	editor, ok := root.FindByID(editorID)
	if !ok {
		t.Fatalf("editing frame: editor %q not found", editorID)
	}

	var activeClip gg.RenderCmd
	for _, cmd := range w.Renderers() {
		if cmd.Kind == gg.RenderClip {
			activeClip = cmd
			continue
		}
		if cmd.Kind == gg.RenderShadow && dataGridRenderCmdMatchesShape(cmd, editor.Shape) {
			assertDataGridRenderRectInsideClip(t, cmd, activeClip)
			return
		}
	}
	t.Fatalf("focused editor %q emitted no RenderShadow command", editorID)
}

func dataGridRenderCmdMatchesShape(cmd gg.RenderCmd, shape *gg.Shape) bool {
	const epsilon = float32(0.01)
	return cmd.X >= shape.X-epsilon && cmd.X <= shape.X+epsilon &&
		cmd.Y >= shape.Y-epsilon && cmd.Y <= shape.Y+epsilon &&
		cmd.W >= shape.Width-epsilon && cmd.W <= shape.Width+epsilon &&
		cmd.H >= shape.Height-epsilon && cmd.H <= shape.Height+epsilon
}

func assertDataGridRenderRectInsideClip(t *testing.T, cmd, clip gg.RenderCmd) {
	t.Helper()
	if clip.Kind != gg.RenderClip || clip.W <= 0 || clip.H <= 0 {
		t.Fatalf("render command has no active non-empty clip: %+v", clip)
	}
	const epsilon = float32(0.01)
	if cmd.X < clip.X-epsilon || cmd.X+cmd.W > clip.X+clip.W+epsilon ||
		cmd.Y < clip.Y-epsilon || cmd.Y+cmd.H > clip.Y+clip.H+epsilon {
		t.Fatalf("render command (%v,%v %vx%v) is cut by clip (%v,%v %vx%v)",
			cmd.X, cmd.Y, cmd.W, cmd.H,
			clip.X, clip.Y, clip.W, clip.H)
	}
}

func assertDataGridRenderClipInsideCell(t *testing.T, clip gg.RenderCmd, cell *gg.Shape) {
	t.Helper()
	if clip.Kind != gg.RenderClip || clip.W <= 0 || clip.H <= 0 {
		t.Fatalf("text has no active non-empty clip: %+v", clip)
	}
	const epsilon = float32(0.01)
	if clip.X < cell.X-epsilon || clip.X+clip.W > cell.X+cell.Width+epsilon ||
		clip.Y < cell.Y-epsilon || clip.Y+clip.H > cell.Y+cell.Height+epsilon {
		t.Fatalf("clip (%v,%v %vx%v) escapes cell (%v,%v %vx%v)",
			clip.X, clip.Y, clip.W, clip.H,
			cell.X, cell.Y, cell.Width, cell.Height)
	}
}

// --- DataGrid FocusDisabled ---

func TestDataGridFocusableByDefault(t *testing.T) {
	t.Parallel()
	w := &gg.Window{}
	v := New(w, DataGridCfg{
		ID:      "dg-focus",
		Columns: []GridColumnCfg{{ID: "a", Title: "A"}},
		Rows:    []GridRow{{ID: "r0", Cells: map[string]string{"a": "1"}}},
	})
	layout := gg.GenerateViewLayout(v, w)
	if !layout.Shape.Focusable {
		t.Error("grid should be focusable by default")
	}
}

func TestDataGridFocusDisabledOptsOut(t *testing.T) {
	t.Parallel()
	w := &gg.Window{}
	v := New(w, DataGridCfg{
		ID:            "dg-nofocus",
		FocusDisabled: true,
		Columns:       []GridColumnCfg{{ID: "a", Title: "A"}},
		Rows:          []GridRow{{ID: "r0", Cells: map[string]string{"a": "1"}}},
	})
	layout := gg.GenerateViewLayout(v, w)
	if layout.Shape.Focusable {
		t.Error("FocusDisabled grid should not be focusable")
	}
}

// --- Load error display ---

func TestLoadErrorTextIsGeneric(t *testing.T) {
	// The on-screen status never carries backend detail: table
	// names and DSN fragments stay in state and callbacks.
	if got := dataGridLoadErrorText(); got != gg.CurrentLocale().StrLoadError {
		t.Errorf("load error text: got %q, want the generic locale string", got)
	}
}
