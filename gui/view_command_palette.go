package gui

import "cmp"

type cmdPaletteItemsCache struct {
	// onAction and onDismiss are this frame's Cfg callbacks. The cached
	// rows in views outlive the frame that built them, and a func cannot
	// be part of viewKey, so a row must read an app callback from here at
	// click time, never capture it (#1765).
	onAction   func(string, EventCtx)
	onDismiss  func(*Window)
	viewKey    cmdPaletteViewKey
	items      []listCoreItem
	filtered   []listCoreItem
	ids        []string
	scored     []listCoreScored
	views      []View
	sourceHash uint64
	// iconW is the icon column width (listCoreIconColumn), measured
	// when the items hashed to iconHash under iconStyle and the theme
	// iconTheme. Cached so an open palette does not remeasure every
	// icon on every frame (#1520).
	iconW     float32
	iconHash  uint64
	iconStyle TextStyle
	iconTheme uint64
	iconSet   bool
}

// cmdPaletteViewKey says when the cached rows are stale. Any comparable
// Cfg value that a row holds belongs here (#1765).
type cmdPaletteViewKey struct {
	// colors is the rows' listCoreCfg value.
	colors     ColorSet
	query      string
	theme      uint64
	sourceHash uint64
	first      int
	last       int
	hl         int
	filteredN  int
	rowH       float32
	iconW      float32
	// textStyle and detailStyle are the Cfg's: the cached rows hold them.
	textStyle   TextStyle
	detailStyle TextStyle
}

// CommandPaletteItem represents one action in the palette.
type CommandPaletteItem struct {
	// ID is passed to OnAction when the item is chosen.
	ID    string
	Label string
	// Detail is a hint drawn at the far end of the item's row.
	Detail string
	// Icon is an icon glyph drawn before the label.
	Icon string
	// Group is a heading for the item.
	Group string
	// Disabled keeps the item in the list but stops it from being chosen
	// by a click or Enter.
	Disabled bool
}

// CommandPaletteCfg configures a command palette view.
type CommandPaletteCfg struct {
	TextStyle TextStyle
	// DetailStyle styles the detail text of each item. Zero
	// takes the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	DetailStyle TextStyle
	// OnAction runs with the ID of the chosen item, on a click or on Enter
	// for the highlighted item. The palette closes after it. Without
	// OnAction, a click closes the palette and Enter does nothing. The
	// EventCtx has no Layout.
	OnAction func(string, EventCtx)
	// OnDismiss runs each time the palette closes: after OnAction, on
	// Escape and on a click on the backdrop. It does not run when the app
	// calls CommandPaletteDismiss.
	OnDismiss func(*Window)
	ID        string `gui:"auto"`
	// Placeholder is the hint in the search box. Empty takes the locale's
	// text.
	Placeholder string
	// Items are all the commands. The search box filters them. The palette
	// reads them again when they change.
	Items []CommandPaletteItem
	// FloatZIndex orders the palette against other floats. The backdrop
	// and the card share it.
	FloatZIndex int
	// SizeBorder and Radius style the card. Unset takes the theme default.
	SizeBorder Border
	Radius     Radius
	// Width is the card width. 0 takes the theme default.
	Width float32
	// MaxHeight is the most height the result list takes before it
	// scrolls. 0 takes the theme default.
	MaxHeight float32

	// Color is the card fill and ColorBorder its border. Unset takes the
	// theme default.
	Color       Color
	ColorBorder Color
	// ColorHighlight overrides the highlighted row's tint. A set value
	// wins over ColorHighlightSubtle and the theme's.
	ColorHighlight Color
	// ColorHighlightSubtle is the tint behind the highlighted row —
	// the wash, never the full accent slab; focus is the ring, not a
	// second fill (visual-refresh §4.3). Unset takes the theme's.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorHighlightSubtle Color
	// BackdropColor dims the window behind the palette. Unset takes
	// the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	BackdropColor Color

	// Sound overrides the theme's click cue for dismissing the palette
	// by clicking the backdrop. SoundNone (the zero value) takes
	// Theme.Sounds.Click, which is itself silent unless the app opted
	// in (issue #446). The card itself stays silent: its OnClick only
	// absorbs, so a cue there would fire on every click into the
	// palette (issue #467).
	// exportaudit:keep — caller-facing config (issue #467)
	Sound SoundCue

	// SoundDisabled suppresses the backdrop's sound regardless of the
	// theme and of Sound above.
	// exportaudit:keep — caller-facing config (issue #467)
	SoundDisabled bool
}

// commandPaletteView implements View for command palette.
type commandPaletteView struct {
	cfg CommandPaletteCfg
}

// CommandPalette creates the palette view. Include in view tree;
// hidden until shown with CommandPaletteToggle.
func CommandPalette(cfg CommandPaletteCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go.
	if cfg.ID == "" {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("commandpalette")
			return CommandPalette(autoCfg)
		})
	}
	applyCommandPaletteDefaults(&cfg)
	return &commandPaletteView{cfg: cfg}
}

func (cp *commandPaletteView) GenerateLayout(w *Window) Layout {
	cfg := &cp.cfg
	dn := &defaultCommandPaletteStyle
	sizeBorder := cfg.SizeBorder.Or(dn.SizeBorder)
	radius := cfg.Radius.Or(dn.Radius)
	// Palette state is keyed by the effective ID. The public helpers
	// (CommandPaletteShow and friends) take effective IDs too, so an app
	// that nests a palette under an ID-bearing panel passes the full
	// path — the same string this resolves to.
	id := w.EffID(cfg.ID)
	visible := StateReadOr(w, nsCmdPalette, id, false)
	if !visible {
		return generateViewLayout(Row(ContainerCfg{Padding: NoPadding}), w)
	}

	query := StateReadOr(w, nsCmdPaletteQuery, id, "")
	highlighted := StateReadOr(w, nsCmdPaletteHighlight, id, 0)

	cacheMap := StateMap[string, *cmdPaletteItemsCache](
		w, nsCmdPaletteItems, capModerate)
	cache, ok := cacheMap.Get(id)
	if !ok || cache == nil {
		cache = &cmdPaletteItemsCache{}
		cacheMap.Set(id, cache)
	}

	// Refreshed on every frame, for the rows built on an earlier one.
	cache.onAction = cfg.OnAction
	cache.onDismiss = cfg.OnDismiss

	// Convert to core items only when source items changed.
	itemsHash := commandPaletteItemsHash(cfg.Items)
	if cache.sourceHash != itemsHash || len(cache.items) != len(cfg.Items) {
		if cap(cache.items) < len(cfg.Items) {
			cache.items = make([]listCoreItem, len(cfg.Items))
		} else {
			cache.items = cache.items[:len(cfg.Items)]
		}
		for i := range cfg.Items {
			cache.items[i] = cmdPaletteItemToCore(cfg.Items[i])
		}
		cache.sourceHash = itemsHash
	}

	// Filter + rank.
	prepared, scored := listCorePrepareInto(
		cache.items, query, highlighted,
		cache.filtered, cache.ids, cache.scored,
	)
	cache.filtered = prepared.Items
	cache.ids = prepared.IDs
	cache.scored = scored
	filtered := prepared.Items
	filteredIDs := prepared.IDs
	hl := prepared.HL

	// Virtualization.
	rowH := listCoreRowHeightEstimate(
		cfg.TextStyle, PaddingTwoFive, w)
	scrollID := ScopeID(id, "scroll")
	// The results viewport is always Scrollable (see the layout below),
	// so the virtualized window must always follow the real offset
	// (issue #504).
	// Default 0: unscrolled list before first scroll event.
	scrollY := w.scrollY().GetOr(scrollID, 0)
	first, last := listCoreVisibleRange(len(filtered), rowH, cfg.MaxHeight, scrollY)
	// Index space: the *filtered* items, so it moves with the query.
	listHeightRegisterUniform(w, scrollID, len(filtered), rowH, 0, 0)

	// Every icon takes the width of the widest one, so the labels
	// line up (#1520).
	if !cache.iconSet || cache.iconHash != cache.sourceHash ||
		cache.iconStyle != cfg.TextStyle || cache.iconTheme != guiTheme.id {
		cache.iconW = listCoreIconColumn(cache.items, cfg.TextStyle, w)
		cache.iconHash = cache.sourceHash
		cache.iconStyle = cfg.TextStyle
		cache.iconTheme = guiTheme.id
		cache.iconSet = true
	}

	onAction := cfg.OnAction
	paletteID := id
	onDismiss := cfg.OnDismiss

	coreCfg := listCoreCfg{
		TextStyle:   cfg.TextStyle,
		detailStyle: cfg.DetailStyle,
		Colors: ColorSet{
			Hover:    cfg.ColorHighlightSubtle,
			Focus:    cfg.ColorHighlightSubtle,
			Selected: cfg.ColorHighlightSubtle,
		},
		PaddingItem: PaddingTwoFive,
		ShowDetails: true,
		ShowIcons:   true,
		iconWidth:   cache.iconW,
		OnItemClick: func(itemID string, _ int, ctx EventCtx) {
			// Read at click time: this row may be from an earlier frame.
			// Both are read before either runs, so a callback that
			// renders cannot swap onDismiss under this click.
			action, dismiss := cache.onAction, cache.onDismiss
			if action != nil {
				action(itemID, EventCtx{nil, ctx.Event, ctx.Window})
			}
			CommandPaletteDismiss(paletteID, ctx.Window)
			if dismiss != nil {
				dismiss(ctx.Window)
			}
		},
	}

	viewKey := cmdPaletteViewKey{
		colors:     coreCfg.Colors,
		sourceHash: cache.sourceHash,
		query:      query,
		first:      first,
		last:       last,
		hl:         hl,
		filteredN:  len(filtered),
		rowH:       rowH,
		iconW:      cache.iconW,
		theme:      guiTheme.id,

		textStyle:   cfg.TextStyle,
		detailStyle: cfg.DetailStyle,
	}
	resultViews := cache.views
	if cache.viewKey != viewKey || resultViews == nil {
		resultViews = listCoreViews(filtered, coreCfg, first, last, hl, nil, rowH)
		cache.views = resultViews
		cache.viewKey = viewKey
	}

	// Build layout: a zero-size in-flow wrapper holding two sibling
	// floats, a window-sized backdrop and the card (#1440). The card keeps
	// the place it always had, at the top-left of the spot the palette
	// sits in, so a palette beside a button opens by that button. The
	// backdrop cannot also be the card's parent: a float sizes to its
	// content, so a wrapping backdrop was only as big as the card and a
	// click "outside" hit nothing.
	// Both floats share FloatZIndex: layers sort stably by Z, so the card,
	// declared second, draws over the backdrop without taking a Z above
	// other app floats at FloatZIndex+1.
	ww, wh := w.WindowSize()
	return generateViewLayout(Column(ContainerCfg{
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Spacing:    NoSpacing,
		Content: []View{
			Column(ContainerCfg{
				Float:            true,
				Color:            cfg.BackdropColor,
				floatWindowFixed: true,
				Sizing:           FixedFixed,
				Width:            float32(ww),
				Height:           float32(wh),
				Padding:          NoPadding,
				SizeBorder:       NoBorder,
				FloatZIndex:      cfg.FloatZIndex,
				Sound: resolveSoundCue(
					guiTheme.Sounds.Click, cfg.Sound, cfg.SoundDisabled),
				// A float anchors to its parent's top-left. Move the
				// backdrop (no children) to the window origin and take
				// the window's current size, so it covers the whole
				// window wherever the palette sits, even if the window
				// was resized since the view was built.
				AmendLayout: func(ctx EventCtx) {
					if ctx.Window == nil {
						return
					}
					bw, bh := ctx.Window.WindowSize()
					sh := ctx.Layout.Shape
					sh.X, sh.Y = 0, 0
					sh.Width, sh.Height = float32(bw), float32(bh)
				},
				// Hover stops here too, so the widgets under the backdrop
				// show no hover fill while the palette is open. It reads
				// no pointer position and calls no app code.
				OnHover:     func(ctx EventCtx) { ctx.Consume() },
				hoverStatic: true,
				OnClick: func(ctx EventCtx) {
					CommandPaletteDismiss(paletteID, ctx.Window)
					if onDismiss != nil {
						onDismiss(ctx.Window)
					}
					// A click on the backdrop is the dismissal, not
					// something for whatever the palette is floating
					// over.
					ctx.Consume()
				},
			}),
			Column(ContainerCfg{
				ID:          cfg.ID,
				A11YRole:    AccessRoleDialog,
				Float:       true,
				FloatZIndex: cfg.FloatZIndex,
				Shadow:      dn.Shadow,
				Color:       cfg.Color,
				ColorBorder: cfg.ColorBorder,
				SizeBorder:  BorderPx(sizeBorder),
				Radius:      RadiusPx(radius),
				Width:       cfg.Width,
				Padding:     NoPadding,
				Spacing:     NoSpacing,
				Sizing:      FixedFit,
				OnClick: func(ctx EventCtx) {
					// Absorb the click so it never reaches the
					// backdrop, which would dismiss the palette the
					// user is clicking into. Nothing is consumed for
					// you, so the consume has to be said.
					ctx.Consume()
				},
				Content: []View{
					Row(ContainerCfg{
						Padding:    guiTheme.PaddingSmall,
						Sizing:     FillFit,
						SizeBorder: NoBorder,
						Content: []View{
							Input(InputCfg{
								ID:            ScopeID(id, "input"),
								Text:          query,
								Placeholder:   cmp.Or(cfg.Placeholder, CurrentLocale().StrTypeCommand),
								TextStyle:     cfg.TextStyle,
								Sizing:        FillFit,
								OnTextChanged: makePaletteOnTextChanged(id),
								OnKeyDown:     makePaletteOnKeyDown(paletteID, onAction, onDismiss, filtered, filteredIDs),
								OnEnter:       makePaletteOnEnter(paletteID, onAction, onDismiss, filtered, filteredIDs),
							}),
						},
					}),
					Column(ContainerCfg{
						ID:         scrollID,
						Scrollable: true,
						MaxHeight:  cfg.MaxHeight,
						Sizing:     FillFit,
						Padding:    NoPadding,
						SizeBorder: NoBorder,
						Spacing:    NoSpacing,
						Clip:       true,
						Content:    resultViews,
					}),
				},
			}),
		},
	}), w)
}

// CommandPaletteShow makes the palette visible and focuses input.
// It always resets the results scroll (keyed ScopeID(id, "scroll")) to the top.
// exportaudit:keep — documented API (showcase docs/widget_command_palette.md)
func CommandPaletteShow(id string, w *Window) {
	ss := StateMap[string, bool](w, nsCmdPalette, capModerate)
	ss.Set(id, true)
	sq := StateMap[string, string](w, nsCmdPaletteQuery, capModerate)
	sq.Set(id, "")
	sh := StateMap[string, int](w, nsCmdPaletteHighlight, capModerate)
	sh.Set(id, 0)
	scrollID := ScopeID(id, "scroll")
	w.scrollY().Set(scrollID, 0)
	// A fresh palette starts at the top: an ease or fling still
	// running from its last showing must not carry it away (#1110).
	scrollSmoothCancel(w, scrollID, scrollAxisY)
	w.SetFocus(ScopeID(id, "input"))
	w.InvalidateLayout()
}

// CommandPaletteDismiss hides the palette.
// exportaudit:keep — documented API (showcase docs/widget_command_palette.md)
func CommandPaletteDismiss(id string, w *Window) {
	// The palette closes on a press: a row or the backdrop.
	if StateReadOr(w, nsCmdPalette, id, false) {
		w.dropDismissPress()
	}
	ss := StateMap[string, bool](w, nsCmdPalette, capModerate)
	ss.Set(id, false)
	sq := StateMap[string, string](w, nsCmdPaletteQuery, capModerate)
	sq.Set(id, "")
	sh := StateMap[string, int](w, nsCmdPaletteHighlight, capModerate)
	sh.Set(id, 0)
	w.InvalidateLayout()
}

// CommandPaletteToggle toggles palette visibility.
func CommandPaletteToggle(id string, w *Window) {
	visible := StateReadOr(w, nsCmdPalette, id, false)
	if visible {
		CommandPaletteDismiss(id, w)
	} else {
		CommandPaletteShow(id, w)
	}
}

// CommandPaletteIsVisible returns whether the palette is showing.
// exportaudit:keep — documented API (showcase docs/widget_command_palette.md)
func CommandPaletteIsVisible(id string, w *Window) bool {
	return StateReadOr(w, nsCmdPalette, id, false)
}

func cmdPaletteItemToCore(item CommandPaletteItem) listCoreItem {
	return listCoreItem{
		ID:       item.ID,
		Label:    item.Label,
		Detail:   item.Detail,
		Icon:     IconCfg{Glyph: item.Icon},
		Group:    item.Group,
		Disabled: item.Disabled,
	}
}

func makePaletteOnEnter(paletteID string, onAction func(string, EventCtx), onDismiss func(*Window), filtered []listCoreItem, filteredIDs []string) func(EventCtx) {
	return func(ctx EventCtx) {
		sh := StateMap[string, int](ctx.Window, nsCmdPaletteHighlight, capModerate)
		// Default 0: first item highlighted; bounds-checked before use.
		cur := sh.GetOr(paletteID, 0)
		itemCount := len(filteredIDs)
		if cur >= 0 && cur < itemCount && onAction != nil &&
			!filtered[cur].Disabled {
			onAction(filteredIDs[cur], EventCtx{nil, ctx.Event, ctx.Window})
			CommandPaletteDismiss(paletteID, ctx.Window)
			if onDismiss != nil {
				onDismiss(ctx.Window)
			}
		}
		// Enter belongs to the palette, with or without a match: it
		// must not also submit a Form the palette sits in (#1257).
		ctx.Consume()
	}
}

func makePaletteOnTextChanged(paletteID string) func(string, EventCtx) {
	return func(newText string, ctx EventCtx) {
		sq := StateMap[string, string](ctx.Window, nsCmdPaletteQuery, capModerate)
		sq.Set(paletteID, newText)
		sh := StateMap[string, int](ctx.Window, nsCmdPaletteHighlight, capModerate)
		sh.Set(paletteID, 0)
		ctx.Window.InvalidateLayout()
	}
}

func commandPaletteItemsHash(items []CommandPaletteItem) uint64 {
	h := Fnv64Offset
	for i := range items {
		it := &items[i]
		h = hashString64(h, it.ID)
		h = hashString64(h, it.Label)
		h = hashString64(h, it.Detail)
		h = hashString64(h, it.Icon)
		h = hashString64(h, it.Group)
		if it.Disabled {
			h = Fnv64Byte(h, 1)
		} else {
			h = Fnv64Byte(h, 0)
		}
		h = Fnv64Byte(h, fnvUnitSep)
	}
	return h
}

func hashString64(h uint64, s string) uint64 {
	h = Fnv64Str(h, s)
	h = Fnv64Byte(h, fnvUnitSep)
	return h
}

func makePaletteOnKeyDown(paletteID string, onAction func(string, EventCtx), onDismiss func(*Window), filtered []listCoreItem, filteredIDs []string) func(EventCtx) {
	return func(ctx EventCtx) {
		paletteOnKeyDown(paletteID, onAction, onDismiss, filtered, filteredIDs, ctx.Event, ctx.Window)
	}
}

func paletteOnKeyDown(paletteID string, onAction func(string, EventCtx), onDismiss func(*Window), filtered []listCoreItem, filteredIDs []string, e *Event, w *Window) {
	if e.KeyCode == KeyEscape {
		CommandPaletteDismiss(paletteID, w)
		if onDismiss != nil {
			onDismiss(w)
		}
		e.IsHandled = true
		return
	}

	itemCount := len(filteredIDs)
	sh := StateMap[string, int](w, nsCmdPaletteHighlight, capModerate)
	// Default 0: first item highlighted; bounds-checked before use.
	cur := sh.GetOr(paletteID, 0)
	action := listCoreNavigate(e.KeyCode, itemCount)

	if action == listCoreSelectItem {
		if cur >= 0 && cur < itemCount && onAction != nil &&
			!filtered[cur].Disabled {
			onAction(filteredIDs[cur], EventCtx{nil, e, w})
			CommandPaletteDismiss(paletteID, w)
			if onDismiss != nil {
				onDismiss(w)
			}
		}
		e.IsHandled = true
		return
	}
	next, changed := listCoreApplyNav(action, cur, itemCount)
	if changed {
		sh.Set(paletteID, next)
		w.InvalidateLayout()
		e.IsHandled = true
	}
}

func applyCommandPaletteDefaults(cfg *CommandPaletteCfg) {
	d := &defaultCommandPaletteStyle
	if cfg.ID == "" {
		cfg.ID = "__cmd_palette__"
	}
	if !cfg.Color.IsSet() {
		cfg.Color = d.Colors.Base
	}
	if !cfg.ColorBorder.IsSet() {
		cfg.ColorBorder = d.Colors.Border
	}
	// A caller-set ColorHighlight is an explicit override and wins
	// over the theme's wash (subtleSlot). Resolved before the theme
	// fill below, so IsSet still tells caller-set from theme-set.
	subtleSlot(&cfg.ColorHighlightSubtle, cfg.ColorHighlight, d.ColorHighlightSubtle)
	if !cfg.ColorHighlight.IsSet() {
		cfg.ColorHighlight = d.ColorHighlight
	}
	if cfg.Width == 0 {
		cfg.Width = d.Width
	}
	if cfg.MaxHeight == 0 {
		cfg.MaxHeight = d.MaxHeight
	}
	if cfg.TextStyle == (TextStyle{}) {
		cfg.TextStyle = d.TextStyle
	}
	if cfg.DetailStyle == (TextStyle{}) {
		cfg.DetailStyle = d.detailStyle
	}
	if !cfg.BackdropColor.IsSet() {
		cfg.BackdropColor = d.backdropColor
	}
	if cfg.FloatZIndex == 0 {
		cfg.FloatZIndex = 1000
	}
}
