package gui

import (
	"math"
	"strings"
	"testing"
)

func TestSelectGeneratesClosedLayout(t *testing.T) {
	w := &Window{}
	v := Select(SelectCfg{
		ID:       "s1",
		Items:    []string{"A", "B", "C"},
		OnSelect: func(_ []string, ctx EventCtx) {},
	})
	layout := v.GenerateLayout(w)
	if layout.Shape == nil {
		t.Fatal("expected shape")
	}
	if layout.Shape.ID != "s1" {
		t.Errorf("expected ID s1, got %s", layout.Shape.ID)
	}
}

// The highlighted option row paints the subtle wash, so its label
// and check mark keep the body color; a plain row keeps it too
// (visual-refresh §4.3).
func TestSelectOptionHighlightedTextColor(t *testing.T) {
	w := &Window{}
	cfg := &SelectCfg{
		TextStyle:   defaultTextStyle,
		ColorSelect: Blue,
		Selected:    []string{"B"},
	}

	highlighted := generateViewLayout(
		selectOptionView(cfg, "s", NewSelectOption("B", "B"), 0, true, 0), w)
	optionRow := highlighted.Children[0]
	if len(optionRow.Children) < 2 {
		t.Fatalf("option children = %d, want 2", len(optionRow.Children))
	}
	check := optionRow.Children[0].Shape.TC
	label := optionRow.Children[1].Shape.TC
	if check == nil || label == nil {
		t.Fatal("option text missing")
	}
	// The highlighted row paints the subtle wash, so its check and
	// label keep the body color — a tint needs no paired foreground
	// (visual-refresh §4.3).
	if !check.TextStyle.Color.Eq(defaultTextStyle.Color) {
		t.Errorf("highlighted check color = %v, want body %v",
			check.TextStyle.Color, defaultTextStyle.Color)
	}
	if !label.TextStyle.Color.Eq(defaultTextStyle.Color) {
		t.Errorf("highlighted label color = %v, want body %v",
			label.TextStyle.Color, defaultTextStyle.Color)
	}

	plain := generateViewLayout(
		selectOptionView(cfg, "s", NewSelectOption("B", "B"), 0, false, 0), w)
	plainRow := plain.Children[0]
	plainLabel := plainRow.Children[1].Shape.TC
	if plainLabel == nil {
		t.Fatal("plain option text missing")
	}
	if !plainLabel.TextStyle.Color.Eq(defaultTextStyle.Color) {
		t.Errorf("plain label color = %v, want body %v",
			plainLabel.TextStyle.Color, defaultTextStyle.Color)
	}
}

func TestSelectGeneratesDropdownWhenOpen(t *testing.T) {
	w := &Window{}
	ss := StateMap[string, bool](w, nsSelect, capModerate)
	ss.Set("s2", true)
	sh := StateMap[string, int](w, nsSelectHL, capModerate)
	sh.Set("s2", 0)

	v := Select(SelectCfg{
		ID:       "s2",
		Items:    []string{"A", "B", "C"},
		OnSelect: func(_ []string, ctx EventCtx) {},
	})
	sv := v.(*selectView)
	layout := sv.GenerateLayout(w)

	// When open, layout should have 3 children: the label wrapper,
	// the arrow, and the float dropdown.
	if len(layout.Children) != 3 {
		t.Errorf("expected 3 children when open, got %d",
			len(layout.Children))
	}
	last := layout.Children[len(layout.Children)-1]
	if last.Shape == nil || !last.Shape.Float {
		t.Error("expected last child to be a float dropdown")
	}
}

func TestSelectArrowChangesWithState(t *testing.T) {
	w := &Window{}
	v := Select(SelectCfg{
		ID:       "s3",
		Items:    []string{"X"},
		OnSelect: func(_ []string, ctx EventCtx) {},
	})
	sv := v.(*selectView)

	// Closed: 2 children (label wrapper, arrow).
	layout := sv.GenerateLayout(w)
	if len(layout.Children) != 2 {
		t.Fatalf("expected 2 children when closed, got %d",
			len(layout.Children))
	}

	// Open: 3 children (label wrapper, arrow, dropdown).
	ss := StateMap[string, bool](w, nsSelect, capModerate)
	ss.Set("s3", true)
	layout = sv.GenerateLayout(w)
	if len(layout.Children) != 3 {
		t.Errorf("expected 3 children when open, got %d",
			len(layout.Children))
	}
}

func TestSelectOptionViewOnClickFires(t *testing.T) {
	fired := false
	var selected []string
	cfg := &SelectCfg{
		ID:    "s4",
		Items: []string{"A", "B"},
		OnSelect: func(s []string, ctx EventCtx) {
			fired = true
			selected = s
		},
		TextStyle: defaultTextStyle,
	}
	applySelectDefaults(cfg)
	v := selectOptionView(cfg, cfg.ID, NewSelectOption("B", "B"), 1, false, 0)
	cv := v.(*containerView)

	w := &Window{}
	e := &Event{MouseButton: MouseLeft}
	layout := cv.GenerateLayout(w)
	if layout.Shape.events != nil && layout.Shape.events.OnClick != nil {
		layout.Shape.events.OnClick(EventCtx{nil, e, w})
	}
	if !fired {
		t.Error("OnSelect not fired")
	}
	if len(selected) != 1 || selected[0] != "B" {
		t.Errorf("expected [B], got %v", selected)
	}
}

func TestSelectSubHeaderView(t *testing.T) {
	cfg := &SelectCfg{
		ID: "s5",
		SubheadingStyle: TextStyle{
			Color: RGB(180, 180, 180),
			Size:  14,
		},
	}
	v := selectSubHeaderView(cfg, "---Section")
	cv := v.(*containerView)
	if len(cv.content) != 2 {
		t.Errorf("expected 2 children (header + underline), got %d",
			len(cv.content))
	}
}

func TestSelectKeyboardNavigation(t *testing.T) {
	w := &Window{}
	cfg := SelectCfg{
		ID:       "s6",
		Items:    []string{"A", "B", "C"},
		OnSelect: func(_ []string, ctx EventCtx) {},
	}
	applySelectDefaults(&cfg)
	idScroll := ScopeID(cfg.ID, "dropdown")

	// Open via space.
	e := &Event{KeyCode: KeySpace}
	selectOnKeyDown(&cfg, cfg.ID, idScroll, e, w)
	if !e.IsHandled {
		t.Error("expected space open to be handled")
	}
	ss := StateMap[string, bool](w, nsSelect, capModerate)
	isOpen, _ := ss.Get("s6")
	if !isOpen {
		t.Error("expected open after space")
	}

	// Navigate down.
	e = &Event{KeyCode: KeyDown}
	selectOnKeyDown(&cfg, cfg.ID, idScroll, e, w)
	if !e.IsHandled {
		t.Error("expected down navigation to be handled")
	}
	sh := StateMap[string, int](w, nsSelectHL, capModerate)
	idx, _ := sh.Get("s6")
	if idx != 1 {
		t.Errorf("expected highlight 1, got %d", idx)
	}

	// Close via escape.
	e = &Event{KeyCode: KeyEscape}
	selectOnKeyDown(&cfg, cfg.ID, idScroll, e, w)
	if !e.IsHandled {
		t.Error("expected escape close to be handled")
	}
	isOpen, _ = ss.Get("s6")
	if isOpen {
		t.Error("expected closed after escape")
	}
}

func TestSelectKeyboardSelectItem(t *testing.T) {
	w := &Window{}
	var selected []string
	cfg := SelectCfg{
		ID:    "s7",
		Items: []string{"A", "B"},
		OnSelect: func(s []string, ctx EventCtx) {
			selected = s
		},
	}
	applySelectDefaults(&cfg)
	idScroll := ScopeID(cfg.ID, "dropdown")

	// Open.
	e := &Event{KeyCode: KeySpace}
	selectOnKeyDown(&cfg, cfg.ID, idScroll, e, w)

	// Select current (A at index 0).
	e = &Event{KeyCode: KeyEnter}
	selectOnKeyDown(&cfg, cfg.ID, idScroll, e, w)
	if !e.IsHandled {
		t.Error("expected enter select to be handled")
	}
	if len(selected) != 1 || selected[0] != "A" {
		t.Errorf("expected [A], got %v", selected)
	}
}

func TestSelectSkipsSubHeaders(t *testing.T) {
	w := &Window{}
	cfg := SelectCfg{
		ID:       "s8",
		Items:    []string{"A", "---Section", "B"},
		OnSelect: func(_ []string, ctx EventCtx) {},
	}
	applySelectDefaults(&cfg)
	idScroll := ScopeID(cfg.ID, "dropdown")

	// Open.
	e := &Event{KeyCode: KeySpace}
	selectOnKeyDown(&cfg, cfg.ID, idScroll, e, w)

	// Navigate down past subheader.
	e = &Event{KeyCode: KeyDown}
	selectOnKeyDown(&cfg, cfg.ID, idScroll, e, w)
	if !e.IsHandled {
		t.Error("expected navigation to be handled")
	}
	sh := StateMap[string, int](w, nsSelectHL, capModerate)
	idx, _ := sh.Get("s8")
	// Should skip "---Section" and land on "B" (index 2).
	if idx != 2 {
		t.Errorf("expected 2 (skip subheader), got %d", idx)
	}
}

func TestSelectHomeEndKeys(t *testing.T) {
	w := &Window{}
	cfg := SelectCfg{
		ID:       "she",
		Items:    []string{"A", "---S", "B", "C"},
		OnSelect: func(_ []string, ctx EventCtx) {},
	}
	applySelectDefaults(&cfg)
	idScroll := ScopeID(cfg.ID, "dropdown")

	// Open.
	e := &Event{KeyCode: KeySpace}
	selectOnKeyDown(&cfg, cfg.ID, idScroll, e, w)

	// End → last selectable (C at index 3).
	e = &Event{KeyCode: KeyEnd}
	selectOnKeyDown(&cfg, cfg.ID, idScroll, e, w)
	if !e.IsHandled {
		t.Error("expected End to be handled")
	}
	sh := StateMap[string, int](w, nsSelectHL, capModerate)
	idx, _ := sh.Get("she")
	if idx != 3 {
		t.Errorf("expected 3 (C), got %d", idx)
	}

	// Home → first selectable (A at index 0).
	e = &Event{KeyCode: KeyHome}
	selectOnKeyDown(&cfg, cfg.ID, idScroll, e, w)
	if !e.IsHandled {
		t.Error("expected Home to be handled")
	}
	idx, _ = sh.Get("she")
	if idx != 0 {
		t.Errorf("expected 0 (A), got %d", idx)
	}
}

func TestSelectClickOpenResetsHighlight(t *testing.T) {
	w := &Window{}
	cfg := SelectCfg{
		ID:       "scr",
		Items:    []string{"A", "B", "C"},
		Selected: []string{"B"},
		OnSelect: func(_ []string, ctx EventCtx) {},
	}
	applySelectDefaults(&cfg)
	v := Select(cfg)
	sv := v.(*selectView)
	layout := sv.GenerateLayout(w)

	// Simulate click to open.
	e := &Event{MouseButton: MouseLeft}
	layout.Shape.events.OnClick(EventCtx{&layout, e, w})

	sh := StateMap[string, int](w, nsSelectHL, capModerate)
	idx, _ := sh.Get("scr")
	if idx != 1 {
		t.Errorf("expected highlight 1 (B), got %d", idx)
	}
}

func TestSelectDefaultMinMaxWidth(t *testing.T) {
	cfg := SelectCfg{ID: "sdm"}
	applySelectDefaults(&cfg)
	if cfg.MinWidth != defaultSelectStyle.MinWidth {
		t.Errorf("expected MinWidth %v, got %v",
			defaultSelectStyle.MinWidth, cfg.MinWidth)
	}
	if cfg.MaxWidth != defaultSelectStyle.MaxWidth {
		t.Errorf("expected MaxWidth %v, got %v",
			defaultSelectStyle.MaxWidth, cfg.MaxWidth)
	}
}

func TestFnv64StrVectors(t *testing.T) {
	// Empty input hashes to the offset basis itself.
	if got := Fnv64Str(Fnv64Offset, ""); got != Fnv64Offset {
		t.Errorf("empty hash = %x, want offset %x",
			got, uint64(Fnv64Offset))
	}
	// Spec vectors pin the basis and prime: a typo in either
	// constant must fail here, not surface as cache churn.
	for _, v := range []struct {
		in   string
		want uint64
	}{
		{"a", 0xaf63dc4c8601ec8c},
		{"foobar", 0x85944171f73967e8},
	} {
		if got := Fnv64Str(Fnv64Offset, v.in); got != v.want {
			t.Errorf("Fnv64Str(%q) = %x, want %x",
				v.in, got, v.want)
		}
	}
	// Byte-at-a-time mixing agrees with the string form.
	h := Fnv64Offset
	for i := range len("foobar") {
		h = Fnv64Byte(h, "foobar"[i])
	}
	if h != Fnv64Str(Fnv64Offset, "foobar") {
		t.Errorf("Fnv64Byte chain = %x, want %x",
			h, Fnv64Str(Fnv64Offset, "foobar"))
	}
}

func TestNormFloat32BitsNaNMapsToZero(t *testing.T) {
	// Every NaN bit pattern keys as 0 so the same logical
	// value never churns the cache it guards.
	if got := normFloat32Bits(float32(math.NaN())); got != 0 {
		t.Errorf("NaN bits = %x, want 0", got)
	}
	if normFloat32Bits(0) != 0 {
		t.Errorf("zero bits = %x, want 0",
			normFloat32Bits(0))
	}
	if normFloat32Bits(1.5) == normFloat32Bits(2.5) {
		t.Error("distinct floats must hash apart")
	}
}

func TestFnvTextStyleLayoutSubset(t *testing.T) {
	// Layout inputs move the key; paint-only fields ride
	// along untouched because they cannot move glyphs.
	base := TextStyle{Size: 14}
	k := fnvTextStyle(Fnv64Offset, base)
	resized := base
	resized.Size = 16
	if fnvTextStyle(Fnv64Offset, resized) == k {
		t.Error("size change should move the key")
	}
	recolored := base
	recolored.Color = RGB(255, 0, 0)
	if fnvTextStyle(Fnv64Offset, recolored) != k {
		t.Error("color change should not move the key")
	}
}

func TestSelectPlaceholderWhenEmpty(t *testing.T) {
	w := &Window{}
	v := Select(SelectCfg{
		ID:          "s9",
		Placeholder: "Choose...",
		Items:       []string{"A"},
		OnSelect:    func(_ []string, ctx EventCtx) {},
	})
	sv := v.(*selectView)
	layout := sv.GenerateLayout(w)
	// The label sits inside the field's clipping wrapper row.
	txt := firstTextShape(&layout)
	if txt == nil {
		t.Fatal("expected text child")
	}
	if txt.TC.Text != "Choose..." {
		t.Error("expected placeholder text 'Choose...'")
	}
}

func TestSelectMultipleJoinsSelected(t *testing.T) {
	w := &Window{}
	v := Select(SelectCfg{
		ID:             "s10",
		Selected:       []string{"A", "B"},
		Items:          []string{"A", "B", "C"},
		SelectMultiple: true,
		OnSelect:       func(_ []string, ctx EventCtx) {},
	})
	sv := v.(*selectView)
	layout := sv.GenerateLayout(w)
	_ = layout
	// The text should be "A, B".
	txt := strings.Join(sv.cfg.Selected, ", ")
	if txt != "A, B" {
		t.Errorf("expected 'A, B', got %s", txt)
	}
}

// selectLabelY renders a Select and returns the arranged Y of its label
// shape — the one number optical centring moves.
func selectLabelY(t *testing.T, cfg SelectCfg) float32 {
	t.Helper()
	w := NewTestWindow(t, WindowCfg{})
	cfg.ID = "s"
	w.TestRender(func(*Window) View { return Select(cfg) })
	field, ok := w.layout.FindByID("s")
	if !ok {
		t.Fatal("no select in the rendered window")
	}
	// Depth first: the label is the field's first text shape, whether
	// it sits in the clipping wrapper (single line) or directly in the
	// field (wrapping multi-select).
	label := firstTextShape(field)
	if label == nil {
		t.Fatal("the select has no label")
	}
	return label.Y
}

// A Select swaps its label as the selection changes, so the correction
// must be content-free: a descender-bearing label and a cap-only one
// have to land on the same baseline, or picking an option would step
// the label vertically in a control that has not moved (issue #346).
func TestSelectOpticalCenterDoesNotFollowContent(t *testing.T) {
	base := selectLabelY(t, SelectCfg{Placeholder: "PICK"})
	for _, label := range []string{
		"Pick a language", // descends
		"gypsy",           // descends, no caps
		"Go",
	} {
		got := selectLabelY(t, SelectCfg{Placeholder: label})
		if got != base {
			t.Errorf("label %q: text Y %v, want %v (content-free)",
				label, got, base)
		}
	}
}

// And it is applied at all: the label sits below where metric centring
// alone would put it. The plain Input is the counter-case that must not
// move — see TestInputOpticalCenterIsOptIn.
func TestSelectOpticalCenterIsApplied(t *testing.T) {
	// A wrapping multi-select is the uncorrected reference: it is the
	// one spelling of this widget the hook deliberately skips, and it
	// centres the same label in the same row otherwise.
	uncorrected := selectLabelY(t, SelectCfg{
		Placeholder: "PICK", SelectMultiple: true,
	})
	corrected := selectLabelY(t, SelectCfg{Placeholder: "PICK"})
	if corrected <= uncorrected {
		t.Errorf("corrected label Y %v, want below uncorrected %v",
			corrected, uncorrected)
	}
}

// Same shape as the combobox case: a selected value wider than MaxWidth
// must clip, not push the disclosure arrow past the field's edge.
func TestSelectLongValueKeepsArrowInside(t *testing.T) {
	w := &Window{}
	w.windowWidth = 800
	w.windowHeight = 600
	w.textMeasurer = &stubTextMeasurer{charWidth: 8, fontHeight: 16}

	const maxW float32 = 200
	v := Select(SelectCfg{
		ID:       "sel-long",
		Selected: []string{"Atlanta, United States (Clouvider) — a long one"},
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
	for i := range layout.Children {
		c := &layout.Children[i]
		if c.Shape.X+c.Shape.Width > right {
			t.Errorf("child %d spills past field: x=%f w=%f right=%f",
				i, c.Shape.X, c.Shape.Width, right)
		}
	}
}

// A descender-bearing label must stay inside the clipping wrapper. The
// cap-band shift moves the label box down past the wrapper's bottom,
// and the wrapper must clip horizontally — which cut the tail of labels
// like "Cogs" in the svg-spinners demo.
func TestSelectDescenderStaysInsideClipWrapper(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(func(*Window) View {
		return Select(SelectCfg{
			ID:       "s",
			Selected: []string{"Cogs"},
			Items:    []string{"Cogs", "Rings & Circles"},
		})
	})
	field, ok := w.layout.FindByID("s")
	if !ok {
		t.Fatal("no select in the rendered window")
	}
	if len(field.Children) < 1 || field.Children[0].Shape == nil ||
		!field.Children[0].Shape.Clip {
		t.Fatal("closed select has no clipping label wrapper")
	}
	wrapper := field.Children[0].Shape
	label := firstTextShape(&field.Children[0])
	if label == nil {
		t.Fatal("the select has no label")
	}
	if bottom, want := label.Y+label.Height, wrapper.Y+wrapper.Height; bottom > want+f32Tolerance {
		t.Errorf("label bottom %v exceeds wrapper bottom %v", bottom, want)
	}
}

// The amend's defensive guards must no-op instead of panicking on a
// layout that has no wrapper, no shape, or no label yet.
func TestSelectLabelAmendEmptyCtxNoPanic(t *testing.T) {
	selectLabelAmend(EventCtx{})
	selectLabelAmend(EventCtx{Layout: &Layout{}})
	selectLabelAmend(EventCtx{Layout: &Layout{Shape: &Shape{}}})
	selectLabelAmend(EventCtx{Layout: &Layout{Shape: &Shape{}, Children: []Layout{{}}}})
}

// An option row takes its fill from ColorSet.pick, the same order as
// every other widget (#747): the keyboard highlight is Focus, the
// pointer is Hover, both hold the subtle wash, and Selected stays
// unset — selection is a check mark, not a fill. Membership in
// Selected must never move the fill.
func TestSelectOptionRowFillOrder(t *testing.T) {
	subtle := RGB(10, 20, 30)
	tests := []struct {
		name               string
		highlighted, hover bool
		selectedMember     bool
		want               Color
	}{
		{"plain", false, false, false, ColorTransparent},
		{"highlighted", true, false, false, subtle},
		{"hovered", false, true, false, subtle},
		{"highlighted and hovered", true, true, false, subtle},
		{"selected member not highlighted", false, false, true, ColorTransparent},
		{"selected member highlighted", true, false, true, subtle},
		{"selected member hovered", false, true, true, subtle},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &SelectCfg{
				TextStyle:         defaultTextStyle,
				ColorSelectSubtle: subtle,
			}
			if tc.selectedMember {
				cfg.Selected = []string{"B"}
			}
			w := &Window{}
			layout := generateViewLayout(
				selectOptionView(cfg, "s", NewSelectOption("B", "B"), 0, tc.highlighted, 0), w)
			if tc.hover {
				layout.Shape.events.OnHover(EventCtx{&layout, &Event{}, w})
			}
			if layout.Shape.Color != tc.want {
				t.Errorf("fill = %v, want %v", layout.Shape.Color, tc.want)
			}
			// The row's fill also equals pick on the subtle set
			// directly, so a future reorder of either side drifts
			// the two apart instead of silently agreeing.
			rowColors := ColorSet{
				Base:  ColorTransparent,
				Hover: subtle,
				Focus: subtle,
			}
			wantPick, _ := rowColors.pick(stateFlags{
				focused: tc.highlighted, hovered: tc.hover,
			})
			if wantPick != tc.want {
				t.Errorf("pick = %v, want %v", wantPick, tc.want)
			}
		})
	}
}

// selectOptionRows collects the dropdown option rows of an arranged tree:
// the shapes that carry the option's static OnHover.
func selectOptionRows(layout *Layout, rows []*Layout) []*Layout {
	if s := layout.Shape; s != nil && s.hasEvents() && s.events.OnHover != nil && s.events.hoverStatic &&
		s.events.OnClick != nil {
		rows = append(rows, layout)
	}
	for i := range layout.Children {
		rows = selectOptionRows(&layout.Children[i], rows)
	}
	return rows
}

// Hovering an option moves the keyboard highlight to it. Generation paints
// the highlight, so the frame must rebuild then; otherwise the option the
// pointer left keeps its wash beside the hovered one, and a move inside
// the option is idle and never clears it (#1004).
func TestSelectHoverMovesHighlightInSameFrame(t *testing.T) {
	subtle := RGB(10, 20, 30)
	gens := 0
	view := countingView(&gens, func(*Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill, Padding: PaddingNone, SizeBorder: NoBorder,
			Content: []View{Select(SelectCfg{
				ID:                "s",
				Items:             []string{"50", "100", "150", "151"},
				Selected:          []string{"151"},
				ColorSelectSubtle: subtle,
				OnSelect:          func([]string, EventCtx) {},
			})},
		})
	})
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(view)
	// Open after SetView, which clears per-view state. Focused, as a
	// real open is: an unfocused field closes its dropdown (#1181).
	w.SetFocus("s")
	StateMap[string, bool](w, nsSelect, capModerate).Set("s", true)
	w.TestRender(nil)

	washed := func() []int {
		var idx []int
		for i, r := range selectOptionRows(&w.layout, nil) {
			if r.Shape.Color == subtle {
				idx = append(idx, i)
			}
		}
		return idx
	}
	center := func(i int) (float32, float32) {
		rows := selectOptionRows(&w.layout, nil)
		if len(rows) != 4 {
			t.Fatalf("%d option rows, want 4", len(rows))
		}
		s := rows[i].Shape
		return s.X + s.Width/2, s.Y + s.Height/2
	}

	x, y := center(1)
	moveAndFrame(w, &gens, x, y)
	if got := washed(); len(got) != 1 || got[0] != 1 {
		t.Fatalf("after hovering 100: washed rows %v, want [1]", got)
	}
	x, y = center(2)
	moveAndFrame(w, &gens, x, y)
	if got := washed(); len(got) != 1 || got[0] != 2 {
		t.Fatalf("after hovering 150: washed rows %v, want [2]", got)
	}
	// A move inside the hovered option stays idle and keeps one wash.
	moveAndFrame(w, &gens, x+1, y)
	if got := washed(); len(got) != 1 || got[0] != 2 {
		t.Fatalf("after a move inside 150: washed rows %v, want [2]", got)
	}
	if n := moveAndFrame(w, &gens, x+2, y); n != 0 {
		t.Fatalf("move inside the hovered option: %d generations, want 0", n)
	}
}

// Keyboard scroll must track the laid-out row height, not the nominal
// text size: with a measurer the row is FontHeight + the dropdown's
// vertical insets (inner 2+2, plus two 1 px borders on each of the two
// nested Rows in the bordered default theme), otherwise Size + 8.
func TestSelectScrollToUsesMeasuredRowHeight(t *testing.T) {
	newCfg := func() *SelectCfg {
		cfg := &SelectCfg{
			TextStyle:  TextStyle{Size: 14},
			SizeBorder: BorderPx(2),
		}
		cfg.list = selectListGeomFor(cfg, &ThemeDark)
		return cfg
	}
	// listH = 200 - 2*2 border - 12 padding = 184. idx 10 with measured
	// rowH 28 (fontHeight 20 + 8): bottom = 308, scroll = -(308-184).
	w := &Window{}
	w.textMeasurer = &stubTextMeasurer{fontHeight: 20}
	selectScrollTo(newCfg(), "sel-scroll-measured", 10, w)
	got, _ := w.scrollY().Get("sel-scroll-measured")
	if want := float32(-124); got != want {
		t.Errorf("measured scrollY = %v, want %v", got, want)
	}

	// No measurer: nominal rowH 22 (14 + 8): bottom = 242,
	// scroll = -(242-184).
	plain := &Window{}
	selectScrollTo(newCfg(), "sel-scroll-nominal", 10, plain)
	got, _ = plain.scrollY().Get("sel-scroll-nominal")
	if want := float32(-58); got != want {
		t.Errorf("nominal scrollY = %v, want %v", got, want)
	}
}

// selectBlurView is a form with an input and a select, the shape of the
// report in issue #1181. The input sits above the select so the
// dropdown, which floats below the field, cannot cover the point
// TestClick presses.
func selectBlurView(cfg SelectCfg) func(*Window) View {
	return func(*Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill,
			Content: []View{
				Input(InputCfg{ID: "name"}),
				Select(cfg),
			},
		})
	}
}

// A press on another focusable widget moves focus off the select; the
// dropdown must close with it rather than float over the form (issue
// #1181).
func TestSelectClosesWhenFocusMoves(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(selectBlurView(SelectCfg{
		ID:    "sel",
		Items: []string{"alpha", "beta", "gamma"},
	}))

	if err := w.TestClick("sel"); err != nil {
		t.Fatalf("TestClick(sel): %v", err)
	}
	if !StateReadOr(w, nsSelect, "sel", false) {
		t.Fatal("click on the field should open the dropdown")
	}

	if err := w.TestClick("name"); err != nil {
		t.Fatalf("TestClick(name): %v", err)
	}
	if !w.IsFocus("name") {
		t.Fatalf("focus = %q, want name", w.FocusID())
	}
	if StateReadOr(w, nsSelect, "sel", false) {
		t.Error("dropdown still open after focus moved to the input")
	}
	if _, ok := w.TestRender(nil).findByID(ScopeID("sel", "dropdown")); ok {
		t.Error("dropdown still in the layout after focus moved")
	}
}

// A multi-select pick leaves the dropdown open on purpose. The option
// row consumes the press, so focus stays on the field and the blur
// dismiss must not close the list (issue #1181).
func TestSelectMultiplePickKeepsOpen(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	var picked []string
	w.TestRender(selectBlurView(SelectCfg{
		ID:             "sel",
		Items:          []string{"alpha", "beta", "gamma"},
		SelectMultiple: true,
		OnSelect:       func(s []string, _ EventCtx) { picked = s },
	}))
	if err := w.TestClick("sel"); err != nil {
		t.Fatalf("TestClick(sel): %v", err)
	}
	rows := selectOptionRows(w.TestRender(nil), nil)
	if len(rows) != 3 {
		t.Fatalf("%d option rows, want 3", len(rows))
	}
	s := rows[1].Shape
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

	if len(picked) != 1 || picked[0] != "beta" {
		t.Fatalf("picked = %v, want [beta]; test aimed wrong", picked)
	}
	if !w.IsFocus("sel") {
		t.Errorf("focus = %q, want sel", w.FocusID())
	}
	if !StateReadOr(w, nsSelect, "sel", false) {
		t.Error("multi-select dropdown closed on an option pick")
	}
	if _, ok := w.TestRender(nil).findByID(ScopeID("sel", "dropdown")); !ok {
		t.Error("dropdown left the layout after an option pick")
	}
}

// A FocusDisabled field never holds focus, so the blur dismiss must
// skip it, or the dropdown would close the frame after it opened. A
// focusable field without focus closes.
func TestSelectBlurAmendSkipsUnfocusable(t *testing.T) {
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
			StateMap[string, bool](w, nsSelect, capModerate).Set("sel", true)
			ly := &Layout{Shape: &Shape{ID: "sel", Focusable: tc.focusable}}
			dropdownBlurAmend("sel", true, nil, selectClose)(EventCtx{ly, nil, w})
			if got := StateReadOr(w, nsSelect, "sel", false); got != tc.wantOpen {
				t.Errorf("open = %v, want %v", got, tc.wantOpen)
			}
		})
	}
}

// An accessibility press (VoiceOver, Narrator, AT-SPI) runs the field's
// OnClick without the mouse press walk, so nothing else moves focus to
// the field. The open must take focus itself, or the blur dismiss closes
// the list the next frame (#1181).
func TestSelectA11yPressOpensWithFocus(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	w.TestRender(selectBlurView(SelectCfg{
		ID:    "sel",
		Items: []string{"alpha", "beta"},
	}))
	w.SetFocus("name")
	w.TestRender(nil)

	w.a11y.nodes = w.a11y.nodes[:0]
	var live []liveNode
	a11yCollect(&w.layout, -1, &w.a11y.nodes, "", &live)
	idx := -1
	for i, n := range w.a11y.nodes {
		if n.Role == AccessRoleCombobox {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatal("no combobox node for the select")
	}
	a11yActionCallback(w, A11yActionPress, idx)
	w.TestRender(nil)
	w.TestRender(nil)

	if !w.IsFocus("sel") {
		t.Errorf("focus = %q, want sel", w.FocusID())
	}
	if !StateReadOr(w, nsSelect, "sel", false) {
		t.Error("dropdown closed after an accessibility press opened it")
	}
}

// A FocusDisabled select opens on a click and picks with the pointer
// while focus stays on the widget that held it (#1183). Its field takes
// no focus, so it must consume the press itself, or the window's
// unhandled-press cleanup undoes the open and blurs the input.
func TestSelectFocusDisabledOpensAndKeepsFocus(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	var picked []string
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{
			Sizing: FillFill,
			Content: []View{
				Input(InputCfg{ID: "text"}),
				Select(SelectCfg{
					ID:            "sel",
					Items:         []string{"alpha", "beta"},
					FocusDisabled: true,
					OnSelect:      func(s []string, _ EventCtx) { picked = s },
				}),
			},
		})
	})
	if err := w.TestClick("text"); err != nil {
		t.Fatalf("TestClick(text): %v", err)
	}
	if err := w.TestClick("sel"); err != nil {
		t.Fatalf("TestClick(sel): %v", err)
	}
	w.TestRender(nil)
	if !StateReadOr(w, nsSelect, "sel", false) {
		t.Fatal("click on a FocusDisabled select did not open it")
	}
	if !w.IsFocus("text") {
		t.Fatalf("focus = %q after opening, want text", w.FocusID())
	}

	rows := selectOptionRows(&w.layout, nil)
	if len(rows) != 2 {
		t.Fatalf("%d option rows, want 2", len(rows))
	}
	s := rows[1].Shape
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

	if len(picked) != 1 || picked[0] != "beta" {
		t.Errorf("picked = %v, want [beta]", picked)
	}
	if StateReadOr(w, nsSelect, "sel", false) {
		t.Error("dropdown still open after a single pick")
	}
	if !w.IsFocus("text") {
		t.Errorf("focus = %q after the pick, want text", w.FocusID())
	}
}

// The subheading rule sits evenly between the heading and the next
// option, and the heading starts where the option labels start (#1463).
func TestSelectSubHeaderSpacingAndAlignment(t *testing.T) {
	tests := []struct {
		name            string
		subheadingStyle TextStyle
	}{
		{name: "default"},
		{
			name: "smaller subheading",
			subheadingStyle: TextStyle{
				Color: defaultTextStyle.Color,
				Size:  8,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := NewTestWindow(t, WindowCfg{})
			w.TestRender(func(*Window) View {
				return Select(SelectCfg{
					ID:              "s",
					Items:           []string{"Go", "---TypeScript", "TypeScript (Node.js)"},
					SelectMultiple:  true,
					SubheadingStyle: tt.subheadingStyle,
				})
			})
			// Open after SetView, which clears per-view state, and focused, as a
			// real open is (#1181).
			w.SetFocus("s")
			StateMap[string, bool](w, nsSelect, capModerate).Set("s", true)
			w.TestRender(nil)

			// find returns the layout whose shape draws exactly s.
			var find func(*Layout, string) *Layout
			find = func(l *Layout, s string) *Layout {
				if l.Shape != nil && l.Shape.TC != nil && l.Shape.TC.Text == s {
					return l
				}
				for i := range l.Children {
					if got := find(&l.Children[i], s); got != nil {
						return got
					}
				}
				return nil
			}
			heading := find(&w.layout, "TypeScript")
			label := find(&w.layout, "TypeScript (Node.js)")
			rows := selectOptionRows(&w.layout, nil)
			if heading == nil || label == nil || len(rows) != 2 {
				t.Fatalf("dropdown not built: %d option rows", len(rows))
			}
			// The section is the heading rows, then the inset wrapper holding
			// the rule.
			section := heading.Parent.Parent.Parent
			if len(section.Children) != 2 || len(section.Children[1].Children) != 1 {
				t.Fatal("unexpected subheading shape")
			}
			rule := section.Children[1].Children[0].Shape

			above := rule.Y - (heading.Shape.Y + heading.Shape.Height)
			// The rule must not touch the next row, which paints a highlight.
			if gap := rows[1].Shape.Y - (rule.Y + rule.Height); gap < PadXSmall {
				t.Errorf("rule to next row = %v, want >= %v", gap, PadXSmall)
			}
			// Text to rule and rule to text are what the eye compares.
			below := label.Shape.Y - (rule.Y + rule.Height)
			if diff := above - below; diff > 1 || diff < -1 {
				t.Errorf("gap above rule %v, below %v: want equal", above, below)
			}
			if heading.Shape.X != label.Shape.X {
				t.Errorf("heading X = %v, option label X = %v",
					heading.Shape.X, label.Shape.X)
			}
		})
	}
}

// The scroll estimate for a dropdown not laid out yet must use the same
// visible height as the laid-out dropdown: its border and its padding.
// Type-ahead on a closed select scrolls through the estimate, and a
// taller estimate left the match clipped under the bottom padding.
func TestSelectEstimatedListHeightMatchesArranged(t *testing.T) {
	for name, pad := range map[string]Padding{
		"default": PaddingMedium, "none": PaddingNone, "wide": PadAll(28),
	} {
		t.Run(name, func(t *testing.T) { testSelectEstimatedListHeight(t, pad) })
	}
}

func testSelectEstimatedListHeight(t *testing.T, pad Padding) {
	w := NewTestWindow(t, WindowCfg{})
	w.SetTheme(ThemeDark.With(func(c *ThemeCfg) { c.Padding = pad }))
	items := make([]string, 30)
	for i := range items {
		items[i] = "x"
	}
	cfg := SelectCfg{ID: "s", Items: items}
	w.TestRender(func(*Window) View { return Select(cfg) })
	if err := w.TestClick("s"); err != nil {
		t.Fatal(err)
	}
	applySelectDefaults(&cfg)
	_, _, arranged, ok := selectArrangedSpan(&cfg, ScopeID("s", "dropdown"), 0, w)
	if !ok {
		t.Fatal("no laid-out dropdown")
	}
	theme := w.Theme()
	cfg.list = selectListGeomFor(&cfg, &theme)
	dd, _ := w.layout.findByID(ScopeID("s", "dropdown"))
	bar := theme.ScrollbarStyle.Size + theme.ScrollbarStyle.GapEdge
	if got, want := dd.Shape.Padding, NewPadding(theme.PaddingSmall.Top,
		max(pad.Right, bar), theme.PaddingSmall.Bottom, theme.PaddingSmall.Left); got != want {
		t.Errorf("dropdown padding = %v, want %v", got, want)
	}
	if est := selectEstimatedListH(&cfg); est != arranged {
		t.Errorf("estimated listH = %v, laid-out listH = %v", est, arranged)
	}
}
