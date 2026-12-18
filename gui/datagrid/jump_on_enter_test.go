package datagrid_test

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/datagrid"
)

// The Jump field jumps on Enter, not while the user types: typing
// "120" must not select row 1 and then row 12 on the way (#1608).

func TestSourceJumpWaitsForEnter(t *testing.T) {
	var sel datagrid.GridSelection
	changes := 0
	var asked []int
	src := pagedSource(300)
	fetch := src.fetch
	src.fetch = func(req datagrid.GridDataRequest) (datagrid.GridDataResult, error) {
		asked = append(asked, req.Page.(datagrid.GridOffsetPageReq).StartIndex+1)
		return fetch(req)
	}
	w := guideGrid(t, &datagrid.DataGridCfg{
		DataSource:     src,
		PageLimit:      50,
		PaginationKind: datagrid.GridPaginationOffset,
		OnSelectionChange: func(s datagrid.GridSelection, _ gui.EventCtx) {
			sel = s
			changes++
		},
	})
	if err := w.TestType("g:jump", "120"); err != nil {
		t.Fatal(err)
	}
	guideLoad(t, w, "g")
	guideWants(t, w, "typed, no Enter", "Rows 1-50/300", "120")
	if changes != 0 || len(asked) != 1 {
		t.Fatalf("typing alone: %d selection changes, requests from rows %v", changes, asked)
	}
	if err := w.TestKey("g:jump", gui.KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	guideLoad(t, w, "g")
	w.FrameFn()
	guideWants(t, w, "after Enter", "Rows 101-150/300")
	if changes != 1 || len(sel.SelectedRowIDs) != 1 || !sel.SelectedRowIDs["120"] {
		t.Errorf("Enter: %d selection changes, selected %v", changes, sel.SelectedRowIDs)
	}
	if len(asked) != 2 || asked[1] != 101 {
		t.Errorf("requests from rows %v, want [1 101]", asked)
	}
}

func TestLocalJumpWaitsForEnter(t *testing.T) {
	var sel datagrid.GridSelection
	changes := 0
	page := 0
	w := guideWindow(t, nil, func(w *gui.Window) gui.View {
		return datagrid.New(w, datagrid.DataGridCfg{
			ID:        "g",
			Sizing:    gui.FillFill,
			Columns:   []datagrid.GridColumnCfg{{ID: "name", Title: "Name"}},
			Rows:      guideRows(95),
			PageSize:  20,
			PageIndex: page,
			Selection: sel,
			OnSelectionChange: func(s datagrid.GridSelection, _ gui.EventCtx) {
				sel = s
				changes++
			},
			OnPageChange: func(p int, _ gui.EventCtx) { page = p },
		})
	}, "g")
	if err := w.TestType("g:jump", "45"); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	if changes != 0 || page != 0 {
		t.Fatalf("typing alone: %d selection changes, page %d", changes, page)
	}
	if err := w.TestKey("g:jump", gui.KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	if changes != 1 || len(sel.SelectedRowIDs) != 1 || !sel.SelectedRowIDs["45"] {
		t.Errorf("Enter: %d selection changes, selected %v", changes, sel.SelectedRowIDs)
	}
	if page != 2 {
		t.Errorf("Enter: page %d, want 2 (rows 41-60)", page)
	}
}
