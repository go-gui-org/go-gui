package datagrid

import (
	"testing"

	gg "github.com/go-gui-org/go-gui/gui"
)

// Tests for the toolbar and the column chooser popup (#1451).

var (
	toolbarLine0 = gg.ScopeIDN(gg.ScopeID("g", "toolbar"), "line", 0)
	toolbarLine1 = gg.ScopeIDN(gg.ScopeID("g", "toolbar"), "line", 1)
)

// toolbarWindow renders a grid with the quick filter, the Columns button
// and the CRUD toolbar in a window width wide. hidden records the last
// set of hidden columns the chooser reported.
func toolbarWindow(t *testing.T, width int, hidden *map[string]bool) *gg.Window {
	t.Helper()
	return pinWindow(t, width, nil, func(c *DataGridCfg) {
		c.ShowQuickFilter = true
		c.ShowColumnChooser = true
		c.ShowCRUDToolbar = true
		c.OnRowsChange = func([]GridRow, gg.EventCtx) {}
		c.OnHiddenColumnsChange = func(h map[string]bool, _ gg.EventCtx) {
			if hidden != nil {
				*hidden = h
			}
		}
	})
}

func toolbarHas(l *gg.Layout, id string) bool {
	_, ok := l.FindByID(id)
	return ok
}

// With room for both groups the toolbar is one line and the search
// input takes its full width. Narrower, the CRUD group moves to a second
// line and the input shrinks, but not below its minimum.
func TestToolbarLines(t *testing.T) {
	for _, c := range []struct {
		width     int
		lines     int
		wantInput func(float32) bool
	}{
		{1400, 1, func(w float32) bool { return near(w, dataGridQuickFilterWidth, 0.5) }},
		{420, 2, func(w float32) bool {
			return w < dataGridQuickFilterWidth && w >= dataGridQuickFilterMinWidth
		}},
	} {
		w := toolbarWindow(t, c.width, nil)
		l := w.TestRender(nil)
		if got := toolbarHas(l, toolbarLine1); got != (c.lines == 2) {
			t.Errorf("width %d: second line shown = %v, want %v", c.width, got, c.lines == 2)
		}
		line := toolbarLine0
		if c.lines == 2 {
			line = toolbarLine1
		}
		crud, ok := l.FindByID(line)
		if !ok || !toolbarHas(crud, gg.ScopeID("g", "crud")) {
			t.Errorf("width %d: the CRUD group is not in %s", c.width, line)
		}
		if in := pinFind(t, l, "g:quick_filter"); !c.wantInput(in.Width) {
			t.Errorf("width %d: search input is %.1f wide", c.width, in.Width)
		}
		// The next frame keeps the count: nothing asks for another.
		if got := toolbarHas(w.TestRender(nil), toolbarLine1); got != (c.lines == 2) {
			t.Errorf("width %d: next frame: second line shown = %v", c.width, got)
		}
	}
}

// The toolbar's lines are counted in the scroll body's viewport: two
// lines take two header heights from a grid of fixed height.
func TestToolbarLinesInViewport(t *testing.T) {
	cfg := &DataGridCfg{Height: 300, HeaderHeight: 30, RowHeight: 20}
	one := dataGridScrollViewportHeight(cfg, false, 1, 0, 20)
	two := dataGridScrollViewportHeight(cfg, false, 2, 0, 20)
	if !near(one-two, 30, 0.01) {
		t.Errorf("second line takes %.1f from the viewport, want 30", one-two)
	}
}

// The Columns button opens the popup and moves focus into it. A click on
// a switch reports the change and keeps the popup open, with the focus
// on the popup; Escape closes it and focus goes back to the button.
func TestColumnChooserPopupOpenToggleEscape(t *testing.T) {
	var hidden map[string]bool
	w := toolbarWindow(t, 1400, &hidden)
	popup := gg.ScopeID("g", "col-chooser")
	toggle := gg.ScopeID(popup, "c1")
	if toolbarHas(w.TestRender(nil), popup) {
		t.Fatal("popup open before the button was clicked")
	}

	if err := w.TestClick(gg.ScopeID("g", "column_chooser")); err != nil {
		t.Fatal(err)
	}
	if !toolbarHas(w.TestRender(nil), popup) {
		t.Fatal("popup not open after a click on Columns")
	}
	if f := w.FocusID(); f != popup {
		t.Fatalf("focus %q after opening, want the popup", f)
	}

	if err := w.TestClick(toggle); err != nil {
		t.Fatal(err)
	}
	if !hidden["c1"] {
		t.Errorf("hidden = %v after a click on c1's switch, want c1 hidden", hidden)
	}
	if !toolbarHas(w.TestRender(nil), popup) {
		t.Fatal("popup closed after a click on a switch")
	}
	if f := w.FocusID(); f != popup {
		t.Fatalf("focus %q after a click on a switch, want the popup", f)
	}

	if err := w.TestKey(popup, gg.KeyEscape, 0); err != nil {
		t.Fatal(err)
	}
	if toolbarHas(w.TestRender(nil), popup) {
		t.Fatal("popup still open after Escape")
	}
	if f := w.FocusID(); f != gg.ScopeID("g", "column_chooser") {
		t.Fatalf("focus %q after Escape, want the Columns button", f)
	}
}

// The keyboard works the popup like a menu: Down moves the highlight to
// the next switch, Space flips it, Up stops at the first one.
func TestColumnChooserPopupKeys(t *testing.T) {
	var hidden map[string]bool
	w := toolbarWindow(t, 1400, &hidden)
	popup := gg.ScopeID("g", "col-chooser")
	if err := w.TestClick(gg.ScopeID("g", "column_chooser")); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	for _, k := range []gg.KeyCode{gg.KeyDown, gg.KeySpace} {
		if err := w.TestKey(popup, k, 0); err != nil {
			t.Fatal(err)
		}
		w.TestRender(nil)
	}
	if !hidden["c1"] || len(hidden) != 1 {
		t.Errorf("hidden = %v after Down and Space, want only c1", hidden)
	}
	for range 3 {
		if err := w.TestKey(popup, gg.KeyUp, 0); err != nil {
			t.Fatal(err)
		}
		w.TestRender(nil)
	}
	if err := w.TestKey(popup, gg.KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	if !hidden["c0"] {
		t.Errorf("hidden = %v after Up past the top and Enter, want c0 hidden", hidden)
	}
	if !toolbarHas(w.TestRender(nil), popup) {
		t.Fatal("popup closed by the keys")
	}
}

// Focus that moves out of the popup, here to the grid, closes it.
func TestColumnChooserPopupClosesOnFocusLoss(t *testing.T) {
	w := toolbarWindow(t, 1400, nil)
	popup := gg.ScopeID("g", "col-chooser")
	if err := w.TestClick(gg.ScopeID("g", "column_chooser")); err != nil {
		t.Fatal(err)
	}
	if !toolbarHas(w.TestRender(nil), popup) {
		t.Fatal("popup not open after a click on Columns")
	}
	w.SetFocus("g")
	w.TestRender(nil)
	if toolbarHas(w.TestRender(nil), popup) {
		t.Fatal("popup still open after focus moved to the grid")
	}
}

// A second click on Columns closes the popup.
func TestColumnChooserButtonCloses(t *testing.T) {
	w := toolbarWindow(t, 1400, nil)
	button := gg.ScopeID("g", "column_chooser")
	popup := gg.ScopeID("g", "col-chooser")
	for i, want := range []bool{true, false} {
		if err := w.TestClick(button); err != nil {
			t.Fatal(err)
		}
		w.TestRender(nil)
		if got := toolbarHas(w.TestRender(nil), popup); got != want {
			t.Fatalf("click %d: popup open = %v, want %v", i+1, got, want)
		}
	}
}

// With more columns than fit, the popup stops at its height cap and
// scrolls, and Up and Down keep the highlighted switch in view. The cap
// is ColumnChooserMaxHeight, 320 when that is 0.
func TestColumnChooserPopupScrolls(t *testing.T) {
	for _, c := range []struct{ set, want float32 }{
		{0, dataGridDefaultColumnChooserMaxHeight},
		{150, 150},
	} {
		chooserPopupScrolls(t, c.set, c.want)
	}
}

func chooserPopupScrolls(t *testing.T, set, want float32) {
	t.Helper()
	const n = 40
	w := gg.NewTestWindow(t, gg.WindowCfg{Width: 1400, Height: 900})
	w.TestRender(func(w *gg.Window) gg.View {
		return pinGrid(w, nil, func(c *DataGridCfg) {
			c.ShowColumnChooser = true
			c.ColumnChooserMaxHeight = set
			c.OnHiddenColumnsChange = func(map[string]bool, gg.EventCtx) {}
			c.Columns = make([]GridColumnCfg, 0, n)
			for i := range n {
				c.Columns = append(c.Columns, GridColumnCfg{
					ID: gg.ScopeIDN("", "c", i), Title: gg.ScopeIDN("", "C", i),
				})
			}
		})
	})
	w.TestRender(nil)
	popupID := gg.ScopeID("g", "col-chooser")
	if err := w.TestClick(gg.ScopeID("g", "column_chooser")); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	popup := pinFind(t, w.TestRender(nil), popupID)
	if !near(popup.Height, want, 0.5) {
		t.Fatalf("max height %.0f: popup height %.1f, want %.1f", set, popup.Height, want)
	}
	press := func(k gg.KeyCode, times int) *gg.Layout {
		t.Helper()
		var l *gg.Layout
		for range times {
			if err := w.TestKey(popupID, k, 0); err != nil {
				t.Fatal(err)
			}
			l = w.TestRender(nil)
		}
		return l
	}
	inView := func(l *gg.Layout, i int) bool {
		p, _ := l.FindByID(popupID)
		row := p.Children[i].Shape
		top := p.Shape.Y + p.Shape.Padding.Top
		bottom := p.Shape.Y + p.Shape.Height - p.Shape.Padding.Bottom
		return row.Y >= top-0.5 && row.Y+row.Height <= bottom+0.5
	}
	l := press(gg.KeyDown, n-1)
	if !inView(l, n-1) {
		t.Errorf("max height %.0f: last switch out of view after Down to the end", set)
	}
	if w.ScrollVerticalOffset(popupID) >= 0 {
		t.Errorf("max height %.0f: popup did not scroll: offset %.1f", set, w.ScrollVerticalOffset(popupID))
	}
	l = press(gg.KeyUp, n-1)
	if !inView(l, 0) {
		t.Errorf("max height %.0f: first switch out of view after Up to the start", set)
	}
}

// A click on the toolbar's empty room, between the Columns button and
// the CRUD buttons, gives the focus to the grid, as a click on the
// header's empty room does. It does not put the caret in the search
// input.
func TestToolbarEmptyClickFocusesGrid(t *testing.T) {
	w := toolbarWindow(t, 1400, nil)
	l := w.TestRender(nil)
	button := pinFind(t, l, gg.ScopeID("g", "column_chooser"))
	crud := pinFind(t, l, gg.ScopeID("g", "crud"))
	if crud.X-(button.X+button.Width) < 20 {
		t.Fatalf("no empty room between Columns (%.0f) and CRUD (%.0f)", button.X+button.Width, crud.X)
	}
	x := (button.X + button.Width + crud.X) / 2
	y := button.Y + button.Height/2
	for _, ty := range []gg.EventType{gg.EventMouseDown, gg.EventMouseUp} {
		w.EventFn(&gg.Event{Type: ty, MouseButton: gg.MouseLeft, MouseX: x, MouseY: y})
		w.TestRender(nil)
	}
	if got := w.FocusID(); got != "g" {
		t.Fatalf("focus %q after a click on the toolbar's empty room, want the grid", got)
	}
}
