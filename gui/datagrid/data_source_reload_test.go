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
		guideLoad(t, w, "customers")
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
