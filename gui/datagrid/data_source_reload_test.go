package datagrid_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// ReloadSource loads the page again after the data has changed outside
// the grid (#1672).

func reload(t *testing.T, w *gui.Window, gridID string) {
	t.Helper()
	asked := datagrid.GetSourceStats(w, gridID).RequestCount
	datagrid.ReloadSource(w, gridID)
	w.TestRender(nil)
	guideLoad(t, w, gridID)
	if got := datagrid.GetSourceStats(w, gridID).RequestCount; got != asked+1 {
		t.Errorf("the reload asked for %d pages, want 1", got-asked)
	}
}

func TestReloadSourceStaysOnThePage(t *testing.T) {
	for _, kind := range []datagrid.GridPaginationKind{datagrid.GridPaginationOffset, datagrid.GridPaginationCursor} {
		w, cfg, told := followGrid(t, kind)
		guideClick(t, w, "g", "g:src_next")
		guideWants(t, w, "second page", "no-51")
		cfg.Selection = datagrid.GridSelection{SelectedRowIDs: map[string]bool{"52": true}}
		moves := len(*told)

		rows := guideRows(200)
		rows[50].Cells["name"] = "changed"
		cfg.DataSource.(*datagrid.InMemoryDataSource).Rows = rows
		reload(t, w, "g")

		guideWants(t, w, "after the reload", "changed", "no-52")
		stats := datagrid.GetSourceStats(w, "g")
		if stats.RowCount == nil || *stats.RowCount != 200 {
			t.Errorf("kind %v: total %v, want 200", kind, stats.RowCount)
		}
		if len(*told) != moves || !cfg.Selection.SelectedRowIDs["52"] {
			t.Errorf("kind %v: moves %q, selection %v, want the same as before", kind, (*told)[moves:], cfg.Selection.SelectedRowIDs)
		}
	}
}

// An unsaved change and the open editor stay. The other cells are new.
func TestReloadSourceKeepsUnsavedChanges(t *testing.T) {
	w, app, store := crudStatsWindow(t)
	guideSelect(w, app, "640")
	guideRetype(t, w, "R")
	focus := w.FocusID()
	store.rows[0].Name = "Eve"
	reload(t, w, "customers")

	wantCRUDStats(t, w, "after the reload", datagrid.CRUDStats{Changed: 1})
	guideWants(t, w, "after the reload", "Eve", "Ran")
	if w.FocusID() != focus {
		t.Errorf("focus %q, want the editor %q", w.FocusID(), focus)
	}
	guideSave(t, w, "customers")
	guideStored(t, store, "Eve Ran Ada", "UPDATE customers SET name = Ran WHERE id = 640")
}

// Escape puts back what the source holds now, not what it held when the
// edit started, and leaves no unsaved change behind.
func TestReloadSourceThenEscape(t *testing.T) {
	const name, city = 0, 1
	for _, tc := range []struct {
		when         string
		cityBefore   string // typed in an edit that ended before
		typeAfter    bool   // typed after the reload
		inCity       bool   // typed in the city, not in the name
		newName      string // what the source holds at the reload
		newCity      string
		want         string // the row after Escape
		stillChanged int
	}{
		{when: "another cell is new", newName: "Dan", newCity: "Rome", want: "Dan Rome"},
		{when: "the same cell is new", newName: "Dora", newCity: "Oslo", want: "Dora Oslo"},
		{when: "typed after the reload", typeAfter: true, newName: "Dora", newCity: "Oslo", want: "Dora Oslo"},
		{when: "an earlier change stays", cityBefore: "Bonn", newName: "Dan", newCity: "Rome", want: "Dan Bonn", stillChanged: 1},
		{when: "Escape in the cell changed earlier", cityBefore: "Bonn", inCity: true, newName: "Dan", newCity: "Rome", want: "Dan Bonn", stillChanged: 1},
		{when: "the source has the earlier change", cityBefore: "Bonn", newName: "Dan", newCity: "Bonn", want: "Dan Bonn"},
	} {
		t.Run(tc.when, func(t *testing.T) {
			row := func(name, city string) []datagrid.GridRow {
				return []datagrid.GridRow{{ID: "1", Cells: map[string]string{"name": name, "city": city}}}
			}
			src := datagrid.NewInMemoryDataSource(row("Dan", "Oslo"))
			w := guideWindow(t, nil, func(w *gui.Window) gui.View {
				return datagrid.New(w, datagrid.DataGridCfg{
					ID: "g", Sizing: gui.FillFill, DataSource: src, ShowCRUDToolbar: true,
					Columns: []datagrid.GridColumnCfg{
						{ID: "name", Title: "Name", Editable: true},
						{ID: "city", Title: "City", Editable: true},
					},
					Selection: datagrid.GridSelection{ActiveRowID: "1", SelectedRowIDs: map[string]bool{"1": true}},
				})
			}, "g")
			press := func(id string, key gui.KeyCode, mods gui.Modifier) {
				t.Helper()
				if err := w.TestKey(id, key, mods); err != nil {
					t.Fatal(err)
				}
			}
			retype := func(col int, text string) {
				t.Helper()
				editor := gui.ScopeIDN("g", "efocus", col)
				press(editor, gui.KeyA, gui.ModCtrl)
				if err := w.TestType(editor, text); err != nil {
					t.Fatal(err)
				}
			}
			if tc.cityBefore != "" {
				press("g", gui.KeyF2, 0)
				retype(city, tc.cityBefore)
				press(gui.ScopeIDN("g", "efocus", city), gui.KeyEnter, 0)
			}
			col := name
			if tc.inCity {
				col = city
			}
			press("g", gui.KeyF2, 0)
			if !tc.typeAfter {
				retype(col, "Ran")
			}
			src.Rows = row(tc.newName, tc.newCity)
			reload(t, w, "g")
			if tc.typeAfter {
				retype(col, "Ran")
			}
			wantCRUDStatsOf(t, w, "g", "before Escape", datagrid.CRUDStats{Changed: 1})

			press(gui.ScopeIDN("g", "efocus", col), gui.KeyEscape, 0)
			guideWants(t, w, "after Escape", strings.Fields(tc.want)...)
			wantCRUDStatsOf(t, w, "g", "after Escape", datagrid.CRUDStats{Changed: tc.stillChanged})
		})
	}
}

// A reload asked for during a save runs once the save has ended. Before,
// the page could show a value the save then takes back, and the grid took
// the change for saved.
func TestReloadSourceWhileSaving(t *testing.T) {
	for _, first := range []string{"R", "d"} { // the source refuses "dan"
		w, app, store := crudStatsWindow(t)
		release := make(chan struct{})
		app.Source = waitingTable{app.Source.(checkedTable), release}
		w.TestRender(nil)
		guideLoad(t, w, "customers")
		guideSelect(w, app, "640")
		guideRetype(t, w, first)
		if err := w.TestClick("customers:crud_save"); err != nil {
			t.Fatal(err)
		}
		w.TestRender(nil)
		asked := datagrid.GetSourceStats(w, "customers").RequestCount
		typed := first + "an"
		store.rows[1].Name = typed // as if the save had written it already
		datagrid.ReloadSource(w, "customers")
		w.TestRender(nil)
		w.FrameFn()
		if got := datagrid.GetSourceStats(w, "customers").RequestCount; got != asked {
			t.Errorf("%d pages asked for during the save, want 0", got-asked)
		}
		wantCRUDStats(t, w, "while saving", datagrid.CRUDStats{Saving: true, Changed: 1})

		store.rows[1].Name = "Dan"
		store.rows[0].Name = "Eve"
		close(release)
		for deadline := time.Now().Add(10 * time.Second); datagrid.GetCRUDStats(w, "customers").Saving; time.Sleep(time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatal("the grid still saves after 10 s")
			}
			w.FrameFn()
		}
		w.TestRender(nil)
		guideLoad(t, w, "customers")
		if got := datagrid.GetSourceStats(w, "customers").RequestCount; got != asked+1 {
			t.Errorf("%d pages asked for after the save, want 1", got-asked)
		}
		guideWants(t, w, "after the save", "Eve", typed)
		if first == "R" {
			wantCRUDStats(t, w, "after the save", datagrid.CRUDStats{})
			guideStored(t, store, "Eve Ran Ada", "UPDATE customers SET name = Ran WHERE id = 640")
			guideRetype(t, w, "d")
		}
		if first == "d" {
			stats := datagrid.GetCRUDStats(w, "customers")
			if stats.SaveError == "" || stats.Changed != 1 {
				t.Errorf("after the refused save: %+v, want its text and the change", stats)
			}
			guideStored(t, store, "Eve Dan Ada")
		}

		// The reload is done: a refused save does not bring one.
		guideSave(t, w, "customers")
		if got := datagrid.GetSourceStats(w, "customers").RequestCount; got != asked+1 {
			t.Errorf("%d pages asked for after the second save, want 1", got-asked)
		}
	}
}

// gatedTable refuses each save once released. With a load channel, a load
// tells there that it has read the rows, and waits there to go on.
type gatedTable struct {
	checkedTable
	load, save chan struct{}
}

func (g *gatedTable) FetchData(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
	res, err := g.checkedTable.FetchData(req)
	if load := g.load; load != nil {
		load <- struct{}{}
		<-load
	}
	return res, err
}

func (g *gatedTable) MutateData(datagrid.GridMutationRequest) (datagrid.GridMutationResult, error) {
	<-g.save
	return datagrid.GridMutationResult{}, errors.New("refused")
}

// While a save runs, the grid loads nothing: a load that began before is
// given up, and starts again when the save has ended.
func TestLoadGivesWayToASave(t *testing.T) {
	w, app, store := crudStatsWindow(t)
	src := &gatedTable{checkedTable: app.Source.(checkedTable), save: make(chan struct{})}
	app.Source = src
	w.TestRender(nil)
	guideLoad(t, w, "customers")
	guideSelect(w, app, "640")
	guideRetype(t, w, "R")

	load := make(chan struct{})
	src.load = load
	store.rows[1].Name = "Ran" // what the save then takes back
	datagrid.ReloadSource(w, "customers")
	w.TestRender(nil)
	if !datagrid.GetSourceStats(w, "customers").Loading {
		t.Fatal("the reload has not started")
	}
	<-load
	src.load = nil // the next load does not wait
	if err := w.TestClick("customers:crud_save"); err != nil {
		t.Fatal(err)
	}
	load <- struct{}{}
	time.Sleep(20 * time.Millisecond) // the old load ends now
	w.FrameFn()
	w.TestRender(nil)
	if stats := datagrid.GetSourceStats(w, "customers"); !stats.Loading || stats.RequestCount != 2 {
		t.Errorf("while saving: %d pages asked for, loading %v, want 2 and a load that waits", stats.RequestCount, stats.Loading)
	}
	wantCRUDStats(t, w, "while saving", datagrid.CRUDStats{Saving: true, Changed: 1})

	store.rows[1].Name = "Dan"
	store.rows[0].Name = "Eve"
	close(src.save)
	for deadline := time.Now().Add(10 * time.Second); datagrid.GetCRUDStats(w, "customers").Saving; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the grid still saves after 10 s")
		}
		w.FrameFn()
	}
	w.TestRender(nil)
	guideLoad(t, w, "customers")
	guideWants(t, w, "after the refused save", "Eve", "Ran")
	wantCRUDStats(t, w, "after the refused save", datagrid.CRUDStats{SaveError: "refused", Changed: 1})
	if got := datagrid.GetSourceStats(w, "customers").RequestCount; got != 3 {
		t.Errorf("%d pages asked for, want 3", got)
	}

	// Another program has saved the same value: nothing is left to save,
	// and the text of the refused save stays.
	store.rows[1].Name = "Ran"
	reload(t, w, "customers")
	wantCRUDStats(t, w, "after a reload with the same value", datagrid.CRUDStats{SaveError: "refused"})
}

// refusingSource refuses each save once released.
type refusingSource struct {
	*datagrid.InMemoryDataSource
	save chan struct{}
}

func (s refusingSource) MutateData(datagrid.GridMutationRequest) (datagrid.GridMutationResult, error) {
	<-s.save
	return datagrid.GridMutationResult{}, errors.New("refused")
}

// A page that waits for a save counts as loading: ◀ and ▶ are off, and
// Jump replaces it, also with a row of the page shown.
func TestJumpReplacesAPageThatWaits(t *testing.T) {
	src := refusingSource{datagrid.NewInMemoryDataSource(guideRows(120)), make(chan struct{})}
	limit := 50
	sel := datagrid.GridSelection{ActiveRowID: "1", SelectedRowIDs: map[string]bool{"1": true}}
	w := guideWindow(t, nil, func(w *gui.Window) gui.View {
		return datagrid.New(w, datagrid.DataGridCfg{
			ID: "g", Sizing: gui.FillFill, DataSource: src, PageLimit: limit, ShowCRUDToolbar: true,
			Columns:           []datagrid.GridColumnCfg{{ID: "name", Title: "Name", Editable: true}},
			Selection:         sel,
			OnSelectionChange: func(next datagrid.GridSelection, _ gui.EventCtx) { sel = next },
		})
	}, "g")
	if err := w.TestKey("g", gui.KeyF2, 0); err != nil {
		t.Fatal(err)
	}
	if err := w.TestType(gui.ScopeIDN("g", "efocus", 0), "x"); err != nil {
		t.Fatal(err)
	}
	if err := w.TestClick("g:crud_save"); err != nil {
		t.Fatal(err)
	}

	// A page size that changes and changes back leaves nothing to load.
	// An app that shows Loading reads it before the grid is built, so each
	// change needs one more frame, and no further one.
	for _, step := range []struct {
		limit   int
		loading bool
	}{{20, true}, {50, false}} {
		for w.FrameFn() {
		}
		limit = step.limit
		w.InvalidateLayout()
		w.FrameFn()
		if got := datagrid.GetSourceStats(w, "g").Loading; got != step.loading {
			t.Errorf("page size %d: loading %v, want %v", limit, got, step.loading)
		}
		if again, further := w.FrameFn(), w.FrameFn(); !again || further {
			t.Errorf("page size %d: one more frame %v, a further one %v, want only one", limit, again, further)
		}
	}

	if err := w.TestClick("g:src_next"); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	if stats := datagrid.GetSourceStats(w, "g"); !stats.Loading || stats.CanPrev || stats.CanNext {
		t.Errorf("after ▶ during the save: %+v, want loading, with ◀ and ▶ off", stats)
	}
	if err := w.TestType("g:jump", "7"); err != nil {
		t.Fatal(err)
	}
	if err := w.TestKey("g:jump", gui.KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	close(src.save)
	for deadline := time.Now().Add(10 * time.Second); datagrid.GetCRUDStats(w, "g").Saving; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the grid still saves after 10 s")
		}
		w.FrameFn()
	}
	w.TestRender(nil)
	renderAgain(t, w)
	w.FrameFn() // the grid tells the app the selection
	guideWants(t, w, "after the refused save", "Rows 1-50/120", "no-7")
	if !sel.SelectedRowIDs["7"] || len(sel.SelectedRowIDs) != 1 {
		t.Errorf("selected %v, want the row Jump went to", sel.SelectedRowIDs)
	}
	wantCRUDStatsOf(t, w, "g", "after the refused save", datagrid.CRUDStats{SaveError: "refused", Changed: 1})
}

// Without the CRUD toolbar the app keeps the edits, and Escape sends the
// cell's old value to OnCellEdit.
func TestReloadSourceThenEscapeWithoutCRUD(t *testing.T) {
	for _, tc := range []struct {
		when      string
		newName   string // what the source holds at the reload
		typeAfter bool
		want      string // the last value OnCellEdit gets
	}{
		{"opened, changed outside, then typed", "Dora", true, "Dora"},
		// The page holds what the user typed, stored by the app. It must
		// not become the value Escape goes back to.
		{"typed and stored by the app", "Ran", false, "Dan"},
	} {
		t.Run(tc.when, func(t *testing.T) {
			row := func(name string) []datagrid.GridRow {
				return []datagrid.GridRow{{ID: "1", Cells: map[string]string{"name": name}}}
			}
			src := datagrid.NewInMemoryDataSource(row("Dan"))
			last := ""
			w := guideWindow(t, nil, func(w *gui.Window) gui.View {
				return datagrid.New(w, datagrid.DataGridCfg{
					ID: "g", Sizing: gui.FillFill, DataSource: src,
					Columns:    []datagrid.GridColumnCfg{{ID: "name", Title: "Name", Editable: true}},
					Selection:  datagrid.GridSelection{ActiveRowID: "1", SelectedRowIDs: map[string]bool{"1": true}},
					OnCellEdit: func(edit datagrid.GridCellEdit, _ gui.EventCtx) { last = edit.Value },
				})
			}, "g")
			editor := gui.ScopeIDN("g", "efocus", 0)
			press := func(id string, key gui.KeyCode, mods gui.Modifier) {
				t.Helper()
				if err := w.TestKey(id, key, mods); err != nil {
					t.Fatal(err)
				}
			}
			retype := func() {
				t.Helper()
				press(editor, gui.KeyA, gui.ModCtrl)
				if err := w.TestType(editor, "Ran"); err != nil {
					t.Fatal(err)
				}
			}
			press("g", gui.KeyF2, 0)
			if !tc.typeAfter {
				retype()
			}
			src.Rows = row(tc.newName)
			reload(t, w, "g")
			if tc.typeAfter {
				retype()
			}
			press(editor, gui.KeyEscape, 0)
			if last != tc.want {
				t.Errorf("Escape sent %q, want %q", last, tc.want)
			}
		})
	}
}

// After ▶ failed, the grid shows the page before, but it and the app are
// on the page asked for. A reload loads that one, as Retry does.
func TestReloadSourceAfterAFailedMove(t *testing.T) {
	for _, kind := range []datagrid.GridPaginationKind{datagrid.GridPaginationOffset, datagrid.GridPaginationCursor} {
		w, cfg, told := followGrid(t, kind)
		mem := cfg.DataSource.(*datagrid.InMemoryDataSource)
		src := &guideFake{caps: mem.Capabilities(), fetch: mem.FetchData}
		swapSource(t, w, cfg, src)
		src.fetch = func(datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
			return datagrid.GridDataResult{}, errors.New("page fails")
		}
		guideClick(t, w, "g", "g:src_next")
		guideWants(t, w, "after the failed move", "no-1")
		moves := len(*told)

		src.fetch = mem.FetchData
		reload(t, w, "g")
		guideWants(t, w, "after the reload", "no-51")
		if len(*told) != moves {
			t.Errorf("kind %v: the reload told the app %q, want nothing", kind, (*told)[moves:])
		}
	}
}

// The load that still runs can bring old rows, so its result is dropped.
func TestReloadSourceDuringALoad(t *testing.T) {
	src := pagedSource(10)
	cfg := &datagrid.DataGridCfg{DataSource: src, PageLimit: 50}
	w := guideGrid(t, cfg)

	started, release := make(chan struct{}), make(chan struct{})
	page := func(name string) datagrid.GridDataResult {
		return datagrid.GridDataResult{Rows: []datagrid.GridRow{{ID: "1", Cells: map[string]string{"name": name}}}, RowCount: 1}
	}
	src.fetch = func(datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
		close(started)
		<-release
		return page("old"), nil
	}
	datagrid.ReloadSource(w, "g")
	w.TestRender(nil)
	<-started
	src.fetch = func(datagrid.GridDataRequest) (datagrid.GridDataResult, error) { return page("new"), nil }
	reload(t, w, "g")
	close(release)
	time.Sleep(20 * time.Millisecond) // the old load ends now
	renderAgain(t, w)
	guideWants(t, w, "after both loads", "new")
	if slices.Contains(guideTexts(w), "old") {
		t.Error("the grid shows the rows of the load it gave up")
	}
}

// A reload that fails keeps the rows, and the next one can work.
func TestReloadSourceThatFails(t *testing.T) {
	src := pagedSource(10)
	w := guideGrid(t, &datagrid.DataGridCfg{DataSource: src, PageLimit: 50})
	fetch := src.fetch
	src.fetch = func(datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
		return datagrid.GridDataResult{}, errors.New("page fails")
	}
	reload(t, w, "g")
	guideWants(t, w, "after the failed reload", "no-1")
	if got := datagrid.GetSourceStats(w, "g").LoadError(); got != "page fails" {
		t.Errorf("LoadError %q, want the text of the source", got)
	}
	src.fetch = fetch
	reload(t, w, "g")
	if got := datagrid.GetSourceStats(w, "g").LoadError(); got != "" {
		t.Errorf("LoadError %q after a reload that worked", got)
	}
}

func TestReloadSourceUnknownID(t *testing.T) {
	w := guideGrid(t, &datagrid.DataGridCfg{DataSource: pagedSource(10), PageLimit: 50})
	datagrid.ReloadSource(w, "other")
	renderAgain(t, w)
	if got := datagrid.GetSourceStats(w, "g").RequestCount; got != 1 {
		t.Errorf("%d pages asked for, want 1", got)
	}
}

// The Refresh button of the guide.
func TestGuideReload(t *testing.T) {
	store := &guideStore{rows: []customer{{18, "Eva"}, {640, "Dan"}}}
	app := &customersApp{Source: checkedTable{customerTable{customerSource{Query: store.query}, store.inTx}}}
	w := guideWindow(t, app, func(w *gui.Window) gui.View {
		return gui.Column(gui.ContainerCfg{
			Sizing:  gui.FillFill,
			Content: []gui.View{refreshButton(), customersGrid(w)},
		})
	}, "customers")
	store.rows[0].Name = "Eve"
	guideClick(t, w, "customers", "refresh")
	guideWants(t, w, "after Refresh", "Eve", "Dan")
}
