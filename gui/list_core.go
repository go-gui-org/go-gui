package gui

import (
	"cmp"
	"slices"
	"unicode/utf8"

	"github.com/go-gui-org/go-gui/gui/internal/textfold"
)

// list_core.go provides pure functions shared by Listbox, Select,
// and other list widgets. No state, no Window dependency.

const listCoreVirtualBufferRows = 2

// listCoreItem is the normalized item for the shared list engine.
// Widgets map their domain types to this before calling core fns.
type listCoreItem struct {
	ID           string
	Label        string
	Detail       string
	Icon         IconCfg
	Group        string
	Disabled     bool
	isSubheading bool
}

// listCoreCfg configures listCoreViews rendering.
type listCoreCfg struct {
	TextStyle       TextStyle
	detailStyle     TextStyle
	subheadingStyle TextStyle
	OnItemClick     func(string, int, EventCtx)
	OnItemHover     func(int, EventCtx)
	PaddingItem     Padding
	// Colors is the row fill, chosen by ColorSet.pick (#741): Hover
	// is the pointer, Focus the keyboard highlight and Selected the
	// selected row. Base is not read; a resting row is transparent.
	Colors      ColorSet
	ShowDetails bool
	ShowIcons   bool
	// rowMinHeight is the height floor of every item row. A list whose
	// virtualizer assumes one row height sets it when an icon is
	// taller than the text, so rows with and without one match (#1476).
	rowMinHeight float32
	// iconWidth is the width of the icon column, from
	// listCoreIconColumn over all items. Every icon takes this width,
	// and with ShowIcons a row with no icon keeps it empty, so every
	// label starts at the same x (#1520). 0 reserves no column.
	iconWidth float32
}

// listCoreIconColumn returns the width of the widest item icon drawn
// in base, or 0 when no item has an icon. It measures all items, not
// only the filtered or visible ones, so the column does not change
// width as the query or the scroll position changes. A subheading
// draws no icon, so it is not measured.
func listCoreIconColumn(items []listCoreItem, base TextStyle, w *Window) float32 {
	iconBase := textIconStyle(base)
	var widest float32
	for i := range items {
		if items[i].isSubheading || items[i].Icon.isZero() {
			continue
		}
		widest = max(widest, iconSlotWidth(items[i].Icon, iconBase, w))
	}
	return widest
}

// iconColumnSpacer holds an empty icon column of the given width, for
// a row with no icon in a list where other rows have one.
func iconColumnSpacer(width float32) View {
	return Row(ContainerCfg{
		Width:      width,
		Sizing:     FixedFit,
		Padding:    NoPadding,
		SizeBorder: NoBorder,
	})
}

// listCorePrepared holds pre-computed filter results for a frame.
type listCorePrepared struct {
	Items []listCoreItem
	IDs   []string
	HL    int
}

// listCoreScored pairs an index with its fuzzy score.
type listCoreScored struct {
	index int
	score int
}

// listCoreAction represents a keyboard navigation action.
type listCoreAction uint8

// listCoreAction constants.
const (
	listCoreNone listCoreAction = iota
	listCoreMoveUp
	listCoreMoveDown
	listCoreSelectItem
	listCoreDismiss
	listCoreFirst
	listCoreLast
)

// listCoreNavigate maps a key code to a list navigation action.
func listCoreNavigate(key KeyCode, itemCount int) listCoreAction {
	if itemCount == 0 {
		return listCoreNone
	}
	switch key {
	case KeyUp:
		return listCoreMoveUp
	case KeyDown:
		return listCoreMoveDown
	case KeyEnter:
		return listCoreSelectItem
	case KeyEscape:
		return listCoreDismiss
	case KeyHome:
		return listCoreFirst
	case KeyEnd:
		return listCoreLast
	default:
		return listCoreNone
	}
}

// listCoreApplyNav applies a navigation action to a highlight
// index. Returns new index and whether it changed.
func listCoreApplyNav(action listCoreAction, cur, itemCount int) (int, bool) {
	switch action {
	case listCoreMoveUp:
		next := max(cur-1, 0)
		return next, next != cur
	case listCoreMoveDown:
		next := min(cur+1, itemCount-1)
		return next, next != cur
	case listCoreFirst:
		return 0, cur != 0
	case listCoreLast:
		last := max(itemCount-1, 0)
		return last, cur != last
	default:
		return cur, false
	}
}

// listCoreVisibleRange computes the visible index range from
// scroll offset. Pure arithmetic.
func listCoreVisibleRange(itemCount int, rowHeight, listHeight, scrollY float32) (int, int) {
	// NaN fails the `<= 0` checks and poisons the float-to-int
	// conversions below, whose result is implementation-defined.
	if itemCount == 0 || rowHeight <= 0 || listHeight <= 0 ||
		!f32IsFinite(rowHeight) || !f32IsFinite(listHeight) {
		return 0, -1
	}
	if !f32IsFinite(scrollY) {
		scrollY = 0
	}
	maxIdx := itemCount - 1
	absScroll := scrollY
	if absScroll < 0 {
		absScroll = -absScroll
	}
	first := max(0, min(maxIdx, int(absScroll/rowHeight)))
	visibleRows := int(listHeight/rowHeight) + 1
	buf := listCoreVirtualBufferRows
	firstVisible := max(0, first-buf)
	lastVisible := min(maxIdx, first+visibleRows+buf)
	lastVisible = max(lastVisible, firstVisible)
	return firstVisible, lastVisible
}

// ListVisibleRange computes the visible index range with explicit
// overscan. Same arithmetic as listCoreVisibleRange but takes the
// buffer rows as an argument so callers can tune for their row height
// (the internal listCoreVirtualBufferRows of 2 is tuned for ~20-32 px
// rows, not 150+ px grid cards). Returns (0, -1) for degenerate inputs.
func ListVisibleRange(itemCount int, rowHeight, listHeight,
	scrollY float32, overscan int) (int, int) {
	if itemCount == 0 || rowHeight <= 0 || listHeight <= 0 ||
		!f32IsFinite(rowHeight) || !f32IsFinite(listHeight) {
		return 0, -1
	}
	if !f32IsFinite(scrollY) {
		scrollY = 0
	}
	maxIdx := itemCount - 1
	absScroll := scrollY
	if absScroll < 0 {
		absScroll = -absScroll
	}
	first := max(0, min(maxIdx, int(absScroll/rowHeight)))
	visibleRows := int(listHeight/rowHeight) + 1
	buf := max(0, overscan)
	firstVisible := max(0, first-buf)
	lastVisible := min(maxIdx, first+visibleRows+buf)
	lastVisible = max(lastVisible, firstVisible)
	return firstVisible, lastVisible
}

// listCoreRowHeightEstimate estimates row height from text
// style + padding. It reports what a row actually arranges to, so
// virtualization spacers, the visible range and the registered
// height model all agree with what lands on screen.
//
// A row is one text shape plus its padding, and a text shape is
// sized to FontHeight — ascent + descent (text_optical.go) — so the
// measurer is the source when there is one. Without a measurer the
// text path falls back to fallbackLineHeight, and so does this: the
// estimate tracks whichever height the layout will really use.
func listCoreRowHeightEstimate(
	style TextStyle, pad Padding, w *Window,
) float32 {
	height := fallbackLineHeight(style)
	if w != nil && w.textMeasurer != nil {
		height = w.textMeasurer.FontHeight(style)
	}
	return height + pad.Height()
}

// listCoreFuzzyScore scores a candidate against a query, which must
// already be folded (textfold.Fold). The query's letters must appear in
// the candidate in order; the score is the number of letters between them.
// Returns -1 (no match) or 0+ (lower = better).
func listCoreFuzzyScore(candidate, query string) int {
	if len(query) == 0 {
		return 0
	}
	if len(candidate) == 0 {
		return -1
	}
	want, n := utf8.DecodeRuneInString(query)
	score := 0
	gap := -1 // letters since the last match; -1 before the first
	for _, r := range candidate {
		if textfold.Rune(r) != want {
			if gap >= 0 {
				gap++
			}
			continue
		}
		score += max(gap, 0)
		gap = 0
		query = query[n:]
		if query == "" {
			return score
		}
		want, n = utf8.DecodeRuneInString(query)
	}
	return -1
}

// listCoreFilter filters + ranks items by query. Returns indices
// sorted by score. Empty query returns all in order.
func listCoreFilter(items []listCoreItem, query string) []int {
	if len(query) == 0 {
		all := make([]int, len(items))
		for i := range items {
			all[i] = i
		}
		return all
	}
	query = textfold.Fold(query)
	scored := make([]listCoreScored, 0, len(items))
	for i, item := range items {
		if item.isSubheading {
			continue
		}
		s := listCoreFuzzyScore(item.Label, query)
		if s >= 0 {
			scored = append(scored, listCoreScored{index: i, score: s})
		}
	}
	slices.SortFunc(scored, func(a, b listCoreScored) int {
		// Index tie-break: SortFunc is unstable, so equal
		// scores need a total order to come back in row order.
		if c := cmp.Compare(a.score, b.score); c != 0 {
			return c
		}
		return cmp.Compare(a.index, b.index)
	})
	result := make([]int, len(scored))
	for i, sc := range scored {
		result[i] = sc.index
	}
	return result
}

// listCorePrepareInto filters items by query into caller-provided
// buffers to reduce per-frame allocations.
func listCorePrepareInto(
	items []listCoreItem,
	query string,
	rawHighlight int,
	filteredDst []listCoreItem,
	idsDst []string,
	scoredDst []listCoreScored,
) (listCorePrepared, []listCoreScored) {
	filtered := filteredDst[:0]
	if len(query) == 0 {
		filtered = append(filtered, items...)
	} else {
		query = textfold.Fold(query)
		scored := scoredDst[:0]
		for i := range items {
			item := items[i]
			if item.isSubheading {
				continue
			}
			s := listCoreFuzzyScore(item.Label, query)
			if s >= 0 {
				scored = append(scored, listCoreScored{
					index: i,
					score: s,
				})
			}
		}
		slices.SortFunc(scored, func(a, b listCoreScored) int {
			// Index tie-break, as in listCoreFilter above.
			if c := cmp.Compare(a.score, b.score); c != 0 {
				return c
			}
			return cmp.Compare(a.index, b.index)
		})
		for i := range scored {
			idx := scored[i].index
			if idx >= 0 && idx < len(items) {
				filtered = append(filtered, items[idx])
			}
		}
		scoredDst = scored
	}

	hl := 0
	if len(filtered) > 0 {
		hl = max(0, min(len(filtered)-1, rawHighlight))
	}

	ids := idsDst[:0]
	for i := range filtered {
		if !filtered[i].isSubheading {
			ids = append(ids, filtered[i].ID)
		}
	}
	return listCorePrepared{Items: filtered, IDs: ids, HL: hl}, scoredDst
}

// listCorePrepare filters items by query, clamps highlight, and
// collects selectable IDs. Skips subheadings from IDs.
func listCorePrepare(items []listCoreItem, query string, rawHighlight int) listCorePrepared {
	prepared, _ := listCorePrepareInto(items, query, rawHighlight, nil, nil, nil)
	return prepared
}

func listCoreSelectedSet(selectedIDs []string) map[string]struct{} {
	if len(selectedIDs) < 2 {
		return nil
	}
	out := make(map[string]struct{}, len(selectedIDs))
	for i := range selectedIDs {
		out[selectedIDs[i]] = struct{}{}
	}
	return out
}

func listCoreContainsSelected(selectedSet map[string]struct{}, selectedIDs []string, id string) bool {
	if selectedSet != nil {
		_, ok := selectedSet[id]
		return ok
	}
	return slices.Contains(selectedIDs, id)
}

// listCoreViews builds visible item views with virtualization
// spacers. first/last are indices from listCoreVisibleRange.
func listCoreViews(items []listCoreItem, cfg listCoreCfg, first, last, highlighted int, selectedIDs []string, rowHeight float32) []View {
	total := len(items)
	capacity := 2
	if last >= first {
		capacity = last - first + 3
	}
	views := make([]View, 0, capacity)

	if first > 0 && rowHeight > 0 {
		views = append(views, Rectangle(RectangleCfg{
			Color:  ColorTransparent,
			Height: float32(first) * rowHeight,
			Sizing: FillFixed,
		}))
	}

	// The rows' click targets (row_click.go), one slice for the whole
	// list; capacity bounds the rows, so it never grows. Heap, not the
	// frame arena: Combobox and CommandPalette cache these views across
	// frames, and the shapes built from them point at the targets.
	var clicks []rowClick
	var owner *listCoreClick
	if cfg.OnItemClick != nil {
		clicks = rowClicks(capacity)
		owner = &listCoreClick{onItemClick: cfg.OnItemClick}
	}

	selectedSet := listCoreSelectedSet(selectedIDs)
	for idx := first; idx <= last; idx++ {
		if idx < 0 || idx >= total {
			continue
		}
		isHL := idx == highlighted
		isSel := listCoreContainsSelected(selectedSet, selectedIDs, items[idx].ID)
		// A disabled row is inert and a subheading is a caption: no
		// click target for either.
		var click *rowClick
		if owner != nil && !items[idx].Disabled && !items[idx].isSubheading {
			click = addRowClick(&clicks, rowClick{
				owner: owner, id: items[idx].ID, index: idx})
		}
		views = append(views,
			listCoreItemView(items[idx], idx, isHL, isSel, cfg, click))
	}

	if last < total-1 && rowHeight > 0 {
		remaining := total - 1 - last
		views = append(views, Rectangle(RectangleCfg{
			Color:  ColorTransparent,
			Height: float32(remaining) * rowHeight,
			Sizing: FillFixed,
		}))
	}
	return views
}

// rowFill returns the resting and hovered fills of one selectable
// row. Both go through pick, so a selected row hovers one OKLCH step
// lighter instead of ignoring the pointer (#744).
//
// base is the resting fill: transparent for list rows, transparent or
// the alternate color for table rows. It lands in Base after resolve
// ran, so it changes only the resting fill. focused is the
// table-only keyboard-active row, or the list-core highlight; listbox
// rows pass false — a keyboard-focus row there takes a ring, never a
// fill, so the two cursors stay distinguishable (visual-refresh §4.3).
//
// Both fills are computed here, not in OnHover: the closure then
// holds one Color, not the whole set.
func rowFill(colors ColorSet, base Color, selected, focused bool) (
	bg, bgHover Color,
) {
	colors.Base = base
	flags := stateFlags{selected: selected, focused: focused}
	bg, _ = colors.pick(flags)
	flags.hovered = true
	bgHover, _ = colors.pick(flags)
	return bg, bgHover
}

// textIconStyle is the base style of a row icon: the theme icon
// role at the row text's size and color. A non-finite row size is
// app error; the icon keeps the role size rather than spreading Inf
// into the row width floor (#1476).
func textIconStyle(ts TextStyle) TextStyle {
	return textIconStyleFrom(guiTheme.TextStyleIconMedium, ts)
}

// textIconStyleFrom is textIconStyle with the icon role passed in.
// Code outside generation passes w.Theme()'s role: there the
// frame-scoped guiTheme may hold another window's theme.
func textIconStyleFrom(role, ts TextStyle) TextStyle {
	base := role
	if ts.Size > 0 && f32IsFinite(ts.Size) {
		base.Size = ts.Size
	}
	if ts.Color.IsSet() {
		base.Color = ts.Color
	}
	return base
}

// listCoreItemView renders a single item row.
// Highlight and selection both paint the subtle wash, never the
// full accent slab (visual-refresh §4.3). A tint needs no paired
// foreground, so the row's text stays its normal style — the
// accent/text pairing (issue #373) applies only where the full
// accent fill still happens, which is menus and the focused
// widget's own chrome.
func listCoreItemView(item listCoreItem, index int, isHighlighted, isSelected bool, cfg listCoreCfg, click *rowClick) View {
	// The row fill goes through pick, so the order is the one every
	// widget uses and is not written here by hand (#741). The
	// keyboard highlight is the focus state: the pointer wins over it,
	// and a selected row keeps Selected under it.
	bg, bgHover := rowFill(cfg.Colors, ColorTransparent, isSelected,
		isHighlighted)
	ts := cfg.TextStyle

	if item.isSubheading {
		return listCoreSubheadingView(item, cfg)
	}

	content := make([]View, 0, 4)

	if cfg.ShowIcons && !item.Icon.isZero() {
		// The icon draws in the theme icon family at the row's size and
		// color. In the row's body face a Feather codepoint (Private Use
		// Area) has no glyph and draws as tofu (#1476). Each glyph has
		// its own advance width, so the slot takes the column width:
		// with 0 each label started at a different x (#1520).
		content = append(content,
			iconSlot(item.Icon, textIconStyle(ts), cfg.iconWidth))
	} else if cfg.ShowIcons && cfg.iconWidth > 0 {
		content = append(content, iconColumnSpacer(cfg.iconWidth))
	}

	content = append(content, Text(TextCfg{
		Text:      item.Label,
		TextStyle: ts,
		Mode:      TextModeSingleLine,
	}))

	if cfg.ShowDetails && len(item.Detail) > 0 {
		content = append(content,
			rowDetailView(
				item.Detail, cfg.detailStyle, NoPadding, NoBorder))
	}

	// The click is the shared rowOnClick (listCoreClick.rowClick);
	// click is nil for a row that answers none.
	var onClick func(EventCtx)
	if click != nil {
		onClick = rowOnClick
	}

	// A disabled row is inert: no cursor, no hover paint and no hover
	// callback, matching the click gate. With no OnItemHover the look is
	// a HoverStyle, which gui paints with no closure (#977). An
	// OnItemHover is app code, so it keeps a closure and the row
	// rebuilds on pointer moves inside it (#973).
	var hover HoverStyle
	var onHover func(EventCtx)
	isDisabled := item.Disabled
	if onItemHover := cfg.OnItemHover; onItemHover != nil {
		onHover = func(ctx EventCtx) {
			if isDisabled {
				return
			}
			ctx.Window.setMouseCursor(CursorPointingHand)
			ctx.Layout.Shape.Color = bgHover
			onItemHover(index, EventCtx{nil, ctx.Event, ctx.Window})
		}
	} else if !isDisabled {
		hover = HoverStyle{Color: bgHover, Cursor: CursorPointingHand}
	}

	// Rows with a height floor center their content, so a short label
	// sits level with a tall icon in the next row.
	vAlign := VAlignTop
	if cfg.rowMinHeight > 0 {
		vAlign = VAlignMiddle
	}
	return Row(ContainerCfg{
		Color:      bg,
		Padding:    cfg.PaddingItem,
		SizeBorder: NoBorder,
		Sizing:     FillFit,
		MinHeight:  cfg.rowMinHeight,
		VAlign:     vAlign,
		Content:    content,
		OnClick:    onClick,
		rowClick:   click,
		Hover:      hover,
		OnHover:    onHover,
	})
}

// rowDetailStyle is the style of a row's detail hint: the row text in the
// secondary role. The theme's own text color, or none, takes the role's color,
// because a theme can give secondary text a separate hue. A color the caller
// chose keeps its hue at the role's alpha.
func rowDetailStyle(text TextStyle) TextStyle {
	role := guiTheme.TextStyleSecondary
	out := withRoleAlpha(text, role)
	if !text.Color.IsSet() || text.Color == guiTheme.TextStyleDef.Color {
		out.Color = role.Color
	}
	return out
}

// rowDetailView is the hint at the far end of a dropdown or list row: the
// right, or the left in right-to-left layout. It takes the free width of the
// row, so the text ends at that edge. It
// clips, which drops the text's minimum width: a detail that does not fit is
// cut instead of pushing over the label. pad and border match the box of the
// row's label, so the two texts sit on one line: an unset border takes the
// theme's.
func rowDetailView(
	detail string, style TextStyle, pad Padding, border Border,
) View {
	return Row(ContainerCfg{
		Sizing:     FillFit,
		Padding:    pad,
		SizeBorder: border,
		HAlign:     HAlignEnd,
		Clip:       true,
		Content: []View{Text(TextCfg{
			Text:      detail,
			TextStyle: style,
			Mode:      TextModeSingleLine,
		})},
	})
}

// listCoreClick is the click state every row of one listCore list
// shares. rowClick.index is the row's index in the filtered items.
type listCoreClick struct {
	onItemClick func(string, int, EventCtx)
}

// rowClick reports the clicked row.
func (l *listCoreClick) rowClick(rc *rowClick, ctx EventCtx) {
	l.onItemClick(rc.id, rc.index, ctx)
}

// listCoreSubheadingView renders a subheading row.
func listCoreSubheadingView(item listCoreItem, cfg listCoreCfg) View {
	return Column(ContainerCfg{
		Spacing: SpacingPx(1),
		Padding: NoPadding,
		Sizing:  FillFit,
		Content: []View{
			Text(TextCfg{
				Text:      item.Label,
				TextStyle: cfg.subheadingStyle,
			}),
			// A divider, so the theme's separator color: the text color
			// drew a full-contrast line across the list.
			Separator(SeparatorCfg{}),
		},
	})
}

// listboxNextSelectedIDs computes the next selection set after
// toggling datID.
func listboxNextSelectedIDs(selectedIDs []string, datID string, isMultiple bool) []string {
	if !isMultiple {
		return []string{datID}
	}
	if slices.Contains(selectedIDs, datID) {
		// Remove it.
		next := make([]string, 0, len(selectedIDs)-1)
		for _, id2 := range selectedIDs {
			if id2 != datID {
				next = append(next, id2)
			}
		}
		return next
	}
	// Add it.
	next := make([]string, 0, len(selectedIDs)+1)
	next = append(next, selectedIDs...)
	next = append(next, datID)
	return next
}
