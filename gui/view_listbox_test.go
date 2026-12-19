package gui

import (
	"math"
	"strconv"
	"testing"
)

// listboxRows returns a rendered Listbox's row children, dropping the
// scrollbar pair. Every list joins the scroll system since #504 removed
// the Scrollable opt-in, so the container always carries scrollbars;
// they are OverDraw children, which is what marks them as not rows.
func listboxRows(layout *Layout) []Layout {
	rows := make([]Layout, 0, len(layout.Children))
	for _, c := range layout.Children {
		if c.Shape.OverDraw {
			continue
		}
		rows = append(rows, c)
	}
	return rows
}

func TestListboxIDPassthrough(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(Listbox(ListboxCfg{
		ID:   "lb1",
		Data: []ListboxOption{{ID: "a", Name: "A"}},
	}), w)
	if layout.Shape.ID != "lb1" {
		t.Errorf("ID: got %s", layout.Shape.ID)
	}
}

func TestListboxChildCount(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(Listbox(ListboxCfg{
		ID: "lb2",
		Data: []ListboxOption{
			{ID: "a", Name: "Alpha"},
			{ID: "b", Name: "Beta"},
			{ID: "c", Name: "Gamma"},
		},
	}), w)
	if got := len(listboxRows(&layout)); got != 3 {
		t.Errorf("rows: got %d, want 3", got)
	}
}

func TestListboxSingleSelectClick(t *testing.T) {
	var selected []string
	w := &Window{}
	layout := generateViewLayout(Listbox(ListboxCfg{
		ID: "lb3",
		Data: []ListboxOption{
			{ID: "a", Name: "Alpha"},
			{ID: "b", Name: "Beta"},
		},
		OnSelect: func(ids []string, ctx EventCtx) {
			selected = ids
		},
	}), w)
	if len(layout.Children) < 1 {
		t.Fatal("expected children")
	}
	item := &layout.Children[0]
	if item.Shape.events != nil && item.Shape.events.OnClick != nil {
		e := &Event{MouseButton: MouseLeft}
		item.Shape.events.OnClick(EventCtx{item, e, w})
		if len(selected) != 1 || selected[0] != "a" {
			t.Errorf("expected [a], got %v", selected)
		}
	}
}

func TestListboxDisabledFlag(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(Listbox(ListboxCfg{
		ID:       "lb4",
		Disabled: true,
		Data:     []ListboxOption{{ID: "a", Name: "A"}},
	}), w)
	if !layout.Shape.Disabled {
		t.Error("expected disabled")
	}
}

// A selected row paints the subtle wash, so its label keeps the
// body color — a tint needs no paired foreground
// (visual-refresh §4.3).
func TestListboxSelectedRowTextColor(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(Listbox(ListboxCfg{
		ID: "lb-sel-text",
		Data: []ListboxOption{
			{ID: "x", Name: "Item X"},
			{ID: "y", Name: "Item Y"},
		},
		SelectedIDs: []string{"y"},
	}), w)
	if len(layout.Children) < 2 {
		t.Fatalf("children = %d, want 2", len(layout.Children))
	}
	unselected := layout.Children[0].Children[0].Shape.TC
	selected := layout.Children[1].Children[0].Shape.TC
	if unselected == nil || selected == nil {
		t.Fatal("row text missing")
	}
	if !selected.TextStyle.Color.Eq(DefaultTextStyle.Color) {
		t.Errorf("selected row color = %v, want body %v",
			selected.TextStyle.Color, DefaultTextStyle.Color)
	}
	if !unselected.TextStyle.Color.Eq(DefaultTextStyle.Color) {
		t.Errorf("unselected row color = %v, want body %v",
			unselected.TextStyle.Color, DefaultTextStyle.Color)
	}
}

func TestListboxItems(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(Listbox(ListboxCfg{
		ID:    "lb-items",
		Items: []string{"Go", "Rust", "Zig"},
	}), w)
	if len(listboxRows(&layout)) != 3 {
		t.Fatalf("rows = %d, want 3", len(listboxRows(&layout)))
	}
}

func TestListboxItemsPrecedence(t *testing.T) {
	// Items should take precedence over Data.
	w := &Window{}
	layout := generateViewLayout(Listbox(ListboxCfg{
		ID:    "lb-prec",
		Items: []string{"Alpha", "Beta"},
		Data:  []ListboxOption{{ID: "ignored", Name: "Ignored"}},
	}), w)
	if got := len(listboxRows(&layout)); got != 2 {
		t.Fatalf("rows = %d, want 2", got)
	}
}

func TestListboxItemsSelect(t *testing.T) {
	var selected []string
	w := &Window{}
	layout := generateViewLayout(Listbox(ListboxCfg{
		ID:    "lb-items-sel",
		Items: []string{"Alpha", "Beta"},
		OnSelect: func(ids []string, ctx EventCtx) {
			selected = ids
		},
	}), w)
	if len(layout.Children) < 1 {
		t.Fatal("expected children")
	}
	item := &layout.Children[0]
	if item.Shape.events != nil && item.Shape.events.OnClick != nil {
		e := &Event{MouseButton: MouseLeft}
		item.Shape.events.OnClick(EventCtx{item, e, w})
		if len(selected) != 1 || selected[0] != "Alpha" {
			t.Errorf("expected [Alpha], got %v", selected)
		}
	}
}

func TestListboxItemsEmptyKeepsData(t *testing.T) {
	// Empty Items (non-nil, zero-length) should not overwrite Data.
	w := &Window{}
	layout := generateViewLayout(Listbox(ListboxCfg{
		ID:    "lb-empty-items",
		Items: []string{},
		Data:  []ListboxOption{{ID: "a", Name: "Alpha"}},
	}), w)
	if len(listboxRows(&layout)) != 1 {
		t.Fatalf("rows = %d, want 1 (Data preserved)", len(listboxRows(&layout)))
	}
}

func TestListboxSubheadingCount(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(Listbox(ListboxCfg{
		ID: "lb5",
		Data: []ListboxOption{
			{ID: "h1", Name: "Section", isSubheading: true},
			{ID: "a", Name: "Alpha"},
		},
	}), w)
	if got := len(listboxRows(&layout)); got != 2 {
		t.Errorf("rows: got %d, want 2", got)
	}
}

// A reorderable list with no OnSelect answers nothing, so its rows
// must not paint a hover cursor — matching the plain row's gate.
func TestListboxReorderHoverNeedsOnSelect(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(Listbox(ListboxCfg{
		ID:          "lb-reorder-hover",
		Data:        listboxTestData(3),
		Reorderable: true,
		OnReorder:   func(string, string, EventCtx) {},
	}), w)
	rows := listboxRows(&layout)
	if len(rows) == 0 {
		t.Fatal("expected rows")
	}
	row := &rows[0]
	if row.Shape.events == nil {
		t.Fatal("row has no event handlers")
	}
	if row.Shape.events.hover.isSet() {
		t.Error("row without OnSelect has a hover style")
	}
	before := w.viewState.mouseCursor
	row.Shape.events.hover.apply(row.Shape, w)
	if w.viewState.mouseCursor != before {
		t.Error("row without OnSelect changed the mouse cursor")
	}
}

// listboxTestReorderClick is the click target listboxBuildItems gives
// the reorderable row id at drag index idx.
func listboxTestReorderClick(
	cfg *ListboxCfg, id string, idx int, itemIDs, layoutIDs []string,
) *rowClick {
	return &rowClick{
		owner: newListboxReorderClick(cfg, itemIDs, layoutIDs, 0, ""),
		id:    id,
		index: idx,
	}
}

// listboxTestData builds n rows of stable data.
func listboxTestData(n int) []ListboxOption {
	data := make([]ListboxOption, n)
	for i := range n {
		s := strconv.Itoa(i)
		data[i] = NewListboxOption("id-"+s, "Name "+s, "")
	}
	return data
}

func TestListboxFillVirtualizesNextFrame(t *testing.T) {
	// Scrollable + Fill sizing must take the virtualizing path, and
	// once Arrange has resolved a height (captured by the amend
	// hook), the view phase builds only the visible rows.
	w := newTestWindow()
	cfg := ListboxCfg{
		ID:     "lb-fill",
		Sizing: FillFill,
		Data:   listboxTestData(10_000),
	}
	v := Listbox(cfg)
	if _, ok := v.(*listboxView); !ok {
		t.Fatal("Scrollable list with no Height must use the virtualizing path")
	}

	// Frame 1: no arranged height yet, so a bounded probe builds
	// instead of every row: the probe rows plus a trailing spacer
	// holding the rest.
	first := generateViewLayout(v, w)
	rows := listboxRows(&first)
	if len(rows) != virtualListProbeRows+1 {
		t.Fatalf("frame 1 rows = %d, want %d-row probe plus spacer",
			len(rows), virtualListProbeRows)
	}
	if !rows[len(rows)-1].Shape.Color.Eq(ColorTransparent) {
		t.Error("trailing probe spacer missing")
	}

	// Arrange resolves the height; the amend hook captures it.
	first.Shape.Height = 350
	first.Shape.events.AmendLayout(EventCtx{&first, nil, w})
	w.scrollY().Set(cfg.ID, 1000)

	// Frame 2: virtualized to the visible range plus spacers.
	second := generateViewLayout(v, w)
	if len(second.Children) > 500 {
		t.Fatalf("frame 2 children = %d, want visible range only",
			len(second.Children))
	}
	// Scrolled past row 0: leading spacer first, trailing spacer last.
	if len(second.Children) < 3 {
		t.Fatalf("frame 2 children = %d, want spacer+rows+spacer",
			len(second.Children))
	}
	if !second.Children[0].Shape.Color.Eq(ColorTransparent) {
		t.Error("leading virtualization spacer missing")
	}
	if !second.Children[len(second.Children)-1].Shape.Color.
		Eq(ColorTransparent) {
		t.Error("trailing virtualization spacer missing")
	}
}

func TestListboxAmendStoresResolvedHeight(t *testing.T) {
	w := newTestWindow()
	cfg := ListboxCfg{
		ID:   "lb-amend",
		Data: listboxTestData(10),
	}
	v := Listbox(cfg)
	layout := generateViewLayout(v, w)
	cache := listboxEnsureCache(&cfg, w)

	// No arrange yet: height unknown, hSeen false.
	if cache.hSeen {
		t.Fatal("hSeen set before any amend")
	}

	layout.Shape.Height = 220
	layout.Shape.events.AmendLayout(EventCtx{&layout, nil, w})
	if !cache.hSeen {
		t.Fatal("hSeen not set after amend")
	}
	if cache.resolvedH != 220 {
		t.Fatalf("resolvedH = %v, want 220", cache.resolvedH)
	}

	// A zero height must not clobber a previously resolved height.
	layout.Shape.Height = 0
	layout.Shape.events.AmendLayout(EventCtx{&layout, nil, w})
	if cache.resolvedH != 220 {
		t.Fatalf("resolvedH = %v after zero amend, want 220", cache.resolvedH)
	}

	// A non-finite height must be rejected outright.
	layout.Shape.Height = float32(math.Inf(1))
	layout.Shape.events.AmendLayout(EventCtx{&layout, nil, w})
	if cache.resolvedH != 220 {
		t.Fatalf("resolvedH = %v after Inf amend, want 220", cache.resolvedH)
	}
}

func TestListboxVisibleRangeHeightPriority(t *testing.T) {
	// The height for virtualization resolves Height, then MaxHeight,
	// then the resolved height from the last arranged frame.
	w := newTestWindow()
	data := listboxTestData(100)

	cases := []struct {
		name              string
		height, maxHeight float32
		resolvedH         float32
		wantListH         float32
		wantVirtualize    bool
	}{
		{"height_wins", 300, 200, 100, 300, true},
		{"max_height_wins", 0, 200, 100, 200, true},
		{"resolved_wins", 0, 0, 100, 100, true},
		// No height anywhere: a bounded probe builds instead of
		// every row.
		{"none_probe", 0, 0, 0, 0, true},
		{"negative_resolved_probe", 0, 0, -5, -5, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := ListboxCfg{
				ID:        "lb-prio-" + tc.name,
				Height:    tc.height,
				MaxHeight: tc.maxHeight,
				Data:      data,
			}
			cache := &listboxCache{resolvedH: tc.resolvedH, hSeen: true}
			first, last, virtualize, listH, _, _ :=
				listboxVisibleRange(&cfg, cache, w)
			if listH != tc.wantListH {
				t.Errorf("listH = %v, want %v", listH, tc.wantListH)
			}
			if virtualize != tc.wantVirtualize {
				t.Errorf("virtualize = %v, want %v", virtualize,
					tc.wantVirtualize)
			}
			// A heightless list builds a bounded probe, not the
			// full range: the caller holds the rest in a
			// trailing spacer.
			if tc.wantListH <= 0 &&
				(first != 0 || last != virtualListProbeRows-1) {
				t.Errorf("range [%d,%d], want probe [0,%d]", first, last,
					virtualListProbeRows-1)
			}
		})
	}
}

func TestListboxCacheRefreshIgnoresNameValue(t *testing.T) {
	// The cache derives from ID and IsSubheading only, so mutating
	// Name or Value must not refresh it, while mutating ID must.
	w := newTestWindow()
	data := listboxTestData(5)
	cfg := ListboxCfg{ID: "lb-cache-hash", Data: data}
	cache := listboxEnsureCache(&cfg, w)
	wantIDs := []string{"id-0", "id-1", "id-2", "id-3", "id-4"}
	if len(cache.itemIDs) != 5 || cache.itemIDs[0] != wantIDs[0] {
		t.Fatalf("cache not seeded: %v", cache.itemIDs)
	}

	mutate := func(fn func(*ListboxOption)) {
		for i := range cfg.Data {
			fn(&cfg.Data[i])
		}
	}

	// Name mutation: no refresh (the reduced hash ignores it).
	mutate(func(o *ListboxOption) { o.Name = "renamed" })
	listboxEnsureCache(&cfg, w)
	if len(cache.itemIDs) != 5 {
		t.Fatalf("Name mutation refreshed cache: %v", cache.itemIDs)
	}

	// Value mutation: no refresh.
	mutate(func(o *ListboxOption) { o.Value = "new value" })
	listboxEnsureCache(&cfg, w)
	if len(cache.itemIDs) != 5 {
		t.Fatalf("Value mutation refreshed cache: %v", cache.itemIDs)
	}

	// IsSubheading mutation: refresh.
	cfg.Data[0].isSubheading = true
	listboxEnsureCache(&cfg, w)
	if len(cache.itemIDs) != 4 {
		t.Fatalf("IsSubheading mutation not refreshed: %v", cache.itemIDs)
	}

	// ID mutation: refresh with the new IDs.
	cfg.Data[0].isSubheading = false
	cfg.Data[0].ID = "renamed-id"
	listboxEnsureCache(&cfg, w)
	if len(cache.itemIDs) != 5 || cache.itemIDs[0] != "renamed-id" {
		t.Fatalf("ID mutation not refreshed: %v", cache.itemIDs)
	}
}

func TestListboxNoHeightWarning(t *testing.T) {
	prevOn := DebugEnabled()
	Debug(true)
	defer Debug(prevOn)

	// Persistent zero height: the layout arranged but gave the list
	// nothing, so every frame rebuilds the probe. Warn once, only
	// after hSeen.
	w := newTestWindow()
	var found []string
	w.debug.collect = &found
	cfg := ListboxCfg{
		ID:   "lb-warn",
		Data: listboxTestData(500),
	}
	v := Listbox(cfg)

	// First frame, never arranged: no warning yet.
	layout := generateViewLayout(v, w)
	if len(found) != 0 {
		t.Fatalf("warned before first arrange: %v", found)
	}

	// Arrange gives zero height; amend marks hSeen.
	layout.Shape.Height = 0
	layout.Shape.events.AmendLayout(EventCtx{&layout, nil, w})
	generateViewLayout(v, w)
	if len(found) != 1 {
		t.Fatalf("found %d findings, want 1: %v", len(found), found)
	}

	// Warn-once: later frames do not repeat it.
	generateViewLayout(v, w)
	if len(found) != 1 {
		t.Fatalf("warning repeated: %v", found)
	}
}

// The listbox warning is its own category: a mask without it must stay
// silent at the site, and the category alone must fire.
func TestListboxNoHeightGatedByCategory(t *testing.T) {
	prevMask := DebugCategory(debugMask.Load())
	defer DebugCategories(prevMask)
	w := newTestWindow()
	cfg := ListboxCfg{
		ID:   "lb-cat",
		Data: listboxTestData(500),
	}
	v := Listbox(cfg)

	DebugCategories(DebugMissingIDs)
	var found []string
	w.debug.collect = &found
	layout := generateViewLayout(v, w)
	layout.Shape.Height = 0
	layout.Shape.events.AmendLayout(EventCtx{&layout, nil, w})
	generateViewLayout(v, w)
	if len(found) != 0 {
		t.Fatalf("missing-ID mask must not warn, got %v", found)
	}

	DebugCategories(DebugListboxNoHeight)
	generateViewLayout(v, w)
	if len(found) != 1 {
		t.Fatalf("listbox category must warn, got %d findings: %v", len(found), found)
	}
}

// --- drag-reorder plumbing ---

func TestListboxDragIndexByRowDisabled(t *testing.T) {
	// Non-reorderable lists build no drag index map at all.
	got := listboxDragIndexByRow(&ListboxCfg{}, false)
	if got != nil {
		t.Fatalf("canReorder=false: got %v, want nil", got)
	}
}

func TestListboxDragIndexByRowSkipsSubheadings(t *testing.T) {
	cfg := &ListboxCfg{Data: []ListboxOption{
		{ID: "a", Name: "A"},
		NewListboxSubheading("h", "Header"),
		{ID: "b", Name: "B"},
		{ID: "c", Name: "C"},
		NewListboxSubheading("h2", "Header 2"),
		{ID: "d", Name: "D"},
	}}
	got := listboxDragIndexByRow(cfg, true)
	want := []int{0, -1, 1, 2, -1, 3}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("dragIdx[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestListboxDragIndexByRowAllSubheadings(t *testing.T) {
	cfg := &ListboxCfg{Data: []ListboxOption{
		NewListboxSubheading("h1", "One"),
		NewListboxSubheading("h2", "Two"),
	}}
	got := listboxDragIndexByRow(cfg, true)
	if len(got) != 2 || got[0] != -1 || got[1] != -1 {
		t.Fatalf("got %v, want [-1 -1]", got)
	}
}

func TestListboxItemLayoutIDsDisabled(t *testing.T) {
	lids, moff := listboxItemLayoutIDs(&ListboxCfg{}, false, 0, 0, nil)
	if lids != nil || moff != 0 {
		t.Fatalf("canReorder=false: got (%v, %d), want (nil, 0)", lids, moff)
	}
}

func TestListboxItemLayoutIDsVirtualized(t *testing.T) {
	// Five rows, one subheading between row 0 and 1; the virtual
	// window shows data rows 1..3 (flat indices 1..3).
	cfg := &ListboxCfg{
		ID: "lb",
		Data: []ListboxOption{
			{ID: "a", Name: "A"},
			{ID: "b", Name: "B"},
			NewListboxSubheading("h", "Header"),
			{ID: "c", Name: "C"},
			{ID: "d", Name: "D"},
		},
	}
	lids, moff := listboxItemLayoutIDs(cfg, true, 1, 3, []int{0, 1, 3, 4})
	// Row 0 ("a") is a draggable row above the window → midsOffset 1.
	// Inside the window: b (1), h skipped, c (2) → two layout IDs.
	if moff != 1 {
		t.Fatalf("midsOffset = %d, want 1", moff)
	}
	want := []string{"lb:item:b", "lb:item:c"}
	if len(lids) != len(want) {
		t.Fatalf("layoutIDs = %v, want %v", lids, want)
	}
	for i := range want {
		if lids[i] != want[i] {
			t.Fatalf("layoutIDs = %v, want %v", lids, want)
		}
	}
}

func TestListboxItemID(t *testing.T) {
	if got := listboxItemID("lb", "opt"); got != "lb:item:opt" {
		t.Fatalf("listboxItemID() = %q, want lb:item:opt", got)
	}
}

// The drag map is memoized on the frame cache: repeated frames with
// unchanged data share one backing array, and a data change rebuilds
// it once.
func TestListboxDragIndexMemoized(t *testing.T) {
	w := newTestWindow()
	cfg := ListboxCfg{ID: "lb-memo", Data: listboxTestData(5)}
	cache := listboxEnsureCache(&cfg, w)

	first := listboxDragIndexByRowCached(cache, &cfg, true)
	second := listboxDragIndexByRowCached(cache, &cfg, true)
	if len(first) != 5 || len(second) != 5 {
		t.Fatalf("lengths = %d, %d, want 5, 5", len(first), len(second))
	}
	if &first[0] != &second[0] {
		t.Error("unchanged data rebuilt the drag map")
	}

	cfg.Data[0].ID = "renamed"
	listboxEnsureCache(&cfg, w)
	third := listboxDragIndexByRowCached(cache, &cfg, true)
	if len(third) != 5 {
		t.Fatalf("rebuilt length = %d, want 5", len(third))
	}

	if got := listboxDragIndexByRowCached(cache, &cfg, false); got != nil {
		t.Errorf("non-reorderable call = %v, want nil", got)
	}
}

func TestListboxReorderItemView(t *testing.T) {
	// The reorder row carries its layout ID and a11y role.
	cfg := ListboxCfg{ID: "lb"}
	view := listboxReorderItemView(nil,
		ListboxOption{ID: "a", Name: "Alpha"},
		0,
		cfg,
		nil,
		"",
		listboxTestReorderClick(&cfg, "a", 0,
			[]string{"a"}, []string{"lb:item:a"}),
		"lb:item:a",
	)
	w := newTestWindow()
	w.layout = Layout{Shape: &Shape{ID: "root"}}
	layout := generateViewLayout(view, w)
	if layout.Shape.ID != "lb:item:a" {
		t.Fatalf("row ID = %q, want lb:item:a", layout.Shape.ID)
	}
	if layout.Shape.A11YRole != AccessRoleListItem {
		t.Fatalf("row role = %d, want ListItem", layout.Shape.A11YRole)
	}
	if layout.Shape.events == nil || layout.Shape.events.OnClick == nil {
		t.Fatal("reorder row must carry an OnClick handler")
	}
}

func TestListboxReorderItemViewSelectedState(t *testing.T) {
	cfg := ListboxCfg{ID: "lb", SelectedIDs: []string{"a"}}
	view := listboxReorderItemView(nil,
		ListboxOption{ID: "a", Name: "Alpha"},
		0,
		cfg,
		listCoreSelectedSet(cfg.SelectedIDs),
		"",
		listboxTestReorderClick(&cfg, "a", 0,
			[]string{"a"}, []string{"lb:item:a"}),
		"lb:item:a",
	)
	layout := generateViewLayout(view, newTestWindow())
	if !layout.Shape.A11YState.Has(AccessStateSelected) {
		t.Fatal("selected row should expose AccessStateSelected")
	}
}

func TestListboxReorderItemViewClickArmsDrag(t *testing.T) {
	// Clicking a reorderable row arms the drag-reorder state and
	// reports the selection through OnSelect.
	cfg := ListboxCfg{
		ID: "lb-drag",
	}
	var selected []string
	cfg.OnSelect = func(ids []string, ctx EventCtx) { selected = ids }
	view := listboxReorderItemView(nil,
		ListboxOption{ID: "a", Name: "A"},
		0,
		cfg,
		nil,
		"",
		listboxTestReorderClick(&cfg, "a", 0,
			[]string{"a", "b"},
			[]string{"lb-drag:item:a", "lb-drag:item:b"}),
		"lb-drag:item:a",
	)
	w := newTestWindow()
	w.layout = Layout{Shape: &Shape{ID: "root"}}
	layout := generateViewLayout(view, w)

	e := &Event{MouseX: 5, MouseY: 5}
	layout.Shape.events.OnClick(EventCtx{&layout, e, w})

	state := dragReorderGet(w, "lb-drag")
	if !state.started {
		t.Fatal("click should arm the drag-reorder state")
	}
	if state.itemID != "a" || state.sourceIndex != 0 {
		t.Fatalf("drag state = %+v, want itemID a at index 0", state)
	}
	// Single-select: the clicked row becomes the selection.
	if len(selected) != 1 || selected[0] != "a" {
		t.Fatalf("onSelect = %v, want [a]", selected)
	}
}

// A click must move the keyboard focus row onto the clicked item.
// Without it the list paints the focus highlight on one row and the
// selection wash on another, and the next arrow key resumes from the
// stale row.
func TestListboxClickMovesKeyboardFocus(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(Listbox(ListboxCfg{
		ID: "lb-focus-click",
		Data: []ListboxOption{
			{ID: "a", Name: "Alpha"},
			{ID: "b", Name: "Beta"},
			{ID: "c", Name: "Gamma"},
		},
		OnSelect: func(ids []string, ctx EventCtx) {},
	}), w)

	// Third row: index 2 in itemIDs, not the default 0.
	item := &layout.Children[2]
	if item.Shape.events == nil || item.Shape.events.OnClick == nil {
		t.Fatal("expected third row to have OnClick")
	}
	item.Shape.events.OnClick(
		EventCtx{item, &Event{MouseButton: MouseLeft}, w})

	if got := StateReadOr(w, nsListboxFocus, "lb-focus-click", -1); got != 2 {
		t.Errorf("focus index = %d, want 2", got)
	}
}

// The keyboard-focus row takes an accent ring, not a fill: a fill is
// the same grey the mouse hover paints, so the two cursors could not
// be told apart.
func TestListboxFocusRowRingNotFill(t *testing.T) {
	w := &Window{}
	view := Listbox(ListboxCfg{
		ID:    "lb-ring",
		Items: []string{"one", "two"},
		OnSelect: func(ids []string, ctx EventCtx) {
		},
	})
	layout := generateViewLayout(view, w)

	// Focus index defaults to 0, so the first row is the active one.
	row := &layout.Children[0]
	if row.Shape.Color != ColorTransparent {
		t.Errorf("focus row fill = %v, want transparent", row.Shape.Color)
	}
	if row.Shape.events == nil || row.Shape.events.AmendLayout == nil {
		t.Fatal("focus row has no AmendLayout ring hook")
	}
	amend := row.Shape.events.AmendLayout
	// The hook is a no-op until the list itself holds focus.
	amend(EventCtx{row, nil, w})
	if row.Shape.SizeBorder != 0 {
		t.Errorf("unfocused list drew a ring: %v", row.Shape.SizeBorder)
	}

	w.SetFocus("lb-ring")
	amend(EventCtx{row, nil, w})
	if row.Shape.SizeBorder != focusRingBorderWidth {
		t.Errorf("ring width = %v, want %v",
			row.Shape.SizeBorder, float32(focusRingBorderWidth))
	}
	if !row.Shape.ColorBorder.IsSet() {
		t.Error("ring colour unset on the focused row")
	}

	// A non-focus row takes no hook at all.
	if e := layout.Children[1].Shape.events; e != nil &&
		e.AmendLayout != nil {
		t.Error("non-focus row carries a ring hook")
	}
}

// The reorderable row takes the same keyboard-focus ring as a plain
// one; it carried no focus indication of any kind before.
func TestListboxReorderItemViewFocusRing(t *testing.T) {
	cfg := ListboxCfg{ID: "lb-reo-ring"}
	applyListboxDefaults(&cfg)
	view := listboxReorderItemView(nil,
		ListboxOption{ID: "a", Name: "Alpha"},
		0,
		cfg,
		nil,
		"a", // this row holds the keyboard focus
		listboxTestReorderClick(&cfg, "a", 0,
			[]string{"a"}, []string{"lb-reo-ring:item:a"}),
		"lb-reo-ring:item:a",
	)
	w := newTestWindow()
	w.layout = Layout{Shape: &Shape{ID: "root"}}
	layout := generateViewLayout(view, w)

	if layout.Shape.events == nil || layout.Shape.events.AmendLayout == nil {
		t.Fatal("focused reorder row has no ring hook")
	}
	amend := layout.Shape.events.AmendLayout
	amend(EventCtx{&layout, nil, w})
	if layout.Shape.SizeBorder != 0 {
		t.Errorf("unfocused list drew a ring: %v", layout.Shape.SizeBorder)
	}

	w.SetFocus("lb-reo-ring")
	amend(EventCtx{&layout, nil, w})
	if layout.Shape.SizeBorder != focusRingBorderWidth {
		t.Errorf("ring width = %v, want %v",
			layout.Shape.SizeBorder, float32(focusRingBorderWidth))
	}
}

// listboxFocusOnClick is reached from a per-row OnClick, so it must
// no-op rather than panic on the degenerate inputs a caller can
// produce: no list ID, no window, an empty item list, or an item that
// is not in the list at all.
func TestListboxFocusOnClickDegenerateInputs(t *testing.T) {
	w := newTestWindow()

	// No panic, and nothing recorded, for each degenerate case.
	listboxFocusOnClick("", false, []string{"a"}, "a", w)
	listboxFocusOnClick("lb", false, []string{"a"}, "a", nil)
	listboxFocusOnClick("lb", false, nil, "a", w)
	if got := StateReadOr(w, nsListboxFocus, "lb", -1); got != -1 {
		t.Errorf("degenerate call recorded focus %d, want none", got)
	}

	// An ID that is not in the list leaves the index alone. The list
	// still takes window focus: the click landed on it either way.
	StateMap[string, int](w, nsListboxFocus, capModerate).Set("lb", 2)
	listboxFocusOnClick("lb", false, []string{"a", "b"}, "zz", w)
	if got := StateReadOr(w, nsListboxFocus, "lb", -1); got != 2 {
		t.Errorf("unknown item moved focus to %d, want 2 unchanged", got)
	}
	if !w.IsFocus("lb") {
		t.Error("click should still give the list window focus")
	}
}

// A FocusDisabled list is not in the tab order, so a click on one must
// not pull window focus away from whatever holds it.
func TestListboxFocusOnClickFocusDisabledKeepsWindowFocus(t *testing.T) {
	w := newTestWindow()
	w.SetFocus("somewhere-else")

	listboxFocusOnClick("lb", true, []string{"a", "b"}, "b", w)

	// The row index still moves — the list tracks its own active row
	// even when it cannot hold window focus.
	if got := StateReadOr(w, nsListboxFocus, "lb", -1); got != 1 {
		t.Errorf("focus index = %d, want 1", got)
	}
	if !w.IsFocus("somewhere-else") {
		t.Error("FocusDisabled list stole window focus")
	}
}

// An ID-less option must not match the ID-less "no focus row"
// sentinel. Without the guard every row in an ID-less list reads as
// the focus row and the list paints a ring on all of them.
func TestListboxItemViewIDLessRowsTakeNoRing(t *testing.T) {
	cfg := ListboxCfg{ID: "lb-noid"}
	applyListboxDefaults(&cfg)
	w := newTestWindow()
	for _, dat := range []ListboxOption{{Name: "one"}, {Name: "two"}} {
		view := listboxItemView(w, dat, 0, cfg, nil, "", nil)
		layout := generateViewLayout(view, w)
		if e := layout.Shape.events; e != nil && e.AmendLayout != nil {
			t.Fatalf("ID-less row %q took a focus ring", dat.Name)
		}
	}
}

// The ring hook is built only when there is something to paint with,
// and it tolerates the degenerate contexts an AmendLayout slot can be
// invoked with.
func TestListboxItemRingAmendGuards(t *testing.T) {
	ring := RGB(0, 0, 255)
	if listboxItemRingAmend(false, "lb", ring) != nil {
		t.Error("non-focus row should take no hook")
	}
	if listboxItemRingAmend(true, "", ring) != nil {
		t.Error("ID-less list should take no hook")
	}
	if listboxItemRingAmend(true, "lb", Color{}) != nil {
		t.Error("unset ring colour should take no hook")
	}

	amend := listboxItemRingAmend(true, "lb", ring)
	if amend == nil {
		t.Fatal("focused row should take a hook")
	}
	w := newTestWindow()
	w.SetFocus("lb")
	// Nil layout, nil shape and nil window must all no-op, not panic.
	amend(EventCtx{nil, nil, w})
	amend(EventCtx{&Layout{}, nil, w})
	amend(EventCtx{&Layout{Shape: &Shape{}}, nil, nil})

	// A disabled row never shows focus even while the list holds it.
	disabled := Layout{Shape: &Shape{Disabled: true}}
	amend(EventCtx{&disabled, nil, w})
	if disabled.Shape.SizeBorder != 0 {
		t.Errorf("disabled row drew a ring: %v", disabled.Shape.SizeBorder)
	}
}

// The reorder path shares the focus-follows-click wiring, not just the
// ring: clicking a draggable row must move the keyboard focus index.
func TestListboxReorderClickMovesKeyboardFocus(t *testing.T) {
	cfg := ListboxCfg{ID: "lb-reo-click"}
	cfg.OnSelect = func([]string, EventCtx) {}
	applyListboxDefaults(&cfg)
	view := listboxReorderItemView(nil,
		ListboxOption{ID: "b", Name: "Beta"},
		0,
		cfg, nil, "",
		listboxTestReorderClick(&cfg, "b", 1,
			[]string{"a", "b"},
			[]string{"lb-reo-click:item:a", "lb-reo-click:item:b"}),
		"lb-reo-click:item:b",
	)
	w := newTestWindow()
	w.layout = Layout{Shape: &Shape{ID: "root"}}
	layout := generateViewLayout(view, w)

	layout.Shape.events.OnClick(
		EventCtx{&layout, &Event{MouseX: 5, MouseY: 5}, w})

	if got := StateReadOr(w, nsListboxFocus, "lb-reo-click", -1); got != 1 {
		t.Errorf("focus index = %d, want 1", got)
	}
}

func TestListboxAlwaysScrollable(t *testing.T) {
	// #504: the Scrollable opt-in is gone, so a plain list joins the
	// scroll system with no flag. Previously this shape carried
	// Scrollable=false and its wheel events went nowhere.
	w := &Window{}
	layout := generateViewLayout(Listbox(ListboxCfg{
		ID:        "lb-always",
		MaxHeight: 60,
		Data: []ListboxOption{
			{ID: "a", Name: "Alpha"},
			{ID: "b", Name: "Beta"},
			{ID: "c", Name: "Gamma"},
		},
	}), w)
	if !layout.Shape.Scrollable {
		t.Error("a list must be scrollable without being asked")
	}
}

// PageUp/PageDown move by a viewport of rows, falling back to ten
// when no height resolved yet.
func TestListboxPageKeys(t *testing.T) {
	newIDs := func(n int) []string {
		ids := make([]string, n)
		for i := range ids {
			ids[i] = "id-" + strconv.Itoa(i)
		}
		return ids
	}
	page := func(w *Window, ids []string, key KeyCode, rowH, listH float32) *Event {
		e := &Event{KeyCode: key}
		listboxOnKeyDown("lb-page", ids, false,
			func([]string, EventCtx) {}, nil, "lb-page",
			rowH, listH, nil, soundCues{}, e, w)
		return e
	}

	w := newTestWindow()
	ids := newIDs(100)
	e := page(w, ids, KeyPageDown, 20, 100)
	if !e.IsHandled {
		t.Error("PageDown must be handled")
	}
	if got := StateReadOr(w, nsListboxFocus, "lb-page", -1); got != 5 {
		t.Fatalf("PageDown focus = %d, want 5", got)
	}
	// Row 5 spans [100,120) in a 100 px viewport, so scrolling it
	// into view parks its bottom at the viewport bottom.
	if got := w.scrollY().GetOr("lb-page", 0); got != -20 {
		t.Fatalf("PageDown scroll = %v, want -20", got)
	}

	e = page(w, ids, KeyPageUp, 20, 100)
	if !e.IsHandled {
		t.Error("PageUp must be handled")
	}
	if got := StateReadOr(w, nsListboxFocus, "lb-page", -1); got != 0 {
		t.Fatalf("PageUp focus = %d, want 0", got)
	}

	// Without a resolved height the page is ten rows.
	w2 := newTestWindow()
	e = page(w2, ids, KeyPageDown, 20, 0)
	if !e.IsHandled {
		t.Error("heightless PageDown must be handled")
	}
	if got := StateReadOr(w2, nsListboxFocus, "lb-page", -1); got != 10 {
		t.Fatalf("heightless PageDown focus = %d, want 10", got)
	}
}

// A row's label is single-line: uniform-height virtualization
// assumes one row height, so a wrapped label would drift every
// position below it.
func TestListboxRowTextSingleLine(t *testing.T) {
	w := &Window{}
	layout := generateViewLayout(Listbox(ListboxCfg{
		ID: "lb-single",
		Data: []ListboxOption{
			{ID: "a", Name: "a name long enough to wrap in any narrow list"},
		},
	}), w)
	rows := listboxRows(&layout)
	if len(rows) != 1 {
		t.Fatalf("rows = %d, want 1", len(rows))
	}
	found := false
	var walk func(l *Layout)
	walk = func(l *Layout) {
		if l.Shape != nil && l.Shape.TC != nil && l.Shape.TC.Text != "" {
			found = true
			if l.Shape.TC.TextMode != TextModeSingleLine {
				t.Errorf("row text mode = %v, want single-line", l.Shape.TC.TextMode)
			}
		}
		for i := range l.Children {
			walk(&l.Children[i])
		}
	}
	walk(&rows[0])
	if !found {
		t.Fatal("no row text found")
	}
}

func TestListboxNoHeightBuildsProbe(t *testing.T) {
	// The edge #504 calls out: with no resolved height there is
	// nothing to window against, so a bounded probe builds instead
	// of every row. It must degrade quietly, not panic or drop rows.
	w := &Window{}
	cfg := &ListboxCfg{
		ID:   "lb-zero",
		Data: listboxTestData(500),
	}
	cache := &listboxCache{}
	first, last, virtualize, listH, _, _ := listboxVisibleRange(cfg, cache, w)
	if !virtualize {
		t.Error("heightless list must take the probe path")
	}
	if listH != 0 {
		t.Errorf("listH = %v, want 0", listH)
	}
	if first != 0 || last != virtualListProbeRows-1 {
		t.Errorf("range = (%d,%d), want probe (0,%d)",
			first, last, virtualListProbeRows-1)
	}
	// A short list builds every row: the probe covers it whole.
	short := &ListboxCfg{ID: "lb-zero-short", Data: listboxTestData(2)}
	first, last, _, _, _, _ = listboxVisibleRange(short, &listboxCache{}, w)
	if first != 0 || last != 1 {
		t.Errorf("short range = (%d,%d), want (0,1)", first, last)
	}
}

// Every reorderable row carries the layout ID listboxItemID composes
// for it, also when subheadings sit between rows and the list is
// scrolled so the window starts mid-list. The rows reuse the IDs
// listboxItemLayoutIDs already composed for drag tracking, indexed by
// drag index minus midsOffset; this pins that the two agree.
func TestListboxReorderRowLayoutIDs(t *testing.T) {
	data := make([]ListboxOption, 0, 120)
	for i := range 100 {
		if i%10 == 0 {
			s := strconv.Itoa(i)
			data = append(data, ListboxOption{
				ID: "h-" + s, Name: "Head " + s, isSubheading: true})
		}
		data = append(data, listboxTestData(i + 1)[i])
	}
	for _, scroll := range []float32{0, -900} {
		w := newTestWindow()
		w.scrollY().Set("lb-reo-ids", scroll)
		layout := generateViewLayout(Listbox(ListboxCfg{
			ID:          "lb-reo-ids",
			MaxHeight:   220,
			Data:        data,
			Reorderable: true,
			OnSelect:    func([]string, EventCtx) {},
			OnReorder:   func(string, string, EventCtx) {},
		}), w)
		got := 0
		firstName := ""
		for _, row := range listboxRows(&layout) {
			if row.Shape.ID == "" || row.Shape.A11YRole != AccessRoleListItem {
				continue
			}
			name := row.Shape.a11Y.Label
			if firstName == "" {
				firstName = name
			}
			var want string
			for i := range data {
				if data[i].Name == name {
					want = listboxItemID("lb-reo-ids", data[i].ID)
				}
			}
			if row.Shape.ID != want {
				t.Errorf("scroll %v: row %q ID = %q, want %q",
					scroll, name, row.Shape.ID, want)
			}
			got++
		}
		if got == 0 {
			t.Fatalf("scroll %v: no reorderable rows built", scroll)
		}
		// The scrolled window must start past the first rows, or the
		// midsOffset path goes untested.
		if scroll != 0 && firstName == data[1].Name {
			t.Fatalf("scroll %v: window starts at the top", scroll)
		}
	}
}
