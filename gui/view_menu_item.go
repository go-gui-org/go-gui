package gui

// Menu item sentinel IDs.
const (
	menuSeparatorID  = "__separator__"
	menuSubtitleID   = "__subtitle__"
	submenuIndicator = "  \u203A"
)

// MenuItemCfg configures a single menu item. Items may be
// text, separators, subtitles, or submenus.
type MenuItemCfg struct {
	textStyle TextStyle
	// CustomView replaces the item's label (and its submenu arrow and
	// shortcut hint). The item then has no padding unless Padding is set.
	CustomView View
	// Action runs when the item is chosen, before MenubarCfg.Action. With
	// a CommandID and no Action, the command's Execute runs. The EventCtx
	// has a nil Layout.
	Action func(*MenuItemCfg, EventCtx)

	// Public configuration.

	// ID names the item for MenubarCfg.Action and keyboard selection.
	// It must be unique within the menu.
	ID   string
	Text string
	// CommandID binds the item to a command registered on the window. The
	// item takes the command's label (when Text is empty), shows its
	// shortcut, and is disabled while CanExecute is false.
	CommandID string

	// Internal — resolved shortcut hint text.
	shortcutText string
	// Submenu holds the nested items. It opens on a click, or on Down or
	// Right from the keyboard.
	Submenu []MenuItemCfg
	level   int
	// Padding overrides the menu's item padding for this item.
	Padding Padding
	radius  float32
	spacing float32
	// Internal — set by menuBuild from theme/context.
	colorSelect Color
	// Internal — text color over the selected item's fill, set by
	// menuBuild from the theme (issue #373).
	colorTextOnSelect Color
	sizing            Sizing
	disabled          bool
	selected          bool

	// Separator draws a line. Use MenuSeparator, which also sets the ID.
	Separator bool
}

// MenuItemText creates a simple text menu item.
func MenuItemText(id, text string) MenuItemCfg {
	return MenuItemCfg{
		ID:   id,
		Text: text,
	}
}

// MenuSeparator creates a separator line.
func MenuSeparator() MenuItemCfg {
	return MenuItemCfg{
		ID:        menuSeparatorID,
		Separator: true,
	}
}

// MenuSubtitle creates a disabled subtitle item.
func MenuSubtitle(text string) MenuItemCfg {
	return MenuItemCfg{
		ID:       menuSubtitleID,
		Text:     text,
		disabled: true,
	}
}

// MenuSubmenu creates an item with a submenu. A "›" indicator
// sits at the right edge of nested submenu items (not top-level
// menubar items).
func MenuSubmenu(id, text string, submenu []MenuItemCfg) MenuItemCfg {
	return MenuItemCfg{
		ID:      id,
		Text:    text,
		Submenu: submenu,
	}
}

// menuItem builds the View for a single menu item.
func menuItem(menubarCfg MenubarCfg, itemCfg MenuItemCfg, extra ...View) View {
	if itemCfg.Separator {
		return Separator(SeparatorCfg{
			Color: menubarCfg.Colors.Border,
			Inset: NewPadding(2, 0, 2, 0), // ergonomics-audit:spacing — separator rule inset
		})
	}

	itemColor := ColorTransparent
	if itemCfg.selected {
		itemColor = itemCfg.colorSelect
	}

	// A menu item's label is the app's, and static per call site, so the
	// ownership rule admits the correction — but the band is the face's,
	// not each run's. Items stack in a list at a regular pitch, so
	// measuring per run would move a descender-free label down while
	// leaving its descending neighbour where it was, and the unevenness
	// reads down the whole menu. Cap band, whatever the item says
	// (issue #346). Set below only where the widget owns the text — a
	// CustomView's content is the app's to place.
	var opticalAmend func(EventCtx)

	// The selected fill and the text on it travel together: a
	// selected item draws its label — and the shortcut hint derived
	// from it — in the paired foreground (issue #373).
	textStyle := textOnFill(itemCfg.textStyle,
		itemCfg.selected, itemCfg.colorTextOnSelect)

	var content View
	if itemCfg.CustomView != nil {
		content = itemCfg.CustomView
	} else {
		mode := TextModeSingleLine
		if itemCfg.sizing == FillFit {
			mode = TextModeWrap
		}
		// A wrapping label is included, unlike Select's and Input's.
		// The exclusion there is about a *block* whose later lines the
		// text layout places against a top-aligned box; a menu item's
		// box hugs its label, so the reserved descent that goes unused
		// is the last line's either way, and the offset is the same
		// one.
		opticalAmend = opticalCenterLabelText
		label := Text(TextCfg{
			Text:      itemCfg.Text,
			TextStyle: textStyle,
			Mode:      mode,
		})
		hasHint := itemCfg.shortcutText != ""
		hasArrow := len(itemCfg.Submenu) > 0
		if (hasHint || hasArrow) && itemCfg.level > 0 {
			// The label and its trailing parts (shortcut hint, submenu
			// arrow) are direct children of this row, so the optical
			// correction goes here and reaches all of them — they must
			// move together or the row reads skewed. The outer column
			// then has no text child of its own left to correct.
			rowAmend := opticalAmend
			opticalAmend = nil
			// Exact capacity: label + spacer + at most two trailers.
			n := 2
			if hasHint {
				n++
			}
			if hasArrow {
				n++
			}
			parts := make([]View, 0, n)
			first := label
			trailAmend := rowAmend
			if hasArrow {
				// A word with no break opportunity paints wider than the
				// box the row leaves the label, and the arrow is its own
				// shape on the same line, so unclipped ink would run
				// through it. A leaf text's Clip does not clip its own
				// ink, so the label sits in a clipping wrapper instead.
				// The wrapper takes the label's optical correction: the
				// label is no longer a direct child of the row. The row
				// keeps the correction for the hint and the arrow. The
				// correction moves the label down past the wrapper's
				// bottom, which would cut a descender, so the wrapper
				// grows by the shift (selectLabelAmend). The row grows too:
				// the wrapper's clip is cut against its ancestors' boxes,
				// and the row's is the first of them (menuRowAmend).
				trailAmend = menuRowAmend
				first = Row(ContainerCfg{
					Sizing:      FillFit,
					Padding:     NoPadding,
					SizeBorder:  NoBorder,
					Clip:        true,
					AmendLayout: selectLabelAmend,
					Content:     []View{label},
				})
			}
			parts = append(parts, first, Rectangle(RectangleCfg{
				Sizing: FillFit,
			}))
			if hasHint {
				// A shortcut hint is supporting text on a live item.
				// It used to borrow dimAlpha, the disabled dim, which
				// made an enabled item read as a dead one (issue #335).
				hintStyle := withRoleAlpha(
					textStyle, guiTheme.TextStyleSecondary)
				parts = append(parts, Text(TextCfg{
					Text:      itemCfg.shortcutText,
					TextStyle: hintStyle,
					Mode:      TextModeSingleLine,
				}))
			}
			if hasArrow {
				// Its own single-line text after the Fill spacer: it
				// sits at the right edge and cannot wrap onto a line of
				// its own when the label is long (issue #1443). The
				// leading spaces in the constant are the minimum gap.
				parts = append(parts, Text(TextCfg{
					Text:      submenuIndicator,
					TextStyle: textStyle,
					Mode:      TextModeSingleLine,
				}))
			}
			content = Row(ContainerCfg{
				Sizing:      FillFit,
				Padding:     NoPadding,
				SizeBorder:  NoBorder,
				AmendLayout: trailAmend,
				Content:     parts,
			})
		} else {
			content = label
		}
	}

	itemID := itemCfg.ID
	cfgFocusID := menubarCfg.ID

	var onHover func(EventCtx)
	if !itemCfg.disabled {
		onHover = func(ctx EventCtx) {
			if !ctx.Window.IsFocus(cfgFocusID) {
				return
			}
			if ctx.Window.viewState.menuKeyNav {
				return
			}
			ctx.Window.setMouseCursor(CursorPointingHand)
			sm := StateMap[string, string](
				ctx.Window, nsMenu, capModerate)
			// Default empty string: absent means no hover; compared
			// with target itemID.
			cur := sm.GetOr(cfgFocusID, "")
			if cur != itemID {
				sm.Set(cfgFocusID, itemID)
			}
		}
	}

	// A separator and a subtitle are not activations — they carry no
	// Action and a subtitle is disabled — so they stay silent. A live
	// item is a momentary activation, which is the click role, not the
	// selection one: a menu is a list of commands, not of options
	// (issue #467).
	itemSound := SoundNone
	if !itemCfg.Separator && !itemCfg.disabled {
		itemSound = resolveSoundCue(
			guiTheme.Sounds.Click, menubarCfg.Sound, menubarCfg.SoundDisabled)
	}

	// Only a leaf runs on the release; an item with a submenu runs on
	// the press and needs no release handler.
	var onMouseUp func(EventCtx)
	if len(itemCfg.Submenu) == 0 && !itemCfg.Separator && !itemCfg.disabled {
		onMouseUp = menuItemRelease(menubarCfg.ID, menubarCfg.Action, itemCfg)
	}

	itemContent := make([]View, 0, 1+len(extra))
	itemContent = append(itemContent, content)
	itemContent = append(itemContent, extra...)

	return Column(ContainerCfg{
		ID:        itemCfg.ID,
		A11YRole:  AccessRoleMenuItem,
		A11YCfg:   A11YCfg{A11YLabel: a11yProseLabel("", itemCfg.Text)},
		Color:     itemColor,
		Sizing:    itemCfg.sizing,
		Padding:   itemCfg.Padding,
		Radius:    RadiusPx(itemCfg.radius),
		Disabled:  itemCfg.disabled,
		Sound:     itemSound,
		OnClick:   menuItemClick(menubarCfg.ID, menubarCfg.Action, itemCfg),
		OnMouseUp: onMouseUp,
		// Records the item, never the position (#973).
		hoverStatic: true,
		OnHover:     onHover,
		// Reaches the label only: an attached submenu is a container,
		// not a text shape, so the hook passes over it.
		AmendLayout: opticalAmend,
		Content:     itemContent,
	})
}

// menuRowAmend is the trailing row's optical correction when the label sits
// in a clipping wrapper. It centres the row's own text (the hint and the
// arrow), then grows the row by the shift. The wrapper's clip is cut against
// the row's box, so a row that stayed put would cut the wrapper at its old
// bottom and clip a descender again. The growth lands in the item's padding.
func menuRowAmend(ctx EventCtx) {
	l := ctx.Layout
	if l == nil || l.Shape == nil {
		return
	}
	// The arrow is always a direct text child here; read its shift.
	var txt *Shape
	for i := range l.Children {
		if s := l.Children[i].Shape; s != nil && s.shapeType == shapeText {
			txt = s
			break
		}
	}
	if txt == nil {
		opticalCenterLabelText(ctx)
		return
	}
	before := txt.Y
	opticalCenterLabelText(ctx)
	if shift := txt.Y - before; shift > 0 {
		l.Shape.Height += shift
	}
}

// menuItemClick returns the OnClick handler for a menu item. It takes
// the two MenubarCfg fields it reads, not the whole cfg: the handler is
// built for every item on every frame, and capturing a MenubarCfg would
// copy it to the heap each time.
func menuItemClick(menuID string, menuAction func(string, EventCtx),
	itemCfg MenuItemCfg) func(EventCtx) {
	return func(ctx EventCtx) {
		ctx.Window.SetFocus(menuID)

		if !isSelectableMenuID(itemCfg.ID) {
			return
		}

		sm := StateMap[string, string](
			ctx.Window, nsMenu, capModerate)
		sm.Set(menuID, itemCfg.ID)

		// A leaf only takes the highlight here and runs on the release
		// (menuItemRelease), as in a native menu. Run on the press, it
		// closed the menu with the button still down, and the widget
		// under the menu then took the held button for its own press.
		// An item with a submenu opens it on the press.
		if len(itemCfg.Submenu) == 0 {
			ctx.Consume()
			return
		}
		menuItemRun(menuID, menuAction, itemCfg, ctx)
	}
}

// menuItemRelease returns the OnMouseUp handler for a leaf menu item.
// It runs the item only when the left press went down on this same
// item: not for a press dragged in from another item, and not for the
// release of the right press that opened a context menu under the
// pointer. Same capture rule as menuItemClick.
func menuItemRelease(menuID string, menuAction func(string, EventCtx),
	itemCfg MenuItemCfg) func(EventCtx) {
	return func(ctx EventCtx) {
		if !isSelectableMenuID(itemCfg.ID) ||
			!ctx.Window.releasedFromPressOn(ctx.Layout.Shape.idKey()) {
			return
		}
		menuItemRun(menuID, menuAction, itemCfg, ctx)
	}
}

// menuItemRun runs a menu item's actions and closes the menu for a
// leaf. The mouse path (menuItemClick, menuItemRelease) shares it.
func menuItemRun(menuID string, menuAction func(string, EventCtx),
	itemCfg MenuItemCfg, ctx EventCtx) {
	focusBeforeAction := ctx.Window.FocusID()
	if itemCfg.Action != nil {
		itemCfg.Action(&itemCfg, EventCtx{nil, ctx.Event, ctx.Window})
	}
	if menuAction != nil {
		menuAction(itemCfg.ID, EventCtx{nil, ctx.Event, ctx.Window})
	}

	// Close menu if leaf item (no submenu). Only reset focus to
	// zero if neither action callback changed it — an action that
	// restores a previous focus should win.
	if len(itemCfg.Submenu) == 0 {
		if ctx.Window.FocusID() == focusBeforeAction {
			ctx.Window.ClearFocus()
		}
		StateMap[string, string](
			ctx.Window, nsMenu, capModerate).Delete(menuID)
	}

	ctx.Consume()
}
