package gui

import (
	"math"
	"testing"
)

func TestCheckboxIDPassthrough(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(
		Checkbox(CheckboxCfg{ID: "tg1", OnClick: noop}), w)
	if layout.Shape.ID != "tg1" {
		t.Errorf("ID: got %s", layout.Shape.ID)
	}
}

func TestCheckboxAliasRole(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(
		Checkbox(CheckboxCfg{ID: "cb1", OnClick: noop}), w)
	if layout.Shape.A11YRole != AccessRoleCheckbox {
		t.Errorf("a11y role: got %d", layout.Shape.A11YRole)
	}
}

func TestCheckboxSelectedTextContent(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(Checkbox(CheckboxCfg{
		ID:           "toggle_test_test_toggle_selected_text_content",
		OnClick:      noop,
		Selected:     true,
		TextSelect:   "YES",
		TextUnselect: "NO",
	}), w)
	if len(layout.Children) == 0 {
		t.Fatal("expected children")
	}
	box := layout.Children[0]
	if len(box.Children) == 0 {
		t.Fatal("expected text in box")
	}
	tc := box.Children[0].Shape.TC
	if tc == nil || tc.Text != "YES" {
		got := ""
		if tc != nil {
			got = tc.Text
		}
		t.Errorf("text: got %q, want YES", got)
	}
}

func TestCheckboxUnselectedTextContent(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(Checkbox(CheckboxCfg{
		ID:           "toggle_test_test_toggle_unselected_text_content",
		OnClick:      noop,
		Selected:     false,
		TextSelect:   "YES",
		TextUnselect: "NO",
	}), w)
	box := layout.Children[0]
	tc := box.Children[0].Shape.TC
	if tc == nil || tc.Text != "NO" {
		got := ""
		if tc != nil {
			got = tc.Text
		}
		t.Errorf("text: got %q, want NO", got)
	}
}

func TestCheckboxDisabledFlag(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(
		Checkbox(CheckboxCfg{ID: "toggle_test_test_toggle_disabled_flag", OnClick: noop, Disabled: true}), w)
	if !layout.Shape.Disabled {
		t.Error("expected disabled")
	}
}

func TestCheckboxLabelAddsChild(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(
		Checkbox(CheckboxCfg{ID: "toggle_test_test_toggle_label_adds_child", OnClick: noop, Label: "Accept"}), w)
	if len(layout.Children) < 2 {
		t.Errorf("expected >= 2 children, got %d",
			len(layout.Children))
	}
}

// The check box must be a fixed square; a Fit-sized box collapses to
// the width of the check glyph and renders as a tall rectangle.
func TestCheckboxBoxIsSquare(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(Checkbox(CheckboxCfg{
		ID: "cb-sq", OnClick: noop, Size: Some[float32](24),
	}), w)
	if len(layout.Children) == 0 {
		t.Fatal("expected children")
	}
	box := layout.Children[0].Shape
	if box.Width != 24 || box.Height != 24 {
		t.Errorf("box size: got %vx%v, want 24x24", box.Width, box.Height)
	}
	if box.Sizing != FixedFixed {
		t.Errorf("box sizing: got %v, want FixedFixed", box.Sizing)
	}
}

// A NaN, infinite or negative Size must fall back to the theme default
// instead of poisoning arrange with a bad rect.
func TestCheckboxBadSizeFallsBackToDefault(t *testing.T) {
	sizes := map[string]float32{
		"nan":      float32(math.NaN()),
		"inf":      float32(math.Inf(1)),
		"negative": -4,
	}
	for name, size := range sizes {
		w := newTestWindow()
		layout := generateViewLayout(Checkbox(CheckboxCfg{
			ID: "cb-bad-size-" + name, OnClick: noop, Size: Some(size),
		}), w)
		if len(layout.Children) == 0 {
			t.Fatalf("%s: expected children", name)
		}
		box := layout.Children[0].Shape
		want := defaultToggleStyle.Size
		if box.Width != want || box.Height != want {
			t.Errorf("%s: box size = %vx%v, want default %v", name, box.Width, box.Height, want)
		}
	}
}
