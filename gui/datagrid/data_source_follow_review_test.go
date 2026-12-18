package datagrid_test

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// Review findings on #1603.

// An app that keeps PageIndex as it is, and shows the page elsewhere,
// is told the way back too: ▶ then ◀ tells 1, then 0.
func TestSourceReportsTheWayBack(t *testing.T) {
	var told []string
	cfg := &datagrid.DataGridCfg{
		DataSource:     datagrid.NewInMemoryDataSource(guideRows(300)),
		PageLimit:      50,
		PaginationKind: datagrid.GridPaginationOffset,
		OnPageChange: func(page int, _ gui.EventCtx) {
			told = append(told, strconv.Itoa(page))
		},
		OnCursorChange: func(cursor string, _ gui.EventCtx) {
			told = append(told, "cursor "+cursor)
		},
	}
	w := guideGrid(t, cfg)
	guideClick(t, w, "g", "g:src_next")
	guideClick(t, w, "g", "g:src_prev")
	renderAgain(t, w)
	// By cursor, ◀ to the first page gives the source's own cursor of
	// it (i:0). Back to "" goes Alt+Home.
	cfg.PaginationKind = datagrid.GridPaginationCursor
	renderAgain(t, w)
	guideClick(t, w, "g", "g:src_next")
	if err := w.TestKey("g", gui.KeyHome, gui.ModAlt); err != nil {
		t.Fatal(err)
	}
	guideLoad(t, w, "g")
	renderAgain(t, w)
	if want := []string{"1", "0", "cursor i:50", "cursor "}; !slices.Equal(told, want) {
		t.Errorf("told %q, want %q", told, want)
	}
}

// askedCursors lists the cursors a source was asked for. Fetches run
// on their own goroutines, a cancelled one too.
type askedCursors struct {
	mu   sync.Mutex
	list []string
}

func (a *askedCursors) add(c string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.list = append(a.list, c)
}

func (a *askedCursors) get() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.list)
}

// cursorSource pages 300 rows by cursors "c<n>", and lists the cursors
// it was asked for.
func cursorSource(asked *askedCursors) *guideFake {
	return &guideFake{
		caps: datagrid.GridDataCapabilities{SupportsCursorPagination: true, RowCountKnown: true},
		fetch: func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
			p := req.Page.(datagrid.GridCursorPageReq)
			asked.add(p.Cursor)
			start := 0
			if p.Cursor != "" {
				n, err := strconv.Atoi(strings.TrimPrefix(p.Cursor, "c"))
				if err != nil {
					return datagrid.GridDataResult{}, errors.New("not my cursor: " + p.Cursor)
				}
				start = n
			}
			all := guideRows(300)
			end := min(300, start+p.Limit)
			res := datagrid.GridDataResult{Rows: all[start:end], RowCount: 300}
			if end < 300 {
				res.NextCursor = "c" + strconv.Itoa(end)
			}
			return res, nil
		},
	}
}

// The app stores the cursor it is told and gives the grid another
// source before the grid has seen the cursor come back. The new source
// must not get the old source's cursor.
func TestSourceSwapDoesNotSendOldCursor(t *testing.T) {
	var asked askedCursors
	cfg := &datagrid.DataGridCfg{
		DataSource:     datagrid.NewInMemoryDataSource(guideRows(300)),
		PageLimit:      50,
		PaginationKind: datagrid.GridPaginationCursor,
	}
	swapped := false
	cfg.OnCursorChange = func(cursor string, _ gui.EventCtx) {
		cfg.Cursor = cursor
		if !swapped {
			swapped = true
			cfg.DataSource = cursorSource(&asked)
		}
	}
	w := guideGrid(t, cfg)
	guideClick(t, w, "g", "g:src_next")
	renderAgain(t, w)
	renderAgain(t, w)
	if got := asked.get(); len(got) == 0 || slices.ContainsFunc(got, func(c string) bool { return c != "" }) {
		t.Errorf("the new source was asked for cursors %q, want only the first page", got)
	}
}

// A page that failed to load, after the first: Alt+Home goes to the
// first page again, and its rows come back without Error.
func TestSourceFirstPageKeyAfterFailedPage(t *testing.T) {
	fail := false
	src := pagedSource(300)
	fetch := src.fetch
	src.fetch = func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
		if fail && req.Page.(datagrid.GridOffsetPageReq).StartIndex > 0 {
			return datagrid.GridDataResult{}, errors.New("page fails")
		}
		return fetch(req)
	}
	w := guideGrid(t, &datagrid.DataGridCfg{
		DataSource: src, PageLimit: 50, PaginationKind: datagrid.GridPaginationOffset,
	})
	fail = true
	guideClick(t, w, "g", "g:src_next")
	guideWants(t, w, "▶ fails", "Error", "Rows 1-50/300")
	if err := w.TestKey("g", gui.KeyHome, gui.ModAlt); err != nil {
		t.Fatal(err)
	}
	guideLoad(t, w, "g")
	if datagrid.GetSourceStats(w, "g").LoadError() != "" {
		t.Error("Alt+Home after a failed page: the grid still shows the error")
	}
}

// The same for Alt+End: ◀ from the last page fails, so the last page
// is still shown and the one before it asked for.
func TestSourceLastPageKeyAfterFailedPage(t *testing.T) {
	fail := false
	src := pagedSource(300)
	fetch := src.fetch
	src.fetch = func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
		if fail && req.Page.(datagrid.GridOffsetPageReq).StartIndex == 200 {
			return datagrid.GridDataResult{}, errors.New("page fails")
		}
		return fetch(req)
	}
	w := guideGrid(t, &datagrid.DataGridCfg{
		DataSource: src, PageLimit: 50, PaginationKind: datagrid.GridPaginationOffset,
	})
	if err := w.TestKey("g", gui.KeyEnd, gui.ModAlt); err != nil {
		t.Fatal(err)
	}
	guideLoad(t, w, "g")
	fail = true
	guideClick(t, w, "g", "g:src_prev")
	guideWants(t, w, "◀ fails", "Error", "Rows 251-300/300")
	if err := w.TestKey("g", gui.KeyEnd, gui.ModAlt); err != nil {
		t.Fatal(err)
	}
	guideLoad(t, w, "g")
	if datagrid.GetSourceStats(w, "g").LoadError() != "" {
		t.Error("Alt+End after a failed page: the grid still shows the error")
	}
}

// pageApp shows the page it was told above its grid.
type pageApp struct {
	Source datagrid.DataGridDataSource
	Page   int
}

func pageAppView(w *gui.Window) gui.View {
	app := gui.State[pageApp](w)
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill,
		Content: []gui.View{
			gui.Text(gui.TextCfg{Text: "app page " + strconv.Itoa(app.Page)}),
			datagrid.New(w, datagrid.DataGridCfg{
				ID:             "g",
				Sizing:         gui.FillFill,
				Columns:        []datagrid.GridColumnCfg{{ID: "name", Title: "Name"}},
				DataSource:     app.Source,
				PageLimit:      50,
				PaginationKind: datagrid.GridPaginationOffset,
				PageIndex:      app.Page,
				OnPageChange: func(page int, ctx gui.EventCtx) {
					gui.State[pageApp](ctx.Window).Page = page
				},
			}),
		},
	})
}

// The frame after OnPageChange shows what the app stored, also while
// the page still loads. Driven by EventFn and FrameFn, as a backend
// does: the test helpers settle, and settling rebuilds after any
// queued command, which a real frame does not.
func TestSourceReportRebuildsTheApp(t *testing.T) {
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	src := pagedSource(300)
	fetch := src.fetch
	var block atomic.Bool
	src.fetch = func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
		if block.Load() {
			<-release
		}
		return fetch(req)
	}
	app := &pageApp{Source: src}
	w := guideWindow(t, app, pageAppView, "g")
	if err := w.TestFocus("g"); err != nil {
		t.Fatal(err)
	}
	block.Store(true)
	key := gui.Event{Type: gui.EventKeyDown, KeyCode: gui.KeyPageDown, Modifiers: gui.ShortcutModifier()}
	w.EventFn(&key)
	w.FrameFn() // asks for page 2 and tells the app
	rebuilt := w.FrameFn()
	if app.Page != 1 {
		t.Fatalf("Page %d, want 1", app.Page)
	}
	if !rebuilt {
		t.Error("the app stored page 1, but the frame that ran its callback built nothing to show it")
	}
}
