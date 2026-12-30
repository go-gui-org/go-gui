package gui

import "testing"

var (
	menuGlyphIcon = IconCfg{Glyph: IconPalette}
	menuSvgIcon   = IconCfg{SvgData: `<svg viewBox="0 0 24 24">` +
		`<rect width="24" height="24"/></svg>`, Size: 30}
)

func menuIconItems() []MenuItemCfg {
	checked := MenuItemCheck("wrap", "Wrap", true)
	checked.Icon = menuGlyphIcon
	return []MenuItemCfg{
		MenuSubtitle("View"),
		{ID: "glyph", Text: "Glyph", Icon: menuGlyphIcon},
		{ID: "svg", Text: "Svg", Icon: menuSvgIcon},
		checked,
		MenuItemText("plain", "Plain"),
		{ID: "custom", Icon: menuSvgIcon,
			CustomView: Text(TextCfg{Text: "Custom"})},
	}
}

// menuIconWindow renders a standalone menu with an SVG parser installed, so
// SVG icons take their real size.
func menuIconWindow(t *testing.T, items []MenuItemCfg) *Window {
	t.Helper()
	w, view := menuCheckWindowView(t, nil, items)
	w.SetSvgParser(&mockSvgParser{width: 24, height: 24})
	w.TestRender(view)
	return w
}

func menuIconItemLayout(t *testing.T, w *Window, leaf string) *Layout {
	t.Helper()
	el, ok := w.layout.FindByID("pane:mc:" + leaf)
	if !ok {
		t.Fatalf("%s: not rendered", leaf)
	}
	return el
}

func menuIconText(t *testing.T, el *Layout, text string) *Shape {
	t.Helper()
	for _, s := range menuTextShapes(el, nil) {
		if s.TC.Text == text {
			return s
		}
	}
	t.Fatalf("text %q not found in %q", text, el.Shape.ID)
	return nil
}

// menuSvgShape returns the first SVG shape under l, or nil.
func menuSvgShape(l *Layout) *Shape {
	if l.Shape != nil && l.Shape.shapeType == shapeSVG {
		return l.Shape
	}
	for i := range l.Children {
		if s := menuSvgShape(&l.Children[i]); s != nil {
			return s
		}
	}
	return nil
}

// Labels share one x whether the item has a glyph, an SVG of another width,
// a mark and an icon, or neither.
func TestMenuItemIconAlignsLabels(t *testing.T) {
	w := menuIconWindow(t, menuIconItems())
	want := menuIconText(t, menuIconItemLayout(t, w, "plain"), "Plain").X
	for _, c := range [][2]string{
		{"glyph", "Glyph"}, {"svg", "Svg"}, {"wrap", "Wrap"},
	} {
		got := menuIconText(t, menuIconItemLayout(t, w, c[0]), c[1]).X
		if got != want {
			t.Errorf("%s: label x %v, want %v", c[0], got, want)
		}
	}
	// A subtitle reserves the column too. Its padding differs from an item's,
	// so compare the offset inside the padding.
	inset := func(leaf, text string) float32 {
		el := menuIconItemLayout(t, w, leaf)
		return menuIconText(t, el, text).X - el.Shape.X - el.Shape.Padding.Left
	}
	if got, ref := inset(menuSubtitleID, "View"), inset("plain", "Plain"); got != ref {
		t.Errorf("subtitle label inset %v, want %v", got, ref)
	}
	if want < menuSvgIcon.Size {
		t.Errorf("label x %v leaves no room for the widest icon", want)
	}
}

// A checked item with an icon draws both the mark and the icon.
func TestMenuItemIconAndMarkBothDraw(t *testing.T) {
	w := menuIconWindow(t, menuIconItems())
	el := menuIconItemLayout(t, w, "wrap")
	mark := menuIconText(t, el, menuCheckMark)
	icon := menuIconText(t, el, IconPalette)
	label := menuIconText(t, el, "Wrap")
	if mark.X >= icon.X || icon.X > label.X {
		t.Errorf("want mark, icon, label; x = %v %v %v",
			mark.X, icon.X, label.X)
	}
}

// An icon item keeps the stock padding, and a CustomView replaces the icon.
func TestMenuItemIconPaddingAndCustomView(t *testing.T) {
	w := menuIconWindow(t, menuIconItems())
	plain := menuIconItemLayout(t, w, "plain").Shape.Padding
	for _, leaf := range []string{"glyph", "svg", "wrap"} {
		if got := menuIconItemLayout(t, w, leaf).Shape.Padding; got != plain {
			t.Errorf("%s: padding %+v, want %+v", leaf, got, plain)
		}
	}
	custom := menuIconItemLayout(t, w, "custom")
	if menuSvgShape(custom) != nil {
		t.Error("CustomView item drew its icon")
	}
	// The hidden icon does not widen the column either.
	only := menuIconWindow(t, []MenuItemCfg{
		{ID: "plain", Text: "Plain"},
		{ID: "custom", Icon: menuSvgIcon,
			CustomView: Text(TextCfg{Text: "Custom"})},
	})
	el := menuIconItemLayout(t, only, "plain")
	if n := len(menuTextShapes(el, nil)); n != 1 || len(el.Children) != 1 ||
		el.Children[0].Shape.shapeType != shapeText {
		t.Error("plain item reserved an icon column")
	}
}

// The icon is decoration: the item label names the item.
func TestMenuItemIconHiddenFromA11Y(t *testing.T) {
	w := menuIconWindow(t, menuIconItems())
	glyph := menuIconText(t, menuIconItemLayout(t, w, "glyph"), IconPalette)
	svg := menuSvgShape(menuIconItemLayout(t, w, "svg"))
	if svg == nil {
		t.Fatal("no SVG icon")
	}
	for _, s := range []*Shape{glyph, svg} {
		if s.A11YRole != AccessRoleNone || s.a11Y != nil {
			t.Errorf("icon is in the accessibility tree: role %v", s.A11YRole)
		}
	}
}

// A selected item recolors its glyph icon with its label.
func TestMenuItemIconFollowsSelectedColor(t *testing.T) {
	w := menuIconWindow(t, menuIconItems())
	StateMap[string, string](w, nsMenu, capModerate).Set("pane:mc", "glyph")
	w.InvalidateLayout()
	w.settle()
	el := menuIconItemLayout(t, w, "glyph")
	icon := menuIconText(t, el, IconPalette)
	label := menuIconText(t, el, "Glyph")
	if icon.TC.TextStyle.Color != label.TC.TextStyle.Color {
		t.Errorf("icon color %v, label color %v",
			icon.TC.TextStyle.Color, label.TC.TextStyle.Color)
	}
}

// An icon taller than the text, beside a submenu arrow, leaves the label's
// clip box inside the row, so a descender is not cut.
func TestMenuItemIconWithArrowDoesNotCutLabel(t *testing.T) {
	w := menuIconWindow(t, []MenuItemCfg{{ID: "sub", Text: "Typography",
		Icon:    menuSvgIcon,
		Submenu: []MenuItemCfg{MenuItemText("a", "A")}}})
	row := menuIconItemLayout(t, w, "sub").Children[0]
	var wrapper *Layout
	for i := range row.Children {
		if row.Children[i].Shape.Clip {
			wrapper = &row.Children[i]
		}
	}
	if wrapper == nil {
		t.Fatal("no clipping wrapper")
	}
	label := wrapper.Children[0].Shape
	wb, rb := wrapper.Shape, row.Shape
	if label.Y+label.Height > wb.Y+wb.Height {
		t.Errorf("label bottom %v past wrapper %v",
			label.Y+label.Height, wb.Y+wb.Height)
	}
	if wb.Y+wb.Height > rb.Y+rb.Height {
		t.Errorf("wrapper bottom %v past row %v",
			wb.Y+wb.Height, rb.Y+rb.Height)
	}
}

// A top-level menubar item draws its icon before its label, and reserves no
// column on items with no icon.
func TestMenubarTopLevelIcon(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(w *Window) View {
		return Menubar(w, MenubarCfg{ID: "mb", Items: []MenuItemCfg{
			{ID: "file", Text: "File", Icon: menuGlyphIcon},
			MenuItemText("edit", "Edit"),
		}})
	})
	file, ok := w.layout.FindByID("mb:file")
	if !ok {
		t.Fatal("no file item")
	}
	icon := menuIconText(t, file, IconPalette)
	label := menuIconText(t, file, "File")
	if icon.X > label.X || icon.Y > label.Y+label.Height {
		t.Errorf("icon (%v,%v) is not beside label (%v,%v)",
			icon.X, icon.Y, label.X, label.Y)
	}
	edit, _ := w.layout.FindByID("mb:edit")
	if len(edit.Children) != 1 || edit.Children[0].Shape.shapeType != shapeText {
		t.Error("item with no icon changed shape")
	}
}

// A subtitle's icon takes the menu's size, not the subtitle's, so a larger
// subtitle style does not push its label out of the column.
func TestMenuItemIconSubtitleKeepsColumnWidth(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	big := defaultMenubarStyle.textStyleSubtitle
	big.Size = defaultMenubarStyle.TextStyle.Size * 3
	sub := MenuSubtitle("View")
	sub.Icon = menuSvgIcon
	sub.Icon.Size = 0 // take the text's size
	w.SetSvgParser(&mockSvgParser{width: 24, height: 24})
	w.TestRender(func(w *Window) View {
		return Column(ContainerCfg{ID: "pane", Sizing: FillFill,
			Content: []View{ViewFunc(func(w *Window) View {
				return menu(w, MenubarCfg{ID: "mc", TextStyleSubtitle: big,
					Items: []MenuItemCfg{sub,
						{ID: "a", Text: "Alpha", Icon: sub.Icon}},
				})
			})}})
	})
	head := menuSvgShape(menuIconItemLayout(t, w, menuSubtitleID))
	item := menuSvgShape(menuIconItemLayout(t, w, "a"))
	if head == nil || item == nil {
		t.Fatal("missing icon")
	}
	if head.Width != item.Width {
		t.Errorf("subtitle icon width %v, item icon width %v",
			head.Width, item.Width)
	}
}
