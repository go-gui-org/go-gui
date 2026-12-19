package datagrid_test

import (
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// The grid changes its save state also while it builds: a page that
// arrives can end a change, and another source drops all of it. A view
// that read GetCRUDStats before the grid must get one more frame, or it
// shows the old state until the next input. Driven by FrameFn, as a
// backend does (see TestSourceLoadRebuildsTheApp). #1629.

type crudFrameApp struct {
	Source    datagrid.DataGridDataSource
	Selection datagrid.GridSelection
}

func crudFrameView(w *gui.Window) gui.View {
	app := gui.State[crudFrameApp](w)
	stats := datagrid.GetCRUDStats(w, "g")
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, SizeBorder: gui.NoBorder,
		Content: []gui.View{
			gui.Text(gui.TextCfg{Text: fmt.Sprintf("changed %d error %q", stats.Changed, stats.SaveError)}),
			datagrid.New(w, datagrid.DataGridCfg{
				ID: "g", Sizing: gui.FillFill, DataSource: app.Source, PageLimit: 2,
				ShowCRUDToolbar: true, Selection: app.Selection,
				Columns: []datagrid.GridColumnCfg{{ID: "name", Title: "Name", Editable: true}},
				OnSelectionChange: func(sel datagrid.GridSelection, ctx gui.EventCtx) {
					gui.State[crudFrameApp](ctx.Window).Selection = sel
				},
			}),
		},
	})
}

// frameUntilLoaded runs frames as a backend does until the grid's page
// has arrived and been built.
func frameUntilLoaded(t *testing.T, w *gui.Window) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); datagrid.GetSourceStats(w, "g").Loading; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the grid still loads after 10 s")
		}
		w.FrameFn()
	}
}

func crudFrameRetype(t *testing.T, w *gui.Window, app *crudFrameApp, rowID, first string) {
	t.Helper()
	app.Selection = datagrid.GridSelection{ActiveRowID: rowID, AnchorRowID: rowID, SelectedRowIDs: map[string]bool{rowID: true}}
	w.TestRender(nil)
	editor := gui.ScopeIDN("g", "efocus", 0)
	for _, err := range []error{
		w.TestKey("g", gui.KeyF2, 0),
		w.TestKey(editor, gui.KeyHome, 0),
		w.TestKey(editor, gui.KeyDelete, 0),
		w.TestType(editor, first),
		w.TestKey(editor, gui.KeyEnter, 0),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
}

// heldSource waits for its release channel, when one is set, before it
// returns a page.
type heldSource struct {
	*datagrid.InMemoryDataSource
	release atomic.Pointer[chan struct{}]
}

func (s *heldSource) FetchData(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
	if ch := s.release.Load(); ch != nil {
		<-*ch
	}
	return s.InMemoryDataSource.FetchData(req)
}

// A row changed and changed back counts until the next page arrives,
// which ends the change while the grid builds.
func TestCRUDStatsPageArrivalRebuildsTheApp(t *testing.T) {
	src := &heldSource{InMemoryDataSource: datagrid.NewInMemoryDataSource(guideRows(4))}
	release := make(chan struct{})
	app := &crudFrameApp{Source: src}
	w := guideWindow(t, app, crudFrameView, "g")
	crudFrameRetype(t, w, app, "1", "N")
	crudFrameRetype(t, w, app, "1", "n")
	if got := datagrid.GetCRUDStats(w, "g").Changed; got != 1 {
		t.Fatalf("changed and changed back: Changed %d, want 1", got)
	}

	src.release.Store(&release) // the next page waits for close(release)
	if err := w.TestClick("g:src_next"); err != nil {
		t.Fatal(err)
	}
	if !datagrid.GetSourceStats(w, "g").Loading {
		t.Fatal("the next page is not loading")
	}
	close(release)
	frameUntilLoaded(t, w)
	if got := datagrid.GetCRUDStats(w, "g").Changed; got != 0 {
		t.Fatalf("after the next page: Changed %d, want 0", got)
	}
	if !w.FrameFn() {
		t.Error("the page ended the change, but no frame was built to show it")
	}
	guideWants(t, w, "after the next page", `changed 0 error ""`)
}

// Another source drops the save state of the old one, its error too.
// The new source's first fetch asks for the frame that shows it.
func TestCRUDStatsNewSourceRebuildsTheApp(t *testing.T) {
	store := &guideStore{rows: []customer{{18, "Eva"}, {640, "Dan"}}}
	app := &crudFrameApp{Source: checkedTable{customerTable{customerSource{Query: store.query}, store.inTx}}}
	w := guideWindow(t, app, crudFrameView, "g")
	crudFrameRetype(t, w, app, "640", "d")
	guideSave(t, w, "g")
	if datagrid.GetCRUDStats(w, "g").SaveError == "" {
		t.Fatal("the save was not refused")
	}

	// The new source holds its page, so only the start of its fetch
	// can ask for the frame (#1603).
	held := &heldSource{InMemoryDataSource: datagrid.NewInMemoryDataSource(guideRows(4))}
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	held.release.Store(&release)
	app.Source = held
	app.Selection = datagrid.GridSelection{} // else clearing it queues a frame
	w.InvalidateLayout()
	w.FrameFn() // the view reads the old error, then the grid drops it
	if got := datagrid.GetCRUDStats(w, "g"); got != (datagrid.CRUDStats{}) {
		t.Fatalf("after another source: stats %+v, want none", got)
	}
	if !w.FrameFn() {
		t.Error("the grid dropped the save state, but no frame was built to show it")
	}
}

// A new source that pages neither way starts no fetch, so its fetch
// cannot ask for the frame: dropping the save state must (#1629 review).
func TestCRUDStatsSourceWithoutPagesRebuildsTheApp(t *testing.T) {
	store := &guideStore{rows: []customer{{18, "Eva"}, {640, "Dan"}}}
	app := &crudFrameApp{Source: checkedTable{customerTable{customerSource{Query: store.query}, store.inTx}}}
	w := guideWindow(t, app, crudFrameView, "g")
	crudFrameRetype(t, w, app, "640", "d")
	guideSave(t, w, "g")
	if datagrid.GetCRUDStats(w, "g").SaveError == "" {
		t.Fatal("the save was not refused")
	}

	app.Source = &guideFake{}                // pages neither way
	app.Selection = datagrid.GridSelection{} // else clearing it queues a frame
	w.InvalidateLayout()
	w.FrameFn() // the view reads the old error, then the grid drops it
	if got := datagrid.GetCRUDStats(w, "g"); got != (datagrid.CRUDStats{}) {
		t.Fatalf("after another source: stats %+v, want none", got)
	}
	if !w.FrameFn() {
		t.Error("the grid dropped the save state, but no frame was built to show it")
	}
}
