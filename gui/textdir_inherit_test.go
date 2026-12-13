package gui

import "testing"

// A TextDir on a container applies to its whole subtree, as the CSS dir
// attribute does (#1515). Before, it reached only the container's direct
// children: a nested container read the global locale, so an RTL Row in
// an LTR app laid out its grandchildren left to right.

// setTestLocaleDir sets the global locale's direction for one test.
func setTestLocaleDir(t *testing.T, dir TextDirection) {
	t.Helper()
	saved := CurrentLocale()
	t.Cleanup(func() { SetLocale(saved) })
	loc := saved
	loc.TextDir = dir
	SetLocale(loc)
}

func TestEffectiveTextDirInherited(t *testing.T) {
	setTestLocaleDir(t, TextDirLTR)
	for _, tc := range []struct {
		name           string
		own, inherited TextDirection
		want           TextDirection
	}{
		{"unset falls back to the locale", TextDirAuto, TextDirAuto, TextDirLTR},
		{"inherited RTL", TextDirAuto, TextDirRTL, TextDirRTL},
		{"inherited LTR", TextDirAuto, TextDirLTR, TextDirLTR},
		{"own beats inherited", TextDirLTR, TextDirRTL, TextDirLTR},
		{"own RTL", TextDirRTL, TextDirAuto, TextDirRTL},
	} {
		s := &Shape{TextDir: tc.own, inheritedDir: tc.inherited}
		if got := effectiveTextDir(s); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

// The inherited stamp beats the locale in both directions.
func TestEffectiveTextDirInheritedBeatsLocale(t *testing.T) {
	setTestLocaleDir(t, TextDirRTL)
	if got := effectiveTextDir(&Shape{inheritedDir: TextDirLTR}); got != TextDirLTR {
		t.Fatalf("got %v, want the inherited LTR over the RTL locale", got)
	}
}

// layoutParents stamps every node with the nearest ancestor's explicit
// TextDir. A root gets Auto, so a re-walk clears a stale stamp.
func TestLayoutParentsStampsInheritedDir(t *testing.T) {
	leaf := Layout{Shape: &Shape{}}
	ltrLeaf := Layout{Shape: &Shape{}}
	inner := Layout{Shape: &Shape{}, Children: []Layout{leaf}}
	ltr := Layout{Shape: &Shape{TextDir: TextDirLTR}, Children: []Layout{ltrLeaf}}
	root := Layout{Shape: &Shape{TextDir: TextDirRTL, inheritedDir: TextDirLTR},
		Children: []Layout{inner, ltr, {}}}
	layoutParents(&root, nil)

	if got := root.Shape.inheritedDir; got != TextDirAuto {
		t.Errorf("root: got %v, want Auto (a stale stamp is cleared)", got)
	}
	inn := &root.Children[0]
	if got := inn.Shape.inheritedDir; got != TextDirRTL {
		t.Errorf("child: got %v, want RTL", got)
	}
	if got := inn.Children[0].Shape.inheritedDir; got != TextDirRTL {
		t.Errorf("grandchild: got %v, want RTL", got)
	}
	// The nearest explicit ancestor wins.
	if got := root.Children[1].Children[0].Shape.inheritedDir; got != TextDirLTR {
		t.Errorf("under an LTR child: got %v, want LTR", got)
	}
	// A nil Shape is passed over, and its Parent is still set.
	if root.Children[2].Parent != &root {
		t.Error("nil-shape child: Parent not set")
	}
}

// nestedDirTree renders a FillFill Row with TextDir rowDir, holding a
// Column 200 wide that holds a Rectangle 50 wide. It returns the Column
// and the Rectangle.
func nestedDirTree(t *testing.T, rowDir TextDirection) (col, rect *Layout) {
	t.Helper()
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 200})
	w.TestRender(func(*Window) View {
		return Row(ContainerCfg{Sizing: FillFill, Padding: PaddingNone,
			SizeBorder: NoBorder, TextDir: rowDir, Content: []View{
				Column(ContainerCfg{ID: "col", Sizing: FixedFill, Width: 200,
					Padding: PaddingNone, SizeBorder: NoBorder, Content: []View{
						Rectangle(RectangleCfg{ID: "rect", Width: 50, Height: 20,
							Sizing: FixedFixed}),
					}}),
			}})
	})
	l := w.TestRender(nil)
	find := func(id string) *Layout {
		ids := w.ResolveID(id)
		if len(ids) != 1 {
			t.Fatalf("ResolveID(%q) = %v", id, ids)
		}
		ly, ok := l.FindByID(ids[0])
		if !ok {
			t.Fatalf("%q not found", id)
		}
		return ly
	}
	return find("col"), find("rect")
}

// An RTL Row in an LTR app: the nested Column is RTL too, so its start
// edge is the right one and its child sits there.
func TestTextDirRTLReachesGrandchildren(t *testing.T) {
	setTestLocaleDir(t, TextDirLTR)
	col, rect := nestedDirTree(t, TextDirRTL)
	right := col.Shape.X + col.Shape.Width
	if got := rect.Shape.X + rect.Shape.Width; !f32AreClose(got, right) {
		t.Fatalf("rect right edge = %v, want the Column's right edge %v", got, right)
	}
}

// The mirror case: an LTR Row in an RTL app.
func TestTextDirLTRReachesGrandchildren(t *testing.T) {
	setTestLocaleDir(t, TextDirRTL)
	col, rect := nestedDirTree(t, TextDirLTR)
	if !f32AreClose(rect.Shape.X, col.Shape.X) {
		t.Fatalf("rect x = %v, want the Column's left edge %v", rect.Shape.X, col.Shape.X)
	}
}

// The #1514 case: an End SidePanel in an RTL Row of an LTR app sits at
// the left, and pins its content to its left (outer) edge while it
// slides. Before, the panel's own Column read the LTR locale.
func TestSidePanelEndInRTLRowPinsContentToLeftEdge(t *testing.T) {
	l := halfOpenSidePanelDirs(t, PanelSideEnd, TextDirLTR, TextDirRTL, []View{
		Column(ContainerCfg{ID: "c", Sizing: FixedFixed, Width: 200,
			Height: 20, Padding: PaddingNone, SizeBorder: NoBorder}),
	})
	panel, ok := l.FindByID("sb")
	if !ok {
		t.Fatal("panel not found")
	}
	child, ok := l.FindByID(ScopeID("sb", "c"))
	if !ok {
		t.Fatal("child not found")
	}
	inner := panel.Shape.X + panel.Shape.SizeBorder
	if !f32AreClose(child.Shape.X, inner) {
		t.Fatalf("child X = %v, want the panel's left edge %v", child.Shape.X, inner)
	}
}

// The rows a Wrap builds after the parent walk copy the inherited
// direction, so a Wrap nested under an RTL Row fills from the right.
func TestWrapRowsInheritTextDir(t *testing.T) {
	setTestLocaleDir(t, TextDirLTR)
	w := NewTestWindow(t, WindowCfg{Width: 400, Height: 200})
	view := func(*Window) View {
		return Row(ContainerCfg{Sizing: FillFill, Padding: PaddingNone,
			SizeBorder: NoBorder, TextDir: TextDirRTL, Content: []View{
				Wrap(ContainerCfg{ID: "wrap", Sizing: FixedFit, Width: 200,
					Padding: PaddingNone, SizeBorder: NoBorder, Spacing: NoSpacing,
					Content: []View{
						Rectangle(RectangleCfg{ID: "a", Width: 80, Height: 20, Sizing: FixedFixed}),
						Rectangle(RectangleCfg{ID: "b", Width: 80, Height: 20, Sizing: FixedFixed}),
						Rectangle(RectangleCfg{ID: "c", Width: 80, Height: 20, Sizing: FixedFixed}),
					}}),
			}})
	}
	w.TestRender(view)
	l := w.TestRender(nil)
	find := func(id string) *Layout {
		ids := w.ResolveID(id)
		if len(ids) != 1 {
			t.Fatalf("ResolveID(%q) = %v", id, ids)
		}
		ly, ok := l.FindByID(ids[0])
		if !ok {
			t.Fatalf("%q not found", id)
		}
		return ly
	}
	wrap, a, c := find("wrap"), find("a"), find("c")
	right := wrap.Shape.X + wrap.Shape.Width
	// Two items fit on the first row; the first sits at the right.
	if got := a.Shape.X + a.Shape.Width; !f32AreClose(got, right) {
		t.Fatalf("first item right edge = %v, want the Wrap's right edge %v", got, right)
	}
	// The third item starts the second row, also at the right.
	if got := c.Shape.X + c.Shape.Width; !f32AreClose(got, right) {
		t.Fatalf("second row right edge = %v, want the Wrap's right edge %v", got, right)
	}
}

// Window.TextDir answers the generation scope: the nearest container's
// explicit TextDir, else the locale. Outside generation, and on a nil
// Window, it answers the locale.
func TestWindowTextDirScope(t *testing.T) {
	setTestLocaleDir(t, TextDirLTR)
	var nilWin *Window
	if got := nilWin.TextDir(); got != TextDirLTR {
		t.Errorf("nil window: got %v, want the locale's LTR", got)
	}
	w := NewTestWindow(t, WindowCfg{Width: 200, Height: 100})
	var inner, outer, sibling TextDirection
	probe := func(dst *TextDirection) View {
		return ViewFunc(func(w *Window) View {
			*dst = w.TextDir()
			return Rectangle(RectangleCfg{Width: 1, Height: 1, Sizing: FixedFixed})
		})
	}
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{Content: []View{
			Row(ContainerCfg{TextDir: TextDirRTL, Content: []View{
				Column(ContainerCfg{Content: []View{probe(&inner)}}),
				Column(ContainerCfg{TextDir: TextDirLTR, Content: []View{probe(&outer)}}),
			}}),
			probe(&sibling),
		}})
	})
	if inner != TextDirRTL {
		t.Errorf("under an RTL Row: got %v, want RTL", inner)
	}
	if outer != TextDirLTR {
		t.Errorf("under an LTR Column inside it: got %v, want LTR", outer)
	}
	if sibling != TextDirLTR {
		t.Errorf("sibling after the RTL Row: got %v, want the locale's LTR", sibling)
	}
	if got := w.TextDir(); got != TextDirLTR {
		t.Errorf("outside generation: got %v, want the locale's LTR", got)
	}
}

// A collapsed tree node's arrow points at the end of the line, so it
// follows a TextDir set on a container around the tree.
func TestTreeArrowFollowsContainerTextDir(t *testing.T) {
	for _, tc := range []struct {
		name          string
		locale, row   TextDirection
		want, notWant string
	}{
		{"RTL Row, LTR locale", TextDirLTR, TextDirRTL, IconDropLeft, IconDropRight},
		{"LTR Row, RTL locale", TextDirRTL, TextDirLTR, IconDropRight, IconDropLeft},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setTestLocaleDir(t, tc.locale)
			w := NewTestWindow(t, WindowCfg{Width: 300, Height: 200})
			w.TestRender(func(*Window) View {
				return Row(ContainerCfg{Sizing: FillFill, TextDir: tc.row, Content: []View{
					Tree(TreeCfg{ID: "tree", Nodes: []TreeNodeCfg{
						{Text: "parent", Nodes: []TreeNodeCfg{{Text: "child"}}},
					}}),
				}})
			})
			l := w.TestRender(nil)
			if _, ok := textStyleOf(*l, tc.want+" "); !ok {
				t.Errorf("collapsed arrow %q not drawn", tc.want)
			}
			if _, ok := textStyleOf(*l, tc.notWant+" "); ok {
				t.Errorf("arrow %q drawn, want %q", tc.notWant, tc.want)
			}
		})
	}
}

// The tab strip's arrow keys follow a TextDir set on a container
// around it, as its layout does: in an RTL Row of an LTR app the first
// tab is the rightmost one, so Right reaches it.
func TestTabControlArrowsFollowContainerTextDir(t *testing.T) {
	for _, tc := range []struct {
		name        string
		locale, row TextDirection
		key         KeyCode
		want        string
	}{
		{"RTL Row Right", TextDirLTR, TextDirRTL, KeyRight, " select a"},
		{"RTL Row Left", TextDirLTR, TextDirRTL, KeyLeft, " select c"},
		{"LTR Row Right", TextDirRTL, TextDirLTR, KeyRight, " select c"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setTestLocaleDir(t, tc.locale)
			var got string
			strip := tabRTLView(&got)
			w := NewTestWindow(t, WindowCfg{Width: 600, Height: 200})
			view := func(w *Window) View {
				return Row(ContainerCfg{Sizing: FillFill, TextDir: tc.row,
					Content: []View{strip(w)}})
			}
			w.TestRender(view)
			w.TestRender(nil)
			if err := w.TestKey("tc", tc.key, ModNone); err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// The segmented control shares the tab strip's key handler, so its
// arrows follow a container TextDir too (#1515). Locale-only coverage
// would not catch a revert to the locale here.
func TestSegmentedArrowsFollowContainerTextDir(t *testing.T) {
	for _, tc := range []struct {
		name        string
		locale, row TextDirection
		key         KeyCode
		want        string
	}{
		{"RTL Row Right", TextDirLTR, TextDirRTL, KeyRight, "a"},
		{"RTL Row Left", TextDirLTR, TextDirRTL, KeyLeft, "c"},
		{"LTR Row Right", TextDirRTL, TextDirLTR, KeyRight, "c"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setTestLocaleDir(t, tc.locale)
			var got string
			w := NewTestWindow(t, WindowCfg{Width: 600, Height: 200})
			w.TestRender(func(*Window) View {
				return Row(ContainerCfg{Sizing: FillFill, TextDir: tc.row,
					Content: []View{SegmentedControl(SegmentedControlCfg{
						ID: "seg", Value: "b", Items: []string{"a", "b", "c"},
						OnSelect: func(v string, _ EventCtx) { got = v },
					})}})
			})
			w.TestRender(nil)
			if err := w.TestKey("seg", tc.key, ModNone); err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// A group-box title inherits a container TextDir for its own text,
// not only for the box position (#1515). The box position already
// follows the container through layout; without the inheritedDir copy
// the title text itself would resolve to the locale.
func TestGroupBoxTitleInheritsContainerTextDir(t *testing.T) {
	for _, tc := range []struct {
		name           string
		locale, rowDir TextDirection
		wantDir        TextDirection
		wantRight      bool
	}{
		{"RTL row in LTR app", TextDirLTR, TextDirRTL, TextDirRTL, true},
		{"LTR row in RTL app", TextDirRTL, TextDirLTR, TextDirLTR, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setTestLocaleDir(t, tc.locale)
			w, box := titledOn(t, ContainerCfg{TextDir: tc.rowDir}, ContainerCfg{
				Width: 300, Sizing: FixedFit,
			})
			if got := effectiveTextDir(box.Shape.fx.groupTitle); got != tc.wantDir {
				t.Fatalf("title text dir = %v, want %v", got, tc.wantDir)
			}
			ti := cmdIndex(w.renderers, isText(titleTestText))
			if ti < 0 {
				t.Fatal("title not drawn")
			}
			tw := box.Shape.fx.groupTitle.Width
			eraserW := tw + 2*groupTitlePad - 1
			var wantX float32
			if tc.wantRight {
				wantX = box.Shape.X + box.Shape.Width - groupTitleInset - eraserW + groupTitlePad
			} else {
				wantX = box.Shape.X + groupTitleInset + groupTitlePad
			}
			if got := w.renderers[ti].X; got != wantX {
				t.Errorf("title x = %v, want %v", got, wantX)
			}
		})
	}
}

// A view function that panics under an RTL container skips the restore
// in appendChildViews. After the app recovers, the next frame's root
// view function must see the locale's direction and an empty ID scope,
// not the panicked container's (PR #1516 review).
func TestTextDirScopeResetAfterPanic(t *testing.T) {
	setTestLocaleDir(t, TextDirLTR)
	w := NewTestWindow(t, WindowCfg{Width: 200, Height: 100})
	func() {
		defer func() { _ = recover() }()
		generateViewLayout(Row(ContainerCfg{ID: "panel", TextDir: TextDirRTL, Content: []View{
			ViewFunc(func(*Window) View { panic("view function failed") }),
		}}), w)
	}()
	var got TextDirection
	var id string
	w.viewGenerator = func(w *Window) View {
		got = w.TextDir()
		id = w.EffID("x")
		return Column(ContainerCfg{})
	}
	w.generateRootView()
	if got != TextDirLTR {
		t.Errorf("root view function after a panic: got %v, want the locale's LTR", got)
	}
	// The ID scope has the same stale state: EffID must not join the
	// panicked container's ID.
	if id != "x" {
		t.Errorf("root view function after a panic: EffID = %q, want %q", id, "x")
	}
}
