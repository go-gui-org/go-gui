package gui

import "testing"

func TestMenuSeparatorCfg(t *testing.T) {
	s := MenuSeparator()
	if !s.Separator {
		t.Error("expected separator flag")
	}
	if s.ID != menuSeparatorID {
		t.Errorf("ID: got %s, want %s", s.ID, menuSeparatorID)
	}
}

func TestMenuSubtitleCfg(t *testing.T) {
	s := MenuSubtitle("Section")
	if s.Text != "Section" {
		t.Errorf("text: got %s", s.Text)
	}
	if s.ID != menuSubtitleID {
		t.Errorf("ID: got %s", s.ID)
	}
	if !s.disabled {
		t.Error("subtitle should be disabled")
	}
}

func TestMenuSubmenuCfg(t *testing.T) {
	items := []MenuItemCfg{
		MenuItemText("a", "Alpha"),
		MenuItemText("b", "Beta"),
	}
	s := MenuSubmenu("sub", "More", items)
	if s.ID != "sub" {
		t.Errorf("ID: got %s", s.ID)
	}
	if len(s.Submenu) != 2 {
		t.Errorf("submenu len: got %d", len(s.Submenu))
	}
}

func TestMenuItemTextCfg(t *testing.T) {
	m := MenuItemText("m1", "Click Me")
	if m.ID != "m1" || m.Text != "Click Me" {
		t.Errorf("got ID=%s Text=%s", m.ID, m.Text)
	}
}

func TestMenuItemSeparatorView(t *testing.T) {
	w := &Window{}
	mbCfg := MenubarCfg{}
	itemCfg := MenuSeparator()
	v := menuItem(mbCfg, itemCfg)
	layout := generateViewLayout(v, w)
	if layout.Shape == nil {
		t.Fatal("expected shape")
	}
	// Separator renders a Column > Rectangle.
	if len(layout.Children) == 0 {
		t.Error("expected children for separator")
	}
}

func TestMenuItemSubmenuIndicator(t *testing.T) {
	m := MenuSubmenu("sub2", "More", []MenuItemCfg{
		MenuItemText("a", "A"),
	})
	// The indicator is its own text shape, added when level > 0.
	m.level = 1
	m.textStyle = DefaultTextStyle
	m.sizing = FillFit
	w := &Window{}
	v := menuItem(MenubarCfg{}, m)
	layout := generateViewLayout(v, w)
	if len(layout.Children) == 0 {
		t.Fatal("expected children")
	}
	row := layout.Children[0]
	if len(row.Children) < 2 {
		t.Fatalf("want a row of label, spacer, arrow; got %d children",
			len(row.Children))
	}
	// The label sits in a clipping wrapper so overflowing ink stops at the
	// arrow; look through it.
	first := row.Children[0]
	if len(first.Children) == 0 {
		t.Fatal("expected the clip wrapper to hold the label")
	}
	label := first.Children[0].Shape.TC
	if label == nil || label.Text != "More" {
		t.Errorf("label must not carry the indicator, got %+v", label)
	}
	last := row.Children[len(row.Children)-1].Shape.TC
	if last == nil || last.Text != submenuIndicator {
		t.Errorf("last child must be the indicator, got %+v", last)
	}
}

// menuTextShapes returns every text shape under l, in order.
func menuTextShapes(l *Layout, out []*Shape) []*Shape {
	if l.Shape != nil && l.Shape.shapeType == shapeText {
		out = append(out, l.Shape)
	}
	for i := range l.Children {
		out = menuTextShapes(&l.Children[i], out)
	}
	return out
}

// The arrow sits at the item's right edge on the label's row, and a long
// label wraps without dragging it onto a line of its own (issue #1443).
func TestMenuItemSubmenuArrowRightAlignedSingleLine(t *testing.T) {
	item := MenuSubmenu("sub", "A long label that must wrap in a narrow menu",
		[]MenuItemCfg{MenuItemText("a", "A")})
	item.level = 1
	item.textStyle = DefaultTextStyle
	item.sizing = FillFit
	item.Padding = NewPadding(4, 6, 4, 6)

	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			Sizing:     FixedFit,
			Width:      120,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Content:    []View{menuItem(MenubarCfg{}, item)},
		})
	})
	el, ok := w.layout.FindByID("sub")
	if !ok {
		t.Fatal("no menu item in the rendered window")
	}
	var arrow, label *Shape
	for _, s := range menuTextShapes(el, nil) {
		if s.TC.Text == submenuIndicator {
			arrow = s
		} else if label == nil {
			label = s
		}
	}
	if arrow == nil {
		t.Fatal("indicator is not a separate text shape")
	}
	if label == nil {
		t.Fatal("label shape missing")
	}
	wantRight := el.Shape.X + el.Shape.Width - item.Padding.Right
	// The item keeps the theme's 1px container border inside its width, so
	// allow that pixel; an arrow glued to the label would miss by far more.
	if got := arrow.X + arrow.Width; got < wantRight-1.5 || got > wantRight+0.5 {
		t.Errorf("arrow right edge %v, want %v", got, wantRight)
	}
	if arrow.Y != label.Y {
		t.Errorf("arrow y %v, label y %v: must share the first line",
			arrow.Y, label.Y)
	}
}

// menuItemTextYs renders one menu item through the real frame pipeline
// and returns the arranged Y of every text shape under it, in order. It
// is the number optical centring moves, and the only way to see it: the
// hook runs in AmendLayout, after arrange, so a bare GenerateLayout
// shows nothing.
func menuItemTextYs(t *testing.T, itemCfg MenuItemCfg) []float32 {
	t.Helper()
	itemCfg.textStyle = DefaultTextStyle
	itemCfg.sizing = FitFit
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(*Window) View {
		return menuItem(MenubarCfg{}, itemCfg)
	})
	item, ok := w.layout.FindByID(itemCfg.ID)
	if !ok {
		t.Fatal("no menu item in the rendered window")
	}
	var ys []float32
	var walk func(l *Layout)
	walk = func(l *Layout) {
		if l.Shape != nil && l.Shape.shapeType == shapeText {
			ys = append(ys, l.Shape.Y)
		}
		for i := range l.Children {
			walk(&l.Children[i])
		}
	}
	walk(item)
	return ys
}

// A menu is a list at a regular pitch, so its items are corrected on the
// face's cap band rather than each label's own ink: a descending label
// and a cap-only one must take the same offset, or the baselines step
// down the menu (issue #346).
func TestMenuItemOpticalCenterDoesNotFollowContent(t *testing.T) {
	base := menuItemTextYs(t, MenuItemText("m", "PICK"))
	if len(base) != 1 {
		t.Fatalf("want one text shape, got %d", len(base))
	}
	for _, label := range []string{
		"Copy",  // descends
		"gypsy", // descends, no caps
		"Paste",
	} {
		got := menuItemTextYs(t, MenuItemText("m", label))
		if len(got) != 1 || got[0] != base[0] {
			t.Errorf("label %q: y=%v, want %v", label, got, base[0])
		}
	}
}

// A CustomView item is the uncorrected reference: its content is the
// app's to place, so the hook is not attached at all.
func TestMenuItemOpticalCenterIsApplied(t *testing.T) {
	uncorrected := menuItemTextYs(t, MenuItemCfg{
		ID: "m",
		CustomView: Text(TextCfg{
			Text: "PICK", TextStyle: DefaultTextStyle,
		}),
	})
	corrected := menuItemTextYs(t, MenuItemText("m", "PICK"))
	if len(uncorrected) != 1 || len(corrected) != 1 {
		t.Fatalf("want one text shape each, got %d and %d",
			len(uncorrected), len(corrected))
	}
	if corrected[0] <= uncorrected[0] {
		t.Errorf("corrected y %v not below uncorrected %v",
			corrected[0], uncorrected[0])
	}
}

// The selected item fills with the accent color, so its label draws
// in the paired foreground; a plain item keeps the body color
// (issue #373).
func TestMenuItemSelectedTextColor(t *testing.T) {
	w := &Window{}
	base := MenuItemText("m", "Copy")
	base.textStyle = DefaultTextStyle
	base.sizing = FitFit

	plain := menuItem(MenubarCfg{}, base)
	plainLayout := generateViewLayout(plain, w)
	plainText := plainLayout.Children[0].Shape.TC
	if plainText == nil {
		t.Fatal("plain item text missing")
	}
	if !plainText.TextStyle.Color.Eq(DefaultTextStyle.Color) {
		t.Errorf("plain item color = %v, want body %v",
			plainText.TextStyle.Color, DefaultTextStyle.Color)
	}

	sel := base
	sel.selected = true
	sel.colorTextOnSelect = White
	selectedLayout := generateViewLayout(menuItem(MenubarCfg{}, sel), w)
	selectedText := selectedLayout.Children[0].Shape.TC
	if selectedText == nil {
		t.Fatal("selected item text missing")
	}
	if !selectedText.TextStyle.Color.Eq(White) {
		t.Errorf("selected item color = %v, want %v",
			selectedText.TextStyle.Color, White)
	}
}

// The label and its shortcut hint sit in one row and must move together;
// the correction is attached to that row rather than to the item, or the
// pair would read skewed.
func TestMenuItemShortcutHintMovesWithLabel(t *testing.T) {
	item := MenuItemText("m", "Copy")
	item.level = 1
	item.shortcutText = "Ctrl+C"
	ys := menuItemTextYs(t, item)
	if len(ys) != 2 {
		t.Fatalf("want label and hint, got %d text shapes", len(ys))
	}
	if ys[0] != ys[1] {
		t.Errorf("label y %v, hint y %v: must match", ys[0], ys[1])
	}
	plain := menuItemTextYs(t, MenuItemText("m", "Copy"))
	if ys[0] <= plain[0]-1 || ys[0] >= plain[0]+1 {
		t.Errorf("row-corrected y %v differs from item-corrected %v",
			ys[0], plain[0])
	}
}

// The arrow is a child of the same row as the label, so optical centring
// moves them together (issue #1443).
func TestMenuItemSubmenuArrowMovesWithLabel(t *testing.T) {
	item := MenuSubmenu("m", "More", []MenuItemCfg{MenuItemText("a", "A")})
	item.level = 1
	ys := menuItemTextYs(t, item)
	if len(ys) != 2 {
		t.Fatalf("want label and arrow, got %d text shapes", len(ys))
	}
	if ys[0] != ys[1] {
		t.Errorf("label y %v, arrow y %v: must match", ys[0], ys[1])
	}
	// Equal Ys alone would also hold with no correction at all, so pin the
	// row's correction to the item-corrected reference, as the hint test does.
	plain := menuItemTextYs(t, MenuItemText("m", "More"))
	if ys[0] <= plain[0]-1 || ys[0] >= plain[0]+1 {
		t.Errorf("row-corrected y %v differs from item-corrected %v",
			ys[0], plain[0])
	}
}

// A label with no break opportunity paints wider than the box the row left
// it. The arrow is a separate shape on the same line, so unclipped ink would
// run through it. The label must be drawn inside a clip that ends where the
// arrow begins (issue #1443, review of #1444).
func TestMenuItemSubmenuLabelInkStopsBeforeArrow(t *testing.T) {
	const label = "Supercalifragilisticexpialidocious_unbroken_identifier"
	item := MenuSubmenu("sub", label,
		[]MenuItemCfg{MenuItemText("a", "A")})
	item.level = 1
	item.textStyle = DefaultTextStyle
	item.sizing = FillFit
	item.Padding = NewPadding(4, 6, 4, 6)

	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			Sizing:     FixedFit,
			Width:      120,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Content:    []View{menuItem(MenubarCfg{}, item)},
		})
	})
	el, ok := w.layout.FindByID("sub")
	if !ok {
		t.Fatal("no menu item in the rendered window")
	}
	var arrow *Shape
	for _, s := range menuTextShapes(el, nil) {
		if s.TC.Text == submenuIndicator {
			arrow = s
		}
	}
	if arrow == nil {
		t.Fatal("arrow shape missing")
	}

	// Walk the frame's commands, tracking the active clip, and find the
	// clip in force when the label is drawn.
	var clip *RenderCmd
	var drawn *RenderCmd
	for i := range w.renderers {
		c := &w.renderers[i]
		switch {
		case c.Kind == RenderClip:
			clip = c
		case c.Kind == RenderText && c.Text == label:
			drawn = clip
			if drawn == nil {
				drawn = &RenderCmd{}
			}
		}
	}
	if drawn == nil {
		t.Fatal("label was not drawn")
	}
	if drawn.W <= 0 {
		t.Fatalf("label is drawn with no clip (%+v): its ink can reach the arrow",
			*drawn)
	}
	if right := drawn.X + drawn.W; right > arrow.X+0.5 {
		t.Errorf("label clip ends at %v, past the arrow at %v", right, arrow.X)
	}
}

// The clip around the label is cut after the optical shift moves the label
// down, so it must grow by that shift or the descender of a "g" is cut
// (review of #1444).
func TestMenuItemSubmenuLabelClipKeepsDescender(t *testing.T) {
	const label = "Cogs"
	item := MenuSubmenu("sub", label,
		[]MenuItemCfg{MenuItemText("a", "A")})
	item.level = 1
	item.textStyle = DefaultTextStyle
	item.sizing = FillFit
	// A real menu item carries padding (menuBuild); the shift lands there.
	item.Padding = NewPadding(4, 6, 4, 6)

	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			Sizing:     FixedFit,
			Width:      200,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			Content:    []View{menuItem(MenubarCfg{}, item)},
		})
	})
	el, ok := w.layout.FindByID("sub")
	if !ok {
		t.Fatal("no menu item in the rendered window")
	}
	var txt *Shape
	for _, s := range menuTextShapes(el, nil) {
		if s.TC.Text == label {
			txt = s
		}
	}
	if txt == nil {
		t.Fatal("label shape missing")
	}
	var clip, drawn *RenderCmd
	for i := range w.renderers {
		c := &w.renderers[i]
		switch {
		case c.Kind == RenderClip:
			clip = c
		case c.Kind == RenderText && c.Text == label:
			drawn = clip
		}
	}
	if drawn == nil || drawn.H <= 0 {
		t.Fatalf("label is not drawn inside a clip: %+v", drawn)
	}
	if bottom := drawn.Y + drawn.H; bottom < txt.Y+txt.Height-0.01 {
		t.Errorf("clip bottom %v is above the label's box bottom %v: "+
			"the descender is cut", bottom, txt.Y+txt.Height)
	}
}

// A screen reader's activate holds no button, so no release follows it.
// A leaf item runs on that press. A physical press only highlights the
// item and waits for the release.
func TestMenuItemClickA11yPressRunsLeaf(t *testing.T) {
	run := func(ev *Event) int {
		w := newTestWindow()
		n := 0
		item := MenuItemCfg{ID: "bold", Text: "Bold",
			Action: func(*MenuItemCfg, EventCtx) { n++ }}
		menuItemClick("m", nil, item)(EventCtx{Event: ev, Window: w})
		return n
	}
	if n := run(&Event{Type: EventMouseDown, a11yPress: true}); n != 1 {
		t.Errorf("a11y press ran the item %d times, want 1", n)
	}
	if n := run(&Event{Type: EventMouseDown}); n != 0 {
		t.Errorf("physical press ran the item %d times, want 0", n)
	}
}
