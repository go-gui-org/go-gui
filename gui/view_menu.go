package gui

import (
	"fmt"
	"slices"
)

// Menu creates a standalone columnar menu (used by
// OverflowPanel and context menus). Supports keyboard
// navigation: Up/Down to move, Enter/Space to select,
// Escape to close, Right/Left for submenus.
func menu(w *Window, cfg MenubarCfg) View {
	// A standalone menu is a popup pane, so its frame takes the pane
	// radius, not the bar radius applyMenubarDefaults would fill.
	if !cfg.RadiusBorder.IsSet() {
		cfg.RadiusBorder = RadiusPx(defaultMenubarStyle.radiusSubmenu)
	}
	applyMenubarDefaults(&cfg)
	RequireID("Menu", cfg.ID)
	checkForDuplicateMenuIDs(cfg.Items)

	// One resolved identity for every key below; see (*Window).EffID.
	cfg.ID = w.EffID(cfg.ID)

	menuFocusSelection(w, cfg.ID, cfg.Items)

	var shadow *BoxShadow
	if cfg.Float {
		shadow = defaultMenubarStyle.Shadow
	}

	return Column(ContainerCfg{
		ID:            cfg.ID,
		A11YRole:      AccessRoleMenu,
		Shadow:        shadow,
		Color:         cfg.Colors.Base,
		ColorBorder:   cfg.Colors.Border,
		SizeBorder:    cfg.SizeBorder,
		Radius:        cfg.RadiusBorder,
		MinWidth:      cfg.WidthSubmenuMin.Get(defaultMenubarStyle.widthSubmenuMin),
		MaxWidth:      cfg.WidthSubmenuMax.Get(defaultMenubarStyle.widthSubmenuMax),
		Spacing:       SpacingPx(cfg.SpacingSubmenu.Or(defaultMenubarStyle.spacingSubmenu)),
		Padding:       cfg.PaddingSubmenu,
		Float:         cfg.Float,
		FloatZIndex:   cfg.FloatZIndex,
		FloatAutoFlip: cfg.FloatAutoFlip,
		FloatAnchor:   cfg.FloatAnchor,
		FloatTieOff:   cfg.FloatTieOff,
		FloatOffsetX:  cfg.FloatOffsetX,
		FloatOffsetY:  cfg.FloatOffsetY,
		Focusable:     true,
		// The panel owns the pointer over it; see popupPanelOnHover.
		hoverStatic: true,
		OnHover:     popupPanelOnHover,
		OnKeyDown:   makeMenuOnKeyDown(cfg),
		AmendLayout: makeMenuAmendLayout(cfg.ID),
		Content:     menuBuild(cfg, 1, cfg.Items, w),
	})
}

// popupPanelOnHover is the hover handler of a popup panel: a menu, a popover, a
// dropdown or a calendar. It does nothing, and that is its job: layoutHover stops
// only at a shape that handles OnHover, and a disabled item, a separator or the
// panel's padding handles none. Without it the pointer over an open popup also
// hovered the widgets under it. A package func, so the panel allocates no closure
// for it. Set it together with hoverStatic, so a move inside the panel asks for
// no rebuild.
func popupPanelOnHover(EventCtx) {}

// makeMenuOnKeyDown returns the keyboard handler for a
// standalone vertical menu.
func makeMenuOnKeyDown(cfg MenubarCfg) func(EventCtx) {
	return func(ctx EventCtx) {
		menuOnKeyDown(cfg, menuMapperVertical, ctx.Event, ctx.Window)
	}
}

// menuOnKeyDown is the shared keyboard handler for both
// standalone menus and menubars. The mapper function builds
// the directional navigation graph for arrow-key movement.
func menuOnKeyDown(cfg MenubarCfg,
	mapper func([]MenuItemCfg) menuIDMap,
	e *Event, w *Window) {

	sm := StateMap[string, string](w, nsMenu, capModerate)
	// The items as menuBuild draws them: an item whose command cannot run
	// now is disabled, so the keyboard neither stops on it nor runs it.
	items := menuItemsResolved(w, cfg.Items)

	switch e.KeyCode {
	case KeyEscape:
		if cfg.escapeOff {
			return
		}
		if cfg.onEscape != nil {
			cfg.onEscape(w)
		} else {
			w.ClearFocus()
		}
		sm.Delete(cfg.ID)
		e.IsHandled = true

	case KeySpace, KeyEnter:
		// Default empty string: absent means no selection; checked
		// immediately below.
		sel := sm.GetOr(cfg.ID, "")
		if sel == "" {
			return
		}
		item, found := findEnabledMenuItem(items, sel)
		if !found {
			return
		}
		// Keyboard activation reaches the item's Action directly,
		// with a nil Layout, so dispatch never sees it and the item's
		// own click cue cannot fire. The cue leads the callbacks and
		// ignores consumption, matching the mouse path (issue #468).
		// One press picks once. A KeepOpen item outlives its pick, so a held
		// key would flip its tick on every repeat, and the pointer can move
		// the highlight to another item while the key is down.
		if e.KeyRepeat {
			e.IsHandled = true
			return
		}
		playSoundCue(resolveSoundCue(guiTheme.Sounds.Click,
			cfg.Sound, cfg.SoundDisabled), w)
		focusBeforeAction := w.FocusID()
		// menuBuild gives a command item its Execute as the Action. The
		// keyboard path reads the cfg items, so it resolves it here too.
		if item.Action == nil && item.CommandID != "" {
			if cmd, ok := w.CommandByID(item.CommandID); ok &&
				cmd.Execute != nil && w.commandCanExecute(item.CommandID) {
				cmd.Execute(e, w)
			}
		}
		if item.Action != nil {
			item.Action(&item, EventCtx{nil, e, w})
		}
		if cfg.Action != nil {
			cfg.Action(sel, EventCtx{nil, e, w})
		}
		// Same rule as the mouse path (menuItemClick): an action that
		// moved focus, such as the Input menu giving it back to its
		// field, keeps that focus.
		moved := w.FocusID() != focusBeforeAction
		if !menuItemStaysOpen(item) || moved {
			if !moved {
				w.ClearFocus()
			}
			sm.Delete(cfg.ID)
		}
		e.IsHandled = true

	case KeyLeft, KeyRight, KeyUp, KeyDown:
		// Default empty string: absent means no selection; checked
		// immediately below.
		sel := sm.GetOr(cfg.ID, "")
		if sel == "" {
			return
		}
		idMap := mapper(items)
		node, ok := idMap[sel]
		if !ok {
			// The selected item became disabled or went away since the
			// last frame. Move to the first item the keyboard may stop on,
			// so the arrows do not stay dead.
			if first, okFirst := firstSelectable(items); okFirst {
				sm.Set(cfg.ID, first.ID)
				w.viewState.menuKeyNav = true
			}
			e.IsHandled = true
			return
		}
		var target string
		switch e.KeyCode {
		case KeyLeft:
			target = node.Left
		case KeyRight:
			target = node.Right
		case KeyUp:
			target = node.up
		case KeyDown:
			target = node.down
		}
		if target != "" && target != sel {
			sm.Set(cfg.ID, target)
			w.viewState.menuKeyNav = true
		} else {
			// No neighbour that way: the edge of the menu. Movement
			// itself stays silent (issue #468).
			playSoundCue(resolveSoundCue(guiTheme.Sounds.Error,
				SoundNone, cfg.SoundDisabled), w)
		}
		e.IsHandled = true
	}
}

// menuBuild recursively builds menu item views.
func menuBuild(cfg MenubarCfg, level int, items []MenuItemCfg, w *Window) []View {
	sizing := FillFit
	if level == 0 {
		sizing = FitFit
	}

	selectedID := StateReadOr(
		w, nsMenu, cfg.ID, "")

	// A submenu with a Check item gives every item a gutter for the mark.
	gutter := false
	if level > 0 {
		for i := range items {
			if items[i].Check != MenuCheckNone {
				gutter = true
				break
			}
		}
	}

	// A submenu's items share one icon column, as wide as its widest icon.
	// Bar items sit side by side, so the bar has none.
	var iconWidth float32
	if level > 0 {
		iconWidth = menuIconColumn(cfg.TextStyle, items, w)
	}

	views := make([]View, 0, len(items))
	for _, item := range items {
		// Determine padding.
		pad := item.Padding
		if !pad.IsSet() {
			if item.CustomView != nil {
				pad = NoPadding
			} else if item.ID == menuSubtitleID {
				pad = cfg.PaddingSubtitle
			} else {
				pad = cfg.PaddingMenuItem
			}
		}

		// Determine text style.
		ts := cfg.TextStyle
		if item.ID == menuSubtitleID {
			ts = cfg.TextStyleSubtitle
		}

		// Build the configured item.
		configured := item
		configured.colorSelect = cfg.ColorSelect
		configured.colorTextOnSelect = cfg.ColorTextOnSelect
		configured.Padding = pad
		configured.selected = (selectedID == item.ID)
		configured.sizing = sizing
		configured.radius = cfg.RadiusMenuItem.Or(defaultMenubarStyle.radiusMenuItem)
		configured.spacing = cfg.SpacingSubmenu.Or(defaultMenubarStyle.spacingSubmenu)
		configured.level = level
		configured.checkGutter = gutter
		configured.checkGutterStyle = cfg.TextStyle
		configured.textStyle = ts
		configured.iconWidth = iconWidth

		// Resolve CommandID from registered commands.
		if configured.CommandID != "" {
			if cmd, ok := w.CommandByID(configured.CommandID); ok {
				if configured.Text == "" {
					configured.Text = cmd.Label
				}
				configured.shortcutText = cmd.Shortcut.String()
				if cmd.CanExecute != nil && !cmd.CanExecute(w) {
					configured.Disabled = true
				}
				if configured.Action == nil {
					cmdExec := cmd.Execute
					cID := configured.CommandID
					configured.Action = func(_ *MenuItemCfg, ctx EventCtx) {
						if ctx.Window.commandCanExecute(cID) && cmdExec != nil {
							cmdExec(ctx.Event, ctx.Window)
						}
					}
				}
			}
		}

		// Attach submenu as child of menu item so float
		// positioning is relative to the item, not the bar.
		if len(item.Submenu) > 0 &&
			(selectedID == item.ID ||
				isMenuIDInTree(item.Submenu, selectedID)) {

			anchor := FloatTopRight
			tieOff := FloatTopLeft
			if level == 0 {
				anchor = FloatBottomLeft
				tieOff = FloatTopLeft
			}

			subViews := menuBuild(cfg, level+1,
				item.Submenu, w)

			submenu := Column(ContainerCfg{
				Shadow:        defaultMenubarStyle.Shadow,
				Color:         cfg.Colors.Base,
				ColorBorder:   cfg.Colors.Border,
				SizeBorder:    cfg.SizeBorder,
				Radius:        cfg.RadiusSubmenu,
				MinWidth:      cfg.WidthSubmenuMin.Get(defaultMenubarStyle.widthSubmenuMin),
				MaxWidth:      cfg.WidthSubmenuMax.Get(defaultMenubarStyle.widthSubmenuMax),
				Spacing:       SpacingPx(cfg.SpacingSubmenu.Or(defaultMenubarStyle.spacingSubmenu)),
				Padding:       cfg.PaddingSubmenu,
				Float:         true,
				FloatAutoFlip: true,
				FloatAnchor:   anchor,
				FloatTieOff:   tieOff,
				hoverStatic:   true,
				OnHover:       popupPanelOnHover,
				Content:       subViews,
			})
			views = append(views, menuItem(cfg, configured, submenu))
		} else {
			views = append(views, menuItem(cfg, configured))
		}
	}
	return views
}

// menuIconColumn returns the width of the widest item icon, or 0 when no item
// has one. An item with a CustomView draws no icon, so it is not measured.
func menuIconColumn(base TextStyle, items []MenuItemCfg, w *Window) float32 {
	iconBase := textIconStyle(base)
	var widest float32
	for i := range items {
		if items[i].CustomView != nil || !items[i].hasIcon() {
			continue
		}
		widest = max(widest, iconSlotWidth(items[i].Icon, iconBase, w))
	}
	return widest
}

// makeMenuAmendLayout clears menu selection when the widget
// loses focus.
func makeMenuAmendLayout(focusID string) func(EventCtx) {
	return func(ctx EventCtx) {
		if !ctx.Window.IsFocus(focusID) {
			// StateMapRead returns nil if map not yet created.
			sm := StateMapRead[string, string](ctx.Window, nsMenu)
			if sm != nil {
				sm.Delete(focusID)
			}
		}
	}
}

// menuItemsResolved returns items with each item whose registered command
// cannot run now marked disabled: the rule menuBuild draws with. It returns
// items itself, with no allocation, when no item changes.
func menuItemsResolved(w *Window, items []MenuItemCfg) []MenuItemCfg {
	var out []MenuItemCfg
	for i := range items {
		item := items[i]
		changed := false
		if !item.Disabled && item.CommandID != "" {
			if cmd, ok := w.CommandByID(item.CommandID); ok && !cmd.canExecute(w) {
				item.Disabled = true
				changed = true
			}
		}
		if len(item.Submenu) > 0 {
			sub := menuItemsResolved(w, item.Submenu)
			// A new slice means an item in the submenu changed.
			if &sub[0] != &item.Submenu[0] {
				item.Submenu = sub
				changed = true
			}
		}
		if changed && out == nil {
			// Items before i are unchanged, so the copy holds them.
			out = slices.Clone(items)
		}
		if out != nil {
			out[i] = item
		}
	}
	if out == nil {
		return items
	}
	return out
}

// menuFocusSelection gives a focused menu a selection the keyboard may
// stop on. It selects the first such item when there is no selection, or
// when the selected item became disabled or went away.
func menuFocusSelection(w *Window, id string, cfgItems []MenuItemCfg) {
	if !w.IsFocus(id) {
		return
	}
	sel := StateReadOr(w, nsMenu, id, "")
	items := menuItemsResolved(w, cfgItems)
	if sel != "" {
		if item, ok := findEnabledMenuItem(items, sel); ok && selectableMenuItem(item) {
			return
		}
	}
	sm := StateMap[string, string](w, nsMenu, capModerate)
	if first, ok := firstSelectable(items); ok {
		sm.Set(id, first.ID)
	} else if sel != "" {
		sm.Delete(id)
	}
}

// findMenuItemCfg recursively searches for a menu item by ID.
func findMenuItemCfg(items []MenuItemCfg, id string) (MenuItemCfg, bool) {
	for _, item := range items {
		if item.ID == id {
			return item, true
		}
		if found, ok := findMenuItemCfg(item.Submenu, id); ok {
			return found, true
		}
	}
	return MenuItemCfg{}, false
}

// findEnabledMenuItem is findMenuItemCfg for the keyboard: it finds only an item that
// can be used now. A disabled item disables its whole submenu, as layoutDisables does
// for the drawn tree, so the search does not enter it.
func findEnabledMenuItem(items []MenuItemCfg, id string) (MenuItemCfg, bool) {
	for _, item := range items {
		if item.Disabled {
			continue
		}
		if item.ID == id {
			return item, true
		}
		if found, ok := findEnabledMenuItem(item.Submenu, id); ok {
			return found, true
		}
	}
	return MenuItemCfg{}, false
}

// checkForDuplicateMenuIDs panics if duplicate IDs exist
// (ignoring sentinel IDs).
func checkForDuplicateMenuIDs(items []MenuItemCfg) {
	seen := make(map[string]bool)
	if dup, ok := checkMenuIDs(items, seen); ok {
		panic(fmt.Sprintf("gui: duplicate menu item ID %q", dup))
	}
}

func checkMenuIDs(items []MenuItemCfg, seen map[string]bool) (string, bool) {
	for _, item := range items {
		if item.ID == menuSeparatorID || item.ID == menuSubtitleID {
			continue
		}
		if seen[item.ID] {
			return item.ID, true
		}
		seen[item.ID] = true
		if dup, ok := checkMenuIDs(item.Submenu, seen); ok {
			return dup, true
		}
	}
	return "", false
}

// isMenuIDInTree checks if an ID exists in a submenu tree.
func isMenuIDInTree(submenu []MenuItemCfg, id string) bool {
	for _, item := range submenu {
		if item.ID == id {
			return true
		}
		if isMenuIDInTree(item.Submenu, id) {
			return true
		}
	}
	return false
}
