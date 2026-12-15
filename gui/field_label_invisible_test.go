package gui

import (
	"strings"
	"testing"
	"time"
)

// TestInvisibleLabelledFieldDrawsNoLabel checks that every field that takes both
// Invisible and Label hides the label too. The label wrap in labelledField does
// not read Invisible, so each factory must return the invisible singleton before
// it wraps. Before the fix, the field was hidden but its label still drew above
// an empty slot (#1549).
func TestInvisibleLabelledFieldDrawsNoLabel(t *testing.T) {
	const label = "Hidden label"
	day := time.Date(2025, 3, 15, 0, 0, 0, 0, time.Local)
	cases := []struct {
		name string
		view View
	}{
		{"Input", Input(InputCfg{ID: "in", Label: label, Invisible: true})},
		{"NumericInput", NumericInput(NumericInputCfg{
			ID: "num", Label: label, Invisible: true})},
		{"NumericInputButtons", NumericInput(NumericInputCfg{
			ID: "numb", Label: label, Invisible: true,
			StepCfg: NumericStepCfg{ShowButtons: true}})},
		{"Slider", Slider(SliderCfg{ID: "sl", Label: label, Invisible: true})},
		{"SliderLook", Slider(SliderCfg{
			ID: "sll", Label: label, Invisible: true,
			Look: func(SliderLookState) SliderParts { return SliderParts{} }})},
		{"DatePicker", DatePicker(DatePickerCfg{
			ID: "dp", Label: label, Invisible: true,
			Dates: []time.Time{day}})},
		{"InputDate", InputDate(InputDateCfg{
			ID: "idt", Label: label, Invisible: true, Date: day})},
		{"Select", Select(SelectCfg{ID: "sel", Label: label, Invisible: true})},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newTestWindow()
			layout := generateViewLayout(tc.view, w)
			if layoutContainsText(&layout, label) {
				t.Errorf("invisible %s still draws its label", tc.name)
			}
			// The invisible singleton is disabled and overdraw, so it
			// takes no focus and no space (invisibleContainerView).
			if !layout.Shape.Disabled || !layout.Shape.OverDraw {
				t.Errorf("invisible %s is not the invisible placeholder",
					tc.name)
			}
		})
	}
}

// TestInvisibleFieldKeepsAutoIDCount checks that a hidden field with no ID still
// takes its auto-ID count. If the Invisible return ran before the auto-ID branch,
// hiding the first field would renumber the next one from ~kind1 to ~kind0, and
// its saved text, caret and focus would move to another field (#1549 review).
func TestInvisibleFieldKeepsAutoIDCount(t *testing.T) {
	day := time.Date(2025, 3, 15, 0, 0, 0, 0, time.Local)
	cases := []struct {
		kind  string
		build func(invisible bool) View
	}{
		{"input", func(inv bool) View { return Input(InputCfg{Invisible: inv}) }},
		{"numericinput", func(inv bool) View {
			return NumericInput(NumericInputCfg{Invisible: inv})
		}},
		{"slider", func(inv bool) View { return Slider(SliderCfg{Invisible: inv}) }},
		{"datepicker", func(inv bool) View {
			return DatePicker(DatePickerCfg{Invisible: inv, Dates: []time.Time{day}})
		}},
		{"inputdate", func(inv bool) View {
			return InputDate(InputDateCfg{Invisible: inv, Date: day})
		}},
		{"select", func(inv bool) View { return Select(SelectCfg{Invisible: inv}) }},
	}
	for _, tc := range cases {
		t.Run(tc.kind, func(t *testing.T) {
			w := NewTestWindow(t, WindowCfg{})
			w.TestRender(func(*Window) View {
				return Column(ContainerCfg{
					Sizing:  FillFill,
					Content: []View{tc.build(true), tc.build(false)},
				})
			})
			// Only the visible second field stamps IDs. Every one of
			// them must carry the second count, never the first.
			want, lost := "~"+tc.kind+"1", "~"+tc.kind+"0"
			found := false
			for _, id := range w.EffectiveIDs() {
				if strings.Contains(id, lost) {
					t.Errorf("visible %s renumbered to %q", tc.kind, id)
				}
				if strings.Contains(id, want) {
					found = true
				}
			}
			if !found {
				t.Errorf("no ID with %q in %v", want, w.EffectiveIDs())
			}
		})
	}
}

// TestInvisibleContainerKeepsAutoIDCount checks the same rule for an ID-less
// scroll or overflow container: a hidden one still takes its count, so the next
// one keeps its ID and with it its scroll offset or overflow state.
func TestInvisibleContainerKeepsAutoIDCount(t *testing.T) {
	cases := []struct {
		kind string
		cfg  ContainerCfg
	}{
		{"scroll", ContainerCfg{Scrollable: true}},
		{"overflow", ContainerCfg{Overflow: true}},
	}
	for _, tc := range cases {
		t.Run(tc.kind, func(t *testing.T) {
			hidden := tc.cfg
			hidden.Invisible = true
			w := NewTestWindow(t, WindowCfg{})
			w.TestRender(func(*Window) View {
				return Column(ContainerCfg{
					Sizing:  FillFill,
					Content: []View{Column(hidden), Column(tc.cfg)},
				})
			})
			want := "~" + tc.kind + "1"
			for _, id := range w.EffectiveIDs() {
				if strings.Contains(id, "~"+tc.kind+"0") {
					t.Errorf("visible container renumbered to %q", id)
				}
			}
			found := false
			for _, id := range w.EffectiveIDs() {
				found = found || strings.Contains(id, want)
			}
			if !found {
				t.Errorf("no ID with %q in %v", want, w.EffectiveIDs())
			}
		})
	}
}
