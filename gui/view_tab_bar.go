package gui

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
// The strip is one tab stop; side views keep their own focus. The arrow
// keys, Home and End move the selection.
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
	// Leading and Trailing are views at the start and the end of the bar: a
	// "new tab" button, a menu. They stay in place when the tabs scroll or
	// overflow. Each takes the width it needs, and the tabs take the rest.
	// The bar's ID does not scope their IDs; the scopes around the bar do.
	// A focusable side view is a tab stop of its own. A disabled bar
	// disables them.
	Leading  []View
	Trailing []View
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
			inStrip = n + 1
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
		cutLabels:         cfg.Overflow == TabShrink || cfg.Overflow == TabMenu,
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
	if dragging {
		strip.cap, _ = StateMap[string, tabCap](w, nsTabCap, capModerate).
			Get(effID)
	}
	tabs, selectedIdx, onKeyDown := strip.build(w)
	if cfg.Overflow == TabMenu && focusID != "" && !cfg.Disabled {
		onKeyDown = openTabMenuOnKey(effID, len(cfg.Items), onKeyDown)
	}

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
	framed := len(cfg.Leading) > 0 || len(cfg.Trailing) > 0
	if framed {
		// The frame carries the ring. The hooks below still chain.
		row.AmendLayout = func(EventCtx) {}
	}
	switch cfg.Overflow {
	case TabScroll:
		// Without a selection there is nothing revealed, so the next
		// selection scrolls again.
		if selectedIdx < 0 {
			StateMap[string, tabRevealKey](w, nsTabReveal, capModerate).
				Delete(effID)
		}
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
			row.Overflow = true
			row.tab = &tabOverflowState{
				keep: strip.selectedChild, filler: strip.hasFiller(),
			}
			ring := row.AmendLayout
			row.AmendLayout = func(ctx EventCtx) {
				ring(ctx)
				commitTabOverflow(ctx)
			}
		}
		// A drag keeps the trigger only if the strip hides tabs.
		if !dragging || inStrip-1 < len(cfg.Items) {
			tabs = append(tabs,
				tv.tabOverflowViews(w, &strip, selectedIdx)...)
		}
		row.Content = tabs
	case TabShrink:
		row.Clip = true
	}
	if framed {
		row = tv.frame(row, &strip, cfg.Spacing.Or(spacing))
	}
	return generateViewLayout(Row(row), w)
}
