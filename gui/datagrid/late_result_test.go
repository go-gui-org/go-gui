package datagrid

import (
	"strconv"
	"testing"
	"time"

	gg "github.com/go-gui-org/go-gui/gui"
)

// Grid state lives in bounded maps, so opening many other grids evicts
// it. A grid built again then starts at RequestID 0, and its first run
// gets the number the run from before the eviction had. The tests here
// check that the old run's late result is still dropped (#1597), and
// that a run nothing interrupts still lands: the guard must tell the
// two apart by the run's controller, and a broken wiring on either
// side of that match fails one of these tests.

// heldSource holds its first call until gate is closed, and every later
// call until the test ends. The first call is the run whose grid state
// is evicted.
type heldSource struct {
	started chan struct{}
	gates   chan chan struct{}
}

func newHeldSource(t *testing.T) (src *heldSource, first chan struct{}) {
	t.Helper()
	first = make(chan struct{})
	second := make(chan struct{})
	t.Cleanup(func() { close(second) })
	src = &heldSource{
		started: make(chan struct{}, 2),
		gates:   make(chan chan struct{}, 2),
	}
	src.gates <- first
	src.gates <- second
	return src, first
}

func (s *heldSource) hold() {
	gate := <-s.gates
	s.started <- struct{}{}
	<-gate
}

func (s *heldSource) Capabilities() GridDataCapabilities {
	return GridDataCapabilities{SupportsOffsetPagination: true, SupportsUpdate: true}
}

func (s *heldSource) FetchData(GridDataRequest) (GridDataResult, error) {
	s.hold()
	return GridDataResult{Rows: []GridRow{{ID: "old"}}, RowCount: -1}, nil
}

func (s *heldSource) MutateData(GridMutationRequest) (GridMutationResult, error) {
	s.hold()
	return GridMutationResult{RowCount: -1}, nil
}

func awaitSignal(t *testing.T, ch <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
	}
}

// flushLateResult lets the held first run return, waits until its
// result is queued and runs the frame that applies it. QueueCommand
// wakes the main loop after it queued the command, so the wake function
// tells when the result is there.
func flushLateResult(t *testing.T, w *gg.Window, first chan struct{}) {
	t.Helper()
	woken := make(chan struct{}, 1)
	w.SetWakeMainFn(func() {
		select {
		case woken <- struct{}{}:
		default:
		}
	})
	close(first)
	awaitSignal(t, woken, "the late result")
	w.FrameFn()
}

func TestSourceLateFetchAfterEviction(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{})
	src, first := newHeldSource(t)
	cfg := DataGridCfg{ID: "g1", DataSource: src}
	dgSource := gg.StateMap[string, dataGridSourceState](w, nsDgSource, capModerate)

	dataGridResolveSourceCfg(cfg, w)
	awaitSignal(t, src.started, "the first fetch")
	for i := range capModerate {
		dgSource.Set("other"+strconv.Itoa(i), dataGridSourceState{})
	}
	if dgSource.Contains("g1") {
		t.Fatal("the grid state was not evicted; the test checks nothing")
	}
	dataGridResolveSourceCfg(cfg, w)
	awaitSignal(t, src.started, "the second fetch")

	flushLateResult(t, w, first)
	state, _ := dgSource.Get("g1")
	if len(state.Rows) != 0 || !state.Loading || state.StaleDropCount != 1 {
		t.Fatalf("the evicted grid's fetch landed: rows=%v loading=%v "+
			"dropped=%d; want none, true, 1",
			state.Rows, state.Loading, state.StaleDropCount)
	}
}

func TestCrudLateSaveAfterEviction(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{})
	src, first := newHeldSource(t)
	dgCrud := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate)
	rowsChanged := 0
	save := func(value string) {
		dgCrud.Set("g1", dataGridCrudState{
			CommittedRows: []GridRow{{ID: "r1", Cells: map[string]string{"a": "orig"}}},
			WorkingRows:   []GridRow{{ID: "r1", Cells: map[string]string{"a": value}}},
			DirtyRowIDs:   map[string]bool{"r1": true},
		})
		dataGridCrudSave(dataGridCrudSaveContext{
			gridID: "g1", dataSource: src, hasSource: true,
			caps:         src.Capabilities(),
			onRowsChange: func([]GridRow, gg.EventCtx) { rowsChanged++ },
		}, &gg.Event{}, w)
		awaitSignal(t, src.started, "the save of "+value)
	}

	save("A")
	for i := range capModerate {
		dgCrud.Set("other"+strconv.Itoa(i), dataGridCrudState{})
	}
	if dgCrud.Contains("g1") {
		t.Fatal("the grid state was not evicted; the test checks nothing")
	}
	save("B")

	flushLateResult(t, w, first)
	state, _ := dgCrud.Get("g1")
	if !state.Saving || !state.DirtyRowIDs["r1"] || rowsChanged != 0 ||
		state.WorkingRows[0].Cells["a"] != "B" ||
		state.CommittedRows[0].Cells["a"] != "orig" {
		t.Fatalf("the evicted grid's save landed: saving=%v dirty=%v "+
			"working=%v committed=%v OnRowsChange=%d; want the second save "+
			"still running and nothing committed",
			state.Saving, state.DirtyRowIDs, state.WorkingRows,
			state.CommittedRows, rowsChanged)
	}
}

// A positive control for the two drop tests above: a fetch that nothing
// interrupts still lands. The guard drops a result whose controller is
// not the state's, so a broken wiring on either side — the controller
// the state stores, or the one the result carries — would drop this
// fetch's own result too, and no direct-call test would notice: those
// hand-build both sides of the match.
func TestSourceFetchResultStillLands(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{})
	src, first := newHeldSource(t)
	cfg := DataGridCfg{ID: "g1", DataSource: src}
	dgSource := gg.StateMap[string, dataGridSourceState](w, nsDgSource, capModerate)

	dataGridResolveSourceCfg(cfg, w)
	awaitSignal(t, src.started, "the fetch")

	flushLateResult(t, w, first)
	state, _ := dgSource.Get("g1")
	if len(state.Rows) != 1 || state.Rows[0].ID != "old" ||
		state.Loading || state.StaleDropCount != 0 {
		t.Fatalf("the fetch's own result was dropped: rows=%v loading=%v "+
			"dropped=%d; want one row, false, 0",
			state.Rows, state.Loading, state.StaleDropCount)
	}
}

// A positive control for TestCrudLateSaveAfterEviction: a save that
// nothing interrupts still commits, through the same wiring that names
// a run. The direct-call tests of dataGridCrudApplySaveResult hand-build
// the state's controller, so they cannot catch a save that never
// records one.
func TestCrudSaveResultStillLands(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{})
	src, first := newHeldSource(t)
	dgCrud := gg.StateMap[string, dataGridCrudState](w, nsDgCrud, capModerate)
	rowsChanged := 0
	dgCrud.Set("g1", dataGridCrudState{
		CommittedRows: []GridRow{{ID: "r1", Cells: map[string]string{"a": "orig"}}},
		WorkingRows:   []GridRow{{ID: "r1", Cells: map[string]string{"a": "new"}}},
		DirtyRowIDs:   map[string]bool{"r1": true},
	})
	dataGridCrudSave(dataGridCrudSaveContext{
		gridID: "g1", dataSource: src, hasSource: true,
		caps:         src.Capabilities(),
		onRowsChange: func([]GridRow, gg.EventCtx) { rowsChanged++ },
	}, &gg.Event{}, w)
	awaitSignal(t, src.started, "the save")

	flushLateResult(t, w, first)
	state, _ := dgCrud.Get("g1")
	if state.Saving || state.DirtyRowIDs["r1"] || rowsChanged != 1 ||
		state.CommittedRows[0].Cells["a"] != "new" {
		t.Fatalf("the save's own result was dropped: saving=%v dirty=%v "+
			"OnRowsChange=%d committed=%v; want the save finished and "+
			"the edit committed",
			state.Saving, state.DirtyRowIDs, rowsChanged,
			state.CommittedRows)
	}
}
