package gui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"
)

// lbHarness drives one Listbox through the real frame pipeline. The
// app state (selection, row order) lives here, as it would in an app,
// and the view generator reads it every frame.
type lbHarness struct {
	w        *Window
	data     []ListboxOption
	selected []string
	// itemCalls counts ItemView calls by option ID.
	itemCalls map[string]int
	// states records the last ListboxRowState given per option ID.
	states map[string]ListboxRowState
}

const lbTestID = "lb"

// lbRowH is the height of the custom rows below. The estimate for a
// plain text row is about 20 px, so a list that kept assuming it would
// land every position wrong.
const lbRowH = 48

// lbCustomRow is a row with an icon-sized block and two lines of text.
func lbCustomRow(opt ListboxOption, _ ListboxRowState) View {
	return Row(ContainerCfg{
		Sizing:     FillFit,
		SizeBorder: NoBorder,
		Padding:    NoPadding,
		Content: []View{
			Rectangle(RectangleCfg{
				Color:  RGB(200, 60, 60),
				Width:  lbRowH - 8,
				Height: lbRowH - 8,
				Sizing: FixedFixed,
			}),
			Column(ContainerCfg{
				Sizing:     FillFit,
				SizeBorder: NoBorder,
				Padding:    NoPadding,
				Content: []View{
					Text(TextCfg{Text: opt.Name,
						Mode: TextModeSingleLine}),
					Text(TextCfg{Text: "detail " + opt.ID,
						Mode: TextModeSingleLine}),
				},
			}),
		},
	})
}

type lbOpts struct {
	itemView func(ListboxOption, ListboxRowState) View
	multiple bool
	reorder  bool
	n        int
	height   float32
	subhead  bool
}

func newLbHarness(t *testing.T, o lbOpts) *lbHarness {
	t.Helper()
	h := &lbHarness{
		itemCalls: map[string]int{},
		states:    map[string]ListboxRowState{},
	}
	for i := range o.n {
		s := strconv.Itoa(i)
		if o.subhead && i%7 == 0 {
			h.data = append(h.data, NewListboxSubheading("h"+s, "Head "+s))
			continue
		}
		h.data = append(h.data, NewListboxOption("id"+s, "Name "+s, ""))
	}
	if o.height == 0 {
		o.height = 200
	}
	var itemView func(ListboxOption, ListboxRowState) View
	if o.itemView != nil {
		itemView = func(opt ListboxOption, st ListboxRowState) View {
			h.itemCalls[opt.ID]++
			h.states[opt.ID] = st
			return o.itemView(opt, st)
		}
	}
	h.w = NewWindow(WindowCfg{State: new(int), Width: 400, Height: 400})
	h.w.viewGenerator = func(*Window) View {
		cfg := ListboxCfg{
			ID:          lbTestID,
			Data:        h.data,
			SelectedIDs: h.selected,
			Multiple:    o.multiple,
			Height:      o.height,
			Sizing:      FillFixed,
			ItemView:    itemView,
			OnSelect: func(ids []string, _ EventCtx) {
				h.selected = ids
			},
		}
		if o.reorder {
			cfg.Reorderable = true
			cfg.OnReorder = func(id, before string, _ EventCtx) {
				h.data = lbMove(h.data, id, before)
			}
		}
		return Column(ContainerCfg{
			Sizing:  FillFill,
			Content: []View{Listbox(cfg)},
		})
	}
	h.frames(3)
	return h
}

// lbMove moves the option id before the option named before ("" = end).
func lbMove(data []ListboxOption, id, before string) []ListboxOption {
	var moved ListboxOption
	rest := make([]ListboxOption, 0, len(data))
	for _, d := range data {
		if d.ID == id {
			moved = d
			continue
		}
		rest = append(rest, d)
	}
	out := make([]ListboxOption, 0, len(data))
	placed := false
	for _, d := range rest {
		if d.ID == before {
			out = append(out, moved)
			placed = true
		}
		out = append(out, d)
	}
	if !placed {
		out = append(out, moved)
	}
	return out
}

func (h *lbHarness) frames(n int) {
	for range n {
		virtualListFrame(h.w)
	}
}

func (h *lbHarness) model() *listHeightModel {
	m, _ := listHeightLookup(h.w, lbTestID)
	return m
}

func (h *lbHarness) focusIdx() int {
	return StateReadOr(h.w, nsListboxFocus, lbTestID, -1)
}

func (h *lbHarness) scroll() float32 {
	return h.w.scrollY().GetOr(lbTestID, 0)
}

// row finds the built row whose accessibility label is name.
func (h *lbHarness) row(name string) (*Layout, bool) {
	var find func(ly *Layout) *Layout
	find = func(ly *Layout) *Layout {
		if ly.Shape != nil && ly.Shape.A11YRole == AccessRoleListItem &&
			ly.Shape.a11Y != nil && ly.Shape.a11Y.Label == name {
			return ly
		}
		for i := range ly.Children {
			if r := find(&ly.Children[i]); r != nil {
				return r
			}
		}
		return nil
	}
	r := find(&h.w.layout)
	return r, r != nil
}

func (h *lbHarness) click(t *testing.T, name string) {
	t.Helper()
	ly, ok := h.row(name)
	if !ok {
		t.Fatalf("row %q not built", name)
	}
	x, y, ok := shapeHitPoint(ly)
	if !ok {
		t.Fatalf("row %q not visible", name)
	}
	h.w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft,
		MouseX: x, MouseY: y})
	h.w.settle()
	h.w.EventFn(&Event{Type: EventMouseUp, MouseButton: MouseLeft,
		MouseX: x, MouseY: y})
	h.w.settle()
}

// drag presses on row from and releases over row to, moving in steps so
// the drag threshold is crossed and the hover index follows.
func (h *lbHarness) drag(t *testing.T, from, to string) {
	t.Helper()
	src, ok := h.row(from)
	if !ok {
		t.Fatalf("row %q not built", from)
	}
	x, y, ok := shapeHitPoint(src)
	if !ok {
		t.Fatalf("row %q not visible", from)
	}
	dst, ok := h.row(to)
	if !ok {
		t.Fatalf("row %q not built", to)
	}
	// The top edge of the target: the dragged row's centre follows the
	// pointer, so this drops it before the target whatever the row
	// heights are.
	ty := dst.Shape.Y + 2
	h.w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft,
		MouseX: x, MouseY: y})
	h.w.settle()
	const steps = 8
	for i := 1; i <= steps; i++ {
		my := y + (ty-y)*float32(i)/steps
		h.w.EventFn(&Event{Type: EventMouseMove, MouseX: x, MouseY: my})
		h.w.settle()
	}
	h.w.EventFn(&Event{Type: EventMouseUp, MouseButton: MouseLeft,
		MouseX: x, MouseY: ty})
	h.w.settle()
}

func (h *lbHarness) key(t *testing.T, k KeyCode, mods Modifier) {
	t.Helper()
	if err := h.w.TestKey(lbTestID, k, mods); err != nil {
		t.Fatal(err)
	}
}

// outcome is what a user could observe: selection, keyboard row, order.
func (h *lbHarness) outcome() string {
	ids := make([]string, len(h.data))
	for i, d := range h.data {
		ids[i] = d.ID
	}
	return fmt.Sprintf("sel=%v focus=%d order=%s",
		h.selected, h.focusIdx(), strings.Join(ids, ","))
}

// The same user actions must give the same result with and without
// ItemView: ItemView changes what a row shows, never what it does.
func TestListboxItemViewParity(t *testing.T) {
	cases := []struct {
		name string
		opts lbOpts
		run  func(t *testing.T, h *lbHarness)
	}{
		{"click selects", lbOpts{n: 20}, func(t *testing.T, h *lbHarness) {
			h.click(t, "Name 2")
		}},
		{"click multiple toggles", lbOpts{n: 20, multiple: true},
			func(t *testing.T, h *lbHarness) {
				h.click(t, "Name 1")
				h.click(t, "Name 2")
				h.click(t, "Name 1")
			}},
		{"arrows enter", lbOpts{n: 20}, func(t *testing.T, h *lbHarness) {
			h.key(t, KeyDown, 0)
			h.key(t, KeyDown, 0)
			h.key(t, KeyUp, 0)
			h.key(t, KeyEnter, 0)
		}},
		{"space multiple", lbOpts{n: 20, multiple: true},
			func(t *testing.T, h *lbHarness) {
				h.key(t, KeyDown, 0)
				h.key(t, KeySpace, 0)
				h.key(t, KeyDown, 0)
				h.key(t, KeySpace, 0)
				h.key(t, KeyUp, 0)
				h.key(t, KeySpace, 0)
			}},
		{"end then home", lbOpts{n: 20}, func(t *testing.T, h *lbHarness) {
			h.key(t, KeyEnd, 0)
			h.key(t, KeyEnter, 0)
			h.key(t, KeyHome, 0)
			h.key(t, KeyEnter, 0)
		}},
		{"subheadings skipped", lbOpts{n: 20, subhead: true},
			func(t *testing.T, h *lbHarness) {
				h.key(t, KeyDown, 0)
				h.key(t, KeyEnter, 0)
				h.key(t, KeyEnd, 0)
				h.key(t, KeyEnter, 0)
			}},
		{"alt arrow reorder", lbOpts{n: 20, reorder: true},
			func(t *testing.T, h *lbHarness) {
				h.key(t, KeyDown, 0)
				h.key(t, KeyDown, ModAlt)
				h.key(t, KeyDown, ModAlt)
				h.key(t, KeyUp, ModAlt)
			}},
		{"drag reorder", lbOpts{n: 20, reorder: true},
			func(t *testing.T, h *lbHarness) {
				h.drag(t, "Name 0", "Name 2")
			}},
		{"click then reorder", lbOpts{n: 20, reorder: true},
			func(t *testing.T, h *lbHarness) {
				h.click(t, "Name 2")
				h.key(t, KeyUp, ModAlt)
			}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plain := newLbHarness(t, tc.opts)
			tc.run(t, plain)
			plain.frames(2)

			custom := tc.opts
			custom.itemView = lbCustomRow
			ch := newLbHarness(t, custom)
			tc.run(t, ch)
			ch.frames(2)

			if tc.name == "drag reorder" &&
				!strings.Contains(ch.outcome(), "order=id1,id0,id2,") {
				t.Errorf("drag did not reorder: %s", ch.outcome())
			}
			if got, want := ch.outcome(), plain.outcome(); got != want {
				t.Errorf("with ItemView %s\nwithout     %s", got, want)
			}
		})
	}
}

// Rows keep the list's a11y role, label and selected state.
func TestListboxItemViewRowA11y(t *testing.T) {
	h := newLbHarness(t, lbOpts{n: 10, itemView: lbCustomRow})
	h.click(t, "Name 2")
	h.frames(2)
	row, ok := h.row("Name 2")
	if !ok {
		t.Fatal("row not built")
	}
	if row.Shape.A11YState&AccessStateSelected == 0 {
		t.Error("selected row lost its a11y selected state")
	}
	other, ok := h.row("Name 3")
	if !ok {
		t.Fatal("row 3 not built")
	}
	if other.Shape.A11YState&AccessStateSelected != 0 {
		t.Error("unselected row reports selected")
	}
}

// Subheadings keep the built-in caption and never reach ItemView.
func TestListboxItemViewSkipsSubheadings(t *testing.T) {
	h := newLbHarness(t, lbOpts{n: 15, subhead: true, itemView: lbCustomRow})
	if len(h.itemCalls) == 0 {
		t.Fatal("ItemView never called")
	}
	for id := range h.itemCalls {
		if strings.HasPrefix(id, "h") {
			t.Errorf("ItemView called for subheading %q", id)
		}
	}
}

// ItemView gets the row's Data index, subheadings counted, and the
// selected and focused flags.
func TestListboxItemViewState(t *testing.T) {
	h := newLbHarness(t, lbOpts{n: 15, subhead: true, itemView: lbCustomRow})
	h.click(t, "Name 3")
	h.frames(2)
	if got := h.states["id3"]; got.Index != 3 || !got.Selected || !got.Focused {
		t.Errorf("id3 state = %+v, want Index 3, Selected, Focused", got)
	}
	if got := h.states["id4"]; got.Index != 4 || got.Selected || got.Focused {
		t.Errorf("id4 state = %+v, want Index 4 only", got)
	}
}

// A nil View from ItemView keeps child positions aligned with rows.
func TestListboxItemViewNilKeepsRows(t *testing.T) {
	h := newLbHarness(t, lbOpts{
		n: 10,
		itemView: func(ListboxOption, ListboxRowState) View {
			return nil
		}})
	for _, name := range []string{"Name 0", "Name 1", "Name 2"} {
		row, ok := h.row(name)
		if !ok {
			t.Fatalf("nil content dropped row %q", name)
		}
		// A nil result shows the option's Name, as the doc says.
		if len(row.Children) == 0 || row.Children[0].Shape.TC == nil ||
			row.Children[0].Shape.TC.Text != name {
			t.Errorf("row %q: nil content did not show the Name", name)
		}
	}
}

// End moves to the last row. When that row is taller than the estimate,
// the first scroll lands on the estimated height and the measured
// height corrects it. The row must end up fully visible without
// another event.
func TestListboxItemViewEndKeyShowsTallLastRow(t *testing.T) {
	tall := func(opt ListboxOption, st ListboxRowState) View {
		if opt.ID != "id59" {
			return lbCustomRow(opt, st)
		}
		return Column(ContainerCfg{
			Sizing: FillFit, SizeBorder: NoBorder, Padding: NoPadding,
			A11YCfg: A11YCfg{A11YLabel: "Name 59"},
			Content: []View{Rectangle(RectangleCfg{
				Color: RGB(1, 2, 3), Height: 120, Sizing: FillFixed})},
		})
	}
	h := newLbHarness(t, lbOpts{n: 60, itemView: tall, height: 150})
	h.key(t, KeyEnd, 0)
	h.w.settle()
	row, ok := h.row("Name 59")
	if !ok {
		t.Fatal("last row not built")
	}
	list, _ := h.w.layout.FindByID(lbTestID)
	bottom := row.Shape.Y + row.Shape.Height
	listBottom := list.Shape.Y + list.Shape.Height
	// Finite first: a NaN would make every comparison below false.
	if !f32IsFinite(bottom) || !f32IsFinite(listBottom) {
		t.Fatalf("non-finite geometry: row bottom %v, list bottom %v",
			bottom, listBottom)
	}
	if bottom > listBottom+1 || row.Shape.Y < list.Shape.Y-1 {
		t.Errorf("last row y=%v bottom=%v not inside list y=%v bottom=%v",
			row.Shape.Y, bottom, list.Shape.Y, listBottom)
	}
}

// 48 px rows are measured: the model learns the real height and the
// spacers follow it, so ScrollToIndex lands on the right row.
func TestListboxItemViewMeasuresRows(t *testing.T) {
	h := newLbHarness(t, lbOpts{n: 500, itemView: lbCustomRow})
	m := h.model()
	if m == nil || m.uniform {
		t.Fatal("ItemView list must use the measured height model")
	}
	h.frames(2)
	if got := m.Height(0); got < lbRowH-1 {
		t.Fatalf("row 0 measured %v, want >= %d", got, lbRowH)
	}
	total := m.Total()
	h.frames(2)
	if f32Abs(m.Total()-total) > 0.5 {
		t.Fatalf("total moved on settled frames: %v -> %v", total, m.Total())
	}

	h.w.ScrollToIndex(lbTestID, 300)
	h.frames(4)
	row, ok := h.row("Name 300")
	if !ok {
		t.Fatal("row 300 not built after ScrollToIndex")
	}
	list, ok := h.w.layout.FindByID(lbTestID)
	if !ok {
		t.Fatal("list not found")
	}
	if row.Shape.Y < list.Shape.Y-1 ||
		row.Shape.Y > list.Shape.Y+list.Shape.Height {
		t.Errorf("row 300 at y=%v outside list [%v,%v]", row.Shape.Y,
			list.Shape.Y, list.Shape.Y+list.Shape.Height)
	}
}

// Down past the viewport scrolls the focused row into view.
func TestListboxItemViewKeyboardScrolls(t *testing.T) {
	h := newLbHarness(t, lbOpts{n: 100, itemView: lbCustomRow})
	for range 12 {
		h.key(t, KeyDown, 0)
		h.frames(2)
	}
	if got := h.focusIdx(); got != 12 {
		t.Fatalf("focus = %d, want 12", got)
	}
	if h.scroll() >= 0 {
		t.Fatal("list did not scroll for a row below the viewport")
	}
	row, ok := h.row("Name 12")
	if !ok {
		t.Fatal("focused row not built")
	}
	list, _ := h.w.layout.FindByID(lbTestID)
	if row.Shape.Y+row.Shape.Height > list.Shape.Y+list.Shape.Height+1 ||
		row.Shape.Y < list.Shape.Y-1 {
		t.Errorf("focused row y=%v h=%v not inside list y=%v h=%v",
			row.Shape.Y, row.Shape.Height, list.Shape.Y, list.Shape.Height)
	}
}

// PageDown moves by the rows the viewport holds, which is fewer for
// tall rows than for text rows.
func TestListboxItemViewPageDown(t *testing.T) {
	plain := newLbHarness(t, lbOpts{n: 100})
	plain.key(t, KeyPageDown, 0)
	custom := newLbHarness(t, lbOpts{n: 100, itemView: lbCustomRow})
	custom.key(t, KeyPageDown, 0)
	if custom.focusIdx() <= 0 {
		t.Fatal("PageDown did not move")
	}
	if custom.focusIdx() >= plain.focusIdx() {
		t.Errorf("tall rows page %d, text rows page %d: want fewer",
			custom.focusIdx(), plain.focusIdx())
	}
}

// With subheadings between the options, a page is counted in selectable
// rows. The model counts Data rows, subheadings included, so the page
// step must be translated before it moves the selectable index.
func TestListboxItemViewPageDownCountsSelectableRows(t *testing.T) {
	h := newLbHarness(t, lbOpts{n: 1, itemView: lbCustomRow})
	h.data = h.data[:0]
	for i := range 40 {
		s := strconv.Itoa(i)
		h.data = append(h.data,
			NewListboxSubheading("h"+s, "Head "+s),
			NewListboxOption("id"+s, "Name "+s, ""))
	}
	h.frames(3)
	m := h.model()
	if m == nil || m.uniform {
		t.Fatal("test needs the measured model")
	}
	// Data rows in one viewport, subheadings counted.
	dataRows := m.IndexAt(200) - m.IndexAt(0)
	h.key(t, KeyPageDown, 0)
	// Every second Data row is an option, so a page moves about half as
	// many selectable rows. The bug moved a full dataRows of them.
	if got, want := h.focusIdx(), dataRows/2+1; got <= 0 || got > want {
		t.Errorf("PageDown moved to selectable row %d, want 1..%d "+
			"(%d data rows per page)", got, want, dataRows)
	}
}

// Measured heights follow the row across a reorder, also to a position
// that is not built: the model re-seats from its keys, so the spacers
// and ScrollToIndex are right before that row is ever measured there.
func TestListboxItemViewHeightsSurviveReorder(t *testing.T) {
	tall := func(opt ListboxOption, st ListboxRowState) View {
		if opt.ID != "id1" {
			return lbCustomRow(opt, st)
		}
		return Column(ContainerCfg{
			Sizing: FillFit, SizeBorder: NoBorder, Padding: NoPadding,
			Content: []View{Rectangle(RectangleCfg{
				Color: RGB(1, 2, 3), Height: 120, Sizing: FillFixed})},
		})
	}
	h := newLbHarness(t, lbOpts{n: 60, itemView: tall, height: 150})
	h.frames(2)
	m := h.model()
	if got := m.Height(1); got < 119 {
		t.Fatalf("tall row measured %v, want ~120+", got)
	}
	// id1 goes before id50, so it lands at index 49, far below the
	// built window.
	h.data = lbMove(h.data, "id1", "id50")
	h.frames(1)
	if _, built := h.row("Name 1"); built {
		t.Fatal("test needs the moved row outside the built window")
	}
	if got := m.Height(49); got < 119 {
		t.Errorf("height at the new index = %v, want ~120+", got)
	}
	if got := m.Height(1); got > 100 {
		t.Errorf("height left at the old index = %v, want a normal row", got)
	}
}

// Rows of one and three lines position correctly.
func TestListboxItemViewMixedHeights(t *testing.T) {
	mixed := func(opt ListboxOption, _ ListboxRowState) View {
		lines := 1
		if opt.ID == "id2" {
			lines = 3
		}
		content := make([]View, lines)
		for i := range content {
			content[i] = Text(TextCfg{Text: opt.Name,
				Mode: TextModeSingleLine})
		}
		return Column(ContainerCfg{
			Sizing: FillFit, SizeBorder: NoBorder, Padding: NoPadding,
			Content: content,
		})
	}
	h := newLbHarness(t, lbOpts{n: 8, itemView: mixed, height: 400})
	h.frames(2)
	r1, ok1 := h.row("Name 1")
	r2, ok2 := h.row("Name 2")
	r3, ok3 := h.row("Name 3")
	if !ok1 || !ok2 || !ok3 {
		t.Fatal("rows not built")
	}
	if r2.Shape.Height < 2*r1.Shape.Height-1 {
		t.Errorf("3-line row %v not ~3x the 1-line row %v",
			r2.Shape.Height, r1.Shape.Height)
	}
	if f32Abs(r3.Shape.Y-(r2.Shape.Y+r2.Shape.Height)) > 1 {
		t.Errorf("row 3 y=%v, want directly below row 2 (%v)",
			r3.Shape.Y, r2.Shape.Y+r2.Shape.Height)
	}
}

// An Image, a Svg-free icon block and two Texts build and measure.
func TestListboxItemViewImageRow(t *testing.T) {
	withImage := func(opt ListboxOption, _ ListboxRowState) View {
		return Row(ContainerCfg{
			Sizing: FillFit, SizeBorder: NoBorder, Padding: NoPadding,
			Content: []View{
				Image(ImageCfg{Src: "missing.png", Width: 40, Height: 40}),
				Column(ContainerCfg{
					Sizing: FillFit, SizeBorder: NoBorder, Padding: NoPadding,
					Content: []View{
						Text(TextCfg{Text: opt.Name}),
						Text(TextCfg{Text: "second line",
							TextStyle: guiTheme.TextStyleSecondary}),
					},
				}),
			},
		})
	}
	h := newLbHarness(t, lbOpts{n: 6, itemView: withImage})
	h.frames(2)
	row, ok := h.row("Name 1")
	if !ok {
		t.Fatal("image row not built")
	}
	if row.Shape.Height < 40 {
		t.Errorf("image row height %v, want >= 40", row.Shape.Height)
	}
}

// A child that consumes a click is the caller's choice: the row's
// selection is skipped. Pinned so a change in dispatch shows up.
func TestListboxItemViewInteractiveChildStopsSelection(t *testing.T) {
	var childClicks int
	withButton := func(opt ListboxOption, _ ListboxRowState) View {
		return Row(ContainerCfg{
			Sizing: FillFit, SizeBorder: NoBorder, Padding: NoPadding,
			Content: []View{Button(ButtonCfg{
				ID:      "btn-" + opt.ID,
				Sizing:  FitFit,
				Content: []View{Text(TextCfg{Text: "x"})},
				OnClick: func(ctx EventCtx) {
					childClicks++
					ctx.Consume()
				},
			})},
		})
	}
	h := newLbHarness(t, lbOpts{n: 4, itemView: withButton})
	h.frames(2)
	ly, ok := h.w.layout.FindByID(lbTestID + ":btn-id1")
	if !ok {
		t.Fatalf("button not found; ids: %v", h.w.EffectiveIDs())
	}
	x, y, _ := shapeHitPoint(ly)
	h.w.EventFn(&Event{Type: EventMouseDown, MouseButton: MouseLeft,
		MouseX: x, MouseY: y})
	h.w.settle()
	h.w.EventFn(&Event{Type: EventMouseUp, MouseButton: MouseLeft,
		MouseX: x, MouseY: y})
	h.w.settle()
	if childClicks != 1 {
		t.Fatalf("child clicks = %d, want 1", childClicks)
	}
	if len(h.selected) != 0 {
		t.Errorf("a consumed child click still selected: %v", h.selected)
	}
	// A click on the row padding, outside the button, still selects.
	h.click(t, "Name 2")
	if len(h.selected) != 1 {
		t.Errorf("row click selected %v, want one", h.selected)
	}
}

// ItemView adds no per-row cost to a settled frame. The test builds the
// same rows two ways: plain text rows, and an ItemView that returns the
// same Text. Every row is built in both lists (n is small), so the
// difference in allocations is the model overhead alone. That must be a
// small fixed amount per frame (the keyAt closure and the like), never
// a per-row amount: a per-row cost would grow with n.
func TestListboxItemViewSettledFrameAllocs(t *testing.T) {
	sameText := func(opt ListboxOption, _ ListboxRowState) View {
		return Text(TextCfg{Text: opt.Name})
	}
	frameAllocs := func(n int, itemView func(ListboxOption, ListboxRowState) View) (float64, int) {
		h := newLbHarness(t, lbOpts{n: n, itemView: itemView})
		h.frames(4)
		// Count ItemView calls inside the measured frames only. AllocsPerRun
		// runs the function once to warm up, then runs it again 5 times; the loop below repeats that 5 times.
		before := 0
		for _, c := range h.itemCalls {
			before += c
		}
		// Other tests of the package can leave goroutines that allocate in
		// the background, and AllocsPerRun counts them. Noise only adds, so
		// the smallest of a few runs is the real cost.
		a := math.MaxFloat64
		for range 5 {
			a = min(a, testing.AllocsPerRun(5, func() { virtualListFrame(h.w) }))
		}
		after := 0
		for _, c := range h.itemCalls {
			after += c
		}
		return a, (after - before) / 30
	}
	const n = 8
	plain, _ := frameAllocs(n, nil)
	withView, built := frameAllocs(n, sameText)
	if built != n {
		t.Fatalf("ItemView built %d rows per frame, want all %d", built, n)
	}
	extra := withView - plain
	t.Logf("plain %.0f, ItemView %.0f allocs/frame: extra %.0f", plain, withView, extra)
	// Measured extra is 1 (the keyAt closure). The limit
	// is a fixed number, so it fails when the cost scales with the rows.
	if extra > 3 {
		t.Errorf("ItemView adds %.0f allocs per frame over plain rows (n=%d), want <= 3",
			extra, n)
	}
	// Doubling the rows must not double the extra cost.
	plain2, _ := frameAllocs(2*n, nil)
	withView2, _ := frameAllocs(2*n, sameText)
	if extra2 := withView2 - plain2; extra2 > extra+2 {
		t.Errorf("extra allocs grew with rows: %.0f at n=%d, %.0f at n=%d",
			extra, n, extra2, 2*n)
	}
}

// Same as above, but every other row returns nil, so it shows the Name
// at exactly the estimated height. Only the last row differs, so
// measuring it changes no row above the anchor: the offset stays, and the
// pending scroll still has to be re-applied on the next frame.
func TestListboxItemViewEndKeyTallLastRowOnly(t *testing.T) {
	last := func(opt ListboxOption, _ ListboxRowState) View {
		if opt.ID != "id59" {
			return nil
		}
		return Column(ContainerCfg{
			Sizing: FillFit, SizeBorder: NoBorder, Padding: NoPadding,
			Content: []View{Rectangle(RectangleCfg{
				Color: RGB(1, 2, 3), Height: 60, Sizing: FillFixed})},
		})
	}
	h := newLbHarness(t, lbOpts{n: 60, itemView: last, height: 150})
	h.key(t, KeyEnd, 0)
	h.w.settle()
	row, ok := h.row("Name 59")
	if !ok {
		t.Fatal("last row not built")
	}
	list, _ := h.w.layout.FindByID(lbTestID)
	bottom := row.Shape.Y + row.Shape.Height
	listBottom := list.Shape.Y + list.Shape.Height
	if !f32IsFinite(bottom) || !f32IsFinite(listBottom) {
		t.Fatalf("non-finite geometry: row bottom %v, list bottom %v",
			bottom, listBottom)
	}
	if bottom > listBottom+1 || row.Shape.Y < list.Shape.Y-1 {
		t.Errorf("last row y=%v bottom=%v not inside list y=%v bottom=%v",
			row.Shape.Y, bottom, list.Shape.Y, listBottom)
	}
}

func BenchmarkListboxItemViewFrame(b *testing.B) {
	t := &testing.T{}
	h := newLbHarness(t, lbOpts{n: 1000, itemView: lbCustomRow})
	h.frames(4)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		virtualListFrame(h.w)
	}
}
