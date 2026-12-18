package datagrid_test

import (
	"slices"
	"strconv"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// A grid with a DataSource reports each move of its page, and follows
// the app's PageIndex or Cursor when the app changes it. The value it
// reported, given back, is no move (#1603).

// followGrid shows 300 rows, 50 a page. The app stores what the grid
// reports, as the guide says; told lists it.
func followGrid(t *testing.T, kind datagrid.GridPaginationKind) (*gui.Window, *datagrid.DataGridCfg, *[]string) {
	t.Helper()
	told := &[]string{}
	cfg := &datagrid.DataGridCfg{
		DataSource:     datagrid.NewInMemoryDataSource(guideRows(300)),
		PageLimit:      50,
		PaginationKind: kind,
	}
	cfg.OnPageChange = func(page int, _ gui.EventCtx) {
		*told = append(*told, strconv.Itoa(page))
		cfg.PageIndex = page
	}
	cfg.OnCursorChange = func(cursor string, _ gui.EventCtx) {
		*told = append(*told, "cursor "+cursor)
		cfg.Cursor = cursor
	}
	cfg.OnSelectionChange = func(sel datagrid.GridSelection, _ gui.EventCtx) { cfg.Selection = sel }
	return guideGrid(t, cfg), cfg, told
}

func followWants(t *testing.T, when string, told *[]string, want ...string) {
	t.Helper()
	if !slices.Equal(*told, want) {
		t.Errorf("%s: told %q, want %q", when, *told, want)
	}
}

// renderAgain settles the frame that sees the value the app stored.
func renderAgain(t *testing.T, w *gui.Window) {
	t.Helper()
	w.TestRender(nil)
	guideLoad(t, w, "g")
}

func TestSourceReportsPage(t *testing.T) {
	w, cfg, told := followGrid(t, datagrid.GridPaginationOffset)
	followWants(t, "first page", told)
	guideClick(t, w, "g", "g:src_next")
	renderAgain(t, w)
	guideWants(t, w, "▶", "Rows 51-100/300")
	followWants(t, "▶", told, "1")
	if cfg.PageIndex != 1 {
		t.Fatalf("PageIndex %d, want 1", cfg.PageIndex)
	}
	// The page given back loads nothing.
	asked := datagrid.GetSourceStats(w, "g").RequestCount
	renderAgain(t, w)
	if n := datagrid.GetSourceStats(w, "g").RequestCount; n != asked {
		t.Errorf("the page given back asked the source %d more times", n-asked)
	}
	// The issue's case: the app sets 3, the user presses ▶, the app
	// sets 3 again.
	cfg.PageIndex = 3
	renderAgain(t, w)
	guideWants(t, w, "PageIndex 3", "Rows 151-200/300")
	guideClick(t, w, "g", "g:src_next")
	renderAgain(t, w)
	guideWants(t, w, "▶ from 3", "Rows 201-250/300")
	cfg.PageIndex = 3
	renderAgain(t, w)
	guideWants(t, w, "PageIndex 3 again", "Rows 151-200/300")
	followWants(t, "app moves", told, "1", "4")
}

func TestSourceReportsJumpAndSearch(t *testing.T) {
	w, cfg, told := followGrid(t, datagrid.GridPaginationOffset)
	if err := w.TestType("g:jump", "120"); err != nil {
		t.Fatal(err)
	}
	if err := w.TestKey("g:jump", gui.KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	renderAgain(t, w)
	guideWants(t, w, "Jump", "Rows 101-150/300")
	cfg.Query.QuickFilter = "no-1"
	renderAgain(t, w)
	renderAgain(t, w)
	guideWants(t, w, "a search", "Rows 1-50/111")
	followWants(t, "Jump, search", told, "2", "0")
}

// With only PageLimit, PageIndex opens the grid on that page.
func TestSourceOpensOnPageIndex(t *testing.T) {
	cfg := &datagrid.DataGridCfg{
		DataSource:     datagrid.NewInMemoryDataSource(guideRows(300)),
		PageLimit:      50,
		PageIndex:      4,
		PaginationKind: datagrid.GridPaginationOffset,
	}
	w := guideGrid(t, cfg)
	guideWants(t, w, "PageIndex 4", "Rows 201-250/300")
}

func TestSourceReportsCursor(t *testing.T) {
	w, cfg, told := followGrid(t, datagrid.GridPaginationCursor)
	guideWants(t, w, "first page", "Page 1/6")
	guideClick(t, w, "g", "g:src_next")
	renderAgain(t, w)
	guideClick(t, w, "g", "g:src_next")
	renderAgain(t, w)
	// The cursor given back keeps the page count.
	guideWants(t, w, "▶ ▶", "Page 3/6", "no-101")
	followWants(t, "▶ ▶", told, "cursor i:50", "cursor i:100")
	if cfg.Cursor != "i:100" {
		t.Fatalf("Cursor %q, want i:100", cfg.Cursor)
	}
	// The app moves the grid: to the first page, then to row 201.
	cfg.Cursor = ""
	renderAgain(t, w)
	guideWants(t, w, "Cursor \"\"", "Page 1/6", "no-1")
	cfg.Cursor = "i:200"
	renderAgain(t, w)
	guideWants(t, w, "Cursor i:200", "no-201")
	// A search goes to the first page, not to the app's Cursor.
	cfg.Query.QuickFilter = "no-1"
	renderAgain(t, w)
	renderAgain(t, w)
	guideWants(t, w, "a search", "no-1")
	followWants(t, "app moves, search", told, "cursor i:50", "cursor i:100", "cursor ")
}

func TestSourceOpensOnCursor(t *testing.T) {
	cfg := &datagrid.DataGridCfg{
		DataSource:     datagrid.NewInMemoryDataSource(guideRows(300)),
		PageLimit:      50,
		Cursor:         "i:100",
		PaginationKind: datagrid.GridPaginationCursor,
	}
	w := guideGrid(t, cfg)
	guideWants(t, w, "Cursor i:100", "no-101")
}

func TestSourcePageKeys(t *testing.T) {
	key := func(w *gui.Window, k gui.KeyCode, mods gui.Modifier) {
		t.Helper()
		if err := w.TestKey("g", k, mods); err != nil {
			t.Fatal(err)
		}
		guideLoad(t, w, "g")
	}
	t.Run("by position", func(t *testing.T) {
		w, _, told := followGrid(t, datagrid.GridPaginationOffset)
		key(w, gui.KeyPageDown, gui.ShortcutModifier())
		guideWants(t, w, "Ctrl+Page Down", "Rows 51-100/300")
		key(w, gui.KeyEnd, gui.ModAlt)
		guideWants(t, w, "Alt+End", "Rows 251-300/300")
		key(w, gui.KeyPageUp, gui.ShortcutModifier())
		guideWants(t, w, "Ctrl+Page Up", "Rows 201-250/300")
		key(w, gui.KeyHome, gui.ModAlt)
		guideWants(t, w, "Alt+Home", "Rows 1-50/300")
		renderAgain(t, w)
		followWants(t, "keys", told, "1", "5", "4", "0")
	})
	t.Run("by cursor", func(t *testing.T) {
		w, _, _ := followGrid(t, datagrid.GridPaginationCursor)
		key(w, gui.KeyPageDown, gui.ShortcutModifier())
		key(w, gui.KeyPageDown, gui.ShortcutModifier())
		guideWants(t, w, "Ctrl+Page Down twice", "Page 3/6")
		// No cursor of the last page: Alt+End does nothing.
		key(w, gui.KeyEnd, gui.ModAlt)
		guideWants(t, w, "Alt+End", "Page 3/6")
		key(w, gui.KeyHome, gui.ModAlt)
		guideWants(t, w, "Alt+Home", "Page 1/6", "no-1")
	})
}

// The guide's example under "Following the page".
func TestGuideSourceFollowPage(t *testing.T) {
	app := &shopApp{Orders: datagrid.NewInMemoryDataSource(guideRows(120))}
	w := guideWindow(t, app, shopOrders, "orders")
	guideClick(t, w, "orders", "orders:src_next")
	w.TestRender(nil)
	guideWants(t, w, "▶", "Rows 51-100/120")
	if app.Page != 1 {
		t.Fatalf("▶: Page %d, want 1", app.Page)
	}
	// A button of the app that sets Page to 0.
	app.Page = 0
	w.TestRender(nil)
	guideLoad(t, w, "orders")
	guideWants(t, w, "Page 0", "Rows 1-50/120")
}
