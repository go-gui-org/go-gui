package gui

import "testing"

// Issue #1520: in a list of rows with icons, every label starts at the
// same x. The icon column takes the width of the widest icon, and a row
// with no icon keeps that column empty.
//
// The stub measurer gives a width per byte, so glyphs of different
// lengths stand in for icon glyphs of different advance widths.
var iconColumnGlyphs = [...]string{"a", "bbb", "cc"}

// iconColumnWindow is a window whose measurer gives each glyph above a
// different width.
func iconColumnWindow() *Window {
	w := &Window{windowWidth: 800, windowHeight: 600}
	w.textMeasurer = &stubTextMeasurer{charWidth: 8, fontHeight: 16}
	return w
}

// labelXs finds the shape of each label in layers and returns its X.
// It fails the test when a label is missing or found twice.
func labelXs(t *testing.T, layers []Layout, labels []string) []float32 {
	t.Helper()
	xs := make([]float32, len(labels))
	for i, label := range labels {
		var found []*Shape
		for j := range layers {
			found = shapesWhere(&layers[j], func(s *Shape) bool {
				return s.TC != nil && s.TC.Text == label
			}, found)
		}
		if len(found) != 1 {
			t.Fatalf("found %d shapes for label %q, want 1", len(found), label)
		}
		xs[i] = found[0].X
	}
	return xs
}

// assertSameX fails the test when the labels do not all start at the
// same x.
func assertSameX(t *testing.T, labels []string, xs []float32) {
	t.Helper()
	for i := range xs {
		if xs[i] != xs[0] {
			t.Errorf("label %q X = %v, want %v (the X of %q)",
				labels[i], xs[i], xs[0], labels[0])
		}
	}
}

func TestCommandPaletteIconLabelsLineUp(t *testing.T) {
	w := iconColumnWindow()
	CommandPaletteShow("pal", w)
	labels := []string{"New File", "Open File", "Save", "Plain"}
	items := []CommandPaletteItem{
		{ID: "new", Label: labels[0], Icon: iconColumnGlyphs[0]},
		{ID: "open", Label: labels[1], Icon: iconColumnGlyphs[1]},
		{ID: "save", Label: labels[2], Icon: iconColumnGlyphs[2]},
		{ID: "plain", Label: labels[3]},
	}
	layers := arrangedIn(t, w, CommandPalette(CommandPaletteCfg{
		ID:    "pal",
		Items: items,
	}))
	assertSameX(t, labels, labelXs(t, layers, labels))
}

func TestComboboxIconLabelsLineUp(t *testing.T) {
	w := iconColumnWindow()
	comboboxOpen("cb", "", w)
	labels := []string{"one", "two", "three", "plain"}
	options := []SelectOption{
		{Label: labels[0], Value: "1", Icon: IconCfg{Glyph: iconColumnGlyphs[0]}},
		{Label: labels[1], Value: "2", Icon: IconCfg{Glyph: iconColumnGlyphs[1]}},
		{Label: labels[2], Value: "3", Icon: IconCfg{Glyph: iconColumnGlyphs[2]}},
		{Label: labels[3], Value: "4"},
	}
	layers := arrangedIn(t, w, Combobox(ComboboxCfg{
		ID:       "cb",
		Options:  options,
		OnSelect: func(string, EventCtx) {},
	}))
	assertSameX(t, labels, labelXs(t, layers, labels))
}

// The dropdown width floor counts the icon column on every row, so the
// widest label in a row with a narrow icon, or with none, still fits.
func TestComboboxWidestLabelCountsIconColumn(t *testing.T) {
	w := iconColumnWindow()
	items := comboboxCoreItems(nil, nil, []SelectOption{
		{Label: "x", Value: "1", Icon: IconCfg{Glyph: "wide-icon"}},
		{Label: "a much longer label", Value: "2"},
	})
	style := DefaultTextStyle
	column := iconSlotWidth(IconCfg{Glyph: "wide-icon"}, textIconStyle(style), w)
	want := w.TextWidth("a much longer label", style) + column +
		defaultContainerStyle.Spacing
	if got := comboboxWidestLabel(items, style, w); got != want {
		t.Errorf("widest = %v, want %v (label + icon column + gap)", got, want)
	}
}

func TestSelectIconLabelsLineUp(t *testing.T) {
	w := iconColumnWindow()
	StateMap[string, bool](w, nsSelect, capModerate).Set("sel", true)
	labels := []string{"one", "two", "three", "plain"}
	options := []SelectOption{
		{Label: labels[0], Value: "1", Icon: IconCfg{Glyph: iconColumnGlyphs[0]}},
		{Label: labels[1], Value: "2", Icon: IconCfg{Glyph: iconColumnGlyphs[1]}},
		{Label: labels[2], Value: "3", Icon: IconCfg{Glyph: iconColumnGlyphs[2]}},
		{Label: labels[3], Value: "4"},
	}
	layers := arrangedIn(t, w, Select(SelectCfg{
		ID:       "sel",
		Options:  options,
		OnSelect: func([]string, EventCtx) {},
	}))
	assertSameX(t, labels, labelXs(t, layers, labels))
}

// A list with no icons reserves no icon column.
func TestListCoreIconColumnNoIcons(t *testing.T) {
	items := []listCoreItem{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}
	if got := listCoreIconColumn(items, DefaultTextStyle, iconColumnWindow()); got != 0 {
		t.Errorf("column = %v, want 0", got)
	}
}

// A subheading draws no icon, so its icon is not measured: the column
// takes the widest icon of the real rows.
func TestListCoreIconColumnSkipsSubheadings(t *testing.T) {
	w := iconColumnWindow()
	items := []listCoreItem{
		{ID: "a", Label: "A", Icon: IconCfg{Glyph: "a"}},
		{ID: "h", Label: "H", Icon: IconCfg{Glyph: "a much wider glyph"}, isSubheading: true},
		{ID: "b", Label: "B", Icon: IconCfg{Glyph: "bbb"}},
	}
	want := iconSlotWidth(IconCfg{Glyph: "bbb"}, textIconStyle(DefaultTextStyle), w)
	if got := listCoreIconColumn(items, DefaultTextStyle, w); got != want {
		t.Errorf("column = %v, want %v (widest non-subheading icon)", got, want)
	}
}

// A section heading draws no icon, so it is not measured.
func TestSelectIconColumnSkipsSubheadings(t *testing.T) {
	w := iconColumnWindow()
	head := NewSelectSubheading("Group")
	head.Icon = IconCfg{Glyph: "a much wider glyph"}
	cfg := &SelectCfg{
		TextStyle: DefaultTextStyle,
		Options: []SelectOption{
			{Label: "a", Value: "1", Icon: IconCfg{Glyph: "a"}},
			head,
			{Label: "b", Value: "2", Icon: IconCfg{Glyph: "bbb"}},
		},
	}
	want := iconSlotWidth(IconCfg{Glyph: "bbb"}, textIconStyle(DefaultTextStyle), w)
	if got := selectIconColumn(cfg, w); got != want {
		t.Errorf("column = %v, want %v (widest non-heading icon)", got, want)
	}
}

// The column measures all items, not only the ones passing the query: a
// palette first rendered while a query excludes the widest-icon row
// still lines its labels up with a never-queried palette.
func TestCommandPaletteIconColumnIgnoresQueryFilter(t *testing.T) {
	w := iconColumnWindow()
	items := []CommandPaletteItem{
		{ID: "1", Label: "aXc", Icon: "a"},
		{ID: "2", Label: "aZb", Icon: "bbb"},
		{ID: "3", Label: "aYc", Icon: "cc"},
	}
	mkView := func(id string) View {
		return CommandPalette(CommandPaletteCfg{ID: id, Items: items})
	}
	labels := []string{"aXc", "aYc"}
	CommandPaletteShow("p1", w)
	ref := labelXs(t, arrangedIn(t, w, mkView("p1")), labels)
	CommandPaletteShow("p2", w)
	StateMap[string, string](w, nsCmdPaletteQuery, capModerate).Set("p2", "ac")
	got := labelXs(t, arrangedIn(t, w, mkView("p2")), labels)
	assertSameX(t, labels, got)
	for i := range got {
		if got[i] != ref[i] {
			t.Errorf("label %q x = %v under query, want %v (unfiltered palette)",
				labels[i], got[i], ref[i])
		}
	}
}

// The combobox column likewise measures all options, not only the ones
// passing the query.
func TestComboboxIconColumnIgnoresQueryFilter(t *testing.T) {
	w := iconColumnWindow()
	options := []SelectOption{
		{Label: "aXc", Value: "1", Icon: IconCfg{Glyph: "a"}},
		{Label: "aZb", Value: "2", Icon: IconCfg{Glyph: "bbb"}},
		{Label: "aYc", Value: "3", Icon: IconCfg{Glyph: "cc"}},
	}
	mkView := func(id string) View {
		return Combobox(ComboboxCfg{
			ID:       id,
			Options:  options,
			OnSelect: func(string, EventCtx) {},
		})
	}
	labels := []string{"aXc", "aYc"}
	comboboxOpen("cb1", "cb1", w)
	ref := labelXs(t, arrangedIn(t, w, mkView("cb1")), labels)
	comboboxOpen("cb2", "cb2", w)
	StateMap[string, string](w, nsComboboxQuery, capModerate).Set("cb2", "ac")
	got := labelXs(t, arrangedIn(t, w, mkView("cb2")), labels)
	assertSameX(t, labels, got)
	for i := range got {
		if got[i] != ref[i] {
			t.Errorf("label %q x = %v under query, want %v (unfiltered control)",
				labels[i], got[i], ref[i])
		}
	}
}
