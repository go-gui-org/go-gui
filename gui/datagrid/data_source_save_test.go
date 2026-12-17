package datagrid

import (
	"errors"
	"strings"
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// One MutateData call carries everything the user changed (#1578).

func saveTestNames(rows []GridRow) string {
	names := make([]string, len(rows))
	for i, row := range rows {
		names[i] = row.ID + "=" + row.Cells["name"]
	}
	return strings.Join(names, " ")
}

func saveTestSource() *InMemoryDataSource {
	return NewInMemoryDataSource([]GridRow{
		{ID: "a", Cells: map[string]string{"name": "Ada", "city": "Ulm"}},
		{ID: "b", Cells: map[string]string{"name": "Ben", "city": "Ulm"}},
		{ID: "c", Cells: map[string]string{"name": "Cleo", "city": "Ulm"}},
	})
}

func TestInMemorySaveAll(t *testing.T) {
	src := saveTestSource()
	before := src.Rows[1].Cells
	res, err := src.MutateData(GridMutationRequest{
		NewRows: []GridRow{
			{ID: "d", Cells: map[string]string{"name": "Dan"}},
			{ID: "a", Cells: map[string]string{"name": "Eva"}},
			{Cells: map[string]string{"name": "Finn"}},
		},
		Edits: []GridCellEdit{{RowID: "b", ColID: "name", Value: "Bob"}},
		// A cell that is not in Edits can be out of date.
		EditedRows: []GridRow{{ID: "b", Cells: map[string]string{"name": "Bob", "city": "old"}}},
		DeletedIDs: []string{"c"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Created) != 3 || res.Created[0].ID != "d" {
		t.Fatalf("created %v, want three rows, the first with its own ID d", res.Created)
	}
	// An ID that is taken or empty is replaced.
	for _, row := range res.Created[1:] {
		if row.ID == "" || row.ID == "a" {
			t.Errorf("new row %v has no ID of its own", row)
		}
	}
	want := "a=Ada b=Bob d=Dan " + res.Created[1].ID + "=Eva " + res.Created[2].ID + "=Finn"
	if got := saveTestNames(src.Rows); got != want {
		t.Errorf("rows %q, want %q", got, want)
	}
	if src.Rows[1].Cells["city"] != "Ulm" {
		t.Errorf("city %q: a cell that is not in Edits was written", src.Rows[1].Cells["city"])
	}
	if before["name"] != "Ben" {
		t.Error("the save changed a cell map a page still shows")
	}
}

// An error anywhere saves nothing.
func TestInMemorySaveNothingOnError(t *testing.T) {
	for _, edit := range []GridCellEdit{
		{RowID: "gone", ColID: "name", Value: "x"},
		{RowID: "a", Value: "x"},
	} {
		src := saveTestSource()
		res, err := src.MutateData(GridMutationRequest{
			NewRows:    []GridRow{{ID: "d", Cells: map[string]string{"name": "Dan"}}},
			Edits:      []GridCellEdit{{RowID: "b", ColID: "name", Value: "Bob"}, edit},
			DeletedIDs: []string{"c"},
		})
		if err == nil {
			t.Fatalf("no error for the edit %v", edit)
		}
		if got := saveTestNames(src.Rows); got != "a=Ada b=Ben c=Cleo" || len(res.Created) > 0 {
			t.Errorf("after an error: rows %q, created %v", got, res.Created)
		}
	}
}

func saveTestOrm(change func(*GridOrmDataSource)) (*GridOrmDataSource, error) {
	src := GridOrmDataSource{
		Columns: testColumns(),
		FetchByCursor: func(GridOrmCursorSpec, *gg.GridAbortSignal) (GridOrmCursorPage, error) {
			return GridOrmCursorPage{}, nil
		},
	}
	change(&src)
	return NewGridOrmDataSource(src)
}

// Save and the three switches belong together.
func TestGridOrmSaveNeedsSwitches(t *testing.T) {
	save := func(GridMutationRequest) (GridMutationResult, error) { return GridMutationResult{}, nil }
	if _, err := saveTestOrm(func(s *GridOrmDataSource) { s.Save = save }); err == nil {
		t.Error("Save without a switch: no error")
	}
	if _, err := saveTestOrm(func(s *GridOrmDataSource) { s.SupportsDelete = true }); err == nil {
		t.Error("a switch without Save: no error")
	}
	src, err := saveTestOrm(func(s *GridOrmDataSource) { s.Save, s.SupportsUpdate = save, true })
	if err != nil {
		t.Fatal(err)
	}
	caps := src.Capabilities()
	if caps.SupportsCreate || !caps.SupportsUpdate || caps.SupportsDelete || caps.SupportsBatchDelete {
		t.Errorf("capabilities %+v, want only SupportsUpdate", caps)
	}
}

func TestGridOrmSave(t *testing.T) {
	row := GridRow{ID: "x", Cells: map[string]string{"name": "Dan"}}
	calls := 0
	fail := errors.New("no")
	src, err := saveTestOrm(func(s *GridOrmDataSource) {
		s.SupportsCreate, s.SupportsUpdate = true, true
		s.Save = func(req GridMutationRequest) (GridMutationResult, error) {
			calls++
			if len(req.Edits) > 0 {
				return GridMutationResult{}, fail
			}
			return GridMutationResult{Created: req.NewRows}, nil
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	res, err := src.MutateData(GridMutationRequest{NewRows: []GridRow{row}})
	if err != nil || len(res.Created) != 1 || calls != 1 {
		t.Fatalf("created %v, error %v, %d calls", res.Created, err, calls)
	}
	edit := []GridCellEdit{{RowID: "x", ColID: "name", Value: "y"}}
	if _, err = src.MutateData(GridMutationRequest{Edits: edit}); !errors.Is(err, fail) {
		t.Errorf("error %v, want the one of Save", err)
	}

	// These never reach Save.
	calls = 0
	aborted := gg.NewGridAbortController()
	aborted.Abort()
	for what, req := range map[string]GridMutationRequest{
		"a delete without SupportsDelete": {DeletedIDs: []string{"x"}},
		"a new row with a wrong column":   {NewRows: []GridRow{{ID: "x", Cells: map[string]string{"bogus": "v"}}}},
		"an edit of a wrong column":       {Edits: []GridCellEdit{{RowID: "x", ColID: "bogus"}}},
		"a cancelled request":             {NewRows: []GridRow{row}, Signal: aborted.Signal},
	} {
		if _, err = src.MutateData(req); err == nil || calls != 0 {
			t.Errorf("%s: error %v, %d calls of Save", what, err, calls)
		}
	}
}
