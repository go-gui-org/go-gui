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

// In a rendered grid a header the app sets too short for the filter
// row grows to fit it, so the filter input keeps its border (#1456).
func TestFilterInputShortHeaderRendered(t *testing.T) {
	for _, c := range []struct {
		h      float32
		border float32
	}{{34, 1}, {14, 1}} {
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

// The filter cell's own border takes room too. With 1 px cell borders
// and 14 px text, a 22 px row is too short for the gap around the input
// (20 room less 2 for the cell border, 6 for the gap), and 24 px is
// not. In a rendered grid the input's text then always gets its line.
func TestFilterFitCountsCellBorder(t *testing.T) {
	w := gg.NewWindow(gg.WindowCfg{})
	defer w.Close()
	for _, c := range []struct {
		h    float32
		want dataGridFilterFit
	}{
		{24, dataGridFilterFit{}},
		{22, dataGridFilterFit{dropInset: true}},
	} {
		cfg := filterLookCfg(c.h)
		cfg.SizeBorder = gg.BorderPx(1)
		if got := newDataGridFilterFit(cfg, w); got != c.want {
			t.Errorf("row %v: fit %+v, want %+v", c.h, got, c.want)
		}
	}
	for _, h := range []float32{18, 20, 22, 24, 26} {
		_, layout := rowLinesGrid(t, 2, func(cfg *DataGridCfg) {
			cfg.ShowFilterRow = true
			cfg.HeaderHeight = h
			cfg.SizeBorder = gg.BorderPx(1)
			cfg.SizeBorderFilter = gg.BorderPx(1)
			cfg.PaddingFilter = gg.NoPadding
			cfg.TextStyleFilter = gg.TextStyle{Size: 14}
			cfg.Columns[0].Filterable = true
		})
		in := rowLinesFind(t, layout, gg.ScopeID("g", "filter", "name")).Shape
		if room := in.Height - in.Padding.Height() - 2*in.SizeBorder; room < 14 {
			t.Errorf("row %v: %.0f px for the filter text, want 14", h, room)
		}
	}
}

// A frozen header and filter row too short for the rows' overlap do not
// overlap. With a 1 px header and a 2 px border the overlap took the
// whole band: it was 0 px high and neither row was built (#1451). Since
// #1456 a grid built by New fits its header to the text and the border,
// so only an unfitted cfg reaches this.
func TestFrozenHeaderBandTooShortToOverlap(t *testing.T) {
	for _, c := range []struct {
		header, band, overlap float32
	}{
		{1, 2, 0},
		{2, 4, 0},
		{3, 4, 2},
		{34, 66, 2},
	} {
		cfg := &DataGridCfg{HeaderHeight: c.header, RowHeight: 30,
			SizeBorder: gg.BorderPx(2), ShowFilterRow: true}
		if got := dataGridFrozenHeaderOverlap(cfg); got != c.overlap {
			t.Errorf("header %v: overlap %v, want %v", c.header, got, c.overlap)
		}
		if got := dataGridFrozenHeaderHeight(cfg); got != c.band {
			t.Errorf("header %v: band %v, want %v", c.header, got, c.band)
		}
	}
}

// The border of ThemeCfg.Input reaches the filter row's inputs (matching the toolbar's
// quick filter) unless the grid sets SizeBorderFilter itself, and the toolbar's
// minimum line height counts the thicker input border too (issue #1507).
func TestFilterInputBorderFollowsInputShape(t *testing.T) {
	prior := gg.CurrentTheme()
	t.Cleanup(func() { gg.SetTheme(prior) })

	gg.SetTheme(gg.ThemeDark.WithChanges(func(c *gg.ThemeCfg) { c.Input = gg.WidgetShape{SizeBorder: gg.BorderPx(4)} }))

	t.Run("unset SizeBorderFilter takes patched border", func(t *testing.T) {
		_, layout := rowLinesGrid(t, 2, func(cfg *DataGridCfg) {
			cfg.ShowFilterRow = true
			cfg.ShowQuickFilter = true
			cfg.HeaderHeight = 14
			cfg.TextStyleFilter = gg.TextStyle{Size: 14}
			cfg.Columns[0].Filterable = true
		})
		filterIn := rowLinesFind(t, layout, gg.ScopeID("g", "filter", "name")).Shape
		quickIn := rowLinesFind(t, layout, gg.ScopeID("g", "quick_filter")).Shape
		if filterIn.SizeBorder != 4 {
			t.Errorf("filter input SizeBorder = %v, want 4", filterIn.SizeBorder)
		}
		if quickIn.SizeBorder != 4 {
			t.Errorf("quick filter SizeBorder = %v, want 4", quickIn.SizeBorder)
		}
		if room := filterIn.Height - filterIn.Padding.Height() - 2*filterIn.SizeBorder; room < 14 {
			t.Errorf("filter input text room = %v, want >= 14", room)
		}
		if room := quickIn.Height - quickIn.Padding.Height() - 2*quickIn.SizeBorder; room < 14 {
			t.Errorf("quick filter text room = %v, want >= 14", room)
		}
	})

	t.Run("toolbar without filter row fits patched input border", func(t *testing.T) {
		_, layout := rowLinesGrid(t, 2, func(cfg *DataGridCfg) {
			cfg.ShowFilterRow = false
			cfg.ShowQuickFilter = true
			cfg.HeaderHeight = 14
			cfg.TextStyleFilter = gg.TextStyle{Size: 14}
		})
		quickIn := rowLinesFind(t, layout, gg.ScopeID("g", "quick_filter")).Shape
		if quickIn.SizeBorder != 4 {
			t.Errorf("quick filter SizeBorder = %v, want 4", quickIn.SizeBorder)
		}
		if room := quickIn.Height - quickIn.Padding.Height() - 2*quickIn.SizeBorder; room < 14 {
			t.Errorf("quick filter text room = %v, want >= 14", room)
		}
	})

	t.Run("explicit SizeBorderFilter beats ThemeCfg.Input", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			border gg.Border
			want   float32
		}{
			{"explicit px", gg.BorderPx(2), 2},
			{"NoBorder", gg.NoBorder, 0},
		} {
			t.Run(tc.name, func(t *testing.T) {
				_, layout := rowLinesGrid(t, 2, func(cfg *DataGridCfg) {
					cfg.ShowFilterRow = true
					cfg.SizeBorderFilter = tc.border
					cfg.Columns[0].Filterable = true
				})
				filterIn := rowLinesFind(t, layout, gg.ScopeID("g", "filter", "name")).Shape
				if filterIn.SizeBorder != tc.want {
					t.Errorf("filter input SizeBorder = %v, want %v", filterIn.SizeBorder, tc.want)
				}
			})
		}
	})

	t.Run("NoBorder in ThemeCfg.Input clears filter border and keeps toolbar button border room", func(t *testing.T) {
		gg.SetTheme(gg.ThemeDark.WithChanges(func(c *gg.ThemeCfg) { c.Input = gg.WidgetShape{SizeBorder: gg.NoBorder} }))
		w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
		cfg := dataGridFitCfg()
		cfg.ShowFilterRow = true
		cfg.HeaderHeight = 14
		cfg.TextStyleFilter = gg.TextStyle{Size: 14}
		cfg.Columns[0].Filterable = true
		resolved := dataGridResolveInputCfg(w, cfg)
		if got := resolved.SizeBorderFilter.Or(-1); got != 0 {
			t.Errorf("SizeBorderFilter = %v, want 0", got)
		}
		// Toolbar buttons still carry the theme's base border (1 px).
		wantToolbarMin := dataGridCeilPx(14+2*gg.CurrentTheme().Cfg.SizeBorder+2*dataGridBarInset, 1)
		if resolved.toolbarMin != wantToolbarMin {
			t.Errorf("toolbarMin = %v, want %v", resolved.toolbarMin, wantToolbarMin)
		}
	})
}

// A toolbar without the quick filter has no input, so a thick ThemeCfg.Input
// border does not make it taller (issue #1507).
func TestToolbarWithoutInputIgnoresInputShapeBorder(t *testing.T) {
	prior := gg.CurrentTheme()
	t.Cleanup(func() { gg.SetTheme(prior) })

	for _, tc := range []struct {
		name string
		mut  func(*DataGridCfg)
	}{
		{"column chooser", func(cfg *DataGridCfg) { cfg.ShowColumnChooser = true }},
		{"CRUD buttons", func(cfg *DataGridCfg) {
			cfg.ShowCRUDToolbar = true
			cfg.OnRowsChange = func([]GridRow, gg.EventCtx) {}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			height := func(theme gg.Theme) float32 {
				gg.SetTheme(theme)
				_, layout := rowLinesGrid(t, 2, func(cfg *DataGridCfg) {
					cfg.HeaderHeight = 14
					tc.mut(cfg)
				})
				return rowLinesFind(t, layout, gg.ScopeID("g", "toolbar")).Shape.Height
			}
			want := height(gg.ThemeDark)
			got := height(gg.ThemeDark.WithChanges(func(c *gg.ThemeCfg) { c.Input = gg.WidgetShape{SizeBorder: gg.BorderPx(12)} }))
			if got != want {
				t.Errorf("toolbar height = %v with a 12 px input border, want %v", got, want)
			}
		})
	}
}
