package gui

// TabControl is the earlier tab design and is kept for compatibility.
// Use TabBar (view_tab_bar.go). The two share the strip builder and the
// keyboard helpers below.

import "slices"

// TabItemCfg configures one tab in a TabControl.
type TabItemCfg struct {
	// ID names the tab for Selected and OnSelect. It must be unique in
	// the control.
	ID    string
	Label string
	// Content is shown while this tab is the selected one. The other
	// tabs' content is not built.
	Content []View
	// Disabled stops the tab from being selected, by click or key, and
	// draws it with TextStyleDisabled. It is also never the tab shown
	// by default.
	Disabled bool
}

// NewTabItem creates a TabItemCfg.
//
// exportaudit:keep — part of TabControl, kept for compatibility
func NewTabItem(id, label string, content []View) TabItemCfg {
	return TabItemCfg{ID: id, Label: label, Content: content}
}

// TabControlCfg configures a tab control. Controlled component:
// Selected is owned by app state and updated through OnSelect.
//
// Deprecated: TabControl was an earlier design and is not recommended.
// It is kept for compatibility. Use [TabBar] instead.
type TabControlCfg struct {
	// TextStyle styles the tab labels. Zero takes the theme default.
	TextStyle TextStyle
	// TextStyleSelected styles the selected tab label. Zero takes
	// the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	TextStyleSelected TextStyle
	// TextStyleDisabled styles disabled tab labels. Zero takes the
	// theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	TextStyleDisabled TextStyle
	// OnSelect runs with the tab ID when the user clicks a tab, or moves
	// to one with the arrow keys, Home or End. Enter and Space run it for
	// the current tab again. It does not change Selected: set it in the
	// callback. The EventCtx has no Layout.
	OnSelect func(string, EventCtx)
	// OnReorder runs with the moved tab's ID and the ID of the tab it now
	// goes before ("" for the end). The app reorders Items. It needs
	// Reorderable.
	OnReorder func(string, string, EventCtx)

	ID string
	// Selected is the ID of the selected tab. The control keeps no state
	// of its own. An empty or unknown ID, or the ID of a disabled tab,
	// shows the first enabled tab.
	Selected string

	A11YCfg
	// Items are the tabs, in order.
	Items []TabItemCfg
	// Padding insets the header and the content from the control's
	// border. Unset takes the theme default.
	Padding Padding
	// PaddingHeader insets the tabs in the header strip. Unset takes the
	// theme default.
	PaddingHeader Padding
	// PaddingContent insets the tab content area. Unset takes the
	// theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	PaddingContent Padding
	// PaddingTab insets each tab. Unset takes the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	PaddingTab Padding
	// SizeBorder is the border width of the whole control. Unset takes
	// the theme default.
	SizeBorder Border
	// SizeHeaderBorder widths the header strip border. Unset takes
	// the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	SizeHeaderBorder Border
	// SizeContentBorder widths the content area border. Unset takes
	// the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	SizeContentBorder Border
	// SizeTabBorder widths each tab's border. Unset takes the
	// theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	SizeTabBorder Border
	// Radius rounds the whole control. Unset takes the theme default.
	Radius Radius
	// RadiusHeader rounds the header strip. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	RadiusHeader Radius
	// RadiusContent rounds the content area. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	RadiusContent Radius
	// RadiusTab rounds each tab. Unset takes the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	RadiusTab Radius
	// Spacing is the gap between the header and the content. Unset takes
	// the theme default.
	Spacing Spacing
	// SpacingHeader gaps the header tabs. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	SpacingHeader Spacing
	// Focusable lets the control take focus, with an ID, so the keys
	// work. It is off unless set.
	Focusable bool
	// Color and ColorBorder are the fill and border of the whole control.
	Color       Color
	ColorBorder Color
	// ColorHeader colors the header strip. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorHeader Color
	// ColorHeaderBorder colors the header strip border. Unset takes
	// the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorHeaderBorder Color
	// ColorContent colors the content area. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorContent Color
	// ColorContentBorder colors the content area border. Unset
	// takes the theme default.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorContentBorder Color
	// ColorsTab sets the tabs' per-state colors. ColorTab below sets
	// only the resting fill. Unlike ColorsTab.Base, it does not back
	// Hover, Click or Focus: those use ColorsTab.Base when set, else
	// the theme. When both are set, ColorTab wins for the resting fill.
	// ColorsTab.Selected and ColorsTab.Disabled theme the selected
	// and disabled tabs (#741). Unset takes the theme defaults.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorsTab ColorSet
	// exportaudit:keep — caller-facing config (issue #372)
	ColorTab Color
	// Sizing is the control's size. Unset is FillFill.
	Sizing Sizing
	// Disabled stops every tab from taking input.
	Disabled bool
	// Invisible drops the control: it takes no space and draws nothing.
	Invisible bool
	// Reorderable lets the user drag tabs. It does nothing without
	// OnReorder.
	Reorderable bool

	// Sound overrides the theme's selection cue for this instance.
	// SoundNone (the zero value) takes the theme's cue for that role,
	// which is itself silent unless the app opted in (issue #446).
	// exportaudit:keep — caller-facing config (issue #467)
	Sound SoundCue

	// SoundDisabled suppresses every tab's sound regardless of the theme
	// and of Sound above.
	// exportaudit:keep — caller-facing config (issue #467)
	SoundDisabled bool
}

type tabControlView struct {
	cfg TabControlCfg
}

func applyTabControlDefaults(cfg *TabControlCfg) {
	s := &defaultTabControlStyle
	cfg.Sizing = cfg.Sizing.Or(FillFill)
	if !cfg.Color.IsSet() {
		cfg.Color = s.Colors.Base
	}
	if !cfg.ColorBorder.IsSet() {
		cfg.ColorBorder = s.Colors.Border
	}
	if !cfg.ColorHeader.IsSet() {
		cfg.ColorHeader = s.ColorHeader
	}
	if !cfg.ColorHeaderBorder.IsSet() {
		cfg.ColorHeaderBorder = s.colorHeaderBorder
	}
	if !cfg.ColorContent.IsSet() {
		cfg.ColorContent = s.colorContent
	}
	if !cfg.ColorContentBorder.IsSet() {
		cfg.ColorContentBorder = s.colorContentBorder
	}
	cfg.ColorsTab = cfg.ColorsTab.resolved(cfg.ColorTab, s.ColorsTab)
	if !cfg.Padding.IsSet() {
		cfg.Padding = s.Padding
	}
	if !cfg.PaddingHeader.IsSet() {
		cfg.PaddingHeader = s.PaddingHeader
	}
	if !cfg.PaddingContent.IsSet() {
		cfg.PaddingContent = s.paddingContent
	}
	if !cfg.PaddingTab.IsSet() {
		cfg.PaddingTab = s.paddingTab
	}
	if cfg.TextStyle == (TextStyle{}) {
		cfg.TextStyle = s.TextStyle
	}
	if cfg.TextStyleSelected == (TextStyle{}) {
		cfg.TextStyleSelected = s.textStyleSelected
	}
	if cfg.TextStyleDisabled == (TextStyle{}) {
		cfg.TextStyleDisabled = s.textStyleDisabled
	}
}

// TabControl creates a tab control with header row and content.
//
// Deprecated: TabControl was an earlier design and is not recommended.
// It is kept for compatibility. Use [TabBar] instead.
//
// exportaudit:keep — kept for compatibility (issue #1472)
func TabControl(cfg TabControlCfg) View {
	applyTabControlDefaults(&cfg)
	return &tabControlView{cfg: cfg}
}

func makeTabOnClick(
	onSelect func(string, EventCtx),
	id string, focusID string,
) func(EventCtx) {
	return func(ctx EventCtx) {
		if onSelect != nil {
			onSelect(id, EventCtx{nil, ctx.Event, ctx.Window})
		}
		if focusID != "" {
			ctx.Window.SetFocus(focusID)
		}
		ctx.Consume()
	}
}

func makeTabDragClick(
	controlID string,
	dragIdx int,
	itemID string,
	tabIDs []string,
	onReorder func(string, string, EventCtx),
	tabLayoutIDs []string,
	onSelect func(string, EventCtx),
	focusID string,
	dropCue SoundCue,
) func(EventCtx) {
	return func(ctx EventCtx) {
		dragReorderStart(dragReorderStartCfg{
			DragKey:       controlID,
			DropCue:       dropCue,
			Index:         dragIdx,
			ItemID:        itemID,
			Axis:          dragReorderHorizontal,
			ItemIDs:       tabIDs,
			OnReorder:     onReorder,
			ItemLayoutIDs: tabLayoutIDs,
			Layout:        ctx.Layout,
			Event:         ctx.Event,
		}, ctx.Window)
		if onSelect != nil {
			onSelect(itemID, EventCtx{nil, ctx.Event, ctx.Window})
		}
		if focusID != "" {
			ctx.Window.SetFocus(focusID)
		}
		ctx.Consume()
	}
}

//nolint:gocyclo // complex widget layout
func (tv *tabControlView) GenerateLayout(w *Window) Layout {
	cfg := &tv.cfg

	// One resolved identity for every key below; see (*Window).EffID.
	cfg.ID = w.EffID(cfg.ID)
	s := &defaultTabControlStyle

	// Resolve Opt fields.
	sizeBorder := cfg.SizeBorder.Or(s.SizeBorder)
	sizeHeaderBorder := cfg.SizeHeaderBorder.Or(s.sizeHeaderBorder)
	sizeContentBorder := cfg.SizeContentBorder.Or(s.sizeContentBorder)
	sizeTabBorder := cfg.SizeTabBorder.Or(s.sizeTabBorder)
	radius := cfg.Radius.Or(s.Radius)
	radiusHeader := cfg.RadiusHeader.Or(s.radiusHeader)
	radiusContent := cfg.RadiusContent.Or(s.radiusContent)
	radiusTab := cfg.RadiusTab.Or(s.radiusTab)
	spacing := cfg.Spacing.Or(s.Spacing)
	spacingHeader := cfg.SpacingHeader.Or(s.spacingHeader)

	strip := tabStrip{
		id:      cfg.ID,
		focusID: cfg.ID,
		count:   len(cfg.Items),
		item: func(i int) TabBarItem {
			it := &cfg.Items[i]
			return TabBarItem{ID: it.ID, Label: it.Label, Disabled: it.Disabled}
		},
		selected:          cfg.Selected,
		textStyle:         cfg.TextStyle,
		textStyleSelected: cfg.TextStyleSelected,
		textStyleDisabled: cfg.TextStyleDisabled,
		colors:            cfg.ColorsTab,
		padding:           cfg.PaddingTab,
		variant:           TabBoxed,
		sizeBorder:        sizeTabBorder,
		radius:            radiusTab,
		onSelect:          cfg.OnSelect,
		onReorder:         cfg.OnReorder,
		sound:             cfg.Sound,
		soundDisabled:     cfg.SoundDisabled,
		disabled:          cfg.Disabled,
		reorderable:       cfg.Reorderable,
	}
	headerItems, selectedIdx, onKeyDown := strip.build(w)

	// Active content — direct assignment, no copy needed.
	var activeContent []View
	if selectedIdx >= 0 && selectedIdx < len(cfg.Items) {
		activeContent = cfg.Items[selectedIdx].Content
	}

	return generateViewLayout(Column(ContainerCfg{
		ID:        cfg.ID,
		Focusable: cfg.Focusable,
		A11YRole:  AccessRoleTab,
		A11YCfg: A11YCfg{
			A11YLabel:       a11yLabel(cfg.A11YLabel, cfg.ID),
			A11YDescription: cfg.A11YDescription,
		},
		Sizing:      cfg.Sizing,
		Color:       cfg.Color,
		ColorBorder: cfg.ColorBorder,
		SizeBorder:  BorderPx(sizeBorder),
		Radius:      RadiusPx(radius),
		Padding:     cfg.Padding,
		Spacing:     SpacingPx(spacing),
		Disabled:    cfg.Disabled,
		Invisible:   cfg.Invisible,
		OnKeyDown:   onKeyDown,
		Content: []View{
			Row(ContainerCfg{
				Color:       cfg.ColorHeader,
				ColorBorder: cfg.ColorHeaderBorder,
				SizeBorder:  BorderPx(sizeHeaderBorder),
				Radius:      RadiusPx(radiusHeader),
				Padding:     cfg.PaddingHeader,
				Spacing:     SpacingPx(spacingHeader),
				Sizing:      FillFit,
				Content:     headerItems,
			}),
			Column(ContainerCfg{
				Color:       cfg.ColorContent,
				ColorBorder: cfg.ColorContentBorder,
				SizeBorder:  BorderPx(sizeContentBorder),
				Radius:      RadiusPx(radiusContent),
				Padding:     cfg.PaddingContent,
				Sizing:      FillFill,
				Content:     activeContent,
			}),
		},
	}), w)
}

func tabControlOnKeydown(
	disabled bool,
	tabNavIDs []string,
	tabNavDisabled []bool,
	selected string,
	onSelect func(string, EventCtx),
	focusID string,
	rtl bool,
	e *Event,
	w *Window,
) {
	if disabled || len(tabNavIDs) == 0 || e.Modifiers != ModNone {
		return
	}

	selectedIdx := tabSelectedIndex(tabNavIDs, tabNavDisabled, selected)
	var targetIdx int

	switch tabArrowKey(e.KeyCode, rtl) {
	case KeyLeft, KeyUp:
		if selectedIdx >= 0 {
			targetIdx = tabPrevEnabledIndex(tabNavDisabled, selectedIdx)
		} else {
			targetIdx = tabLastEnabledIndex(tabNavDisabled)
		}
	case KeyRight, KeyDown:
		if selectedIdx >= 0 {
			targetIdx = tabNextEnabledIndex(tabNavDisabled, selectedIdx)
		} else {
			targetIdx = tabFirstEnabledIndex(tabNavDisabled)
		}
	case KeyHome:
		targetIdx = tabFirstEnabledIndex(tabNavDisabled)
	case KeyEnd:
		targetIdx = tabLastEnabledIndex(tabNavDisabled)
	// Space reads from KeyCode: backends set CharCode only on
	// EventChar, so testing it from a keydown handler never matched.
	// The space and Enter bodies were already identical, so they group.
	case KeyEnter, KeySpace:
		if selectedIdx >= 0 {
			targetIdx = selectedIdx
		} else {
			targetIdx = tabFirstEnabledIndex(tabNavDisabled)
		}
	default:
		return
	}

	if targetIdx < 0 || targetIdx >= len(tabNavIDs) {
		return
	}
	targetID := tabNavIDs[targetIdx]
	if len(targetID) == 0 {
		return
	}

	refire := e.KeyCode == KeyEnter || e.KeyCode == KeySpace
	if targetID != selected || refire {
		if onSelect != nil {
			onSelect(targetID, EventCtx{nil, e, w})
		}
	}
	if focusID != "" {
		w.SetFocus(focusID)
	}
	e.IsHandled = true
}

// tabArrowKey maps Left and Right to the reading-order key they stand
// for. Under RTL the strip runs right to left, so the previous item is to
// the right: Right acts as Left and Left as Right. The arrows then go the
// way they point, for the selection and for an Alt+arrow move (#1359). Up
// and Down already name reading order and pass through, as do all other
// keys. rtl is the strip's own direction (ctxRTL): a TextDir set on a
// container around it, else the locale's. It is the direction
// dragReorderRowRTL sees for the drag (#1515).
func tabArrowKey(k KeyCode, rtl bool) KeyCode {
	if !rtl {
		return k
	}
	switch k {
	case KeyLeft:
		return KeyRight
	case KeyRight:
		return KeyLeft
	}
	return k
}

// ctxRTL reports whether the shape a handler runs on lays out right to
// left. A handler with no Layout (a deferred call) falls back to the
// locale's direction.
func ctxRTL(ctx EventCtx) bool {
	if ctx.Layout == nil || ctx.Layout.Shape == nil {
		return activeTextDir() == TextDirRTL
	}
	return effectiveTextDir(ctx.Layout.Shape) == TextDirRTL
}

func tabSelectedIndex(ids []string, disabled []bool, selected string) int {
	if len(selected) > 0 {
		for i, id := range ids {
			if id == selected && !disabled[i] {
				return i
			}
		}
	}
	return tabFirstEnabledIndex(disabled)
}

func tabFirstEnabledIndex(disabled []bool) int {
	for i, d := range disabled {
		if !d {
			return i
		}
	}
	return -1
}

func tabLastEnabledIndex(disabled []bool) int {
	for i, d := range slices.Backward(disabled) {
		if !d {
			return i
		}
	}
	return -1
}

func tabNextEnabledIndex(disabled []bool, selectedIdx int) int {
	n := len(disabled)
	if n == 0 {
		return -1
	}
	idx := selectedIdx
	if idx < 0 || idx >= n {
		idx = -1
	}
	for range n {
		idx = (idx + 1 + n) % n
		if !disabled[idx] {
			return idx
		}
	}
	return -1
}

func tabPrevEnabledIndex(disabled []bool, selectedIdx int) int {
	n := len(disabled)
	if n == 0 {
		return -1
	}
	idx := selectedIdx
	if idx < 0 || idx >= n {
		idx = 0
	}
	for range n {
		idx = (idx - 1 + n) % n
		if !disabled[idx] {
			return idx
		}
	}
	return -1
}

func tabButtonID(controlID, tabID string) string {
	return ScopeID(controlID, "tab", tabID)
}
