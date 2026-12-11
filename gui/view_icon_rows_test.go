package gui

import "testing"

// Review follow-ups for #1476 (PR #1478): icon slots and the row
// heights that virtualized lists assume.

const testIconSvg = `<svg viewBox="0 0 1 1"/>`

// arrangedIn generates view in a fixed-width column and arranges it.
func arrangedIn(t *testing.T, w *Window, view View) []Layout {
	t.Helper()
	layout := generateViewLayout(Column(ContainerCfg{
		Sizing:     FixedFit,
		Width:      400,
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Content:    []View{view},
	}), w)
	return layoutArrange(&layout, w)
}

// shapesWhere collects every shape in layout that match accepts.
func shapesWhere(layout *Layout, match func(*Shape) bool, out []*Shape) []*Shape {
	if layout.Shape != nil && match(layout.Shape) {
		out = append(out, layout.Shape)
	}
	for i := range layout.Children {
		out = shapesWhere(&layout.Children[i], match, out)
	}
	return out
}

// An SVG narrower than its column still reserves the whole column, so
// the label after it lines up with glyph rows.
func TestIconSlotSvgReservesMinWidth(t *testing.T) {
	w := &Window{windowWidth: 800, windowHeight: 600}
	w.textMeasurer = &stubTextMeasurer{charWidth: 8, fontHeight: 16}
	w.SetSvgParser(&mockSvgParser{width: 10, height: 10})
	layers := arrangedIn(t, w, Row(ContainerCfg{
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Spacing:    NoSpacing,
		Content: []View{
			iconSlot(IconCfg{SvgData: testIconSvg, Size: 10}, DefaultTextStyle, 30),
			Text(TextCfg{Text: "label"}),
		},
	}))
	texts := shapesWhere(&layers[0], func(s *Shape) bool {
		return s.TC != nil && s.TC.Text == "label"
	}, nil)
	if len(texts) != 1 {
		t.Fatalf("found %d label shapes, want 1", len(texts))
	}
	if texts[0].X < 30 {
		t.Errorf("label X = %v, want >= 30 (the reserved column)", texts[0].X)
	}
}

// A hidden disclosure column does not widen the node-icon column.
func TestTreeIconWidthIgnoresHiddenDisclosure(t *testing.T) {
	base := treeIconWidth(&TreeCfg{DisclosureHidden: true}, nil)
	got := treeIconWidth(&TreeCfg{
		DisclosureClosed: IconCfg{Glyph: IconPlus, Size: 60},
		DisclosureHidden: true,
	}, nil)
	if got != base {
		t.Errorf("hidden width = %v, want %v", got, base)
	}
}

// The estimate measures a disclosure icon with the node's own icon
// style, the style the row draws it in.
func TestTreeEstimateUsesNodeIconStyle(t *testing.T) {
	got := treeEstimateRowHeight(TreeCfg{
		DisclosureClosed: IconCfg{SvgData: testIconSvg},
		Nodes: []TreeNodeCfg{{
			Text:          "a",
			TextStyleIcon: TextStyle{Size: 80},
		}},
	}, nil)
	if got < 80 {
		t.Errorf("estimate = %v, want >= 80 (node icon size)", got)
	}
}

// Every tree row is the height the virtualizer assumes: with a tall
// custom disclosure icon (rows with the icon and leaves without it),
// and with the default arrows, where the row border counts too.
func TestTreeRowsShareEstimatedHeight(t *testing.T) {
	nodes := []TreeNodeCfg{
		{ID: "a", Text: "a", Nodes: []TreeNodeCfg{{ID: "a1", Text: "a1"}}},
		{ID: "b", Text: "b"},
	}
	t.Run("custom icon", func(t *testing.T) {
		checkTreeRowHeights(t, TreeCfg{
			ID:               "t",
			MaxHeight:        300,
			DisclosureClosed: IconCfg{SvgData: testIconSvg, Size: 60},
			Nodes:            nodes,
		})
	})
	t.Run("default arrows", func(t *testing.T) {
		checkTreeRowHeights(t, TreeCfg{ID: "t", MaxHeight: 300, Nodes: nodes})
	})
}

// checkTreeRowHeights arranges cfg's tree and checks each row's height
// against the virtualizer's estimate less the row spacing.
func checkTreeRowHeights(t *testing.T, cfg TreeCfg) {
	t.Helper()
	w := &Window{windowWidth: 800, windowHeight: 600}
	w.textMeasurer = &stubTextMeasurer{charWidth: 8, fontHeight: 16}
	w.SetSvgParser(&mockSvgParser{width: 60, height: 60})
	layers := arrangedIn(t, w, Tree(cfg))
	rows := shapesWhere(&layers[0], func(s *Shape) bool {
		return s.A11YRole == AccessRoleTreeItem
	}, nil)
	if len(rows) != 2 {
		t.Fatalf("found %d rows, want 2", len(rows))
	}
	want := treeEstimateRowHeight(cfg, w) - cfg.Spacing.Or(defaultTreeStyle.Spacing)
	for i, r := range rows {
		if r.Height != want {
			t.Errorf("row %d height = %v, want %v", i, r.Height, want)
		}
	}
}

// With a tall option icon, every Combobox row is the height the
// virtualizer assumes, with or without an icon.
func TestComboboxRowsShareEstimatedHeight(t *testing.T) {
	w := &Window{windowWidth: 800, windowHeight: 600}
	w.textMeasurer = &stubTextMeasurer{charWidth: 8, fontHeight: 16}
	w.SetSvgParser(&mockSvgParser{width: 50, height: 50})
	comboboxOpen("cb", "", w)
	layers := arrangedIn(t, w, Combobox(ComboboxCfg{
		ID: "cb",
		Options: []SelectOption{
			{Label: "tall", Value: "tall", Icon: IconCfg{SvgData: testIconSvg, Size: 50}},
			{Label: "plain", Value: "plain"},
		},
		OnSelect: func(string, EventCtx) {},
	}))
	var rows []*Shape
	for i := range layers {
		rows = shapesWhere(&layers[i], func(s *Shape) bool {
			return s.events != nil && s.events.rowClick != nil
		}, rows)
	}
	if len(rows) != 2 {
		t.Fatalf("found %d rows, want 2", len(rows))
	}
	if rows[0].Height != rows[1].Height {
		t.Errorf("row heights = %v and %v, want equal", rows[0].Height, rows[1].Height)
	}
	if rows[1].Height < 50 {
		t.Errorf("plain row height = %v, want >= 50 (the tall icon row)", rows[1].Height)
	}
}

// Keyboard scroll in Select adds up each row's own height: only the
// row with the tall icon is tall.
func TestSelectScrollToUsesEachRowHeight(t *testing.T) {
	opts := []SelectOption{
		{Label: "a", Value: "a", Icon: IconCfg{SvgData: testIconSvg, Size: 40}},
	}
	for range 20 {
		opts = append(opts, SelectOption{Label: "x", Value: "x"})
	}
	cfg := &SelectCfg{
		TextStyle:  TextStyle{Size: 14},
		SizeBorder: BorderPx(2),
		Options:    opts,
	}
	// No measurer: row 0 is 44 (40 + 4), the rest 18 (14 + 4).
	// idx 10: top = 44 + 9*18 = 206, bottom = 224, listH = 196,
	// scroll = -(224-196).
	w := &Window{}
	selectScrollTo(cfg, "sel-rows", 10, w)
	got, _ := w.scrollY().Get("sel-rows")
	if want := float32(-28); got != want {
		t.Errorf("scrollY = %v, want %v", got, want)
	}
}

// Items take precedence over Options, so an ignored option's icon
// does not change the row height.
func TestSelectScrollToIgnoresShadowedOptions(t *testing.T) {
	items := make([]string, 30)
	for i := range items {
		items[i] = "x"
	}
	cfg := &SelectCfg{
		TextStyle:  TextStyle{Size: 14},
		SizeBorder: BorderPx(2),
		Items:      items,
		Options: []SelectOption{
			{Label: "a", Value: "a", Icon: IconCfg{SvgData: testIconSvg, Size: 80}},
		},
	}
	// Plain rows 18: idx 10 bottom = 198, listH = 196, scroll = -2.
	w := &Window{}
	selectScrollTo(cfg, "sel-items", 10, w)
	got, _ := w.scrollY().Get("sel-items")
	if want := float32(-2); got != want {
		t.Errorf("scrollY = %v, want %v", got, want)
	}
}
