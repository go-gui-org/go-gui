package gui

// UX conformance: one row for each widget and behaviour rule in docs/ux/.
//
// A check returns "" when the widget obeys its rule, else what it does
// instead. uxKnownGaps names the rows that do not obey yet. The sweep fails
// when an unlisted row breaks its rule, and also when a listed row starts to
// obey, so the list can only get shorter.

import (
	"fmt"
	"reflect"
	"strconv"
	"testing"
)

// uxCase is one widget checked against one rule. name is
// "<rule>/<widget>"; the rule IDs are the ones in docs/ux/interaction.md.
type uxCase struct {
	name  string
	check func(t *testing.T) string
}

// uxKnownGaps maps a case name to the gap number in docs/ux/components.md.
// Remove the entry in the PR that fixes the widget. Never add one for new
// behaviour: a new widget must obey the rules.
var uxKnownGaps = map[string]string{
	"FOCUS-GROUP/radio_group":      "G1",
	"POPUP-OPEN/select_down":       "G2",
	"POPUP-OPEN/select_up":         "G2",
	"POPUP-TAB/select":             "G3",
	"POPUP-TAB/combobox":           "G3",
	"NAV-END/menubar":              "G4",
	"NAV-PAGE/select":              "G5",
	"NAV-PAGE/combobox":            "G5",
	"NAV-PAGE/tree":                "G5",
	"NAV-PAGE/slider":              "G5",
	"NAV-PAGE/table":               "G5",
	"NAV-PAGE/command_palette":     "G5",
	"TYPE-AHEAD/listbox":           "G6",
	"TYPE-AHEAD/tree":              "G6",
	"TYPE-AHEAD/menubar":           "G6",
	"RTL/tree":                     "G7",
	"RTL/slider":                   "G7",
	"RTL/menubar":                  "G7",
	"STATE-PRESSED/button":         "G8",
	"STATE-PRESSED/button_ghost":   "G8",
	"STATE-READONLY/input":         "G9",
	"STATE-INVALID/input":          "G10",
	"STATE-INVALID/input_required": "G10",
	"CURSOR/button":                "G11",
	"CURSOR/toggle":                "G11",
	"CURSOR/switch":                "G11",
	"CURSOR/radio":                 "G11",
	"CURSOR/slider":                "G11",
	"CURSOR/listbox_row":           "G11",
	"CURSOR/tree_row":              "G11",
}

func TestUXConformance(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range uxCases() {
		if seen[c.name] {
			t.Fatalf("duplicate case %s", c.name)
		}
		seen[c.name] = true
		t.Run(c.name, func(t *testing.T) {
			got := c.check(t)
			gap, known := uxKnownGaps[c.name]
			switch {
			case got != "" && !known:
				t.Error(got)
			case got == "" && known:
				t.Errorf("%s is fixed: remove it from uxKnownGaps", gap)
			case got != "":
				t.Logf("known gap %s: %s", gap, got)
			}
		})
	}
	// A renamed case must not leave a dead entry behind.
	for name := range uxKnownGaps {
		if !seen[name] {
			t.Errorf("uxKnownGaps names %q, which is not a case", name)
		}
	}
}

// --- fixtures ----------------------------------------------------------

// uxWindow renders build inside a filling root, above a second tab stop
// named "after" so a case can see where Tab goes.
func uxWindow(t *testing.T, dir TextDirection, build func(*Window) View) *Window {
	t.Helper()
	w := NewTestWindow(t, WindowCfg{State: new(int)})
	w.TestRender(func(w *Window) View {
		return Column(ContainerCfg{
			Sizing:     FillFill,
			SizeBorder: NoBorder,
			TextDir:    dir,
			Content: []View{
				build(w),
				Button(ButtonCfg{ID: "after", Label: "After",
					OnClick: func(EventCtx) {}}),
			},
		})
	})
	return w
}

// uxKey sends one key to id and fails the test if id cannot take it.
func uxKey(t *testing.T, w *Window, id string, key KeyCode) {
	t.Helper()
	if err := w.TestKey(id, key, ModNone); err != nil {
		t.Fatal(err)
	}
}

// uxItems is long enough that a page is many rows, not the whole list.
func uxItems() []string {
	items := make([]string, 40)
	for i := range items {
		items[i] = "item " + strconv.Itoa(i)
	}
	items[5] = "zebra"
	return items
}

func uxSelect(*Window) View {
	return Select(SelectCfg{ID: "sel", Items: uxItems(),
		OnSelect: func([]string, EventCtx) {}})
}

func uxCombobox(*Window) View {
	items := uxItems()
	opts := make([]SelectOption, len(items))
	for i, s := range items {
		opts[i] = NewSelectOption(s, s)
	}
	return Combobox(ComboboxCfg{ID: "cb", Options: opts,
		OnSelect: func(string, EventCtx) {}})
}

func uxListbox(*Window) View {
	items := uxItems()
	data := make([]ListboxOption, len(items))
	for i, s := range items {
		data[i] = NewListboxOption(s, s, s)
	}
	return Listbox(ListboxCfg{ID: "lb", Data: data, MaxHeight: 200,
		OnSelect: func([]string, EventCtx) {}})
}

func uxTree(*Window) View {
	items := uxItems()
	nodes := make([]TreeNodeCfg, len(items))
	for i, s := range items {
		nodes[i] = TreeNodeCfg{ID: s, Text: s}
	}
	// The first node has a child, for the expand arrows.
	nodes[0].Nodes = []TreeNodeCfg{{ID: "child", Text: "child"}}
	return Tree(TreeCfg{ID: "tr", Nodes: nodes, MaxHeight: 200,
		OnSelect: func(string, EventCtx) {}})
}

func uxMenubar(w *Window) View {
	return Menubar(w, MenubarCfg{ID: "mb", Items: []MenuItemCfg{
		MenuItemText("alpha", "Alpha"),
		MenuItemText("beta", "Beta"),
		MenuItemText("zulu", "Zulu"),
	}})
}

func uxSlider(got *float32) func(*Window) View {
	return func(*Window) View {
		return Slider(SliderCfg{ID: "sl", Value: 50, Max: 100,
			OnChange: func(v float32, _ EventCtx) { *got = v }})
	}
}

func uxTable(*Window) View {
	rows := [][]string{{"h"}}
	for _, s := range uxItems() {
		rows = append(rows, []string{s})
	}
	return Table(TableCfg{ID: "tb", Focusable: true, RawData: rows,
		MaxHeight: 200})
}

// --- rules -------------------------------------------------------------

// uxOpens checks that key opens a closed dropdown. ns holds the open flag.
func uxOpens(build func(*Window) View, id string,
	ns string, key KeyCode) func(*testing.T) string {
	return func(t *testing.T) string {
		w := uxWindow(t, TextDirAuto, build)
		uxKey(t, w, id, key)
		if !StateReadOr(w, ns, id, false) {
			return fmt.Sprintf("key %v does not open %s", key, id)
		}
		return ""
	}
}

// uxTabLeaves checks that Tab on an open dropdown closes it and moves on.
func uxTabLeaves(build func(*Window) View, id, ns string) func(*testing.T) string {
	return func(t *testing.T) string {
		w := uxWindow(t, TextDirAuto, build)
		uxKey(t, w, id, KeyEnter)
		if !StateReadOr(w, ns, id, false) {
			t.Fatalf("%s did not open", id)
		}
		focused, err := w.TestTab(TabForward)
		if err != nil {
			t.Fatal(err)
		}
		if StateReadOr(w, ns, id, false) {
			return "Tab leaves the popup open"
		}
		if focused != "after" {
			return "Tab closes the popup and keeps focus on " + focused
		}
		return ""
	}
}

// uxEscapeCloses checks that Escape closes a dropdown and focus stays.
func uxEscapeCloses(build func(*Window) View, id, ns string) func(*testing.T) string {
	return func(t *testing.T) string {
		w := uxWindow(t, TextDirAuto, build)
		uxKey(t, w, id, KeyEnter)
		if !StateReadOr(w, ns, id, false) {
			t.Fatalf("%s did not open", id)
		}
		uxKey(t, w, id, KeyEscape)
		if StateReadOr(w, ns, id, false) {
			return "Escape does not close the popup"
		}
		if w.FocusID() != id {
			return "focus moved to " + w.FocusID()
		}
		return ""
	}
}

// uxHoverCase is one popup checked against POPUP-HOVER.
type uxHoverCase struct {
	name  string
	build func(*Window) View
	open  func(*Window)
	// panel returns the shape whose top-left corner the pointer goes to.
	panel func(*testing.T, *Window) *Shape
	// under names a popup layer below the panel that keeps the hover too. It
	// must get none either, or it hides a panel that lets the hover through.
	under string
}

// uxHoverCases lists each popup panel that must keep the hover.
func uxHoverCases() []uxHoverCase {
	return []uxHoverCase{
		{
			name: "popover",
			build: func(w *Window) View {
				return Popover(w, PopoverCfg{
					ID:      "pop",
					Trigger: func(func(EventCtx)) View { return Text(TextCfg{Text: "open"}) },
					Content: []View{Text(TextCfg{Text: "panel text"})},
				})
			},
			open:  func(w *Window) { PopoverShow("pop", w) },
			panel: popupShape(ScopeID("pop", "popup")),
		},
		{
			name:  "select",
			build: uxSelect,
			open:  openDropdown(nsSelect, "sel"),
			panel: popupShape(ScopeID("sel", "dropdown")),
		},
		{
			name:  "combobox",
			build: uxCombobox,
			open:  openDropdown(nsCombobox, "cb"),
			panel: popupShape(ScopeID("cb", "dropdown")),
		},
		{
			name: "theme_picker",
			build: func(*Window) View {
				return ThemePicker(ThemePickerCfg{ID: "tp", Focusable: true})
			},
			open:  func(w *Window) { StateMap[string, bool](w, nsSelect, capModerate).Set("tp", true) },
			panel: popupShape(ScopeID("tp", "dropdown")),
		},
		{
			name: "input_date",
			build: func(*Window) View {
				return InputDate(InputDateCfg{ID: "d"})
			},
			open: openDropdown(nsInputDate, "d"),
			// The floating wrapper carries no ID: it is the picker's parent.
			panel: func(t *testing.T, w *Window) *Shape {
				t.Helper()
				ly, ok := w.layout.FindByID(ScopeID("d", "picker"))
				if !ok || ly.Parent == nil {
					t.Fatal("no calendar popup")
				}
				return ly.Parent.Shape
			},
		},
		{
			name: "date_picker_roller_card",
			build: func(*Window) View {
				return DatePicker(DatePickerCfg{ID: "dp"})
			},
			open:  openDatePickerRoller,
			panel: popupShape(ScopeID("dp", "card")),
			under: ScopeID("dp", "backdrop"),
		},
		{
			name: "date_picker_roller_backdrop",
			build: func(*Window) View {
				return DatePicker(DatePickerCfg{ID: "dp"})
			},
			open:  openDatePickerRoller,
			panel: popupShape(ScopeID("dp", "backdrop")),
		},
	}
}

// uxBlocksHover checks that the pointer on a popup panel hovers nothing under
// it. layoutHover stops only at a shape that handles hover, so a panel without a
// handler lets the hover through from its padding (#1724).
func uxBlocksHover(c uxHoverCase) func(*testing.T) string {
	return func(t *testing.T) string {
		fired := 0
		w := NewTestWindow(t, WindowCfg{State: new(int), Width: 800, Height: 600})
		w.TestRender(func(w *Window) View {
			return Column(ContainerCfg{
				Sizing:  FillFill,
				OnHover: func(EventCtx) { fired++ },
				Content: []View{c.build(w)},
			})
		})
		c.open(w)
		w.InvalidateLayout()
		w.settle()
		s := c.panel(t, w)
		fired = 0
		w.EventFn(&Event{Type: EventMouseMove, MouseX: s.X + 1, MouseY: s.Y + 1})
		w.settle()
		if fired != 0 {
			return fmt.Sprintf("hover reached the widget under the popup %d times", fired)
		}
		if c.under != "" {
			below := popupShape(c.under)(t, w)
			below.events.OnHover = func(EventCtx) { fired++ }
			// Run the pass by hand: the move above may rebuild nothing.
			w.viewState.mousePosX, w.viewState.mousePosY = s.X+1, s.Y+1
			layoutHover(&w.layout, w)
			if fired != 0 {
				return "hover reached " + c.under
			}
		}
		return ""
	}
}

// openDropdown opens the dropdown of the field id. The field takes focus too:
// a dropdown closes when its field does not have it.
func openDropdown(ns, id string) func(*Window) {
	return func(w *Window) {
		w.SetFocus(id)
		StateMap[string, bool](w, ns, capModerate).Set(id, true)
	}
}

// popupShape returns a finder for the popup panel with the given effective ID.
func popupShape(id string) func(*testing.T, *Window) *Shape {
	return func(t *testing.T, w *Window) *Shape {
		t.Helper()
		ly, ok := w.layout.FindByID(id)
		if !ok {
			t.Fatalf("no shape with effective ID %s", id)
		}
		return ly.Shape
	}
}

// openDatePickerRoller shows the month and year roller of picker "dp".
func openDatePickerRoller(w *Window) {
	sm := StateMap[string, datePickerState](w, nsDatePicker, capModerate)
	s := sm.GetOr("dp", datePickerState{})
	s.ShowYearMonthPicker = true
	sm.Set("dp", s)
}

// uxPress sends the keys in order and returns the highlight that read reports
// before and after the last one. The keys before it set the start position.
func uxPress(t *testing.T, build func(*Window) View, id string,
	read func(*Window) string, keys []KeyCode) (before, after string) {
	t.Helper()
	w := uxWindow(t, TextDirAuto, build)
	// A menubar highlights its first item on the frame after focus, so
	// draw that frame before the first read.
	if err := w.TestFocus(id); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	last := len(keys) - 1
	for _, k := range keys[:last] {
		uxKey(t, w, id, k)
	}
	before = read(w)
	uxKey(t, w, id, keys[last])
	return before, read(w)
}

// uxLands checks that the last key takes the highlight to want.
func uxLands(build func(*Window) View, id string, read func(*Window) string,
	want string, keys ...KeyCode) func(*testing.T) string {
	return func(t *testing.T) string {
		before, after := uxPress(t, build, id, read, keys)
		if before == want {
			t.Fatalf("highlight is on %q before the key", want)
		}
		if after != want {
			return fmt.Sprintf("key %v takes the highlight from %q to %q, not %q",
				keys[len(keys)-1], before, after, want)
		}
		return ""
	}
}

// uxPages checks that the last key moves the highlight one page. A page is
// more than one row. It depends on the viewport, so no exact row is asserted,
// but the fixture holds many pages: a move past uxMaxPage is a jump, not a
// page.
func uxPages(build func(*Window) View, id string, read func(*Window) string,
	keys ...KeyCode) func(*testing.T) string {
	return func(t *testing.T) string {
		before, after := uxPress(t, build, id, read, keys)
		if d := uxRow(t, after) - uxRow(t, before); d <= 1 || d > uxMaxPage {
			return fmt.Sprintf("key %v takes the highlight from %q to %q",
				keys[len(keys)-1], before, after)
		}
		return ""
	}
}

// uxMaxPage is half of the 40 rows in uxItems.
const uxMaxPage = 20

// uxRow turns a highlight into its row number. A reader reports either a
// number or an item name from uxItems.
func uxRow(t *testing.T, highlight string) int {
	t.Helper()
	if n, err := strconv.Atoi(highlight); err == nil {
		return n
	}
	for i, s := range uxItems() {
		if s == highlight {
			return i
		}
	}
	t.Fatalf("unknown highlight %q", highlight)
	return 0
}

// uxTypeAhead types "z" and checks that the highlight reaches want.
func uxTypeAhead(build func(*Window) View, id string,
	read func(*Window) string, want string,
	open ...KeyCode) func(*testing.T) string {
	return func(t *testing.T) string {
		w := uxWindow(t, TextDirAuto, build)
		if err := w.TestFocus(id); err != nil {
			t.Fatal(err)
		}
		for _, k := range open {
			uxKey(t, w, id, k)
		}
		if read(w) == want {
			t.Fatalf("highlight is on %q before typing", want)
		}
		if err := w.TestType(id, "z"); err != nil {
			t.Fatal(err)
		}
		if got := read(w); got != want {
			return fmt.Sprintf("typing z leaves the highlight at %q", got)
		}
		return ""
	}
}

// Highlight readers, one for each widget that keeps one in window state.
func uxSelectHL(w *Window) string {
	return strconv.Itoa(StateReadOr(w, nsSelectHL, "sel", 0))
}

func uxComboboxHL(w *Window) string {
	return strconv.Itoa(StateReadOr(w, nsComboboxHighlight, "cb", 0))
}

func uxListboxHL(w *Window) string {
	return strconv.Itoa(StateReadOr(w, nsListboxFocus, "lb", 0))
}

func uxTableHL(w *Window) string {
	return strconv.Itoa(StateReadOr(w, nsTableFocus, "tb", 0))
}

// uxPalettePage is separate from uxMoves: the palette is hidden until the
// app shows it, and the show call moves focus into its search field.
func uxPalettePage(t *testing.T) string {
	names := uxItems()
	items := make([]CommandPaletteItem, len(names))
	for i, s := range names {
		items[i] = CommandPaletteItem{ID: s, Label: s}
	}
	w := uxWindow(t, TextDirAuto, func(*Window) View {
		return CommandPalette(CommandPaletteCfg{ID: "cp", Items: items,
			OnAction: func(string, EventCtx) {}})
	})
	CommandPaletteShow("cp", w)
	w.TestRender(nil)
	highlight := func() int {
		return StateReadOr(w, nsCmdPaletteHighlight, "cp", 0)
	}
	// Down proves that keys reach the palette, so a page key that does
	// nothing is a real gap and not a lost event.
	sendKey(w, KeyDown, ModNone)
	if highlight() != 1 {
		t.Fatalf("Down did not reach the palette: highlight %d", highlight())
	}
	sendKey(w, KeyPageDown, ModNone)
	if d := highlight() - 1; d <= 1 || d > uxMaxPage {
		return fmt.Sprintf("PageDown takes the highlight from 1 to %d",
			highlight())
	}
	return ""
}

func uxTreeHL(w *Window) string { return StateReadOr(w, nsTreeFocus, "tr", "") }

func uxMenuHL(w *Window) string { return StateReadOr(w, nsMenu, "mb", "") }

// uxGroup checks that a one-of-many group is one tab stop, and that Right
// selects the next option. build gets the variable that OnSelect writes. The
// group is the first focusable widget, so the first Tab enters it on option
// "a".
func uxGroup(build func(selected *string) func(*Window) View,
) func(*testing.T) string {
	return func(t *testing.T) string {
		selected := "a"
		w := uxWindow(t, TextDirAuto, build(&selected))
		first, err := w.TestTab(TabForward)
		if err != nil {
			t.Fatal(err)
		}
		if first == "" || first == "after" {
			t.Fatalf("first Tab did not enter the group: %q", first)
		}
		focused, err := w.TestTab(TabForward)
		if err != nil {
			t.Fatal(err)
		}
		if focused != "after" {
			return "second Tab stop inside the group: " + focused
		}
		uxKey(t, w, first, KeyRight)
		if selected != "b" {
			return fmt.Sprintf("Right leaves the selection on %q", selected)
		}
		return ""
	}
}

// uxTreeRTL checks that the arrow that points into the tree expands a node.
// Under right-to-left that is Left.
func uxTreeRTL(t *testing.T) string {
	w := uxWindow(t, TextDirRTL, uxTree)
	uxKey(t, w, "tr", KeyHome)
	uxKey(t, w, "tr", KeyLeft)
	if !treeExpandedState(w, "tr")["item 0"] {
		return "Left does not expand a node under right-to-left"
	}
	return ""
}

func uxSliderRTL(t *testing.T) string {
	got := float32(50)
	w := uxWindow(t, TextDirRTL, uxSlider(&got))
	uxKey(t, w, "sl", KeyLeft)
	if got <= 50 {
		return fmt.Sprintf("Left takes the value to %v under right-to-left", got)
	}
	return ""
}

func uxMenubarRTL(t *testing.T) string {
	w := uxWindow(t, TextDirRTL, uxMenubar)
	if err := w.TestFocus("mb"); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	uxKey(t, w, "mb", KeyLeft)
	if got := uxMenuHL(w); got != "beta" {
		return fmt.Sprintf("Left highlights %q under right-to-left", got)
	}
	return ""
}

// uxCursor hovers the widget and checks the pointer shape.
func uxCursor(build func(*Window) View, id string,
	want MouseCursor) func(*testing.T) string {
	return func(t *testing.T) string {
		w := uxWindow(t, TextDirAuto, build)
		x, y := hitPoint(t, w, id)
		w.EventFn(&Event{Type: EventMouseMove, MouseX: x, MouseY: y})
		w.FrameFn()
		if got := w.viewState.mouseCursor; got != want {
			return fmt.Sprintf("cursor = %v, want %v", got, want)
		}
		return ""
	}
}

// uxFieldState sets the named flag of InputCfg and checks what the field does.
// The flag is set by name because the field does not exist yet (G10).
//
// An invalid field needs an announced state, an error border and a message.
// The message has no API yet, so the invalid case cannot pass: the PR that
// closes G10 must replace the last return with a check for the message.
func uxFieldState(flag string, state AccessState) func(*testing.T) string {
	return func(t *testing.T) string {
		cfg := InputCfg{ID: "in", Text: "value"}
		f := reflect.ValueOf(&cfg).Elem().FieldByName(flag)
		if !f.IsValid() || f.Kind() != reflect.Bool {
			return "InputCfg has no " + flag + " field"
		}
		f.SetBool(true)
		w := uxWindow(t, TextDirAuto, func(*Window) View { return Input(cfg) })
		ly, ok := w.layout.FindByID("in")
		if !ok {
			t.Fatal("input left the tree")
		}
		if !ly.Shape.A11YState.Has(state) {
			return flag + " is not announced"
		}
		if state != AccessStateInvalid {
			return ""
		}
		if ly.Shape.ColorBorder != w.Theme().ColorError {
			return "an invalid field has no error border"
		}
		return "the error message has no check yet"
	}
}

// uxReadOnlyVisible checks that a read-only field does not draw the same
// commands as an editable one.
func uxReadOnlyVisible(t *testing.T) string {
	frame := func(readOnly bool) string {
		w := uxWindow(t, TextDirAuto, func(*Window) View {
			return Input(InputCfg{ID: "in", Text: "value", ReadOnly: readOnly})
		})
		now := goldenInstant()
		w.setVirtualNow(&now)
		w.TestRender(nil)
		return serializeCmds(w.renderers)
	}
	if frame(true) == frame(false) {
		return "a read-only field draws as an editable one"
	}
	return ""
}

// uxPressedFill holds the pointer down on a button and reads the fill it
// draws. Primary and danger buttons have their own pressed color, so the rule
// is checked on the neutral variants.
func uxPressedFill(variant ButtonVariant) func(*testing.T) string {
	return func(t *testing.T) string {
		w := uxWindow(t, TextDirAuto, func(*Window) View {
			return Button(ButtonCfg{ID: "btn", Label: "Save", Variant: variant,
				OnClick: func(EventCtx) {}})
		})
		x, y := hitPoint(t, w, "btn")
		// The hover pass paints the pressed fill from the last pointer
		// position, so move there before the press.
		w.EventFn(&Event{Type: EventMouseMove, MouseX: x, MouseY: y})
		w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft,
			MouseX: x, MouseY: y})
		w.TestRender(nil)
		if !w.IsPressed("btn") {
			t.Fatal("the press did not reach the button")
		}
		ly, ok := w.layout.FindByID("btn")
		if !ok {
			t.Fatal("button left the tree")
		}
		if ly.Shape.Color != w.Theme().ColorActive {
			return fmt.Sprintf("the pressed fill is %v, not ColorActive %v",
				ly.Shape.Color, w.Theme().ColorActive)
		}
		return ""
	}
}

// --- the table ---------------------------------------------------------

func uxCases() []uxCase {
	label := func(s string) View { return Text(TextCfg{Text: s}) }
	noop := func(EventCtx) {}
	var slid float32

	radios := func(selected *string) func(*Window) View {
		return func(*Window) View {
			return RadioButtonGroupRow(RadioButtonGroupCfg{ID: "rg",
				Value: *selected,
				Options: []RadioOption{
					NewRadioOption("A", "a"), NewRadioOption("B", "b")},
				OnSelect: func(v string, _ EventCtx) { *selected = v }})
		}
	}
	segments := func(selected *string) func(*Window) View {
		return func(*Window) View {
			return SegmentedControl(SegmentedControlCfg{ID: "seg",
				Value: *selected,
				Options: []SegmentOption{
					NewSegmentOption("A", "a"), NewSegmentOption("B", "b")},
				OnSelect: func(v string, _ EventCtx) { *selected = v }})
		}
	}
	button := func(*Window) View {
		return Button(ButtonCfg{ID: "btn", Content: []View{label("Save")},
			OnClick: noop})
	}

	cases := []uxCase{
		// Tab order.
		{"FOCUS-GROUP/radio_group", uxGroup(radios)},
		{"FOCUS-GROUP/segmented", uxGroup(segments)},

		// Dropdowns: open, close, focus.
		{"POPUP-OPEN/select_down", uxOpens(uxSelect, "sel", nsSelect, KeyDown)},
		{"POPUP-OPEN/select_up", uxOpens(uxSelect, "sel", nsSelect, KeyUp)},
		{"POPUP-OPEN/combobox_down",
			uxOpens(uxCombobox, "cb", nsCombobox, KeyDown)},
		{"POPUP-OPEN/combobox_up", uxOpens(uxCombobox, "cb", nsCombobox, KeyUp)},
		{"POPUP-ESCAPE/select", uxEscapeCloses(uxSelect, "sel", nsSelect)},
		{"POPUP-ESCAPE/combobox", uxEscapeCloses(uxCombobox, "cb", nsCombobox)},
		{"POPUP-TAB/select", uxTabLeaves(uxSelect, "sel", nsSelect)},
		{"POPUP-TAB/combobox", uxTabLeaves(uxCombobox, "cb", nsCombobox)},

		// Home and End.
		{"NAV-END/select", uxLands(uxSelect, "sel", uxSelectHL, "39",
			KeyEnter, KeyEnd)},
		{"NAV-END/combobox", uxLands(uxCombobox, "cb", uxComboboxHL, "39",
			KeyEnter, KeyEnd)},
		{"NAV-END/listbox", uxLands(uxListbox, "lb", uxListboxHL, "39", KeyEnd)},
		{"NAV-END/tree", uxLands(uxTree, "tr", uxTreeHL, "item 39", KeyHome, KeyEnd)},
		{"NAV-END/menubar", uxLands(uxMenubar, "mb", uxMenuHL, "zulu", KeyEnd)},

		// Page keys.
		{"NAV-PAGE/listbox", uxPages(uxListbox, "lb", uxListboxHL, KeyPageDown)},
		{"NAV-PAGE/select", uxPages(uxSelect, "sel", uxSelectHL,
			KeyEnter, KeyPageDown)},
		{"NAV-PAGE/combobox", uxPages(uxCombobox, "cb", uxComboboxHL,
			KeyEnter, KeyPageDown)},
		{"NAV-PAGE/tree", uxPages(uxTree, "tr", uxTreeHL,
			KeyHome, KeyPageDown)},
		{"NAV-PAGE/table", uxPages(uxTable, "tb", uxTableHL, KeyPageDown)},
		{"NAV-PAGE/command_palette", uxPalettePage},
		{"NAV-PAGE/slider", func(t *testing.T) string {
			got := float32(50)
			w := uxWindow(t, TextDirAuto, uxSlider(&got))
			uxKey(t, w, "sl", KeyPageUp)
			// The step is 1, so a large step is more than 1 and not the maximum.
			if got <= 51 || got >= 100 {
				return fmt.Sprintf("PageUp takes the value from 50 to %v", got)
			}
			return ""
		}},

		// Type-ahead.
		{"TYPE-AHEAD/select", uxTypeAhead(uxSelect, "sel", uxSelectHL, "5")},
		{"TYPE-AHEAD/listbox", uxTypeAhead(uxListbox, "lb", uxListboxHL, "5")},
		{"TYPE-AHEAD/tree", uxTypeAhead(uxTree, "tr", uxTreeHL, "zebra")},
		{"TYPE-AHEAD/menubar", uxTypeAhead(uxMenubar, "mb", uxMenuHL, "zulu")},

		// Right-to-left.
		{"RTL/tree", uxTreeRTL},
		{"RTL/slider", uxSliderRTL},
		{"RTL/menubar", uxMenubarRTL},

		// Pointer shape: the hand is for links only.
		{"CURSOR/button", uxCursor(button, "btn", CursorArrow)},
		{"CURSOR/toggle", uxCursor(func(*Window) View {
			return Toggle(CheckboxCfg{ID: "tg", Label: "T", OnClick: noop})
		}, "tg", CursorArrow)},
		{"CURSOR/switch", uxCursor(func(*Window) View {
			return Switch(SwitchCfg{ID: "sw", Label: "S", OnClick: noop})
		}, "sw", CursorArrow)},
		{"CURSOR/radio", uxCursor(func(*Window) View {
			return Radio(RadioCfg{ID: "rd", Label: "R", OnClick: noop})
		}, "rd", CursorArrow)},
		{"CURSOR/select", uxCursor(uxSelect, "sel", CursorArrow)},
		{"CURSOR/listbox_row", uxCursor(uxListbox, "lb", CursorArrow)},
		{"CURSOR/tree_row", uxCursor(uxTree, "tr", CursorArrow)},
		{"CURSOR/slider", uxCursor(uxSlider(&slid), "sl", CursorArrow)},
		{"CURSOR/input", uxCursor(func(*Window) View {
			return Input(InputCfg{ID: "in", Text: "value"})
		}, "in", CursorIBeam)},

		// Pressed, read-only, invalid.
		{"STATE-PRESSED/button", uxPressedFill(ButtonSecondary)},
		{"STATE-PRESSED/button_ghost", uxPressedFill(ButtonGhost)},
		{"STATE-READONLY/input", uxReadOnlyVisible},
		{"STATE-INVALID/input", uxFieldState("Invalid", AccessStateInvalid)},
		{"STATE-INVALID/input_required",
			uxFieldState("Required", AccessStateRequired)},
	}
	for _, c := range uxHoverCases() {
		cases = append(cases, uxCase{"POPUP-HOVER/" + c.name, uxBlocksHover(c)})
	}
	return cases
}
