package datagrid

import (
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// Tests for #1449: a data row's fill (selection, hover, alternate rows)
// ends at the last column, with square corners, however wide the grid.

// rowFillCheck fails unless the row spans exactly its cells, from the
// first to the last, and has square corners. That holds under LTR and
// RTL alike.
func rowFillCheck(t *testing.T, row *gg.Layout) {
	t.Helper()
	if len(row.Children) == 0 {
		t.Fatal("row has no cells")
	}
	left, right := row.Children[0].Shape.X, float32(0)
	for i := range row.Children {
		c := row.Children[i].Shape
		left = min(left, c.X)
		right = max(right, c.X+c.Width)
	}
	r := row.Shape
	if !f32AlmostEqual(r.X, left) || !f32AlmostEqual(r.X+r.Width, right) {
		t.Errorf("row spans x=%v..%v, want its cells' %v..%v", r.X, r.X+r.Width, left, right)
	}
	if r.Radius != 0 {
		t.Errorf("row radius = %v, want 0", r.Radius)
	}
}

func TestRowFillEndsAtLastColumn(t *testing.T) {
	rowFillEndsAtLastColumn(t)
}

// Under RTL the first column is at the right, so the fill ends at the
// last column on the left, and the row stays under the header.
func TestRowFillEndsAtLastColumnRTL(t *testing.T) {
	saved := gg.CurrentLocale()
	t.Cleanup(func() { gg.SetLocale(saved) })
	loc := saved
	loc.TextDir = gg.TextDirRTL
	gg.SetLocale(loc)
	rowFillEndsAtLastColumn(t)
}

func rowFillEndsAtLastColumn(t *testing.T) {
	t.Helper()
	pinned := func(cfg *DataGridCfg) {
		cfg.Columns = []GridColumnCfg{
			{ID: "name", Title: "Name", Width: gg.SomeF(120), Pin: GridColumnPinLeft},
			{ID: "team", Title: "Team", Width: gg.SomeF(120)},
			{ID: "city", Title: "City", Width: gg.SomeF(120), Pin: GridColumnPinRight},
		}
	}
	tests := []struct {
		name string
		mut  func(*DataGridCfg)
		// wider is true when the grid is wider than its columns, so the
		// row must stop short of the grid's right edge.
		wider bool
	}{
		{name: "grid wider than columns", wider: true},
		{name: "columns wider than grid", mut: func(cfg *DataGridCfg) {
			cfg.Columns = []GridColumnCfg{
				{ID: "name", Title: "Name", Width: gg.SomeF(300)},
				{ID: "team", Title: "Team", Width: gg.SomeF(300)},
			}
		}},
		{name: "pinned, grid wider than columns", mut: pinned, wider: true},
		{name: "pinned, no border, grid wider than columns", mut: func(cfg *DataGridCfg) {
			pinned(cfg)
			cfg.SizeBorder = gg.NoBorder
		}, wider: true},
		{name: "pinned, columns wider than grid", mut: func(cfg *DataGridCfg) {
			pinned(cfg)
			cfg.Columns[1].Width = gg.SomeF(400)
		}},
		{name: "selected row", mut: func(cfg *DataGridCfg) {
			cfg.Selection = GridSelection{SelectedRowIDs: map[string]bool{"1": true}}
		}, wider: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, layout := rowLinesGrid(t, 3, tt.mut)
			grid := rowLinesFind(t, layout, "g")
			gridWidth := grid.Shape.Width
			for _, id := range []string{"g:row:0", "g:row:1", "g:row:2"} {
				row := rowLinesFind(t, layout, id)
				rowFillCheck(t, row)
				// The last cell sits under its header cell: a row cut
				// short would shift it.
				lastCol := cfgLastColumn(tt.mut)
				head := rowLinesFind(t, layout, dataGridHeaderCellID("g", lastCol))
				last := row.Children[len(row.Children)-1].Shape
				if tt.wider && !f32AlmostEqual(last.X, head.Shape.X) {
					t.Errorf("%s: last cell at x=%v, its header at %v", id, last.X, head.Shape.X)
				}
				if tt.wider && row.Shape.Width >= gridWidth-2 {
					t.Errorf("%s is %v wide, the grid %v: want it to stop at its cells",
						id, row.Shape.Width, gridWidth)
				}
			}
		})
	}
}

// cfgLastColumn is the ID of the last column rowLinesGrid builds after mut.
func cfgLastColumn(mut func(*DataGridCfg)) string {
	cfg := DataGridCfg{Columns: []GridColumnCfg{{ID: "name"}, {ID: "team"}}}
	if mut != nil {
		mut(&cfg)
	}
	return cfg.Columns[len(cfg.Columns)-1].ID
}
