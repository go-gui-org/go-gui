package gui

// MenuButtonCfg configures a MenuButton: a button that opens a menu next
// to itself.
type MenuButtonCfg struct {
	A11YCfg
	OverlayCfg

	// ID names the menu button. MenuButtonShow, MenuButtonDismiss and
	// MenuButtonIsOpen take its effective ID (w.ResolveID), so set it when
	// code opens the menu. Empty takes a generated ID.
	ID string `gui:"auto"`

	// Label is the button's text. A disclosure arrow follows it.
	Label string
	// Icon draws before the label. With no Label it is an icon-only
	// button: set A11YLabel then.
	Icon IconCfg
	// Variant picks the button's look, as on ButtonCfg.
	Variant ButtonVariant
	// Disabled greys the button and stops it from opening the menu.
	Disabled bool

	// Items are the menu items. Item IDs must be unique across the whole
	// tree, submenus included, or MenuButton panics. See MenuItemCfg.
	Items []MenuItemCfg
	// Action runs with the ID of the item the user chose, after the
	// item's own Action. The menu has closed by then, and focus is back on
	// the button. An item that opens a submenu also calls it, and an item
	// with MenuItemCfg.KeepOpen does too: the menu then stays open and
	// keeps the focus. The EventCtx has no Layout.
	Action func(string, EventCtx)
}

// MenuButton is a button that opens a menu. A click, Enter, Space or the
// Down key opens it and moves focus into the menu with the first item
// selected. The arrow keys move, Enter or Space chooses, and a click on
// an item chooses it. Choosing closes the menu and returns focus to the
// button, unless the item sets KeepOpen. Escape closes it the same way. The menu also closes when focus leaves it
// (see Popover). OnDismiss tells which of the three closed it.
//
// The build is deferred to generation, as for Popover.
func MenuButton(w *Window, cfg MenuButtonCfg) View {
	// No ID: take a generated leaf at generation time; see id_auto.go.
	if cfg.ID == "" {
		autoCfg := cfg
		return ViewFunc(func(vw *Window) View {
			autoCfg.ID = vw.autoLeaf("menubutton")
			return MenuButton(vw, autoCfg)
		})
	}
	// A duplicate item ID panics when the menu first builds, in menu().
	// No eager check here: it would walk every item on every frame, open
	// or not.
	return ViewFunc(func(vw *Window) View {
		return menuButtonBuild(vw, cfg)
	})
}

// MenuButtonShow opens the menu with the given effective ID, moves focus
// into it and selects the first item. Safe to call when already open.
// Choosing an item or pressing Escape returns focus to the button, whoever
// had focus when this ran. A disabled button does not stay open: the next
// build closes the menu.
func MenuButtonShow(id string, w *Window) {
	// A selection left by an earlier visit would start the keyboard
	// mid-menu. The menu panel's own ID keys it.
	if sm := StateMapRead[string, string](w, nsMenu); sm != nil {
		sm.Delete(ScopeID(id, "popup"))
	}
	PopoverShow(id, w)
	// PopoverShow saved the focus of now. The menu belongs to the button,
	// so that is where a pick or Escape returns, also when code opened the
	// menu from another control.
	sm := StateMap[string, popoverState](w, nsPopover, capFew)
	if st, ok := sm.Get(id); ok {
		st.prevFocus = ScopeID(id, "button")
		sm.Set(id, st)
	}
}

// MenuButtonDismiss closes the menu with the given effective ID. Focus
// returns to where it was when the menu opened, but only if it is still
// inside the menu. OnDismiss does not run.
func MenuButtonDismiss(id string, w *Window) { PopoverDismiss(id, w) }

// MenuButtonIsOpen reports whether the menu with the given effective ID
// is open. See PopoverIsOpen for the one-pass limit.
func MenuButtonIsOpen(id string, w *Window) bool { return PopoverIsOpen(id, w) }

// menuButtonBuild assembles the button and, while open, the menu.
func menuButtonBuild(w *Window, cfg MenuButtonCfg) View {
	id := w.EffID(cfg.ID)
	popupID := ScopeID(id, "popup")
	st := StateReadOr(w, nsPopover, id, popoverState{})
	// Same drop of state left by a widget that left the tree as Popover.
	if popoverStale(st, w.lastViewPass()) {
		popoverClose(w, id, true)
		st = popoverState{}
	}
	// A button disabled while its menu is open closes it, so the menu
	// cannot take a pick from a disabled control.
	if cfg.Disabled && st.Open {
		popoverClose(w, id, true)
		st = popoverState{}
	}

	toggle := func(ctx EventCtx) {
		if PopoverIsOpen(id, ctx.Window) {
			PopoverDismiss(id, ctx.Window)
		} else {
			MenuButtonShow(id, ctx.Window)
		}
		ctx.Consume()
	}
	var state AccessState
	if st.Open {
		state |= AccessStateExpanded
	}
	content := make([]View, 0, 2)
	content = append(content, Button(ButtonCfg{
		ID:        ScopeID(id, "button"),
		A11YCfg:   cfg.A11YCfg,
		A11YState: state,
		Label:     cfg.Label,
		Icon:      cfg.Icon,
		Variant:   cfg.Variant,
		Disabled:  cfg.Disabled,
		Content:   []View{disclosureArrow(st.Open, TextStyle{})},
		OnClick:   toggle,
		onKeyDown: func(ctx EventCtx) {
			e := ctx.Event
			if e.KeyCode != KeyDown || e.Modifiers&modKeyboard != ModNone {
				return
			}
			if !PopoverIsOpen(id, ctx.Window) {
				MenuButtonShow(id, ctx.Window)
			}
			ctx.Consume()
		},
	}))
	if st.Open {
		// Refresh what the window-level paths read.
		st.escapeDisabled = cfg.EscapeDisabled
		st.outsideDisabled = cfg.OutsideDisabled
		st.popupID = popupID
		st.seen = w.viewPass
		st.onDismiss = cfg.OnDismiss
		StateMap[string, popoverState](w, nsPopover, capFew).Set(id, st)
		content = append(content, menuButtonPanel(w, cfg, id, popupID))
	}

	return Column(ContainerCfg{
		ID:         id,
		Sizing:     FitFit,
		Padding:    NoPadding,
		SizeBorder: NoBorder,
		Spacing:    NoSpacing,
		AmendLayout: func(ctx EventCtx) {
			popoverAmend(ctx.Window, id, popupID)
		},
		Content: content,
	})
}

// menuButtonPanel builds the floating menu. The menu panel is the
// focus target itself, so its ID is the popup ID the popover state
// watches.
func menuButtonPanel(w *Window, cfg MenuButtonCfg, id, popupID string) View {
	anchor, tieOff := cfg.Placement.floatPair()
	action := func(itemID string, ctx EventCtx) {
		// The menu stays up, so there is no dismissal to report.
		if item, ok := findMenuItemCfg(cfg.Items, itemID); ok &&
			menuItemStaysOpen(item) {
			if cfg.Action != nil {
				cfg.Action(itemID, EventCtx{nil, ctx.Event, ctx.Window})
			}
			// An action that moved the focus closes the menu. popoverAmend
			// does that, except with OutsideDisabled, so do it here then.
			// "Left" is popoverAmend's test, and an action that dismissed the
			// menu has nothing left to close or report.
			if cfg.OutsideDisabled && PopoverIsOpen(id, ctx.Window) &&
				!targetWithin(ctx.Window.FocusID(), popupID) &&
				!inputMenuOwnedWithin(ctx.Window, popupID) {
				popoverClose(ctx.Window, id, false)
				if cfg.OnDismiss != nil {
					cfg.OnDismiss(DismissOutside, ctx.Window)
				}
			}
			return
		}
		// Close first, so focus is back on the button before the app's
		// Action runs and menuItemRun sees focus already moved.
		popoverClose(ctx.Window, id, true)
		// An item Action that cleared focus left popoverClose nothing to
		// restore. Give it back to the button; an Action that moved focus
		// to another control keeps it.
		if ctx.Window.FocusID() == "" {
			ctx.Window.SetFocus(ScopeID(id, "button"))
		}
		if cfg.Action != nil {
			cfg.Action(itemID, EventCtx{nil, ctx.Event, ctx.Window})
		}
		if cfg.OnDismiss != nil {
			cfg.OnDismiss(DismissSelect, ctx.Window)
		}
	}
	onEscape := func(ew *Window) {
		popoverClose(ew, id, true)
		if cfg.OnDismiss != nil {
			cfg.OnDismiss(DismissEscape, ew)
		}
	}
	return menu(w, MenubarCfg{
		ID:            popupID,
		Items:         cfg.Items,
		Action:        action,
		onEscape:      onEscape,
		escapeOff:     cfg.EscapeDisabled,
		Float:         true,
		FloatAutoFlip: true,
		FloatAnchor:   anchor,
		FloatTieOff:   tieOff,
		FloatOffsetX:  cfg.OffsetX,
		FloatOffsetY:  cfg.OffsetY,
		FloatZIndex:   cfg.FloatZIndex,
	})
}
