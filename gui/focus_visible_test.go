package gui

// Tests for #1720: the focus ring shows for keyboard use only. A press
// hides every focus cue on a non-text control, a key shows it again, and
// a text field keeps it either way.

import (
	"testing"
	"time"
)

func focusVisibleButton(*Window) View {
	return Button(ButtonCfg{
		ID:      "btn",
		Content: []View{Text(TextCfg{Text: "Save"})},
		OnClick: func(EventCtx) {},
	})
}

// focusFrame renders one frame with focus on id, as reached by the given
// device, and returns the serialized render commands. An empty id clears
// focus, which is the reference for "shows no focus cue".
func focusFrame(t *testing.T, w *Window, id string, pointer bool) string {
	t.Helper()
	w.SetFocus(id)
	w.viewState.pointerInput = pointer
	// Twice: a widget with a focus-dependent generator settles on the
	// second pass.
	w.TestRender(nil)
	w.TestRender(nil)
	return serializeCmds(w.renderers)
}

// focusVisibleCase is one focusable widget of the sweep.
type focusVisibleCase struct {
	name  string
	id    string
	build func(*Window) View
	// text marks a widget that keeps its cue after a press.
	text bool
}

func focusVisibleCases() []focusVisibleCase {
	day := time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)
	items := []string{"a", "b", "c"}
	label := func(s string) View { return Text(TextCfg{Text: s}) }
	return []focusVisibleCase{
		{name: "button", id: "btn", build: focusVisibleButton},
		{name: "toggle", id: "tg", build: func(*Window) View {
			return Toggle(CheckboxCfg{ID: "tg", Label: "T",
				OnClick: func(EventCtx) {}})
		}},
		{name: "switch", id: "sw", build: func(*Window) View {
			return Switch(SwitchCfg{ID: "sw", Label: "S",
				OnClick: func(EventCtx) {}})
		}},
		{name: "radio", id: "rd", build: func(*Window) View {
			return Radio(RadioCfg{ID: "rd", Label: "R",
				OnClick: func(EventCtx) {}})
		}},
		{name: "slider", id: "sl", build: func(*Window) View {
			return Slider(SliderCfg{ID: "sl", Value: 40, Max: 100})
		}},
		{name: "select", id: "sel", build: func(*Window) View {
			return Select(SelectCfg{ID: "sel", Items: items})
		}},
		{name: "listbox", id: "lb", build: func(*Window) View {
			return Listbox(ListboxCfg{ID: "lb", Items: items})
		}},
		{name: "tree", id: "tr", build: func(*Window) View {
			return Tree(TreeCfg{ID: "tr", Nodes: []TreeNodeCfg{{ID: "n", Text: "n"}}})
		}},
		{name: "table", id: "tb", build: func(*Window) View {
			return Table(TableCfg{ID: "tb", Focusable: true,
				RawData: [][]string{{"h"}, {"v"}}})
		}},
		{name: "tab_bar", id: "tabs", build: func(*Window) View {
			return TabBar(TabBarCfg{ID: "tabs", Selected: "a",
				Items: []TabBarItem{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}})
		}},
		{name: "segmented", id: "seg", build: goldenSegmented},
		{name: "expand_panel", id: "ex:head", build: func(*Window) View {
			return ExpandPanel(ExpandPanelCfg{ID: "ex",
				Head: label("H"), Content: label("C")})
		}},
		{name: "date_picker", id: "dp", build: func(*Window) View {
			return DatePicker(DatePickerCfg{ID: "dp", Dates: []time.Time{day}})
		}},
		{name: "roller", id: "rl", build: func(*Window) View {
			return DatePickerRoller(DatePickerRollerCfg{ID: "rl",
				Focusable: true, SelectedDate: day})
		}},
		{name: "theme_picker", id: "th", build: func(*Window) View {
			return ThemePicker(ThemePickerCfg{ID: "th", Focusable: true})
		}},
		{name: "color_plane", id: "cp", build: func(*Window) View {
			return ColorPlane(ColorPlaneCfg{ID: "cp"})
		}},
		{name: "combobox", id: "cb", text: true, build: func(*Window) View {
			return Combobox(ComboboxCfg{ID: "cb", Options: []SelectOption{
				NewSelectOption("A", "a")}})
		}},
		{name: "input", id: "in", text: true, build: func(*Window) View {
			return Input(InputCfg{ID: "in", Text: "typed"})
		}},
		{name: "numeric_input", id: ScopeID("num", "field"), text: true,
			build: func(*Window) View {
				return NumericInput(NumericInputCfg{ID: "num"})
			}},
		{name: "input_date", id: "id", text: true, build: func(*Window) View {
			return InputDate(InputDateCfg{ID: "id", Date: day})
		}},
		// More than one date: the field shows text and takes no typing.
		{name: "input_date_multi", id: "idm", build: func(*Window) View {
			return InputDate(InputDateCfg{ID: "idm",
				Dates: []time.Time{day, day.AddDate(0, 0, 1)}})
		}},
		{name: "group_text", id: "grp:user", text: true, build: focusVisibleGroup},
		{name: "group_button", id: "grp:go", build: focusVisibleGroup},
	}
}

func focusVisibleGroup(*Window) View {
	return InputGroup(InputGroupCfg{ID: "grp", Segments: []InputGroupSegment{
		InputGroupInput(InputCfg{ID: "user", Text: "u"}),
		InputGroupButton(ButtonCfg{ID: "go",
			Content: []View{Text(TextCfg{Text: "Go"})},
			OnClick: func(EventCtx) {}}),
	}})
}

// TestFocusVisibleSweep guards against a paint site that asks IsFocus and
// not the shared rule: after a press the widget must render as it does
// unfocused, and by keyboard it must not.
func TestFocusVisibleSweep(t *testing.T) {
	for _, c := range focusVisibleCases() {
		t.Run(c.name, func(t *testing.T) {
			w := NewTestWindow(t, WindowCfg{State: new(int), Width: 320, Height: 320})
			// Pin the clock so the caret and calendar do not move between
			// frames.
			now := goldenInstant()
			w.setVirtualNow(&now)
			w.TestRender(wrapGoldenRoot(c.build))
			// Reference order matters: a text field records focus for blur
			// commit, so take the unfocused frame after a focused one.
			key := focusFrame(t, w, c.id, false)
			none := focusFrame(t, w, "", false)
			press := focusFrame(t, w, c.id, true)
			if key == none {
				t.Fatalf("keyboard focus shows no cue")
			}
			if c.text && press == none {
				t.Fatalf("text field lost its cue after a press")
			}
			if !c.text && press != none {
				t.Errorf("cue still shows after a press:\n%s",
					goldenDiff(none, press))
			}
		})
	}
}

// ringShown reports whether the widget's frame differs from the unfocused
// one. It leaves focus where it was and the pointer away from the widget.
func ringShown(t *testing.T, w *Window, id string) bool {
	t.Helper()
	w.pointerAt(-1, -1)
	w.viewState.mousePosX, w.viewState.mousePosY = -1, -1
	pointer := w.viewState.pointerInput
	got := focusFrame(t, w, id, pointer)
	none := focusFrame(t, w, "", pointer)
	w.SetFocus(id)
	return got != none
}

func sendKey(w *Window, key KeyCode, mods Modifier) {
	w.EventFn(&Event{Type: EventKeyDown, KeyCode: key, Modifiers: mods})
	w.settle()
	w.EventFn(&Event{Type: EventKeyUp, KeyCode: key, Modifiers: mods})
	w.settle()
}

func newFocusVisibleWindow(t *testing.T, build func(*Window) View) *Window {
	t.Helper()
	w := NewTestWindow(t, WindowCfg{State: new(int), Width: 320, Height: 320})
	w.TestRender(wrapGoldenRoot(build))
	return w
}

func TestFocusVisibleClickThenKey(t *testing.T) {
	for _, c := range focusVisibleCases() {
		if c.name != "button" && c.name != "toggle" && c.name != "listbox" {
			continue
		}
		t.Run(c.name, func(t *testing.T) {
			w := newFocusVisibleWindow(t, c.build)
			if err := w.TestClick(c.id); err != nil {
				t.Fatal(err)
			}
			w.SetFocus(c.id)
			if ringShown(t, w, c.id) {
				t.Fatal("ring shows after a click")
			}
			sendKey(w, KeyDown, ModNone)
			if !ringShown(t, w, c.id) {
				t.Fatal("no ring after an arrow key")
			}
		})
	}
}

func TestFocusVisibleKeyFilter(t *testing.T) {
	tests := []struct {
		name string
		key  KeyCode
		mods Modifier
		ring bool
	}{
		{"tab", KeyTab, ModNone, true},
		{"shift_tab", KeyTab, ModShift, true},
		{"alt_tab", KeyTab, ModAlt, false},
		{"ctrl_tab", KeyTab, ModCtrl, false},
		{"letter", KeyA, ModNone, true},
		{"space", KeySpace, ModNone, true},
		{"cmd_c", KeyC, ModSuper, false},
		{"ctrl_c", KeyC, ModCtrl, false},
		{"shift_alone", KeyLeftShift, ModShift, false},
		{"super_alone", KeyLeftSuper, ModSuper, false},
		{"alt_down", KeyDown, ModAlt, true},
		{"ctrl_home", KeyHome, ModCtrl, true},
		{"super_page_up", KeyPageUp, ModSuper, true},
		// Held mouse buttons are not a chord.
		{"down_with_lmb", KeyDown, ModLMB, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newFocusVisibleWindow(t, focusVisibleButton)
			w.viewState.pointerInput = true
			w.EventFn(&Event{Type: EventKeyDown, KeyCode: tt.key,
				Modifiers: tt.mods})
			if got := !w.viewState.pointerInput; got != tt.ring {
				t.Errorf("ring = %v, want %v", got, tt.ring)
			}
		})
	}
}

func TestFocusVisibleTabThenClickHides(t *testing.T) {
	w := newFocusVisibleWindow(t, focusVisibleButton)
	sendKey(w, KeyTab, ModNone)
	if !ringShown(t, w, "btn") {
		t.Fatal("no ring after Tab")
	}
	if err := w.TestClick("btn"); err != nil {
		t.Fatal(err)
	}
	if ringShown(t, w, "btn") {
		t.Fatal("ring shows after a click")
	}
}

func TestFocusVisibleTouchTap(t *testing.T) {
	w := newFocusVisibleWindow(t, focusVisibleButton)
	x, y := hitPoint(t, w, "btn")
	w.EventFn(touchEvent(EventTouchesBegan, 1, x, y))
	w.settle()
	w.EventFn(touchEvent(EventTouchesEnded, 1, x, y))
	w.settle()
	if !w.viewState.pointerInput {
		t.Fatal("a touch tap did not count as pointer input")
	}
}

// A dialog takes the device that opened it: no ring on its button after
// a click, a ring after a key.
func TestFocusVisibleDialog(t *testing.T) {
	for _, byKey := range []bool{false, true} {
		w := newFocusVisibleWindow(t, focusVisibleButton)
		if byKey {
			sendKey(w, KeyTab, ModNone)
		} else if err := w.TestClick("btn"); err != nil {
			t.Fatal(err)
		}
		w.Dialog(DialogCfg{Title: "t", Body: "b"})
		w.TestRender(nil)
		if got := w.focusCue(w.FocusID()); got != byKey {
			t.Errorf("byKey=%v: cue=%v", byKey, got)
		}
	}
}

func TestFocusVisibleInteractionState(t *testing.T) {
	w := newFocusVisibleWindow(t, focusVisibleButton)
	w.SetFocus("btn")
	for _, pointer := range []bool{false, true} {
		w.viewState.pointerInput = pointer
		s := w.interactionState("btn")
		if !s.Focused || s.FocusVisible == pointer {
			t.Errorf("pointer=%v: Focused=%v FocusVisible=%v",
				pointer, s.Focused, s.FocusVisible)
		}
	}
}

// An assistive technology's action is keyboard use: after a click, it
// brings the ring back.
func TestFocusVisibleA11yAction(t *testing.T) {
	w := newFocusVisibleWindow(t, focusVisibleButton)
	if err := w.TestClick("btn"); err != nil {
		t.Fatal(err)
	}
	var live []liveNode
	w.a11y.nodes = w.a11y.nodes[:0]
	a11yCollect(&w.layout, -1, &w.a11y.nodes, "", &live)
	index := -1
	for i := range w.a11y.nodes {
		if l := a11yFindLayout(&w.layout, i); l != nil &&
			l.Shape.ID == "btn" {
			index = i
		}
	}
	if index < 0 {
		t.Fatal("no accessibility node for the button")
	}
	a11yActionCallback(w, A11yActionPress, index)
	if w.viewState.pointerInput {
		t.Fatal("an accessibility press did not count as keyboard use")
	}
}

// A finger in a scrollable is held back, and dropped if it becomes a
// scroll, so it may never reach the press walk. The touch still counts.
func TestFocusVisibleTouchScroll(t *testing.T) {
	w := newFocusVisibleWindow(t, func(w *Window) View {
		return Column(ContainerCfg{
			ID: "sc", Scrollable: true, Height: 60, Sizing: FillFixed,
			Content: []View{focusVisibleButton(w),
				Rectangle(RectangleCfg{Height: 400, Sizing: FillFixed})},
		})
	})
	x, y := hitPoint(t, w, "sc:btn")
	w.EventFn(touchEvent(EventTouchesBegan, 1, x, y))
	if !w.viewState.pointerInput {
		t.Fatal("a touch that may scroll did not count as pointer input")
	}
}

// A press the inspector takes to pick a widget is a dev-tool press. The
// app's focus ring stays.
func TestFocusVisibleInspectorPick(t *testing.T) {
	requireInspector(t)
	w := newFocusVisibleWindow(t, focusVisibleButton)
	x, y := hitPoint(t, w, "btn")
	w.inspectorEnabled = true
	e := &Event{Type: EventMouseDown, MouseButton: MouseLeft,
		MouseX: x, MouseY: y}
	// inspectorPanelMargin keeps the panel off this point only in a
	// window wider than the panel.
	w.windowWidth = 1200
	w.EventFn(e)
	if !e.IsHandled {
		t.Fatal("the inspector did not take the press")
	}
	if w.viewState.pointerInput {
		t.Fatal("an inspector pick changed the input record")
	}
}
