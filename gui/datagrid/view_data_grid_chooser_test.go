package datagrid

import (
	"strconv"
	"strings"
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// Tests for the column chooser popup and the toolbar at the edges: a
// short window, a reopened popup, Tab, a click on a control's bottom
// edge, and more toolbars than the measure map holds (#1451).

var (
	chooserPopupID  = gg.ScopeID("g", "col-chooser")
	chooserButtonID = gg.ScopeID("g", "column_chooser")
)

// chooserWindow renders, in a window height tall, a button "first", a
// grid with the quick filter and n columns in the chooser, and a button
// "last".
func chooserWindow(t *testing.T, height, n int) *gg.Window {
	t.Helper()
	w := gg.NewTestWindow(t, gg.WindowCfg{Width: 1400, Height: height})
	w.TestRender(func(w *gg.Window) gg.View {
		stop := func(id string) gg.View {
			return gg.Button(gg.ButtonCfg{ID: id, Content: []gg.View{gg.Text(gg.TextCfg{Text: id})}})
		}
		return gg.Column(gg.ContainerCfg{Sizing: gg.FillFill, Content: []gg.View{
			stop("first"),
			pinGrid(w, nil, func(c *DataGridCfg) {
				c.ShowColumnChooser = true
				c.ShowQuickFilter = true
				c.Sizing = gg.FillFill
				c.OnHiddenColumnsChange = func(map[string]bool, gg.EventCtx) {}
				c.OnQueryChange = func(GridQueryState, gg.EventCtx) {}
				c.Columns = make([]GridColumnCfg, 0, n)
				for i := range n {
					c.Columns = append(c.Columns, GridColumnCfg{
						ID: gg.ScopeIDN("", "c", i), Title: gg.ScopeIDN("", "C", i),
					})
				}
			}),
			stop("last"),
		}})
	})
	w.TestRender(nil)
	return w
}

// chooserOpen clicks Columns and returns the frame with the popup open.
func chooserOpen(t *testing.T, w *gg.Window) *gg.Layout {
	t.Helper()
	if err := w.TestClick(chooserButtonID); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	l := w.TestRender(nil)
	if _, ok := l.FindByID(chooserPopupID); !ok {
		t.Fatal("popup not open after a click on Columns")
	}
	return l
}

// chooserKeys presses k times times on the popup and returns the last
// frame.
func chooserKeys(t *testing.T, w *gg.Window, k gg.KeyCode, times int) *gg.Layout {
	t.Helper()
	var l *gg.Layout
	for range times {
		if err := w.TestKey(chooserPopupID, k, 0); err != nil {
			t.Fatal(err)
		}
		l = w.TestRender(nil)
	}
	return l
}

// In a window shorter than ColumnChooserMaxHeight the popup stays in
// the window, so Down reaches the last switch and shows it whole.
func TestColumnChooserShortWindow(t *testing.T) {
	const n, height = 40, 240
	w := chooserWindow(t, height, n)
	chooserOpen(t, w)
	l := chooserKeys(t, w, gg.KeyDown, n-1)
	popup, _ := l.FindByID(chooserPopupID)
	if p := popup.Shape; p.Y < 0 || p.Y+p.Height > height+0.5 {
		t.Fatalf("popup %.0f..%.0f, want inside the %d px window", p.Y, p.Y+p.Height, height)
	}
	last := popup.Children[n-1].Shape
	if last.Y+last.Height > height+0.5 {
		t.Fatalf("last switch ends at %.0f, below the %d px window", last.Y+last.Height, height)
	}
}

// A popup closed while scrolled opens at the top again, where the
// highlight starts: Space flips the switch the user sees.
func TestColumnChooserReopensAtTop(t *testing.T) {
	const n = 40
	w := chooserWindow(t, 900, n)
	chooserOpen(t, w)
	chooserKeys(t, w, gg.KeyDown, n-1)
	if w.ScrollVerticalOffset(chooserPopupID) >= 0 {
		t.Fatal("popup did not scroll down")
	}
	chooserKeys(t, w, gg.KeyEscape, 1)
	l := chooserOpen(t, w)
	if off := w.ScrollVerticalOffset(chooserPopupID); off != 0 {
		t.Fatalf("reopened popup at offset %.1f, want 0", off)
	}
	popup, _ := l.FindByID(chooserPopupID)
	if first := popup.Children[0].Shape; first.Y < popup.Shape.Y {
		t.Fatalf("first switch at %.0f, above the popup at %.0f", first.Y, popup.Shape.Y)
	}
}

// Tab in the popup closes it and goes on from the Columns button: to
// the next stop after it, and with Shift to the one before it, not to
// the window's first or last stop.
func TestColumnChooserTabLeavesFromButton(t *testing.T) {
	for _, c := range []struct {
		mod  gg.Modifier
		want string
	}{
		{0, gg.ScopeID("g", "header", "c", "0")},
		{gg.ModShift, gg.ScopeID("g", "quick_filter")},
	} {
		w := chooserWindow(t, 900, 5)
		chooserOpen(t, w)
		if err := w.TestKey(chooserPopupID, gg.KeyTab, c.mod); err != nil {
			t.Fatal(err)
		}
		w.TestRender(nil)
		if _, open := w.TestRender(nil).FindByID(chooserPopupID); open {
			t.Errorf("mod %v: popup still open after Tab", c.mod)
		}
		if got := w.FocusID(); got != c.want {
			t.Errorf("mod %v: focus %q after Tab, want %q", c.mod, got, c.want)
		}
	}
}

// The toolbar line's scrollbar has nothing to scroll when the toolbar
// fits, and lies over the bottom edge of the controls. A click there
// reaches the control.
func TestToolbarControlBottomEdgeClicks(t *testing.T) {
	w := toolbarWindow(t, 1400, nil)
	b := pinFind(t, w.TestRender(nil), chooserButtonID)
	x, y := b.X+b.Width/2, b.Y+b.Height-2
	for _, ty := range []gg.EventType{gg.EventMouseDown, gg.EventMouseUp} {
		w.EventFn(&gg.Event{Type: ty, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y})
		w.TestRender(nil)
	}
	if _, open := w.TestRender(nil).FindByID(chooserPopupID); !open {
		t.Fatal("a click 2 px above the bottom of Columns did not open the popup")
	}
}

// More toolbars that pick their line count than the measure map holds
// must still settle: a grid whose entry was evicted must not ask for a
// new frame on every frame.
func TestToolbarManyGridsSettle(t *testing.T) {
	w := gg.NewTestWindow(t, gg.WindowCfg{State: new(int), Width: 1400, Height: 600})
	w.TestRender(func(w *gg.Window) gg.View {
		content := make([]gg.View, capModerate+10)
		for i := range content {
			content[i] = New(w, DataGridCfg{
				ID:      "g" + strconv.Itoa(i),
				Columns: []GridColumnCfg{{ID: "name", Title: "Name"}},
				Rows: []GridRow{{
					ID: "0", Cells: map[string]string{"name": "row"},
				}},
				Height:          140,
				ShowQuickFilter: true,
				ShowCRUDToolbar: true,
				OnRowsChange:    func([]GridRow, gg.EventCtx) {},
				OnQueryChange:   func(GridQueryState, gg.EventCtx) {},
			})
		}
		return gg.Column(gg.ContainerCfg{
			ID: "page", Sizing: gg.FillFill, Scrollable: true, Content: content,
		})
	})
	for range 8 {
		w.TestStep(0)
	}
	if w.TestStep(0) {
		t.Error("toolbars still rebuild after they settled")
	}
}

// A column title wider than the window does not make the popup wider
// than the window: the popup stays inside it and cuts the title off.
func TestColumnChooserNarrowWindow(t *testing.T) {
	const width = 320
	w := gg.NewTestWindow(t, gg.WindowCfg{Width: width, Height: 600})
	w.SetTextMeasurer(dataGridRenderTextMeasurer{})
	w.TestRender(func(w *gg.Window) gg.View {
		return pinGrid(w, nil, func(c *DataGridCfg) {
			c.ShowColumnChooser = true
			c.Sizing = gg.FillFill
			c.OnHiddenColumnsChange = func(map[string]bool, gg.EventCtx) {}
			c.Columns = []GridColumnCfg{
				{ID: "a", Title: strings.Repeat("W", 200)},
				{ID: "b", Title: "B"},
			}
		})
	})
	w.TestRender(nil)
	popup, _ := chooserOpen(t, w).FindByID(chooserPopupID)
	if p := popup.Shape; p.X < 0 || p.X+p.Width > width+0.5 {
		t.Fatalf("popup %.0f..%.0f, want inside the %d px window", p.X, p.X+p.Width, width)
	}
}

// The popup owns the pointer over it: the grid and the widgets under it get no
// hover from its padding (#1724).
func TestColumnChooserBlocksHoverBelow(t *testing.T) {
	fired, gens := 0, 0
	w := gg.NewTestWindow(t, gg.WindowCfg{Width: 1400, Height: 900})
	sink := func(gg.EventCtx) { fired++ }
	w.TestRender(func(w *gg.Window) gg.View {
		gens++
		return gg.Column(gg.ContainerCfg{
			Sizing:  gg.FillFill,
			OnHover: sink,
			Content: []gg.View{pinGrid(w, nil, func(c *DataGridCfg) {
				c.ShowColumnChooser = true
				c.OnHiddenColumnsChange = func(map[string]bool, gg.EventCtx) {}
			})},
		})
	})
	w.TestRender(nil)
	popup, ok := chooserOpen(t, w).FindByID(chooserPopupID)
	if !ok {
		t.Fatal("no popup")
	}
	x, y := popup.Shape.X+1, popup.Shape.Y+1
	fired = 0
	w.EventFn(&gg.Event{Type: gg.EventMouseMove, MouseX: x, MouseY: y})
	w.TestRender(nil)
	if fired != 0 {
		t.Errorf("hover reached the widget under the popup %d times", fired)
	}
	// A further move inside the popup changes no hover look: no rebuild.
	// The sink goes first: the idle check reads every shape under the pointer,
	// and an app OnHover there asks for a rebuild on each move.
	sink = nil
	w.TestRender(nil)
	move(w, &gens, x, y)
	if n := move(w, &gens, x, y+1); n != 0 {
		t.Errorf("move inside the popup: %d generations, want 0", n)
	}
}
