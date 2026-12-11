package gui

import (
	"math"
	"strings"
	"testing"
)

func tabBarTestItems() []TabBarItem {
	return []TabBarItem{
		{ID: "a", Label: "A"},
		{ID: "b", Label: "B", Disabled: true},
		{ID: "c", Label: "C"},
	}
}

// The bar is the strip alone: one child per tab and no content area.
func TestTabBarIsStripOnly(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(TabBar(TabBarCfg{
		ID: "bar", Items: tabBarTestItems(),
	}), w)
	// Three tabs, then the filler that carries the baseline on.
	if len(layout.Children) != 4 {
		t.Fatalf("children = %d, want 4", len(layout.Children))
	}
	if got := layout.Children[0].Shape.ID; got != tabButtonID("bar", "a") {
		t.Errorf("first tab id = %q", got)
	}
}

// The bar is one tab stop: the strip takes focus, the tabs do not.
func TestTabBarSingleFocusStop(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(TabBar(TabBarCfg{
		ID: "bar", Items: tabBarTestItems(),
	}), w)
	if !layout.Shape.Focusable {
		t.Error("strip should be focusable by default")
	}
	for i := range 3 {
		if layout.Children[i].Shape.Focusable {
			t.Errorf("tab %d should not be focusable", i)
		}
	}
	off := generateViewLayout(TabBar(TabBarCfg{
		ID: "bar", Items: tabBarTestItems(), FocusDisabled: true,
	}), w)
	if off.Shape.Focusable {
		t.Error("FocusDisabled should remove focus")
	}
}

// Arrow keys select the next enabled tab.
func TestTabBarKeyboardSkipsDisabled(t *testing.T) {
	w := &Window{}
	var got string
	layout := generateViewLayout(TabBar(TabBarCfg{
		ID: "bar", Items: tabBarTestItems(), Selected: "a",
		OnSelect: func(id string, _ EventCtx) { got = id },
	}), w)
	e := &Event{KeyCode: KeyRight}
	layout.Shape.events.OnKeyDown(EventCtx{&layout, e, w})
	if got != "c" {
		t.Errorf("selected = %q, want c", got)
	}
}

// Alt+arrow moves the selected tab when the bar is reorderable. An unset or
// unusable Selected shows the first enabled tab as selected, so that is the
// tab the keys move. b is disabled, so a moves to the other side of c.
func TestTabBarKeyboardReorder(t *testing.T) {
	for _, selected := range []string{"a", "", "unknown", "b"} {
		w := &Window{}
		moved, before := "", "unset"
		layout := generateViewLayout(TabBar(TabBarCfg{
			ID: "bar", Items: tabBarTestItems(), Selected: selected,
			Reorderable: true,
			OnReorder: func(id, beforeID string, _ EventCtx) {
				moved, before = id, beforeID
			},
		}), w)
		e := &Event{KeyCode: KeyRight, Modifiers: ModAlt}
		layout.Shape.events.OnKeyDown(EventCtx{&layout, e, w})
		// An empty beforeID is the end of the strip: past c.
		if moved != "a" || before != "" {
			t.Errorf("Selected %q: moved %q before %q, want a before end",
				selected, moved, before)
		}
	}
}

// Under an ID-bearing parent, the tab IDs and the focus target are scoped.
func TestTabBarScopedID(t *testing.T) {
	w := newTestWindow()
	w.windowWidth, w.windowHeight = 400, 300
	var got string
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{ID: "p", Content: []View{
			TabBar(TabBarCfg{
				ID: "bar", Items: tabBarTestItems(),
				OnSelect: func(id string, _ EventCtx) { got = id },
			}),
		}})
	})
	if err := w.TestClick(ScopeID("p", "bar", "tab", "c")); err != nil {
		t.Fatal(err)
	}
	if got != "c" {
		t.Errorf("selected = %q, want c", got)
	}
	if !w.IsFocus(ScopeID("p", "bar")) {
		t.Error("the click should focus the scoped bar")
	}
}

// tabBarLayout renders a bar in a sized window, so positions are real.
func tabBarLayout(t *testing.T, cfg TabBarCfg) *Layout {
	t.Helper()
	w := newTestWindow()
	w.windowWidth, w.windowHeight = 400, 300
	root := w.TestRender(func(*Window) View {
		// The root fills the window, so the strip has room past its tabs.
		return Column(ContainerCfg{
			Sizing: FillFill, Content: []View{TabBar(cfg)},
		})
	})
	bar, ok := root.FindByID(cfg.ID)
	if !ok {
		t.Fatal("bar not found")
	}
	return bar
}

// An underline tab is a label over a line: the accent under the selected tab,
// the border color under the others. No box.
func TestTabBarUnderlineIndicator(t *testing.T) {
	colors := ColorSet{Selected: RGB(255, 0, 0), Border: RGB(0, 255, 0)}
	bar := tabBarLayout(t, TabBarCfg{
		ID: "bar", Selected: "a", ColorsTab: colors, Items: tabBarTestItems(),
	})
	line := func(i int) Color {
		return bar.Children[i].Children[0].Children[1].Shape.Color
	}
	if line(0) != colors.Selected || line(2) != colors.Border {
		t.Errorf("lines = %v %v", line(0), line(2))
	}
	// A disabled tab keeps the baseline at full strength.
	if c := bar.Children[1].Children[0].Children[1].Shape.Color; c != colors.Border {
		t.Errorf("line under the disabled tab = %v", c)
	}
	for i := range 3 {
		s := bar.Children[i].Shape
		if s.Color.A != 0 || s.SizeBorder != 0 || s.Radius != 0 {
			t.Errorf("tab %d is boxed: %v %v %v",
				i, s.Color, s.SizeBorder, s.Radius)
		}
	}
}

// The selected lifted tab reaches past the strip, which clips its bottom
// corners and border away. Also when the whole bar is disabled.
func TestTabBarLiftedOpensDownward(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		bar := tabBarLayout(t, TabBarCfg{
			ID: "bar", Selected: "a", Variant: TabLifted,
			Items: tabBarTestItems(), Disabled: disabled,
		})
		strip, sel := bar.Shape, bar.Children[0].Shape
		over := sel.Y + sel.Height - (strip.Y + strip.Height)
		if !strip.Clip || over < max(sel.Radius, sel.SizeBorder) {
			t.Errorf("disabled=%v: clip=%v over=%v radius=%v",
				disabled, strip.Clip, over, sel.Radius)
		}
		other := bar.Children[2].Shape
		if other.Y+other.Height != strip.Y+strip.Height {
			t.Errorf("disabled=%v: unselected tab does not end the strip",
				disabled)
		}
	}
}

// TabBoxed is the old strip: filled bordered tabs and no baseline filler.
func TestTabBarBoxed(t *testing.T) {
	bar := tabBarLayout(t, TabBarCfg{
		ID: "bar", Variant: TabBoxed, Items: tabBarTestItems(),
	})
	if len(bar.Children) != 3 || bar.Children[0].Shape.SizeBorder == 0 {
		t.Errorf("children = %d, border = %v",
			len(bar.Children), bar.Children[0].Shape.SizeBorder)
	}
}

// tabWidthItems have labels of very different lengths, the widest one
// disabled: a disabled tab counts for TabWidthEqual too.
func tabWidthItems() []TabBarItem {
	return []TabBarItem{
		{ID: "a", Label: "A"},
		{ID: "b", Label: "Longer label", Disabled: true},
		{ID: "c", Label: "Medium"},
	}
}

// By default a tab is as wide as its label needs. TabWidthEqual gives every
// tab the width of the widest one, and the rest of the strip stays empty.
// TabWidthStretch shares the whole strip between the tabs.
func TestTabBarWidth(t *testing.T) {
	for _, v := range []TabVariant{TabUnderline, TabLifted, TabBoxed} {
		widths := func(mode TabWidth) (*Layout, [3]float32) {
			bar := tabBarLayout(t, TabBarCfg{
				ID: "bar", Selected: "a", Variant: v, TabWidth: mode,
				Items: tabWidthItems(),
			})
			var out [3]float32
			for i := range out {
				out[i] = bar.Children[i].Shape.Width
			}
			return bar, out
		}

		_, content := widths(TabWidthContent)
		if content[0] >= content[1] || content[2] >= content[1] {
			t.Errorf("variant %d content widths = %v", v, content)
		}

		bar, equal := widths(TabWidthEqual)
		for i := range equal {
			if !f32AreClose(equal[i], content[1]) {
				t.Errorf("variant %d equal widths = %v, want %v",
					v, equal, content[1])
				break
			}
		}
		last := bar.Children[2].Shape
		if last.X+last.Width >= bar.Shape.X+bar.Shape.Width-1 {
			t.Errorf("variant %d: equal tabs should not fill the strip", v)
		}

		bar, stretch := widths(TabWidthStretch)
		// No filler: the tabs are the whole strip.
		if len(bar.Children) != 3 {
			t.Fatalf("variant %d stretch children = %d", v, len(bar.Children))
		}
		last = bar.Children[2].Shape
		end := bar.Shape.X + bar.Shape.Width -
			bar.Shape.Padding.Right - bar.Shape.SizeBorder
		if !f32AreClose(last.X+last.Width, end) ||
			!f32AreClose(stretch[0], stretch[2]) {
			t.Errorf("variant %d stretch widths = %v, end %v want %v",
				v, stretch, last.X+last.Width, end)
		}
	}
}

// A wider tab centers its label and carries its underline across.
func TestTabBarWidthKeepsContentCentered(t *testing.T) {
	for _, mode := range []TabWidth{TabWidthEqual, TabWidthStretch} {
		bar := tabBarLayout(t, TabBarCfg{
			ID: "bar", Selected: "a", TabWidth: mode, Items: tabWidthItems(),
		})
		tab := bar.Children[0].Shape
		column := &bar.Children[0].Children[0]
		line := column.Children[1].Shape
		text := column.Children[0].Children[0].Shape
		if !f32AreClose(line.Width, tab.Width) {
			t.Errorf("mode %d: line %v, tab %v", mode, line.Width, tab.Width)
		}
		left, right := text.X-tab.X, tab.X+tab.Width-(text.X+text.Width)
		if f32Abs(left-right) > 1 {
			t.Errorf("mode %d: label margins %v and %v", mode, left, right)
		}
	}
}

// manyTabs overflow a 400 wide window.
func manyTabs() []TabBarItem {
	items := make([]TabBarItem, 8)
	for i := range items {
		id := string(rune('a' + i))
		items[i] = TabBarItem{ID: id, Label: "Section " + id}
	}
	return items
}

func tabBarWindow(cfg *TabBarCfg) *Window {
	w := newTestWindow()
	w.windowWidth, w.windowHeight = 400, 300
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill, Content: []View{TabBar(*cfg)},
		})
	})
	return w
}

// inView reports whether a tab of "bar" is wholly inside the strip.
func inView(t *testing.T, w *Window, tab string) bool {
	t.Helper()
	bar, ok := w.layout.FindByID("bar")
	if !ok {
		t.Fatal("bar not found")
	}
	l, ok := bar.FindByID(tabButtonID("bar", tab))
	if !ok {
		t.Fatalf("tab %s not found", tab)
	}
	s := l.Shape
	return s.shapeType != shapeNone && s.X >= bar.Shape.X-0.5 &&
		s.X+s.Width <= bar.Shape.X+bar.Shape.Width+0.5
}

// The default strip scrolls, and a newly selected tab is brought into view,
// in both directions.
func TestTabBarScrollRevealsSelected(t *testing.T) {
	cfg := &TabBarCfg{ID: "bar", Items: manyTabs(), Selected: "a"}
	w := tabBarWindow(cfg)
	if !inView(t, w, "a") || inView(t, w, "h") {
		t.Fatal("setup: only the start should be in view")
	}
	for _, id := range []string{"h", "a"} {
		cfg.Selected = id
		w.TestRender(nil)
		// The scroll is queued by AmendLayout.
		w.flushCommands()
		w.TestRender(nil)
		if !inView(t, w, id) {
			t.Errorf("selected %s is not in view", id)
		}
	}
}

// A bar that starts on a tab past the edge shows it.
func TestTabBarScrollRevealsAtStart(t *testing.T) {
	w := tabBarWindow(&TabBarCfg{ID: "bar", Items: manyTabs(), Selected: "h"})
	w.flushCommands()
	w.TestRender(nil)
	if !inView(t, w, "h") {
		t.Error("selected h is not in view")
	}
}

// Alt+arrow in a TabMenu bar reaches past the tabs in the strip.
func TestTabBarMenuKeyboardReorder(t *testing.T) {
	cfg := &TabBarCfg{
		ID: "bar", Items: manyTabs(), Overflow: TabMenu, Reorderable: true,
		Selected: "h",
	}
	moved, before := "", "unset"
	cfg.OnReorder = func(id, beforeID string, _ EventCtx) {
		moved, before = id, beforeID
	}
	w := tabBarWindow(cfg)
	w.TestRender(nil)
	if err := w.TestKey("bar", KeyLeft, ModAlt); err != nil {
		t.Fatal(err)
	}
	if moved != "h" || before != "g" {
		t.Errorf("moved %q before %q, want h before g", moved, before)
	}
}

// A drag in a TabMenu bar moves among the tabs in the strip. The press selects
// the dragged tab, which releases the room of a selected tab kept past the
// others; the strip must hold still until the drop all the same.
func TestTabBarMenuReorderDrag(t *testing.T) {
	// drag presses the tab "from", moves dx pixels and releases.
	for _, tc := range []struct {
		selected, from string
		dx             float32
		before         string
	}{
		{"a", "a", 1000, "first hidden"},
		{"h", "a", 1000, ""},
		{"h", "h", -1000, "a"},
	} {
		cfg := &TabBarCfg{
			ID: "bar", Items: manyTabs(), Overflow: TabMenu,
			Reorderable: true, Selected: tc.selected,
		}
		moved, before := "", "unset"
		cfg.OnReorder = func(id, beforeID string, _ EventCtx) {
			moved, before = id, beforeID
		}
		cfg.OnSelect = func(id string, _ EventCtx) { cfg.Selected = id }
		w := tabBarWindow(cfg)
		w.TestRender(nil)
		count, _ := w.overflow().Get("bar")

		bar, _ := w.layout.FindByID("bar")
		tab, _ := bar.FindByID(tabButtonID("bar", tc.from))
		startX := tab.Shape.X + tab.Shape.Width/2
		y := tab.Shape.Y + tab.Shape.Height/2
		// A press alone: TestClick would release the button too.
		tab.Shape.events.OnClick(EventCtx{tab, &Event{
			MouseX: tab.Shape.Width / 2, MouseY: tab.Shape.Height / 2,
		}, w})
		w.TestRender(nil)
		w.viewState.mouseLock.MouseMove(EventCtx{
			nil, &Event{MouseX: startX + tc.dx, MouseY: y}, w,
		})
		w.TestRender(nil)

		if got, _ := w.overflow().Get("bar"); got != count {
			t.Errorf("%+v: count changed %d -> %d mid-drag", tc, count, got)
		}
		bar, _ = w.layout.FindByID("bar")
		trigger, ok := bar.FindByID(ScopeID("bar", "overflow"))
		if !ok || trigger.Shape.shapeType == shapeNone {
			t.Fatalf("%+v: no trigger mid-drag", tc)
		}
		if end := trigger.Shape.X + trigger.Shape.Width; end >
			bar.Shape.X+bar.Shape.Width+0.5 {
			t.Errorf("%+v: trigger cut off mid-drag at %v", tc, end)
		}

		w.viewState.mouseLock.MouseUp(EventCtx{nil, &Event{}, w})
		// A drop after the last strip tab goes before the hidden ones,
		// not to the end of the whole list.
		if tc.before == "first hidden" {
			tc.before = cfg.Items[count].ID
		}
		if moved != tc.from || before != tc.before {
			t.Errorf("%+v: moved %q before %q", tc, moved, before)
		}
	}
}

// A TabMenu bar with no tabs shows no trigger.
func TestTabBarMenuEmpty(t *testing.T) {
	for _, v := range []TabVariant{TabUnderline, TabLifted, TabBoxed} {
		w := tabBarWindow(&TabBarCfg{ID: "bar", Overflow: TabMenu, Variant: v})
		bar, _ := w.layout.FindByID("bar")
		trigger, ok := bar.FindByID(ScopeID("bar", "overflow"))
		if ok && trigger.Shape.shapeType != shapeNone {
			t.Errorf("variant %d: trigger shows", v)
		}
	}
}

// A frame without the selected tab does not count as having revealed it.
func TestTabBarRevealRetries(t *testing.T) {
	w := newTestWindow()
	strip := Layout{Shape: &Shape{Width: 100}}
	revealTab("bar", "missing")(EventCtx{&strip, nil, w})
	seen := StateMap[string, tabRevealKey](w, nsTabReveal, capModerate)
	if _, ok := seen.Get("bar"); ok {
		t.Error("the key was recorded without the tab")
	}
}

// TabMenu hides the tabs that do not fit, but never the selected one, and
// the baseline filler ends at the trigger.
func TestTabBarMenuKeepsSelected(t *testing.T) {
	for _, selected := range []string{"a", "e", "h"} {
		cfg := &TabBarCfg{
			ID: "bar", Items: manyTabs(), Selected: selected,
			Overflow: TabMenu,
		}
		w := tabBarWindow(cfg)
		if !inView(t, w, selected) {
			t.Errorf("selected %s is hidden", selected)
		}
		hidden := 0
		for _, item := range cfg.Items {
			if !inView(t, w, item.ID) {
				hidden++
			}
		}
		if hidden == 0 {
			t.Errorf("selected %s: nothing hidden", selected)
		}
		bar, _ := w.layout.FindByID("bar")
		trigger, ok := bar.FindByID(ScopeID("bar", "overflow"))
		if !ok || trigger.Shape.shapeType == shapeNone {
			t.Fatal("no trigger")
		}
		end := trigger.Shape.X + trigger.Shape.Width
		if end > bar.Shape.X+bar.Shape.Width+0.5 {
			t.Errorf("selected %s: trigger is cut off at %v", selected, end)
		}
	}
}

// The menu lists the hidden tabs, and a pick selects one and closes it.
func TestTabBarMenuSelect(t *testing.T) {
	cfg := &TabBarCfg{ID: "bar", Items: manyTabs(), Overflow: TabMenu}
	got := ""
	cfg.OnSelect = func(id string, _ EventCtx) { got = id }
	w := tabBarWindow(cfg)
	if err := w.TestClick(ScopeID("bar", "overflow")); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	if err := w.TestClick(ScopeID("bar", "menu", "h")); err != nil {
		t.Fatal(err)
	}
	if got != "h" {
		t.Errorf("selected = %q, want h", got)
	}
	if StateReadOr(w, nsSelect, "bar", false) {
		t.Error("menu should close")
	}
}

// With room for every tab there is no trigger, and stretched tabs still fill
// the strip.
func TestTabBarMenuHiddenWhenAllFit(t *testing.T) {
	cfg := &TabBarCfg{
		ID: "bar", Items: tabWidthItems(), Overflow: TabMenu,
		TabWidth: TabWidthStretch,
	}
	w := tabBarWindow(cfg)
	bar, _ := w.layout.FindByID("bar")
	trigger, ok := bar.FindByID(ScopeID("bar", "overflow"))
	if ok && trigger.Shape.shapeType != shapeNone {
		t.Error("trigger should be hidden")
	}
	last := bar.Children[2].Shape
	end := bar.Shape.X + bar.Shape.Width -
		bar.Shape.Padding.Right - bar.Shape.SizeBorder
	if !f32AreClose(last.X+last.Width, end) {
		t.Errorf("tabs end at %v, want %v", last.X+last.Width, end)
	}
}

// TabShrink narrows the tabs until all are in the strip, but not below
// MinTabWidth. With room to spare, a tab keeps its own width.
func TestTabBarShrink(t *testing.T) {
	for _, mode := range []TabWidth{
		TabWidthContent, TabWidthEqual, TabWidthStretch,
	} {
		cfg := &TabBarCfg{
			ID: "bar", Items: manyTabs(), Overflow: TabShrink,
			TabWidth: mode, MinTabWidth: 20,
		}
		w := tabBarWindow(cfg)
		for _, item := range cfg.Items {
			if !inView(t, w, item.ID) {
				t.Errorf("mode %d: tab %s is not in the strip", mode, item.ID)
			}
		}
		cfg.MinTabWidth = 70
		w.TestRender(nil)
		bar, _ := w.layout.FindByID("bar")
		if got := bar.Children[0].Shape.Width; got < 70 {
			t.Errorf("mode %d: width %v is below the floor", mode, got)
		}

		cfg.Items = tabWidthItems()
		w.TestRender(nil)
		bar, _ = w.layout.FindByID("bar")
		got := bar.Children[0].Shape.Width
		cfg.Overflow = TabScroll
		w.TestRender(nil)
		bar, _ = w.layout.FindByID("bar")
		if want := bar.Children[0].Shape.Width; !f32AreClose(got, want) {
			t.Errorf("mode %d: roomy shrink width %v, want %v", mode, got, want)
		}
	}
}

// A non-finite TabShrink floor takes the default instead of poisoning
// the layout with NaN. The strip is narrower than eight floors, so the
// floor binds: with a floor of 0 the tabs would shrink past it.
func TestTabBarShrinkNaNFloor(t *testing.T) {
	w := newTestWindow()
	w.windowWidth, w.windowHeight = 250, 300
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill,
			Content: []View{TabBar(TabBarCfg{
				ID: "bar", Items: manyTabs(), Overflow: TabShrink,
				MinTabWidth: float32(math.NaN()),
			})},
		})
	})
	bar, _ := w.layout.FindByID("bar")
	if got := bar.Children[0].Shape.Width; !f32IsFinite(got) || got < defaultMinTabWidth {
		t.Errorf("width %v is not at the default floor %v", got, defaultMinTabWidth)
	}
}

// The scrolling strip is both focused and scrollable. Its keys must still
// move the selection: the scroll handling must not take them first.
func TestTabBarScrollKeysSelect(t *testing.T) {
	cfg := &TabBarCfg{ID: "bar", Items: manyTabs(), Selected: "b"}
	got := ""
	cfg.OnSelect = func(id string, _ EventCtx) { got = id }
	w := tabBarWindow(cfg)
	for key, want := range map[KeyCode]string{
		KeyLeft: "a", KeyRight: "c", KeyHome: "a", KeyEnd: "h",
	} {
		got = ""
		if err := w.TestKey("bar", key, ModNone); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("key %v selected %q, want %q", key, got, want)
		}
	}
}

// tabText returns the text shape of a tab.
func tabText(l *Layout) *Shape {
	if l.Shape.shapeType == shapeText {
		return l.Shape
	}
	for i := range l.Children {
		if s := tabText(&l.Children[i]); s != nil {
			return s
		}
	}
	return nil
}

// A shrunk label ends in an ellipsis and stays inside the tab's padding. The
// tab does not clip, which would leave seams in the baseline. A label with
// room is not changed.
func TestTabBarShrinkEllipsis(t *testing.T) {
	for _, v := range []TabVariant{TabUnderline, TabLifted, TabBoxed} {
		cfg := &TabBarCfg{
			ID: "bar", Items: manyTabs(), Overflow: TabShrink, Variant: v,
		}
		w := tabBarWindow(cfg)
		bar, _ := w.layout.FindByID("bar")
		tab := &bar.Children[1]
		text := tabText(tab)
		want := "Section b"
		got := text.TC.Text
		if head, cut := strings.CutSuffix(got, "…"); !cut ||
			!strings.HasPrefix(want, head) {
			t.Errorf("variant %d: label %q", v, got)
		}
		room := tab.Shape.Width - defaultTabControlStyle.paddingTab.Width()
		if got := w.TextWidth(text.TC.Text, *text.TC.TextStyle); got > room+0.5 {
			t.Errorf("variant %d: label %v wide, room %v", v, got, room)
		}
		if tab.Shape.Clip {
			t.Errorf("variant %d: tab clips", v)
		}
		if got := tab.Shape.A11YRole; got != AccessRoleTabItem ||
			tab.Shape.a11Y.Label != "Section b" {
			t.Errorf("variant %d: a11y label %q", v, tab.Shape.a11Y.Label)
		}

		cfg.Items = tabWidthItems()
		w.TestRender(nil)
		bar, _ = w.layout.FindByID("bar")
		if got := tabText(&bar.Children[2]).TC.Text; got != "Medium" {
			t.Errorf("variant %d: roomy label %q", v, got)
		}
	}
}

func TestEllipsize(t *testing.T) {
	w := &Window{}
	style := TextStyle{Size: 10} // 6 per rune without a measurer
	for _, tc := range []struct {
		in    string
		width float32
		want  string
	}{
		{"Settings", 30, "Sett…"},
		{"Set tings", 30, "Set…"}, // no space before the ellipsis
		{"ééé", 20, "é…"},     // marks stay with their letter
		{"Settings", 0, "…"},
	} {
		if got := ellipsize(tc.in, style, tc.width, w); got != tc.want {
			t.Errorf("ellipsize(%q, %v) = %q, want %q",
				tc.in, tc.width, got, tc.want)
		}
	}
}

func tabHidden(t *testing.T, w *Window, id string) bool {
	t.Helper()
	l, ok := w.layout.FindByID(id)
	return !ok || l.Shape.shapeType == shapeNone
}

// A Splitter sizes its panes a second time, over the same shapes. The second
// pass must start from the whole strip.
func TestTabBarMenuSizedTwice(t *testing.T) {
	w := newTestWindow()
	w.windowWidth, w.windowHeight = 400, 300
	w.TestRender(func(*Window) View {
		return Splitter(SplitterCfg{
			ID: "split",
			First: SplitterPaneCfg{Content: []View{Column(ContainerCfg{
				Sizing: FixedFit, Width: 150,
				Content: []View{TabBar(TabBarCfg{
					ID: "bar", Items: tabBarTestItems()[:1],
					Overflow: TabMenu, Variant: TabBoxed,
				})},
			})}},
		})
	})
	w.TestRender(nil)
	bar := w.ResolveID("bar")[0]
	tab := tabButtonID(bar, tabBarTestItems()[0].ID)
	if tabHidden(t, w, tab) {
		t.Error("the only tab is hidden")
	}
}

// The filler is in the row, so its gap is part of the width.
func TestTabBarMenuFillerGap(t *testing.T) {
	for width := 120; width < 420; width += 3 {
		w := newTestWindow()
		w.windowWidth, w.windowHeight = width, 300
		w.TestRender(func(*Window) View {
			return Column(ContainerCfg{
				Sizing: FillFill, Padding: NoPadding,
				Content: []View{TabBar(TabBarCfg{
					ID: "bar", Items: manyTabs()[:4], Overflow: TabMenu,
					Spacing: SpacingPx(8), Padding: NoPadding,
				})},
			})
		})
		bar, _ := w.layout.FindByID("bar")
		var sum float32
		n := 0
		for i := range bar.Children {
			if s := bar.Children[i].Shape; !skipLayoutChild(s) {
				sum += s.Width
				n++
			}
		}
		trigger, _ := bar.FindByID(ScopeID("bar", "overflow"))
		if trigger.Shape.shapeType == shapeNone {
			continue
		}
		room := bar.Shape.Width - bar.Shape.paddingWidth()
		if got := sum + float32(n-1)*8; got > room+0.5 {
			t.Fatalf("width %v: row %v wide, room %v", width, got, room)
		}
	}
}

// A selected tab that is too wide for the strip gives the trigger its room.
func TestTabBarMenuWideSelected(t *testing.T) {
	for _, v := range []TabVariant{TabUnderline, TabLifted, TabBoxed} {
		w := tabBarWindow(&TabBarCfg{
			ID: "bar", Overflow: TabMenu, Variant: v, Selected: "long",
			Items: []TabBarItem{
				{ID: "long", Label: strings.Repeat("A long label ", 8)},
				{ID: "b", Label: "B"},
			},
		})
		bar, _ := w.layout.FindByID("bar")
		trigger, _ := bar.FindByID(ScopeID("bar", "overflow"))
		end := trigger.Shape.X + trigger.Shape.Width
		if trigger.Shape.shapeType == shapeNone ||
			end > bar.Shape.X+bar.Shape.Width+0.5 {
			t.Errorf("variant %d: trigger ends at %v", v, end)
		}
		tab, _ := bar.FindByID(tabButtonID("bar", "long"))
		if got := tabText(tab).TC.Text; !strings.HasSuffix(got, ellipsis) {
			t.Errorf("variant %d: label %q", v, got)
		}
	}
}

// With room for the selected tab alone, a drag keeps the others hidden.
func TestTabBarMenuDragOnlySelected(t *testing.T) {
	w := newTestWindow()
	w.windowWidth, w.windowHeight = 130, 300
	view := func(*Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill,
			Content: []View{TabBar(TabBarCfg{
				ID: "bar", Items: manyTabs(), Overflow: TabMenu,
				Reorderable: true,
			})},
		})
	}
	w.TestRender(view)
	w.TestRender(nil)
	bar, _ := w.layout.FindByID("bar")
	tab, _ := bar.FindByID(tabButtonID("bar", "a"))
	tab.Shape.events.OnClick(EventCtx{tab, &Event{}, w})
	w.TestRender(nil)
	bar, _ = w.layout.FindByID("bar")
	if _, ok := bar.FindByID(tabButtonID("bar", "b")); ok {
		t.Error("a drag brought back a hidden tab")
	}
}

// A drag in a strip where all tabs fit shows no trigger.
func TestTabBarMenuDragAllFit(t *testing.T) {
	w := tabBarWindow(&TabBarCfg{
		ID: "bar", Items: tabWidthItems(), Overflow: TabMenu,
		Reorderable: true,
	})
	w.TestRender(nil)
	id := tabWidthItems()[0].ID
	bar, _ := w.layout.FindByID("bar")
	tab, _ := bar.FindByID(tabButtonID("bar", id))
	tab.Shape.events.OnClick(EventCtx{tab, &Event{}, w})
	w.TestRender(nil)
	if !tabHidden(t, w, ScopeID("bar", "overflow")) {
		t.Error("trigger shows mid-drag")
	}
}

// Alt+Down opens the list of hidden tabs, and Escape closes it.
func TestTabBarMenuKeyboardOpen(t *testing.T) {
	cfg := &TabBarCfg{ID: "bar", Items: manyTabs(), Overflow: TabMenu}
	w := tabBarWindow(cfg)
	if err := w.TestKey("bar", KeyDown, ModAlt); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	menuID := ScopeID("bar", "menu")
	if !w.IsFocus(menuID) {
		t.Fatalf("focus = %q, want the menu", w.FocusID())
	}
	w.EventFn(&Event{Type: EventKeyDown, KeyCode: KeyEscape})
	w.TestRender(nil)
	if StateReadOr(w, nsSelect, "bar", false) || !w.IsFocus("bar") {
		t.Errorf("after Escape: focus %q", w.FocusID())
	}
}

// An ID that the menu reserves for itself is still a tab.
func TestTabBarMenuReservedID(t *testing.T) {
	items := manyTabs()
	items[7].ID = menuSeparatorID
	got := ""
	cfg := &TabBarCfg{
		ID: "bar", Items: items, Overflow: TabMenu,
		OnSelect: func(id string, _ EventCtx) { got = id },
	}
	w := tabBarWindow(cfg)
	if err := w.TestClick(ScopeID("bar", "overflow")); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	row := ScopeID("bar", "menu", "\x00"+menuSeparatorID)
	if err := w.TestClick(row); err != nil {
		t.Fatal(err)
	}
	if got != menuSeparatorID {
		t.Errorf("selected = %q", got)
	}
}

// A frame with no selected tab forgets the reveal, so the tab is revealed
// again when it comes back.
func TestTabBarRevealForgets(t *testing.T) {
	cfg := &TabBarCfg{ID: "bar", Items: manyTabs(), Selected: "h"}
	w := tabBarWindow(cfg)
	cfg.Items = manyTabs()
	for i := range cfg.Items {
		cfg.Items[i].Disabled = true
	}
	w.TestRender(nil)
	seen := StateMap[string, tabRevealKey](w, nsTabReveal, capModerate)
	if _, ok := seen.Get("bar"); ok {
		t.Error("the record stayed")
	}
}

// The reveal is a position, so a scroll that runs first does not move it.
func TestTabBarRevealAfterOtherScroll(t *testing.T) {
	reveal := func(before float32) float32 {
		cfg := &TabBarCfg{ID: "bar", Items: manyTabs(), Selected: "a"}
		w := tabBarWindow(cfg)
		cfg.Selected = "e"
		w.TestRender(nil)
		if before != 0 {
			// A smooth scroll step that lands before the command.
			w.scrollX().Set("bar", before)
		}
		w.flushCommands()
		return w.scrollX().GetOr("bar", 0)
	}
	if want, got := reveal(0), reveal(-30); got != want {
		t.Errorf("offset %v, want %v", got, want)
	}
}

// A hidden pick on a muted bar is as silent as a visible one.
func TestTabBarMenuMuted(t *testing.T) {
	restoreTheme(t)
	w, spy := soundWindow(t, func(*Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill,
			Content: []View{TabBar(TabBarCfg{
				ID: "bar", Items: manyTabs(), Overflow: TabMenu,
				SoundDisabled: true,
			})},
		})
	})
	w.windowWidth, w.windowHeight = 400, 300
	w.TestRender(nil)
	if err := w.TestClick(ScopeID("bar", "overflow")); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	spy.cues = nil
	if err := w.TestClick(ScopeID("bar", "menu", "h")); err != nil {
		t.Fatal(err)
	}
	wantCues(t, spy)
}

// A custom disabled fill reaches underline and lifted tabs.
func TestTabBarDisabledFill(t *testing.T) {
	fill := RGB(200, 10, 10)
	for _, v := range []TabVariant{TabUnderline, TabLifted} {
		l := tabBarLayout(t, TabBarCfg{
			ID: "bar", Variant: v, Disabled: true, Items: manyTabs(),
			ColorsTab: ColorSet{Disabled: fill},
		})
		tab, _ := l.FindByID(tabButtonID("bar", "b"))
		if tab.Shape.Color != fill {
			t.Errorf("variant %d: fill %v", v, tab.Shape.Color)
		}
	}
}

// A tab wider than the window does not widen the strip.
func TestTabBarMenuStripFitsViewport(t *testing.T) {
	w := tabBarWindow(&TabBarCfg{
		ID: "bar", Overflow: TabMenu,
		Items: []TabBarItem{
			{ID: "long", Label: strings.Repeat("A long label ", 8)},
			{ID: "b", Label: "B"},
		},
	})
	bar, trigger := barAndTrigger(t, w)
	if got := bar.Shape.Width; got > 400 {
		t.Errorf("strip %v wide in a 400 window", got)
	}
	if end := trigger.Shape.X + trigger.Shape.Width; end > 400.5 {
		t.Errorf("trigger ends at %v", end)
	}
}

// The second sizing pass of a Splitter measures a restored view once.
func TestTabBarMenuSizedTwiceWidths(t *testing.T) {
	widths := func(items int) (tab, trigger float32) {
		w := newTestWindow()
		w.windowWidth, w.windowHeight = 400, 300
		w.TestRender(func(*Window) View {
			return Splitter(SplitterCfg{
				ID: "split",
				First: SplitterPaneCfg{Content: []View{TabBar(TabBarCfg{
					ID: "bar", Items: manyTabs()[:items],
					Overflow: TabMenu, Variant: TabBoxed,
				})}},
			})
		})
		w.TestRender(nil)
		bar := w.ResolveID("bar")[0]
		a, _ := w.layout.FindByID(tabButtonID(bar, "a"))
		l, _ := w.layout.FindByID(ScopeID(bar, "overflow"))
		return a.Shape.Width, l.Shape.Width
	}
	plain := tabBarWindow(&TabBarCfg{
		ID: "bar", Items: manyTabs(), Overflow: TabMenu, Variant: TabBoxed,
	})
	a, _ := plain.layout.FindByID(tabButtonID("bar", "a"))
	l, _ := plain.layout.FindByID(ScopeID("bar", "overflow"))
	tab, trigger := widths(8)
	if tab != a.Shape.Width || trigger != l.Shape.Width {
		t.Errorf("tab %v trigger %v, want %v %v",
			tab, trigger, a.Shape.Width, l.Shape.Width)
	}
}

// With every tab in the strip, a drop keeps the gap it showed, also next to a
// disabled tab.
func TestTabBarMenuDropAllFit(t *testing.T) {
	var before string
	items := tabBarTestItems()[:0]
	for _, id := range []string{"a", "b", "c", "d"} {
		items = append(items, TabBarItem{ID: id, Label: id, Disabled: id == "b"})
	}
	w := tabBarWindow(&TabBarCfg{
		ID: "bar", Items: items, Overflow: TabMenu, Reorderable: true,
		OnReorder: func(_, beforeID string, _ EventCtx) { before = beforeID },
	})
	w.TestRender(nil)
	dragTab(t, w, "d", "c")
	if before != "c" {
		t.Errorf("before %q, want c", before)
	}
}

// dragTab drags the tab "from" onto the left half of the tab "to".
func dragTab(t *testing.T, w *Window, from, to string) {
	t.Helper()
	bar, _ := w.layout.FindByID("bar")
	src, _ := bar.FindByID(tabButtonID("bar", from))
	dst, _ := bar.FindByID(tabButtonID("bar", to))
	x := dst.Shape.X + dst.Shape.Width/4
	y := src.Shape.Y + src.Shape.Height/2
	src.Shape.events.OnClick(EventCtx{src, &Event{
		MouseX: src.Shape.Width / 2, MouseY: src.Shape.Height / 2,
	}, w})
	w.TestRender(nil)
	w.viewState.mouseLock.MouseMove(EventCtx{
		nil, &Event{MouseX: x, MouseY: y}, w,
	})
	w.TestRender(nil)
	w.viewState.mouseLock.MouseUp(EventCtx{nil, &Event{}, w})
}

// A drop goes against the order of the tabs at the release, not at the press.
func TestTabBarMenuDropAfterItemsChange(t *testing.T) {
	var before string
	cfg := &TabBarCfg{
		ID: "bar", Items: manyTabs(), Overflow: TabMenu, Reorderable: true,
	}
	cfg.OnReorder = func(_, beforeID string, _ EventCtx) { before = beforeID }
	w := tabBarWindow(cfg)
	w.TestRender(nil)
	count, _ := w.overflow().Get("bar")
	bar, _ := w.layout.FindByID("bar")
	tab, _ := bar.FindByID(tabButtonID("bar", "a"))
	startX := tab.Shape.X + tab.Shape.Width/2
	y := tab.Shape.Y + tab.Shape.Height/2
	tab.Shape.events.OnClick(EventCtx{tab, &Event{
		MouseX: tab.Shape.Width / 2, MouseY: tab.Shape.Height / 2,
	}, w})
	w.TestRender(nil)
	w.viewState.mouseLock.MouseMove(EventCtx{
		nil, &Event{MouseX: startX + 1000, MouseY: y}, w,
	})
	cfg.Items = manyTabs()
	cfg.Items[count].ID = "x"
	w.TestRender(nil)
	w.viewState.mouseLock.MouseUp(EventCtx{nil, &Event{}, w})
	if before != "x" {
		t.Errorf("before %q, want x", before)
	}
}

// A drag keeps a narrowed tab narrow.
func TestTabBarMenuDragKeepsCap(t *testing.T) {
	w := tabBarWindow(&TabBarCfg{
		ID: "bar", Overflow: TabMenu, Reorderable: true, Selected: "long",
		Items: []TabBarItem{
			{ID: "a", Label: "A"},
			{ID: "long", Label: strings.Repeat("A long label ", 8)},
			{ID: "c", Label: strings.Repeat("Another one ", 8)},
		},
	})
	w.TestRender(nil)
	bar, _ := w.layout.FindByID("bar")
	tab, _ := bar.FindByID(tabButtonID("bar", "a"))
	tab.Shape.events.OnClick(EventCtx{tab, &Event{}, w})
	w.TestRender(nil)
	bar, trigger := barAndTrigger(t, w)
	if trigger.Shape.shapeType == shapeNone {
		t.Fatal("no trigger mid-drag")
	}
	if end := trigger.Shape.X + trigger.Shape.Width; end >
		bar.Shape.X+bar.Shape.Width+0.5 {
		t.Errorf("trigger ends at %v mid-drag", end)
	}
}

// A label that is one long cluster is not cut inside it.
func TestEllipsizeLongCluster(t *testing.T) {
	w := &Window{}
	in := "e" + strings.Repeat("́", 100)
	if got := ellipsize(in, TextStyle{Size: 10}, 120, w); got != ellipsis {
		t.Errorf("got %d bytes", len(got))
	}
}

// The keyboard does not reach a disabled tab in the overflow menu.
func TestTabBarMenuKeyboardSkipsDisabled(t *testing.T) {
	items := manyTabs()
	for i := 1; i < len(items)-1; i++ {
		items[i].Disabled = true
	}
	items[0].ID = "a"
	got := ""
	cfg := &TabBarCfg{
		ID: "bar", Items: items, Overflow: TabMenu,
		OnSelect: func(id string, _ EventCtx) { got = id },
	}
	w := tabBarWindow(cfg)
	if err := w.TestKey("bar", KeyDown, ModAlt); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	w.EventFn(&Event{Type: EventKeyDown, KeyCode: KeyEnter})
	if got != "h" {
		t.Errorf("selected %q, want h", got)
	}
}

// A resize that moves tabs closes the menu and keeps focus on the strip.
func TestTabBarMenuResizeKeepsFocus(t *testing.T) {
	w := tabBarWindow(&TabBarCfg{ID: "bar", Items: manyTabs(), Overflow: TabMenu})
	if err := w.TestKey("bar", KeyDown, ModAlt); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	w.windowWidth = 250
	w.TestRender(nil)
	w.flushCommands()
	w.TestRender(nil)
	if !w.IsFocus("bar") {
		t.Errorf("focus = %q", w.FocusID())
	}
}

// Menu row IDs stay distinct for any tab IDs.
func TestTabBarMenuRowIDsDistinct(t *testing.T) {
	items := manyTabs()
	items[6].ID = menuSeparatorID
	items[7].ID = "\x00" + menuSeparatorID
	w := tabBarWindow(&TabBarCfg{ID: "bar", Items: items, Overflow: TabMenu})
	if err := w.TestClick(ScopeID("bar", "overflow")); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
}

// The selected lifted tab of a disabled bar takes the configured fill.
func TestTabBarDisabledFillSelectedLifted(t *testing.T) {
	fill := RGB(200, 10, 10)
	l := tabBarLayout(t, TabBarCfg{
		ID: "bar", Variant: TabLifted, Disabled: true, Items: manyTabs(),
		ColorsTab: ColorSet{Disabled: fill},
	})
	tab, _ := l.FindByID(tabButtonID("bar", "a"))
	if tab.Shape.Color != fill {
		t.Errorf("fill %v", tab.Shape.Color)
	}
}

// A shrunk label in a Splitter is cut from its full text by the second pass,
// not from what the first pass left.
func TestTabBarShrinkSizedTwice(t *testing.T) {
	w := newTestWindow()
	w.windowWidth, w.windowHeight = 400, 300
	w.TestRender(func(*Window) View {
		return Splitter(SplitterCfg{
			ID: "split",
			First: SplitterPaneCfg{Content: []View{TabBar(TabBarCfg{
				ID: "bar", Items: tabWidthItems(), Overflow: TabShrink,
				Variant: TabBoxed,
			})}},
		})
	})
	w.TestRender(nil)
	bar := w.ResolveID("bar")[0]
	tab, _ := w.layout.FindByID(tabButtonID(bar, tabWidthItems()[0].ID))
	if got := tabText(tab).TC.Text; got != tabWidthItems()[0].Label {
		t.Errorf("label %q, want %q", got, tabWidthItems()[0].Label)
	}
}

// barAndTrigger returns the strip "bar" and its overflow trigger. A test that
// measures the trigger must not pass because there is none.
func barAndTrigger(t *testing.T, w *Window) (bar, trigger *Layout) {
	t.Helper()
	bar, ok := w.layout.FindByID("bar")
	if !ok {
		t.Fatal("bar not found")
	}
	if trigger, ok = bar.FindByID(ScopeID("bar", "overflow")); !ok {
		t.Fatal("trigger not found")
	}
	return bar, trigger
}

// A screen reader's activate on a reorderable tab selects it and starts no
// drag: the press has no button held, so a drag would keep the mouse lock.
func TestTabBarA11yPressStartsNoDrag(t *testing.T) {
	cfg := &TabBarCfg{ID: "bar", Items: tabBarTestItems(), Reorderable: true}
	got := ""
	cfg.OnSelect = func(id string, _ EventCtx) { got = id }
	w := tabBarWindow(cfg)
	bar, _ := w.layout.FindByID("bar")
	tab, _ := bar.FindByID(tabButtonID("bar", "c"))
	tab.Shape.events.OnClick(EventCtx{
		tab, &Event{Type: EventMouseDown, a11yPress: true}, w})
	if got != "c" {
		t.Errorf("selected %q, want c", got)
	}
	if d := dragReorderGet(w, "bar"); d.started || d.active {
		t.Error("a11y press started a drag")
	}
}

// An idle frame drops the tab order an earlier drag stored, so a later
// drag released before its next frame reads the order its press saw.
func TestTabBarIdleDropsDragOrder(t *testing.T) {
	w := tabBarWindow(&TabBarCfg{
		ID: "bar", Items: manyTabs(), Overflow: TabMenu, Reorderable: true,
	})
	StateMap[string, []string](w, nsTabOrder, capModerate).
		Set("bar", []string{"stale"})
	w.TestRender(nil)
	if _, ok := StateMap[string, []string](
		w, nsTabOrder, capModerate).Get("bar"); ok {
		t.Error("idle frame kept the order of an earlier drag")
	}
}
