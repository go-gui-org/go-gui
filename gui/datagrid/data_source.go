package datagrid

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	gg "github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/internal/textfold"
)

const dataGridSourceMaxPageLimit = 10000

// GridDataRequest is the request payload for FetchData.
type GridDataRequest struct {
	Page      GridPageRequest
	Signal    *gg.GridAbortSignal
	Query     GridQueryState
	GridID    string
	RequestID uint64
	// dates names the grid's date columns. The grid sets it; a request
	// built anywhere else leaves it empty (#1522).
	dates dataGridDateQuery
}

// GridDataResult is the response from FetchData.
type GridDataResult struct {
	NextCursor    string
	PrevCursor    string
	Rows          []GridRow
	RowCount      int // -1 when unknown
	ReceivedCount int
	HasMore       bool
}

// GridDataCapabilities describes what a data source supports.
type GridDataCapabilities struct {
	SupportsCursorPagination bool
	SupportsOffsetPagination bool
	SupportsNumberedPages    bool
	RowCountKnown            bool
	SupportsCreate           bool
	SupportsUpdate           bool
	SupportsDelete           bool
	SupportsBatchDelete      bool
}

// GridMutationRequest holds everything the user changed before pressing
// Save. The grid calls MutateData once per Save, so a source can save it
// in one transaction (#1578).
type GridMutationRequest struct {
	Signal *gg.GridAbortSignal
	Query  GridQueryState
	GridID string
	// NewRows are the rows the user added. Their IDs are temporary.
	NewRows []GridRow
	// Edits are the cells the user changed, in rows that exist.
	Edits []GridCellEdit
	// EditedRows are the rows of Edits as a whole, for a source that
	// saves whole rows. A cell that is not in Edits can be out of date.
	EditedRows []GridRow
	// DeletedIDs are the IDs of the rows the user deleted.
	DeletedIDs []string
	RequestID  uint64
}

// GridMutationResult is what MutateData returns when everything is
// saved. A source that cannot save everything saves nothing and returns
// an error.
type GridMutationResult struct {
	// Created are the NewRows in the same order, with their real IDs.
	Created []GridRow
}

// DataGridDataSource is the interface for grid data providers.
//
//nolint:revive // DataGrid prefix intentional
type DataGridDataSource interface {
	Capabilities() GridDataCapabilities
	FetchData(req GridDataRequest) (GridDataResult, error)
	MutateData(req GridMutationRequest) (GridMutationResult, error)
}

// InMemoryDataSource implements DataGridDataSource using an
// in-memory row slice.
type InMemoryDataSource struct {
	Rows           []GridRow
	DefaultLimit   int
	LatencyMs      int
	mu             sync.RWMutex
	RowCountKnown  bool
	SupportsCursor bool
	SupportsOffset bool
}

// NewInMemoryDataSource creates an InMemoryDataSource with
// sensible defaults.
func NewInMemoryDataSource(rows []GridRow) *InMemoryDataSource {
	return &InMemoryDataSource{
		Rows:           rows,
		DefaultLimit:   100,
		RowCountKnown:  true,
		SupportsCursor: true,
		SupportsOffset: true,
	}
}

// Capabilities returns the supported operations for in-memory data.
// exportaudit:keep — exported DataSource interface method
func (s *InMemoryDataSource) Capabilities() GridDataCapabilities {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return GridDataCapabilities{
		SupportsCursorPagination: s.SupportsCursor,
		SupportsOffsetPagination: s.SupportsOffset,
		SupportsNumberedPages:    s.SupportsOffset,
		RowCountKnown:            s.RowCountKnown,
		SupportsCreate:           true,
		SupportsUpdate:           true,
		SupportsDelete:           true,
		SupportsBatchDelete:      true,
	}
}

// FetchData returns paginated rows from in-memory storage.
// exportaudit:keep — exported DataSource interface method
func (s *InMemoryDataSource) FetchData(req GridDataRequest) (GridDataResult, error) {
	if err := dataGridSourceSleepWithAbort(req.Signal, s.LatencyMs); err != nil {
		return GridDataResult{}, err
	}
	s.mu.RLock()
	rows := make([]GridRow, len(s.Rows))
	copy(rows, s.Rows)
	defaultLimit := s.DefaultLimit
	rowCountKnown := s.RowCountKnown
	s.mu.RUnlock()
	// Unlocked from here: mutations replace cell maps rather than
	// editing in place, so the copied slice header sees a stable
	// snapshot while sorts and filters run without blocking
	// writers (or parallel fetches) on the read lock.
	// latencyMs=0: sleep already applied above; inner call
	// degenerates to abort-check only.
	return dataGridSourceInMemoryFetch(
		rows, defaultLimit, 0, rowCountKnown, req)
}

// MutateData saves the changes into Rows: all of them, or none and an
// error.
// exportaudit:keep — exported DataSource interface method
func (s *InMemoryDataSource) MutateData(req GridMutationRequest) (GridMutationResult, error) {
	if err := dataGridSourceSleepWithAbort(req.Signal, s.LatencyMs); err != nil {
		return GridMutationResult{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return dataGridSourceInMemoryMutate(&s.Rows, req)
}

func dataGridSourceInMemoryFetch(
	rows []GridRow, defaultLimit, latencyMs int,
	rowCountKnown bool, req GridDataRequest,
) (GridDataResult, error) {
	if err := dataGridSourceSleepWithAbort(req.Signal, latencyMs); err != nil {
		return GridDataResult{}, err
	}
	filtered := dataGridSourceApplyQueryDates(rows, req.Query, &req.dates)
	limit := max(1, min(dataGridSourceMaxPageLimit,
		nonZero(defaultLimit, 100)))
	var start, end int
	switch p := req.Page.(type) {
	case GridCursorPageReq:
		first, ok := dataGridSourceCursorToIndexOpt(p.Cursor)
		if !ok {
			return GridDataResult{}, fmt.Errorf(
				"in-memory source: cursor %q is not one of its own, such as \"i:50\" for position 50", p.Cursor)
		}
		s := min(len(filtered), first)
		limit = max(1, min(dataGridSourceMaxPageLimit,
			nonZero(p.Limit, limit)))
		start, end = s, min(len(filtered), s+limit)
	case GridOffsetPageReq:
		start, end = dataGridSourceOffsetBounds(
			p.StartIndex, p.EndIndex, len(filtered), limit)
	default:
		start, end = 0, min(len(filtered), limit)
	}
	page := make([]GridRow, end-start)
	copy(page, filtered[start:end])
	if err := gridAbortCheck(req.Signal); err != nil {
		return GridDataResult{}, err
	}
	_, isCursor := req.Page.(GridCursorPageReq)
	rc := -1
	if rowCountKnown {
		rc = len(filtered)
	}
	var nextCursor, prevCursor string
	if isCursor && end < len(filtered) {
		nextCursor = dataGridSourceCursorFromIndex(end)
	}
	if isCursor {
		// A page back is limit rows, also from a short last page.
		prevCursor = dataGridSourcePrevCursor(start, limit)
	}
	return GridDataResult{
		Rows:          page,
		NextCursor:    nextCursor,
		PrevCursor:    prevCursor,
		RowCount:      rc,
		HasMore:       end < len(filtered),
		ReceivedCount: len(page),
	}, nil
}

func dataGridSourceInMemoryMutate(rows *[]GridRow, req GridMutationRequest) (GridMutationResult, error) {
	// On a copy: an error halfway leaves the rows as they were.
	work := slices.Clone(*rows)
	created, err := dataGridSourceApplyCreate(&work, req.NewRows)
	if err != nil {
		return GridMutationResult{}, err
	}
	if err := dataGridSourceApplyEdits(work, req.Edits); err != nil {
		return GridMutationResult{}, err
	}
	dataGridSourceApplyDelete(&work, req.DeletedIDs)
	if err := gridAbortCheck(req.Signal); err != nil {
		return GridMutationResult{}, err
	}
	*rows = work
	return GridMutationResult{Created: created}, nil
}

// dataGridSourceOffsetBounds clamps start/end to [0,total]
// and falls back to defaultLimit when the range is empty.
func dataGridSourceOffsetBounds(
	startIndex, endIndex, total, defaultLimit int,
) (int, int) {
	start := max(0, min(total, startIndex))
	end := max(start, min(total, endIndex))
	if end <= start {
		end = min(total, start+defaultLimit)
	}
	return start, end
}

var errGridAborted = errors.New("grid: request aborted")

func gridAbortCheck(signal *gg.GridAbortSignal) error {
	if signal.IsAborted() {
		return errGridAborted
	}
	return nil
}

func dataGridSourceSleepWithAbort(
	signal *gg.GridAbortSignal, ms int,
) error {
	if ms <= 0 {
		return gridAbortCheck(signal)
	}
	// Cap to prevent near-infinite sleep from a misconfigured
	// LatencyMs. 60s is more than any reasonable test simulation.
	if ms > 60_000 {
		ms = 60_000
	}
	remaining := ms
	for remaining > 0 {
		if err := gridAbortCheck(signal); err != nil {
			return err
		}
		step := min(remaining, 20)
		time.Sleep(time.Duration(step) * time.Millisecond)
		remaining -= step
	}
	return gridAbortCheck(signal)
}

func dataGridSourceCursorFromIndex(index int) string {
	return "i:" + strconv.Itoa(max(0, index))
}

func dataGridSourcePrevCursor(start, pageSize int) string {
	if start <= 0 {
		return ""
	}
	return dataGridSourceCursorFromIndex(
		max(0, start-pageSize))
}

// dataGridSourceCursorToIndexOpt reads a cursor that go-gui made:
// "i:" and a row position, or empty for the first page. Any other cursor
// belongs to the app, digits too: "640" may be a row ID (#1578).
func dataGridSourceCursorToIndexOpt(cursor string) (int, bool) {
	trimmed := strings.TrimSpace(cursor)
	if trimmed == "" {
		return 0, true
	}
	if strings.HasPrefix(trimmed, "i:") {
		val := trimmed[2:]
		if !dataGridSourceIsDecimal(val) {
			return 0, false
		}
		n, _ := strconv.Atoi(val)
		return max(0, n), true
	}
	return 0, false
}

func dataGridSourceIsDecimal(input string) bool {
	if input == "" {
		return false
	}
	for i := range len(input) {
		if input[i] < '0' || input[i] > '9' {
			return false
		}
	}
	return true
}

// dataGridSourceApplyQuery filters and sorts rows in memory, with
// every column's values as text.
func dataGridSourceApplyQuery(
	rows []GridRow, query GridQueryState,
) []GridRow {
	return dataGridSourceApplyQueryDates(rows, query, &dataGridDateQuery{})
}

// dataGridSourceApplyQueryDates filters and sorts rows in memory.
// The columns dates names are date columns: a filter also matches
// their shown date, and a sort orders them by day (#1522).
// Mirrors the ORM guards: over-long quick filters are truncated
// and filter lists capped, so a pasted megabyte cannot wedge the
// per-keystroke path the way the ORM path already prevents.
func dataGridSourceApplyQueryDates(
	rows []GridRow, query GridQueryState, dates *dataGridDateQuery,
) []GridRow {
	if len(query.QuickFilter) > dataGridMaxQuickFilterLen {
		query.QuickFilter = dataGridTruncateRunes(query.QuickFilter, dataGridMaxQuickFilterLen)
	}
	if len(query.Filters) > dataGridMaxLocalFilterCount {
		query.Filters = query.Filters[:dataGridMaxLocalFilterCount]
	}
	if query.QuickFilter == "" && len(query.Filters) == 0 &&
		len(query.Sorts) == 0 {
		return rows
	}
	hasFilters := query.QuickFilter != "" ||
		len(query.Filters) > 0
	var filtered []GridRow
	if hasFilters {
		needle := textfold.Fold(query.QuickFilter)
		dm := newDataGridDateMatcher(dates)
		folded := make([]gridFilterFolded, len(query.Filters))
		for i, f := range query.Filters {
			folded[i] = gridFilterFolded{
				colID: f.ColID,
				op:    f.Op,
				value: textfold.Fold(f.Value),
			}
			if dm != nil {
				folded[i].day = dates.filterDay(f.ColID, f.Op, folded[i].value)
			}
		}
		filtered = make([]GridRow, 0, len(rows))
		for _, row := range rows {
			if dataGridSourceRowMatchesQuery(
				row, needle, folded, dm) {
				filtered = append(filtered, row)
			}
		}
	} else {
		filtered = rows
	}
	if len(query.Sorts) == 0 {
		return filtered
	}
	n := len(filtered)
	if n <= 1 {
		return filtered
	}
	idxs := make([]int, n)
	for i := range idxs {
		idxs[i] = i
	}
	sorts := query.Sorts
	keys := make([]dataGridSortKey, len(sorts))
	for si, s := range sorts {
		keys[si] = newDataGridSortKey(filtered, s.ColID, dates.isDateCol(s.ColID))
	}
	slices.SortFunc(idxs, func(a, b int) int {
		for si, s := range sorts {
			if c := keys[si].compare(a, b); c != 0 {
				if s.Dir == GridSortDesc {
					return -c
				}
				return c
			}
		}
		return cmp.Compare(a, b)
	})
	result := make([]GridRow, n)
	for i, idx := range idxs {
		result[i] = filtered[idx]
	}
	return result
}

type gridFilterFolded struct {
	colID string
	op    string
	value string
	// day is set for an equals filter on a date column whose text is
	// a shown date: the filter then finds that day only.
	day time.Time
}

// dataGridSourceRowMatchesQuery reports whether row passes the quick
// filter and every column filter. dm, nil without date columns, also
// matches a date cell by its shown date.
func dataGridSourceRowMatchesQuery(
	row GridRow, needle string, filters []gridFilterFolded,
	dm *dataGridDateMatcher,
) bool {
	if needle != "" {
		matched := false
		for colID, value := range row.Cells {
			if textfold.Contains(value, needle) ||
				(dm != nil && dm.q.isDateCol(colID) &&
					dm.matches(value, "contains", needle)) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	for _, f := range filters {
		cell := row.Cells[f.colID]
		if !f.day.IsZero() {
			if !dm.day(cell).Equal(f.day) {
				return false
			}
			continue
		}
		if !gridFilterMatch(f.op, cell, f.value) &&
			(dm == nil || !dm.q.isDateCol(f.colID) ||
				!dm.matches(cell, f.op, f.value)) {
			return false
		}
	}
	return true
}

// gridFilterMatch applies a column filter's op to cell. needle must
// already be folded (textfold.Fold). An unknown op means contains.
func gridFilterMatch(op, cell, needle string) bool {
	switch op {
	case "equals":
		return textfold.Equal(cell, needle)
	case "starts_with":
		return textfold.HasPrefix(cell, needle)
	case "ends_with":
		return textfold.HasSuffix(cell, needle)
	default:
		return textfold.Contains(cell, needle)
	}
}

func nonZero(v, fallback int) int {
	if v > 0 {
		return v
	}
	return fallback
}
