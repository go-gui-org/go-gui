package main

import (
	"strings"

	"github.com/go-gui-org/go-gui/gui"
)

// menuItem is an entry of a menu.
type menuItem struct {
	id, icon, label string
	color           gui.Color // of the dot that an item without an icon has
	ruleAbove       bool
	heading         bool // names the items below it and does nothing
	checked         bool
	staysOpen       bool
	danger          bool
	do              func(*gui.Window)
}

type menuCfg struct {
	id        string
	placement gui.Placement
	trigger   gui.ButtonCfg     // the menu sets its ID and OnClick
	items     func() []menuItem // runs only while the menu is open
}

const menuWidth = 208

// menu is a stock popover with a list of items. A gui.MenuButton item has no
// color dot and no danger style, and the trigger here has its own look.
func (u *ui) menu(cfg menuCfg) gui.View {
	return gui.ViewFunc(func(w *gui.Window) gui.View {
		id := w.EffID(cfg.id)
		open := gui.PopoverIsOpen(id, w)
		pop := gui.PopoverCfg{
			ID:         cfg.id,
			OverlayCfg: gui.OverlayCfg{Placement: cfg.placement, OffsetY: u.SpacingTight},
			Colors:     gui.ColorSet{Base: u.ColorPanel, Border: u.ColorBorder},
			SizeBorder: gui.BorderThin,
			Radius:     gui.RadiusMedium,
			Padding:    gui.PadAll(u.SpacingTight),
			Trigger: func(func(gui.EventCtx)) gui.View {
				b := cfg.trigger
				b.ID = "open"
				b.OnClick = act(func(win *gui.Window) {
					if gui.PopoverIsOpen(id, win) {
						gui.PopoverDismiss(id, win)
					} else {
						showMenu(id, win)
					}
				})
				if open {
					b.A11YState |= gui.AccessStateExpanded
					b.Color = b.Colors.Hover
					if !b.Color.IsSet() {
						b.Color = u.ColorHover
					}
				}
				return gui.Button(b)
			},
		}
		if cfg.placement == gui.PlacementTopStart {
			pop.OffsetY = -pop.OffsetY
		}
		if open {
			pop.Content = []gui.View{u.menuList(id, cfg.items())}
		}
		return gui.Popover(w, pop)
	})
}

const menuListID = "items"

// openMenuOnArrow opens a menu with Up or Down while its trigger has the
// focus. gui.ButtonCfg has no key handler, so this is the handler for the
// keys that no widget took.
func openMenuOnArrow(e *gui.Event, w *gui.Window) {
	if e.Type != gui.EventKeyDown || e.KeyCode != gui.KeyUp && e.KeyCode != gui.KeyDown {
		return
	}
	// Only the trigger of a menu has the leaf "open".
	if id, ok := strings.CutSuffix(w.FocusID(), gui.IDSep+"open"); ok && !gui.PopoverIsOpen(id, w) {
		showMenu(id, w)
		e.IsHandled = true
	}
}

// showMenu opens the menu with an effective ID. The popover focuses its
// panel, and the list in the panel is what takes the keys.
func showMenu(id string, w *gui.Window) {
	gui.State[App](w).menuCursor = -1
	gui.PopoverShow(id, w)
	w.SetFocus(gui.ScopeID(w.FocusID(), menuListID))
}

// menuList is one Tab stop, as the sidebar and a table are.
func (u *ui) menuList(menuID string, items []menuItem) gui.View {
	return gui.Interactive(menuListID, func(s gui.InteractionState) gui.View {
		a := u.app
		var views []gui.View
		var choices []menuItem // the items without the headings
		for _, item := range items {
			if item.ruleAbove {
				views = append(views, u.menuRule())
			}
			cursor := s.FocusVisible && !item.heading && a.menuCursor == len(choices)
			views = append(views, u.menuItem(menuID, item, cursor))
			if !item.heading {
				choices = append(choices, item)
			}
		}
		return gui.Column(bare(gui.ContainerCfg{
			ID:        menuListID,
			Focusable: true,
			Width:     menuWidth,
			Sizing:    gui.FixedFit,
			A11YRole:  gui.AccessRoleMenu,
			OnKeyDown: func(ctx gui.EventCtx) {
				key, i := ctx.Event.KeyCode, a.menuCursor
				if next, ok := wrapCursor(key, i, len(choices)); ok {
					a.menuCursor = next
				} else if (key == gui.KeyEnter || key == gui.KeySpace) && i >= 0 {
					choices[i].run(menuID, ctx.Window)
				} else if key == gui.KeyTab {
					// Not consumed: the dismiss gives the trigger the focus,
					// and Tab moves on from there.
					gui.PopoverDismiss(menuID, ctx.Window)
					return
				} else {
					return
				}
				ctx.Consume()
			},
			Content: views,
		}))
	})
}

// wrapCursor is moveCursor for a menu, which goes from one end to the
// other. An i below 0 is no item yet, from which Up leads to the last one.
func wrapCursor(key gui.KeyCode, i, n int) (int, bool) {
	switch {
	case key == gui.KeyDown && n > 0:
		return (i + 1) % n, true
	case key == gui.KeyUp && i <= 0:
		return n - 1, true
	}
	return moveCursor(key, i, n)
}

func (item menuItem) run(menuID string, w *gui.Window) {
	if !item.staysOpen {
		gui.PopoverDismiss(menuID, w)
	}
	item.do(w)
}

// menuRule goes from edge to edge, over the padding of the menu.
func (u *ui) menuRule() gui.View {
	return gui.Separator(gui.SeparatorCfg{Inset: gui.NewPadding(
		u.SpacingTight, -u.SpacingTight, u.SpacingTight, -u.SpacingTight)})
}

func (u *ui) menuItem(menuID string, item menuItem, cursor bool) gui.View {
	padding := gui.PadVH(0, u.PaddingSmall.Left)
	if item.heading {
		return gui.Row(line(gui.ContainerCfg{
			Height:  26,
			Sizing:  gui.FillFixed,
			Padding: padding,
			Content: []gui.View{label(item.label, u.quiet)},
		}))
	}
	style, iconColor := u.TextStyleBody, u.TextStyleSecondary.Color
	if item.danger {
		style, iconColor = u.TextStyleError, u.TextStyleError.Color
	}
	mark := centered(iconSize, iconSize, dot(item.color))
	if item.icon != "" {
		mark = icon(item.icon, iconSize, iconColor)
	}
	views := []gui.View{mark, label(item.label, style), space()}
	c := gui.ButtonCfg{
		ID:            item.id,
		A11YCfg:       gui.A11YCfg{A11YLabel: item.label},
		A11YRole:      gui.AccessRoleMenuItem,
		Variant:       gui.ButtonGhost,
		Height:        controlHeight,
		Sizing:        gui.FillFixed,
		Padding:       padding,
		Radius:        gui.RadiusSmall,
		FocusDisabled: true, // the list has the focus
		OnClick:       act(func(w *gui.Window) { item.run(menuID, w) }),
	}
	if cursor {
		c.Color = u.ColorHover
	}
	if item.checked {
		views = append(views, icon(iconCheck, iconSize, u.TextStyleLink.Color))
		c.A11YState = gui.AccessStateChecked
	}
	c.Content = []gui.View{row(gui.SpacingSmall, views...)}
	return gui.Button(c)
}
