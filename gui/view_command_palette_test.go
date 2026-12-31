package gui

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestCommandPaletteHidden(t *testing.T) {
	w := &Window{}
	v := CommandPalette(CommandPaletteCfg{
		ID: "cp-hidden",
		Items: []CommandPaletteItem{
			{ID: "save", Label: "Save"},
		},
		OnAction: func(_ string, ctx EventCtx) {},
	})
	layout := generateViewLayout(v, w)
	if layout.Shape.shapeType == shapeDrawCanvas {
		t.Error("hidden palette should not be canvas")
	}
}

func TestCommandPaletteVisible(t *testing.T) {
	w := &Window{}
	CommandPaletteShow("__cmd_palette__", w)

	v := CommandPalette(CommandPaletteCfg{
		ID: "__cmd_palette__",
		Items: []CommandPaletteItem{
			{ID: "save", Label: "Save", Detail: "Ctrl+S"},
			{ID: "open", Label: "Open", Detail: "Ctrl+O"},
		},
		OnAction: func(_ string, ctx EventCtx) {},
	})
	layout := generateViewLayout(v, w)
	if len(layout.Children) == 0 {
		t.Error("visible palette should have children")
	}
}

// The palette's highlighted row paints the subtle wash, so its
// label keeps the body color; the other rows keep it too
// (visual-refresh §4.3).
func TestCommandPaletteHighlightedTextColor(t *testing.T) {
	w := &Window{}
	CommandPaletteShow("cp-sel-text", w)

	v := CommandPalette(CommandPaletteCfg{
		ID: "cp-sel-text",
		Items: []CommandPaletteItem{
			{ID: "save", Label: "Save"},
			{ID: "open", Label: "Open"},
		},
		OnAction: func(_ string, ctx EventCtx) {},
	})
	layout := generateViewLayout(v, w)
	if len(layout.Children) == 0 {
		t.Fatal("visible palette should have children")
	}
	// The highlighted row paints the subtle wash, so its label keeps
	// the body color — a tint needs no paired foreground
	// (visual-refresh §4.3).
	if got := textColorOf(t, w, v, "Save"); !got.Eq(defaultTextStyle.Color) {
		t.Errorf("highlighted row color = %v, want body %v",
			got, defaultTextStyle.Color)
	}
	if got := textColorOf(t, w, v, "Open"); !got.Eq(defaultTextStyle.Color) {
		t.Errorf("plain row color = %v, want body %v",
			got, defaultTextStyle.Color)
	}
}

func TestCommandPaletteShowDismiss(t *testing.T) {
	w := &Window{}
	id := "cp-sd"
	CommandPaletteShow(id, w)
	if !CommandPaletteIsVisible(id, w) {
		t.Error("expected visible after show")
	}
	CommandPaletteDismiss(id, w)
	if CommandPaletteIsVisible(id, w) {
		t.Error("expected hidden after dismiss")
	}
}

func TestCommandPaletteToggle(t *testing.T) {
	w := &Window{}
	id := "cp-tog"
	CommandPaletteToggle(id, w)
	if !CommandPaletteIsVisible(id, w) {
		t.Error("first toggle should show")
	}
	CommandPaletteToggle(id, w)
	if CommandPaletteIsVisible(id, w) {
		t.Error("second toggle should hide")
	}
}

func TestPaletteOnKeyDownEscape(t *testing.T) {
	w := &Window{}
	CommandPaletteShow("cp-esc", w)
	dismissed := false
	e := &Event{KeyCode: KeyEscape}
	items := []listCoreItem{{ID: "a", Label: "A"}}
	paletteOnKeyDown("cp-esc", nil,
		func(_ *Window) { dismissed = true },
		items, []string{"a"}, e, w)
	if !dismissed {
		t.Error("escape should dismiss")
	}
	if CommandPaletteIsVisible("cp-esc", w) {
		t.Error("should be hidden after escape")
	}
}

func TestPaletteOnKeyDownSelect(t *testing.T) {
	w := &Window{}
	CommandPaletteShow("cp-sel", w)
	selected := ""
	e := &Event{KeyCode: KeyEnter}
	items := []listCoreItem{
		{ID: "cmd1", Label: "Cmd1"},
		{ID: "cmd2", Label: "Cmd2"},
	}
	paletteOnKeyDown("cp-sel",
		func(id string, ctx EventCtx) { selected = id },
		nil,
		items, []string{"cmd1", "cmd2"}, e, w)
	if selected != "cmd1" {
		t.Errorf("selected = %q, want cmd1", selected)
	}
}

func TestPaletteOnKeyDownDisabledBlocked(t *testing.T) {
	w := &Window{}
	CommandPaletteShow("cp-dis", w)
	selected := ""
	e := &Event{KeyCode: KeyEnter}
	items := []listCoreItem{
		{ID: "cmd1", Label: "Cmd1", Disabled: true},
	}
	paletteOnKeyDown("cp-dis",
		func(id string, ctx EventCtx) { selected = id },
		nil,
		items, []string{"cmd1"}, e, w)
	if selected != "" {
		t.Errorf("disabled item should not be selectable, got %q", selected)
	}
	if !e.IsHandled {
		t.Error("Enter on disabled item should still mark event handled")
	}
}

func TestPaletteOnKeyDownArrowCycle(t *testing.T) {
	w := &Window{}
	id := "cp-nav"
	CommandPaletteShow(id, w)
	items := []listCoreItem{
		{ID: "a", Label: "A"},
		{ID: "b", Label: "B"},
		{ID: "c", Label: "C"},
	}
	ids := []string{"a", "b", "c"}

	// Arrow down from 0 -> 1.
	e := &Event{KeyCode: KeyDown}
	paletteOnKeyDown(id, nil, nil, items, ids, e, w)
	sh := StateMap[string, int](w, nsCmdPaletteHighlight, capModerate)
	cur, _ := sh.Get(id)
	if cur != 1 {
		t.Errorf("after down: highlight = %d, want 1", cur)
	}

	// Arrow down again -> 2.
	e = &Event{KeyCode: KeyDown}
	paletteOnKeyDown(id, nil, nil, items, ids, e, w)
	cur, _ = sh.Get(id)
	if cur != 2 {
		t.Errorf("after second down: highlight = %d, want 2", cur)
	}

	// Arrow up -> 1.
	e = &Event{KeyCode: KeyUp}
	paletteOnKeyDown(id, nil, nil, items, ids, e, w)
	cur, _ = sh.Get(id)
	if cur != 1 {
		t.Errorf("after up: highlight = %d, want 1", cur)
	}
}

func TestPaletteQueryFiltering(t *testing.T) {
	w := &Window{}
	id := "cp-filter"
	CommandPaletteShow(id, w)

	makeView := func(query string) {
		StateMap[string, string](w, nsCmdPaletteQuery, capModerate).
			Set(id, query)
		v := CommandPalette(CommandPaletteCfg{
			ID: id,
			Items: []CommandPaletteItem{
				{ID: "save", Label: "Save"},
				{ID: "open", Label: "Open"},
				{ID: "search", Label: "Search"},
			},
			OnAction: func(_ string, ctx EventCtx) {},
		})
		_ = generateViewLayout(v, w)
	}

	// Filter for "sa" should narrow results.
	makeView("sa")
	cm := StateMapRead[string, *cmdPaletteItemsCache](w, nsCmdPaletteItems)
	cache, _ := cm.Get(id)
	if len(cache.filtered) >= 3 {
		t.Errorf("filtering 'sa': got %d items, expected fewer than 3",
			len(cache.filtered))
	}
}

func TestCommandPaletteItemsCacheInvalidatesOnItemsChange(t *testing.T) {
	w := &Window{}
	id := "cp-cache"
	CommandPaletteShow(id, w)

	v := CommandPalette(CommandPaletteCfg{
		ID: id,
		Items: []CommandPaletteItem{
			{ID: "a", Label: "A"},
		},
		OnAction: func(_ string, ctx EventCtx) {},
	})
	_ = generateViewLayout(v, w)

	cm := StateMapRead[string, *cmdPaletteItemsCache](w, nsCmdPaletteItems)
	if cm == nil {
		t.Fatal("expected command palette items cache map")
	}
	cache, ok := cm.Get(id)
	if !ok || cache == nil {
		t.Fatal("expected command palette cache entry")
	}
	if got := len(cache.items); got != 1 {
		t.Fatalf("cache items len = %d, want 1", got)
	}

	v = CommandPalette(CommandPaletteCfg{
		ID: id,
		Items: []CommandPaletteItem{
			{ID: "a", Label: "A"},
			{ID: "b", Label: "B"},
		},
		OnAction: func(_ string, ctx EventCtx) {},
	})
	_ = generateViewLayout(v, w)
	cache, _ = cm.Get(id)
	if got := len(cache.items); got != 2 {
		t.Fatalf("cache items len = %d, want 2", got)
	}
}

func TestCommandPaletteCacheInvalidatesOnContentChange(t *testing.T) {
	w := &Window{}
	id := "cp-content"
	CommandPaletteShow(id, w)

	makeView := func(label string) uint64 {
		v := CommandPalette(CommandPaletteCfg{
			ID: id,
			Items: []CommandPaletteItem{
				{ID: "x", Label: label},
			},
			OnAction: func(_ string, ctx EventCtx) {},
		})
		_ = generateViewLayout(v, w)
		cm := StateMapRead[string, *cmdPaletteItemsCache](
			w, nsCmdPaletteItems)
		c, _ := cm.Get(id)
		return c.sourceHash
	}

	h1 := makeView("Alpha")
	h2 := makeView("Beta")
	if h1 == h2 {
		t.Error("hash should change when label changes")
	}
}

func TestPaletteScrollResetOnShow(t *testing.T) {
	w := &Window{}
	id := "cp-scroll"
	idScroll := id + ":scroll"

	// Set scroll position to simulate previous scrolling.
	sy := w.scrollY()
	sy.Set(idScroll, 150)

	CommandPaletteShow(id, w)
	scrollY, _ := sy.Get(idScroll)
	if scrollY != 0 {
		t.Errorf("scroll should reset on show, got %v", scrollY)
	}
}

func TestPaletteBackdropDismiss(t *testing.T) {
	w := &Window{}
	id := "cp-backdrop"
	CommandPaletteShow(id, w)

	dismissed := false
	v := CommandPalette(CommandPaletteCfg{
		ID:       id,
		Items:    []CommandPaletteItem{{ID: "a", Label: "A"}},
		OnAction: func(_ string, ctx EventCtx) {},
		OnDismiss: func(_ *Window) {
			dismissed = true
		},
	})
	layout := generateViewLayout(v, w)

	// The wrapper's first child is the backdrop float with OnClick.
	backdrop := &layout.Children[0]
	if backdrop.Shape.events == nil || backdrop.Shape.events.OnClick == nil {
		t.Fatal("backdrop should have OnClick")
	}
	// Go through callRelative rather than calling OnClick directly:
	// the real dispatch path; the callback itself must consume the click.
	e := &Event{}
	callRelative(backdrop, e, w, backdrop.Shape.events.OnClick, evClick)
	if !dismissed {
		t.Error("backdrop click should trigger OnDismiss")
	}
	if !e.IsHandled {
		t.Error("backdrop click should mark event handled")
	}
	if CommandPaletteIsVisible(id, w) {
		t.Error("palette should be hidden after backdrop click")
	}
}

func TestPaletteOnEnterSelectsHighlighted(t *testing.T) {
	w := &Window{}
	id := "cp-enter"
	CommandPaletteShow(id, w)

	// Highlight index 1.
	sh := StateMap[string, int](w, nsCmdPaletteHighlight, capModerate)
	sh.Set(id, 1)

	selected := ""
	items := []listCoreItem{
		{ID: "a", Label: "A"},
		{ID: "b", Label: "B"},
	}
	ids := []string{"a", "b"}
	onEnter := makePaletteOnEnter(id,
		func(itemID string, ctx EventCtx) { selected = itemID },
		nil, items, ids)

	e := &Event{KeyCode: KeyEnter}
	onEnter(EventCtx{nil, e, w})
	if selected != "b" {
		t.Errorf("OnEnter selected = %q, want b", selected)
	}
	if CommandPaletteIsVisible(id, w) {
		t.Error("palette should dismiss after Enter select")
	}
	if !e.IsHandled {
		t.Error("Enter must be consumed, or it also submits a Form around the palette")
	}
}

func TestPaletteOnEnterDisabledBlocked(t *testing.T) {
	w := &Window{}
	id := "cp-enter-dis"
	CommandPaletteShow(id, w)

	selected := ""
	items := []listCoreItem{
		{ID: "a", Label: "A", Disabled: true},
	}
	ids := []string{"a"}
	onEnter := makePaletteOnEnter(id,
		func(itemID string, ctx EventCtx) { selected = itemID },
		nil, items, ids)

	e := &Event{KeyCode: KeyEnter}
	onEnter(EventCtx{nil, e, w})
	if selected != "" {
		t.Errorf("disabled item should not select, got %q", selected)
	}
	if !e.IsHandled {
		t.Error("Enter on a disabled item must still be consumed, or it " +
			"submits a Form around the palette")
	}
}

func TestPaletteKeyboardDispatchIntegration(t *testing.T) {
	w := &Window{}
	id := "cp-integ"
	CommandPaletteShow(id, w)

	selected := ""
	v := CommandPalette(CommandPaletteCfg{
		ID: id,
		Items: []CommandPaletteItem{
			{ID: "alpha", Label: "Alpha"},
			{ID: "beta", Label: "Beta"},
			{ID: "gamma", Label: "Gamma"},
		},
		OnAction: func(itemID string, ctx EventCtx) {
			selected = itemID
		},
	})
	layout := generateViewLayout(v, w)

	// Arrow down through keydownHandler (full dispatch).
	e := &Event{KeyCode: KeyDown, Type: EventKeyDown}
	keydownHandler(&layout, e, w)
	if !e.IsHandled {
		t.Fatal("arrow down should be handled")
	}
	sh := StateMap[string, int](w, nsCmdPaletteHighlight, capModerate)
	cur, _ := sh.Get(id)
	if cur != 1 {
		t.Errorf("highlight after down = %d, want 1", cur)
	}

	// Re-generate layout after state change.
	layout = generateViewLayout(v, w)

	// Enter through keydownHandler to select.
	e = &Event{KeyCode: KeyEnter, Type: EventKeyDown}
	keydownHandler(&layout, e, w)
	if selected != "beta" {
		t.Errorf("selected = %q, want beta", selected)
	}

	// Palette should be dismissed.
	if CommandPaletteIsVisible(id, w) {
		t.Error("palette should be dismissed after Enter")
	}
}

func TestPaletteFloatZIndexDefault(t *testing.T) {
	cfg := CommandPaletteCfg{}
	applyCommandPaletteDefaults(&cfg)
	if cfg.FloatZIndex != 1000 {
		t.Errorf("FloatZIndex = %d, want 1000", cfg.FloatZIndex)
	}
}

// The results viewport is always Scrollable, so the virtualized
// window has to follow the real scroll offset. It used to be read
// only when Cfg.Scrollable was set, which pinned the window at index
// 0: the viewport scrolled but the rows did not, so a scrolled
// palette showed the trailing transparent spacer instead of items.
// Cfg.Scrollable is left unset here on purpose — that is the case
// that used to break.
func TestCommandPaletteScrollFollowsOffset(t *testing.T) {
	w := &Window{}
	const id = "cp-scroll-follow"
	CommandPaletteShow(id, w)

	items := make([]CommandPaletteItem, 200)
	for i := range items {
		items[i] = CommandPaletteItem{
			ID:    "cmd-" + itoa(i),
			Label: "Command " + itoa(i),
		}
	}
	cfg := CommandPaletteCfg{
		ID:        id,
		Items:     items,
		MaxHeight: 200,
		OnAction:  func(_ string, _ EventCtx) {},
	}

	// Unscrolled: the window starts at the top.
	if first, _ := paletteRowRange(t, w, cfg); first != 0 {
		t.Fatalf("unscrolled palette: first row = %d, want 0", first)
	}

	// Scroll well past the first screen. Offsets are negative.
	w.scrollY().Set(ScopeID(id, "scroll"), -1000)
	first, last := paletteRowRange(t, w, cfg)
	if first == 0 {
		t.Error("scrolled palette still renders from row 0; the " +
			"virtualized window is not following the scroll offset")
	}
	if last <= first {
		t.Errorf("scrolled palette rendered no rows: first=%d last=%d",
			first, last)
	}

	// Scrolled past the end: the range clamps to the last index, so the
	// tail renders. This is the symptom the bug produced -- an offset
	// beyond the window used to leave only the trailing spacer.
	w.scrollY().Set(ScopeID(id, "scroll"), -1_000_000)
	_, last = paletteRowRange(t, w, cfg)
	if want := len(items) - 1; last != want {
		t.Errorf("palette scrolled to the bottom: last row = %d, want %d",
			last, want)
	}
}

// paletteRowRange returns the index of the first and last item row
// the palette actually built, read back from the rendered labels.
func paletteRowRange(
	t *testing.T, w *Window, cfg CommandPaletteCfg,
) (int, int) {
	t.Helper()
	layout := generateViewLayout(CommandPalette(cfg), w)
	first, last := -1, -1
	var walk func(Layout)
	walk = func(l Layout) {
		if l.Shape != nil && l.Shape.shapeType == shapeText &&
			l.Shape.TC != nil {
			if idx, ok := paletteLabelIndex(l.Shape.TC.Text); ok {
				if first < 0 || idx < first {
					first = idx
				}
				if idx > last {
					last = idx
				}
			}
		}
		for i := range l.Children {
			walk(l.Children[i])
		}
	}
	walk(layout)
	if first < 0 {
		t.Fatal("palette rendered no item rows")
	}
	return first, last
}

// paletteLabelIndex parses "Command 42" back to 42. Anything else --
// the placeholder, a detail line -- is not an item row.
func paletteLabelIndex(text string) (int, bool) {
	rest, ok := strings.CutPrefix(text, "Command ")
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(rest)
	if err != nil {
		return 0, false
	}
	return n, true
}

// The palette rows are cached across frames. A click on a cached row must
// call the OnAction and OnDismiss of the current frame, including one that
// was added or removed after the row was built (#1765).
func TestCommandPaletteCachedRowCallsCurrentCallbacks(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	var log []string
	// One view generator for every round: SetView clears widget state, and
	// with it the row cache under test.
	current := ""
	w.TestRender(func(*Window) View {
		tag := current
		cfg := CommandPaletteCfg{
			ID:    "pal",
			Items: []CommandPaletteItem{{ID: "a", Label: "Alpha"}},
		}
		if tag != "" {
			cfg.OnAction = func(id string, _ EventCtx) {
				log = append(log, tag+" action "+id)
			}
			cfg.OnDismiss = func(*Window) {
				log = append(log, tag+" dismiss")
			}
		}
		return Column(ContainerCfg{
			Sizing:  FillFill,
			Content: []View{CommandPalette(cfg)},
		})
	})
	// "" renders the palette with no callbacks: nil to non-nil and back.
	for _, tag := range []string{"", "first", "second", ""} {
		log = nil
		current = tag
		w.TestRender(nil)
		CommandPaletteShow("pal", w)
		s := comboboxTextShape(w.TestRender(nil), "Alpha")
		if s == nil {
			t.Fatal("no Alpha row")
		}
		paletteTestPress(w, s.X+s.Width/2, s.Y+s.Height/2)
		if CommandPaletteIsVisible("pal", w) {
			t.Fatalf("%q: row press did not close the palette", tag)
		}
		var want []string
		if tag != "" {
			want = []string{tag + " action a", tag + " dismiss"}
		}
		if !slices.Equal(log, want) {
			t.Errorf("%q: calls = %q, want %q", tag, log, want)
		}
	}
}

// The cached rows hold the highlight color, so a change to it must rebuild
// them. New callbacks must not: the rows read them at click time (#1765).
func TestCommandPaletteRowCacheKey(t *testing.T) {
	for _, tc := range []struct {
		name    string
		change  func(*CommandPaletteCfg)
		rebuild bool
	}{
		{"new callbacks", func(c *CommandPaletteCfg) {
			c.OnAction = func(string, EventCtx) {}
			c.OnDismiss = func(*Window) {}
		}, false},
		{"highlight color", func(c *CommandPaletteCfg) {
			c.ColorHighlightSubtle = RGB(1, 2, 3)
		}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := NewTestWindow(t, WindowCfg{})
			cfg := CommandPaletteCfg{
				ID:    "pal",
				Items: []CommandPaletteItem{{ID: "a", Label: "Alpha"}},
			}
			view := func(*Window) View {
				return Column(ContainerCfg{Content: []View{CommandPalette(cfg)}})
			}
			w.TestRender(view)
			CommandPaletteShow("pal", w)
			w.TestRender(nil)
			cache, ok := StateMap[string, *cmdPaletteItemsCache](
				w, nsCmdPaletteItems, capModerate).Get("pal")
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
