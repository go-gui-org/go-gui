package datagrid_test

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// pageSource pages through people by cursor, as an app with a database
// would. The cursor is the bare ID of the first person on the page.
type pageSource struct {
	people      []customer
	hideTotal   bool
	forwardOnly bool // never returns a PrevCursor
	atMost      int  // rows per page whatever the grid asks for
	fail        bool
}

func sevenPeople() []customer {
	return []customer{{12, "Ada"}, {95, "Ben"}, {310, "Cleo"}, {640, "Dan"},
		{702, "Eva"}, {1288, "Finn"}, {2051, "Gus"}}
}

func (s *pageSource) Capabilities() datagrid.GridDataCapabilities {
	return datagrid.GridDataCapabilities{SupportsCursorPagination: true, RowCountKnown: !s.hideTotal}
}

func (s *pageSource) FetchData(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
	if s.fail {
		return datagrid.GridDataResult{}, errors.New("server down")
	}
	page := req.Page.(datagrid.GridCursorPageReq)
	if s.atMost > 0 {
		page.Limit = min(page.Limit, s.atMost)
	}
	var found []customer
	for _, p := range s.people {
		if strings.Contains(p.Name, req.Query.QuickFilter) {
			found = append(found, p)
		}
	}
	start := 0
	if page.Cursor != "" {
		id, err := strconv.Atoi(page.Cursor)
		if err != nil {
			return datagrid.GridDataResult{}, err
		}
		start = slices.IndexFunc(found, func(p customer) bool { return p.ID >= id })
		if start < 0 {
			start = len(found)
		}
	}
	end := min(start+page.Limit, len(found))
	res := datagrid.GridDataResult{RowCount: len(found)}
	if s.hideTotal {
		res.RowCount = -1
	}
	for _, p := range found[start:end] {
		res.Rows = append(res.Rows, datagrid.GridRow{
			ID: strconv.Itoa(p.ID), Cells: map[string]string{"name": p.Name}})
	}
	if end < len(found) {
		res.NextCursor = strconv.Itoa(found[end].ID)
	}
	if start > 0 && !s.forwardOnly {
		res.PrevCursor = strconv.Itoa(found[max(0, start-page.Limit)].ID)
	}
	return res, nil
}

func (s *pageSource) MutateData(datagrid.GridMutationRequest) (datagrid.GridMutationResult, error) {
	return datagrid.GridMutationResult{}, errors.New("read only")
}

// pageWants checks the first name on the page and the text of the page
// bar. An empty bar means that the bar has only its two buttons.
func pageWants(t *testing.T, w *gui.Window, when, name, bar string) {
	t.Helper()
	texts := guideTexts(w)
	if len(texts) < 2 || texts[1] != name {
		t.Errorf("%s: first row is not %s in %q", when, name, texts)
	}
	next := slices.Index(texts, "▶")
	if got := strings.Join(texts[next+1:], " "); got != bar {
		t.Errorf("%s: page bar %q, want %q", when, got, bar)
	}
}

func pageGrid(t *testing.T, src *pageSource) (*gui.Window, *datagrid.DataGridCfg) {
	t.Helper()
	cfg := &datagrid.DataGridCfg{DataSource: src, PageLimit: 3}
	return guideGrid(t, cfg), cfg
}

// The grid counts the pages itself. It took a cursor of digits for a
// row position before and showed "Rows 641-7/7" on page 2 (#1578).
func TestCursorPageNumber(t *testing.T) {
	for _, tc := range []struct {
		name  string
		src   pageSource
		pages [3]string
	}{
		{"total known", pageSource{}, [3]string{"Page 1/3", "Page 2/3", "Page 3/3"}},
		{"total not known", pageSource{hideTotal: true}, [3]string{"Page 1", "Page 2", "Page 3"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.src.people = sevenPeople()
			w, _ := pageGrid(t, &tc.src)
			pageWants(t, w, "start", "Ada", tc.pages[0])
			guideClick(t, w, "g", "g:src_next")
			pageWants(t, w, "forward", "Dan", tc.pages[1])
			guideClick(t, w, "g", "g:src_next")
			pageWants(t, w, "forward twice", "Gus", tc.pages[2])
			guideClick(t, w, "g", "g:src_prev")
			pageWants(t, w, "back", "Dan", tc.pages[1])
			guideClick(t, w, "g", "g:src_prev")
			pageWants(t, w, "back twice", "Ada", tc.pages[0])
		})
	}
}

// A source that never returns a PrevCursor says nothing with an empty
// one: the second page stays page 2.
func TestCursorPageNumberForwardOnly(t *testing.T) {
	w, _ := pageGrid(t, &pageSource{people: sevenPeople(), forwardOnly: true})
	guideClick(t, w, "g", "g:src_next")
	pageWants(t, w, "forward", "Dan", "Page 2/3")
}

// An app can open the grid in the middle. The grid then does not know
// the page until the user is back on the first one.
func TestCursorPageNumberOpenedInTheMiddle(t *testing.T) {
	for _, hideTotal := range []bool{false, true} {
		src := &pageSource{people: sevenPeople(), hideTotal: hideTotal}
		w := guideGrid(t, &datagrid.DataGridCfg{DataSource: src, PageLimit: 3, Cursor: "640"})
		unsure, first, second := "Rows: 7", "Page 1/3", "Page 2/3"
		if hideTotal {
			unsure, first, second = "", "Page 1", "Page 2"
		}
		pageWants(t, w, "opened at Dan", "Dan", unsure)
		guideClick(t, w, "g", "g:src_next")
		pageWants(t, w, "forward", "Gus", unsure)
		guideClick(t, w, "g", "g:src_prev")
		guideClick(t, w, "g", "g:src_prev")
		pageWants(t, w, "first page", "Ada", first)
		guideClick(t, w, "g", "g:src_next")
		pageWants(t, w, "forward again", "Dan", second)
	}
}

// A new page size keeps the first row. Dan then no longer starts a page.
func TestCursorPageNumberPageSize(t *testing.T) {
	w, cfg := pageGrid(t, &pageSource{people: sevenPeople()})
	resize := func(rows int) {
		t.Helper()
		cfg.PageLimit = rows
		w.TestRender(nil)
		guideLoad(t, w, "g")
	}
	resize(2)
	pageWants(t, w, "two rows on the first page", "Ada", "Page 1/4")
	resize(3)
	guideClick(t, w, "g", "g:src_next")
	resize(2)
	pageWants(t, w, "two rows on the second page", "Dan", "Rows: 7")
	guideClick(t, w, "g", "g:src_prev")
	guideClick(t, w, "g", "g:src_prev")
	pageWants(t, w, "first page", "Ada", "Page 1/4")
}

// Someone deletes Ada while the user is on page 2. Six people make two
// pages, so the page with Gus alone has no number.
func TestCursorPageNumberRowsDeleted(t *testing.T) {
	src := &pageSource{people: sevenPeople()}
	w, _ := pageGrid(t, src)
	guideClick(t, w, "g", "g:src_next")
	src.people = src.people[1:]
	guideClick(t, w, "g", "g:src_next")
	pageWants(t, w, "forward", "Gus", "Rows: 6")
	guideClick(t, w, "g", "g:src_prev")
	pageWants(t, w, "back", "Dan", "Rows: 6")
	guideClick(t, w, "g", "g:src_prev")
	pageWants(t, w, "first page", "Ben", "Page 1/2")
}

// Someone adds Abe before Ada while the user is on page 2. Going back
// then ends on a page that has one more before it.
func TestCursorPageNumberRowAdded(t *testing.T) {
	src := &pageSource{people: sevenPeople()}
	w, _ := pageGrid(t, src)
	guideClick(t, w, "g", "g:src_next")
	src.people = append([]customer{{5, "Abe"}}, src.people...)
	guideClick(t, w, "g", "g:src_prev")
	pageWants(t, w, "back", "Ada", "Rows: 8")
	guideClick(t, w, "g", "g:src_prev")
	pageWants(t, w, "first page", "Abe", "Page 1/3")
}

// A source that returns fewer rows than asked for has more pages than
// the grid can work out.
func TestCursorPageNumberShortPages(t *testing.T) {
	w, _ := pageGrid(t, &pageSource{people: sevenPeople(), atMost: 2})
	pageWants(t, w, "start", "Ada", "Rows: 7")
}

// After a page that failed, the number belongs to the rows still shown.
func TestCursorPageNumberFailedPage(t *testing.T) {
	src := &pageSource{people: sevenPeople()}
	w, _ := pageGrid(t, src)
	src.fail = true
	guideClick(t, w, "g", "g:src_next")
	pageWants(t, w, "failed", "Ada", "Error Retry Page 1/3")
	guideClick(t, w, "g", "g:src_next")
	pageWants(t, w, "failed twice", "Ada", "Error Retry Page 1/3")
	src.fail = false
	guideClick(t, w, "g", "g:src_retry")
	pageWants(t, w, "after Retry", "Dan", "Page 2/3")
}

// A search starts again at page 1, and a search without a match has one
// empty page.
func TestCursorPageNumberSearch(t *testing.T) {
	w, cfg := pageGrid(t, &pageSource{people: sevenPeople()})
	guideClick(t, w, "g", "g:src_next")
	for _, tc := range []struct{ search, name, bar string }{
		{"n", "Ben", "Page 1/1"},
		{"", "Ada", "Page 1/3"},
		{"xyz", "◀", "Page 1/1"},
	} {
		cfg.Query.QuickFilter = tc.search
		w.TestRender(nil)
		guideLoad(t, w, "g")
		pageWants(t, w, "search "+tc.search, tc.name, tc.bar)
	}
}
