package gui

import "testing"

// menuCheckWindow renders a standalone menu with a checkbox item, a radio
// item and a plain item. Effective IDs: mc (menu) and mc:<item>.
func menuCheckWindow(t *testing.T, rec *[]string, items []MenuItemCfg) *Window {
	t.Helper()
	w, _ := menuCheckWindowView(t, rec, items)
	return w
}

// menuCheckWindowView also returns the view, to render again after a
// focus change gives the menu its first selection.
func menuCheckWindowView(t *testing.T, rec *[]string,
	items []MenuItemCfg) (*Window, func(*Window) View) {
	t.Helper()
	w := NewTestWindow(t, WindowCfg{State: new(string)})
	view := func(w *Window) View {
		return Column(ContainerCfg{
			ID: "pane", Sizing: FillFill,
			// Built at generation time, inside the pane's scope, so the menu's
			// effective ID is pane:mc.
			Content: []View{ViewFunc(func(w *Window) View {
				return menu(w, MenubarCfg{
					ID:    "mc",
					Items: items,
					Action: func(id string, _ EventCtx) {
						if rec != nil {
							*rec = append(*rec, id)
						}
					},
				})
			})},
		})
	}
	w.TestRender(view)
	return w, view
}

func menuCheckItems() []MenuItemCfg {
	return []MenuItemCfg{
		MenuItemCheck("wrap", "Word wrap", true),
		MenuItemCheck("ruler", "Ruler", false),
		MenuItemRadio("small", "Small", false),
		MenuItemRadio("large", "Large", true),
		MenuItemText("plain", "Plain"),
	}
}

func TestMenuItemCheckConstructors(t *testing.T) {
	c := MenuItemCheck("a", "A", true)
	if c.ID != "a" || c.Text != "A" || c.Check != MenuCheckCheckbox || !c.Checked {
		t.Errorf("MenuItemCheck = %+v", c)
	}
	r := MenuItemRadio("b", "B", false)
	if r.ID != "b" || r.Text != "B" || r.Check != MenuCheckRadio || r.Checked {
		t.Errorf("MenuItemRadio = %+v", r)
	}
}

// A check item keeps the menu item role, which is the one valid in a menu,
// and reports the checked state only while it is checked.
func TestMenuItemCheckA11y(t *testing.T) {
	w := menuCheckWindow(t, nil, menuCheckItems())
	cases := []struct {
		id    string
		role  AccessRole
		state AccessState
	}{
		{"pane:mc:wrap", AccessRoleMenuItem, AccessStateChecked},
		{"pane:mc:ruler", AccessRoleMenuItem, AccessStateNone},
		{"pane:mc:small", AccessRoleMenuItem, AccessStateNone},
		{"pane:mc:large", AccessRoleMenuItem, AccessStateChecked},
		{"pane:mc:plain", AccessRoleMenuItem, AccessStateNone},
	}
	for _, c := range cases {
		el, ok := w.layout.FindByID(c.id)
		if !ok {
			t.Fatalf("%s: not rendered", c.id)
		}
		if el.Shape.A11YRole != c.role || el.Shape.A11YState != c.state {
			t.Errorf("%s: role %v state %v, want %v %v", c.id,
				el.Shape.A11YRole, el.Shape.A11YState, c.role, c.state)
		}
	}
}

// The gutter shows a mark only on a checked item, and every item of the
// menu keeps its label at one x, so the labels line up.
func TestMenuItemCheckGutterAndAlignment(t *testing.T) {
	w := menuCheckWindow(t, nil, menuCheckItems())
	labelX := func(id, text string) float32 {
		el, _ := w.layout.FindByID(id)
		for _, s := range menuTextShapes(el, nil) {
			if s.TC.Text == text {
				return s.X
			}
		}
		t.Fatalf("%s: label %q not found", id, text)
		return 0
	}
	want := labelX("pane:mc:plain", "Plain")
	for _, c := range []struct{ id, text string }{
		{"pane:mc:wrap", "Word wrap"}, {"pane:mc:ruler", "Ruler"},
		{"pane:mc:small", "Small"}, {"pane:mc:large", "Large"},
	} {
		if got := labelX(c.id, c.text); got != want {
			t.Errorf("%s: label x %v, want %v", c.id, got, want)
		}
	}
	mark := func(id string) *Shape {
		el, _ := w.layout.FindByID(id)
		texts := menuTextShapes(el, nil)
		if len(texts) < 2 {
			return nil
		}
		return texts[0]
	}
	if m := mark("pane:mc:wrap"); m == nil || m.TC.Text != menuCheckMark ||
		m.TC.TextStyle.Color.A == 0 {
		t.Errorf("checked checkbox: want a visible %q, got %+v", menuCheckMark, m)
	}
	if m := mark("pane:mc:large"); m == nil || m.TC.Text != menuRadioMark ||
		m.TC.TextStyle.Color.A == 0 {
		t.Errorf("checked radio: want a visible %q, got %+v", menuRadioMark, m)
	}
	for _, id := range []string{"pane:mc:ruler", "pane:mc:small"} {
		if m := mark(id); m == nil || m.TC.Text != " " {
			t.Errorf("%s unchecked: want a blank gutter, got %+v", id, m)
		}
	}
	// The mark is decoration: no gutter shape is in the accessibility tree.
	for _, id := range []string{"pane:mc:wrap", "pane:mc:large", "pane:mc:ruler", "pane:mc:plain"} {
		if m := mark(id); m == nil || m.A11YRole != AccessRoleNone {
			t.Errorf("%s: gutter must have no a11y role, got %+v", id, m)
		}
	}
}

// Every item's mark box has the same width, whichever glyph it draws: the
// check mark and the dot differ in a real font, so the box, not the glyph,
// sets the column. The test window measures every glyph at zero, so only a
// box with its own least width can pass.
func TestMenuItemCheckGutterHasOneWidth(t *testing.T) {
	w := menuCheckWindow(t, nil, menuCheckItems())
	var want float32
	for _, id := range []string{"wrap", "ruler", "small", "large", "plain"} {
		el, _ := w.layout.FindByID("pane:mc:" + id)
		texts := menuTextShapes(el, nil)
		if len(texts) < 2 {
			t.Fatalf("%s: no gutter", id)
		}
		got := texts[0].Width
		if want == 0 {
			want = got
		}
		if got < DefaultTextStyle.Size || got != want {
			t.Errorf("%s: gutter width %v, want %v (>= one em)", id, got, want)
		}
	}
}

// A subtitle has a smaller text style, but its gutter is as wide as the
// others, so its label lines up too.
func TestMenuItemCheckGutterWidthMatchesSubtitle(t *testing.T) {
	items := append([]MenuItemCfg{MenuSubtitle("View")}, menuCheckItems()...)
	w := menuCheckWindow(t, nil, items)
	sub, _ := w.layout.FindByID("pane:mc:" + menuSubtitleID)
	item, _ := w.layout.FindByID("pane:mc:wrap")
	st, it := menuTextShapes(sub, nil), menuTextShapes(item, nil)
	if len(st) < 2 || len(it) < 2 {
		t.Fatalf("no gutter: subtitle %d, item %d text shapes", len(st), len(it))
	}
	if st[0].Width != it[0].Width {
		t.Errorf("subtitle gutter %v, item gutter %v", st[0].Width, it[0].Width)
	}
	// A disabled item swaps a clear glyph for the disabled color, so a mark
	// would show on it. Its gutter must hold a space, not a hidden glyph.
	if !st[0].Disabled {
		t.Fatalf("subtitle gutter is not disabled: the test would prove nothing")
	}
	if st[0].TC.Text != " " {
		t.Errorf("disabled gutter text %q, want a space", st[0].TC.Text)
	}
}

// A menu with no check item gets no gutter: its items are unchanged.
func TestMenuItemCheckNoGutterWithoutCheckItems(t *testing.T) {
	w := menuCheckWindow(t, nil, []MenuItemCfg{
		MenuItemText("a", "Alpha"), MenuItemText("b", "Beta"),
	})
	el, _ := w.layout.FindByID("pane:mc:a")
	if texts := menuTextShapes(el, nil); len(texts) != 1 {
		t.Errorf("want only the label, got %d text shapes", len(texts))
	}
}

// A pick runs the item's Action and the menu Action, then closes the menu,
// as a plain item does. The library does not flip Checked.
func TestMenuItemCheckPickRunsActionAndCloses(t *testing.T) {
	var picked []string
	var item *MenuItemCfg
	items := menuCheckItems()
	items[1].Action = func(it *MenuItemCfg, _ EventCtx) { item = it }
	w := menuCheckWindow(t, &picked, items)
	w.SetFocus("pane:mc")
	w.settle()
	if err := w.TestClick("pane:mc:ruler"); err != nil {
		t.Fatal(err)
	}
	if len(picked) != 1 || picked[0] != "ruler" {
		t.Errorf("menu Action got %v, want [ruler]", picked)
	}
	if item == nil || item.Check != MenuCheckCheckbox || item.Checked {
		t.Errorf("item Action got %+v: Checked must stay the app's to flip", item)
	}
	if w.IsFocus("pane:mc") {
		t.Error("menu must close (lose focus) after a pick")
	}
}

// The keyboard path picks a check item too.
func TestMenuItemCheckKeyboardPick(t *testing.T) {
	var picked []string
	w, view := menuCheckWindowView(t, &picked, menuCheckItems())
	if err := w.TestFocus("pane:mc"); err != nil {
		t.Fatal(err)
	}
	w.TestRender(view)
	for _, k := range []KeyCode{KeyDown, KeyEnter} {
		if err := w.TestKey("pane:mc", k, ModNone); err != nil {
			t.Fatal(err)
		}
	}
	if len(picked) != 1 || picked[0] != "ruler" {
		t.Errorf("picked %v, want [ruler]", picked)
	}
}

// A top-level bar item ignores Check: the bar has no gutter.
func TestMenuItemCheckIgnoredAtBarLevel(t *testing.T) {
	cfg := MenubarCfg{ID: "bar", Items: []MenuItemCfg{
		MenuItemCheck("x", "X", true),
	}}
	applyMenubarDefaults(&cfg)
	w := &Window{}
	for _, v := range menuBuild(cfg, 0, cfg.Items, w) {
		l := generateViewLayout(v, w)
		if n := len(menuTextShapes(&l, nil)); n != 1 {
			t.Errorf("bar item has %d text shapes, want 1 (no gutter)", n)
		}
		// With no mark drawn, a screen reader hears a plain menu item.
		if l.Shape.A11YRole != AccessRoleMenuItem ||
			l.Shape.A11YState != AccessStateNone {
			t.Errorf("bar item role %v state %v, want menu item, none",
				l.Shape.A11YRole, l.Shape.A11YState)
		}
	}
}
