package gui

import (
	"strconv"
	"strings"
	"testing"
)

func TestComboboxClosedLayout(t *testing.T) {
	w := &Window{}
	v := Combobox(ComboboxCfg{
		ID:          "cb1",
		Value:       "Apple",
		Items:       []string{"Apple", "Banana", "Cherry"},
		Placeholder: "Pick fruit",
		OnSelect:    func(_ string, ctx EventCtx) {},
	})
	layout := generateViewLayout(v, w)
	if layout.Shape.ID != "cb1" {
		t.Errorf("ID = %q", layout.Shape.ID)
	}
	if layout.Shape.shapeType != shapeRectangle {
		t.Errorf("type = %d", layout.Shape.shapeType)
	}
}

func TestComboboxOpenLayout(t *testing.T) {
	w := &Window{}
	// Pre-set open state.
	ss := StateMap[string, bool](w, nsCombobox, capModerate)
	ss.Set("cb-open", true)

	v := Combobox(ComboboxCfg{
		ID:       "cb-open",
		Items:    []string{"A", "B", "C"},
		OnSelect: func(_ string, ctx EventCtx) {},
	})
	layout := generateViewLayout(v, w)
	// Should have children (input, spacer, arrow, dropdown).
	if len(layout.Children) < 3 {
		t.Errorf("children = %d, want >= 3", len(layout.Children))
	}
}

// The dropdown's keyboard-highlighted row paints the subtle wash,
// so its label keeps the body color; the other rows keep it too
// (visual-refresh §4.3).
func TestComboboxDropdownHighlightedTextColor(t *testing.T) {
	w := &Window{}
	ss := StateMap[string, bool](w, nsCombobox, capModerate)
	ss.Set("cb-sel-text", true)
	sh := StateMap[string, int](w, nsComboboxHighlight, capModerate)
	sh.Set("cb-sel-text", 1)

	v := Combobox(ComboboxCfg{
		ID:       "cb-sel-text",
		Items:    []string{"A", "B", "C"},
		OnSelect: func(_ string, ctx EventCtx) {},
	})
	layout := generateViewLayout(v, w)
	if len(layout.Children) < 3 {
		t.Fatalf("children = %d, want >= 3", len(layout.Children))
	}
	// The highlighted row paints the subtle wash, so its label keeps
	// the body color — a tint needs no paired foreground
	// (visual-refresh §4.3).
	if got := textColorOf(t, w, v, "B"); !got.Eq(defaultTextStyle.Color) {
		t.Errorf("highlighted row color = %v, want body %v",
			got, defaultTextStyle.Color)
	}
	if got := textColorOf(t, w, v, "A"); !got.Eq(defaultTextStyle.Color) {
		t.Errorf("plain row color = %v, want body %v",
			got, defaultTextStyle.Color)
	}
}

func TestComboboxOpenClose(t *testing.T) {
	w := &Window{}
	comboboxOpen("test-oc", "", w)
	isOpen := StateReadOr(w, nsCombobox, "test-oc", false)
	if !isOpen {
		t.Error("expected open")
	}
	comboboxClose("test-oc", w)
	isOpen = StateReadOr(w, nsCombobox, "test-oc", false)
	if isOpen {
		t.Error("expected closed")
	}
}

func TestComboboxKeyDownOpenClose(t *testing.T) {
	w := &Window{}
	called := ""
	onSel := func(id string, ctx EventCtx) { called = id }

	// Open via Enter.
	e := &Event{KeyCode: KeyEnter}
	comboboxOnKeyDown("cb-kd", onSel, "", []string{"x", "y"}, "", 0, 0, e, w)
	if !StateReadOr(w, nsCombobox, "cb-kd", false) {
		t.Error("enter should open")
	}

	// Select via Enter.
	e = &Event{KeyCode: KeyEnter}
	comboboxOnKeyDown("cb-kd", onSel, "", []string{"x", "y"}, "", 0, 0, e, w)
	if called != "x" {
		t.Errorf("selected = %q, want x", called)
	}
}

func TestComboboxKeyNavScrolls(t *testing.T) {
	w := &Window{}
	idScroll := "77"
	rowH := float32(26)
	listH := float32(187)
	ids := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"}
	onSel := func(_ string, ctx EventCtx) {}

	// Open the combobox.
	comboboxOpen("cb-nav", "", w)

	// Navigate down 8 times (past visible ~7 items).
	for range 8 {
		e := &Event{KeyCode: KeyDown}
		comboboxOnKeyDown("cb-nav", onSel, "", ids, idScroll, rowH, listH, e, w)
	}

	hl := StateReadOr(w, nsComboboxHighlight, "cb-nav", -1)
	if hl != 8 {
		t.Fatalf("highlight = %d, want 8", hl)
	}

	sy, _ := w.scrollY().Get(idScroll)
	if sy >= 0 {
		t.Fatalf("scrollY = %f, want negative (scrolled down)", sy)
	}
}

func TestComboboxDefaults(t *testing.T) {
	cfg := ComboboxCfg{}
	applyComboboxDefaults(&cfg)
	if cfg.MaxDropdownHeight != 200 {
		t.Errorf("max dropdown = %f", cfg.MaxDropdownHeight)
	}
	// The theme states the field floor now; the old 75 was a literal
	// in ThemeMaker that made Combobox disagree with Input.
	if cfg.MinWidth != guiTheme.SizeFieldMinWidth {
		t.Errorf("min width = %f", cfg.MinWidth)
	}
	// Uncapped: a labelled Combobox given FillFit must be able to
	// fill its row, which the old MaxWidth 200 silently defeated.
	if cfg.MaxWidth != 0 {
		t.Errorf("max width = %f, want uncapped", cfg.MaxWidth)
	}
}

func TestScrollEnsureVisible(t *testing.T) {
	w := &Window{}
	idScroll := "50"
	rowH := float32(26)
	listH := float32(187)

	// Initially scrollY = 0. Item 7: bottom = 208 > 187. Should scroll.
	scrollEnsureVisible(idScroll, 7, rowH, listH, w)
	sy, _ := w.scrollY().Get(idScroll)
	if sy >= 0 {
		t.Errorf("expected negative scrollY, got %f", sy)
	}
	want := -(float32(8)*rowH - listH) // -(208-187) = -21
	if sy != want {
		t.Errorf("scrollY = %f, want %f", sy, want)
	}

	// Scroll back up to item 0.
	scrollEnsureVisible(idScroll, 0, rowH, listH, w)
	sy, _ = w.scrollY().Get(idScroll)
	if sy != 0 {
		t.Errorf("scrollY = %f, want 0", sy)
	}
}

func TestComboboxBackspaceNotDelete(t *testing.T) {
	w := &Window{}
	id := "cb-del"

	// Open and set a query.
	comboboxOpen(id, "", w)
	sq := StateMap[string, string](w, nsComboboxQuery, capModerate)
	sq.Set(id, "abc")

	// Delete key should not remove characters.
	e := &Event{KeyCode: KeyDelete}
	comboboxOnKeyDown(id, nil, "", []string{"a"}, "", 0, 0, e, w)
	q, _ := sq.Get(id)
	if q != "abc" {
		t.Errorf("Delete modified query: got %q, want abc", q)
	}

	// Backspace should remove the last character.
	e = &Event{KeyCode: KeyBackspace}
	comboboxOnKeyDown(id, nil, "", []string{"a"}, "", 0, 0, e, w)
	q, _ = sq.Get(id)
	if q != "ab" {
		t.Errorf("Backspace: got %q, want ab", q)
	}
}

func TestScrollEnsureVisibleSurvivesPipeline(t *testing.T) {
	w := &Window{}
	idScroll := "60"
	rowH := float32(26)
	listH := float32(187)

	// Set scroll state (simulates scrollEnsureVisible after key nav).
	scrollEnsureVisible(idScroll, 7, rowH, listH, w)
	want := -(float32(8)*rowH - listH) // -21

	// Build a layout tree mimicking the dropdown Column.
	// 10 children at 26px each = 260px total content.
	children := make([]Layout, 10)
	for i := range children {
		children[i] = Layout{Shape: &Shape{
			Height:    rowH,
			shapeType: shapeRectangle,
			Sizing:    FillFixed,
		}}
	}
	dropdown := Layout{
		Shape: &Shape{
			Scrollable: true,
			ID:         idScroll,
			Height:     200, // MaxHeight clamped
			Axis:       axisTopToBottom,
			Padding:    NewPadding(5, 5, 5, 5),
			SizeBorder: 1.5,
		},
		Children: children,
	}

	// Run the scroll offset adjustment.
	layoutAdjustScrollOffsets(&dropdown, w)

	sy, _ := w.scrollY().Get(idScroll)
	if sy != want {
		t.Fatalf("scrollY after pipeline = %f, want %f", sy, want)
	}
}

func TestScrollPositionsShiftChildren(t *testing.T) {
	w := &Window{}
	idScroll := "61"
	rowH := float32(26)

	// Set scroll state to -21 (scrolled down).
	sm := w.scrollY()
	sm.Set(idScroll, -21)

	// Build dropdown layout.
	children := make([]Layout, 10)
	for i := range children {
		children[i] = Layout{Shape: &Shape{
			Height:    rowH,
			shapeType: shapeRectangle,
			Sizing:    FillFixed,
		}}
	}
	dropdown := Layout{
		Shape: &Shape{
			Scrollable: true,
			ID:         idScroll,
			Height:     200,
			Axis:       axisTopToBottom,
			Padding:    NewPadding(5, 5, 5, 5),
			SizeBorder: 1.5,
		},
		Children: children,
	}

	layoutAdjustScrollOffsets(&dropdown, w)
	layoutPositions(&dropdown, 0, 0, w)

	// First child Y should be negative (shifted up by scroll).
	firstY := dropdown.Children[0].Shape.Y
	expectedFirstY := float32(5 + 1.5 - 21) // paddingTop + sizeBorder + scrollY
	if firstY != expectedFirstY {
		t.Fatalf("first child Y = %f, want %f", firstY, expectedFirstY)
	}
}

func TestListCoreRowHeightEstimate(t *testing.T) {
	w := &Window{}
	items := []listCoreItem{{ID: "a", Label: "Test"}}
	cfg := listCoreCfg{
		TextStyle:   defaultTextStyle,
		PaddingItem: PaddingSmall,
	}
	views := listCoreViews(items, cfg, 0, 0, -1, nil, 26)
	if len(views) == 0 {
		t.Fatal("no views")
	}
	layout := generateViewLayout(views[0], w)
	layoutWidths(&layout)
	layoutHeights(&layout)
	est := listCoreRowHeightEstimate(defaultTextStyle, PaddingSmall, w)
	actual := layout.Shape.Height
	if est != actual {
		t.Errorf("estimate=%f, actual=%f", est, actual)
	}

	// With a measurer the estimate must track FontHeight, not the
	// 1.4em fallback — the fix that made virtualization spacers match
	// what actually arranges on screen.
	w.textMeasurer = &stubTextMeasurer{fontHeight: 20}
	layout = generateViewLayout(views[0], w)
	layoutWidths(&layout)
	layoutHeights(&layout)
	est = listCoreRowHeightEstimate(defaultTextStyle, PaddingSmall, w)
	actual = layout.Shape.Height
	want := float32(20) + PaddingSmall.Height()
	if est != want {
		t.Errorf("with measurer estimate=%f, want %f", est, want)
	}
	if actual != est {
		t.Errorf("with measurer actual=%f, estimate=%f", actual, est)
	}
}

func TestComboboxScrollEndToEnd(t *testing.T) {
	w := &Window{}
	w.windowWidth = 800
	w.windowHeight = 600

	idScroll := ScopeID("cb-e2e", "dropdown")
	options := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J"}

	// Open the combobox.
	comboboxOpen("cb-e2e", "", w)

	// Navigate down 8 times to trigger scroll.
	for range 8 {
		e := &Event{KeyCode: KeyDown}
		comboboxOnKeyDown("cb-e2e", func(_ string, ctx EventCtx) {},
			"", options, idScroll, 26, 187, e, w)
	}

	// Verify scroll state was set.
	syBefore, _ := w.scrollY().Get(idScroll)
	if syBefore >= 0 {
		t.Fatalf("scrollY before = %f, want negative", syBefore)
	}

	// Generate the layout (simulates next frame).
	v := Combobox(ComboboxCfg{
		ID:       "cb-e2e",
		Items:    options,
		OnSelect: func(_ string, ctx EventCtx) {},
	})
	layout := generateViewLayout(v, w)

	// Set parent pointers like layoutArrange does. Identities need no
	// pass: generateViewLayout above stamped them, so the dropdown
	// already carries the join of the combobox's ID with its
	// "dropdown" leaf.
	layoutParents(&layout, nil)

	// Extract float (dropdown) like layoutArrange does.
	var floats []*Layout
	layoutRemoveFloatingLayouts(&layout, nil, &floats)
	if len(floats) == 0 {
		t.Fatal("no floats extracted")
	}

	// Find the dropdown float (has IDScroll).
	var dropdown *Layout
	for _, f := range floats {
		if f.Shape.Scrollable && f.Shape.idKey() == idScroll {
			dropdown = f
			break
		}
	}
	if dropdown == nil {
		t.Fatal("dropdown float not found")
	}

	// Run pipeline on the float like the real renderer does.
	layoutPipeline(dropdown, w)

	// Check scroll state survived pipeline.
	syAfter, _ := w.scrollY().Get(idScroll)
	t.Logf("scrollY: before=%f, after=%f, dropdownH=%f, contentH=%f",
		syBefore, syAfter, dropdown.Shape.Height,
		contentHeight(dropdown))

	if syAfter >= 0 {
		t.Fatalf("scrollY after pipeline = %f, want negative (clamped to 0!)", syAfter)
	}

	// Verify children are positioned with scroll offset.
	if len(dropdown.Children) < 2 {
		t.Fatalf("dropdown children = %d", len(dropdown.Children))
	}
	// With scroll, the first non-overdraw child's Y should be < dropdown.Shape.Y + padding.
	for i, c := range dropdown.Children {
		if !c.Shape.OverDraw {
			t.Logf("child[%d] Y=%f, dropdown Y=%f", i, c.Shape.Y, dropdown.Shape.Y)
			break
		}
	}
}

func TestComboboxItemsCacheInvalidatesOnOptionsChange(t *testing.T) {
	w := &Window{}
	id := "cb-cache"
	ss := StateMap[string, bool](w, nsCombobox, capModerate)
	ss.Set(id, true)

	v := Combobox(ComboboxCfg{
		ID:       id,
		Items:    []string{"A"},
		OnSelect: func(_ string, ctx EventCtx) {},
	})
	_ = generateViewLayout(v, w)

	cm := StateMapRead[string, *comboboxItemsCache](w, nsComboboxItems)
	if cm == nil {
		t.Fatal("expected combobox items cache map")
	}
	cache, ok := cm.Get(id)
	if !ok || cache == nil {
		t.Fatal("expected combobox cache entry")
	}
	if got := len(cache.items); got != 1 {
		t.Fatalf("cache items len = %d, want 1", got)
	}

	v = Combobox(ComboboxCfg{
		ID:       id,
		Items:    []string{"A", "B"},
		OnSelect: func(_ string, ctx EventCtx) {},
	})
	_ = generateViewLayout(v, w)
	cache, _ = cm.Get(id)
	if got := len(cache.items); got != 2 {
		t.Fatalf("cache items len = %d, want 2", got)
	}
}

// A value wider than MaxWidth must not push the disclosure arrow past
// the field's right edge: the label shrinks and clips, the arrow stays
// inside the border.
func TestComboboxLongValueKeepsArrowInside(t *testing.T) {
	w := &Window{}
	w.windowWidth = 800
	w.windowHeight = 600
	w.textMeasurer = &stubTextMeasurer{charWidth: 8, fontHeight: 16}

	const maxW float32 = 200
	v := Combobox(ComboboxCfg{
		ID:       "cb-long",
		Value:    "Atlanta, United States (Clouvider) — a very long label",
		Items:    []string{"Atlanta, United States (Clouvider)"},
		MinWidth: maxW,
		MaxWidth: maxW,
	})
	layout := generateViewLayout(v, w)
	layoutWidths(&layout)
	layoutHeights(&layout)
	layoutFillWidths(&layout, nil)
	layoutFillHeights(&layout, nil)
	layoutPositions(&layout, 0, 0, w)

	if layout.Shape.Width > maxW {
		t.Fatalf("field width = %f, want <= %f", layout.Shape.Width, maxW)
	}
	right := layout.Shape.X + layout.Shape.Width
	// The arrow is the last non-floating child of the field row.
	for i := range layout.Children {
		c := &layout.Children[i]
		if c.Shape.X+c.Shape.Width > right {
			t.Errorf("child %d spills past field: x=%f w=%f right=%f",
				i, c.Shape.X, c.Shape.Width, right)
		}
	}
}

// comboboxBlurView is a form with an input and a combobox, the shape
// of the report in issue #1150. The input sits above the combobox so
// the dropdown, which floats below the field, cannot cover the point
// TestClick presses.
func comboboxBlurView(w *Window) View {
	return Column(ContainerCfg{
		Sizing: FillFill,
		Content: []View{
			Input(InputCfg{ID: "name"}),
			Combobox(ComboboxCfg{
				ID:    "cb",
				Items: []string{"alpha", "beta", "gamma"},
			}),
		},
	})
}

// A press on another focusable widget moves focus off the combobox;
// the dropdown must close with it rather than float over the form
// (issue #1150).
func TestComboboxClosesWhenFocusMoves(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(comboboxBlurView)

	if err := w.TestClick("cb"); err != nil {
		t.Fatalf("TestClick(cb): %v", err)
	}
	if !StateReadOr(w, nsCombobox, "cb", false) {
		t.Fatal("click on the field should open the dropdown")
	}

	if err := w.TestClick("name"); err != nil {
		t.Fatalf("TestClick(name): %v", err)
	}
	if !w.IsFocus("name") {
		t.Fatalf("focus = %q, want name", w.FocusID())
	}
	if StateReadOr(w, nsCombobox, "cb", false) {
		t.Error("dropdown still open after focus moved to the input")
	}
	if _, ok := w.TestRender(nil).findByID(ScopeID("cb", "dropdown")); ok {
		t.Error("dropdown still in the layout after focus moved")
	}
}

// A FocusDisabled field never holds focus, so the blur dismiss must
// skip it, or the dropdown would close the frame after it opened. A
// focusable field without focus closes.
func TestComboboxAmendLayoutSkipsUnfocusable(t *testing.T) {
	for _, tc := range []struct {
		name      string
		focusable bool
		wantOpen  bool
	}{
		{"focus-disabled stays open", false, true},
		{"focusable without focus closes", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := &Window{}
			comboboxOpen("cb", "", w)
			ly := &Layout{Shape: &Shape{ID: "cb", Focusable: tc.focusable}}
			dropdownBlurAmend("cb", true, nil, comboboxClose)(EventCtx{ly, nil, w})
			if got := StateReadOr(w, nsCombobox, "cb", false); got != tc.wantOpen {
				t.Errorf("open = %v, want %v", got, tc.wantOpen)
			}
		})
	}
}

// A press on the dropdown's scrollbar must not count as focus leaving
// the field: the scrollbar consumes the press, so the window keeps
// focus where it is and the dropdown stays open (issue #1150).
func TestComboboxScrollbarPressKeepsOpen(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	items := make([]string, 40)
	for i := range items {
		items[i] = "item" + strconv.Itoa(i)
	}
	w.TestRender(func(w *Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill,
			Content: []View{Combobox(ComboboxCfg{
				ID:    "cb",
				Items: items,
			})},
		})
	})
	if err := w.TestClick("cb"); err != nil {
		t.Fatalf("TestClick(cb): %v", err)
	}
	dd, ok := w.TestRender(nil).findByID(ScopeID("cb", "dropdown"))
	if !ok {
		t.Fatal("dropdown not in the layout after open")
	}
	// The vertical bar: the list scrolls up and down. The horizontal bar
	// has nothing to scroll and passes a press on to the row under it.
	var bar *Layout
	for i := range dd.Children {
		c := &dd.Children[i]
		if c.Shape.scrollbarOrientation == ScrollbarVertical &&
			c.Shape.Width > 0 && c.Shape.Height > 0 {
			bar = c
			break
		}
	}
	if bar == nil {
		t.Fatal("dropdown has no scrollbar to press")
	}
	down := Event{
		Type: EventMouseDown, MouseButton: MouseLeft,
		MouseX: bar.Shape.X + bar.Shape.Width/2,
		MouseY: bar.Shape.Y + bar.Shape.Height/2,
	}
	w.EventFn(&down)
	w.settle()
	if !down.IsHandled {
		t.Fatal("scrollbar did not handle the press; test aimed wrong")
	}
	if !w.IsFocus("cb") {
		t.Errorf("focus = %q, want cb", w.FocusID())
	}
	if !StateReadOr(w, nsCombobox, "cb", false) {
		t.Error("dropdown closed on a scrollbar press")
	}
}

// A closed field takes the focus-ring amend as is, with no wrapper,
// and an open one survives an amend call with no layout or shape.
func TestComboboxAmendLayoutClosedAndNil(t *testing.T) {
	if got := dropdownBlurAmend("cb", false, nil, comboboxClose); got != nil {
		t.Error("closed field with no ring should get a nil amend")
	}
	w := &Window{}
	comboboxOpen("cb", "", w)
	amend := dropdownBlurAmend("cb", true, nil, comboboxClose)
	amend(EventCtx{nil, nil, w})
	amend(EventCtx{&Layout{}, nil, w})
	if !StateReadOr(w, nsCombobox, "cb", false) {
		t.Error("amend with no layout or shape closed the dropdown")
	}
}

// comboboxTextShape finds the text shape that reads text, so a test
// can press the dropdown row that shows it.
func comboboxTextShape(layout *Layout, text string) *Shape {
	if s := layout.Shape; s != nil && s.TC != nil && s.TC.Text == text {
		return s
	}
	for i := range layout.Children {
		if s := comboboxTextShape(&layout.Children[i], text); s != nil {
			return s
		}
	}
	return nil
}

// A click opens a combobox and a row press picks, and focus ends where
// it should: on the field for a focusable combobox, on the widget that
// held it for a FocusDisabled one (#1183). "first" comes before "text"
// so a focus that fell back to the first tab stop cannot pass.
func TestComboboxOpenAndPickKeepFocus(t *testing.T) {
	for _, tc := range []struct {
		name          string
		focusDisabled bool
		wantFocus     string
	}{
		{"focusable", false, "cb"},
		{"focus-disabled", true, "text"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := NewTestWindow(t, WindowCfg{})
			picked := ""
			w.TestRender(func(*Window) View {
				return Column(ContainerCfg{
					Sizing: FillFill,
					Content: []View{
						Input(InputCfg{ID: "first"}),
						Input(InputCfg{ID: "text"}),
						Combobox(ComboboxCfg{
							ID:            "cb",
							Items:         []string{"alpha", "beta"},
							FocusDisabled: tc.focusDisabled,
							OnSelect:      func(s string, _ EventCtx) { picked = s },
						}),
					},
				})
			})
			if err := w.TestClick("text"); err != nil {
				t.Fatalf("TestClick(text): %v", err)
			}
			if err := w.TestClick("cb"); err != nil {
				t.Fatalf("TestClick(cb): %v", err)
			}
			if !StateReadOr(w, nsCombobox, "cb", false) {
				t.Fatal("click did not open the combobox")
			}
			dd, ok := w.TestRender(nil).findByID(ScopeID("cb", "dropdown"))
			if !ok {
				t.Fatal("dropdown not in the layout after the click")
			}
			if !w.IsFocus(tc.wantFocus) {
				t.Errorf("focus = %q after opening, want %s",
					w.FocusID(), tc.wantFocus)
			}

			s := comboboxTextShape(dd, "beta")
			if s == nil {
				t.Fatal("no beta row in the dropdown")
			}
			x, y := s.X+s.Width/2, s.Y+s.Height/2
			down := Event{
				Type: EventMouseDown, MouseButton: MouseLeft, MouseX: x, MouseY: y,
			}
			w.EventFn(&down)
			up := Event{
				Type: EventMouseUp, MouseButton: MouseLeft, MouseX: x, MouseY: y,
			}
			w.EventFn(&up)
			w.settle()

			if picked != "beta" {
				t.Errorf("picked = %q, want beta", picked)
			}
			if StateReadOr(w, nsCombobox, "cb", false) {
				t.Error("dropdown still open after the pick")
			}
			if !w.IsFocus(tc.wantFocus) {
				t.Errorf("focus = %q after the pick, want %s",
					w.FocusID(), tc.wantFocus)
			}
		})
	}
}

// comboboxPanelWindow renders a combobox (Go, Rust, Zig) inside an
// ID-bearing panel and returns the window and the combobox's effective
// ID, read back from the frame rather than spelled by hand.
func comboboxPanelWindow(t *testing.T) (*Window, string) {
	t.Helper()
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{ID: "panel", Content: []View{
			Combobox(ComboboxCfg{
				ID:       "cb",
				Items:    []string{"Go", "Rust", "Zig"},
				OnSelect: func(string, EventCtx) {},
			}),
		}})
	})
	ids := w.ResolveID("cb")
	if len(ids) != 1 {
		t.Fatalf("ResolveID(cb) = %q, want one match", ids)
	}
	return w, ids[0]
}

// The focused field must opt in to the platform IME so a native commit can
// reach OnChar. Direct event tests cannot check this gate.
func TestComboboxFocusedFieldAcceptsIME(t *testing.T) {
	w, id := comboboxPanelWindow(t)
	if err := w.TestFocus(id); err != nil {
		t.Fatal(err)
	}
	_, edit := findEditTargets(&w.layout, w, 0)
	if edit == nil {
		t.Fatal("focused combobox has no IME edit context")
	}
}

// Each open session starts at the highlighted first row, not at the scroll
// offset left by the previous session.
func TestComboboxOpenResetsDropdownScroll(t *testing.T) {
	w := &Window{}
	id := "cb"
	scrollID := ScopeID(id, "dropdown")
	comboboxOpen(id, "", w)
	w.scrollY().Set(scrollID, 80)
	comboboxClose(id, w)
	comboboxOpen(id, "", w)
	if got := w.scrollY().GetOr(scrollID, 0); got != 0 {
		t.Errorf("scroll offset after reopen = %v, want 0", got)
	}
}

// A wheel ease still running when the list closes must not overwrite the
// reset offset on its next tick.
func TestComboboxOpenCancelsPendingScroll(t *testing.T) {
	w := &Window{}
	id := "cb"
	scrollID := ScopeID(id, "dropdown")
	w.animMu.Lock()
	w.scrollSmooth = &scrollSmoothAnimation{}
	e := w.scrollSmooth.entryFor(scrollID, scrollAxisY)
	e.active, e.tau, e.current, e.target = true, scrollMomentumTau, -50, -400
	w.animMu.Unlock()
	comboboxOpen(id, "", w)
	if e := w.scrollSmooth.findEntry(scrollID, scrollAxisY); e.active {
		t.Fatal("opening the combobox left its dropdown ease running")
	}
}

// An Android input connection can commit Space as a lone EventChar with no
// preceding keydown. It must open the list without filtering.
func TestComboboxCommitOnlySpaceOpens(t *testing.T) {
	w := &Window{}
	e := &Event{Type: EventChar, CharCode: charSpace, IMEText: " "}
	makeComboboxOnChar("cb", "")(EventCtx{nil, e, w})
	if !StateReadOr(w, nsCombobox, "cb", false) {
		t.Fatal("commit-only Space did not open the combobox")
	}
	if got := StateReadOr(w, nsComboboxQuery, "cb", ""); got != "" {
		t.Errorf("query = %q, want empty", got)
	}
	if !e.IsHandled {
		t.Error("commit-only Space was not consumed")
	}
}

// Through the window: a focused, closed combobox gets a typed letter as
// a real EventChar (Window.TestType). The letter opens the list and
// starts the filter query, as type-ahead does in Select (#1584).
func TestComboboxTypeOpensClosed(t *testing.T) {
	w, id := comboboxPanelWindow(t)
	if err := w.TestType(id, "r"); err != nil {
		t.Fatal(err)
	}
	if !StateReadOr(w, nsCombobox, id, false) {
		t.Fatal("typing r on the focused, closed combobox did not open it")
	}
	if got := StateReadOr(w, nsComboboxQuery, id, ""); got != "r" {
		t.Errorf("query = %q, want r", got)
	}
	if !w.IsFocus(id) {
		t.Errorf("focus left %q", id)
	}
	w.TestRender(nil)
	cache := StateReadOr[string, *comboboxItemsCache](
		w, nsComboboxItems, id, nil)
	if cache == nil || len(cache.ids) != 1 || cache.ids[0] != "Rust" {
		var got []string
		if cache != nil {
			got = cache.ids
		}
		t.Errorf("filtered ids = %q, want [Rust]", got)
	}
}

// Enter in the same batch as the character that opened the field must
// select from the filtered list, not from the list the previous frame
// captured. Typing 'r' filters [Go Rust Zig] to [Rust], so Enter selects
// Rust.
func TestComboboxEnterSelectsFilteredAfterType(t *testing.T) {
	w, id := comboboxPanelWindow(t)
	makeComboboxOnChar(id, id)(EventCtx{nil,
		&Event{Type: EventChar, CharCode: 'r'}, w})
	picked := ""
	onSelect := func(s string, _ EventCtx) { picked = s }
	// The stale list the previous (closed) frame produced: all items.
	e := &Event{Type: EventKeyDown, KeyCode: KeyEnter}
	comboboxOnKeyDown(id, onSelect, id,
		[]string{"Go", "Rust", "Zig"}, ScopeID(id, "dropdown"), 0, 0, e, w)
	if picked != "Rust" {
		t.Errorf("picked = %q, want Rust", picked)
	}
}

// On a closed field, a shortcut chord or a control character is not the
// start of a filter: the field stays closed and the event travels on. A
// commit-only Space opens without filtering, and AltGr (reported as
// Ctrl+Alt) types text, so it opens, the same rule as Select type-ahead.
func TestComboboxClosedIgnoresChordsAndControl(t *testing.T) {
	cases := []struct {
		name string
		mods Modifier
		ch   rune
		open bool
	}{
		{"ctrl", ModCtrl, 'b', false},
		{"super", ModSuper, 'b', false},
		{"tab", 0, '\t', false},
		{"delete", 0, 0x7f, false},
		{"space", 0, ' ', true},
		{"surrogate", 0, 0xD800, false},
		{"past max rune", 0, 0x110000, false},
		{"altgr", ModCtrl | ModAlt, 'ł', true},
		{"plain", 0, 'b', true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := &Window{}
			e := &Event{Type: EventChar, CharCode: uint32(tc.ch),
				Modifiers: tc.mods}
			makeComboboxOnChar("cb", "")(EventCtx{nil, e, w})
			if got := StateReadOr(w, nsCombobox, "cb", false); got != tc.open {
				t.Errorf("open = %v, want %v", got, tc.open)
			}
			if e.IsHandled != tc.open {
				t.Errorf("consumed = %v, want %v", e.IsHandled, tc.open)
			}
			if tc.open {
				want := string(tc.ch)
				if tc.ch == ' ' {
					want = ""
				}
				if q := StateReadOr(w, nsComboboxQuery, "cb", ""); q != want {
					t.Errorf("query = %q, want %q", q, want)
				}
			}
		})
	}
}

// On an open field a shortcut chord is not typing either: Cmd+B must
// not append "b" to the query.
func TestComboboxOpenIgnoresChord(t *testing.T) {
	w := &Window{}
	comboboxOpen("cb", "", w)
	sq := StateMap[string, string](w, nsComboboxQuery, capModerate)
	sq.Set("cb", "a")
	e := &Event{Type: EventChar, CharCode: 'b', Modifiers: ModSuper}
	makeComboboxOnChar("cb", "")(EventCtx{nil, e, w})
	if got := StateReadOr(w, nsComboboxQuery, "cb", ""); got != "a" {
		t.Errorf("query = %q, want a", got)
	}
	if e.IsHandled {
		t.Error("a chord was consumed")
	}
}

// Through the window: Space on a focused, closed combobox opens it, and
// the space character the backend sends after the keydown does not
// become the query. A space after other text still types.
func TestComboboxSpaceOpensWithEmptyQuery(t *testing.T) {
	w, id := comboboxPanelWindow(t)
	if err := w.TestFocus(id); err != nil {
		t.Fatal(err)
	}
	down := Event{Type: EventKeyDown, KeyCode: KeySpace}
	w.EventFn(&down)
	w.settle()
	char := Event{Type: EventChar, CharCode: charSpace}
	w.EventFn(&char)
	w.settle()
	if !StateReadOr(w, nsCombobox, id, false) {
		t.Fatal("Space did not open the combobox")
	}
	if got := StateReadOr(w, nsComboboxQuery, id, ""); got != "" {
		t.Errorf("query after Space = %q, want empty", got)
	}
	if !char.IsHandled {
		t.Error("the space char on the open list was not consumed")
	}
	if err := w.TestType(id, "a b"); err != nil {
		t.Fatal(err)
	}
	if got := StateReadOr(w, nsComboboxQuery, id, ""); got != "a b" {
		t.Errorf("query = %q, want %q", got, "a b")
	}
}

// The query stops growing at comboboxQueryMax; keys past it are still
// consumed, so they do not reach an app handler while the list is open.
func TestComboboxQueryIsCapped(t *testing.T) {
	w := &Window{}
	comboboxOpen("cb", "", w)
	sq := StateMap[string, string](w, nsComboboxQuery, capModerate)
	full := strings.Repeat("a", comboboxQueryMax)
	sq.Set("cb", full)
	e := &Event{Type: EventChar, CharCode: 'b'}
	makeComboboxOnChar("cb", "")(EventCtx{nil, e, w})
	if got := StateReadOr(w, nsComboboxQuery, "cb", ""); got != full {
		t.Errorf("query grew past the cap: len %d", len(got))
	}
	if !e.IsHandled {
		t.Error("a key past the cap was not consumed")
	}
	// One byte short of the cap: a 2-byte rune would cross it, an ASCII
	// letter fits.
	sq.Set("cb", full[1:])
	e = &Event{Type: EventChar, CharCode: 'é'}
	makeComboboxOnChar("cb", "")(EventCtx{nil, e, w})
	if got := StateReadOr(w, nsComboboxQuery, "cb", ""); got != full[1:] {
		t.Errorf("2-byte rune crossed the cap: len %d", len(got))
	}
	e = &Event{Type: EventChar, CharCode: 'b'}
	makeComboboxOnChar("cb", "")(EventCtx{nil, e, w})
	if got := StateReadOr(w, nsComboboxQuery, "cb", ""); len(got) != comboboxQueryMax {
		t.Errorf("len = %d, want %d", len(got), comboboxQueryMax)
	}
}

// An IME commit can type several runes in one event; CharCode holds only
// the first. The whole commit opens the list and becomes the query.
func TestComboboxIMECommitOpensWithWholeText(t *testing.T) {
	w := &Window{}
	e := &Event{Type: EventChar, CharCode: '東', IMEText: "東京"}
	makeComboboxOnChar("cb", "")(EventCtx{nil, e, w})
	if !StateReadOr(w, nsCombobox, "cb", false) {
		t.Fatal("IME commit did not open the combobox")
	}
	if got := StateReadOr(w, nsComboboxQuery, "cb", ""); got != "東京" {
		t.Errorf("query = %q, want 東京", got)
	}
}

// An IME commit can start with a space. The whole commit is text, not the
// standalone Space key.
func TestComboboxIMECommitStartingWithSpace(t *testing.T) {
	tests := []struct {
		name string
		open bool
	}{
		{name: "closed"},
		{name: "open", open: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := &Window{}
			if tt.open {
				comboboxOpen("cb", "", w)
			}
			e := &Event{Type: EventChar, CharCode: charSpace, IMEText: " 東京"}
			makeComboboxOnChar("cb", "")(EventCtx{nil, e, w})
			if !StateReadOr(w, nsCombobox, "cb", false) {
				t.Fatal("IME commit did not open the combobox")
			}
			if got := StateReadOr(w, nsComboboxQuery, "cb", ""); got != " 東京" {
				t.Errorf("query = %q, want %q", got, " 東京")
			}
			if !e.IsHandled {
				t.Error("IME commit was not consumed")
			}
		})
	}
}

// On a closed field, an IME commit longer than the cap does not open the
// list and is not consumed: a closed field passes on what it does not
// take.
func TestComboboxClosedOverCapCommitTravelsOn(t *testing.T) {
	w := &Window{}
	long := strings.Repeat("a", comboboxQueryMax+1)
	e := &Event{Type: EventChar, CharCode: 'a', IMEText: long}
	makeComboboxOnChar("cb", "")(EventCtx{nil, e, w})
	if StateReadOr(w, nsCombobox, "cb", false) {
		t.Error("an over-cap commit opened the list")
	}
	if e.IsHandled {
		t.Error("an over-cap commit on a closed field was consumed")
	}
}

// comboboxOpenAndPress opens the combobox "cb" with a click and presses
// the dropdown row that shows label, through real dispatch.
func comboboxOpenAndPress(t *testing.T, w *Window, label string) {
	t.Helper()
	if err := w.TestClick("cb"); err != nil {
		t.Fatalf("TestClick(cb): %v", err)
	}
	dd, ok := w.TestRender(nil).findByID(ScopeID("cb", "dropdown"))
	if !ok {
		t.Fatal("dropdown not in the layout after the click")
	}
	s := comboboxTextShape(dd, label)
	if s == nil {
		t.Fatalf("no %s row in the dropdown", label)
	}
	x, y := s.X+s.Width/2, s.Y+s.Height/2
	w.EventFn(&Event{
		Type: EventMouseDown, MouseButton: MouseLeft, MouseX: x, MouseY: y,
	})
	w.EventFn(&Event{
		Type: EventMouseUp, MouseButton: MouseLeft, MouseX: x, MouseY: y,
	})
	w.settle()
}

// The dropdown rows are cached across frames. A click on a cached row must
// call the OnSelect of the current frame, not the one that built the row,
// or a reopened form writes to the old form (#1765).
func TestComboboxCachedRowCallsCurrentOnSelect(t *testing.T) {
	type form struct{ picked string }
	w := NewTestWindow(t, WindowCfg{})
	first, second := &form{}, &form{}
	// One view generator for both forms: SetView clears widget state, and
	// with it the row cache under test.
	current := first
	w.TestRender(func(*Window) View {
		f := current
		return Column(ContainerCfg{Sizing: FillFill, Content: []View{
			Combobox(ComboboxCfg{
				ID:    "cb",
				Items: []string{"a", "b"},
				OnSelect: func(s string, _ EventCtx) {
					f.picked += s
				},
			}),
		}})
	})
	comboboxOpenAndPress(t, w, "b")
	current = second
	w.TestRender(nil)
	comboboxOpenAndPress(t, w, "b")

	if first.picked != "b" {
		t.Errorf("first form picked %q, want b", first.picked)
	}
	if second.picked != "b" {
		t.Errorf("second form picked %q, want b", second.picked)
	}
}

// The cached rows hold the hover and highlight colors and the padding, so a
// change to one of them must rebuild the rows. A new callback must not: the
// rows read it at click time (#1765).
func TestComboboxRowCacheKey(t *testing.T) {
	base := func() ComboboxCfg {
		return ComboboxCfg{
			ID:       "cb",
			Items:    []string{"a", "b"},
			OnSelect: func(string, EventCtx) {},
		}
	}
	for _, tc := range []struct {
		name    string
		change  func(*ComboboxCfg)
		rebuild bool
	}{
		{"new callback", func(c *ComboboxCfg) {
			c.OnSelect = func(string, EventCtx) {}
		}, false},
		{"highlight color", func(c *ComboboxCfg) {
			c.ColorHighlightSubtle = RGB(1, 2, 3)
		}, true},
		{"hover color", func(c *ComboboxCfg) {
			c.Colors.Hover = RGB(1, 2, 3)
		}, true},
		// Horizontal only: the row height already covers vertical.
		{"horizontal padding", func(c *ComboboxCfg) {
			p := defaultComboboxStyle.Padding
			c.Padding = NewPadding(p.Top, p.Right+7, p.Bottom, p.Left+7)
		}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := NewTestWindow(t, WindowCfg{})
			cfg := base()
			view := func(*Window) View {
				return Column(ContainerCfg{Content: []View{Combobox(cfg)}})
			}
			w.TestRender(view)
			if err := w.TestClick("cb"); err != nil {
				t.Fatalf("TestClick(cb): %v", err)
			}
			w.TestRender(nil)
			cache, ok := StateMap[string, *comboboxItemsCache](
				w, nsComboboxItems, capModerate).Get("cb")
			if !ok || len(cache.views) == 0 {
				t.Fatal("no cached rows")
			}
			before := &cache.views[0]
			tc.change(&cfg)
			w.TestRender(nil)
			if got := before != &cache.views[0]; got != tc.rebuild {
				t.Errorf("rows rebuilt = %v, want %v", got, tc.rebuild)
			}
		})
	}
}
