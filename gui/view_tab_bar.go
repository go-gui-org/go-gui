package gui

import "math"

// TabVariant selects the look of a TabBar.
type TabVariant uint8

const (
	// TabUnderline is the default. It draws the labels on a baseline, with
	// an accent line under the selected tab. ColorsTab.Selected is the accent
	// line and ColorsTab.Border the baseline.
	TabUnderline TabVariant = iota
	// TabLifted draws the selected tab as a folder tab that opens into the
	// content below. ColorsTab.Selected is its fill: set the content to the
	// same color and put it directly under the bar.
	TabLifted
	// TabBoxed draws every tab as a filled, bordered box, as TabControl
	// does.
	TabBoxed
)

// TabWidth selects how wide the tabs of a TabBar are.
type TabWidth uint8

const (
	// TabWidthContent is the default. Each tab is as wide as its label
	// needs.
	TabWidthContent TabWidth = iota
	// TabWidthEqual gives every tab the width of the widest one.
	TabWidthEqual
	// TabWidthStretch shares the width of the strip between the tabs. When
	// the strip has room for it, the tabs are equal.
	TabWidthStretch
)

// underlineSize is the height of the underline and its baseline. It is part
// of the selection mark, so it does not follow the theme's border width.
const underlineSize = 2

// TabBarItem configures one tab in a TabBar. It has no content: the app
// draws what the selected tab shows.
type TabBarItem struct {
	ID       string
	Label    string
	Disabled bool
}

// TabBarCfg configures a tab bar: a strip of tabs, one of them selected.
// Controlled component: Selected is owned by app state and updated through
// OnSelect. The app places the bar where it wants it and builds the content
// for the selected tab itself.
//
// The whole bar is one tab stop. The arrow keys, Home and End move the
// selection.
type TabBarCfg struct {
	// TextStyle styles the tab labels. Zero takes the theme default.
	TextStyle TextStyle
	// TextStyleSelected styles the selected tab label. Zero takes the
	// theme default.
	// exportaudit:keep — caller-facing config (issue #1472)
	TextStyleSelected TextStyle
	// TextStyleDisabled styles disabled tab labels. Zero takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #1472)
	TextStyleDisabled TextStyle
	OnSelect          func(string, EventCtx)
	// OnReorder gets the moved tab ID and the ID it now sits before.
	OnReorder func(string, string, EventCtx)

	ID string `gui:"auto"`
	// Variant selects the look. The zero value is TabUnderline.
	Variant TabVariant
	// TabWidth selects how wide the tabs are. The zero value is
	// TabWidthContent.
	TabWidth TabWidth
	// Overflow selects what happens when the tabs do not fit. The zero
	// value is TabScroll.
	Overflow TabOverflow
	// MinTabWidth is the narrowest TabShrink makes a tab. Zero takes the
	// default. A tab that is narrower than this keeps its width.
	// exportaudit:keep — caller-facing config (issue #1472)
	MinTabWidth float32
	// Selected is the ID of the selected tab. An unknown or disabled ID
	// selects the first enabled tab, so start app state with a real ID
	// when the app switches content on it.
	Selected string

	A11YCfg
	Items []TabBarItem
	// Padding insets the strip around the tabs.
	// TabLifted ignores the bottom value: padding there would part the tabs
	// from the content, and would show the part of the tab that the strip
	// clips.
	Padding Padding
	// PaddingTab insets each tab.
	// exportaudit:keep — caller-facing config (issue #1472)
	PaddingTab Padding
	SizeBorder Border
	// SizeTabBorder widths each tab's border.
	// exportaudit:keep — caller-facing config (issue #1472)
	SizeTabBorder Border
	Radius        Radius
	// RadiusTab rounds each tab.
	// exportaudit:keep — caller-facing config (issue #1472)
	RadiusTab Radius
	// Spacing gaps the tabs.
	Spacing     Spacing
	Color       Color
	ColorBorder Color
	// ColorsTab sets the tabs' per-state colors, the selected and disabled
	// tab included. Unset slots take the theme defaults.
	// exportaudit:keep — caller-facing config (issue #1472)
	ColorsTab ColorSet
	// Sizing is FillFit by default: the strip spans its parent.
	Sizing Sizing
	// FocusDisabled opts out of the default-on focus.
	FocusDisabled bool
	Disabled      bool
	Invisible     bool
	// Reorderable lets the user drag tabs, or move the selected tab with
	// Alt+arrow.
	Reorderable bool

	// Sound overrides the theme's selection cue for this instance.
	// SoundNone (the zero value) takes the theme's cue for that role.
	// exportaudit:keep — caller-facing config (issue #1472)
	Sound SoundCue
	// SoundDisabled suppresses every tab's sound.
	// exportaudit:keep — caller-facing config (issue #1472)
	SoundDisabled bool
}

type tabBarView struct {
	cfg TabBarCfg
}

// TabBar creates a strip of tabs. See TabBarCfg.
func TabBar(cfg TabBarCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go. Also with FocusDisabled, because the tab IDs are scoped
	// by this one.
	if cfg.ID == "" {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("tabbar")
			return TabBar(autoCfg)
		})
	}
	applyTabBarDefaults(&cfg)
	return &tabBarView{cfg: cfg}
}

// applyTabBarDefaults takes the theme values of the tab control, so one
// theme setting styles both.
func applyTabBarDefaults(cfg *TabBarCfg) {
	s := &defaultTabControlStyle
	cfg.Sizing = cfg.Sizing.Or(FillFit)
	if !cfg.Color.IsSet() {
		cfg.Color = s.ColorHeader
	}
	if !cfg.ColorBorder.IsSet() {
		cfg.ColorBorder = s.colorHeaderBorder
	}
	// The theme tab colors fill a box. The other variants have no box at
	// rest, so they take transparent fills in its place.
	theme := s.ColorsTab
	if cfg.Variant != TabBoxed {
		theme.Base = ColorTransparent
		theme.Focus = ColorTransparent
		theme.Disabled = ColorTransparent
	}
	if cfg.Variant == TabLifted {
		theme.Selected = s.colorContent
		// Padding under the tabs would part them from the content.
		cfg.Padding = cfg.Padding.Or(s.PaddingHeader)
		cfg.Padding.Bottom = 0
		cfg.Padding = cfg.Padding.withSet()
	}
	cfg.ColorsTab = cfg.ColorsTab.resolved(Color{}, theme)
	if !cfg.Padding.IsSet() {
		cfg.Padding = s.PaddingHeader
	}
	if !cfg.PaddingTab.IsSet() {
		cfg.PaddingTab = s.paddingTab
	}
	if cfg.TextStyle == (TextStyle{}) {
		cfg.TextStyle = s.TextStyle
	}
	if cfg.TextStyleSelected == (TextStyle{}) {
		cfg.TextStyleSelected = s.textStyleSelected
		// The theme color is for text on the accent fill, which only the
		// boxed look has.
		if cfg.Variant != TabBoxed {
			cfg.TextStyleSelected.Color = cfg.TextStyle.Color
		}
	}
	if cfg.TextStyleDisabled == (TextStyle{}) {
		cfg.TextStyleDisabled = s.textStyleDisabled
	}
}

// GenerateLayout resolves the effective ID here, because the factory runs
// before the framework enters the enclosing ID scope.
func (tv *tabBarView) GenerateLayout(w *Window) Layout {
	cfg := &tv.cfg
	s := &defaultTabControlStyle
	effID := w.EffID(cfg.ID)

	focusID := ""
	if !cfg.FocusDisabled {
		focusID = effID
	}

	// A drag in a TabMenu strip moves only the tabs that are in it. 0 is all
	// of them.
	inStrip := 0
	dragging := false
	if cfg.Overflow == TabMenu && cfg.Reorderable {
		if n, ok := w.overflow().Get(effID); ok {
			inStrip = n
		}
		d := dragReorderGet(w, effID)
		dragging = d.started || d.active
	}

	strip := tabStrip{
		id:      effID,
		focusID: focusID,
		// The strip is the one tab stop.
		tabsFocusDisabled: true,
		count:             len(cfg.Items),
		item:              func(i int) TabBarItem { return cfg.Items[i] },
		selected:          cfg.Selected,
		textStyle:         cfg.TextStyle,
		textStyleSelected: cfg.TextStyleSelected,
		textStyleDisabled: cfg.TextStyleDisabled,
		colors:            cfg.ColorsTab,
		padding:           cfg.PaddingTab,
		variant:           cfg.Variant,
		width:             cfg.TabWidth,
		shrink:            cfg.Overflow == TabShrink,
		minTabWidth:       cfg.MinTabWidth,
		inStrip:           inStrip,
		holdStrip:         dragging,
		sizeBorder:        cfg.SizeTabBorder.Or(s.sizeTabBorder),
		radius:            cfg.RadiusTab.Or(s.radiusTab),
		onSelect:          cfg.OnSelect,
		onReorder:         cfg.OnReorder,
		sound:             cfg.Sound,
		soundDisabled:     cfg.SoundDisabled,
		disabled:          cfg.Disabled,
		reorderable:       cfg.Reorderable,
	}
	// Line and folder tabs touch, so the baseline has no gaps.
	spacing := float32(0)
	if cfg.Variant == TabBoxed {
		spacing = s.spacingHeader
	}
	tabs, selectedIdx, onKeyDown := strip.build(w)

	row := ContainerCfg{
		ID:        effID,
		Focusable: !cfg.FocusDisabled,
		A11YRole:  AccessRoleTab,
		A11YCfg: A11YCfg{
			A11YLabel:       a11yLabel(cfg.A11YLabel, cfg.ID),
			A11YDescription: cfg.A11YDescription,
		},
		Sizing:      cfg.Sizing,
		Color:       cfg.Color,
		ColorBorder: cfg.ColorBorder,
		SizeBorder:  BorderPx(cfg.SizeBorder.Or(s.sizeHeaderBorder)),
		Radius:      RadiusPx(cfg.Radius.Or(s.radiusHeader)),
		Padding:     cfg.Padding,
		Spacing:     SpacingPx(cfg.Spacing.Or(spacing)),
		// Cuts off the bottom of the selected lifted tab.
		Clip:      cfg.Variant == TabLifted,
		Disabled:  cfg.Disabled,
		Invisible: cfg.Invisible,
		// The strip is the focus target, so it carries the ring.
		AmendLayout: focusRingAmend(Color{}, cfg.ColorsTab.BorderFocus),
		OnKeyDown:   onKeyDown,
		Content:     tabs,
	}
	switch cfg.Overflow {
	case TabScroll:
		row.Scrollable = true
		row.ScrollMode = ScrollHorizontalOnly
		row.ScrollbarCfgX = &hiddenScrollbar
		row.ScrollbarCfgY = &hiddenScrollbar
		if selectedIdx >= 0 {
			ring := row.AmendLayout
			reveal := revealTab(
				effID, tabButtonID(effID, cfg.Items[selectedIdx].ID))
			row.AmendLayout = func(ctx EventCtx) {
				ring(ctx)
				reveal(ctx)
			}
		}
	case TabMenu:
		// During a drag the strip holds only the tabs that were in it, so
		// nothing overflows and nothing is measured again.
		if !dragging {
			row.tabKeep = int16(min(strip.selectedChild+1, math.MaxInt16))
			row.Overflow = true
			row.tabMenu = true
			row.tabFiller = strip.hasFiller()
		}
		tabs = append(tabs, tv.tabOverflowViews(w, &strip, selectedIdx)...)
		row.Content = tabs
	case TabShrink:
		row.Clip = true
	}
	return generateViewLayout(Row(row), w)
}

// tabStrip is the resolved input of the strip that TabBar and TabControl
// share. item is a func so neither caller copies its item slice.
type tabStrip struct {
	item      func(int) TabBarItem
	onSelect  func(string, EventCtx)
	onReorder func(string, string, EventCtx)

	// id is the effective ID that scopes tab IDs and drag state. focusID
	// is what a press focuses; empty focuses nothing.
	id       string
	focusID  string
	selected string

	textStyle         TextStyle
	textStyleSelected TextStyle
	textStyleDisabled TextStyle
	colors            ColorSet
	padding           Padding

	count int
	// inStrip, when not 0, limits a drag to the first inStrip tabs and the
	// selected one: TabMenu hides the rest.
	inStrip int
	// selectedChild is set by build: the index of the selected tab's view,
	// or -1. Drag gaps can sit before it.
	selectedChild int

	sizeBorder float32
	radius     float32
	sound      SoundCue

	minTabWidth float32

	soundDisabled bool
	// holdStrip is set while a TabMenu drag runs: build leaves out the tabs
	// that are not in the strip.
	holdStrip         bool
	shrink            bool
	disabled          bool
	reorderable       bool
	tabsFocusDisabled bool

	variant TabVariant
	width   TabWidth
}

// build returns the tab views, the index of the selected item (-1 when no
// tab is enabled) and the strip's key handler.
//
//nolint:gocyclo // complex widget layout
func (ts *tabStrip) build(w *Window) ([]View, int, func(EventCtx)) {
	// Build tab navigation arrays.
	tabNavIDs := make([]string, ts.count)
	tabNavDisabled := make([]bool, ts.count)
	for i := range ts.count {
		item := ts.item(i)
		tabNavIDs[i] = item.ID
		tabNavDisabled[i] = item.Disabled
	}
	selectedIdx := tabSelectedIndex(tabNavIDs, tabNavDisabled, ts.selected)

	// keepIdx is the tab that is in a TabMenu strip wherever it is. The
	// press that starts a drag selects its tab, so the drag holds the one
	// from before: the strip, and the drag's list of tabs, must not change
	// under it.
	keepIdx := selectedIdx
	if ts.reorderable && ts.inStrip > 0 {
		kept := StateMap[string, int](w, nsTabKeep, capModerate)
		if !ts.holdStrip {
			kept.Set(ts.id, selectedIdx)
		} else if i, ok := kept.Get(ts.id); ok {
			keepIdx = i
		}
	}
	inStrip := func(i int) bool {
		return ts.inStrip == 0 || i < ts.inStrip || i == keepIdx
	}

	// Reorderable-specific state.
	var tabIDs, tabLayoutIDs []string
	// moveIDs are the tabs that the Alt+arrow keys reorder.
	var moveIDs []string
	var tabDragIdx map[int]int
	var drag dragReorderState
	var dragging bool

	if ts.reorderable {
		tabIDs = make([]string, 0, ts.count)
		tabLayoutIDs = make([]string, 0, ts.count)
		tabDragIdx = make(map[int]int)
		di := 0
		for i, id := range tabNavIDs {
			if !tabNavDisabled[i] && !ts.disabled {
				moveIDs = append(moveIDs, id)
				if !inStrip(i) {
					continue
				}
				tabIDs = append(tabIDs, id)
				tabLayoutIDs = append(tabLayoutIDs, tabButtonID(ts.id, id))
				tabDragIdx[i] = di
				di++
			}
		}
		drag = dragReorderGet(w, ts.id)
		dragging = drag.active && !drag.cancelled
		if drag.started || drag.active {
			dragReorderIDsMetaSet(w, ts.id, tabIDs)
		}
	}

	viewCap := ts.count + 1
	if ts.reorderable {
		viewCap += 3
	}
	views := make([]View, 0, viewCap)
	var ghostView View
	ts.selectedChild = -1

	var equalWidth float32
	if ts.width == TabWidthEqual {
		equalWidth = ts.widestTab(w)
	}

	for i := range ts.count {
		if ts.holdStrip && !inStrip(i) {
			continue
		}
		item := ts.item(i)
		isSelected := i == selectedIdx
		isDisabled := ts.disabled || item.Disabled

		dragIdx, drags := tabDragIdx[i]

		// Reorderable: insert gap before current drag position.
		if dragging && drags && dragIdx == drag.currentIndex {
			views = append(views,
				dragReorderGapView(drag, dragReorderHorizontal))
		}

		style := ts.textStyle
		if isDisabled {
			style = ts.textStyleDisabled
		} else if isSelected {
			style = ts.textStyleSelected
		}

		a11yState := AccessStateNone
		if isSelected {
			a11yState = AccessStateSelected
		}

		// A disabled tab gets no handler, so it gets no cue either;
		// picking a tab is choosing one of several, which is the
		// selection role (issue #467).
		tabSound := SoundNone
		if !isDisabled {
			tabSound = resolveSoundCue(
				guiTheme.Sounds.Selection, ts.sound, ts.soundDisabled)
		}

		var onClick func(EventCtx)
		if drags {
			onClick = makeTabDragClick(ts.id, dragIdx,
				item.ID, tabIDs, ts.onReorder, tabLayoutIDs,
				ts.onSelect, ts.focusID, tabSound)
		} else if !isDisabled {
			onClick = makeTabOnClick(ts.onSelect, item.ID, ts.focusID)
		}

		bc := ButtonCfg{
			ID:        tabButtonID(ts.id, item.ID),
			A11YRole:  AccessRoleTabItem,
			A11YState: a11yState,
			A11YCfg:   A11YCfg{A11YLabel: item.Label},
			Color:     ts.colors.Base,
			// Fully resolved by the caller's defaults; Button fills
			// anything still unset from its own theme. The selected and
			// disabled fills come from the same set through pick (#741):
			// a selected tab reacts to hover and press, derived from
			// Selected.
			Colors:        ts.colors,
			selected:      isSelected,
			Padding:       ts.padding,
			SizeBorder:    BorderPx(ts.sizeBorder),
			Radius:        RadiusPx(ts.radius),
			Disabled:      isDisabled,
			FocusDisabled: ts.tabsFocusDisabled,
			OnClick:       onClick,
			// SoundDisabled as well as Sound: ButtonCfg resolves its
			// own precedence, and a resolved SoundNone reads there as
			// "unset" and falls back to the theme. Saying both makes
			// silence stick.
			Sound:         tabSound,
			SoundDisabled: tabSound == SoundNone,
			MinWidth:      equalWidth,
		}
		if ts.width == TabWidthStretch {
			bc.Sizing = FillFit
		}
		if ts.shrink {
			ts.shrinkTab(w, &bc, item.Label, equalWidth)
		}
		label := Text(TextCfg{
			Text: item.Label, TextStyle: style, ellipsis: ts.shrink,
		})
		if ts.variant == TabBoxed {
			bc.Content = []View{label}
		} else {
			ts.lineTab(&bc, label, isSelected)
		}
		tabBtn := Button(bc)

		// Reorderable: skip source item (becomes ghost).
		if dragging && drags && dragIdx == drag.sourceIndex {
			ghostView = tabBtn
			continue
		}

		if isSelected {
			ts.selectedChild = len(views)
		}
		views = append(views, tabBtn)
	}

	// Trailing reorderable elements.
	if ts.reorderable && dragging {
		if drag.currentIndex >= len(tabIDs) {
			views = append(views,
				dragReorderGapView(drag, dragReorderHorizontal))
		}
		if ghostView != nil {
			views = append(views, dragReorderGhostView(drag, ghostView))
		}
	}

	// The baseline runs on past the last tab. Stretched tabs leave no room
	// there, and a filler would take a share of the width from them.
	if ts.hasFiller() {
		views = append(views, Column(ContainerCfg{
			Sizing:     FillFill,
			Padding:    NoPadding,
			SizeBorder: NoBorder,
			VAlign:     VAlignBottom,
			Content:    []View{tabLine(ts.lineSize(), ts.colors.Border)},
		}))
	}

	// Closure captures: copy out of ts so the handler does not keep it.
	controlID, focusID, selected := ts.id, ts.focusID, ts.selected
	// The reorder keys move the tab shown as selected, which is not
	// ts.selected when that is empty, unknown or disabled.
	shownID := ""
	if selectedIdx >= 0 {
		shownID = tabNavIDs[selectedIdx]
	}
	disabled, reorderable := ts.disabled, ts.reorderable
	onSelect, onReorder := ts.onSelect, ts.onReorder
	// Resolved at generation time: the Alt+arrow reorder commits with
	// a nil Layout, so it carries its cue by value (issue #468).
	dropCue := resolveSoundCue(
		guiTheme.Sounds.Selection, ts.sound, ts.soundDisabled)

	onKeyDown := func(ctx EventCtx) {
		if reorderable {
			if dragReorderEscape(controlID, ctx.Event.KeyCode, ctx.Window) {
				ctx.Consume()
				return
			}
			for idx, id := range moveIDs {
				if id == shownID {
					if dragReorderKeyboardMove(
						tabArrowKey(ctx.Event.KeyCode), ctx.Event.Modifiers,
						dragReorderHorizontal,
						idx, moveIDs, onReorder, dropCue, ctx.Window) {
						ctx.Consume()
						return
					}
					break
				}
			}
		}
		tabControlOnKeydown(disabled, tabNavIDs, tabNavDisabled, selected,
			onSelect, focusID, ctx.Event, ctx.Window)
	}
	return views, selectedIdx, onKeyDown
}

// hasFiller reports whether a view after the tabs carries the baseline on.
// Stretched tabs leave no room there.
func (ts *tabStrip) hasFiller() bool {
	return ts.variant != TabBoxed && ts.width != TabWidthStretch
}

// shrinkTab lets a tab give up width down to minTabWidth. The label has no
// minimum of its own (TextCfg.ellipsis), so it gets an ellipsis.
func (ts *tabStrip) shrinkTab(
	w *Window, bc *ButtonCfg, label string, equalWidth float32,
) {
	floor := ts.minTabWidth
	if !f32IsFinite(floor) || floor <= 0 {
		floor = defaultMinTabWidth
	}
	natural := equalWidth
	if natural == 0 {
		natural = ts.tabWidth(w, label)
	}
	bc.Sizing = FillFit
	bc.MinWidth = min(floor, natural)
	// A Fill tab would take a share of the strip's free width. Only a
	// stretched tab may.
	if ts.width != TabWidthStretch {
		bc.Width = natural
		bc.MaxWidth = natural
	}
}

// widestTab returns the width of the widest tab.
func (ts *tabStrip) widestTab(w *Window) float32 {
	var widest float32
	for i := range ts.count {
		widest = f32Max(widest, ts.tabWidth(w, ts.item(i).Label))
	}
	return widest
}

// tabWidth returns the width of one tab. The label is measured in all three
// text styles, so selection or disabling a tab moves nothing.
func (ts *tabStrip) tabWidth(w *Window, label string) float32 {
	text := singleLineDisplayText(label)
	width := w.TextWidth(text, ts.textStyle)
	width = f32Max(width, w.TextWidth(text, ts.textStyleSelected))
	width = f32Max(width, w.TextWidth(text, ts.textStyleDisabled))
	// An underline tab has no border. A lifted tab has the border's room on
	// every tab, selected or not.
	border := ts.sizeBorder
	if ts.variant == TabUnderline {
		border = 0
	}
	return width + ts.padding.Width() + 2*border
}

// lineSize is the height of the baseline of a line or folder strip.
func (ts *tabStrip) lineSize() float32 {
	if ts.variant == TabLifted {
		return ts.sizeBorder
	}
	return underlineSize
}

func tabLine(height float32, c Color) View {
	return container(ContainerCfg{
		Sizing:    FillFixed,
		Height:    height,
		MinHeight: height,
		Color:     c,
		// The baseline is one line. A disabled tab must not dim its part.
		colorDisabled: c,
		Padding:       NoPadding,
		SizeBorder:    NoBorder,
		Radius:        NoRadius,
		SnapAsRule:    SnapRuleBoth,
	})
}

// lineTab turns a boxed tab button into an underline or lifted tab: the
// button loses its box, and its content becomes the label over a piece of
// the baseline. All tabs keep one size, so selection moves nothing.
func (ts *tabStrip) lineTab(bc *ButtonCfg, label View, selected bool) {
	line := ts.lineSize()
	pad := ts.padding
	lineColor := ts.colors.Border

	// The strip draws the selection, not the button's selected fill.
	bc.selected = false
	bc.Padding = NoPadding
	bc.SizeBorder = NoBorder
	bc.Colors.Border = ColorTransparent
	bc.Colors.Disabled = ColorTransparent
	if ts.variant == TabUnderline {
		bc.Radius = NoRadius
		if selected {
			lineColor = ts.colors.Selected
		}
	}

	var amend func(EventCtx)
	showLine := true
	if ts.variant == TabLifted {
		if selected {
			// A folder tab: filled, bordered, and with no line under it.
			showLine = false
			bc.Color = ts.colors.Selected
			bc.Colors = Flat(ts.colors.Selected)
			bc.Colors.Border = ts.colors.Border
			bc.Colors.Disabled = ts.colors.Selected
			bc.SizeBorder = BorderPx(ts.sizeBorder)
			// The renderer has one radius for a rect. So the tab reaches
			// past the strip by its radius and border, and the strip
			// clips that part. This runs on the content, because a
			// disabled button runs no caller hook. It sets the height
			// from the content, so a second run changes nothing.
			extra := ts.radius + 2*ts.sizeBorder
			amend = func(ctx EventCtx) {
				ctx.Layout.Parent.Shape.Height = ctx.Layout.Shape.Height + extra
			}
		} else {
			// The room that the selected tab gives to its border.
			pad = NewPadding(pad.Top+line, pad.Right+line,
				pad.Bottom, pad.Left+line)
		}
	}

	content := make([]View, 0, 2)
	content = append(content, Row(ContainerCfg{
		Sizing:      FillFit,
		Padding:     pad,
		SizeBorder:  NoBorder,
		HAlign:      HAlignCenter,
		AmendLayout: OpticalCenterText,
		Content:     []View{label},
	}))
	if showLine {
		content = append(content, tabLine(line, lineColor))
	}
	bc.Content = []View{Column(ContainerCfg{
		// A tab can be wider than its label (TabWidth). The label stays
		// centered and the line runs the whole width.
		Sizing:      FillFit,
		Padding:     NoPadding,
		SizeBorder:  NoBorder,
		Spacing:     NoSpacing,
		AmendLayout: amend,
		Content:     content,
	})}
}
