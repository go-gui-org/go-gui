package gui

import (
	"strings"
	"testing"
	"time"
	"unicode"
)

// hasWord reports whether s holds a letter or a digit. A glyph such as ×,
// ▲ or an icon-font codepoint is not a name a screen reader can say.
func hasWord(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool {
		return unicode.IsLetter(r) || unicode.IsDigit(r)
	})
}

func layoutHasWord(l *Layout) bool {
	if l.Shape != nil && l.Shape.TC != nil && hasWord(l.Shape.TC.Text) {
		return true
	}
	for i := range l.Children {
		if layoutHasWord(&l.Children[i]) {
			return true
		}
	}
	return false
}

// unnamedButtons counts the buttons below l, and lists those that have no
// name of their own and no text to take one from.
func unnamedButtons(l *Layout, count *int, bad *[]string) {
	if s := l.Shape; s != nil && s.A11YRole == AccessRoleButton {
		*count++
		if (s.a11Y == nil || !hasWord(s.a11Y.Label)) && !layoutHasWord(l) {
			*bad = append(*bad, s.ID)
		}
	}
	for i := range l.Children {
		unnamedButtons(&l.Children[i], count, bad)
	}
}

// Every button that a built-in widget adds has a name (#1657). A new widget
// with a button belongs in this table.
func TestBuiltInButtonsAreNamed(t *testing.T) {
	day := time.Date(2026, 3, 15, 0, 0, 0, 0, time.Local)
	for _, c := range []struct {
		name  string
		view  func(*Window) View
		setup func(*Window)
	}{
		{name: "date picker", view: func(*Window) View {
			return DatePicker(DatePickerCfg{ID: "d", Dates: []time.Time{day}})
		}},
		{name: "date field", view: func(*Window) View { return InputDate(InputDateCfg{ID: "d", Date: day}) }},
		{name: "numeric input", view: func(*Window) View {
			return NumericInput(NumericInputCfg{ID: "n", StepCfg: NumericStepCfg{ShowButtons: true}})
		}},
		{name: "dock", view: func(*Window) View {
			return DockPanel(DockPanelCfg{
				ID:           "k",
				Root:         DockPanelGroup("g", []string{"a"}, "a"),
				Panels:       []DockPanelDef{{ID: "a", Label: "A", Closable: true}},
				OnPanelClose: func(string, EventCtx) {},
			})
		}},
		{name: "toast",
			view:  func(*Window) View { return Column(ContainerCfg{}) },
			setup: func(w *Window) { w.Toast(ToastCfg{Title: "Saved"}) }},
		{name: "overflow panel", view: func(*Window) View {
			return OverflowPanel(OverflowPanelCfg{ID: "o", Items: []OverflowItem{
				{ID: "a", View: Rectangle(RectangleCfg{Width: 40, Height: 10, Sizing: FixedFixed})},
			}})
		}},
		{name: "splitter", view: func(*Window) View { return namesSplitter(SplitterHorizontal, SplitterCollapseNone) }},
	} {
		w := NewTestWindow(t, WindowCfg{Width: 600, Height: 600})
		w.TestRender(c.view)
		if c.setup != nil {
			c.setup(w)
		}
		var count int
		var bad []string
		unnamedButtons(w.TestRender(nil), &count, &bad)
		if count == 0 {
			t.Errorf("%s: no button to check", c.name)
		}
		if len(bad) > 0 {
			t.Errorf("%s: buttons with no name: %q", c.name, bad)
		}
	}
}

func namesSplitter(o SplitterOrientation, collapsed SplitterCollapsed) View {
	return Splitter(SplitterCfg{
		ID: "s", Orientation: o, Collapsed: collapsed, ShowCollapseButtons: true,
		Sizing: FillFill,
		First:  SplitterPaneCfg{Collapsible: true},
		Second: SplitterPaneCfg{Collapsible: true},
	})
}

// A collapse button says what a press does now, and which pane it acts on.
func TestSplitterButtonNamesFollowState(t *testing.T) {
	l := CurrentLocale()
	for _, c := range []struct {
		collapsed     SplitterCollapsed
		first, second string
	}{
		{SplitterCollapseNone, l.StrCollapse, l.StrCollapse},
		{SplitterCollapseFirst, l.StrExpand, l.StrCollapse},
		{SplitterCollapseSecond, l.StrCollapse, l.StrExpand},
	} {
		w := NewTestWindow(t, WindowCfg{Width: 600, Height: 600})
		layout := w.TestRender(func(*Window) View { return namesSplitter(SplitterHorizontal, c.collapsed) })
		var nodes []A11yNode
		var live []liveNode
		a11yCollect(layout, -1, &nodes, "", &live)
		got := map[string]string{}
		for _, n := range nodes {
			if n.Role == AccessRoleButton {
				got[n.Description] = n.Label
			}
		}
		if got[l.StrFirstPane] != c.first || got[l.StrSecondPane] != c.second {
			t.Errorf("collapsed %d: got %v", c.collapsed, got)
		}
	}
}

// A name on a custom Trigger would hide the text that the app put there.
func TestOverflowPanelCustomTriggerKeepsItsText(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{Width: 600, Height: 600})
	layout := w.TestRender(func(*Window) View {
		return OverflowPanel(OverflowPanelCfg{ID: "o", Trigger: []View{Text(TextCfg{Text: "Tools"})}})
	})
	trigger, ok := layout.FindByID("o:trigger")
	if !ok {
		t.Fatal("no trigger")
	}
	if trigger.Shape.a11Y != nil && trigger.Shape.a11Y.Label != "" {
		t.Errorf("trigger is named %q", trigger.Shape.a11Y.Label)
	}
}
