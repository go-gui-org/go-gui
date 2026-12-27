package gui

import (
	"strconv"
	"testing"
)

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
			iconSlot(IconCfg{SvgData: testIconSvg, Size: 10}, defaultTextStyle, 30),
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
	// No measurer, bordered theme: row 0 is 48 (40 + 8), the rest 22
	// (14 + 8). idx 10: top = 48 + 9*22 = 246, bottom = 268,
	// listH = 200 - 2*2 border - 12 padding = 184, scroll = -(268-184).
	w := &Window{}
	cfg.list = selectListGeomFor(cfg, &ThemeDark)
	selectScrollTo(cfg, "sel-rows", 10, w)
	got, _ := w.scrollY().Get("sel-rows")
	if want := float32(-84); got != want {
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
	// Plain rows 22: idx 10 bottom = 242, listH = 184, scroll = -58.
	w := &Window{}
	cfg.list = selectListGeomFor(cfg, &ThemeDark)
	selectScrollTo(cfg, "sel-items", 10, w)
	got, _ := w.scrollY().Get("sel-items")
	if want := float32(-58); got != want {
		t.Errorf("scrollY = %v, want %v", got, want)
	}
}

// Keyboard scroll adds up row heights. Each one must be the height of
// the row the dropdown lays out, borders included, with and without an
// option icon.
func TestSelectScrollRowHeightsMatchArrangedRows(t *testing.T) {
	w := &Window{windowWidth: 800, windowHeight: 600}
	w.textMeasurer = &stubTextMeasurer{charWidth: 8, fontHeight: 16}
	w.SetSvgParser(&mockSvgParser{width: 40, height: 40})
	if w.Theme().containerStyle.SizeBorder == 0 {
		t.Fatal("test needs a bordered theme")
	}
	cfg := &SelectCfg{
		TextStyle: defaultTextStyle,
		Options: []SelectOption{
			{Label: "tall", Value: "tall", Icon: IconCfg{SvgData: testIconSvg, Size: 40}},
			{Label: "glyph", Value: "glyph", Icon: IconCfg{Glyph: IconCheck}},
			{Label: "plain", Value: "plain"},
		},
	}
	theme := w.Theme()
	cfg.list = selectListGeomFor(cfg, &theme)
	rows := newSelectRowHeights(cfg, w)
	for i, opt := range cfg.Options {
		layers := arrangedIn(t, w, selectOptionView(cfg, "s", opt, i, false, 0))
		got := layers[0].Children[0].Shape.Height
		if want := rows.at(i); got != want {
			t.Errorf("row %d (%s) height = %v, scroll uses %v",
				i, opt.Label, got, want)
		}
	}
}

// Keyboard scroll reads the rows the dropdown laid out. The row it moves
// to ends at the bottom of the dropdown's inner area, also when a Themed
// subtree draws the rows without the window theme's border and when
// section headings are taller than options.
func TestSelectScrollToUsesArrangedRows(t *testing.T) {
	opts := []SelectOption{NewSelectSubheading("Group")}
	for i := range 40 {
		v := "o" + strconv.Itoa(i)
		opts = append(opts, SelectOption{Label: v, Value: v})
		if i%10 == 9 {
			opts = append(opts, NewSelectSubheading("Group "+v))
		}
	}
	build := func(view View) func(*Window) View {
		return func(*Window) View {
			return Column(ContainerCfg{
				Sizing:     FillFill,
				SizeBorder: NoBorder,
				Content:    []View{view},
			})
		}
	}
	sel := func() View {
		return Select(SelectCfg{ID: "s", Options: opts, OnSelect: func([]string, EventCtx) {}})
	}
	cases := []struct {
		name string
		view View
	}{
		{"window theme", sel()},
		{"borderless Themed", Themed(ThemeDark.WithChanges(func(c *ThemeCfg) { c.SizeBorder = 0 }),
			func(*Window) View { return sel() })},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := NewTestWindow(t, WindowCfg{})
			if w.Theme().containerStyle.SizeBorder == 0 {
				t.Fatal("test needs a bordered window theme")
			}
			w.TestRender(build(tc.view))
			w.SetFocus("s")
			StateMap[string, bool](w, nsSelect, capModerate).Set("s", true)
			w.TestRender(nil)
			const idx = 30
			scrollID := ScopeID("s", "dropdown")
			// The text style the key handler sees after defaults, so the
			// estimate the fix replaces is a fair one.
			cfg := &SelectCfg{
				Options:   opts,
				TextStyle: w.Theme().selectStyle.textStyleNormal,
			}
			selectScrollTo(cfg, scrollID, idx, w)
			root := w.TestRender(nil)
			dd, ok := root.findByID(scrollID)
			if !ok || idx >= len(dd.Children) {
				t.Fatal("dropdown or row missing")
			}
			s := dd.Shape
			innerBottom := s.Y + s.Height - s.Padding.Bottom - s.SizeBorder
			row := dd.Children[idx].Shape
			got := row.Y + row.Height
			if !f32IsFinite(got) || !f32IsFinite(innerBottom) {
				t.Fatalf("row %d bottom = %v, inner bottom = %v: not finite",
					idx, got, innerBottom)
			}
			// Float sums of row heights round in the last digits.
			if f32Abs(got-innerBottom) > 0.01 {
				t.Errorf("row %d bottom = %v, dropdown inner bottom = %v",
					idx, got, innerBottom)
			}
		})
	}
}
