package gui

// contextMenuState is the internal state for a ContextMenu widget.
type contextMenuState struct {
	Open bool
	X    float32
	Y    float32
}

// ContextMenuCfg configures a ContextMenu widget.
type ContextMenuCfg struct {
	// TextStyle styles the item labels. Zero takes the theme default.
	TextStyle TextStyle
	// TextStyleSubtitle styles subtitle items. Zero takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	TextStyleSubtitle TextStyle
	// Action runs with the ID of the item the user chose, after the
	// item's own Action. The menu has closed by then. An item that opens
	// a submenu also calls it, and an item with MenuItemCfg.KeepOpen does
	// too: the menu then stays open and keeps the focus. The EventCtx has
	// no Layout.
	Action func(string, EventCtx)

	// OnAnyClick runs on a press of any mouse button on the wrapped
	// content, before the menu logic. If it consumes the event
	// (ctx.Consume), the menu does not open and stays as it is. Without
	// it, a right press opens the menu at the pointer and any other
	// press closes it. The MouseX and MouseY of its event are relative to
	// the wrapper.
	OnAnyClick func(EventCtx)

	ID string `gui:"auto"`
	// Items are the menu items. Item IDs must be unique across the whole
	// tree, submenus included, or ContextMenu panics. See MenuItemCfg.
	Items []MenuItemCfg

	// Content is what the menu is attached to. It is drawn in a Column
	// that has Sizing, Width, Height, HAlign, VAlign and Padding below.
	Content []View

	// FloatZIndex orders the open menu against other floats.
	FloatZIndex int

	// Padding insets Content inside the wrapper. It does not pad the
	// menu: see PaddingMenuItem and PaddingSubmenu.
	Padding Padding

	// PaddingMenuItem insets each item. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	PaddingMenuItem Padding
	// PaddingSubmenu insets submenu panes. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	PaddingSubmenu Padding
	// SizeBorder is the border width of the menu and its submenus. Unset
	// takes the theme default.
	SizeBorder Border
	// Radius rounds the menu and its submenus. Unset takes the theme
	// default.
	Radius Radius
	// RadiusMenuItem rounds each item. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	RadiusMenuItem Radius
	// SpacingSubmenu gaps submenu items. Unset takes the theme
	// default.
	// exportaudit:keep — caller-facing config (issue #372)
	SpacingSubmenu Spacing
	// WidthSubmenuMin/Max bound submenu panes. Unset takes the
	// theme defaults.
	// exportaudit:keep — caller-facing config (issue #372)
	WidthSubmenuMin Opt[float32]
	// exportaudit:keep — caller-facing config (issue #372)
	WidthSubmenuMax Opt[float32]

	// Width and Height fix the size of the wrapper, not of the menu.
	Width  float32
	Height float32

	// Menu styling — optional, defaults from theme.

	// Color is the menu's resting fill. See Colors.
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

	// Container passthrough (outer wrapper).

	// Sizing is the size mode of the wrapper.
	Sizing Sizing
	HAlign HorizontalAlign // ergonomics-audit:opt-plain — zero (HAlignStart) is the natural default; no distinct unset behavior
	VAlign VerticalAlign   // ergonomics-audit:opt-plain — zero (VAlignTop) is the natural default; no distinct unset behavior
}

// ContextMenu creates a container that opens a floating menu
// on right-click at the cursor position.
//
// The build is deferred to layout generation. It is load-bearing rather
// than a style choice: contextMenuBuild resolves cfg.ID with
// [Window.EffID] and keys the open state, the saved focus and the
// popup's own ID on the result, and the generation-time ID scope is
// only live while the framework descends the View tree. Building here
// would resolve against the enclosing scope, so a context menu inside
// an ID-bearing panel would key its state on the bare leaf. See issue
// #520.
func ContextMenu(w *Window, cfg ContextMenuCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go.
	if cfg.ID == "" {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("contextmenu")
			return ContextMenu(vw, autoCfg)
		})
	}
	// Eager, so a duplicate item ID fails at the call site rather than
	// a frame later. An ID-less call reaches here a frame step later,
	// from the generated-leaf branch above.
	checkForDuplicateMenuIDs(cfg.Items)
	return ViewFunc(func(vw *Window) View {
		return contextMenuBuild(vw, cfg)
	})
}

// contextMenuBuild assembles the menu under the ID scope of the panel
// it sits in.
func contextMenuBuild(w *Window, cfg ContextMenuCfg) View {
	applyContextMenuDefaults(&cfg)

	// One resolved identity for every key below; see (*Window).EffID.
	cfg.ID = w.EffID(cfg.ID)

	st := StateReadOr(
		w, nsContextMenu, cfg.ID, contextMenuState{})

	content := cfg.Content
	if st.Open && w.IsFocus(ScopeID(cfg.ID, "popup")) {
		content = make([]View, len(cfg.Content)+1)
		copy(content, cfg.Content)
		content[len(cfg.Content)] = contextMenuPopup(w, cfg, st.X, st.Y)
	}

	focusID := ScopeID(cfg.ID, "popup")
	return Column(ContainerCfg{
		ID:      cfg.ID,
		Sizing:  cfg.Sizing,
		Width:   cfg.Width,
		Height:  cfg.Height,
		HAlign:  cfg.HAlign,
		VAlign:  cfg.VAlign,
		Padding: cfg.Padding,
		OnAnyClick: func(ctx EventCtx) {
			if cfg.OnAnyClick != nil {
				cfg.OnAnyClick(ctx)
				if ctx.Event.IsHandled {
					return
				}
			}
			if ctx.Event.MouseButton == MouseRight {
				// Save current focus in a namespace dismissPopups doesn't clear.
				// Skip the save if the context menu already owns focus (repeated
				// right-click) so we don't overwrite the original caller's focus.
				fs := StateMap[string, string](ctx.Window, nsContextMenuFocus, capFew)
				if ctx.Window.FocusID() != focusID {
					fs.Set(cfg.ID, ctx.Window.FocusID())
				}
				sm := StateMap[string, contextMenuState](
					ctx.Window, nsContextMenu, capFew)
				sm.Set(cfg.ID, contextMenuState{
					Open: true,
					X:    ctx.Event.MouseX,
					Y:    ctx.Event.MouseY,
				})
				ctx.Window.SetFocus(focusID)
			} else {
				sm := StateMap[string, contextMenuState](
					ctx.Window, nsContextMenu, capFew)
				sm.Set(cfg.ID, contextMenuState{})
			}
			ctx.Consume()
		},
		AmendLayout: func(ctx EventCtx) {
			if !ctx.Window.IsFocus(focusID) {
				sm := StateMapRead[string, contextMenuState](
					ctx.Window, nsContextMenu)
				if sm != nil {
					sm.Delete(cfg.ID)
				}
				fs := StateMapRead[string, string](
					ctx.Window, nsContextMenuFocus)
				if fs != nil {
					if prev, ok := fs.Get(cfg.ID); ok && prev != "" {
						ctx.Window.setFocusLocked(prev)
					}
					fs.Delete(cfg.ID)
				}
			}
		},
		Content: content,
	})
}

// contextMenuPopup builds the floating menu popup.
func contextMenuPopup(w *Window, cfg ContextMenuCfg, mx, my float32) View {
	action := func(id string, ctx EventCtx) {
		// The menu stays up, and keeps the focus.
		if item, ok := findMenuItemCfg(cfg.Items, id); ok &&
			menuItemStaysOpen(item) {
			before := ctx.Window.FocusID()
			if cfg.Action != nil {
				cfg.Action(id, EventCtx{nil, ctx.Event, ctx.Window})
			}
			// An action that moved the focus keeps it: forget the focus the
			// menu saved, or AmendLayout would take it back. So does a
			// ClearFocus in cfg.Action, which emptied a focus that was set.
			// One in the item's own Action gets the saved focus back, as on a
			// plain item.
			if f := ctx.Window.FocusID(); f != ScopeID(cfg.ID, "popup") &&
				(f != "" || before != "") {
				StateMap[string, string](
					ctx.Window, nsContextMenuFocus, capFew).Delete(cfg.ID)
			}
			return
		}
		// Restore focus saved before the menu opened. nsContextMenuFocus
		// survives dismissPopups (which only clears nsContextMenu/nsMenu).
		fs := StateMap[string, string](ctx.Window, nsContextMenuFocus, capFew)
		if prev, ok := fs.Get(cfg.ID); ok && prev != "" {
			ctx.Window.SetFocus(prev)
		}
		fs.Delete(cfg.ID)
		sm := StateMap[string, contextMenuState](
			ctx.Window, nsContextMenu, capFew)
		sm.Set(cfg.ID, contextMenuState{})
		if cfg.Action != nil {
			cfg.Action(id, EventCtx{nil, ctx.Event, ctx.Window})
		}
	}

	return floatAnchorBox(drawClip{X: mx, Y: my}, menu(w, MenubarCfg{
		ID:                ScopeID(cfg.ID, "popup"),
		Items:             cfg.Items,
		Action:            action,
		Colors:            cfg.Colors,
		ColorSelect:       cfg.ColorSelect,
		ColorTextOnSelect: cfg.ColorTextOnSelect,
		SizeBorder:        cfg.SizeBorder,
		RadiusBorder:      cfg.Radius,
		RadiusSubmenu:     cfg.Radius,
		RadiusMenuItem:    cfg.RadiusMenuItem,
		TextStyle:         cfg.TextStyle,
		TextStyleSubtitle: cfg.TextStyleSubtitle,
		PaddingMenuItem:   cfg.PaddingMenuItem,
		PaddingSubmenu:    cfg.PaddingSubmenu,
		SpacingSubmenu:    cfg.SpacingSubmenu,
		WidthSubmenuMin:   cfg.WidthSubmenuMin,
		WidthSubmenuMax:   cfg.WidthSubmenuMax,
		Float:             true,
		FloatAutoFlip:     true,
		FloatAnchor:       FloatTopLeft,
		FloatTieOff:       FloatTopLeft,
		FloatZIndex:       cfg.FloatZIndex,
	}))
}

// floatAnchorBox hangs popup from an invisible float box at r, in the
// parent's frame, so the popup's auto-flip turns around that box rather
// than around the whole parent. A popup offset from the parent's corner
// flips to the parent's far edge, treating its offset as a gap, and over
// a tall parent lands nowhere near the point it was opened at (#1193).
//
// A zero-size r is a point: a menu tied at FloatTopLeft with no offset
// opens below-right of it, above it with no room below, left of it with
// no room to the right. A sized r is a box to keep clear: the RTF
// tooltip sits above its word and flips to below it.
//
// The box is inert: it takes no pointer. Its layer can sit above
// another popup, such as an open menu over the hovered word, and would
// otherwise take that popup's presses.
func floatAnchorBox(r drawClip, popup View) View {
	return Column(ContainerCfg{
		inert:        true,
		Float:        true,
		FloatAnchor:  FloatTopLeft,
		FloatTieOff:  FloatTopLeft,
		FloatOffsetX: r.X,
		FloatOffsetY: r.Y,
		Sizing:       FixedFixed,
		Width:        r.Width,
		Height:       r.Height,
		Padding:      NoPadding,
		SizeBorder:   NoBorder,
		Spacing:      NoSpacing,
		Content:      []View{popup},
	})
}

// applyContextMenuDefaults fills zero-value styling fields
// from DefaultMenubarStyle.
func applyContextMenuDefaults(cfg *ContextMenuCfg) {
	d := &defaultMenubarStyle
	cfg.Colors = cfg.Colors.resolved(cfg.Color, d.Colors)
	if !cfg.ColorSelect.IsSet() {
		cfg.ColorSelect = d.ColorSelect
	}
	if !cfg.SizeBorder.IsSet() {
		cfg.SizeBorder = BorderPx(d.SizeBorder)
	}
	if !cfg.ColorTextOnSelect.IsSet() {
		cfg.ColorTextOnSelect = d.ColorTextOnSelect
	}
	if !cfg.Radius.IsSet() {
		cfg.Radius = RadiusPx(d.radiusSubmenu)
	}
	if !cfg.RadiusMenuItem.IsSet() {
		cfg.RadiusMenuItem = RadiusPx(d.radiusMenuItem)
	}
	if !cfg.SpacingSubmenu.IsSet() {
		cfg.SpacingSubmenu = SpacingPx(d.spacingSubmenu)
	}
	if cfg.TextStyle == (TextStyle{}) {
		cfg.TextStyle = d.TextStyle
	}
	if cfg.TextStyleSubtitle == (TextStyle{}) {
		cfg.TextStyleSubtitle = d.textStyleSubtitle
	}
	if !cfg.PaddingMenuItem.IsSet() {
		cfg.PaddingMenuItem = d.paddingMenuItem
	}
	if !cfg.PaddingSubmenu.IsSet() {
		cfg.PaddingSubmenu = d.paddingSubmenu
	}
}
