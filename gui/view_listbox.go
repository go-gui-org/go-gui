package gui

import "slices"

var listboxItemPad = PaddingTwoFive

type listboxView struct {
	cfg ListboxCfg
}

type listboxCache struct {
	itemIDs         []string
	itemDataIndices []int
	dataHash        uint64
	// dragIdxByRow memoizes the reorder map, which only depends on
	// the data dataHash already tracks. dragHash is the dataHash it
	// was built against; a mismatch rebuilds once per data change
	// instead of once per frame.
	dragIdxByRow []int
	dragHash     uint64
	// resolvedH is the list's height as resolved by the layout
	// engine, captured after arrange (AmendLayout) each frame. The
	// view phase runs before sizing, so virtualization under Fill
	// sizing reads this from the previous frame. 0 until the first
	// frame has been arranged.
	resolvedH float32
	// hSeen records that AmendLayout has run at least once, so a
	// persistent 0 can be distinguished from "not arranged yet".
	hSeen bool
	// modelHash is the dataHash the measured height model was last
	// keyed against. A different hash with the same row count is a
	// reorder, which the model's own count check cannot see.
	modelHash uint64
}

// ListboxOption represents one row in a Listbox.
type ListboxOption struct {
	// ID names the row for SelectedIDs and OnSelect. It must be unique in
	// the list.
	ID string
	// Name is the text the row shows.
	Name string
	// Value is for the app. The Listbox does not read it.
	Value        string
	isSubheading bool
}

// ListboxRowState is what a Listbox tells ItemView about the row it is
// building.
type ListboxRowState struct {
	// Selected reports that the row's ID is in SelectedIDs.
	Selected bool
	// Focused reports that the row is the list's active row, the one the
	// keyboard acts on. The focus ring paints on it only while the list
	// holds window focus; the list decides that after layout, so it is
	// not known here.
	Focused bool
	// Index is the row's position in Data. Subheadings count, so it is
	// the index space of Window.ScrollToIndex.
	Index int
}

// ListboxCfg configures a listbox view.
type ListboxCfg struct {
	// TextStyle styles the row text. Zero takes the theme default.
	TextStyle TextStyle
	// SubheadingStyle styles the subheader rows (options with
	// isSubheading set). Zero takes the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	SubheadingStyle TextStyle
	// OnSelect runs with the new list of selected IDs when a row is
	// clicked, or on Enter or Space for the highlighted row. A single
	// list reports that one ID. With Multiple, a click on a selected row
	// removes it and a click on any other row adds it. The list keeps no
	// selection: pass the result back as SelectedIDs. Without OnSelect,
	// rows ignore clicks and keys, and show no hover. The EventCtx has no
	// Layout.
	OnSelect func([]string, EventCtx)
	// OnReorder runs with the moved row's ID and the ID of the row it now
	// goes before ("" for the end). The app reorders Data. It needs
	// Reorderable.
	OnReorder func(string, string, EventCtx)

	ID string `gui:"auto"`

	A11YCfg
	// SelectedIDs are the selected rows, by ListboxOption.ID. The app
	// owns them.
	SelectedIDs []string
	// Items is a convenience field for simple string lists. Each
	// string becomes a ListboxOption with ID==Name==Value. When
	// set, Items takes precedence over Data.
	Items []string
	// Data are the rows, in order. NewListboxSubheading makes a caption
	// row, which cannot be selected or focused.
	Data []ListboxOption
	// ItemView builds the content of one selectable row, in place of the
	// row's Name as one line of text. It can return any View: a Row with
	// an icon, a title and a second line of text, for example. Nil shows
	// Name.
	//
	// The list still owns the row. It paints the fill, the hover and the
	// focus ring, adds the row padding, handles click, drag and keys, and
	// gives the row its accessibility label (ListboxOption.Name). Subheadings
	// never call ItemView.
	//
	// No row height is needed. With ItemView the list measures each built
	// row and keeps the heights, so rows may differ in height and wrapped
	// text is fine. The first frame uses an estimate; the list then
	// corrects the scroll position without a visible jump. A row whose
	// content changes size later, such as an image that loads, is
	// measured again on the next frame.
	//
	// The content gets the row's width. Keep it non-interactive: keyboard
	// focus belongs to the list, and a child that consumes a click stops
	// the row from selecting. ItemView runs for the built rows only, once
	// per frame, so keep it cheap.
	//
	// An ID set inside the content must be unique in the window. Rows of
	// a plain list have no ID scope of their own, so build the ID from
	// the option, for example ScopeID(opt.ID, "detail"). Reorderable
	// rows are already scoped by their option ID.
	ItemView func(opt ListboxOption, state ListboxRowState) View
	// Padding insets the rows from the list's border. Unset takes the
	// theme default.
	Padding Padding
	// Radius and SizeBorder style the list's frame. Unset takes the
	// theme default.
	Radius     Radius
	SizeBorder Border
	// Height sets the list's height directly. Row virtualization
	// needs a resolved height: with Height or MaxHeight the list
	// virtualizes from the first frame; under Fill sizing the
	// resolved height is read back from the previous frame's
	// arrange, so the first frame builds every row once.
	Height float32
	// MinWidth, MaxWidth and MinHeight bound the list's size.
	MinWidth  float32
	MaxWidth  float32
	MinHeight float32
	// MaxHeight caps the list's height. Like Height, it resolves the
	// height virtualization needs.
	MaxHeight float32
	// FocusDisabled opts out of the default-on focus.
	FocusDisabled bool
	// Color is the list's resting fill. See Colors.
	Color Color
	// Colors sets the per-state colors. Color above sets only the resting
	// fill and wins over Base. Hover/Click/Focus use Colors.Base, else the theme.
	Colors ColorSet
	// ColorSelect is a deprecated alias for Colors.Selected: when
	// Colors.Selected is unset, a set ColorSelect becomes the
	// selected row fill. Prefer Colors.Selected directly.
	ColorSelect Color
	// Sizing is the list's size mode. A Fill axis gets its height from
	// the arranged layout of the previous frame.
	Sizing Sizing
	// Multiple lets the user select more than one row.
	Multiple bool
	// Disabled stops all input.
	Disabled bool
	// Invisible drops the list: it takes no space and draws nothing.
	Invisible bool
	// Reorderable lets the user drag rows, or move one with Alt+arrow. It
	// does nothing without OnReorder.
	Reorderable bool

	// Sound overrides the theme's selection cue for this instance.
	// SoundNone (the zero value) takes the theme's cue for that role,
	// which is itself silent unless the app opted in (issue #446).
	// exportaudit:keep — caller-facing config (issue #467)
	Sound SoundCue

	// SoundDisabled suppresses every row's sound regardless of the theme
	// and of Sound above.
	// exportaudit:keep — caller-facing config (issue #467)
	SoundDisabled bool
}

// ListboxOption helpers.

// NewListboxOption constructs a ListboxOption.
func NewListboxOption(id, name, value string) ListboxOption {
	return ListboxOption{ID: id, Name: name, Value: value}
}

// NewListboxSubheading constructs a subheading row.
func NewListboxSubheading(id, title string) ListboxOption {
	return ListboxOption{ID: id, Name: title, isSubheading: true}
}

// Listbox creates a listbox view.
func Listbox(cfg ListboxCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go.
	if cfg.ID == "" {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("listbox")
			return Listbox(autoCfg)
		})
	}
	applyListboxDefaults(&cfg)
	if len(cfg.Items) > 0 {
		n := min(len(cfg.Items), maxDataConvLen)
		cfg.Data = make([]ListboxOption, n)
		for i := range n {
			cfg.Data[i] = ListboxOption{
				ID: cfg.Items[i], Name: cfg.Items[i],
				Value: cfg.Items[i]}
		}
	}
	// Every list takes the virtualizing path since #504 removed
	// the Scrollable opt-in: with no configured height,
	// virtualization starts on the second frame once Arrange has
	// resolved one.
	return &listboxView{cfg: cfg}
}

func (lv *listboxView) GenerateLayout(w *Window) Layout {
	cfg := &lv.cfg

	// One resolved identity for every key below; see (*Window).EffID.
	cfg.ID = w.EffID(cfg.ID)

	dn := &defaultListboxStyle
	sizeBorder := cfg.SizeBorder.Or(dn.SizeBorder)
	radius := cfg.Radius.Or(dn.Radius)

	cache := listboxEnsureCache(cfg, w)
	selectedSet := listCoreSelectedSet(cfg.SelectedIDs)

	first, last, virtualize, listH, rowH, measured :=
		listboxVisibleRange(cfg, cache, w)

	listboxID := cfg.ID
	isMultiple := cfg.Multiple
	onSelect := cfg.OnSelect
	selectedIDs := cfg.SelectedIDs
	// Resolved once, at generation time: the keyboard path calls
	// onSelect with a nil Layout, so it carries its cues by value
	// rather than reading them off a shape (issue #468).
	keyCues := resolveSoundCues(
		guiTheme.Sounds.Selection, cfg.Sound, cfg.SoundDisabled)
	itemIDs := cache.itemIDs
	itemDataIndices := cache.itemDataIndices

	// Keyboard focus highlight.
	lbf := StateMap[string, int](w, nsListboxFocus, capModerate)
	// Default 0: start at first item; bounds-checked below.
	focusIdx := lbf.GetOr(cfg.ID, 0)
	var focusedID string
	if focusIdx >= 0 && focusIdx < len(itemIDs) {
		focusedID = itemIDs[focusIdx]
	}

	canReorder := cfg.Reorderable && cfg.OnReorder != nil
	var drag dragReorderState
	if canReorder {
		drag = dragReorderGet(w, cfg.ID)
	}
	dragging := canReorder && drag.active && !drag.cancelled
	onReorder := cfg.OnReorder
	scrollID := cfg.ID

	dragIdxByRow := listboxDragIndexByRowCached(cache, cfg, canReorder)
	itemLayoutIDs, midsOffset := listboxItemLayoutIDs(
		cfg, canReorder, first, last, itemDataIndices)

	if canReorder && (drag.started || drag.active) {
		dragReorderIDsMetaSet(w, cfg.ID, itemIDs)
	}

	list, ghostContent := listboxBuildItems(w,
		cfg, selectedSet, focusedID, dragIdxByRow,
		itemIDs, itemLayoutIDs, midsOffset, scrollID,
		canReorder, dragging, drag,
		virtualize, first, last, rowH, measured)

	if dragging && drag.currentIndex >= len(itemIDs) {
		list = append(list,
			dragReorderGapView(drag, dragReorderVertical))
	}
	if dragging && ghostContent != nil {
		list = append(list,
			dragReorderGhostView(drag, ghostContent))
	}

	return generateViewLayout(Column(ContainerCfg{
		ID:       cfg.ID,
		A11YRole: AccessRoleList,
		A11YCfg: A11YCfg{
			A11YLabel:       a11yLabel(cfg.A11YLabel, cfg.ID),
			A11YDescription: cfg.A11YDescription,
		},
		Focusable:  !cfg.FocusDisabled,
		Scrollable: true,
		AmendLayout: amendAll(
			listboxAmendLayout(cache, measured, dragging),
			focusRingAmend(Color{}, cfg.Colors.BorderFocus)),
		OnKeyDown: func(ctx EventCtx) {
			if canReorder {
				if dragReorderEscape(
					listboxID, ctx.Event.KeyCode, ctx.Window) {
					ctx.Consume()
					return
				}
				lbf = StateMap[string, int](
					ctx.Window, nsListboxFocus, capModerate)
				// Default 0: bounds-checked before use; zero index handled.
				curIdx := lbf.GetOr(listboxID, 0)
				if curIdx >= 0 && curIdx < len(itemIDs) &&
					dragReorderKeyboardMove(ctx.Event.KeyCode,
						ctx.Event.Modifiers, dragReorderVertical,
						curIdx, itemIDs, onReorder, keyCues.act,
						ctx.Window) {
					ctx.Consume()
					return
				}
			}
			listboxOnKeyDown(listboxID, itemIDs,
				isMultiple, onSelect, selectedIDs,
				scrollID, rowH, listH, itemDataIndices, keyCues,
				ctx.Event, ctx.Window)
		},
		Width:       cfg.MaxWidth,
		Height:      cfg.Height,
		MinWidth:    cfg.MinWidth,
		MaxWidth:    cfg.MaxWidth,
		MinHeight:   cfg.MinHeight,
		MaxHeight:   cfg.MaxHeight,
		Color:       cfg.Colors.Base,
		ColorBorder: cfg.Colors.Border,
		SizeBorder:  BorderPx(sizeBorder),
		Radius:      RadiusPx(radius),
		Padding:     cfg.Padding,
		Sizing:      cfg.Sizing,
		Spacing:     NoSpacing,
		Disabled:    cfg.Disabled,
		Invisible:   cfg.Invisible,
		Content:     list,
	}), w)
}

// listboxEnsureCache returns or creates the listbox cache for
// the given config, refreshing item IDs when data changes.
func listboxEnsureCache(cfg *ListboxCfg, w *Window) *listboxCache {
	cacheMap := StateMap[string, *listboxCache](
		w, nsListboxCache, capModerate)
	cache, ok := cacheMap.Get(cfg.ID)
	if !ok || cache == nil {
		cache = &listboxCache{}
		cacheMap.Set(cfg.ID, cache)
	}
	dataHash := listboxDataHash(cfg.Data)
	if cache.dataHash != dataHash || len(cache.itemIDs) == 0 {
		itemIDs := make([]string, 0, len(cfg.Data))
		indices := make([]int, 0, len(cfg.Data))
		for i := range cfg.Data {
			if !cfg.Data[i].isSubheading {
				itemIDs = append(itemIDs, cfg.Data[i].ID)
				indices = append(indices, i)
			}
		}
		cache.itemIDs = itemIDs
		cache.itemDataIndices = indices
		cache.dataHash = dataHash
	}
	return cache
}

// listboxVisibleRange computes the visible row range and
// virtualization parameters for the listbox. The height comes from
// Cfg.Height, then MaxHeight, then the cache's resolvedH — the
// height the layout engine allocated last frame, which is how Fill
// sizing virtualizes.
//
// measured is the per-row height model when ItemView is set, else nil.
// Plain rows are one line of text, so one rowH describes them all; a
// custom row has a height only arrange knows, so the list measures it
// (listboxMeasuredModel) and the range and spacers follow the model.
func listboxVisibleRange(
	cfg *ListboxCfg, cache *listboxCache, w *Window,
) (first, last int, virtualize bool, listH, rowH float32,
	measured *listHeightModel,
) {
	first = 0
	last = len(cfg.Data) - 1
	virtualize = true
	listH = cfg.Height
	if listH <= 0 {
		listH = cfg.MaxHeight
	}
	if listH <= 0 {
		listH = cache.resolvedH
	}
	rowH = listCoreRowHeightEstimate(cfg.TextStyle, listboxItemPad, w)
	if !virtualize || len(cfg.Data) == 0 {
		return first, last, false, listH, rowH, nil
	}
	if cfg.ItemView != nil {
		measured = listboxMeasuredModel(cfg, cache, w, rowH)
	}
	if measured == nil {
		// Register the same rowH the spacers use, so ScrollToIndex
		// agrees with the arithmetic already on screen. Index space:
		// cfg.Data, subheadings included.
		listHeightRegisterUniform(w, cfg.ID, len(cfg.Data), rowH, 0, 0)
	}
	if listH <= 0 {
		// No height yet: Fill sizing before the first
		// arrange. Build a bounded probe like VirtualList
		// instead of every row once.
		if cache.hSeen && DebugEnabled() {
			// Arrange has run and still gave the list no
			// height, so every frame rebuilds a probe
			// window instead of the real viewport.
			w.debugWarn(debugCheckListboxNoHeight, cfg.ID,
				"scrollable listbox %q resolved to height 0, so it "+
					"builds a %d-row probe every frame instead of "+
					"virtualizing; set Height/MaxHeight or give it "+
					"sizing that allocates height",
				cfg.ID, virtualListProbeRows)
		}
		last = min(len(cfg.Data)-1, virtualListProbeRows-1)
	} else {
		// Default 0: absent entry means not scrolled.
		scrollY := w.scrollY().GetOr(cfg.ID, 0)
		if measured != nil {
			first, last = listboxMeasuredRange(measured, listH, scrollY)
		} else {
			first, last = listCoreVisibleRange(
				len(cfg.Data), rowH, listH, scrollY)
		}
	}
	if measured != nil {
		// What the write-back in listboxAmendLayout maps child
		// positions with: the window built, and the lead spacer.
		measured.builtFirst = first
		measured.builtCount = max(last-first+1, 0)
		measured.leadOffset = 0
		if first > 0 {
			measured.leadOffset = 1
		}
	}
	return first, last, true, listH, rowH, measured
}

// listboxMeasuredModel returns the height model of a list with ItemView,
// or nil when the list is too long for per-row heights
// (listHeightMaxVariable) and falls back to the uniform path. Rows are
// keyed by option ID, so a measured height follows its row across an
// insert, a delete or a reorder.
func listboxMeasuredModel(
	cfg *ListboxCfg, cache *listboxCache, w *Window, rowH float32,
) *listHeightModel {
	// The width the heights were measured at is what the previous
	// frame's arrange recorded; the first frame has none.
	var width float32
	prev, havePrev := listHeightLookup(w, cfg.ID)
	if havePrev {
		width = prev.measuredW
	}
	// A reorder keeps the row count, and the model re-seats from its
	// keys only when the count moves. Note the anchor first: the rebuild
	// changes the prefix sums, and the reader's place must not move.
	reorder := havePrev && !prev.uniform && cache.modelHash != 0 &&
		cache.modelHash != cache.dataHash && prev.Count() == len(cfg.Data)
	var anchor listHeightAnchor
	if reorder {
		anchor = listHeightCaptureAnchor(prev,
			w.scrollY().GetOr(cfg.ID, 0))
	}
	// One closure per list per frame, not per row.
	data := cfg.Data
	m := listHeightEnsureVariable(w, cfg.ID, listHeightSpec{
		n:        len(data),
		estimate: rowH,
		width:    width,
		keyAt:    func(i int) string { return data[i].ID },
	})
	if m == nil || m.uniform {
		return nil
	}
	if reorder {
		m.RebuildFromKeys(len(data))
		if off, ok := listHeightRestoreAnchor(m, anchor); ok {
			sy := w.scrollY()
			scrollSmoothShiftY(w, cfg.ID, off-sy.GetOr(cfg.ID, 0))
			sy.Set(cfg.ID, off)
		}
	}
	cache.modelHash = cache.dataHash
	return m
}

// listboxMeasuredRange is the row window to build for a measured list:
// what is on screen plus half a viewport on each edge, like VirtualList.
func listboxMeasuredRange(
	m *listHeightModel, listH, scrollY float32,
) (first, last int) {
	if !f32IsFinite(scrollY) {
		scrollY = 0
	}
	over := listH * virtualListOverscanFrac
	first = m.IndexAt(-scrollY - over)
	last = m.IndexAt(-scrollY + listH + over)
	if last-first+1 > virtualListMaxBuiltRows {
		last = first + virtualListMaxBuiltRows - 1
	}
	last = clampInt(last, first, m.Count()-1)
	return first, last
}

// listboxAmendLayout captures the arranged height into the cache so
// the next frame's view phase can virtualize against it. Runs after
// sizing, when Shape.Height holds the resolved height — including
// the Fill-allocated height the view phase cannot know.
func listboxAmendLayout(
	cache *listboxCache, measured *listHeightModel, dragging bool,
) func(EventCtx) {
	return func(ctx EventCtx) {
		if ctx.Layout == nil || ctx.Layout.Shape == nil {
			return
		}
		// Guard against a non-finite or degenerate height: a
		// non-finite value would flow into listCoreVisibleRange's
		// float→int division.
		if h := ctx.Layout.Shape.Height; h > 0 && f32IsFinite(h) {
			cache.resolvedH = h
		}
		cache.hSeen = true
		if measured == nil || ctx.Window == nil {
			return
		}
		sh := ctx.Layout.Shape
		if iw := sh.Width - sh.paddingWidth(); iw > 0 && f32IsFinite(iw) {
			virtualListNoteWidth(ctx.Window, measured, sh.idKey(), iw)
		}
		// A drag adds a gap and a ghost among the children, so a child
		// position no longer maps to a row. Heights stay as they were.
		if !dragging {
			virtualListWriteBack(ctx, measured)
		}
	}
}

// listboxDragIndexByRow builds a mapping from data row index to
// draggable item index (-1 for subheadings).
func listboxDragIndexByRow(
	cfg *ListboxCfg, canReorder bool,
) []int {
	if !canReorder {
		return nil
	}
	dragIdxByRow := make([]int, len(cfg.Data))
	di := 0
	for i := range cfg.Data {
		if !cfg.Data[i].isSubheading {
			dragIdxByRow[i] = di
			di++
		} else {
			dragIdxByRow[i] = -1
		}
	}
	return dragIdxByRow
}

// listboxDragIndexByRowCached memoizes the drag map on the frame
// cache: it only depends on the data the cache hash already tracks,
// so rebuilding it every frame is pure churn on long reorderable
// lists. A data change moves dataHash and rebuilds once.
func listboxDragIndexByRowCached(
	cache *listboxCache, cfg *ListboxCfg, canReorder bool,
) []int {
	if !canReorder {
		cache.dragIdxByRow = nil
		return nil
	}
	if cache.dragIdxByRow != nil && cache.dragHash == cache.dataHash {
		return cache.dragIdxByRow
	}
	built := listboxDragIndexByRow(cfg, true)
	cache.dragIdxByRow = built
	cache.dragHash = cache.dataHash
	return built
}

func listboxOnKeyDown(
	listboxID string,
	itemIDs []string,
	isMultiple bool,
	onSelect func([]string, EventCtx),
	selectedIDs []string,
	scrollID string, rowH, listH float32,
	itemDataIndices []int,
	cues soundCues,
	e *Event,
	w *Window,
) {
	if len(itemIDs) == 0 || onSelect == nil {
		return
	}

	action := listCoreNavigate(e.KeyCode, len(itemIDs))
	if e.KeyCode == KeySpace {
		action = listCoreSelectItem
	}
	if action == listCoreNone &&
		e.KeyCode != KeyPageUp && e.KeyCode != KeyPageDown {
		return
	}
	e.IsHandled = true

	lbf := StateMap[string, int](w, nsListboxFocus, capModerate)
	// Default 0: bounds-checked before use; zero index handled.
	curIdx := lbf.GetOr(listboxID, 0)
	// A list with ItemView has a measured model; plain lists have the
	// uniform one, and rowH describes them.
	measured, _ := listHeightLookup(w, scrollID)
	if measured != nil && measured.uniform {
		measured = nil
	}

	if e.KeyCode == KeyPageUp || e.KeyCode == KeyPageDown {
		// Paging stays Listbox-local: the shared navigator moves
		// one row, and a viewport of rows is only known here,
		// where rowH and listH are in scope.
		page := 10
		switch {
		case measured != nil && listH > 0:
			// Rows differ in height: a viewport holds as many as
			// the model puts between the top and the bottom edge.
			// The model counts Data rows, subheadings included, but
			// curIdx counts selectable rows. Translate both edges to
			// selectable rows (the count of options before the edge),
			// so a page is the options in view. With no subheadings
			// this equals the Data row count.
			top := -w.scrollY().GetOr(scrollID, 0)
			lo, _ := slices.BinarySearch(itemDataIndices,
				measured.IndexAt(top))
			hi, _ := slices.BinarySearch(itemDataIndices,
				measured.IndexAt(top+listH))
			page = max(1, hi-lo)
		case rowH > 0 && listH > 0:
			page = max(1, int(listH/rowH))
		}
		next := curIdx - page
		if e.KeyCode == KeyPageDown {
			next = curIdx + page
		}
		next = clampInt(next, 0, len(itemIDs)-1)
		if next != curIdx {
			lbf.Set(listboxID, next)
			listboxScrollTo(w, scrollID, measured,
				listboxDataIndex(itemDataIndices, next), rowH, listH)
			w.InvalidateLayout()
		}
		return
	}

	if action == listCoreSelectItem {
		if curIdx >= 0 && curIdx < len(itemIDs) {
			datID := itemIDs[curIdx]
			ids := listboxNextSelectedIDs(
				selectedIDs, datID, isMultiple)
			// Keyboard activation reaches onSelect directly, with a
			// nil Layout, so dispatch never sees it and the row's own
			// cue cannot fire (issue #468).
			playSoundCue(cues.act, w)
			onSelect(ids, EventCtx{nil, e, w})
		}
		return
	}

	next, changed := listCoreApplyNav(action, curIdx, len(itemIDs))
	if changed {
		lbf.Set(listboxID, next)
		listboxScrollTo(w, scrollID, measured,
			listboxDataIndex(itemDataIndices, next), rowH, listH)
		w.InvalidateLayout()
		return
	}
	// Already at the first or last row. Movement itself is silent by
	// decision — a held arrow key would machine-gun the cue — so the
	// refusal is the only thing worth hearing (issue #468).
	playSoundCue(cues.reject, w)
}

// listboxScrollTo brings the row at data index idx into view. A measured
// list asks the height model, which knows the real row heights; a plain
// one does the arithmetic with its single rowH.
func listboxScrollTo(
	w *Window, scrollID string, measured *listHeightModel,
	idx int, rowH, listH float32,
) {
	if scrollID == "" {
		return
	}
	if measured != nil {
		w.ScrollIndexIntoView(scrollID, idx)
		return
	}
	if rowH > 0 {
		scrollEnsureVisible(scrollID, idx, rowH, listH, w)
	}
}

func applyListboxDefaults(cfg *ListboxCfg) {
	d := &defaultListboxStyle
	// Colors.Selected unset + a set ColorSelect means the caller
	// used the deprecated alias, so it becomes the selected fill.
	// Read before resolved fills Selected from the theme, after
	// which caller-set and theme-set no longer differ.
	callerSelected := cfg.Colors.Selected.IsSet()
	cfg.Colors = cfg.Colors.resolved(cfg.Color, d.Colors)
	if !callerSelected && cfg.ColorSelect.IsSet() {
		cfg.Colors.Selected = cfg.ColorSelect
	}
	if !cfg.ColorSelect.IsSet() {
		cfg.ColorSelect = d.ColorSelect
	}
	if !cfg.Padding.IsSet() {
		cfg.Padding = d.Padding
	}

	if cfg.TextStyle == (TextStyle{}) {
		cfg.TextStyle = d.textStyleNormal
	}
	if cfg.SubheadingStyle == (TextStyle{}) {
		cfg.SubheadingStyle = d.subheadingStyle
	}
}

// listboxDataHash hashes the fields the listbox cache derives
// from: ID and IsSubheading. Name and Value never reach the cache, so
// hashing them would burn O(data) time every frame for nothing.
func listboxDataHash(items []ListboxOption) uint64 {
	h := Fnv64Offset
	for i := range items {
		it := items[i]
		h = Fnv64Str(h, it.ID)
		h = Fnv64Byte(h, fnvUnitSep)
		if it.isSubheading {
			h = Fnv64Byte(h, 1)
		} else {
			h = Fnv64Byte(h, 0)
		}
		h = Fnv64Byte(h, fnvUnitSep)
	}
	return h
}

// listboxFocusOnClick moves the keyboard focus row onto the clicked
// item and gives the list itself window focus.
//
// Without this a click moves the selection while the focus highlight
// stays wherever the keyboard last left it, so the list paints two
// indicators on two different rows and the next arrow key jumps back
// to the stale one. The tree does the same in treeRowClick.
//
// The list's ID and its focus opt-out are passed as scalars rather
// than as the ListboxCfg they come from: the caller is a per-row
// OnClick closure, and closing over the whole Cfg would heap-allocate
// it once per row per frame in the view phase.
func listboxFocusOnClick(
	listboxID string, focusDisabled bool,
	itemIDs []string, datID string, w *Window,
) {
	if listboxID == "" || w == nil {
		return
	}
	for i, id := range itemIDs {
		if id == datID {
			lbf := StateMap[string, int](
				w, nsListboxFocus, capModerate)
			lbf.Set(listboxID, i)
			break
		}
	}
	// Only the focusable list may claim window focus; a
	// FocusDisabled list keeps whatever had it.
	if !focusDisabled {
		w.SetFocus(listboxID)
	}
}
