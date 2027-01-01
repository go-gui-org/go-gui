package gui

import "slices"

// MenubarCfg configures a horizontal menubar or standalone
// menu.
type MenubarCfg struct {
	// TextStyle styles the item labels. Zero takes the theme default.
	TextStyle TextStyle
	// TextStyleSubtitle styles subtitle items. Zero takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	TextStyleSubtitle TextStyle
	// Action runs with the ID of the item the user chose, after the
	// item's own Action. It runs for a click, Enter and Space. An item
	// with a submenu calls it too, when it opens the submenu. A leaf item
	// closes the menu afterwards, unless it sets MenuItemCfg.KeepOpen. An
	// action that moved focus keeps it, and closes the menu for any item. The EventCtx has no Layout.
	Action func(string, EventCtx)
	ID     string
	// Items are the top-level items. Item IDs must be unique across the
	// whole tree, submenus included, or Menubar panics. Separators and
	// subtitles are exempt. The bar is focusable: Left/Right move between
	// items, Down opens a submenu, Enter and Space choose, Escape closes.
	Items []MenuItemCfg
	// FloatZIndex orders a Float bar against other floats. It does not
	// apply to the submenu panes.
	FloatZIndex int
	// Padding insets the bar. Unset takes the theme default.
	Padding Padding
	// PaddingMenuItem insets each item. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	PaddingMenuItem Padding
	// PaddingSubmenu insets submenu panes. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	PaddingSubmenu Padding
	// PaddingSubtitle insets subtitle items. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	PaddingSubtitle Padding
	// SizeBorder is the border width of the bar and the submenu panes.
	// Unset takes the theme default.
	SizeBorder Border
	// WidthSubmenuMin/Max bound submenu panes. Unset takes the
	// theme defaults.
	// exportaudit:keep — caller-facing config (issue #372)
	WidthSubmenuMin Opt[float32]
	// exportaudit:keep — caller-facing config (issue #372)
	WidthSubmenuMax Opt[float32]
	// Radius is not read. Use RadiusBorder for the bar and
	// RadiusSubmenu for the panes.
	Radius Radius
	// RadiusBorder rounds the bar frame. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	RadiusBorder Radius
	// RadiusSubmenu rounds submenu panes. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	RadiusSubmenu Radius
	// RadiusMenuItem rounds each item. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	RadiusMenuItem Radius
	// Spacing is the gap between the top-level items.
	Spacing Spacing
	// SpacingSubmenu gaps submenu items. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	SpacingSubmenu Spacing
	// FloatOffsetX and FloatOffsetY move a Float bar from its anchor.
	FloatOffsetX float32
	FloatOffsetY float32
	// Color sets the bar's resting fill. See Colors.
	Color Color
	// ColorSelect is the fill of the selected (hovered or keyboard)
	// item. Unset takes the theme's.
	ColorSelect Color
	// ColorTextOnSelect is the text color drawn over the selected
	// item's fill. Unset takes the theme's.
	// exportaudit:keep — caller-facing config (issue #372)
	ColorTextOnSelect Color
	// Colors sets the per-state colors. Color above sets only the resting
	// fill and wins over Base. Hover/Click/Focus use Colors.Base, else the theme.
	Colors ColorSet
	// Sizing is the bar's size. Unset is FillFit (full width, one row
	// high) in flow, or FitFit when Float is true.
	Sizing Sizing
	// FloatAnchor and FloatTieOff place a Float bar: the point of the
	// parent it attaches to, and the point of the bar that sits there.
	FloatAnchor FloatAttach
	FloatTieOff FloatAttach
	// Disabled stops the bar from taking input.
	Disabled bool
	// Invisible drops the bar: it takes no space and draws nothing.
	Invisible bool
	// Float lifts the bar out of the layout flow, to draw above its
	// siblings. Submenu panes always float, whatever this says.
	Float bool
	// FloatAutoFlip mirrors the float to the opposite side when it
	// would cross the window edge.
	// exportaudit:keep — caller-facing config (issue #372)
	FloatAutoFlip bool

	// Sound overrides the theme's click cue for this instance.
	// SoundNone (the zero value) takes the theme's cue for that role,
	// which is itself silent unless the app opted in (issue #446).
	// exportaudit:keep — caller-facing config (issue #467)
	Sound SoundCue

	// SoundDisabled suppresses every item's sound regardless of the theme
	// and of Sound above.
	// exportaudit:keep — caller-facing config (issue #467)
	SoundDisabled bool

	// onEscape replaces the default Escape, which clears focus. A popup
	// that another widget owns closes itself and hands focus back.
	onEscape func(*Window)
	// escapeOff makes the menu ignore Escape: it neither clears focus nor
	// resets the selection, and the key goes on unhandled. Set by
	// MenuButton for EscapeDisabled.
	escapeOff bool
}

// Menubar creates a horizontal menubar with keyboard
// navigation.
//
// The build is deferred to layout generation, like [ContextMenu]. It is
// load-bearing rather than a style choice: menubarBuild resolves cfg.ID
// with [Window.EffID] and keys the selection, the focus check and the
// AmendLayout closure on the result, and the generation-time ID scope
// is only live while the framework descends the View tree. Building
// here would leave those keys as the bare leaf while the bar's own
// shape resolved under the panel it sits in. See issue #528.
func Menubar(_ *Window, cfg MenubarCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go.
	if cfg.ID == "" {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("menubar")
			return Menubar(vw, autoCfg)
		})
	}
	// Eager, so a duplicate item ID fails at the call site rather than
	// a frame later. An ID-less call reaches here a frame step later,
	// from the generated-leaf branch above.
	checkForDuplicateMenuIDs(cfg.Items)
	return ViewFunc(func(vw *Window) View {
		return menubarBuild(vw, cfg)
	})
}

// menubarBuild assembles the bar under the ID scope of the panel it
// sits in.
func menubarBuild(w *Window, cfg MenubarCfg) View {
	applyMenubarDefaults(&cfg)

	// One resolved identity for every key below; see (*Window).EffID.
	cfg.ID = w.EffID(cfg.ID)

	menuFocusSelection(w, cfg.ID, cfg.Items)

	return Row(ContainerCfg{
		ID:            cfg.ID,
		Focusable:     true,
		Color:         cfg.Colors.Base,
		ColorBorder:   cfg.Colors.Border,
		SizeBorder:    cfg.SizeBorder,
		Radius:        cfg.RadiusBorder,
		Spacing:       cfg.Spacing,
		Padding:       cfg.Padding,
		Sizing:        cfg.Sizing,
		Float:         cfg.Float,
		FloatAutoFlip: cfg.FloatAutoFlip,
		FloatAnchor:   cfg.FloatAnchor,
		FloatTieOff:   cfg.FloatTieOff,
		FloatOffsetX:  cfg.FloatOffsetX,
		FloatOffsetY:  cfg.FloatOffsetY,
		FloatZIndex:   cfg.FloatZIndex,
		Disabled:      cfg.Disabled,
		Invisible:     cfg.Invisible,
		A11YRole:      AccessRoleMenuBar,
		OnKeyDown:     makeMenubarOnKeyDown(cfg),
		AmendLayout:   makeMenuAmendLayout(cfg.ID),
		Content:       menuBuild(cfg, 0, cfg.Items, w),
	})
}

func applyMenubarDefaults(cfg *MenubarCfg) {
	d := &defaultMenubarStyle
	cfg.Colors = cfg.Colors.resolved(cfg.Color, d.Colors)
	if !cfg.ColorSelect.IsSet() {
		cfg.ColorSelect = d.ColorSelect
	}
	if !cfg.ColorTextOnSelect.IsSet() {
		cfg.ColorTextOnSelect = d.ColorTextOnSelect
	}
	if cfg.TextStyle == (TextStyle{}) {
		cfg.TextStyle = d.TextStyle
	}
	if cfg.TextStyleSubtitle == (TextStyle{}) {
		cfg.TextStyleSubtitle = d.textStyleSubtitle
	}
	defaultSizing := FillFit
	if cfg.Float {
		defaultSizing = FitFit
	}
	cfg.Sizing = cfg.Sizing.Or(defaultSizing)
	// The bar frame, submenu panes and border width read the theme too.
	// Before #1445 these fields were never filled, so a themed radius
	// did nothing and a pane took the container's radius.
	if !cfg.SizeBorder.IsSet() {
		cfg.SizeBorder = BorderPx(d.SizeBorder)
	}
	if !cfg.RadiusBorder.IsSet() {
		cfg.RadiusBorder = RadiusPx(d.radiusBorder)
	}
	if !cfg.RadiusSubmenu.IsSet() {
		cfg.RadiusSubmenu = RadiusPx(d.radiusSubmenu)
	}
	if !cfg.Padding.IsSet() {
		cfg.Padding = d.Padding
	}
	if !cfg.PaddingMenuItem.IsSet() {
		cfg.PaddingMenuItem = d.paddingMenuItem
	}
	if !cfg.PaddingSubmenu.IsSet() {
		cfg.PaddingSubmenu = d.paddingSubmenu
	}
	if !cfg.PaddingSubtitle.IsSet() {
		cfg.PaddingSubtitle = d.paddingSubtitle
	}
	if !cfg.SpacingSubmenu.IsSet() {
		cfg.SpacingSubmenu = SpacingPx(d.spacingSubmenu)
	}
	if cfg.Action == nil {
		cfg.Action = func(_ string, ctx EventCtx) {
			ctx.Consume()
		}
	}
}

// MenuIDMap maps menu item IDs to directional nav nodes.
type menuIDMap map[string]menuIDNode

// MenuIDNode stores directional navigation targets.
type menuIDNode struct {
	Left  string
	Right string
	up    string
	down  string
}

func makeMenubarOnKeyDown(cfg MenubarCfg) func(EventCtx) {
	return func(ctx EventCtx) {
		menuOnKeyDown(cfg, menuMapper, ctx.Event, ctx.Window)
	}
}

// menuMapperVertical builds a directional navigation graph
// for a vertical standalone menu (context menu). Top-level
// items use Up/Down for siblings, Right to enter submenus.
func menuMapperVertical(items []MenuItemCfg) menuIDMap {
	m := make(menuIDMap)
	selectables := make([]MenuItemCfg, 0, len(items))
	for _, item := range items {
		if selectableMenuItem(item) {
			selectables = append(selectables, item)
		}
	}
	if len(selectables) == 0 {
		return m
	}

	for i, item := range selectables {
		node := menuIDNode{
			up:    menuItemUp(i, selectables),
			down:  menuItemDown(i, selectables),
			Right: menuItemRight(item, ""),
		}
		m[item.ID] = node

		if len(item.Submenu) > 0 {
			submenuMapper(item.Submenu, item.ID,
				node, "", m)
		}
	}
	return m
}

// menuMapper builds a directional navigation graph for all
// menu items.
func menuMapper(items []MenuItemCfg) menuIDMap {
	m := make(menuIDMap)
	selectables := make([]MenuItemCfg, 0, len(items))
	for _, item := range items {
		if selectableMenuItem(item) {
			selectables = append(selectables, item)
		}
	}
	if len(selectables) == 0 {
		return m
	}

	for i, item := range selectables {
		leftIdx := (i - 1 + len(selectables)) % len(selectables)
		rightIdx := (i + 1) % len(selectables)

		node := menuIDNode{
			Left:  selectables[leftIdx].ID,
			Right: selectables[rightIdx].ID,
			up:    item.ID,
			down:  item.ID,
		}

		// Down goes to first submenu child.
		if len(item.Submenu) > 0 {
			if first, ok := firstSelectable(item.Submenu); ok {
				node.down = first.ID
			}
		}

		m[item.ID] = node

		// Build submenu mappings.
		if len(item.Submenu) > 0 {
			rightID := selectables[rightIdx].ID
			submenuMapper(item.Submenu, item.ID,
				node, rightID, m)
		}
	}
	return m
}

// submenuMapper recursively builds navigation for submenu
// items.
func submenuMapper(items []MenuItemCfg, parentID string,
	rootNode menuIDNode, rootRight string,
	m menuIDMap) {

	selectables := make([]MenuItemCfg, 0, len(items))
	for _, item := range items {
		if selectableMenuItem(item) {
			selectables = append(selectables, item)
		}
	}
	if len(selectables) == 0 {
		return
	}

	for i, item := range selectables {
		node := menuIDNode{
			Left:  parentID,
			Right: menuItemRight(item, rootRight),
			up:    menuItemUp(i, selectables),
			down:  menuItemDown(i, selectables),
		}
		m[item.ID] = node

		if len(item.Submenu) > 0 {
			submenuMapper(item.Submenu, item.ID,
				rootNode, rootRight, m)
		}
	}
}

// isSelectableMenuID returns true if the ID is neither a
// separator nor subtitle sentinel.
// selectableMenuItem reports whether the keyboard may stop on an item.
func selectableMenuItem(item MenuItemCfg) bool {
	return !item.Disabled && isSelectableMenuID(item.ID)
}

func isSelectableMenuID(id string) bool {
	return id != menuSeparatorID && id != menuSubtitleID
}

func nextSelectable(idx int, items []MenuItemCfg) (MenuItemCfg, bool) {
	for i := idx + 1; i < len(items); i++ {
		if selectableMenuItem(items[i]) {
			return items[i], true
		}
	}
	return MenuItemCfg{}, false
}

func previousSelectable(idx int, items []MenuItemCfg) (MenuItemCfg, bool) {
	for i := idx - 1; i >= 0; i-- {
		if selectableMenuItem(items[i]) {
			return items[i], true
		}
	}
	return MenuItemCfg{}, false
}

func firstSelectable(items []MenuItemCfg) (MenuItemCfg, bool) {
	for _, item := range items {
		if selectableMenuItem(item) {
			return item, true
		}
	}
	return MenuItemCfg{}, false
}

func lastSelectable(items []MenuItemCfg) (MenuItemCfg, bool) {
	for _, item := range slices.Backward(items) {
		if selectableMenuItem(item) {
			return item, true
		}
	}
	return MenuItemCfg{}, false
}

// menuItemRight returns the right-nav target: first submenu
// child if present, else idRight (root-level right sibling).
func menuItemRight(item MenuItemCfg, idRight string) string {
	if len(item.Submenu) > 0 {
		if first, ok := firstSelectable(item.Submenu); ok {
			return first.ID
		}
	}
	return idRight
}

// menuItemUp returns the up-nav target: previous selectable
// sibling or wrap to last.
func menuItemUp(idx int, items []MenuItemCfg) string {
	if prev, ok := previousSelectable(idx, items); ok {
		return prev.ID
	}
	if last, ok := lastSelectable(items); ok {
		return last.ID
	}
	return items[idx].ID
}

// menuItemDown returns the down-nav target: next selectable
// sibling or wrap to first.
func menuItemDown(idx int, items []MenuItemCfg) string {
	if next, ok := nextSelectable(idx, items); ok {
		return next.ID
	}
	if first, ok := firstSelectable(items); ok {
		return first.ID
	}
	return items[idx].ID
}
