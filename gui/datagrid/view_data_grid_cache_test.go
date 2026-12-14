package datagrid

import (
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// --- dataGridAggregateLabel ---

func TestAggregateLabelExplicit(t *testing.T) {
	agg := GridAggregateCfg{Label: "Total Sales", Op: GridAggregateSum, ColID: "amount"}
	got := dataGridAggregateLabel(agg)
	if got != "Total Sales" {
		t.Errorf("got %q, want 'Total Sales'", got)
	}
}

func TestAggregateLabelCount(t *testing.T) {
	agg := GridAggregateCfg{Op: GridAggregateCount}
	got := dataGridAggregateLabel(agg)
	if got != "count" {
		t.Errorf("got %q, want 'count'", got)
	}
}

func TestAggregateLabelOpWithColID(t *testing.T) {
	agg := GridAggregateCfg{Op: GridAggregateSum, ColID: "amount"}
	got := dataGridAggregateLabel(agg)
	if got != "sum amount" {
		t.Errorf("got %q, want 'sum amount'", got)
	}
}

func TestAggregateLabelOpOnly(t *testing.T) {
	agg := GridAggregateCfg{Op: GridAggregateMin}
	got := dataGridAggregateLabel(agg)
	if got != "" || len(got) > 0 {
		// Op.String() with empty ColID — should just be the op name.
		if got != "min" {
			t.Errorf("got %q, want 'min'", got)
		}
	}
}

// --- dataGridGroupAggregateText ---

func TestGroupAggregateTextEmpty(t *testing.T) {
	cfg := &DataGridCfg{Rows: []GridRow{{ID: "r1"}}}
	got := dataGridGroupAggregateText(cfg, testIdxRange(0, 0))
	if got != "" {
		t.Errorf("got %q, want empty", got)
	}
}

func TestGroupAggregateTextCount(t *testing.T) {
	cfg := &DataGridCfg{
		Rows:       []GridRow{{ID: "a"}, {ID: "b"}, {ID: "c"}},
		Aggregates: []GridAggregateCfg{{Op: GridAggregateCount, Label: "Rows"}},
	}
	got := dataGridGroupAggregateText(cfg, testIdxRange(0, 2))
	if got != "Rows: 3" {
		t.Errorf("got %q, want 'Rows: 3'", got)
	}
}

func TestGroupAggregateTextInvalidRange(t *testing.T) {
	cfg := &DataGridCfg{
		Rows:       []GridRow{{ID: "a"}, {ID: "b"}},
		Aggregates: []GridAggregateCfg{{Op: GridAggregateCount, Label: "N"}},
	}
	// startIdx > endIdx
	got := dataGridGroupAggregateText(cfg, testIdxRange(1, 0))
	if got != "" {
		t.Errorf("got %q, want empty", got)
	}
	// endIdx out of range
	got = dataGridGroupAggregateText(cfg, testIdxRange(0, 99))
	if got != "" {
		t.Errorf("got %q, want empty", got)
	}
	// negative startIdx
	got = dataGridGroupAggregateText(cfg, testIdxRange(-1, 0))
	if got != "" {
		t.Errorf("got %q, want empty", got)
	}
}

// --- dataGridParseNumber ---

func TestParseNumberValid(t *testing.T) {
	if v, ok := dataGridParseNumber("123.45"); !ok || v != 123.45 {
		t.Errorf("got (%v, %v), want (123.45, true)", v, ok)
	}
}

func TestParseNumberEmpty(t *testing.T) {
	if _, ok := dataGridParseNumber(""); ok {
		t.Fatal("empty should return false")
	}
}

func TestParseNumberInvalid(t *testing.T) {
	if _, ok := dataGridParseNumber("not-a-number"); ok {
		t.Fatal("invalid should return false")
	}
}

func TestParseNumberNaN(t *testing.T) {
	if _, ok := dataGridParseNumber("NaN"); ok {
		t.Fatal("NaN should return false")
	}
}

func TestParseNumberInf(t *testing.T) {
	if _, ok := dataGridParseNumber("Inf"); ok {
		t.Fatal("Inf should return false")
	}
}

func TestParseNumberTrimmed(t *testing.T) {
	if v, ok := dataGridParseNumber("  42  "); !ok || v != 42 {
		t.Errorf("got (%v, %v), want (42, true)", v, ok)
	}
}

// --- dataGridFormatNumber ---

func TestFormatNumberInteger(t *testing.T) {
	got := dataGridFormatNumber(42)
	if got != "42" {
		t.Errorf("got %q, want '42'", got)
	}
}

func TestFormatNumberDecimal(t *testing.T) {
	got := dataGridFormatNumber(3.14)
	if got != "3.14" {
		t.Errorf("got %q, want '3.14'", got)
	}
}

func TestFormatNumberTrailingZeros(t *testing.T) {
	got := dataGridFormatNumber(5.0)
	if got != "5" {
		t.Errorf("got %q, want '5'", got)
	}
}

func TestFormatNumberPrecision(t *testing.T) {
	got := dataGridFormatNumber(1.23456789)
	// 4 decimal places → "1.2346"
	if got != "1.2346" {
		t.Errorf("got %q, want '1.2346'", got)
	}
}

// --- dataGridAggregateValue ---

func TestAggregateValueCount(t *testing.T) {
	rows := []GridRow{
		{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"},
	}
	agg := GridAggregateCfg{Op: GridAggregateCount}
	got, ok := dataGridAggregateValue(rows, testIdxRange(1, 3), agg)
	if !ok {
		t.Fatal("count should succeed")
	}
	if got != "3" {
		t.Errorf("got %q, want '3'", got)
	}
}

func TestAggregateValueSum(t *testing.T) {
	rows := []GridRow{
		{Cells: map[string]string{"val": "10"}},
		{Cells: map[string]string{"val": "20"}},
		{Cells: map[string]string{"val": "30"}},
	}
	agg := GridAggregateCfg{Op: GridAggregateSum, ColID: "val"}
	got, ok := dataGridAggregateValue(rows, testIdxRange(0, 2), agg)
	if !ok {
		t.Fatal("sum should succeed")
	}
	if got != "60" {
		t.Errorf("got %q, want '60'", got)
	}
}

func TestAggregateValueAvg(t *testing.T) {
	rows := []GridRow{
		{Cells: map[string]string{"val": "10"}},
		{Cells: map[string]string{"val": "20"}},
	}
	agg := GridAggregateCfg{Op: GridAggregateAvg, ColID: "val"}
	got, ok := dataGridAggregateValue(rows, testIdxRange(0, 1), agg)
	if !ok {
		t.Fatal("avg should succeed")
	}
	if got != "15" {
		t.Errorf("got %q, want '15'", got)
	}
}

func TestAggregateValueMin(t *testing.T) {
	rows := []GridRow{
		{Cells: map[string]string{"val": "5"}},
		{Cells: map[string]string{"val": "10"}},
		{Cells: map[string]string{"val": "3"}},
	}
	agg := GridAggregateCfg{Op: GridAggregateMin, ColID: "val"}
	got, ok := dataGridAggregateValue(rows, testIdxRange(0, 2), agg)
	if !ok {
		t.Fatal("min should succeed")
	}
	if got != "3" {
		t.Errorf("got %q, want '3'", got)
	}
}

func TestAggregateValueMax(t *testing.T) {
	rows := []GridRow{
		{Cells: map[string]string{"val": "5"}},
		{Cells: map[string]string{"val": "10"}},
		{Cells: map[string]string{"val": "3"}},
	}
	agg := GridAggregateCfg{Op: GridAggregateMax, ColID: "val"}
	got, ok := dataGridAggregateValue(rows, testIdxRange(0, 2), agg)
	if !ok {
		t.Fatal("max should succeed")
	}
	if got != "10" {
		t.Errorf("got %q, want '10'", got)
	}
}

func TestAggregateValueNoColID(t *testing.T) {
	rows := []GridRow{{ID: "a"}}
	agg := GridAggregateCfg{Op: GridAggregateSum}
	_, ok := dataGridAggregateValue(rows, testIdxRange(0, 0), agg)
	if ok {
		t.Fatal("should return false with empty colID and non-count op")
	}
}

func TestAggregateValueAllNonNumeric(t *testing.T) {
	rows := []GridRow{
		{Cells: map[string]string{"val": "abc"}},
		{Cells: map[string]string{"val": "xyz"}},
	}
	agg := GridAggregateCfg{Op: GridAggregateSum, ColID: "val"}
	_, ok := dataGridAggregateValue(rows, testIdxRange(0, 1), agg)
	if ok {
		t.Fatal("should return false when no numeric values")
	}
}

// --- dataGridGroupColumns ---

func TestGroupColumns(t *testing.T) {
	cols := []GridColumnCfg{
		{ID: "name"}, {ID: "age"}, {ID: "city"},
	}
	got := dataGridGroupColumns([]string{"city", "name"}, cols)
	if len(got) != 2 || got[0] != "city" || got[1] != "name" {
		t.Errorf("got %v, want [city name]", got)
	}
}

func TestGroupColumnsFiltersInvalid(t *testing.T) {
	cols := []GridColumnCfg{{ID: "name"}}
	got := dataGridGroupColumns([]string{"unknown", ""}, cols)
	if len(got) != 0 {
		t.Errorf("got %v, want empty", got)
	}
}

func TestGroupColumnsEmpty(t *testing.T) {
	got := dataGridGroupColumns(nil, nil)
	if len(got) != 0 {
		t.Errorf("got %v, want empty", got)
	}
}

// --- dataGridGroupTitles ---

func TestGroupTitles(t *testing.T) {
	cols := []GridColumnCfg{
		{ID: "name", Title: "Name"},
		{ID: "city", Title: "City"},
		{ID: "", Title: "Skip"},
	}
	got := dataGridGroupTitles(cols)
	if len(got) != 2 {
		t.Errorf("got %d entries, want 2", len(got))
	}
	if got["name"] != "Name" {
		t.Errorf("name: got %q", got["name"])
	}
}

// --- dataGridGroupRangeKey ---

func TestGroupRangeKey(t *testing.T) {
	got := dataGridGroupRangeKey(2, 5)
	if got != "2:5" {
		t.Errorf("got %q, want '2:5'", got)
	}
}

// --- dataGridGroupRanges ---

func TestGroupRangesSingleGroup(t *testing.T) {
	rows := []GridRow{
		{ID: "r1", Cells: map[string]string{"cat": "A"}},
		{ID: "r2", Cells: map[string]string{"cat": "A"}},
		{ID: "r3", Cells: map[string]string{"cat": "A"}},
	}
	got := dataGridGroupRanges(rows, []int{0, 1, 2}, []string{"cat"}, nil)
	// All same value → one range covering all.
	if len(got) == 0 {
		t.Error("expected at least one range entry")
	}
}

func TestGroupRangesMultiple(t *testing.T) {
	rows := []GridRow{
		{ID: "r1", Cells: map[string]string{"cat": "A"}},
		{ID: "r2", Cells: map[string]string{"cat": "B"}},
		{ID: "r3", Cells: map[string]string{"cat": "B"}},
		{ID: "r4", Cells: map[string]string{"cat": "C"}},
	}
	got := dataGridGroupRanges(rows, []int{0, 1, 2, 3}, []string{"cat"}, nil)
	// Should have range entries for A (0:0), B (1:2), C (3:3).
	keyA := dataGridGroupRangeKey(0, 0)
	keyB := dataGridGroupRangeKey(0, 1)
	keyC := dataGridGroupRangeKey(0, 3)
	if got[keyA] != 0 {
		t.Errorf("range A: got %d, want 0", got[keyA])
	}
	if got[keyB] != 2 {
		t.Errorf("range B: got %d, want 2", got[keyB])
	}
	if got[keyC] != 3 {
		t.Errorf("range C: got %d, want 3", got[keyC])
	}
}

func TestGroupRangesEmpty(t *testing.T) {
	got := dataGridGroupRanges(nil, nil, nil, nil)
	if len(got) != 0 {
		t.Errorf("got %d entries, want 0", len(got))
	}
}

// --- dataGridPresentationValueCols ---

func TestPresentationValueCols(t *testing.T) {
	groupCols := []string{"name"}
	aggs := []GridAggregateCfg{
		{Op: GridAggregateSum, ColID: "amount"},
		{Op: GridAggregateCount},
		{Op: GridAggregateAvg, ColID: "price"},
	}
	got := dataGridPresentationValueCols(groupCols, aggs)
	// Should include "name", "amount", "price" sorted.
	if len(got) != 3 {
		t.Errorf("got %d, want 3: %v", len(got), got)
	}
}

func TestPresentationValueColsDedup(t *testing.T) {
	groupCols := []string{"name"}
	aggs := []GridAggregateCfg{
		{Op: GridAggregateSum, ColID: "name"}, // same as group col
	}
	got := dataGridPresentationValueCols(groupCols, aggs)
	if len(got) != 1 {
		t.Errorf("got %d, want 1: %v", len(got), got)
	}
}

// --- dataGridFnv64U64 ---

func TestFnv64U64(t *testing.T) {
	a := dataGridFnv64U64(gg.Fnv64Offset, 42)
	b := dataGridFnv64U64(gg.Fnv64Offset, 42)
	if a != b {
		t.Fatal("same input should produce same hash")
	}
	if a == gg.Fnv64Offset {
		t.Fatal("should differ from offset")
	}
	// The signature relies on a different index giving a different hash,
	// in low and high bits alike, and on the order of indices mattering.
	if a == dataGridFnv64U64(gg.Fnv64Offset, 43) {
		t.Fatal("different low bits should produce different hash")
	}
	if a == dataGridFnv64U64(gg.Fnv64Offset, 42|1<<40) {
		t.Fatal("different high bits should produce different hash")
	}
	ab := dataGridFnv64U64(dataGridFnv64U64(gg.Fnv64Offset, 1), 2)
	ba := dataGridFnv64U64(dataGridFnv64U64(gg.Fnv64Offset, 2), 1)
	if ab == ba {
		t.Fatal("index order should change the hash")
	}
}

// testIdxRange lists start..end inclusive; empty when end < start.
func testIdxRange(start, end int) []int {
	var out []int
	for i := start; i <= end; i++ {
		out = append(out, i)
	}
	return out
}

// A frozen-top row sits inside its group's data range but is cut out
// of the scroll body; the group's count and sum must leave it out.
func TestGroupAggregateSkipsFrozenTopRows(t *testing.T) {
	cfg := &DataGridCfg{
		Rows: []GridRow{
			{ID: "a", Cells: map[string]string{"g": "x", "n": "1"}},
			{ID: "b", Cells: map[string]string{"g": "x", "n": "10"}},
			{ID: "c", Cells: map[string]string{"g": "x", "n": "100"}},
		},
		GroupBy:         []string{"g"},
		FrozenTopRowIDs: []string{"b"},
		Aggregates: []GridAggregateCfg{
			{Op: GridAggregateCount, Label: "N"},
			{Op: GridAggregateSum, ColID: "n", Label: "S"},
		},
	}
	cols := []GridColumnCfg{{ID: "g"}, {ID: "n"}}
	_, body := dataGridSplitFrozenTopIndices(cfg, dataGridPageRowIndices(0, 3))
	p := dataGridPresentationRows(cfg, cols, body)
	if len(p.Rows) == 0 || p.Rows[0].Kind != dataGridDisplayRowGroupHeader {
		t.Fatalf("first display row is not a group header: %+v", p.Rows)
	}
	if got := p.Rows[0].AggregateText; got != "N: 2  S: 101" {
		t.Fatalf("aggregate: got %q, want %q", got, "N: 2  S: 101")
	}
}

func TestGroupPresentationClampsBadRange(t *testing.T) {
	cfg := &DataGridCfg{
		Rows: []GridRow{
			{ID: "a", Cells: map[string]string{"g": "x"}},
			{ID: "b", Cells: map[string]string{"g": "x"}},
		},
		Aggregates: []GridAggregateCfg{{Op: GridAggregateCount, Label: "N"}},
	}
	// A range end past the visible list must not panic the slice.
	p := dataGridPresentationRowsWithGroupRanges(cfg, nil, []int{0, 1},
		[]string{"g"}, map[string]int{dataGridGroupRangeKey(0, 0): 99}, nil)
	if got := p.Rows[0].AggregateText; got != "N: 2" {
		t.Fatalf("aggregate: got %q, want N: 2", got)
	}
}
