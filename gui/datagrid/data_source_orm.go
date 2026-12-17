package datagrid

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	gg "github.com/go-gui-org/go-gui/gui"
)

var gridOrmDefaultFilterOps = []string{
	"contains", "equals", "starts_with", "ends_with",
}

const (
	// gridOrmMaxFilterValueLen counts runes, the unit the grid
	// truncates quick-filter input by (dataGridMaxQuickFilterLen). A
	// byte limit rejected 200 CJK characters the grid had accepted.
	gridOrmMaxFilterValueLen = 500
	gridOrmMaxFilterCount    = 100
)

// GridOrmColumnSpec describes a column for ORM-backed queries.
type GridOrmColumnSpec struct {
	ID              string
	DBField         string
	AllowedOps      []string
	normalizedOps   []string // populated by validation
	QuickFilter     bool
	Filterable      bool
	Sortable        bool
	CaseInsensitive bool
}

// GridOrmPositionSpec asks for a page by position: skip Offset rows and
// return the next Limit rows.
type GridOrmPositionSpec struct {
	// Query is the user's search, filters and sorting. Columns that do
	// not allow them are already left out.
	Query  GridQueryState
	Offset int
	Limit  int
}

// GridOrmPositionPage is a page found by position.
type GridOrmPositionPage struct {
	Rows     []GridRow
	RowCount int // all rows that match the query, -1 if not known
	// HasMore tells that there is a next page. The grid needs it only
	// when RowCount is not known.
	HasMore bool
}

// GridOrmCursorSpec asks for a page by cursor: return Limit rows,
// beginning where Cursor says.
type GridOrmCursorSpec struct {
	// Query is the user's search, filters and sorting. Columns that do
	// not allow them are already left out.
	Query GridQueryState
	// Cursor is a NextCursor or PrevCursor that FetchByCursor returned,
	// or DataGridCfg.Cursor, unchanged. Empty asks for the first page.
	Cursor string
	Limit  int
}

// GridOrmCursorPage is a page found by cursor. Only the app makes
// cursors, and only the app reads them, so they can be any text.
type GridOrmCursorPage struct {
	NextCursor string // where the next page begins, empty on the last page
	PrevCursor string // where the previous page begins, empty on the first page
	Rows       []GridRow
	RowCount   int // all rows that match the query, -1 if not known
}

// GridOrmFetchByPositionFn loads a page by position.
type GridOrmFetchByPositionFn func(spec GridOrmPositionSpec, signal *gg.GridAbortSignal) (GridOrmPositionPage, error)

// GridOrmFetchByCursorFn loads a page by cursor.
type GridOrmFetchByCursorFn func(spec GridOrmCursorSpec, signal *gg.GridAbortSignal) (GridOrmCursorPage, error)

// GridOrmCreateFn is a callback that creates rows.
type GridOrmCreateFn func(rows []GridRow, signal *gg.GridAbortSignal) ([]GridRow, error)

// GridOrmUpdateFn is a callback that updates rows.
type GridOrmUpdateFn func(rows []GridRow, edits []GridCellEdit, signal *gg.GridAbortSignal) ([]GridRow, error)

// GridOrmDeleteFn is a callback that deletes a single row.
type GridOrmDeleteFn func(rowID string, signal *gg.GridAbortSignal) (string, error)

// GridOrmDeleteManyFn is a callback that deletes multiple rows.
type GridOrmDeleteManyFn func(rowIDs []string, signal *gg.GridAbortSignal) ([]string, error)

// GridOrmDataSource wraps user-provided ORM callbacks with
// column validation, query normalization, and abort handling.
//
// The app says how it finds a page by the function it sets:
// FetchByPosition, FetchByCursor or both. The grid asks only in a way
// the app has a function for, and each function gets only what belongs to
// its way (#1578).
type GridOrmDataSource struct {
	columnMap       map[string]GridOrmColumnSpec
	FetchByPosition GridOrmFetchByPositionFn
	FetchByCursor   GridOrmFetchByCursorFn
	CreateFn        GridOrmCreateFn
	UpdateFn        GridOrmUpdateFn
	DeleteFn        GridOrmDeleteFn
	DeleteManyFn    GridOrmDeleteManyFn
	Columns         []GridOrmColumnSpec
	DefaultLimit    int
	RowCountKnown   bool
}

// NewGridOrmDataSource validates columns and builds the
// cached column map.
// exportaudit:keep — documented API (showcase docs/widget_data_source.md, wiki Widgets-Data)
func NewGridOrmDataSource(src GridOrmDataSource) (*GridOrmDataSource, error) {
	if src.FetchByPosition == nil && src.FetchByCursor == nil {
		return nil, errors.New("grid orm: set FetchByPosition, FetchByCursor or both")
	}
	colMap, err := gridOrmValidateColumnMap(src.Columns)
	if err != nil {
		return nil, err
	}
	validated := make([]GridOrmColumnSpec, len(src.Columns))
	for i, col := range src.Columns {
		validated[i] = colMap[strings.TrimSpace(col.ID)]
	}
	out := src
	out.Columns = validated
	out.columnMap = colMap
	return &out, nil
}

func (s *GridOrmDataSource) resolvedColumnMap() (map[string]GridOrmColumnSpec, error) {
	if len(s.columnMap) > 0 {
		return s.columnMap, nil
	}
	return gridOrmValidateColumnMap(s.Columns)
}

// Capabilities returns the data capabilities of the ORM source.
// exportaudit:keep — exported DataSource interface method
func (s *GridOrmDataSource) Capabilities() GridDataCapabilities {
	return GridDataCapabilities{
		SupportsCursorPagination: s.FetchByCursor != nil,
		SupportsOffsetPagination: s.FetchByPosition != nil,
		SupportsNumberedPages:    s.FetchByPosition != nil,
		RowCountKnown:            s.RowCountKnown,
		SupportsCreate:           s.CreateFn != nil,
		SupportsUpdate:           s.UpdateFn != nil,
		SupportsDelete:           s.DeleteFn != nil || s.DeleteManyFn != nil,
		SupportsBatchDelete:      s.DeleteManyFn != nil,
	}
}

// FetchData retrieves a page of grid data from the ORM source.
// exportaudit:keep — exported DataSource interface method
func (s *GridOrmDataSource) FetchData(
	req GridDataRequest,
) (GridDataResult, error) {
	if err := gridAbortCheck(req.Signal); err != nil {
		return GridDataResult{}, err
	}
	colMap, err := s.resolvedColumnMap()
	if err != nil {
		return GridDataResult{}, err
	}
	query, err := gridOrmValidateQueryWithMap(req.Query, colMap)
	if err != nil {
		return GridDataResult{}, err
	}
	switch page := req.Page.(type) {
	case GridOffsetPageReq:
		return s.fetchByPosition(query, page, req.Signal)
	case GridCursorPageReq:
		return s.fetchByCursor(query, page, req.Signal)
	}
	// No page in the request: the first one.
	if s.FetchByPosition != nil {
		return s.fetchByPosition(query, GridOffsetPageReq{}, req.Signal)
	}
	return s.fetchByCursor(query, GridCursorPageReq{}, req.Signal)
}

func (s *GridOrmDataSource) fetchByPosition(
	query GridQueryState, page GridOffsetPageReq, signal *gg.GridAbortSignal,
) (GridDataResult, error) {
	if s.FetchByPosition == nil {
		return GridDataResult{}, errors.New("grid orm: asked for a page by position, but FetchByPosition is not set")
	}
	res, err := s.FetchByPosition(GridOrmPositionSpec{
		Query:  query,
		Offset: max(0, page.StartIndex),
		Limit:  s.pageLimit(page.EndIndex - page.StartIndex),
	}, signal)
	if err != nil {
		return GridDataResult{}, err
	}
	if err := gridAbortCheck(signal); err != nil {
		return GridDataResult{}, err
	}
	return GridDataResult{
		Rows:          res.Rows,
		RowCount:      res.RowCount,
		HasMore:       res.HasMore,
		ReceivedCount: len(res.Rows),
	}, nil
}

func (s *GridOrmDataSource) fetchByCursor(
	query GridQueryState, page GridCursorPageReq, signal *gg.GridAbortSignal,
) (GridDataResult, error) {
	if s.FetchByCursor == nil {
		return GridDataResult{}, errors.New("grid orm: asked for a page by cursor, but FetchByCursor is not set")
	}
	res, err := s.FetchByCursor(GridOrmCursorSpec{
		Query:  query,
		Cursor: page.Cursor,
		Limit:  s.pageLimit(page.Limit),
	}, signal)
	if err != nil {
		return GridDataResult{}, err
	}
	if err := gridAbortCheck(signal); err != nil {
		return GridDataResult{}, err
	}
	return GridDataResult{
		Rows:          res.Rows,
		NextCursor:    res.NextCursor,
		PrevCursor:    res.PrevCursor,
		RowCount:      res.RowCount,
		HasMore:       res.NextCursor != "",
		ReceivedCount: len(res.Rows),
	}, nil
}

// pageLimit is the number of rows to ask the app for: what the request
// says, else DefaultLimit, else 100.
func (s *GridOrmDataSource) pageLimit(requested int) int {
	return max(1, min(dataGridSourceMaxPageLimit,
		nonZero(requested, nonZero(s.DefaultLimit, 100))))
}

// MutateData applies create/update/delete mutations via the ORM.
// exportaudit:keep — exported DataSource interface method
func (s *GridOrmDataSource) MutateData(
	req GridMutationRequest,
) (GridMutationResult, error) {
	if err := gridAbortCheck(req.Signal); err != nil {
		return GridMutationResult{}, err
	}
	colMap, err := s.resolvedColumnMap()
	if err != nil {
		return GridMutationResult{}, err
	}
	switch req.Kind {
	case GridMutationCreate:
		if s.CreateFn == nil {
			return GridMutationResult{},
				errors.New("grid orm: create not supported")
		}
		if err := gridOrmValidateMutationColumns(
			req.Rows, nil, colMap); err != nil {
			return GridMutationResult{}, err
		}
		rowsCopy := make([]GridRow, len(req.Rows))
		copy(rowsCopy, req.Rows)
		created, err := s.CreateFn(rowsCopy, req.Signal)
		if err != nil {
			return GridMutationResult{}, err
		}
		if err := gridAbortCheck(req.Signal); err != nil {
			return GridMutationResult{}, err
		}
		return GridMutationResult{Created: created}, nil

	case GridMutationUpdate:
		if s.UpdateFn == nil {
			return GridMutationResult{},
				errors.New("grid orm: update not supported")
		}
		if err := gridOrmValidateMutationColumns(
			req.Rows, req.Edits, colMap); err != nil {
			return GridMutationResult{}, err
		}
		rowsCopy := make([]GridRow, len(req.Rows))
		copy(rowsCopy, req.Rows)
		editsCopy := make([]GridCellEdit, len(req.Edits))
		copy(editsCopy, req.Edits)
		updated, err := s.UpdateFn(
			rowsCopy, editsCopy, req.Signal)
		if err != nil {
			return GridMutationResult{}, err
		}
		if err := gridAbortCheck(req.Signal); err != nil {
			return GridMutationResult{}, err
		}
		return GridMutationResult{Updated: updated}, nil

	case GridMutationDelete:
		idSet := gridDeduplicateRowIDs(req.Rows, req.RowIDs)
		ids := make([]string, 0, len(idSet))
		for k := range idSet {
			ids = append(ids, k)
		}
		slices.Sort(ids)
		if len(ids) == 0 {
			return GridMutationResult{}, nil
		}
		var deletedIDs []string
		if s.DeleteManyFn != nil {
			deletedIDs, err = s.DeleteManyFn(ids, req.Signal)
			if err != nil {
				return GridMutationResult{}, err
			}
		} else if s.DeleteFn != nil {
			out := make([]string, 0, len(ids))
			var deleted string
			for _, rowID := range ids {
				deleted, err = s.DeleteFn(rowID, req.Signal)
				if err != nil {
					return GridMutationResult{}, err
				}
				if err := gridAbortCheck(req.Signal); err != nil {
					return GridMutationResult{}, err
				}
				if deleted != "" {
					out = append(out, deleted)
				}
			}
			deletedIDs = out
		} else {
			return GridMutationResult{},
				errors.New("grid orm: delete not supported")
		}
		if err := gridAbortCheck(req.Signal); err != nil {
			return GridMutationResult{}, err
		}
		return GridMutationResult{DeletedIDs: deletedIDs}, nil
	}
	return GridMutationResult{},
		errors.New("grid orm: unknown mutation kind")
}

// gridOrmValidateQuery validates a query against columns.
func gridOrmValidateQuery(
	query GridQueryState, columns []GridOrmColumnSpec,
) (GridQueryState, error) {
	colMap, err := gridOrmValidateColumnMap(columns)
	if err != nil {
		return GridQueryState{}, err
	}
	return gridOrmValidateQueryWithMap(query, colMap)
}

// gridOrmTooLong reports whether s has more than
// gridOrmMaxFilterValueLen runes. A rune is at most utf8.UTFMax bytes,
// so the byte checks settle most strings without a count, and a pasted
// megabyte is rejected without a walk over it.
func gridOrmTooLong(s string) bool {
	if len(s) <= gridOrmMaxFilterValueLen {
		return false
	}
	if len(s) > gridOrmMaxFilterValueLen*utf8.UTFMax {
		return true
	}
	return utf8.RuneCountInString(s) > gridOrmMaxFilterValueLen
}

func gridOrmValidateQueryWithMap(
	query GridQueryState,
	colMap map[string]GridOrmColumnSpec,
) (GridQueryState, error) {
	if gridOrmTooLong(query.QuickFilter) {
		return GridQueryState{}, fmt.Errorf(
			"grid orm: quick_filter exceeds max length (%d)",
			gridOrmMaxFilterValueLen)
	}
	if len(query.Filters) > gridOrmMaxFilterCount {
		return GridQueryState{}, fmt.Errorf(
			"grid orm: too many filters (%d > %d)",
			len(query.Filters), gridOrmMaxFilterCount)
	}
	var sorts []GridSort
	for _, s := range query.Sorts {
		col, ok := colMap[s.ColID]
		if !ok || !col.Sortable {
			continue
		}
		sorts = append(sorts, GridSort{
			ColID: s.ColID, Dir: s.Dir,
		})
	}
	var filters []GridFilter
	for _, f := range query.Filters {
		if gridOrmTooLong(f.Value) {
			return GridQueryState{}, fmt.Errorf(
				"grid orm: filter value exceeds max length (%d)",
				gridOrmMaxFilterValueLen)
		}
		col, ok := colMap[f.ColID]
		if !ok || !col.Filterable {
			continue
		}
		op := gridOrmNormalizeFilterOp(f.Op)
		if !gridOrmColumnAllowsFilterOp(col, op) {
			continue
		}
		isDup := false
		for _, existing := range filters {
			if existing.ColID == f.ColID &&
				existing.Op == op &&
				existing.Value == f.Value {
				isDup = true
				break
			}
		}
		if isDup {
			continue
		}
		filters = append(filters, GridFilter{
			ColID: f.ColID, Op: op, Value: f.Value,
		})
	}
	return GridQueryState{
		Sorts:       sorts,
		Filters:     filters,
		QuickFilter: query.QuickFilter,
	}, nil
}

func gridOrmValidateColumnMap(
	columns []GridOrmColumnSpec,
) (map[string]GridOrmColumnSpec, error) {
	out := make(map[string]GridOrmColumnSpec, len(columns))
	for _, col := range columns {
		id := strings.TrimSpace(col.ID)
		if id == "" {
			return nil, errors.New(
				"grid orm: column id is required")
		}
		dbField := strings.TrimSpace(col.DBField)
		if dbField == "" {
			return nil, fmt.Errorf(
				"grid orm: column %q requires db_field", id)
		}
		if !gridOrmValidDBField(dbField) {
			return nil, fmt.Errorf(
				"grid orm: column %q has invalid db_field: %s",
				id, dbField)
		}
		if _, exists := out[id]; exists {
			return nil, fmt.Errorf(
				"grid orm: duplicate column id: %s", id)
		}
		normOps := make([]string, len(col.AllowedOps))
		for i, rawOp := range col.AllowedOps {
			normOps[i] = gridOrmNormalizeFilterOp(rawOp)
		}
		validated := col
		validated.ID = id
		validated.DBField = dbField
		validated.normalizedOps = normOps
		out[id] = validated
	}
	return out, nil
}

func gridOrmNormalizeFilterOp(op string) string {
	normalized := strings.ToLower(strings.TrimSpace(op))
	if normalized == "" {
		return "contains"
	}
	return normalized
}

func gridOrmColumnAllowsFilterOp(
	col GridOrmColumnSpec, op string,
) bool {
	if op == "" {
		return false
	}
	if len(col.normalizedOps) > 0 {
		return slices.Contains(col.normalizedOps, op)
	}
	return slices.Contains(gridOrmDefaultFilterOps, op)
}

func gridOrmValidateMutationColumns(
	rows []GridRow, edits []GridCellEdit,
	colMap map[string]GridOrmColumnSpec,
) error {
	if len(colMap) == 0 {
		return nil
	}
	seen := make(map[string]bool)
	for _, row := range rows {
		for colID := range row.Cells {
			if seen[colID] {
				continue
			}
			if _, ok := colMap[colID]; !ok {
				return fmt.Errorf(
					"grid orm: unknown column id: %s", colID)
			}
			seen[colID] = true
		}
	}
	for _, edit := range edits {
		if seen[edit.ColID] {
			continue
		}
		if _, ok := colMap[edit.ColID]; !ok {
			return fmt.Errorf(
				"grid orm: unknown column id: %s", edit.ColID)
		}
		seen[edit.ColID] = true
	}
	return nil
}

// GridOrmSQLBuilder holds the SQL parts of a query: the search and the
// filters in WhereSQL, the sorting in OrderSQL. Either is empty when the
// user asked for nothing. They come without the words WHERE and ORDER BY.
type GridOrmSQLBuilder struct {
	WhereSQL string
	OrderSQL string
	// Params are the values for the ? in WhereSQL, in their order.
	Params []any
}

// BuildSQL validates the query against the source's columns and builds
// its SQL parts. Finding the page is up to the app: LIMIT and OFFSET by
// position, a condition on the cursor's row by cursor.
func (s *GridOrmDataSource) BuildSQL(query GridQueryState) (GridOrmSQLBuilder, error) {
	colMap, err := s.resolvedColumnMap()
	if err != nil {
		return GridOrmSQLBuilder{}, err
	}
	return gridOrmBuildSQL(query, colMap)
}

func gridOrmBuildSQL(
	raw GridQueryState,
	colMap map[string]GridOrmColumnSpec,
) (GridOrmSQLBuilder, error) {
	query, err := gridOrmValidateQueryWithMap(raw, colMap)
	if err != nil {
		return GridOrmSQLBuilder{}, err
	}
	var params []any
	var whereParts []string
	qf := gridOrmBuildQuickFilter(
		query.QuickFilter, colMap, &params)
	if qf != "" {
		whereParts = append(whereParts, qf)
	}
	for _, f := range query.Filters {
		col, ok := colMap[f.ColID]
		if !ok {
			continue
		}
		clause := gridOrmBuildFilterClause(
			col.DBField, f.Op, f.Value,
			col.CaseInsensitive, &params)
		whereParts = append(whereParts, clause)
	}
	return GridOrmSQLBuilder{
		WhereSQL: strings.Join(whereParts, " and "),
		OrderSQL: gridOrmBuildOrder(query.Sorts, colMap),
		// Clipped: the app appends its own values, and two queries that
		// append to the same parts must not share an array.
		Params: slices.Clip(params),
	}, nil
}

// gridOrmEscapeLike escapes SQL LIKE wildcard characters
// (%, _) so they match literally.
func gridOrmEscapeLike(s string) string {
	if !strings.ContainsAny(s, `%_\`) {
		return s
	}
	r := strings.ReplaceAll(s, `\`, `\\`)
	r = strings.ReplaceAll(r, `%`, `\%`)
	r = strings.ReplaceAll(r, `_`, `\_`)
	return r
}

func gridOrmBuildQuickFilter(
	needle string,
	columns map[string]GridOrmColumnSpec,
	params *[]any,
) string {
	trimmed := strings.TrimSpace(needle)
	if trimmed == "" {
		return ""
	}
	lowerNeedle := strings.ToLower(trimmed)
	escapedLower := gridOrmEscapeLike(lowerNeedle)
	escapedTrimmed := gridOrmEscapeLike(trimmed)
	var orParts []string
	keys := make([]string, 0, len(columns))
	for k := range columns {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		col := columns[k]
		if !col.QuickFilter {
			continue
		}
		if col.CaseInsensitive {
			orParts = append(orParts,
				fmt.Sprintf("lower(%s) like ? escape '\\'",
					col.DBField))
			*params = append(*params,
				"%"+escapedLower+"%")
		} else {
			orParts = append(orParts,
				col.DBField+" like ? escape '\\'")
			*params = append(*params,
				"%"+escapedTrimmed+"%")
		}
	}
	if len(orParts) == 0 {
		return ""
	}
	return "(" + strings.Join(orParts, " or ") + ")"
}

func gridOrmBuildFilterClause(
	dbField, op, value string,
	caseInsensitive bool, params *[]any,
) string {
	targetField := dbField
	if caseInsensitive {
		targetField = "lower(" + dbField + ")"
	}
	targetValue := value
	if caseInsensitive {
		targetValue = strings.ToLower(value)
	}
	var clause, param string
	switch op {
	case "equals":
		clause = targetField + " = ?"
		param = targetValue
	case "starts_with":
		clause = targetField + " like ? escape '\\'"
		param = gridOrmEscapeLike(targetValue) + "%"
	case "ends_with":
		clause = targetField + " like ? escape '\\'"
		param = "%" + gridOrmEscapeLike(targetValue)
	default:
		clause = targetField + " like ? escape '\\'"
		param = "%" + gridOrmEscapeLike(targetValue) + "%"
	}
	*params = append(*params, param)
	return clause
}

func gridOrmBuildOrder(
	sorts []GridSort,
	colMap map[string]GridOrmColumnSpec,
) string {
	var parts []string
	for _, s := range sorts {
		col, ok := colMap[s.ColID]
		if !ok || !col.Sortable || !gridOrmValidDBField(col.DBField) {
			continue
		}
		dir := "asc"
		if s.Dir == GridSortDesc {
			dir = "desc"
		}
		parts = append(parts,
			col.DBField+" "+dir)
	}
	return strings.Join(parts, ", ")
}

// gridOrmValidDBField checks that a db_field contains only
// alphanumeric chars, underscores, and at most one dot.
// Must start with a letter or underscore.
func gridOrmValidDBField(field string) bool {
	if field == "" {
		return false
	}
	first := field[0]
	if (first < 'a' || first > 'z') &&
		(first < 'A' || first > 'Z') && first != '_' {
		return false
	}
	dotCount := 0
	for i := 1; i < len(field); i++ {
		c := field[i]
		if c == '.' {
			dotCount++
			if dotCount > 1 || i == len(field)-1 {
				return false
			}
			continue
		}
		if (c >= 'a' && c <= 'z') ||
			(c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') || c == '_' {
			continue
		}
		return false
	}
	return true
}
