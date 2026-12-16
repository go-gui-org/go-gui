package gui

import "unicode/utf8"

type comboboxItemsCache struct {
	viewKey     comboboxViewKey
	items       []listCoreItem
	filtered    []listCoreItem
	ids         []string
	scored      []listCoreScored
	views       []View
	optionsHash uint64
	// widest is the widest item label in items, measured with
	// widestStyle when the options hashed to widestHash. See
	// comboboxWidestLabel.
	widestStyle TextStyle
	widestHash  uint64
	widest      float32
	widestSet   bool
	// widestTheme is the theme id the widest floor was measured
	// under. Icon widths resolve through the theme icon role, so a
	// theme change must remeasure even when options hash and text
	// style match (#1476).
	widestTheme uint64
	// iconRowH is the tallest option icon plus row padding, measured
	// under the same keys as widest. Zero when no option has an icon.
	// Cached so an open dropdown does not remeasure every icon on
	// every frame (#1476).
	iconRowH     float32
	iconRowHash  uint64
	iconRowStyle TextStyle
	iconRowPad   Padding
	iconRowTheme uint64
	iconRowSet   bool
	// iconColW is the icon column width (listCoreIconColumn),
	// measured under the iconRow keys (#1520).
	iconColW float32
}

type comboboxViewKey struct {
	query       string
	theme       string
	optionsHash uint64
	first       int
	last        int
	hl          int
	filteredN   int
	rowH        float32
	iconW       float32
}

// ComboboxCfg configures a combobox view with typeahead filtering.
type ComboboxCfg struct {
	// Label names this field. Empty renders exactly as before: no
	// wrapper and no extra shape. Set, it stacks above the field in
	// the theme's label role, and fills A11YLabel when that is unset.
	// See gui/field_label.go for the convention and why it is one.
	Label            string
	TextStyle        TextStyle
	PlaceholderStyle TextStyle
	// OnSelect receives the Value of the picked option.
	OnSelect func(string, EventCtx)
	ID       string `gui:"auto"`
	// Value is the Value of the current option. The closed field shows
	// that option's Label, or Value itself when no option holds it.
	Value       string
	Placeholder string

	A11YCfg
	// Items is a convenience field for simple string lists. Each
	// string is both label and value. When set, Items takes
	// precedence over Options.
	Items []string
	// Options lists the choices as label/value pairs. The dropdown
	// shows and filters on Label; Value and OnSelect carry Value. A
	// Combobox has no section rows, so a NewSelectSubheading entry is
	// left out.
	Options     []SelectOption
	FloatZIndex int
	Padding     Padding
	SizeBorder  Border
	Radius      Radius
	MinWidth    float32
	MaxWidth    float32
	// MaxDropdownHeight caps the dropdown list's height. Zero takes
	// the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	MaxDropdownHeight float32
	// FocusDisabled opts out of the default-on focus.
	FocusDisabled bool

	Color Color
	// ColorHighlight is the selected-row fill in the dropdown.
	ColorHighlight Color
	// ColorHighlightSubtle is the tint behind the highlighted row —
	// the wash, never the full accent slab; focus is the ring, not a
	// second fill (visual-refresh §4.3). Unset takes the theme's.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorHighlightSubtle Color
	// Colors sets the per-state colors. Color above sets only the resting
	// fill and wins over Base. Hover/Click/Focus use Colors.Base, else the theme.
	Colors   ColorSet
	Sizing   Sizing
	Disabled bool

	// Sound overrides the theme's toggle cue for this instance.
	// SoundNone (the zero value) takes the theme's cue for that role,
	// which is itself silent unless the app opted in (issue #446).
	// exportaudit:keep — caller-facing config (issue #467)
	Sound SoundCue

	// SoundDisabled suppresses the field's sound regardless of the theme
	// and of Sound above.
	// exportaudit:keep — caller-facing config (issue #467)
	SoundDisabled bool
}

// comboboxView implements View for combobox.
type comboboxView struct {
	cfg ComboboxCfg
}

// Combobox creates a combobox view.
//
// Use Combobox to pick one value by typing to filter the list: the
// dropdown shows only the options whose label has the typed letters in
// order, best match first. Typing on a focused, closed field opens the
// list and starts the filter with the typed letter.
//
// Use Select instead to pick one or many values from a fixed list, or
// when the list needs subheadings; a Combobox leaves them out. Select
// also has type-ahead, but it moves the highlight and does not filter.
func Combobox(cfg ComboboxCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go.
	if cfg.ID == "" {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("combobox")
			return Combobox(autoCfg)
		})
	}
	applyComboboxDefaults(&cfg)
	cfg.A11YLabel = a11yProseLabel(cfg.A11YLabel, cfg.Label)
	return labelledField(
		cfg.Label, cfg.TextStyle, HAlignLeft, cfg.Sizing,
		&comboboxView{cfg: cfg})
}

func (cv *comboboxView) GenerateLayout(w *Window) Layout {
	cfg := &cv.cfg
	dn := &defaultComboboxStyle
	sizeBorder := cfg.SizeBorder.Or(dn.SizeBorder)
	radius := cfg.Radius.Or(dn.Radius)
	// Per-widget state is keyed by the widget's *effective* ID, so two
	// comboboxes written with the same leaf under different ID-bearing
	// panels keep separate open/query/highlight state. Handlers close
	// over the resolved key; it stays valid while those ancestors do.
	id := w.EffID(cfg.ID)
	isOpen := StateReadOr(w, nsCombobox, id, false)
	query := StateReadOr(w, nsComboboxQuery, id, "")
	highlighted := StateReadOr(w, nsComboboxHighlight, id, 0)

	cacheMap := StateMap[string, *comboboxItemsCache](
		w, nsComboboxItems, capModerate)
	cache, ok := cacheMap.Get(id)
	if !ok || cache == nil {
		cache = &comboboxItemsCache{}
		cacheMap.Set(id, cache)
	}

	// Convert options to core items only when options changed. Items
	// is read in place, never copied into Options, so an unchanged
	// list costs one hash pass and no allocation.
	optionsHash := comboboxOptionsHash(cfg.Items, cfg.Options)
	if cache.optionsHash != optionsHash {
		cache.items = comboboxCoreItems(
			cache.items[:0], cfg.Items, cfg.Options)
		cache.optionsHash = optionsHash
	}

	// Filter when query is present.
	filterQuery := query
	prepared, scored := listCorePrepareInto(
		cache.items, filterQuery, highlighted,
		cache.filtered, cache.ids, cache.scored,
	)
	cache.filtered = prepared.Items
	cache.ids = prepared.IDs
	cache.scored = scored
	filtered := prepared.Items
	filteredIDs := prepared.IDs
	hl := prepared.HL

	// Virtualization.
	pad := cfg.Padding.Or(PaddingNone)
	rowH := listCoreRowHeightEstimate(cfg.TextStyle, pad, w)
	// An option icon can be taller than the label (IconCfg.Size).
	if !cache.iconRowSet || cache.iconRowHash != optionsHash ||
		cache.iconRowStyle != cfg.TextStyle || cache.iconRowPad != pad ||
		cache.iconRowTheme != guiTheme.id {
		cache.iconRowH = comboboxIconRowHeight(cache.items, cfg.TextStyle, pad, w)
		cache.iconColW = listCoreIconColumn(cache.items, cfg.TextStyle, w)
		cache.iconRowHash = optionsHash
		cache.iconRowStyle = cfg.TextStyle
		cache.iconRowPad = pad
		cache.iconRowTheme = guiTheme.id
		cache.iconRowSet = true
	}
	// Every row takes the icon row's height as a floor, so the rows the
	// list draws match the one row height it virtualizes with.
	var rowFloor float32
	if cache.iconRowH > rowH {
		rowH = cache.iconRowH
		rowFloor = rowH
	}
	listH := cfg.MaxDropdownHeight - 2*sizeBorder - pad.Top - pad.Bottom
	// The dropdown is a child of the container that claims cfg.ID, so
	// its shape carries the plain leaf below and the framework joins it.
	// The key here is that same join, spelled out because this read
	// happens during generation.
	dropdownScrollID := ScopeID(id, "dropdown")
	// The dropdown always scrolls, so the offset is always live.
	// Default 0: unscrolled dropdown before the first scroll event.
	scrollY := w.scrollY().GetOr(dropdownScrollID, 0)
	first, last := listCoreVisibleRange(len(filtered), rowH, listH, scrollY)
	// Index space: the *filtered* items, so it moves with the query.
	listHeightRegisterUniform(w, dropdownScrollID, len(filtered),
		rowH, 0, 0)

	// Build dropdown content.
	onSelect := cfg.OnSelect
	coreCfg := listCoreCfg{
		TextStyle: cfg.TextStyle,
		Colors: ColorSet{
			Hover:    cfg.Colors.Hover,
			Focus:    cfg.ColorHighlightSubtle,
			Selected: cfg.ColorHighlightSubtle,
		},
		PaddingItem: cfg.Padding.Or(PaddingNone),
		// Only an option with a set Icon draws one (#1476).
		ShowIcons:    true,
		rowMinHeight: rowFloor,
		// Every icon takes the width of the widest one, so the labels
		// line up (#1520).
		iconWidth: cache.iconColW,
		OnItemClick: func(itemID string, _ int, ctx EventCtx) {
			// Consumed, as Select's option rows are: an unhandled row
			// press blurs the widget that holds focus, the field
			// itself or, for FocusDisabled, the one the user is
			// typing in (#1183).
			ctx.Consume()
			if onSelect != nil {
				onSelect(itemID, EventCtx{nil, ctx.Event, ctx.Window})
			}
			comboboxClose(id, ctx.Window)
		},
	}

	content := make([]View, 0, 4)

	// What the field shows: the live query while open, the picked
	// value (or the placeholder) while closed.
	txt := comboboxLabelOf(cfg.Value, cache.items)
	ts := cfg.TextStyle
	if isOpen {
		txt = query
	}
	if len(txt) == 0 {
		txt = cfg.Placeholder
		ts = cfg.PlaceholderStyle
	}

	// The label sits in a clipping fill Row, not directly in the field.
	// A single-line Text pins its MinWidth to the measured string, so a
	// value wider than MaxWidth cannot shrink and used to push the
	// arrow out past the border (issue #5). A Clip container drops its
	// children's MinWidth floor (layoutWidths), so this wrapper shrinks
	// to whatever is left after the arrow and clips the overflow. It
	// also fills the free space, which is what the old spacer Row did.
	content = append(content, Row(ContainerCfg{
		Sizing:  FillFit,
		Padding: NoPadding,
		// The wrapper is scaffolding, not a box: a theme border here
		// would add its own inset and grow the field.
		SizeBorder: NoBorder,
		Clip:       true,
		Content: []View{Text(TextCfg{
			Text:      txt,
			TextStyle: ts,
			Mode:      TextModeSingleLine,
		})},
	}))

	content = append(content, disclosureArrow(isOpen, cfg.TextStyle))

	if isOpen {
		viewKey := comboboxViewKey{
			optionsHash: cache.optionsHash,
			query:       filterQuery,
			first:       first,
			last:        last,
			hl:          hl,
			filteredN:   len(filtered),
			rowH:        rowH,
			iconW:       cache.iconColW,
			theme:       guiTheme.Name,
		}
		dropdownContent := cache.views
		if cache.viewKey != viewKey || dropdownContent == nil {
			dropdownContent = listCoreViews(filtered, coreCfg,
				first, last, hl, nil, rowH)
			cache.views = dropdownContent
			cache.viewKey = viewKey
		}
		// The dropdown builds only the rows in view (virtualization
		// above), so a width taken from its content would follow the
		// visible rows and jump as the list scrolls past a long item.
		// Floor it at the widest label of the whole list instead,
		// measured once per options and style change (#1155).
		if !cache.widestSet || cache.widestHash != optionsHash ||
			cache.widestStyle != cfg.TextStyle || cache.widestTheme != guiTheme.id {
			cache.widest = comboboxWidestLabel(cache.items, cfg.TextStyle, w)
			cache.widestStyle = cfg.TextStyle
			cache.widestHash = optionsHash
			cache.widestTheme = guiTheme.id
			cache.widestSet = true
		}
		// Row padding and dropdown padding are both pad (coreCfg
		// PaddingItem and the Column's Padding below).
		dropdownMinW := cache.widest + 2*pad.Width() + 2*sizeBorder
		content = append(content, Column(ContainerCfg{
			// Composed from the resolved ID, not a relative leaf: an
			// auto-ID combobox opens no scope (#881), so "dropdown"
			// alone would collide between two ID-less comboboxes and
			// miss the scroll key above.
			ID:          dropdownScrollID,
			Shadow:      dn.Shadow,
			SizeBorder:  BorderPx(sizeBorder),
			Radius:      RadiusPx(radius),
			ColorBorder: cfg.Colors.Border,
			Color:       cfg.Colors.Base,
			MinHeight:   50,
			MinWidth:    dropdownMinW,
			MaxWidth:    cfg.MaxWidth, // the field's cap, as on Select
			MaxHeight:   cfg.MaxDropdownHeight,
			Float:       true,
			// At least as wide as the field, and wider for a long item
			// (#1155). This replaced an AmendLayout that set Width to the
			// field's: it ran after the fill pass, so the Fill rows kept
			// their content width and the hover wash stopped short, and
			// it cut a wider item to the field's width.
			floatMinAnchorWidth: true,
			FloatAnchor:         FloatBottomLeft,
			FloatTieOff:         FloatTopLeft,
			FloatOffsetY:        -sizeBorder,
			FloatZIndex:         cfg.FloatZIndex,
			// MaxHeight alone does not hold the rows in: a list
			// taller than the cap would paint its overflow over
			// whatever is under the dropdown. The scroll viewport
			// both clips it and gives the caller a way to reach the
			// rows below the cap, so it is not optional (issue #492).
			// Scroll state is keyed by ScopeID(Cfg.ID, "dropdown").
			Scrollable: true,
			Padding:    cfg.Padding,
			Spacing:    NoSpacing,
			Content:    dropdownContent,
		}))
	}

	colors := cfg.Colors

	// The field click opens or closes the dropdown, so the cue names
	// what it is about to do (issue #467). Rows in the dropdown are
	// Listbox items and carry the Listbox's own selection cue.
	fieldThemeCue := guiTheme.Sounds.ToggleOn
	if isOpen {
		fieldThemeCue = guiTheme.Sounds.ToggleOff
	}
	fieldSound := resolveSoundCue(
		fieldThemeCue, cfg.Sound, cfg.SoundDisabled)

	// A FocusDisabled field opens without taking focus: SetFocus does
	// not check focusability, and the fixup that follows moves focus to
	// the first tab stop, not back where it was (#1183).
	openFocusID := id
	if cfg.FocusDisabled {
		openFocusID = ""
	}
	ccfg := ContainerCfg{
		ID:               cfg.ID,
		Focusable:        !cfg.FocusDisabled,
		AcceptsTextInput: true,
		A11YRole:         AccessRoleCombobox,
		A11YCfg: A11YCfg{
			A11YLabel:       a11yProseLabel(cfg.A11YLabel, cfg.Placeholder),
			A11YDescription: cfg.A11YDescription,
		},
		Color:       colors.Base,
		ColorBorder: colors.Border,
		SizeBorder:  BorderPx(sizeBorder),
		Radius:      RadiusPx(radius),
		Padding:     cfg.Padding,
		Sizing:      cfg.Sizing,
		MinWidth:    cfg.MinWidth,
		MaxWidth:    cfg.MaxWidth,
		Disabled:    cfg.Disabled,
		axis:        axisLeftToRight,
		VAlign:      VAlignMiddle,
		// The field has no hover pass, so the focus fill it paints is
		// exactly pick({focused}) plus the ring.
		AmendLayout: dropdownBlurAmend(id, isOpen,
			focusRingAmend(colors.Focus, colors.BorderFocus), comboboxClose),
		Sound: fieldSound,
		OnKeyDown: makeComboboxOnKeyDown(id, onSelect, id, filteredIDs,
			dropdownScrollID, rowH, listH),
		OnChar: makeComboboxOnChar(id, openFocusID),
		OnClick: func(ctx EventCtx) {
			// Consumed for a FocusDisabled field, as in Select (#1183).
			ctx.Consume()
			if isOpen {
				comboboxClose(id, ctx.Window)
			} else {
				comboboxOpen(id, openFocusID, ctx.Window)
			}
		},
	}
	ccfg.clickButton = clickLeftOnly
	return generateViewLayout(&containerView{
		cfg:     ccfg,
		content: content,
	}, w)
}

func comboboxOpen(id string, focusID string, w *Window) {
	ss := StateMap[string, bool](w, nsCombobox, capModerate)
	ss.Set(id, true)
	sq := StateMap[string, string](w, nsComboboxQuery, capModerate)
	sq.Set(id, "")
	sh := StateMap[string, int](w, nsComboboxHighlight, capModerate)
	sh.Set(id, 0)
	// Row 0 is highlighted, so start at the top rather than at the offset
	// left by the previous open session, and stop a wheel ease still
	// running from it so it cannot overwrite the reset on its next tick.
	scrollID := ScopeID(id, "dropdown")
	w.scrollY().Set(scrollID, 0)
	scrollSmoothCancel(w, scrollID, scrollAxisY)
	if focusID != "" {
		w.SetFocus(focusID)
	}
	w.InvalidateLayout()
}

func comboboxClose(id string, w *Window) {
	ss := StateMap[string, bool](w, nsCombobox, capModerate)
	ss.Set(id, false)
	sq := StateMap[string, string](w, nsComboboxQuery, capModerate)
	sq.Set(id, "")
	sh := StateMap[string, int](w, nsComboboxHighlight, capModerate)
	sh.Set(id, 0)
	w.InvalidateLayout()
}

// comboboxQueryMax caps the filter query in bytes. A held key repeats
// for as long as it is held; without a cap the query, and the cost of
// filtering against it, grows without limit. 256 bytes is far past what
// anyone types to narrow a list.
const comboboxQueryMax = 256

func makeComboboxOnChar(cfgID, focusID string) func(EventCtx) {
	return func(ctx EventCtx) {
		// No originating event: no character to append, so decline.
		if ctx.Event == nil {
			return
		}
		// A shortcut chord or a control character is not typing. The
		// same check as Select type-ahead, so both widgets agree on
		// what counts as text (#1584).
		ch, ok := typedChar(ctx.Event)
		if !ok {
			return
		}
		ss := StateMap[string, bool](ctx.Window, nsCombobox, capModerate)
		// Default false: absent entry means "not open".
		isOpen := ss.GetOr(cfgID, false)
		sq := StateMap[string, string](ctx.Window, nsComboboxQuery, capModerate)
		var query string
		if isOpen {
			// Default "": absent entry means empty initial query.
			query = sq.GetOr(cfgID, "")
		}
		// An IME commit can type several runes in one event, and
		// CharCode holds only the first (Event doc): read IMEText, as
		// Input does, or "東京" filters on "東".
		typed := ctx.Event.IMEText
		if typed == "" {
			typed = string(ch)
		}
		// A standalone space is not the start of a filter. The Space
		// keydown opens a closed list, and the backend then sends the
		// space character to the now-open field. Taken as text, it would
		// filter the list that Space just opened. A space inside a query
		// still types, as does an IME commit that starts with one.
		// On an open list the field is the target, so the ignored space
		// is still consumed and does not reach an ancestor or app
		// handler (as charHandler claims a click-on-Space char, #658).
		// A commit-only Space (Android commits " " with no keydown) opens
		// a closed list without filtering, so it is ours too.
		if typed == " " && query == "" {
			if !isOpen {
				comboboxOpen(cfgID, focusID, ctx.Window)
			}
			ctx.Consume()
			return
		}
		// Each key copies the query and each frame filters every item
		// against it, so the query is capped. Past the cap the key on an
		// open list is still ours (the field is the target), so it is
		// swallowed, not passed on. On a closed field (an IME commit
		// longer than the cap) the list does not open and the event
		// travels on, as any other key a closed field does not take.
		if len(query)+len(typed) > comboboxQueryMax {
			if isOpen {
				ctx.Consume()
			}
			return
		}
		if !isOpen {
			// Any other typed character opens the list and starts the
			// query. focusID is the one OnClick opens with (empty for a
			// FocusDisabled field, #1183). OnChar reaches only the
			// focused target, so today the field already holds focus;
			// the shared value keeps the two open paths alike.
			// comboboxOpen resets the query to "", so the typed text is
			// the whole query.
			comboboxOpen(cfgID, focusID, ctx.Window)
		}
		query += typed
		sq.Set(cfgID, query)
		sh := StateMap[string, int](ctx.Window, nsComboboxHighlight, capModerate)
		sh.Set(cfgID, 0)
		ctx.Window.InvalidateLayout()
		ctx.Consume()
	}
}

func makeComboboxOnKeyDown(cfgID string, onSelect func(string, EventCtx), focusID string, filteredIDs []string, scrollID string, rowH, listH float32) func(EventCtx) {
	return func(ctx EventCtx) {
		// No originating event: no key to act on, so decline.
		if ctx.Event == nil {
			return
		}
		comboboxOnKeyDown(cfgID, onSelect, focusID, filteredIDs, scrollID, rowH, listH, ctx.Event, ctx.Window)
	}
}

func comboboxOnKeyDown(cfgID string, onSelect func(string, EventCtx), focusID string, filteredIDs []string, scrollID string, rowH, listH float32, e *Event, w *Window) {
	ss := StateMap[string, bool](w, nsCombobox, capModerate)
	// Default false: absent entry means "not open".
	isOpen := ss.GetOr(cfgID, false)

	if !isOpen {
		if e.KeyCode == KeySpace || e.KeyCode == KeyEnter ||
			e.KeyCode == KeyUp || e.KeyCode == KeyDown {
			comboboxOpen(cfgID, focusID, w)
			e.IsHandled = true
		}
		return
	}

	if e.KeyCode == KeyEscape || e.KeyCode == KeyTab {
		comboboxClose(cfgID, w)
		e.IsHandled = true
		return
	}

	if e.KeyCode == KeyBackspace {
		sq := StateMap[string, string](w, nsComboboxQuery, capModerate)
		// Default "": absent entry means empty query, len check below.
		query := sq.GetOr(cfgID, "")
		if len(query) > 0 {
			_, sz := utf8.DecodeLastRuneInString(query)
			sq.Set(cfgID, query[:len(query)-sz])
			sh := StateMap[string, int](w, nsComboboxHighlight, capModerate)
			sh.Set(cfgID, 0)
			w.InvalidateLayout()
		}
		e.IsHandled = true
		return
	}

	itemCount := len(filteredIDs)
	sh := StateMap[string, int](w, nsComboboxHighlight, capModerate)
	// Default 0: first item highlighted; bounds-checked before use.
	cur := sh.GetOr(cfgID, 0)
	action := listCoreNavigate(e.KeyCode, itemCount)

	if action == listCoreSelectItem {
		// Enter selects from the list the current query produces. The
		// filteredIDs closure is from the last generated frame, so a
		// character that opened the field and set the query in the same
		// batch has not rebuilt it yet. Recompute against the live query
		// and the cached items so the pick is never from a stale list.
		ids := filteredIDs
		cm := StateMap[string, *comboboxItemsCache](
			w, nsComboboxItems, capModerate)
		if cache, ok := cm.Get(cfgID); ok && cache != nil {
			sq := StateMap[string, string](w, nsComboboxQuery, capModerate)
			query := sq.GetOr(cfgID, "")
			prepared, _ := listCorePrepareInto(cache.items, query, cur,
				cache.filtered, cache.ids, cache.scored)
			ids = prepared.IDs
		}
		if cur >= 0 && cur < len(ids) && onSelect != nil {
			onSelect(ids[cur], EventCtx{nil, e, w})
			comboboxClose(cfgID, w)
		}
		e.IsHandled = true
		return
	}
	next, changed := listCoreApplyNav(action, cur, itemCount)
	if changed {
		sh.Set(cfgID, next)
		if scrollID != "" && rowH > 0 {
			scrollEnsureVisible(scrollID, next, rowH, listH, w)
		}
		w.InvalidateLayout()
		e.IsHandled = true
	}
}

// scrollEnsureVisible scrolls so the item at index idx is visible.
func scrollEnsureVisible(
	id string, idx int, rowH, listH float32, w *Window,
) {
	top := float32(idx) * rowH
	scrollEnsureSpanVisible(id, top, top+rowH, listH, w)
}

// scrollEnsureSpanVisible scrolls id so the span top..bottom (content
// coordinates) is in view, for rows that do not share one height.
func scrollEnsureSpanVisible(id string, top, bottom, listH float32, w *Window) {
	sm := w.scrollY()
	// Default 0: unscrolled list before first scroll event.
	scrollY := sm.GetOr(id, 0)
	visible := -scrollY
	if top < visible {
		sm.Set(id, -top)
	} else if bottom > visible+listH {
		sm.Set(id, -(bottom - listH))
	}
}

func applyComboboxDefaults(cfg *ComboboxCfg) {
	d := &defaultComboboxStyle
	cfg.Colors = cfg.Colors.resolved(cfg.Color, d.Colors)
	// A caller-set ColorHighlight is an explicit override and wins
	// over the theme's wash (subtleSlot). Resolved before the theme
	// fill below, so IsSet still tells caller-set from theme-set.
	subtleSlot(&cfg.ColorHighlightSubtle, cfg.ColorHighlight, d.ColorHighlightSubtle)
	if !cfg.ColorHighlight.IsSet() {
		cfg.ColorHighlight = d.ColorHighlight
	}
	if !cfg.Padding.IsSet() {
		cfg.Padding = d.Padding
	}
	if cfg.MinWidth == 0 {
		cfg.MinWidth = d.MinWidth
	}
	if cfg.MaxWidth == 0 {
		cfg.MaxWidth = d.MaxWidth
	}
	if cfg.TextStyle == (TextStyle{}) {
		cfg.TextStyle = d.TextStyle
	}
	if cfg.PlaceholderStyle == (TextStyle{}) {
		cfg.PlaceholderStyle = d.PlaceholderStyle
	}
	if cfg.MaxDropdownHeight == 0 {
		cfg.MaxDropdownHeight = d.maxDropdownHeight
	}
}

// comboboxOptionsHash hashes the rows comboboxCoreItems would build.
// Each path starts with its own domain byte (0 for Items, 1 for typed
// Options): without it Items ["\x01a","b"] (two rows) and Options
// [{a,b}] (one row) would hash to the same bytes.
func comboboxOptionsHash(items []string, options []SelectOption) uint64 {
	h := Fnv64Offset
	if len(items) > 0 {
		h = Fnv64Byte(h, 0)
		for i := range items {
			h = Fnv64Str(h, items[i])
			h = Fnv64Byte(h, fnvUnitSep)
		}
		return h
	}
	h = Fnv64Byte(h, 1)
	for i := range options {
		opt := &options[i]
		if opt.isSubheading {
			continue
		}
		h = Fnv64Str(h, opt.Label)
		h = Fnv64Byte(h, fnvUnitSep)
		h = Fnv64Str(h, opt.Value)
		h = Fnv64Byte(h, fnvUnitSep)
		h = fnvIconCfg(h, opt.Icon)
		h = Fnv64Byte(h, fnvUnitSep)
	}
	return h
}

// comboboxCoreItems appends one list-core row per option to dst: ID is
// the Value (what click and Enter emit), Label the shown and matched
// text. Items wins over Options. Subheadings are left out, because the
// combobox keyboard walks the filtered rows without skipping any.
func comboboxCoreItems(
	dst []listCoreItem, items []string, options []SelectOption,
) []listCoreItem {
	if len(items) > 0 {
		for _, it := range items {
			dst = append(dst, listCoreItem{ID: it, Label: it})
		}
		return dst
	}
	for i := range options {
		opt := &options[i]
		if opt.isSubheading {
			continue
		}
		dst = append(dst, listCoreItem{
			ID: opt.Value, Label: opt.Label, Icon: opt.Icon,
		})
	}
	return dst
}

// comboboxLabelOf returns the label of the row holding value, or value
// itself when no row holds it.
func comboboxLabelOf(value string, items []listCoreItem) string {
	for i := range items {
		if items[i].ID == value {
			return items[i].Label
		}
	}
	return value
}

// comboboxWidestLabel returns the width of the widest label in items.
// The open dropdown uses it as its width floor, so the list does not
// change width when it scrolls or filters (#1155). Subheadings are
// measured in the row style too: their own style is not set for a
// Combobox (listCoreCfg.subheadingStyle stays zero).
func comboboxWidestLabel(
	items []listCoreItem, style TextStyle, w *Window,
) float32 {
	var widest float32
	// A row with an icon is wider by the icon and the row's gap
	// (#1476). Every icon takes the column width, and a row with no
	// icon keeps the column empty, so all item rows are wider by the
	// column when any item has an icon (#1520).
	var iconCol float32
	if column := listCoreIconColumn(items, style, w); column > 0 {
		iconCol = column + defaultContainerStyle.Spacing
	}
	for i := range items {
		// A row shows its line breaks as spaces (#1452).
		width := w.TextWidth(singleLineDisplayText(items[i].Label), style)
		// A subheading draws no icon column.
		if !items[i].isSubheading {
			width += iconCol
		}
		widest = f32Max(widest, width)
	}
	return widest
}

// comboboxIconRowHeight returns the height of the tallest option icon
// plus the row padding, or 0 when no option has an icon. The row
// height estimate takes the larger of this and the label row, so
// virtualized rows match the drawn rows (#1476).
func comboboxIconRowHeight(
	items []listCoreItem, style TextStyle, pad Padding, w *Window,
) float32 {
	var tallest float32
	iconBase := textIconStyle(style)
	for i := range items {
		if !items[i].Icon.isZero() {
			tallest = max(tallest,
				iconSlotHeight(items[i].Icon, iconBase, w)+pad.Height())
		}
	}
	return tallest
}
