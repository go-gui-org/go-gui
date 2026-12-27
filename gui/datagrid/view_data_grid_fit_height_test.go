package datagrid

import (
	"strconv"
	"testing"

	glyph "github.com/go-gui-org/go-glyph"
	gg "github.com/go-gui-org/go-gui/gui"
)

// dataGridScaleTextMeasurer gives a line of text 1.15 times its size,
// as the real text system does with the default font, so line heights
// grow with the text.
type dataGridScaleTextMeasurer struct{}

func (dataGridScaleTextMeasurer) TextWidth(text string, style gg.TextStyle) float32 {
	return float32(len(text)) * style.Size * 0.5
}

func (dataGridScaleTextMeasurer) TextHeight(_ string, style gg.TextStyle) float32 {
	return style.Size * 1.15
}

func (dataGridScaleTextMeasurer) FontHeight(style gg.TextStyle) float32 {
	return style.Size * 1.15
}

func (dataGridScaleTextMeasurer) FontAscent(style gg.TextStyle) float32 {
	return style.Size * 0.9
}

func (dataGridScaleTextMeasurer) LayoutText(_ string, style gg.TextStyle, _ float32) (glyph.Layout, error) {
	return glyph.Layout{Height: style.Size * 1.15}, nil
}

// dataGridLargeText sets every text style of the grid to size.
func dataGridLargeText(cfg *DataGridCfg, size float32) {
	s := gg.CurrentDataGridStyle()
	cfg.TextStyle, cfg.TextStyleHeader, cfg.TextStyleFilter = s.TextStyle, s.TextStyleHeader, s.TextStyleFilter
	cfg.TextStyle.Size, cfg.TextStyleHeader.Size, cfg.TextStyleFilter.Size = size, size, size
}

func dataGridFitCfg() DataGridCfg {
	return DataGridCfg{
		ID: "g",
		Columns: []GridColumnCfg{
			{ID: "name", Title: "Name", Width: gg.SomeF(120)},
			{ID: "val", Title: "Value", Width: gg.SomeF(120)},
		},
		Rows:            makeTestRows(3),
		Sizing:          gg.FillFixed,
		Height:          240,
		ShowQuickFilter: true,
		ShowCRUDToolbar: true,
		OnQueryChange:   func(GridQueryState, gg.EventCtx) {},
		OnRowsChange:    func([]GridRow, gg.EventCtx) {},
	}
}

// Unset heights stay at 30 and 34 px at the default text size and grow
// to fit larger text. Heights the app sets grow too when the text needs
// more, and a toolbar or pager line is never shorter than its controls
// (#1456). A 28 px line is 32.2
// px; a row or header adds padding and border to 38.2; a toolbar line
// adds the control border (1 px each side) and the 3 px gaps to 40.2;
// the pager's controls have no border, and PaddingFilter is unset. Each
// height is rounded up to whole device pixels: 1 px at scale 1, 0.5 px
// at scale 2.
func TestDataGridHeightsFollowTheText(t *testing.T) {
	for _, c := range []struct {
		name        string
		scale       float32 // 0: 1
		filterOnly  bool    // size is the filter row's text only, which is shown
		noFilterRow bool
		size        float32 // 0: the theme's
		row, header float32 // set by the app; 0: unset
		wantRow     float32
		wantHeader  float32
		wantToolbar float32
		wantPager   float32
	}{
		{name: "default text", wantRow: 30, wantHeader: 34, wantToolbar: 34, wantPager: 30},
		{name: "28 px text", size: 28, wantRow: 39, wantHeader: 39, wantToolbar: 41, wantPager: 39},
		// 46 + 6 is a whole 52, give or take float noise: no extra pixel.
		{name: "40 px text", size: 40, wantRow: 52, wantHeader: 52, wantToolbar: 54, wantPager: 52},
		{name: "28 px text at scale 2", scale: 2, size: 28, wantRow: 38.5, wantHeader: 38.5, wantToolbar: 40.5, wantPager: 38.5},
		{name: "28 px text, short heights set", size: 28, row: 20, header: 22, wantRow: 39, wantHeader: 39, wantToolbar: 41, wantPager: 39},
		{name: "28 px text, tall heights set", size: 28, row: 50, header: 60, wantRow: 50, wantHeader: 60, wantToolbar: 60, wantPager: 50},
		{name: "default text, short heights set", row: 12, header: 12, wantRow: 23, wantHeader: 23, wantToolbar: 25, wantPager: 23},
		// The filter row takes the header's height: 28 px filter text,
		// its 1 px input border and the cell's border make the header
		// 32.2 + 2 + 2 = 36.2, so 37.
		{name: "28 px filter text", filterOnly: true, size: 28, wantRow: 30, wantHeader: 37, wantToolbar: 41, wantPager: 33},
		{name: "28 px filter text, no filter row", filterOnly: true, noFilterRow: true, size: 28, wantRow: 30, wantHeader: 34, wantToolbar: 41, wantPager: 33},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
			w.SetTextMeasurer(dataGridScaleTextMeasurer{})
			w.BackingScale = max(c.scale, 1)
			cfg := dataGridFitCfg()
			switch {
			case c.filterOnly:
				// No row delete: its × shows filter text, which rows
				// fit (TestDataGridRowsFitTheDeleteButton).
				cfg.AllowDelete = new(false)
				cfg.ShowFilterRow = !c.noFilterRow
				cfg.TextStyleFilter = gg.CurrentDataGridStyle().TextStyleFilter
				cfg.TextStyleFilter.Size = c.size
			case c.size > 0:
				dataGridLargeText(&cfg, c.size)
			}
			cfg.RowHeight, cfg.HeaderHeight = c.row, c.header
			got := dataGridResolveInputCfg(w, cfg)
			if !near(got.RowHeight, c.wantRow, 0.01) || !near(got.HeaderHeight, c.wantHeader, 0.01) {
				t.Errorf("row %v header %v, want %v and %v", got.RowHeight, got.HeaderHeight, c.wantRow, c.wantHeader)
			}
			if h := dataGridToolbarLineHeight(&got); !near(h, c.wantToolbar, 0.01) {
				t.Errorf("toolbar line %v, want %v", h, c.wantToolbar)
			}
			if h := dataGridPagerHeight(&got); !near(h, c.wantPager, 0.01) {
				t.Errorf("pager %v, want %v", h, c.wantPager)
			}
		})
	}
}

// The pager of a grid with a short row the app sets grows to hold its
// controls whole: with header text larger than the rest, whose line the
// arrows take, with a large PaddingFilter, and with no more than the
// row asks for. Every control stays inside the pager's padding: the row
// count's wrapper has no border to add (#1456).
func TestDataGridPagerKeepsItsControlsWhole(t *testing.T) {
	for _, c := range []struct {
		name string
		mut  func(*DataGridCfg)
		line float32 // the arrows' line
	}{
		{name: "large header text", line: 28 * 1.15, mut: func(cfg *DataGridCfg) {
			cfg.TextStyleHeader = gg.CurrentDataGridStyle().TextStyleHeader
			cfg.TextStyleHeader.Size = 28
			cfg.HeaderHeight = 22
		}},
		{name: "large PaddingFilter", line: 14 * 1.15, mut: func(cfg *DataGridCfg) {
			cfg.PaddingFilter = gg.PadAll(10)
		}},
		{name: "default text", line: 14 * 1.15, mut: func(*DataGridCfg) {}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 900, Height: 400})
			w.SetTextMeasurer(dataGridScaleTextMeasurer{})
			cfg := dataGridFitCfg()
			cfg.Height = 380
			cfg.RowHeight = 20
			cfg.PageSize = 2
			c.mut(&cfg)
			w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
			w.TestRender(nil)
			root := w.TestRender(nil)
			pager, ok := root.FindByID(gg.ScopeID("g", "pager"))
			if !ok {
				t.Fatal("pager not found")
			}
			prev, ok := root.FindByID(gg.ScopeID("g", "pager_prev"))
			if !ok {
				t.Fatal("pager arrow not found")
			}
			p, a := pager.Shape, prev.Shape
			if a.Height < c.line-0.01 {
				t.Errorf("arrow %v high, want at least %v", a.Height, c.line)
			}
			for i := range pager.Children {
				k := pager.Children[i].Shape
				if k.Float || k.OverDraw { // the scrollbar lies over the controls
					continue
				}
				if k.Y < p.Y+p.Padding.Top-0.01 || k.Y+k.Height > p.Y+p.Height-p.Padding.Bottom+0.01 {
					t.Errorf("control %d (%q) at %v+%v outside the pager %v+%v less its padding",
						i, k.ID, k.Y, k.Height, p.Y, p.Height)
				}
			}
		})
	}
}

// With 28 px text the rows and the header that the frame lays out fit
// the text (#1456).
func TestDataGridLargeTextRowsFit(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
	w.SetTextMeasurer(dataGridScaleTextMeasurer{})
	w.BackingScale = 1
	cfg := dataGridFitCfg()
	dataGridLargeText(&cfg, 28)
	w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	root := w.TestRender(nil)
	row, ok := root.FindByID(gg.ScopeID("g", "row", "a"))
	if !ok {
		t.Fatal("row a not found")
	}
	if want := float32(39); !near(row.Shape.Height, want, 0.01) {
		t.Errorf("row height %v, want %v", row.Shape.Height, want)
	}
}

// A header the app sets too short grows to fit its text (22 px here),
// which is still shorter than the toolbar's controls: the toolbar line
// grows further to hold the search input whole (#1456).
func TestDataGridToolbarKeepsItsControlsWhole(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 1100, Height: 300})
	w.SetTextMeasurer(dataGridRenderTextMeasurer{})
	cfg := dataGridFitCfg()
	cfg.HeaderHeight = 18
	w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	w.TestRender(nil)
	root := w.TestRender(nil)
	line, ok := root.FindByID(gg.ScopeIDN(gg.ScopeID("g", "toolbar"), "line", 0))
	if !ok {
		t.Fatal("toolbar line not found")
	}
	input, ok := root.FindByID(gg.ScopeID("g", "quick_filter"))
	if !ok {
		t.Fatal("search input not found")
	}
	border := gg.CurrentTheme().Cfg.SizeBorder
	// dataGridRenderTextMeasurer gives a line 16 px.
	if want := 16 + 2*border; input.Shape.Height < want {
		t.Errorf("search input %v high, want at least %v", input.Shape.Height, want)
	}
	if input.Shape.Y < line.Shape.Y || input.Shape.Y+input.Shape.Height > line.Shape.Y+line.Shape.Height {
		t.Errorf("search input %v+%v sticks out of its line %v+%v",
			input.Shape.Y, input.Shape.Height, line.Shape.Y, line.Shape.Height)
	}
}

// TestGoldenDataGridLargeText records a grid with 28 px text, its
// toolbar, filter row and pager: each band fits its text and controls
// (#1456).
func TestGoldenDataGridLargeText(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 900, Height: 420})
	w.SetTextMeasurer(dataGridScaleTextMeasurer{})
	w.BackingScale = 1
	w.SetView(func(w *gg.Window) gg.View {
		cfg := dataGridFitCfg()
		dataGridLargeText(&cfg, 28)
		cfg.Columns[0].Filterable = true
		cfg.ShowFilterRow = true
		cfg.Rows = makeTestRows(6)
		cfg.PageSize = 3
		cfg.Height = 400
		return New(w, cfg)
	})
	// The toolbar picks its line count from the frame before.
	w.TestRender(nil)
	w.TestGolden(t, gg.GoldenCfg{Name: "data_grid_large_text", Dir: "testdata/goldens"})
}

// A source grid's loading band is one row high, and at least one line
// of its text and PaddingFilter, rounded up to whole pixels: with a
// short row and 28 px filter text, it is 33 px (a 32.2 px line), and
// 53 px with a 10 px PaddingFilter. After another row its fill starts
// below that row's 1 px line, so it is 1 px higher (#1456).
func TestDataGridSourceStatusBandFitsItsText(t *testing.T) {
	for _, c := range []struct {
		name     string
		pad      gg.Padding
		afterRow bool
		want     float32
	}{
		{name: "no padding", want: 33},
		{name: "10 px padding", pad: gg.PadAll(10), want: 53},
		{name: "after a row", afterRow: true, want: 34},
		{name: "10 px padding after a row", pad: gg.PadAll(10), afterRow: true, want: 54},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
			w.SetTextMeasurer(dataGridScaleTextMeasurer{})
			w.BackingScale = 1
			cfg := dataGridFitCfg()
			cfg.RowHeight = 20
			cfg.AllowDelete = new(false) // keep the row at 30: the × shows filter text
			cfg.PaddingFilter = c.pad
			cfg.TextStyleFilter = gg.CurrentDataGridStyle().TextStyleFilter
			cfg.TextStyleFilter.Size = 28
			got := dataGridResolveInputCfg(w, cfg)
			band := dataGridSourceStatusRow(&got, "Loading", c.afterRow).GenerateLayout(w)
			if h := band.Shape.Height; !near(h, c.want, 0.01) {
				t.Errorf("band %v high, want %v", h, c.want)
			}
		})
	}
}

// With GroupBy, an unset row fits a line of the header text too: group
// rows are one row high and show it. With header text of 28 px and body
// text of 14 px, rows are 39 px; without GroupBy they stay 30 (#1456).
func TestDataGridGroupRowsFitTheHeaderText(t *testing.T) {
	for _, c := range []struct {
		name    string
		groupBy []string
		want    float32
	}{
		{name: "grouped", groupBy: []string{"name"}, want: 39},
		{name: "not grouped", want: 30},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
			w.SetTextMeasurer(dataGridScaleTextMeasurer{})
			w.BackingScale = 1
			cfg := dataGridFitCfg()
			cfg.GroupBy = c.groupBy
			cfg.TextStyleHeader = gg.CurrentDataGridStyle().TextStyleHeader
			cfg.TextStyleHeader.Size = 28
			if got := dataGridResolveInputCfg(w, cfg).RowHeight; !near(got, c.want, 0.01) {
				t.Errorf("row %v, want %v", got, c.want)
			}
		})
	}
}

// A row scrolled to by index under a header and filter row that scroll
// with the rows lands where it was asked to, also when the header the
// app set short grows to fit 28 px text: the scroll APIs count the
// grown header (#1456).
func TestDataGridGrownScrollingHeaderScrollsToRow(t *testing.T) {
	for _, c := range []struct {
		name string
		do   func(w *gg.Window) bool
		top  bool
	}{
		{"ScrollToRowAt top", func(w *gg.Window) bool { return ScrollToRowAt(w, "g", 150, 0) }, true},
		{"ScrollToRowAt bottom", func(w *gg.Window) bool { return ScrollToRowAt(w, "g", 150, 1) }, false},
		{"ScrollRowIntoView", func(w *gg.Window) bool { return ScrollRowIntoView(w, "g", 150) }, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 400})
			w.SetTextMeasurer(dataGridScaleTextMeasurer{})
			w.BackingScale = 1
			cfg := dataGridFitCfg()
			cfg.Rows = make([]GridRow, 300)
			for i := range cfg.Rows {
				id := strconv.Itoa(i)
				cfg.Rows[i] = GridRow{ID: id, Cells: map[string]string{"name": "r" + id, "val": id}}
			}
			cfg.Height = 380
			cfg.HeaderHeight = 22
			cfg.ShowFilterRow = true
			cfg.FreezeHeader = new(false)
			dataGridLargeText(&cfg, 28)
			if got := dataGridResolveInputCfg(w, cfg).HeaderHeight; got <= 22 {
				t.Fatalf("header %v, want it grown past 22", got)
			}
			w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
			if !c.do(w) {
				t.Fatal("scroll call = false")
			}
			w.TestRender(nil)
			root := w.TestRender(nil)
			body, ok := root.FindByID(ScrollID("g"))
			if !ok {
				t.Fatal("scroll body not found")
			}
			row, ok := root.FindByID(gg.ScopeID("g", "row", "150"))
			if !ok {
				t.Fatal("row 150 not found")
			}
			b, r := body.Shape, row.Shape
			if c.top {
				if top := b.Y + b.Padding.Top; !near(r.Y, top, 0.01) {
					t.Errorf("row 150 starts at %v, want the viewport top %v", r.Y, top)
				}
				return
			}
			if bottom := b.Y + b.Height - b.Padding.Bottom; !near(r.Y+r.Height, bottom, 0.01) {
				t.Errorf("row 150 ends at %v, want the viewport bottom %v", r.Y+r.Height, bottom)
			}
		})
	}
}

// A column's own TextStyle replaces the grid's in its cells, so the
// rows fit it too; a hidden column's style does not count. With every
// column hidden the grid still shows the first, so its style counts.
// A column with no ID is not shown.
func TestDataGridRowsFitAColumnTextStyle(t *testing.T) {
	for _, c := range []struct {
		name   string
		hidden []string
		noID   bool
		want   float32
	}{
		{name: "shown", want: 39},
		{name: "hidden", hidden: []string{"val"}, want: 30},
		{name: "all hidden, first shown", hidden: []string{"name", "val"}, want: 39},
		{name: "no ID", noID: true, want: 30},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
			w.SetTextMeasurer(dataGridScaleTextMeasurer{})
			w.BackingScale = 1
			cfg := dataGridFitCfg()
			big := gg.CurrentDataGridStyle().TextStyle
			big.Size = 28
			cfg.Columns[1].TextStyle = &big
			if c.noID {
				cfg.Columns[1].ID = ""
			}
			if c.hidden != nil {
				cfg.HiddenColumnIDs = map[string]bool{}
				for _, id := range c.hidden {
					cfg.HiddenColumnIDs[id] = true
				}
				// The shown one is the first in this order.
				cfg.ColumnOrder = []string{"val", "name"}
			}
			if got := dataGridResolveInputCfg(w, cfg).RowHeight; !near(got, c.want, 0.01) {
				t.Errorf("row %v, want %v", got, c.want)
			}
		})
	}
}

// The header label's wrapper clips the title. It takes no border of
// its own, so the 28 px title keeps its whole 32.2 px line.
func TestDataGridHeaderLabelKeepsItsLine(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 400})
	w.SetTextMeasurer(dataGridScaleTextMeasurer{})
	w.BackingScale = 1
	cfg := dataGridFitCfg()
	dataGridLargeText(&cfg, 28)
	w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	root := w.TestRender(nil)
	cell, ok := root.FindByID(dataGridHeaderCellID("g", "name"))
	if !ok {
		t.Fatal("header cell not found")
	}
	found := false
	for i := range cell.Children {
		k := cell.Children[i].Shape
		if !k.Clip {
			continue
		}
		found = true
		if room := k.Height - k.Padding.Height() - 2*k.SizeBorder; room < 28*1.15-0.01 {
			t.Errorf("label wrapper leaves %v px for a %v px line", room, 28*1.15)
		}
	}
	if !found {
		t.Fatal("label wrapper not found")
	}
}

// dataGridParentOf returns the shape whose child has the absolute ID id.
func dataGridParentOf(l *gg.Layout, id string) (*gg.Shape, bool) {
	for i := range l.Children {
		if l.Children[i].Shape.ID == id {
			return l.Shape, true
		}
		if p, ok := dataGridParentOf(&l.Children[i], id); ok {
			return p, true
		}
	}
	return nil, false
}

// The wrappers around a cell editor and around the header's reorder
// buttons are structural: they take no border, which would take room
// from the editor and the buttons (#1456).
func TestDataGridControlWrappersTakeNoBorder(t *testing.T) {
	t.Run("cell editor", func(t *testing.T) {
		w := editBlurOpen(t)
		root := w.TestRender(nil)
		cell, ok := root.FindByID(gg.ScopeID("g", "cell", "2", "email"))
		if !ok || len(cell.Children) == 0 {
			t.Fatal("editing cell not found")
		}
		if b := cell.Children[0].Shape.SizeBorder; b != 0 {
			t.Errorf("editor wrapper border %v, want 0", b)
		}
	})
	t.Run("reorder buttons", func(t *testing.T) {
		w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
		cfg := dataGridFitCfg()
		cfg.Columns[0].Width = gg.SomeF(200)
		cfg.Columns[0].Reorderable = true
		cfg.OnColumnOrderChange = func([]string, gg.EventCtx) {}
		w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
		w.SetFocus(dataGridHeaderCellID("g", "name"))
		w.TestRender(nil)
		root := w.TestRender(nil)
		row, ok := dataGridParentOf(root, gg.ScopeID("g", dataGridReorderLeftScope, "name"))
		if !ok {
			t.Fatal("reorder buttons not found")
		}
		if row.SizeBorder != 0 {
			t.Errorf("reorder wrapper border %v, want 0", row.SizeBorder)
		}
	})
}

// A column whose TextStyle is empty shows the theme's text, as gg.Text
// draws an empty style, so the rows fit that: 28 px theme text over
// 14 px grid text gives 39 px rows.
func TestDataGridRowsFitAnEmptyColumnTextStyle(t *testing.T) {
	// SetTheme also installs the theme's styles package-wide, where a
	// later test that builds no frame would read them. Restore the app
	// default: a nil window's Theme. CurrentTheme is the theme installed
	// last, which can be another test window's own.
	saved := (*gg.Window)(nil).Theme()
	t.Cleanup(func() { gg.SetTheme(saved) })
	big := gg.ThemeLight.Cfg
	big.TextStyleDef.Size = 28
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
	w.SetTheme(gg.ThemeMaker(big))
	w.SetTextMeasurer(dataGridScaleTextMeasurer{})
	w.BackingScale = 1
	cfg := dataGridFitCfg()
	dataGridLargeText(&cfg, 14)
	cfg.Columns[1].TextStyle = &gg.TextStyle{}
	w.TestRender(func(w *gg.Window) gg.View { return New(w, cfg) })
	root := w.TestRender(nil)
	row, ok := root.FindByID(gg.ScopeID("g", "row", cfg.Rows[0].ID))
	if !ok {
		t.Fatal("row not found")
	}
	if got := row.Shape.Height; !near(got, 39, 0.01) {
		t.Errorf("row %v, want 39", got)
	}
}

// The row delete button's × shows filter text, so with row delete on,
// rows fit a line of it: 28 px filter text over 14 px body text gives
// 39 px rows. Without row delete, or without the CRUD toolbar, the
// rows stay 30 px.
func TestDataGridRowsFitTheDeleteButton(t *testing.T) {
	for _, c := range []struct {
		name string
		mut  func(*DataGridCfg)
		want float32
	}{
		{name: "row delete", mut: func(*DataGridCfg) {}, want: 39},
		{name: "delete off", mut: func(c *DataGridCfg) { c.AllowDelete = new(false) }, want: 30},
		{name: "no CRUD toolbar", mut: func(c *DataGridCfg) { c.ShowCRUDToolbar = false }, want: 30},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
			w.SetTextMeasurer(dataGridScaleTextMeasurer{})
			w.BackingScale = 1
			cfg := dataGridFitCfg()
			cfg.TextStyleFilter = gg.CurrentDataGridStyle().TextStyleFilter
			cfg.TextStyleFilter.Size = 28
			c.mut(&cfg)
			if got := dataGridResolveInputCfg(w, cfg).RowHeight; !near(got, c.want, 0.01) {
				t.Errorf("row %v, want %v", got, c.want)
			}
		})
	}
}

// A hidden header draws no text, so its text does not grow
// HeaderHeight, which the toolbar lines take. The filter row still
// sets it: 28 px filter text with the filter row gives 37.
func TestDataGridHiddenHeaderFitsOnlyTheFilterRow(t *testing.T) {
	hide := false
	for _, c := range []struct {
		name      string
		filterRow bool
		want      float32
	}{
		{name: "hidden header", want: 34},
		{name: "hidden header, filter row", filterRow: true, want: 37},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 600, Height: 300})
			w.SetTextMeasurer(dataGridScaleTextMeasurer{})
			w.BackingScale = 1
			cfg := dataGridFitCfg()
			cfg.ShowHeader = &hide
			cfg.AllowDelete = new(false)
			cfg.TextStyleHeader = gg.CurrentDataGridStyle().TextStyleHeader
			cfg.TextStyleHeader.Size = 40
			cfg.ShowFilterRow = c.filterRow
			if c.filterRow {
				cfg.TextStyleFilter = gg.CurrentDataGridStyle().TextStyleFilter
				cfg.TextStyleFilter.Size = 28
			}
			if got := dataGridResolveInputCfg(w, cfg).HeaderHeight; !near(got, c.want, 0.01) {
				t.Errorf("header %v, want %v", got, c.want)
			}
		})
	}
}
