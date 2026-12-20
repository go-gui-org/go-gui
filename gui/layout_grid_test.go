package gui

import (
	"strings"
	"testing"
)

// Tests for the Grid layout (issue #1579, docs/specs/grid-layout.md).
//
// Every grid here has the ID "g" and no padding or border, so a cell's
// effective ID is "g:<leaf>" and track sums equal the grid size.

// gbox is a Fixed box: its size never depends on the track it sits in.
func gbox(id string, w, h float32) View {
	return Column(ContainerCfg{
		ID: id, Width: w, Height: h, Sizing: FixedFixed,
		Padding: PaddingNone, SizeBorder: NoBorder,
	})
}

// gfill is a box that takes its track's width and has a fixed height.
func gfill(id string, h float32) View {
	return Column(ContainerCfg{
		ID: id, Height: h, Sizing: FillFixed,
		Padding: PaddingNone, SizeBorder: NoBorder,
	})
}

// gfillMin is gfill with a width floor, so a Fill track has a floor.
func gfillMin(id string, minW, h float32) View {
	return Column(ContainerCfg{
		ID: id, Height: h, MinWidth: minW, Sizing: FillFixed,
		Padding: PaddingNone, SizeBorder: NoBorder,
	})
}

// gridCfg builds a bare grid config: no padding, no border.
func gridCfg(c ContainerCfg, cols []GridTrack, rows []GridTrack, content ...View) GridCfg {
	c.ID = "g"
	c.Padding = PaddingNone
	c.SizeBorder = NoBorder
	if !c.Spacing.IsSet() {
		c.Spacing = NoSpacing
	}
	c.Content = content
	return GridCfg{ContainerCfg: c, Columns: cols, Rows: rows}
}

// gridRender renders v as the window root and returns the root layout.
func gridRender(t *testing.T, ww, wh int, v View) *Layout {
	t.Helper()
	win := NewTestWindow(t, WindowCfg{Width: ww, Height: wh})
	return win.TestRender(func(*Window) View { return v })
}

// gshape returns the shape of cell leaf under grid "g".
func gshape(t *testing.T, l *Layout, leaf string) *Shape {
	t.Helper()
	id := "g"
	if leaf != "" {
		id = ScopeID("g", leaf)
	}
	n, ok := l.FindByID(id)
	if !ok {
		t.Fatalf("shape %q not found", id)
	}
	return n.Shape
}

func gotRect(t *testing.T, s *Shape, name string, x, y, w, h float32) {
	t.Helper()
	nearF(t, name+".X", s.X, x, 0.01)
	nearF(t, name+".Y", s.Y, y, 0.01)
	nearF(t, name+".Width", s.Width, w, 0.01)
	nearF(t, name+".Height", s.Height, h, 0.01)
}

func TestGridFixedAndFitColumns(t *testing.T) {
	l := gridRender(t, 400, 300, Grid(gridCfg(
		ContainerCfg{Sizing: FitFit},
		[]GridTrack{TrackFixed(50), TrackFit()}, nil,
		gbox("a", 10, 10), gbox("b", 30, 20))))
	gotRect(t, gshape(t, l, ""), "grid", 0, 0, 80, 20)
	gotRect(t, gshape(t, l, "a"), "a", 0, 0, 10, 10)
	gotRect(t, gshape(t, l, "b"), "b", 50, 0, 30, 20)
}

func TestGridAutoFlowFitTracks(t *testing.T) {
	l := gridRender(t, 400, 300, Grid(gridCfg(
		ContainerCfg{Sizing: FitFit},
		[]GridTrack{TrackFit(), TrackFit()}, nil,
		gbox("a", 10, 10), gbox("b", 20, 30),
		gbox("c", 40, 10), gbox("d", 5, 5))))
	// Columns: max(10,40)=40 and max(20,5)=20. Rows: max(10,30)=30, 10.
	gotRect(t, gshape(t, l, ""), "grid", 0, 0, 60, 40)
	gotRect(t, gshape(t, l, "a"), "a", 0, 0, 10, 10)
	gotRect(t, gshape(t, l, "b"), "b", 40, 0, 20, 30)
	gotRect(t, gshape(t, l, "c"), "c", 0, 30, 40, 10)
	gotRect(t, gshape(t, l, "d"), "d", 40, 30, 5, 5)
}

func TestGridSpacingAndRowSpacing(t *testing.T) {
	cfg := gridCfg(ContainerCfg{Sizing: FitFit, Spacing: SpacingPx(5)},
		[]GridTrack{TrackFit(), TrackFit()}, nil,
		gbox("a", 40, 30), gbox("b", 20, 30),
		gbox("c", 40, 10), gbox("d", 20, 10))
	l := gridRender(t, 400, 300, Grid(cfg))
	// Spacing is both gaps while RowSpacing is unset.
	gotRect(t, gshape(t, l, ""), "grid", 0, 0, 65, 45)
	gotRect(t, gshape(t, l, "d"), "d", 45, 35, 20, 10)

	cfg.RowSpacing = SpacingPx(2)
	l = gridRender(t, 400, 300, Grid(cfg))
	gotRect(t, gshape(t, l, ""), "grid", 0, 0, 65, 42)
	gotRect(t, gshape(t, l, "d"), "d", 45, 32, 20, 10)
}

func TestGridFillColumnsShareFreeSpace(t *testing.T) {
	l := gridRender(t, 400, 300, Column(ContainerCfg{
		Sizing: FillFill, Padding: PaddingNone, SizeBorder: NoBorder,
		Content: []View{Grid(gridCfg(
			ContainerCfg{Sizing: FillFit},
			[]GridTrack{TrackFixed(100), TrackFill(), TrackFill()}, nil,
			gbox("a", 10, 10), gfill("b", 10), gfill("c", 10)))},
	}))
	gotRect(t, gshape(t, l, ""), "grid", 0, 0, 400, 10)
	gotRect(t, gshape(t, l, "a"), "a", 0, 0, 10, 10)
	gotRect(t, gshape(t, l, "b"), "b", 100, 0, 150, 10)
	gotRect(t, gshape(t, l, "c"), "c", 250, 0, 150, 10)
}

func TestGridFillRowTakesFreeHeight(t *testing.T) {
	g := gridCfg(
		ContainerCfg{Sizing: FixedFixed, Width: 60, Height: 100},
		[]GridTrack{TrackFit()},
		[]GridTrack{TrackFixed(20), TrackFill()},
		gbox("a", 10, 10),
		Column(ContainerCfg{ID: "b", Sizing: FitFill, Width: 10,
			Padding: PaddingNone, SizeBorder: NoBorder}))
	l := gridRender(t, 400, 300, Grid(g))
	gotRect(t, gshape(t, l, "a"), "a", 0, 0, 10, 10)
	gotRect(t, gshape(t, l, "b"), "b", 0, 20, 10, 80)
}

func TestGridColumnSpanSplitsExcessOverFitTracks(t *testing.T) {
	l := gridRender(t, 400, 300, Grid(gridCfg(
		ContainerCfg{Sizing: FitFit},
		[]GridTrack{TrackFit(), TrackFit()}, nil,
		GridCell(GridCellCfg{ColSpan: 2, Content: gbox("wide", 100, 10)}),
		gbox("a", 10, 10), gbox("b", 10, 10))))
	// Single-span tracks are 10 + 10. The spanning cell needs 100, so
	// 40 goes to each.
	gotRect(t, gshape(t, l, ""), "grid", 0, 0, 100, 20)
	gotRect(t, gshape(t, l, "wide"), "wide", 0, 0, 100, 10)
	gotRect(t, gshape(t, l, "a"), "a", 0, 10, 10, 10)
	gotRect(t, gshape(t, l, "b"), "b", 50, 10, 10, 10)
}

func TestGridRowSpanSplitsExcessOverRows(t *testing.T) {
	l := gridRender(t, 400, 300, Grid(gridCfg(
		ContainerCfg{Sizing: FitFit},
		[]GridTrack{TrackFit(), TrackFit()}, nil,
		GridCell(GridCellCfg{RowSpan: 2, Content: gbox("tall", 10, 50)}),
		gbox("a", 10, 10), gbox("b", 10, 10))))
	// Auto flow: tall takes (0,0)-(1,0), a goes to (0,1), b to (1,1).
	// Rows are 10 + 10 from a and b; tall needs 50, so 15 goes to each.
	gotRect(t, gshape(t, l, ""), "grid", 0, 0, 20, 50)
	gotRect(t, gshape(t, l, "tall"), "tall", 0, 0, 10, 50)
	gotRect(t, gshape(t, l, "a"), "a", 10, 0, 10, 10)
	gotRect(t, gshape(t, l, "b"), "b", 10, 25, 10, 10)
}

func TestGridExplicitCell(t *testing.T) {
	l := gridRender(t, 400, 300, Grid(gridCfg(
		ContainerCfg{Sizing: FitFit},
		[]GridTrack{TrackFixed(30), TrackFixed(40)},
		[]GridTrack{TrackFixed(10), TrackFixed(20)},
		GridCell(GridCellCfg{Row: Some(1), Column: Some(1),
			Content: gbox("a", 5, 5)}),
		gbox("b", 5, 5))))
	gotRect(t, gshape(t, l, ""), "grid", 0, 0, 70, 30)
	gotRect(t, gshape(t, l, "a"), "a", 30, 10, 5, 5)
	// An auto child starts at the first free cell, (0,0).
	gotRect(t, gshape(t, l, "b"), "b", 0, 0, 5, 5)
}

func TestGridExplicitRowZeroIsACell(t *testing.T) {
	// Row 0 / column 0 are real cells, so Some(0) must not read as unset.
	l := gridRender(t, 400, 300, Grid(gridCfg(
		ContainerCfg{Sizing: FitFit},
		[]GridTrack{TrackFixed(30), TrackFixed(40)}, nil,
		gbox("first", 5, 5),
		GridCell(GridCellCfg{Row: Some(0), Column: Some(1),
			Content: gbox("a", 5, 5)}))))
	gotRect(t, gshape(t, l, "a"), "a", 30, 0, 5, 5)
}

func TestGridFitGridInsideFitColumn(t *testing.T) {
	l := gridRender(t, 400, 300, Column(ContainerCfg{
		ID: "outer", Sizing: FitFit, Padding: PaddingNone, SizeBorder: NoBorder,
		Spacing: NoSpacing,
		Content: []View{
			Grid(gridCfg(ContainerCfg{Sizing: FitFit},
				[]GridTrack{TrackFit(), TrackFit()}, nil,
				gbox("a", 30, 10), gbox("b", 20, 10))),
			gbox("below", 5, 7),
		},
	}))
	outer, ok := l.FindByID("outer")
	if !ok {
		t.Fatal("outer not found")
	}
	gotRect(t, outer.Shape, "outer", 0, 0, 50, 17)
	b, ok := l.FindByID(ScopeID("outer", "g", "b"))
	if !ok {
		t.Fatal("b not found")
	}
	gotRect(t, b.Shape, "b", 30, 0, 20, 10)
}

func TestGridShrinksFillTracksToFloors(t *testing.T) {
	mk := func(width float32) *Layout {
		return gridRender(t, 400, 300, Grid(gridCfg(
			ContainerCfg{Sizing: FixedFit, Width: width},
			[]GridTrack{TrackFill(), TrackFill()}, nil,
			gfillMin("a", 10, 10), gfillMin("b", 10, 10))))
	}
	l := mk(100)
	gotRect(t, gshape(t, l, "a"), "a", 0, 0, 50, 10)
	gotRect(t, gshape(t, l, "b"), "b", 50, 0, 50, 10)
	// Narrower than the floors: tracks stay at 10 and the grid overflows.
	l = mk(15)
	gotRect(t, gshape(t, l, "a"), "a", 0, 0, 10, 10)
	gotRect(t, gshape(t, l, "b"), "b", 10, 0, 10, 10)
}

func TestGridTrackMinMaxClamp(t *testing.T) {
	capped := TrackFill()
	capped.MaxSize = 60
	l := gridRender(t, 400, 300, Grid(gridCfg(
		ContainerCfg{Sizing: FixedFit, Width: 200},
		[]GridTrack{capped, TrackFill()}, nil,
		gfill("a", 10), gfill("b", 10))))
	// The first track stops at its cap; the second takes the rest.
	gotRect(t, gshape(t, l, "a"), "a", 0, 0, 60, 10)
	gotRect(t, gshape(t, l, "b"), "b", 60, 0, 140, 10)
}

func TestGridRTLMirrorsColumns(t *testing.T) {
	l := gridRender(t, 400, 300, Grid(gridCfg(
		ContainerCfg{Sizing: FitFit, TextDir: TextDirRTL},
		[]GridTrack{TrackFixed(30), TrackFixed(20)}, nil,
		gfill("a", 10), gfill("b", 10))))
	// Column 0 is at the right edge.
	gotRect(t, gshape(t, l, "a"), "a", 20, 0, 30, 10)
	gotRect(t, gshape(t, l, "b"), "b", 0, 0, 20, 10)
}

func TestGridEmptyAndNilChildren(t *testing.T) {
	// No children: a Fit grid has no size.
	l := gridRender(t, 400, 300, Grid(gridCfg(ContainerCfg{Sizing: FitFit},
		[]GridTrack{TrackFit()}, nil)))
	gotRect(t, gshape(t, l, ""), "empty grid", 0, 0, 0, 0)

	// A nil view is skipped, so the next child takes its cell.
	l = gridRender(t, 400, 300, Grid(gridCfg(ContainerCfg{Sizing: FitFit},
		[]GridTrack{TrackFixed(30), TrackFixed(30)}, nil,
		nil, gbox("a", 5, 5))))
	gotRect(t, gshape(t, l, "a"), "a", 0, 0, 5, 5)

	// No column tracks: one Fit column, and no panic.
	l = gridRender(t, 400, 300, Grid(gridCfg(ContainerCfg{Sizing: FitFit},
		nil, nil, gbox("a", 5, 5), gbox("b", 7, 5))))
	gotRect(t, gshape(t, l, "b"), "b", 0, 5, 7, 5)
}

// A cell of each Sizing, on each axis, inside Fit tracks: the grid gets a
// size from every kind, and Fill acts as Fit when nothing gives it space.
func TestGridCellSizingKinds(t *testing.T) {
	kinds := []struct {
		name string
		cell func() View
		w, h float32
	}{
		{"fixed", func() View { return gbox("c", 20, 12) }, 20, 12},
		{"fit", func() View {
			return Column(ContainerCfg{ID: "c", Sizing: FitFit,
				Padding: PaddingNone, SizeBorder: NoBorder,
				Content: []View{gbox("in", 20, 12)}})
		}, 20, 12},
		{"fill", func() View {
			return Column(ContainerCfg{ID: "c", Sizing: FillFill,
				Padding: PaddingNone, SizeBorder: NoBorder,
				Content: []View{gbox("in", 20, 12)}})
		}, 20, 12},
	}
	for _, k := range kinds {
		t.Run(k.name, func(t *testing.T) {
			l := gridRender(t, 400, 300, Grid(gridCfg(
				ContainerCfg{Sizing: FitFit},
				[]GridTrack{TrackFit()}, nil, k.cell())))
			gotRect(t, gshape(t, l, ""), "grid", 0, 0, k.w, k.h)
			gotRect(t, gshape(t, l, "c"), "c", 0, 0, k.w, k.h)
		})
	}
}

func TestGridNestedInGrid(t *testing.T) {
	inner := Grid(GridCfg{
		ContainerCfg: ContainerCfg{ID: "inner", Sizing: FitFit, Spacing: NoSpacing,
			Padding: PaddingNone, SizeBorder: NoBorder,
			Content: []View{gbox("x", 10, 10), gbox("y", 15, 10)}},
		Columns: []GridTrack{TrackFit(), TrackFit()},
	})
	l := gridRender(t, 400, 300, Grid(gridCfg(ContainerCfg{Sizing: FitFit},
		[]GridTrack{TrackFit(), TrackFit()}, nil,
		inner, gbox("b", 5, 5))))
	in, ok := l.FindByID(ScopeID("g", "inner"))
	if !ok {
		t.Fatal("inner grid not found")
	}
	gotRect(t, in.Shape, "inner", 0, 0, 25, 10)
	gotRect(t, gshape(t, l, ""), "outer", 0, 0, 30, 10)
	gotRect(t, gshape(t, l, "b"), "b", 25, 0, 5, 5)
}

func TestGridCellInVerticalAlignment(t *testing.T) {
	// A Fit cell shorter than its row is placed by VAlign.
	l := gridRender(t, 400, 300, Grid(gridCfg(
		ContainerCfg{Sizing: FitFit, VAlign: VAlignMiddle},
		[]GridTrack{TrackFit(), TrackFit()}, nil,
		gbox("tall", 10, 30), gbox("short", 10, 10))))
	gotRect(t, gshape(t, l, "short"), "short", 10, 10, 10, 10)
}

// A grid the layout repairs silently is reported by DebugSizing.
func TestGridDebugFindings(t *testing.T) {
	cases := []struct {
		name string
		cfg  GridCfg
		want string
	}{
		{"wrap", gridCfg(ContainerCfg{Wrap: true, Sizing: FitFit},
			[]GridTrack{TrackFit()}, nil, gbox("a", 5, 5)),
			"Wrap and Overflow"},
		{"no columns", gridCfg(ContainerCfg{Sizing: FitFit},
			nil, nil, gbox("a", 5, 5)),
			"Columns is empty"},
		{"column out of range", gridCfg(ContainerCfg{Sizing: FitFit},
			[]GridTrack{TrackFit()}, nil,
			GridCell(GridCellCfg{Row: Some(0), Column: Some(3),
				Content: gbox("a", 5, 5)})),
			"moved into range"},
		{"overlap", gridCfg(ContainerCfg{Sizing: FitFit},
			[]GridTrack{TrackFit(), TrackFit()}, nil,
			GridCell(GridCellCfg{Row: Some(0), Column: Some(0), Content: gbox("a", 5, 5)}),
			GridCell(GridCellCfg{Row: Some(0), Column: Some(0), Content: gbox("b", 5, 5)})),
			"share a cell"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			buf := captureDebugMask(t, DebugSizing)
			gridRender(t, 400, 300, Grid(tc.cfg))
			if got := buf.String(); !strings.Contains(got, tc.want) {
				t.Errorf("want a finding with %q, got %q", tc.want, got)
			}
		})
	}
}

// A clean grid reports nothing.
func TestGridDebugQuietWhenValid(t *testing.T) {
	buf := captureDebugMask(t, DebugSizing)
	gridRender(t, 400, 300, Grid(gridCfg(ContainerCfg{Sizing: FitFit},
		[]GridTrack{TrackFit(), TrackFit()}, nil,
		GridCell(GridCellCfg{ColSpan: 2, Content: gbox("a", 5, 5)}),
		gbox("b", 5, 5), gbox("c", 5, 5))))
	if got := buf.String(); got != "" {
		t.Errorf("unexpected findings: %q", got)
	}
}

// A Fixed child bigger than its Fixed track sticks out. The grid's content
// extent must count it, or a scroll range would cut it off.
func TestGridContentExtentCountsOverflowingChild(t *testing.T) {
	l := gridRender(t, 400, 300, Grid(gridCfg(
		ContainerCfg{Sizing: FixedFixed, Width: 40, Height: 40},
		[]GridTrack{TrackFixed(40)}, []GridTrack{TrackFixed(40)},
		gbox("a", 100, 90))))
	g, ok := l.FindByID("g")
	if !ok {
		t.Fatal("grid not found")
	}
	if got := computeContentWidth(g); got != 100 {
		t.Errorf("content width = %v, want 100", got)
	}
	if got := computeContentHeight(g); got != 90 {
		t.Errorf("content height = %v, want 90", got)
	}
}

// Two auto-placed cells that span all the rows of a one-column grid leave
// the second with no free row. It must still land in range, not panic.
func TestGridExhaustedRowSearchStaysInRange(t *testing.T) {
	span := func(id string) View {
		return GridCell(GridCellCfg{RowSpan: maxGridRows, Content: gbox(id, 5, 5)})
	}
	gridRender(t, 400, 300, Grid(gridCfg(ContainerCfg{Sizing: FitFit},
		[]GridTrack{TrackFit()}, nil, span("a"), span("b"))))
}

// A negative or oversized Row or Column is moved into range and reported.
func TestGridDebugReportsClampedCoordinates(t *testing.T) {
	for _, cell := range []GridCellCfg{
		{Row: Some(-1), Content: gbox("a", 5, 5)},
		{Column: Some(-2), Content: gbox("a", 5, 5)},
		{Row: Some(maxGridRows + 5), Content: gbox("a", 5, 5)},
	} {
		buf := captureDebugMask(t, DebugSizing)
		gridRender(t, 400, 300, Grid(gridCfg(ContainerCfg{Sizing: FitFit},
			[]GridTrack{TrackFit()}, nil, GridCell(cell))))
		if !strings.Contains(buf.String(), "moved into range") {
			t.Errorf("cell %+v: no finding, got %q", cell, buf.String())
		}
	}
}

// An oversized child stays pinned at the start edge of its cell, as in a
// Row: left in LTR, right (so it overflows left) in RTL.
func TestGridOversizedChildPinsAtStart(t *testing.T) {
	for _, tc := range []struct {
		name string
		dir  TextDirection
		h    HorizontalAlign
	}{
		{"ltr start", TextDirLTR, HAlignStart},
		{"ltr right", TextDirLTR, HAlignRight},
		{"rtl start", TextDirRTL, HAlignStart},
		{"rtl center", TextDirRTL, HAlignCenter},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := gridRender(t, 400, 300, Grid(gridCfg(
				ContainerCfg{Sizing: FixedFixed, Width: 40, Height: 40,
					TextDir: tc.dir, HAlign: tc.h},
				[]GridTrack{TrackFixed(40)}, []GridTrack{TrackFixed(40)},
				gbox("a", 100, 10))))
			g, a := gshape(t, l, ""), gshape(t, l, "a")
			if tc.dir == TextDirRTL {
				if got := a.X + a.Width; got > g.X+g.Width+0.5 {
					t.Errorf("right edge %v past grid right %v", got, g.X+g.Width)
				}
			} else if a.X < g.X-0.5 {
				t.Errorf("x %v left of grid %v", a.X, g.X)
			}
		})
	}
}

// After a cell changed size (a rotation), the Fit grid's tracks are dealt
// again, Fill tracks included, against the clamped grid size.
func TestGridReaccumulateRedealsTracks(t *testing.T) {
	l := gridRender(t, 400, 300, Grid(gridCfg(
		ContainerCfg{Sizing: FitFit, MinWidth: 200},
		[]GridTrack{TrackFit(), TrackFill()}, nil,
		gbox("a", 20, 20), gfill("b", 10))))
	g, _ := l.FindByID("g")
	gbx := gshape(t, l, "a")
	gbx.Width = 50
	gshape(t, l, "b").Width = 10 // as before the fill pass dealt it space
	reaccumulateAncestors(g)
	sz := g.Shape.gridState().ax[distributeHorizontal].size
	if g.Shape.Width != 200 {
		t.Fatalf("grid width = %v, want 200", g.Shape.Width)
	}
	if sz[0] != 50 || sz[1] != 150 {
		t.Errorf("tracks = %v, want [50 150]", sz)
	}
	if bw := gshape(t, l, "b").Width; bw != 150 {
		t.Errorf("b width = %v, want 150", bw)
	}
}

// A cell that changed size in a Fixed-width grid moves its Fit column, so
// the next column starts after it (no overlap, no gap).
func TestGridReaccumulateRedealsFixedWidthGrid(t *testing.T) {
	l := gridRender(t, 400, 300, Grid(gridCfg(
		ContainerCfg{Sizing: FixedFixed, Width: 300, Height: 50},
		[]GridTrack{TrackFit(), TrackFill()}, nil,
		gbox("a", 20, 20), gfill("b", 10))))
	g, _ := l.FindByID("g")
	gshape(t, l, "a").Width = 50
	reaccumulateAncestors(g)
	sz := g.Shape.gridState().ax[distributeHorizontal].size
	if sz[0] != 50 || sz[1] != 250 {
		t.Errorf("tracks = %v, want [50 250]", sz)
	}
	if bw := gshape(t, l, "b").Width; bw != 250 {
		t.Errorf("b width = %v, want 250", bw)
	}
	if g.Shape.contentW != 300 {
		t.Errorf("contentW = %v, want 300", g.Shape.contentW)
	}
}

// The content caches follow the re-dealt tracks, not the old ones.
func TestGridReaccumulateRefreshesContentCache(t *testing.T) {
	l := gridRender(t, 400, 300, Grid(gridCfg(
		ContainerCfg{Sizing: FixedFixed, Width: 300, Height: 50},
		[]GridTrack{TrackFit(), TrackFit()}, nil,
		gbox("a", 20, 20), gbox("b", 10, 20))))
	g, _ := l.FindByID("g")
	gshape(t, l, "a").Width = 50
	reaccumulateAncestors(g)
	if g.Shape.contentW != 60 {
		t.Errorf("contentW = %v, want 60", g.Shape.contentW)
	}
}
