package main

import (
	"slices"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// reducedMotion is a platform that asks for no animation. The embedded
// interface is nil: only the preference is read.
type reducedMotion struct{ gui.NativePlatform }

func (reducedMotion) PrefersReducedMotion() bool { return true }

// SetSystemAppearanceCallback is called when the platform is installed.
func (reducedMotion) SetSystemAppearanceCallback(func(gui.Appearance)) {}

func glideWindow(t *testing.T) (*ShowcaseApp, *gui.Window) {
	t.Helper()
	app := newShowcaseApp()
	app.SelectedGroup = groupAll
	w := gui.NewTestWindow(t, gui.WindowCfg{State: app, Width: 950, Height: 700})
	w.TestRender(mainView)
	w.TestStep(0) // start the manual clock
	return app, w
}

// glideShapes returns the pill and the row of the selected entry. The
// row is nil when the list did not build it.
func glideShapes(w *gui.Window, app *ShowcaseApp) (pill, row *gui.Shape) {
	layout := w.TestRender(nil)
	return findShape(layout, catalogPillID),
		findShape(layout, catalogRowID(app.SelectedComponent))
}

func onRow(t *testing.T, pill, row *gui.Shape) {
	t.Helper()
	if pill == nil || row == nil {
		t.Fatalf("pill = %v, row = %v, want both", pill, row)
	}
	if pill.X != row.X || pill.Y != row.Y ||
		pill.Width != row.Width || pill.Height != row.Height {
		t.Errorf("pill = %v,%v %vx%v, want row %v,%v %vx%v",
			pill.X, pill.Y, pill.Width, pill.Height,
			row.X, row.Y, row.Width, row.Height)
	}
}

// pick clicks the n-th built catalog row.
func pick(t *testing.T, w *gui.Window, n int) {
	t.Helper()
	ids := catalogRowIDs(w)
	if len(ids) <= n {
		t.Fatalf("built %d catalog rows, want more than %d", len(ids), n)
	}
	if err := w.TestClick(ids[n]); err != nil {
		t.Fatal(err)
	}
}

func TestCatalogGlideFirstFrameSits(t *testing.T) {
	app, w := glideWindow(t)
	pill, row := glideShapes(w, app)
	onRow(t, pill, row)
	if pill.Color != w.Theme().ColorActive {
		t.Errorf("pill color = %v, want ColorActive", pill.Color)
	}
	if w.HasAnimation(catalogGlideAnimID) {
		t.Error("first frame started a glide")
	}
}

func TestCatalogGlideMovesBetweenRows(t *testing.T) {
	app, w := glideWindow(t)
	pill, _ := glideShapes(w, app)
	startY := pill.Y
	pick(t, w, 4)
	w.TestRender(nil) // the view sees the new selection
	w.TestStep(catalogGlideDuration / 4)
	pill, row := glideShapes(w, app)
	if pill.Y <= startY || pill.Y >= row.Y {
		t.Errorf("mid-glide pill Y = %v, want between %v and %v", pill.Y, startY, row.Y)
	}
	w.TestStep(catalogGlideDuration)
	pill, row = glideShapes(w, app)
	onRow(t, pill, row)
}

// movePointer puts the mouse over the middle of s, or off the catalog when
// s is nil.
func movePointer(w *gui.Window, s *gui.Shape) {
	e := gui.Event{Type: gui.EventMouseMove, MouseX: 900, MouseY: 690}
	if s != nil {
		e.MouseX, e.MouseY = s.X+s.Width/2, s.Y+s.Height/2
	}
	w.EventFn(&e)
	w.TestRender(nil)
}

// The clicked row keeps its hover fill while the pill glides to it. The fill
// is a shape under the pill, because the row draws above the pill.
func TestCatalogGlideKeepsHoverFill(t *testing.T) {
	app, w := glideWindow(t)
	id := catalogRowIDs(w)[4]
	movePointer(w, findShape(w.TestRender(nil), id))
	pick(t, w, 4)
	w.TestRender(nil)
	w.TestStep(catalogGlideDuration / 4)

	check := func(want gui.Color) {
		t.Helper()
		layout := w.TestRender(nil)
		hover := findShape(layout, catalogHoverID)
		row := findShape(layout, catalogRowID(app.SelectedComponent))
		if hover == nil || row == nil {
			t.Fatalf("hover = %v, row = %v, want both", hover, row)
		}
		if hover.Color != want {
			t.Errorf("hover color = %v, want %v", hover.Color, want)
		}
		if row.Color != gui.ColorTransparent {
			t.Errorf("row color = %v, want transparent", row.Color)
		}
		if want != gui.ColorTransparent {
			onRow(t, hover, row)
		}
	}
	check(w.Theme().ColorHover)
	// The hover shape is under the pill.
	var order []string
	var walk func(l *gui.Layout)
	walk = func(l *gui.Layout) {
		if sid := l.Shape.ID; sid == catalogHoverID || sid == catalogPillID {
			order = append(order, sid)
		}
		for i := range l.Children {
			walk(&l.Children[i])
		}
	}
	walk(w.TestRender(nil))
	if !slices.Equal(order, []string{catalogHoverID, catalogPillID}) {
		t.Errorf("stack order = %v, want hover then pill", order)
	}

	// The fill stays when the pointer leaves during the glide.
	movePointer(w, nil)
	check(w.Theme().ColorHover)

	w.TestStep(catalogGlideDuration)
	check(gui.ColorTransparent)
}

// A selection made without the pointer on the row shows no hover fill.
func TestCatalogGlideNoHoverFillWithoutPointer(t *testing.T) {
	app, w := glideWindow(t)
	movePointer(w, nil)
	pick(t, w, 4)
	w.TestRender(nil)
	w.TestStep(catalogGlideDuration)
	app.SelectedComponent = catalogItems(filteredEntries(app))[1].entry.ID
	w.InvalidateLayout()
	w.TestRender(nil)
	w.TestStep(catalogGlideDuration / 4)
	if !w.HasAnimation(catalogGlideAnimID) {
		t.Fatal("no glide to test")
	}
	hover := findShape(w.TestRender(nil), catalogHoverID)
	if hover == nil || hover.Color != gui.ColorTransparent {
		t.Errorf("hover = %+v, want a transparent shape", hover)
	}
}

// A pick during a glide continues from the pill's current place.
func TestCatalogGlideInterrupted(t *testing.T) {
	app, w := glideWindow(t)
	pick(t, w, 6)
	w.TestRender(nil)
	w.TestStep(catalogGlideDuration / 4)
	pill, _ := glideShapes(w, app)
	midY := pill.Y
	pick(t, w, 1)
	pill, _ = glideShapes(w, app)
	if pill.Y != midY {
		t.Errorf("pill jumped from Y %v to %v", midY, pill.Y)
	}
	w.TestStep(catalogGlideDuration)
	pill, row := glideShapes(w, app)
	onRow(t, pill, row)
}

func TestCatalogGlideFollowsScroll(t *testing.T) {
	app, w := glideWindow(t)
	pick(t, w, 4)
	w.TestRender(nil)
	w.TestStep(catalogGlideDuration)
	list := gui.ScopeID(catalogScopeID, scrollCatalog)

	w.ScrollVerticalTo(list, -40)
	pill, row := glideShapes(w, app)
	onRow(t, pill, row)

	w.ScrollVerticalTo(list, -2000)
	w.TestRender(nil)
	pill, row = glideShapes(w, app)
	if row != nil {
		t.Fatal("selected row still built; scroll farther")
	}
	if pill.Color != gui.ColorTransparent {
		t.Errorf("pill color = %v with no row, want transparent", pill.Color)
	}
	if f := w.TestFindings(gui.DebugAll); len(f) != 0 {
		t.Errorf("layout findings: %v", f)
	}
}

func TestCatalogGlideReducedMotion(t *testing.T) {
	app, w := glideWindow(t)
	w.SetNativePlatform(reducedMotion{})
	w.TestRender(nil)
	movePointer(w, findShape(w.TestRender(nil), catalogRowIDs(w)[4]))
	pick(t, w, 4)
	pill, row := glideShapes(w, app)
	onRow(t, pill, row)
	if w.HasAnimation(catalogGlideAnimID) {
		t.Error("reduced motion started a glide")
	}
	hover := findShape(w.TestRender(nil), catalogHoverID)
	if hover == nil || hover.Color != gui.ColorTransparent {
		t.Errorf("hover = %+v, want a transparent shape", hover)
	}
}

// A search moves the selected row; the pill moves with it at once.
func TestCatalogGlideFollowsSearch(t *testing.T) {
	app, w := glideWindow(t)
	pick(t, w, 4)
	w.TestRender(nil)
	w.TestStep(catalogGlideDuration)
	for i := range demoEntries {
		if demoEntries[i].ID == app.SelectedComponent {
			app.NavQuery = demoEntries[i].Label
		}
	}
	w.InvalidateLayout()
	w.TestRender(nil)
	pill, row := glideShapes(w, app)
	onRow(t, pill, row)
	if w.HasAnimation(catalogGlideAnimID) {
		t.Error("search started a glide")
	}
}

// A11yDestroy is called when the test window closes.
func (reducedMotion) A11yDestroy() {}

// A search that drops the selected entry leaves nothing to glide from: the
// repaired selection sits at once.
func TestCatalogGlideSnapsAfterFilteredSelection(t *testing.T) {
	for _, query := range []string{"Button", "no such component"} {
		app, w := glideWindow(t)
		pick(t, w, 1)
		w.TestRender(nil)
		w.TestStep(catalogGlideDuration)

		app.NavQuery = query
		w.InvalidateLayout()
		w.TestRender(nil) // queues the selection repair
		w.TestStep(0)     // runs it
		app.NavQuery = ""
		w.InvalidateLayout()
		w.TestRender(nil) // an empty selection is repaired here
		w.TestStep(0)
		pill, row := glideShapes(w, app)
		onRow(t, pill, row)
		if w.HasAnimation(catalogGlideAnimID) {
			t.Errorf("query %q: the repaired selection glided", query)
		}
	}
}

// A value that a replaced tween had already queued must not move the pill.
func TestCatalogGlideIgnoresStaleTween(t *testing.T) {
	app, w := glideWindow(t)
	pick(t, w, 4)
	w.TestRender(nil)
	stale := catalogGlideValue(app.CatalogGlide.gen)
	pick(t, w, 1)
	w.TestRender(nil)
	stale(0.9, w)
	if app.CatalogGlide.t != 0 {
		t.Errorf("t = %v after a stale value, want 0", app.CatalogGlide.t)
	}
}

// The hook runs on every arrange, so it must not allocate.
func TestCatalogGlideAmendAllocs(t *testing.T) {
	app, w := glideWindow(t)
	shape := func(id string) *gui.Shape { return &gui.Shape{ID: id} }
	root := gui.Layout{Shape: shape(""), Children: []gui.Layout{
		{Shape: shape(catalogHoverID)},
		{Shape: shape(catalogPillID)},
		{Shape: shape(""), Children: []gui.Layout{
			{Shape: shape(""), Children: []gui.Layout{
				{Shape: shape(catalogRowID(app.SelectedComponent))},
			}},
		}},
	}}
	ctx := gui.EventCtx{Layout: &root, Window: w}
	// Mid-glide with the pointer on the row, so that the hover fill branch
	// runs too.
	app.CatalogGlide.t, app.CatalogGlide.hovered = 0.5, true
	if n := testing.AllocsPerRun(100, func() { catalogGlideAmend(ctx) }); n != 0 {
		t.Errorf("catalogGlideAmend allocates %v times a run, want 0", n)
	}
	if c := root.Children[0].Shape.Color; c != w.Theme().ColorHover {
		t.Errorf("hover color = %v, want ColorHover", c)
	}
}

// A search during a glide moves the rows, so the glide's start point is stale.
// The pill must go to the selected row at once.
func TestCatalogGlideSearchEndsGlide(t *testing.T) {
	app, w := glideWindow(t)
	pick(t, w, 4)
	w.TestRender(nil)
	w.TestStep(catalogGlideDuration / 4)
	for i := range demoEntries {
		if demoEntries[i].ID == app.SelectedComponent {
			app.NavQuery = demoEntries[i].Label
		}
	}
	w.InvalidateLayout()
	w.TestRender(nil)
	pill, row := glideShapes(w, app)
	onRow(t, pill, row)
	if w.HasAnimation(catalogGlideAnimID) {
		t.Error("search left the glide running")
	}
}

// A pick made in a search result can be out of view once the search is
// cleared. Its last drawn place is from the short list, so the next pick
// must not glide from there.
func TestCatalogGlideForgetsFilteredPlace(t *testing.T) {
	app, w := glideWindow(t)
	items := catalogItems(filteredEntries(app))
	last := items[len(items)-1].entry

	app.NavQuery = last.Label
	w.InvalidateLayout()
	w.TestRender(nil)
	w.TestStep(0) // runs the selection repair
	w.TestRender(nil)
	if err := w.TestClick(catalogRowID(last.ID)); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	w.TestStep(catalogGlideDuration)

	app.NavQuery = ""
	w.InvalidateLayout()
	if _, row := glideShapes(w, app); row != nil {
		t.Fatal("selected row is built; pick one farther down")
	}
	pick(t, w, 1)
	pill, row := glideShapes(w, app)
	onRow(t, pill, row)
	if w.HasAnimation(catalogGlideAnimID) {
		t.Error("glided from a place in the old list")
	}
}

// Reduced motion turned on during a glide ends it.
func TestCatalogGlideReducedMotionEndsGlide(t *testing.T) {
	app, w := glideWindow(t)
	pick(t, w, 4)
	w.TestRender(nil)
	w.TestStep(catalogGlideDuration / 4)
	w.SetNativePlatform(reducedMotion{})
	w.InvalidateLayout()
	pill, row := glideShapes(w, app)
	onRow(t, pill, row)
	if w.HasAnimation(catalogGlideAnimID) {
		t.Error("reduced motion left the glide running")
	}
}
