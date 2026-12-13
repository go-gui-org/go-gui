package gui

import "testing"

// Tests for Listbox rows routed through ColorSet.pick (#744).

// The selected row paints Colors.Selected, which the theme sets to
// the subtle wash, never the full accent slab (visual-refresh §4.3).
// A caller-set Colors.Selected wins over the theme. A caller-set
// ColorSelect keeps its old meaning: it becomes the selected fill
// when Colors.Selected is unset.
func TestListboxSelectedDefaults(t *testing.T) {
	cfg := ListboxCfg{ID: "lb-sel-def"}
	applyListboxDefaults(&cfg)
	if !cfg.Colors.Selected.IsSet() {
		t.Fatal("Colors.Selected unset after defaults, want the theme wash")
	}
	if cfg.Colors.Selected != defaultListboxStyle.Colors.Selected {
		t.Errorf("Colors.Selected = %v, want theme %v",
			cfg.Colors.Selected, defaultListboxStyle.Colors.Selected)
	}
	if cfg.Colors.Selected == cfg.Colors.Hover && cfg.Colors.Hover.IsSet() {
		t.Errorf("Colors.Selected = %v, the hover fill, want the subtle wash",
			cfg.Colors.Selected)
	}

	cfg = ListboxCfg{ID: "lb-sel-caller", Colors: ColorSet{Selected: Blue}}
	applyListboxDefaults(&cfg)
	if cfg.Colors.Selected != Blue {
		t.Errorf("caller Selected = %v, want %v", cfg.Colors.Selected, Blue)
	}

	cfg = ListboxCfg{ID: "lb-sel-alias", ColorSelect: Red}
	applyListboxDefaults(&cfg)
	if cfg.Colors.Selected != Red {
		t.Errorf("ColorSelect alias = %v, want %v", cfg.Colors.Selected, Red)
	}
}

// A selected row reacts to hover: the resting wash steps one OKLCH
// notch lighter under the pointer, the same as data grid rows. Before
// #744 the row kept its wash — OnHover only painted transparent rows,
// so selection never hovered.
func TestListboxSelectedRowHovers(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(Listbox(ListboxCfg{
		ID: "lb-sel-hover",
		Data: []ListboxOption{
			{ID: "a", Name: "Alpha"},
			{ID: "b", Name: "Beta"},
		},
		SelectedIDs: []string{"b"},
		OnSelect:    func([]string, EventCtx) {},
	}), w)
	rows := listboxRows(&layout)
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}
	row := &rows[1]
	resting := row.Shape.Color
	if row.Shape.events == nil || !row.Shape.events.hover.isSet() {
		t.Fatal("selected row has no hover style")
	}
	row.Shape.events.hover.apply(row.Shape, w)
	got := row.Shape.Color
	if got == resting {
		t.Fatalf("selected hovered fill = %v, the resting wash, want a lightness step",
			got)
	}
	if want := accentShift(resting, oklchRampDelta); got != want {
		t.Errorf("selected hovered fill = %v, want %v", got, want)
	}
}

// The reorderable path builds its rows through
// listboxReorderItemView, so it needs the same hover step as the
// plain row above.
func TestListboxReorderSelectedRowHovers(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(Listbox(ListboxCfg{
		ID:          "lb-reorder-sel-hover",
		Data:        listboxTestData(3),
		SelectedIDs: []string{"id-1"},
		Reorderable: true,
		OnSelect:    func([]string, EventCtx) {},
		OnReorder:   func(string, string, EventCtx) {},
	}), w)
	rows := listboxRows(&layout)
	if len(rows) != 3 {
		t.Fatalf("rows = %d, want 3", len(rows))
	}
	row := &rows[1]
	resting := row.Shape.Color
	if row.Shape.events == nil || !row.Shape.events.hover.isSet() {
		t.Fatal("selected reorder row has no hover style")
	}
	row.Shape.events.hover.apply(row.Shape, w)
	got := row.Shape.Color
	if got == resting {
		t.Fatalf("selected hovered fill = %v, the resting wash, want a lightness step",
			got)
	}
	if want := accentShift(resting, oklchRampDelta); got != want {
		t.Errorf("selected hovered fill = %v, want %v", got, want)
	}
}
