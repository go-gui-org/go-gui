package datagrid_test

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// This file is the source of the Go blocks in the showcase guides
// widget_data_paging.md and widget_data_source.md (#1578). Each block
// is a marked region here, quoted byte for byte and pinned by
// examples/showcase/sound_snippet_test.go. The tests in
// data_source_doc_test.go run them in a window and check what the
// guides say about them.

// doc:snippet-begin source-paging
//
// Quoted in widget_data_paging.md under "Pages from a data source", in
// widget_data_source.md under "Usage" and in widget_data_grid.md under
// "With DataSource".

// ordersApp is the app's own state. It keeps the source: make it once,
// not on every frame.
type ordersApp struct {
	Source    datagrid.DataGridDataSource
	Selection datagrid.GridSelection
}

func newOrdersApp(orders []datagrid.GridRow) *ordersApp {
	return &ordersApp{Source: datagrid.NewInMemoryDataSource(orders)}
}

func ordersGrid(w *gui.Window) gui.View {
	app := gui.State[ordersApp](w)
	return datagrid.New(w, datagrid.DataGridCfg{
		ID:     "orders",
		Sizing: gui.FillFill,
		Columns: []datagrid.GridColumnCfg{
			{ID: "number", Title: "Order"},
			{ID: "customer", Title: "Customer"},
		},
		DataSource:     app.Source,
		PaginationKind: datagrid.GridPaginationOffset,
		PageLimit:      50,
		Selection:      app.Selection,
		// The Jump field selects the row it goes to, so it works only
		// with this callback.
		OnSelectionChange: func(sel datagrid.GridSelection, ctx gui.EventCtx) {
			gui.State[ordersApp](ctx.Window).Selection = sel
		},
	})
}

// doc:snippet-end source-paging

// doc:snippet-begin source-follow-page
//
// Quoted in widget_data_paging.md under "Following the page".

// shopApp keeps the page of its orders grid, so a button of its own
// can show it or change it.
type shopApp struct {
	Orders datagrid.DataGridDataSource
	Page   int // the page shown, from 0
}

func shopOrders(w *gui.Window) gui.View {
	app := gui.State[shopApp](w)
	return datagrid.New(w, datagrid.DataGridCfg{
		ID:             "orders",
		Sizing:         gui.FillFill,
		Columns:        []datagrid.GridColumnCfg{{ID: "number", Title: "Order"}},
		DataSource:     app.Orders,
		PaginationKind: datagrid.GridPaginationOffset,
		PageLimit:      50,
		// The grid tells each page it goes to. Change Page, and the
		// grid goes there.
		PageIndex: app.Page,
		OnPageChange: func(page int, ctx gui.EventCtx) {
			gui.State[shopApp](ctx.Window).Page = page
		},
	})
}

// doc:snippet-end source-follow-page

// doc:snippet-begin source-own-bar
//
// Quoted in widget_data_paging.md under "Your own page bar".

// shopButtons are the shop's own page buttons, for an orders grid
// with ShowPager: new(false).
func shopButtons(w *gui.Window) gui.View {
	stats := datagrid.GetSourceStats(w, "orders")
	buttons := []gui.View{
		gui.Button(gui.ButtonCfg{
			ID:       "orders-next",
			Label:    "Next page",
			Disabled: !stats.CanNext,
			OnClick: func(ctx gui.EventCtx) {
				// As ▶ of the grid's bar: the grid tells
				// OnPageChange the new page.
				datagrid.SourceNextPage(ctx.Window, "orders")
				ctx.Consume()
			},
		}),
		// The rows on the screen, as the grid's bar counts them.
		gui.Text(gui.TextCfg{Text: fmt.Sprintf("%d - %d", stats.FirstRow, stats.LastRow)}),
	}
	if stats.LoadError() != "" {
		buttons = append(buttons, gui.Button(gui.ButtonCfg{
			ID:    "orders-retry",
			Label: "Try again",
			OnClick: func(ctx gui.EventCtx) {
				datagrid.RetrySource(ctx.Window, "orders")
				ctx.Consume()
			},
		}))
	}
	return gui.Row(gui.ContainerCfg{SizeBorder: gui.NoBorder, Content: buttons})
}

// doc:snippet-end source-own-bar

// doc:snippet-begin rows-paging
//
// Quoted in widget_data_paging.md under "Pages of rows in your app's memory".

const carsPerPage = 20

// carsApp is the app's own state. Page is the page shown, from 0.
type carsApp struct {
	Cars []datagrid.GridRow
	Page int
}

func carsPage(w *gui.Window) gui.View {
	app := gui.State[carsApp](w)
	lastPage := max(0, (len(app.Cars)-1)/carsPerPage)
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill,
		Content: []gui.View{
			datagrid.New(w, datagrid.DataGridCfg{
				ID:     "cars",
				Sizing: gui.FillFill,
				Columns: []datagrid.GridColumnCfg{
					{ID: "model", Title: "Model"},
				},
				Rows:      app.Cars,
				PageSize:  carsPerPage,
				PageIndex: app.Page,
				OnPageChange: func(page int, ctx gui.EventCtx) {
					gui.State[carsApp](ctx.Window).Page = page
				},
			}),
			// A control of the app's own changes the same field.
			gui.Button(gui.ButtonCfg{
				ID:       "last-page",
				Disabled: app.Page >= lastPage,
				Content:  []gui.View{gui.Text(gui.TextCfg{Text: "Last page"})},
				OnClick: func(ctx gui.EventCtx) {
					gui.State[carsApp](ctx.Window).Page = lastPage
					ctx.Consume()
				},
			}),
		},
	})
}

// doc:snippet-end rows-paging

// doc:snippet-begin source-capabilities
//
// Quoted in widget_data_source.md under "Capabilities".

func customerCapabilities() datagrid.GridDataCapabilities {
	return datagrid.GridDataCapabilities{
		SupportsOffsetPagination: true, // I understand "rows 50 to 99".
		SupportsCursorPagination: true, // I understand "50 rows from this marker on".
		RowCountKnown:            true, // I can tell you the total number of rows.
		SupportsCreate:           true, // I can save new rows.
		SupportsUpdate:           true, // I can save changed rows.
		SupportsDelete:           true, // I can delete rows.
	}
}

// doc:snippet-end source-capabilities

// doc:snippet-begin source-by-position
//
// Quoted in widget_data_source.md under "Pages by position".

var names = []string{"Ada", "Ben", "Cleo", "Dan", "Eva", "Finn", "Gus"}

type nameSource struct{}

func (nameSource) Capabilities() datagrid.GridDataCapabilities {
	return datagrid.GridDataCapabilities{
		SupportsOffsetPagination: true, // I understand "rows 3 to 5".
		RowCountKnown:            true, // I can tell you the total number of rows.
	}
}

func (nameSource) FetchData(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
	page, ok := req.Page.(datagrid.GridOffsetPageReq) // From where to where?
	if !ok {
		return datagrid.GridDataResult{}, errors.New("names: not a page by position")
	}
	start := min(page.StartIndex, len(names))
	end := min(page.EndIndex, len(names)) // Do not go past the last name.

	var rows []datagrid.GridRow
	for _, name := range names[start:end] {
		rows = append(rows, datagrid.GridRow{ID: name, Cells: map[string]string{"name": name}})
	}
	return datagrid.GridDataResult{Rows: rows, RowCount: len(names)}, nil
}

func (nameSource) MutateData(datagrid.GridMutationRequest) (datagrid.GridMutationResult, error) {
	return datagrid.GridMutationResult{}, errors.New("names: read only")
}

// doc:snippet-end source-by-position

// doc:snippet-begin source-by-cursor
//
// Quoted in widget_data_source.md under "A complete example".

type customer struct {
	ID   int
	Name string
}

// customerSource shows a large table, sorted by ID.
type customerSource struct {
	// Query runs a query that selects id and name.
	Query func(query string, args ...any) ([]customer, error)
}

// marker makes the cursor for the page that starts with this customer.
func marker(c customer) string { return strconv.Itoa(c.ID) }

func (s customerSource) Capabilities() datagrid.GridDataCapabilities {
	return datagrid.GridDataCapabilities{SupportsCursorPagination: true}
}

func (s customerSource) FetchData(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
	page, ok := req.Page.(datagrid.GridCursorPageReq)
	if !ok {
		return datagrid.GridDataResult{}, errors.New("customers: not a page by cursor")
	}
	// Where does the page start? An empty cursor is the first page:
	// our IDs start at 1.
	start := 0
	if page.Cursor != "" {
		id, err := strconv.Atoi(page.Cursor)
		if err != nil {
			return datagrid.GridDataResult{}, err
		}
		start = id
	}
	search := "%" + req.Query.QuickFilter + "%"

	// The page, and one row more: that is where the next page starts.
	found, err := s.Query(`SELECT id, name FROM customers
		WHERE name LIKE ? AND id >= ?
		ORDER BY id LIMIT ?`, search, start, page.Limit+1)
	if err != nil {
		return datagrid.GridDataResult{}, err
	}
	// Walk back one page: the last row is where the page before starts.
	before, err := s.Query(`SELECT id, name FROM customers
		WHERE name LIKE ? AND id < ?
		ORDER BY id DESC LIMIT ?`, search, start, page.Limit)
	if err != nil {
		return datagrid.GridDataResult{}, err
	}

	result := datagrid.GridDataResult{RowCount: -1} // We do not count them.
	if len(found) > page.Limit {
		result.NextCursor = marker(found[page.Limit])
		found = found[:page.Limit]
	}
	if len(before) > 0 {
		result.PrevCursor = marker(before[len(before)-1])
	}
	for _, c := range found {
		result.Rows = append(result.Rows, datagrid.GridRow{
			ID:    strconv.Itoa(c.ID),
			Cells: map[string]string{"name": c.Name},
		})
	}
	return result, nil
}

func (s customerSource) MutateData(datagrid.GridMutationRequest) (datagrid.GridMutationResult, error) {
	return datagrid.GridMutationResult{}, errors.New("customers: read only")
}

// doc:snippet-end source-by-cursor

// doc:snippet-begin source-orm-position
//
// Quoted in widget_data_source.md under "SQL pages by position".

// peopleDB runs the app's SQL.
type peopleDB interface {
	// Rows runs a query that selects id and full_name.
	Rows(query string, args ...any) ([]datagrid.GridRow, error)
	// Count runs a query that counts rows.
	Count(query string, args ...any) (int, error)
}

// peopleByPosition finds a page with LIMIT and OFFSET.
type peopleByPosition struct {
	db  peopleDB
	src *datagrid.GridOrmDataSource
}

func newPeopleByPosition(db peopleDB) (*datagrid.GridOrmDataSource, error) {
	p := &peopleByPosition{db: db}
	var err error
	p.src, err = datagrid.NewGridOrmDataSource(datagrid.GridOrmDataSource{
		Columns: []datagrid.GridOrmColumnSpec{
			{ID: "name", DBField: "full_name", Sortable: true, QuickFilter: true, CaseInsensitive: true},
		},
		RowCountKnown:   true,
		FetchByPosition: p.fetch, // I find a page by its position.
	})
	return p.src, err
}

func (p *peopleByPosition) fetch(spec datagrid.GridOrmPositionSpec, _ *gui.GridAbortSignal) (datagrid.GridOrmPositionPage, error) {
	parts, err := p.src.BuildSQL(spec.Query) // What does the user search and sort?
	if err != nil {
		return datagrid.GridOrmPositionPage{}, err
	}
	where, order := "", "id"
	if parts.WhereSQL != "" {
		where = " WHERE " + parts.WhereSQL
	}
	if parts.OrderSQL != "" {
		order = parts.OrderSQL + ", id" // id keeps equal names in a fixed order
	}

	rows, err := p.db.Rows("SELECT id, full_name FROM people"+where+" ORDER BY "+order+" LIMIT ? OFFSET ?",
		append(parts.Params, spec.Limit, spec.Offset)...)
	if err != nil {
		return datagrid.GridOrmPositionPage{}, err
	}
	total, err := p.db.Count("SELECT count(*) FROM people"+where, parts.Params...)
	return datagrid.GridOrmPositionPage{Rows: rows, RowCount: total}, err
}

// doc:snippet-end source-orm-position

// doc:snippet-begin source-orm-cursor
//
// Quoted in widget_data_source.md under "SQL pages by cursor".

// peopleByCursor finds a page by the ID of its first row.
type peopleByCursor struct {
	db  peopleDB // as above
	src *datagrid.GridOrmDataSource
}

func newPeopleByCursor(db peopleDB) (*datagrid.GridOrmDataSource, error) {
	p := &peopleByCursor{db: db}
	var err error
	p.src, err = datagrid.NewGridOrmDataSource(datagrid.GridOrmDataSource{
		Columns: []datagrid.GridOrmColumnSpec{
			// Not Sortable: the marker is an ID, so the order is by ID.
			{ID: "name", DBField: "full_name", QuickFilter: true, CaseInsensitive: true},
		},
		FetchByCursor: p.fetch, // I find a page by my marker.
	})
	return p.src, err
}

func (p *peopleByCursor) fetch(spec datagrid.GridOrmCursorSpec, _ *gui.GridAbortSignal) (datagrid.GridOrmCursorPage, error) {
	parts, err := p.src.BuildSQL(spec.Query) // What does the user search?
	if err != nil {
		return datagrid.GridOrmCursorPage{}, err
	}
	where := " WHERE "
	if parts.WhereSQL != "" {
		where += parts.WhereSQL + " AND "
	}
	firstID := spec.Cursor // our marker, for example "640"
	if firstID == "" {
		firstID = "0" // the first page: our IDs start at 1
	}

	// The page, and one row more: that is where the next page starts.
	rows, err := p.db.Rows("SELECT id, full_name FROM people"+where+"id >= ? ORDER BY id LIMIT ?",
		append(parts.Params, firstID, spec.Limit+1)...)
	if err != nil {
		return datagrid.GridOrmCursorPage{}, err
	}
	// Walk back one page: the last row is where the page before starts.
	before, err := p.db.Rows("SELECT id, full_name FROM people"+where+"id < ? ORDER BY id DESC LIMIT ?",
		append(parts.Params, firstID, spec.Limit)...)
	if err != nil {
		return datagrid.GridOrmCursorPage{}, err
	}

	page := datagrid.GridOrmCursorPage{Rows: rows, RowCount: -1} // We do not count them.
	if len(rows) > spec.Limit {
		page.NextCursor = rows[spec.Limit].ID
		page.Rows = rows[:spec.Limit]
	}
	if len(before) > 0 {
		page.PrevCursor = before[len(before)-1].ID
	}
	return page, nil
}

// doc:snippet-end source-orm-cursor

// doc:snippet-begin source-editable-grid
//
// Quoted in widget_data_source.md under "The grid".

// customersApp is the app's own state.
type customersApp struct {
	Source    datagrid.DataGridDataSource
	Selection datagrid.GridSelection
	Message   string
}

func customersGrid(w *gui.Window) gui.View {
	app := gui.State[customersApp](w)
	return datagrid.New(w, datagrid.DataGridCfg{
		ID:     "customers",
		Sizing: gui.FillFill,
		Columns: []datagrid.GridColumnCfg{
			{ID: "name", Title: "Name", Editable: true},
		},
		DataSource:      app.Source,
		PageLimit:       50,
		ShowCRUDToolbar: true, // Add, Delete, Save and Cancel
		Selection:       app.Selection,
		// The Delete button deletes the selected rows.
		OnSelectionChange: func(sel datagrid.GridSelection, ctx gui.EventCtx) {
			gui.State[customersApp](ctx.Window).Selection = sel
		},
		// The grid only says "Save failed". Tell the user why.
		OnCRUDError: func(msg string, ctx gui.EventCtx) {
			gui.State[customersApp](ctx.Window).Message = msg
		},
		// Called after a save that worked.
		OnRowsChange: func(_ []datagrid.GridRow, ctx gui.EventCtx) {
			gui.State[customersApp](ctx.Window).Message = ""
		},
	})
}

// doc:snippet-end source-editable-grid

// doc:snippet-begin source-save
//
// Quoted in widget_data_source.md under "MutateData".

// customerTx is one database transaction.
type customerTx interface {
	// Insert adds a row and returns the ID the database gave it.
	Insert(query string, args ...any) (int, error)
	// Exec runs a query that changes or deletes rows.
	Exec(query string, args ...any) error
}

// customerTable loads its pages like customerSource, and can save.
type customerTable struct {
	customerSource
	// InTx runs save in a transaction. If save returns an error, the
	// database takes everything back.
	InTx func(save func(tx customerTx) error) error
}

func (s customerTable) Capabilities() datagrid.GridDataCapabilities {
	caps := s.customerSource.Capabilities()
	caps.SupportsCreate = true // I can save new rows.
	caps.SupportsUpdate = true // I can save changed rows.
	caps.SupportsDelete = true // I can delete rows.
	return caps
}

func (s customerTable) MutateData(req datagrid.GridMutationRequest) (datagrid.GridMutationResult, error) {
	var result datagrid.GridMutationResult
	err := s.InTx(func(tx customerTx) error {
		for _, row := range req.NewRows {
			id, err := tx.Insert("INSERT INTO customers (name) VALUES (?)", row.Cells["name"])
			if err != nil {
				return err
			}
			row.ID = strconv.Itoa(id) // replaces the grid's temporary ID
			result.Created = append(result.Created, row)
		}
		for _, edit := range req.Edits {
			if edit.ColID != "name" {
				return fmt.Errorf("customers: cannot change %q", edit.ColID)
			}
			if err := tx.Exec("UPDATE customers SET name = ? WHERE id = ?", edit.Value, edit.RowID); err != nil {
				return err
			}
		}
		for _, id := range req.DeletedIDs {
			if err := tx.Exec("DELETE FROM customers WHERE id = ?", id); err != nil {
				return err
			}
		}
		return nil
	})
	return result, err
}

// doc:snippet-end source-save

// doc:snippet-begin refused-save
//
// Quoted in widget_data_source.md under "When saving fails".

// checkedTable saves like customerTable, but only names that start with a
// capital letter.
type checkedTable struct{ customerTable }

func (s checkedTable) MutateData(req datagrid.GridMutationRequest) (datagrid.GridMutationResult, error) {
	var refused []string
	for _, row := range req.NewRows {
		if !capitalized(row.Cells["name"]) {
			refused = append(refused, strconv.Quote(row.Cells["name"]))
		}
	}
	for _, edit := range req.Edits {
		if edit.ColID == "name" && !capitalized(edit.Value) {
			refused = append(refused, strconv.Quote(edit.Value))
		}
	}
	if len(refused) > 0 {
		// Save nothing. The grid passes this text to OnCRUDError.
		return datagrid.GridMutationResult{}, fmt.Errorf(
			"Not saved. Start these names with a capital letter: %s", strings.Join(refused, ", "))
	}
	return s.customerTable.MutateData(req)
}

func capitalized(name string) bool {
	first, _ := utf8.DecodeRuneInString(name)
	return unicode.IsUpper(first)
}

// customersPage shows the text of a failed save in a banner above the grid.
// Cancel throws the changes away without telling the app, so the banner
// has a button that closes it.
func customersPage(w *gui.Window) gui.View {
	app := gui.State[customersApp](w)
	theme := w.Theme()
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFill,
		Spacing:    gui.SpacingSmall,
		SizeBorder: gui.NoBorder,
		Content: []gui.View{
			gui.Row(gui.ContainerCfg{
				Sizing:    gui.FillFit,
				Padding:   gui.PaddingMedium,
				Radius:    gui.RadiusMedium,
				Color:     theme.ColorErrorSubtle,
				Invisible: app.Message == "", // no banner after a save that worked
				Content: []gui.View{
					gui.Text(gui.TextCfg{Text: app.Message, TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap}),
					gui.Button(gui.ButtonCfg{
						ID:      "close-message",
						A11YCfg: gui.A11YCfg{A11YLabel: "Close"},
						Content: []gui.View{gui.Text(gui.TextCfg{Text: "×"})},
						OnClick: func(ctx gui.EventCtx) {
							gui.State[customersApp](ctx.Window).Message = ""
							ctx.Consume()
						},
					}),
				},
			}),
			customersGrid(w),
		},
	})
}

// doc:snippet-end refused-save
