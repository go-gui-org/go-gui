package gui

import (
	"math"
	"testing"
)

// Flex columns (#1744): TableCfg.ColumnFlex shares the width the columns
// leave free in the table.

// flexCfg is a two-column table with ID "t".
func flexCfg(flex ...float32) TableCfg {
	return TableCfg{
		ID: "t",
		Data: []TableRowCfg{
			TR([]TableCellCfg{TH("Name"), TH("Size")}),
			TR([]TableCellCfg{TD("alpha"), TD("12")}),
		},
		ColumnFlex: flex,
	}
}

// flexRoot wraps cfg's table in a column of a fixed width.
func flexRoot(width float32, cfg TableCfg) func(*Window) View {
	return func(*Window) View {
		return Column(ContainerCfg{
			Sizing: FixedFit, Width: width, Padding: NoPadding,
			SizeBorder: NoBorder, Content: []View{Table(cfg)},
		})
	}
}

// flexWidths returns the header cell widths of table "t" and the table's
// own width.
func flexWidths(t *testing.T, w *Window, l *Layout) (cells []float32, table float32) {
	t.Helper()
	id := w.ResolveID("t")
	if len(id) != 1 {
		t.Fatalf("ResolveID(t) = %v", id)
	}
	tbl, ok := l.FindByID(id[0])
	if !ok || len(tbl.Children) == 0 {
		t.Fatal("table not found")
	}
	row := &tbl.Children[0]
	// With a frozen header the first child is the header zone.
	if len(hscrollCells(row)) == 0 && len(row.Children) > 0 {
		row = &row.Children[0]
	}
	for _, c := range hscrollCells(row) {
		cells = append(cells, c.Shape.Width)
	}
	return cells, tbl.Shape.Width
}

// flexGutter is the room the table keeps beside its rows: the scrollbar
// gutter and its own border.
func flexGutter() float32 {
	return tableGutter() + 2*defaultContainerStyle.SizeBorder
}

func flexRender(t *testing.T, width float32, cfg TableCfg) (cells []float32, table float32) {
	t.Helper()
	w := NewTestWindow(t, WindowCfg{Width: 800, Height: 400})
	l := w.TestRender(flexRoot(width, cfg))
	// A share that asked for a new frame every frame would never stop.
	if w.layoutPending() {
		t.Error("table did not settle in two passes")
	}
	return flexWidths(t, w, l)
}

func flexNear(a, b float32) bool { return math.Abs(float64(a-b)) < 1.5 }

func TestTableColumnFlexSharesLeftover(t *testing.T) {
	base, _ := flexRender(t, 600, flexCfg())
	got, table := flexRender(t, 600, flexCfg(1))

	if len(got) != 2 || got[1] != base[1] {
		t.Fatalf("cells = %v, base %v: only column 0 grows", got, base)
	}
	if sum := got[0] + got[1]; !flexNear(sum, table-flexGutter()) {
		t.Errorf("row width = %v, want %v", sum, table-flexGutter())
	}
}

func TestTableColumnFlexWeights(t *testing.T) {
	base, _ := flexRender(t, 600, flexCfg())
	got, _ := flexRender(t, 600, flexCfg(1, 3))

	a, b := got[0]-base[0], got[1]-base[1]
	// Stated positively, so a NaN share fails.
	if !(a > 0) || !(math.Abs(float64(b-3*a)) <= 3) {
		t.Errorf("shares = %v and %v, want 1:3", a, b)
	}
}

func TestTableColumnFlexIgnoresBadWeights(t *testing.T) {
	base, _ := flexRender(t, 600, flexCfg())
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	for _, flex := range [][]float32{
		{nan, -1}, {inf, 0}, {0, 0, 5},
	} {
		got, _ := flexRender(t, 600, flexCfg(flex...))
		if len(got) != 2 || got[0] != base[0] || got[1] != base[1] {
			t.Errorf("flex %v: cells = %v, want %v", flex, got, base)
		}
	}
}

// A table narrower than its columns keeps the measured widths and
// scrolls sideways, as without ColumnFlex.
func TestTableColumnFlexNarrowKeepsWidths(t *testing.T) {
	base, _ := flexRender(t, 60, flexCfg())
	got, _ := flexRender(t, 60, flexCfg(1))
	if got[0] != base[0] || got[1] != base[1] {
		t.Errorf("cells = %v, want %v", got, base)
	}
}

// The share follows the table both ways: a shrunk table gives it back.
func TestTableColumnFlexFollowsWidth(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 800, Height: 400})
	// One view for the whole test: a new one (SetView) clears the state,
	// and the share under test with it.
	var width float32
	w.SetView(func(vw *Window) View { return flexRoot(width, flexCfg(1))(vw) })
	for _, next := range []float32{600, 300, 500} {
		width = next
		l := w.TestRender(nil)
		cells, table := flexWidths(t, w, l)
		if table != width {
			t.Fatalf("table width = %v, want %v", table, width)
		}
		if sum := cells[0] + cells[1]; !flexNear(sum, width-flexGutter()) {
			t.Errorf("at %v: row width = %v", width, sum)
		}
	}
}

// A share never holds a parent of Fit width wide: the table reports its
// measured columns to it.
func TestTableColumnFlexFitParentShrinks(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 800, Height: 400})
	sibling := float32(500)
	view := func(*Window) View {
		return Column(ContainerCfg{
			Padding: NoPadding, SizeBorder: NoBorder,
			Content: []View{
				Rectangle(RectangleCfg{
					Width: sibling, Height: 4, Sizing: FixedFixed,
				}),
				Table(flexCfg(1)),
			},
		})
	}
	l := w.TestRender(view)
	if _, table := flexWidths(t, w, l); table != 500 {
		t.Fatalf("table width = %v, want the sibling's 500", table)
	}
	sibling = 200
	w.TestRender(nil)
	l = w.TestRender(nil)
	if _, table := flexWidths(t, w, l); table != 200 {
		t.Errorf("table width = %v, want 200 after the sibling shrank", table)
	}
}

// A table of Fit width grows to its columns, so only MinWidth gives it
// room to share.
func TestTableColumnFlexFitTable(t *testing.T) {
	cfg := flexCfg(1)
	cfg.Sizing = FitFit
	base, _ := flexRender(t, 600, flexCfg())
	got, _ := flexRender(t, 600, cfg)
	if got[0] != base[0] {
		t.Errorf("fit table: cells = %v, want %v", got, base)
	}
	cfg.MinWidth = 400
	got, table := flexRender(t, 600, cfg)
	if sum := got[0] + got[1]; table != 400 || !flexNear(sum, 400-flexGutter()) {
		t.Errorf("MinWidth 400: table %v, row %v", table, got)
	}
	// A smaller MaxWidth wins over MinWidth, as in layout.
	cfg.MaxWidth = 300
	got, table = flexRender(t, 600, cfg)
	if sum := got[0] + got[1]; table != 300 || !flexNear(sum, 300-flexGutter()) {
		t.Errorf("MaxWidth 300: table %v, row %v", table, got)
	}
}

// Frozen header and columns, without cell borders: the edge line between
// frozen and scrolling cells comes out of the free width, so the rows
// fill the body and nothing scrolls sideways.
func TestTableColumnFlexFrozen(t *testing.T) {
	cfg := flexCfg(0, 1)
	cfg.FreezeHeader = true
	cfg.FreezeColumns = 1
	cfg.MaxHeight = 200

	w := NewTestWindow(t, WindowCfg{Width: 800, Height: 400})
	l := w.TestRender(flexRoot(600, cfg))
	id := w.ResolveID("t")
	body, ok := l.FindByID(ScopeID(id[0], "scroll"))
	if !ok || len(body.Children) == 0 {
		t.Fatal("body not found")
	}
	row := body.Children[0].Shape
	if !flexNear(row.Width, 600-flexGutter()) {
		t.Errorf("row width = %v, want %v", row.Width, 600-flexGutter())
	}
	if ext := body.Shape.events.scrollExtentX; ext > row.Width+0.5 {
		t.Errorf("scroll extent %v passes the row width %v", ext, row.Width)
	}
}

// The table alone sets a Fit parent's width: the parent is its measured
// rows plus the room the table keeps beside them, the gutter only once.
func TestTableColumnFlexSetsFitParentWidth(t *testing.T) {
	for _, freeze := range []bool{false, true} {
		cfg := flexCfg(1)
		cfg.FreezeHeader = freeze
		base, _ := flexRender(t, 600, flexCfg())

		w := NewTestWindow(t, WindowCfg{Width: 800, Height: 400})
		view := func(*Window) View {
			return Column(ContainerCfg{
				Padding: NoPadding, SizeBorder: NoBorder,
				Content: []View{Table(cfg)},
			})
		}
		w.TestRender(view)
		l := w.TestRender(nil)
		want := base[0] + base[1] + flexGutter()
		if _, table := flexWidths(t, w, l); !flexNear(table, want) {
			t.Errorf("freeze %v: table width = %v, want %v", freeze, table, want)
		}
	}
}

// Three weights of 0.1 sum to just under one: the shares still add up to
// the free width.
func TestTableShareFlexLosesNoPixel(t *testing.T) {
	for free := float32(1); free <= 300; free++ {
		var sum float32
		for _, w := range tableShareFlex(
			[]float32{0, 0, 0, 0}, []float32{0.1, 0.1, 0.1}, free) {
			sum += w
		}
		if sum != free {
			t.Fatalf("free %v: shares add up to %v", free, sum)
		}
	}
}

// Fit tables with no ID, as Window.Table allows, share no state: one
// frozen and one not must not ask for a new frame forever.
func TestTableColumnFlexNoIDSettles(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 800, Height: 400})
	cfg := flexCfg(1)
	cfg.ID = ""
	cfg.Sizing = FitFit
	cfg.MinWidth = 300
	frozen := cfg
	frozen.FreezeHeader = true
	w.TestRender(func(w *Window) View {
		return Column(ContainerCfg{Content: []View{
			w.Table(cfg), w.Table(frozen),
		}})
	})
	if w.layoutPending() {
		t.Error("tables did not settle")
	}
}

// flexMany renders n flex tables in a column of a fixed width and returns
// the window and the first table's row width.
func flexMany(t *testing.T, n int) (*Window, float32) {
	t.Helper()
	w := NewTestWindow(t, WindowCfg{Width: 800, Height: 400})
	l := w.TestRender(func(*Window) View {
		views := make([]View, 0, n)
		for i := range n {
			cfg := flexCfg(1)
			cfg.ID = ScopeIDN("t", "n", i)
			views = append(views, Table(cfg))
		}
		return Column(ContainerCfg{Sizing: FixedFit, Width: 600,
			Padding: NoPadding, SizeBorder: NoBorder, Content: views})
	})
	tbl, ok := l.FindByID(w.ResolveID(ScopeIDN("t", "n", 0))[0])
	if !ok || len(tbl.Children) == 0 {
		t.Fatal("table not found")
	}
	return w, tbl.Children[0].Shape.Width
}

// Many flex tables still share, and past the number the state map holds
// they must not rebuild forever.
func TestTableColumnFlexCrowdedSettles(t *testing.T) {
	w, row := flexMany(t, capScroll+1)
	if w.layoutPending() || !flexNear(row, 600-flexGutter()) {
		t.Errorf("%d tables: pending %v, row width %v",
			capScroll+1, w.layoutPending(), row)
	}
	if w, _ = flexMany(t, capTableFlex+1); w.layoutPending() {
		t.Errorf("%d tables did not settle", capTableFlex+1)
	}
}

// Large weights keep their ratio.
func TestTableShareFlexLargeWeights(t *testing.T) {
	base := []float32{40, 40}
	want := tableShareFlex(base, []float32{1, 2}, 300)
	for _, k := range []float32{1e6, 1e38} {
		got := tableShareFlex(base, []float32{k, 2 * k}, 300)
		if got[0] != want[0] || got[1] != want[1] {
			t.Errorf("weights %v and %v: %v, want %v", k, 2*k, got, want)
		}
	}
}

// A flex row does not clip: a focus glow of a control in a cell shows
// past the row, as in a table without flex.
func TestTableColumnFlexRowDoesNotClip(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 800, Height: 400})
	l := w.TestRender(flexRoot(600, flexCfg(1)))
	tbl, ok := l.FindByID(w.ResolveID("t")[0])
	if !ok || len(tbl.Children) == 0 {
		t.Fatal("table not found")
	}
	if tbl.Children[0].Shape.Clip {
		t.Error("flex row clips")
	}
}

// In a Row beside a Fill sibling, a shrunk table gives its share back: it
// ends where a fresh layout of the same width does. The table starts from
// its measured columns, not from the shared ones.
func TestTableColumnFlexRowShrinks(t *testing.T) {
	cases := []struct {
		name string
		set  func(*TableCfg)
	}{
		{"plain", func(*TableCfg) {}},
		{"lines", func(c *TableCfg) {
			c.BorderStyle, c.SizeBorder = TableBorderHorizontal, 1
		}},
		{"frozen header", func(c *TableCfg) { c.FreezeHeader = true }},
		{"frozen column", func(c *TableCfg) {
			c.FreezeHeader, c.FreezeColumns = true, 1
			c.BorderStyle, c.SizeBorder = TableBorderHorizontal, 1
		}},
	}
	for _, tc := range cases {
		cfg := flexCfg(1, 1)
		tc.set(&cfg)
		width := float32(600)
		view := func(*Window) View {
			return Column(ContainerCfg{
				Sizing: FixedFit, Width: width, Padding: NoPadding,
				SizeBorder: NoBorder,
				Content: []View{Row(ContainerCfg{
					Sizing: FillFit, Padding: NoPadding,
					SizeBorder: NoBorder, Spacing: NoSpacing,
					Content: []View{
						Table(cfg),
						Column(ContainerCfg{Sizing: FillFit, Padding: NoPadding,
							SizeBorder: NoBorder}),
					},
				})},
			})
		}
		settle := func(w *Window) float32 {
			var l *Layout
			for range 3 {
				l = w.TestRender(nil)
			}
			_, table := flexWidths(t, w, l)
			return table
		}

		w := NewTestWindow(t, WindowCfg{Width: 800, Height: 400})
		w.TestRender(view)
		settle(w)
		width = 400
		got := settle(w)

		fresh := NewTestWindow(t, WindowCfg{Width: 800, Height: 400})
		fresh.TestRender(view)
		if want := settle(fresh); !flexNear(got, want) {
			t.Errorf("%s: shrunk table = %v, fresh = %v", tc.name, got, want)
		}
	}
}

// A shrink under half a pixel still takes the share back: the rows would
// otherwise stay wider than the table and keep a scrollbar.
func TestTableColumnFlexSmallShrink(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 800, Height: 400})
	var width float32
	w.SetView(func(vw *Window) View { return flexRoot(width, flexCfg(1))(vw) })
	for _, next := range []float32{600, 599.6} {
		width = next
		l := w.TestRender(nil)
		cells, _ := flexWidths(t, w, l)
		if sum, room := cells[0]+cells[1], width-flexGutter(); sum > room+0.01 {
			t.Errorf("at %v: row width %v passes the room %v", width, sum, room)
		}
	}
}
