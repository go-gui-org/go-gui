package gui

import (
	"slices"
	"strings"
	"testing"
)

// buildRadioGroupTitled records RadioButtonGroup before and after it
// became a wrapper over the ToggleGroup builder (#1483): the golden
// must not move.
func buildRadioGroupTitled(_ *Window) View {
	return RadioButtonGroupColumn(RadioButtonGroupCfg{
		ID:       "rg",
		Title:    "Size",
		Value:    "m",
		Items:    []string{"s", "m", "l"},
		OnSelect: func(string, EventCtx) {},
	})
}

// buildToggleGroupButtons is a single-select toolbar group: icon-only
// options, the middle one selected, the last one disabled.
func buildToggleGroupButtons(_ *Window) View {
	return ToggleGroupRow(ToggleGroupCfg{
		ID:      "align",
		Kind:    ToggleGroupButton,
		Variant: ButtonGhost,
		Value:   "center",
		Options: []ToggleOption{
			{Value: "left", Icon: IconCfg{Glyph: IconAlignLeft},
				A11YCfg: A11YCfg{A11YLabel: "Left"}},
			{Value: "center", Icon: IconCfg{Glyph: IconAlignCenter},
				A11YCfg: A11YCfg{A11YLabel: "Center"}},
			{Value: "right", Icon: IconCfg{Glyph: IconAlignRight},
				A11YCfg: A11YCfg{A11YLabel: "Right"}, Disabled: true},
		},
		OnSelect: func(string, EventCtx) {},
	})
}

// buildToggleGroupCheckboxes is a titled multi-select checkbox group.
func buildToggleGroupCheckboxes(_ *Window) View {
	return ToggleGroupColumn(ToggleGroupCfg{
		ID:       "days",
		Title:    "Days",
		Kind:     ToggleGroupCheckbox,
		Multiple: true,
		Values:   []string{"mon", "wed"},
		Items:    []string{"mon", "tue", "wed"},
		OnSelect: func(string, EventCtx) {},
	})
}

func toggleGroupLayout(t *testing.T, cfg ToggleGroupCfg) (Layout, *Window) {
	t.Helper()
	w := newTestWindow()
	if cfg.ID == "" {
		cfg.ID = "tg"
	}
	return generateViewLayout(ToggleGroupRow(cfg), w), w
}

// The group role follows the kind: radios say "pick one", the other
// kinds are a plain group whose controls report their own state.
func TestToggleGroupRolePerKind(t *testing.T) {
	cases := []struct {
		kind      ToggleGroupKind
		group     AccessRole
		option    AccessRole
		checkedAs AccessState
	}{
		{ToggleGroupRadio, AccessRoleRadioGroup, AccessRoleRadioButton, AccessStateSelected},
		{ToggleGroupCheckbox, AccessRoleGroup, AccessRoleCheckbox, AccessStateChecked},
		{ToggleGroupSwitch, AccessRoleGroup, AccessRoleSwitchToggle, AccessStateChecked},
		{ToggleGroupButton, AccessRoleGroup, AccessRoleToggleButton, AccessStateChecked},
	}
	for _, tc := range cases {
		l, _ := toggleGroupLayout(t, ToggleGroupCfg{
			Kind: tc.kind, Value: "b", Items: []string{"a", "b"}})
		if l.Shape.A11YRole != tc.group {
			t.Errorf("kind %d: group role = %v, want %v",
				tc.kind, l.Shape.A11YRole, tc.group)
		}
		if len(l.Children) != 2 {
			t.Fatalf("kind %d: children = %d, want 2", tc.kind, len(l.Children))
		}
		for i, c := range l.Children {
			if c.Shape.A11YRole != tc.option {
				t.Errorf("kind %d opt %d: role = %v, want %v",
					tc.kind, i, c.Shape.A11YRole, tc.option)
			}
			on := c.Shape.A11YState&tc.checkedAs != 0
			if on != (i == 1) {
				t.Errorf("kind %d opt %d: checked = %v, want %v",
					tc.kind, i, on, i == 1)
			}
			if want := ScopeIDN("tg", "opt", i); c.Shape.ID != want {
				t.Errorf("kind %d opt %d: ID = %q, want %q",
					tc.kind, i, c.Shape.ID, want)
			}
		}
	}
}

// Multiple reads Values. A radio group stays single-select: two
// selected radios in one group break the radio role's contract.
func TestToggleGroupMultipleReadsValues(t *testing.T) {
	checked := func(l Layout) []int {
		var on []int
		for i, c := range l.Children {
			if c.Shape.A11YState&(AccessStateChecked|AccessStateSelected) != 0 {
				on = append(on, i)
			}
		}
		return on
	}
	cfg := ToggleGroupCfg{
		Kind: ToggleGroupCheckbox, Multiple: true,
		Value: "a", Values: []string{"b", "c"}, Items: []string{"a", "b", "c"},
	}
	l, _ := toggleGroupLayout(t, cfg)
	if got := checked(l); !slices.Equal(got, []int{1, 2}) {
		t.Errorf("checkbox multiple: checked = %v, want [1 2]", got)
	}
	cfg.Kind = ToggleGroupRadio
	l, _ = toggleGroupLayout(t, cfg)
	if got := checked(l); !slices.Equal(got, []int{0}) {
		t.Errorf("radio ignores Multiple: checked = %v, want [0]", got)
	}
}

// OnSelect gets the clicked option's value, for single and multiple
// selection alike: the app owns the set.
func TestToggleGroupOnSelectGetsClickedValue(t *testing.T) {
	for _, kind := range []ToggleGroupKind{ToggleGroupRadio,
		ToggleGroupCheckbox, ToggleGroupSwitch, ToggleGroupButton} {
		var got string
		l, w := toggleGroupLayout(t, ToggleGroupCfg{
			Kind: kind, Multiple: true, Items: []string{"a", "b"},
			OnSelect: func(v string, _ EventCtx) { got = v },
		})
		second := &l.Children[1]
		if !second.Shape.hasEvents() || second.Shape.events.OnClick == nil {
			t.Fatalf("kind %d: option has no OnClick", kind)
		}
		second.Shape.events.OnClick(EventCtx{second, &Event{}, w})
		if got != "b" {
			t.Errorf("kind %d: OnSelect value = %q, want b", kind, got)
		}
	}
}

// A nil OnSelect does not panic on click.
func TestToggleGroupNilOnSelect(t *testing.T) {
	l, w := toggleGroupLayout(t, ToggleGroupCfg{Items: []string{"a"}})
	first := &l.Children[0]
	first.Shape.events.OnClick(EventCtx{first, &Event{}, w})
}

// ToggleOption.Disabled disables that option only; the group's
// Disabled disables all of them.
func TestToggleGroupOptionDisabled(t *testing.T) {
	l, _ := toggleGroupLayout(t, ToggleGroupCfg{
		Kind: ToggleGroupButton,
		Options: []ToggleOption{
			{Label: "A", Value: "a"},
			{Label: "B", Value: "b", Disabled: true},
		},
	})
	if l.Children[0].Shape.Disabled || !l.Children[1].Shape.Disabled {
		t.Errorf("disabled = [%v %v], want [false true]",
			l.Children[0].Shape.Disabled, l.Children[1].Shape.Disabled)
	}
	l, _ = toggleGroupLayout(t, ToggleGroupCfg{
		Disabled: true, Items: []string{"a", "b"}})
	for i, c := range l.Children {
		if !c.Shape.Disabled {
			t.Errorf("group Disabled: option %d enabled", i)
		}
	}
}

// Layout receives one view per option, in order, and its result sits
// inside the group box, which keeps the ID scope and the role.
func TestToggleGroupLayoutHook(t *testing.T) {
	var n int
	l, _ := toggleGroupLayout(t, ToggleGroupCfg{
		Items: []string{"a", "b", "c"},
		Layout: func(opts []View) View {
			n = len(opts)
			return Column(ContainerCfg{SizeBorder: NoBorder, Content: opts})
		},
	})
	if n != 3 {
		t.Fatalf("Layout got %d views, want 3", n)
	}
	if l.Shape.A11YRole != AccessRoleRadioGroup {
		t.Errorf("group role = %v, want radio group", l.Shape.A11YRole)
	}
	if len(l.Children) != 1 || len(l.Children[0].Children) != 3 {
		t.Fatalf("want one wrapper holding 3 options, got %d children",
			len(l.Children))
	}
	if got, want := l.Children[0].Children[2].Shape.ID,
		ScopeIDN("tg", "opt", 2); got != want {
		t.Errorf("option ID = %q, want %q", got, want)
	}
}

// Toggle buttons read as one toolbar, so they take the Small gap; the
// other kinds are sibling controls and take Medium (issue #344).
func TestToggleGroupDefaultSpacing(t *testing.T) {
	cfg := ToggleGroupCfg{}
	applyToggleGroupDefaults(&cfg)
	if cfg.Spacing != SpacingMedium {
		t.Errorf("radio spacing = %+v, want SpacingMedium", cfg.Spacing)
	}
	cfg = ToggleGroupCfg{Kind: ToggleGroupButton}
	applyToggleGroupDefaults(&cfg)
	if cfg.Spacing != SpacingSmall {
		t.Errorf("button spacing = %+v, want SpacingSmall", cfg.Spacing)
	}
}

// An ID-less group takes a "togglegroup" leaf, so it does not move the
// generated IDs of radio groups beside it.
func TestToggleGroupAutoIDKind(t *testing.T) {
	l := generateViewLayout(ToggleGroupRow(ToggleGroupCfg{
		Items: []string{"a"}}), newTestWindow())
	if got := l.Children[0].Shape.ID; !strings.HasPrefix(got, "~togglegroup0") {
		t.Errorf("option ID = %q, want it scoped by ~togglegroup0", got)
	}
}

// Icons reach ToggleGroupButton options.
func TestToggleGroupButtonIcon(t *testing.T) {
	l, _ := toggleGroupLayout(t, ToggleGroupCfg{
		Kind: ToggleGroupButton,
		Options: []ToggleOption{{Value: "b", Icon: IconCfg{Glyph: IconBold},
			A11YCfg: A11YCfg{A11YLabel: "Bold"}}},
	})
	var found bool
	var walk func(*Layout)
	walk = func(n *Layout) {
		if n.Shape.TC != nil && n.Shape.TC.Text == IconBold {
			found = true
		}
		for i := range n.Children {
			walk(&n.Children[i])
		}
	}
	walk(&l)
	if !found {
		t.Error("icon glyph not drawn in the toggle button option")
	}
}

// Every kind renders with no debug findings.
func TestToggleGroupNoFindings(t *testing.T) {
	for _, kind := range []ToggleGroupKind{ToggleGroupRadio,
		ToggleGroupCheckbox, ToggleGroupSwitch, ToggleGroupButton} {
		w := NewTestWindow(t, WindowCfg{})
		w.TestRender(func(_ *Window) View {
			return Column(ContainerCfg{Sizing: FillFill, Content: []View{
				ToggleGroupRow(ToggleGroupCfg{Kind: kind, Title: "T",
					Items: []string{"a", "b"}, OnSelect: func(string, EventCtx) {}}),
				ToggleGroupColumn(ToggleGroupCfg{Kind: kind,
					Items: []string{"a", "b"}, OnSelect: func(string, EventCtx) {}}),
			}})
		})
		if f := w.TestFindings(DebugAll); len(f) > 0 {
			t.Errorf("kind %d: findings %v", kind, f)
		}
	}
}

// The group's own ID reaches its container, so FindByID and ResolveID
// find the group (PR #1487 review). Under a parent scope the group
// answers with the joined ID, and the option IDs, built from that
// resolved ID, do not take the scope a second time.
func TestToggleGroupContainerCarriesID(t *testing.T) {
	cases := []struct {
		name  string
		group View
	}{
		{"toggle", ToggleGroupRow(ToggleGroupCfg{ID: "tg", Items: []string{"a"}})},
		{"radio", RadioButtonGroupRow(RadioButtonGroupCfg{ID: "tg", Items: []string{"a"}})},
	}
	for _, tc := range cases {
		w := newTestWindow()
		l := generateViewLayout(Column(ContainerCfg{
			ID: "panel", Content: []View{tc.group}}), w)
		w.layout = l
		if got := w.ResolveID("tg"); len(got) != 1 || got[0] != "panel:tg" {
			t.Errorf("%s: ResolveID(tg) = %v, want [panel:tg]", tc.name, got)
		}
		groupShape := l.Children[0].Shape
		if got := groupShape.idKey(); got != "panel:tg" {
			t.Errorf("%s: group key = %q, want panel:tg", tc.name, got)
		}
		if got := l.Children[0].Children[0].Shape.idKey(); got != "panel:tg:opt:0" {
			t.Errorf("%s: option key = %q, want panel:tg:opt:0", tc.name, got)
		}
		if dups := w.TestDuplicateIDs(); len(dups) != 0 {
			t.Errorf("%s: duplicate IDs %v", tc.name, dups)
		}
	}
}
