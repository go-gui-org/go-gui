package datagrid

import (
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// Tests for the look of the filter row's inputs (#1451).

// filterLookCfg is a filter row of height h with a 1 px input border and
// 14 px text, no padding.
func filterLookCfg(h float32) *DataGridCfg {
	return &DataGridCfg{
		ShowFilterRow:    true,
		HeaderHeight:     h,
		SizeBorderFilter: gg.BorderPx(1),
		PaddingFilter:    gg.NoPadding,
		TextStyleFilter:  gg.TextStyle{Size: 14},
	}
}

func TestFilterInputLook(t *testing.T) {
	in := dataGridBarInset
	for _, c := range []struct {
		name     string
		cfg      *DataGridCfg
		enabled  bool
		border   float32
		cellPadY float32
	}{
		{"bordered", filterLookCfg(34), true, 1, in},
		{"not filterable", filterLookCfg(34), false, 0, 0},
		{"no border", func() *DataGridCfg {
			c := filterLookCfg(34)
			c.SizeBorderFilter = gg.NoBorder
			return c
		}(), true, 0, 0},
		{"short row drops the gap", func() *DataGridCfg {
			c := filterLookCfg(34)
			c.filterFit = dataGridFilterFit{dropInset: true}
			return c
		}(), true, 1, 0},
		{"shorter row drops the border", func() *DataGridCfg {
			c := filterLookCfg(34)
			c.filterFit = dataGridFilterFit{dropInset: true, dropBorder: true}
			return c
		}(), true, 0, 0},
	} {
		look := dataGridFilterInputLook(c.cfg, c.enabled)
		if got := look.border.Or(0); got != c.border {
			t.Errorf("%s: border %v, want %v", c.name, got, c.border)
		}
		if got := look.cellPadding.Or(gg.PaddingNone).Top; got != c.cellPadY {
			t.Errorf("%s: cell padding top %v, want %v", c.name, got, c.cellPadY)
		}
		// A bordered input keeps the theme's focus border; setting
		// Border alone would pin the focus border to it.
		if c.border > 0 && look.colors.BorderFocus != gg.CurrentTheme().ColorBorderFocus {
			t.Errorf("%s: focus border %v, want the theme's", c.name, look.colors.BorderFocus)
		}
	}
}

// The inputs give up the gap first, then the border, as the row gets
// too short for a line of text in them.
func TestFilterFitShortRows(t *testing.T) {
	w := gg.NewWindow(gg.WindowCfg{})
	defer w.Close()
	for _, c := range []struct {
		h    float32
		want dataGridFilterFit
	}{
		{34, dataGridFilterFit{}},
		{22, dataGridFilterFit{}},                                  // 20 room, 14 after the gap
		{20, dataGridFilterFit{dropInset: true}},                   // 18 room, 12 after the gap
		{16, dataGridFilterFit{dropInset: true}},                   // 14 room
		{15, dataGridFilterFit{dropInset: true, dropBorder: true}}, // 13 room
		{0, dataGridFilterFit{dropInset: true, dropBorder: true}},
	} {
		if got := newDataGridFilterFit(filterLookCfg(c.h), w); got != c.want {
			t.Errorf("row %v: fit %+v, want %+v", c.h, got, c.want)
		}
	}
}

// In a rendered grid with a short header the filter input drops its
// border and fills its cell.
func TestFilterInputShortHeaderRendered(t *testing.T) {
	for _, c := range []struct {
		h      float32
		border float32
	}{{34, 1}, {14, 0}} {
		_, layout := rowLinesGrid(t, 2, func(cfg *DataGridCfg) {
			cfg.ShowFilterRow = true
			cfg.HeaderHeight = c.h
			cfg.SizeBorderFilter = gg.BorderPx(1)
			cfg.TextStyleFilter = gg.TextStyle{Size: 14}
			cfg.Columns[0].Filterable = true
		})
		in := rowLinesFind(t, layout, gg.ScopeID("g", "filter", "name")).Shape
		if in.SizeBorder != c.border {
			t.Errorf("header %v: input border %v, want %v", c.h, in.SizeBorder, c.border)
		}
	}
}
