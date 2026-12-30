package gui

import "slices"

// Menu item sentinel IDs.
const (
	menuSeparatorID  = "__separator__"
	menuSubtitleID   = "__subtitle__"
	submenuIndicator = "  \u203A"

	// The marks a check item draws in its gutter.
	menuCheckMark = "\u2713"
	menuRadioMark = "\u25CF"
)

// MenuCheckKind says whether a menu item is a checkbox or a radio item.
type MenuCheckKind uint8

// Menu item check kinds.
const (
	// MenuCheckNone is an ordinary item.
	MenuCheckNone MenuCheckKind = iota
	// MenuCheckCheckbox shows a check mark while MenuItemCfg.Checked is set.
	MenuCheckCheckbox
	// MenuCheckRadio shows a dot while MenuItemCfg.Checked is set.
	MenuCheckRadio
)

// MenuItemCfg configures a single menu item. Items may be
// text, separators, subtitles, or submenus.
type MenuItemCfg struct {
	textStyle TextStyle
	// CustomView replaces the item's label (and its icon, submenu arrow and
	// shortcut hint). The item then has no padding unless Padding is set.
	CustomView View
	// Action runs when the item is chosen, before MenubarCfg.Action. With
	// a CommandID and no Action, the command's Execute runs. The EventCtx
	// has a nil Layout. A leaf item closes the menu afterwards, unless KeepOpen
	// is set.
	Action func(*MenuItemCfg, EventCtx)

	// Public configuration.

	// ID names the item for MenubarCfg.Action and keyboard selection.
	// It must be unique within the menu.
	ID   string
	Text string
	// Check makes the item a checkbox or a radio item. A submenu's items
	// then share a gutter for the mark, so all text labels line up. An item
	// with a CustomView gets no gutter: the view is the app's to place. A
	// top-level menubar item ignores Check.
	Check MenuCheckKind
	// Checked shows the mark of a Check item. The app owns it: a pick runs
	// Action and the menu closes, or stays open with KeepOpen. When it builds
	// the menu again, the app toggles a checkbox's Checked, and sets the chosen
	// radio item and clears the other radio items. The widget never changes it.
	Checked bool
	// KeepOpen makes a pick run the actions and leave the menu open, with the
	// focus and the highlight unchanged, so the user can pick again. It has no
	// effect on an item with a Submenu, which stays open already. An action that
	// moves or clears the focus still closes the menu.
	KeepOpen bool
	// Disabled greys the item and takes its input away: no click, no keyboard
	// selection, no accessibility press, and its submenu cannot be used. It
	// combines with CommandID by OR: the item is also disabled while the
	// command's CanExecute is false, and Disabled false does not enable it.
	// Disabled does not stop the command's shortcut, which does not go through the
	// menu. To stop both, return false from CanExecute.
	Disabled bool
	// CommandID binds the item to a command registered on the window. The
	// item takes the command's label (when Text is empty), shows its
	// shortcut, and is disabled while CanExecute is false.
	CommandID string

	// Icon draws before the label, after the check mark. A submenu's items then
	// share an icon column, so all text labels line up; a top-level menubar item
	// reserves no column. Unset Size takes the label's (a
	// subtitle's icon takes the items' size). Unset Color takes the label's for
	// a glyph; an SVG keeps its own colors. A CustomView
	// replaces the icon.
	Icon IconCfg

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
	selected          bool
	// Internal — set by menuBuild when a sibling is a Check item, so this
	// item reserves the gutter for the mark.
	checkGutter bool
	// checkGutterStyle is the menu's own text style, set by menuBuild. The gutter
	// takes its size and face from it, never from the item's style.
	checkGutterStyle TextStyle
	// Internal — set by menuBuild: the width of the icon column that the item
	// and its siblings share, or 0 when none of them has an icon.
	iconWidth float32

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

// MenuItemCheck creates a checkbox menu item. The app owns checked: toggle it
// in the item's Action.
func MenuItemCheck(id, text string, checked bool) MenuItemCfg {
	return MenuItemCfg{
		ID:      id,
		Text:    text,
		Check:   MenuCheckCheckbox,
		Checked: checked,
	}
}

// MenuItemRadio creates a radio menu item. The app owns checked: set it on
// the chosen item and clear it on the others.
func MenuItemRadio(id, text string, checked bool) MenuItemCfg {
	return MenuItemCfg{
		ID:      id,
		Text:    text,
		Check:   MenuCheckRadio,
		Checked: checked,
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
		Disabled: true,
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

	content, opticalAmend := menuItemContent(itemCfg)

	itemID := itemCfg.ID
	cfgFocusID := menubarCfg.ID

	var onHover func(EventCtx)
	if !itemCfg.Disabled {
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
	if !itemCfg.Separator && !itemCfg.Disabled {
		itemSound = resolveSoundCue(
			guiTheme.Sounds.Click, menubarCfg.Sound, menubarCfg.SoundDisabled)
	}

	// Only a leaf runs on the release; an item with a submenu runs on
	// the press and needs no release handler.
	var onMouseUp func(EventCtx)
	if len(itemCfg.Submenu) == 0 && !itemCfg.Separator && !itemCfg.Disabled {
		onMouseUp = menuItemRelease(menubarCfg.ID, menubarCfg.Action, itemCfg)
	}

	itemContent := make([]View, 0, 1+len(extra))
	itemContent = append(itemContent, content)
	itemContent = append(itemContent, extra...)

	role, state := menuItemA11y(itemCfg)

	return Column(ContainerCfg{
		ID:        itemCfg.ID,
		A11YRole:  role,
		A11YState: state,
		A11YCfg:   A11YCfg{A11YLabel: a11yProseLabel("", itemCfg.Text)},
		Color:     itemColor,
		Sizing:    itemCfg.sizing,
		Padding:   itemCfg.Padding,
		Radius:    RadiusPx(itemCfg.radius),
		Disabled:  itemCfg.Disabled,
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

// menuItemContent builds what a menu item draws: its CustomView, or its label
// with the gutter, icon, shortcut hint and submenu arrow. The returned hook is
// the optical correction the item itself must run, or nil when a row inside the
// content runs it, or when the content is a CustomView.
//
// A menu item's label is the app's, and static per call site, so the
// ownership rule admits the correction — but the band is the face's,
// not each run's. Items stack in a list at a regular pitch, so
// measuring per run would move a descender-free label down while
// leaving its descending neighbour where it was, and the unevenness
// reads down the whole menu. Cap band, whatever the item says
// (issue #346). Set below only where the widget owns the text — a
// CustomView's content is the app's to place.
func menuItemContent(itemCfg MenuItemCfg) (content View,
	opticalAmend func(EventCtx)) {
	if itemCfg.CustomView != nil {
		return itemCfg.CustomView, nil
	}
	// The selected fill and the text on it travel together: a
	// selected item draws its label — and the shortcut hint derived
	// from it — in the paired foreground (issue #373).
	textStyle := textOnFill(itemCfg.textStyle,
		itemCfg.selected, itemCfg.colorTextOnSelect)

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
	opticalAmend = OpticalCenterLabelText
	label := Text(TextCfg{
		Text:      itemCfg.Text,
		TextStyle: textStyle,
		Mode:      mode,
	})
	hasHint := itemCfg.shortcutText != ""
	hasArrow := len(itemCfg.Submenu) > 0
	hasGutter := itemCfg.checkGutter && itemCfg.level > 0
	// An item with no icon still takes the column, to keep its label in
	// line. A top-level bar item has its own icon and no column.
	hasIcon := itemCfg.hasIcon() ||
		(itemCfg.level > 0 && itemCfg.iconWidth > 0)
	if itemCfg.level == 0 && hasIcon {
		// The label is no longer a direct child of the item, so the
		// optical correction moves to the row. The row fits its content:
		// bar items sit side by side.
		rowAmend := opticalAmend
		opticalAmend = nil
		content = Row(ContainerCfg{
			Sizing:      FitFit,
			Padding:     NoPadding,
			SizeBorder:  NoBorder,
			VAlign:      VAlignMiddle,
			AmendLayout: rowAmend,
			Content: []View{
				menuItemIcon(itemCfg, textStyle), label},
		})
	} else if (hasHint || hasArrow || hasGutter || hasIcon) &&
		itemCfg.level > 0 {
		// The label and its trailing parts (shortcut hint, submenu
		// arrow) are direct children of this row, so the optical
		// correction goes here and reaches all of them — they must
		// move together or the row reads skewed. The outer column
		// then has no text child of its own left to correct.
		rowAmend := opticalAmend
		opticalAmend = nil
		// Exact capacity: label + spacer, plus each optional part.
		n := 2
		if hasGutter {
			n++
		}
		if hasIcon {
			n++
		}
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
		if hasGutter {
			parts = append(parts, menuCheckGutter(itemCfg, textStyle))
		}
		if hasIcon {
			parts = append(parts, menuItemIcon(itemCfg, textStyle))
		}
		parts = append(parts, first, Rectangle(RectangleCfg{
			Sizing: FillFit,
		}))
		if hasHint {
			// A shortcut hint is supporting text on a live item.
			// It used to borrow dimAlpha, the disabled dim, which
			// made an enabled item read as a dead one (issue #335).
			// A selected item's color is the one paired with its
			// fill, so only its alpha changes, even when it equals
			// the body color.
			quiet := themedRole
			if itemCfg.selected {
				quiet = withRoleAlpha
			}
			hintStyle := quiet(textStyle, guiTheme.TextStyleSecondary)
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
		// An icon can be taller than the text, so an icon column
		// centres the row. Without one the row stays top-aligned.
		vAlign := VAlignTop
		if hasIcon {
			vAlign = VAlignMiddle
		}
		content = Row(ContainerCfg{
			Sizing:      FillFit,
			Padding:     NoPadding,
			SizeBorder:  NoBorder,
			VAlign:      vAlign,
			AmendLayout: trailAmend,
			Content:     parts,
		})
	} else {
		content = label
	}
	return content, opticalAmend
}

// menuItemA11y returns the role and state a menu item reports. The role is
// always the menu item role: the checkbox and radio roles are form controls
// and are not valid inside a menu. A check item adds the checked state. A
// top-level bar item draws no mark, so it adds none.
func menuItemA11y(itemCfg MenuItemCfg) (AccessRole, AccessState) {
	if itemCfg.level > 0 && itemCfg.Check != MenuCheckNone && itemCfg.Checked {
		return AccessRoleMenuItem, AccessStateChecked
	}
	return AccessRoleMenuItem, AccessStateNone
}

// menuCheckGutter is the mark column of a menu item in a menu that holds a
// Check item. Every item's mark box is one em wide at least, and an item
// with no mark, or an unchecked one, draws a space, so the labels line up
// whichever mark each item draws. The mark is decoration: the item label
// names the item, so the gutter is hidden from the accessibility tree.
func menuCheckGutter(itemCfg MenuItemCfg, style TextStyle) View {
	// Size and face come from the menu, not from this item's style: a
	// subtitle has its own style, and its gutter must match the others.
	menuStyle := itemCfg.checkGutterStyle
	style.Size = menuStyle.Size
	style.Family = menuStyle.Family
	style.Typeface = menuStyle.Typeface

	// An unchecked item draws a space, not a clear glyph: a disabled item
	// would otherwise show the mark, because the disabled color replaces a
	// clear one.
	mark := " "
	if itemCfg.Check != MenuCheckNone && itemCfg.Checked {
		mark = menuCheckMark
		if itemCfg.Check == MenuCheckRadio {
			mark = menuRadioMark
		}
	}
	// A fixed least width, one em: the check mark and the dot differ in
	// width, and the column must not depend on which one an item draws.
	size := style.Size
	if size == 0 {
		size = defaultTextStyle.Size
	}
	return &menuGutterView{view: Text(TextCfg{
		Text:      mark,
		TextStyle: style,
		Mode:      TextModeSingleLine,
		MinWidth:  size,
	})}
}

// hasIcon reports whether the item names an icon. A Size or a Color alone
// names none.
func (item MenuItemCfg) hasIcon() bool {
	return item.Icon.Glyph != "" || item.Icon.SvgData != ""
}

// menuItemIcon is the item's slot in the icon column: its icon, or an empty
// space of the column's width. style is the item's resolved text style, so a
// selected item recolors its icon. Like the gutter, the icon is decoration.
func menuItemIcon(itemCfg MenuItemCfg, style TextStyle) View {
	if !itemCfg.hasIcon() {
		return iconColumnSpacer(itemCfg.iconWidth)
	}
	// In a column the size is the menu's, which menuIconColumn measured: a
	// subtitle has its own.
	if itemCfg.level > 0 {
		style.Size = itemCfg.checkGutterStyle.Size
	}
	return &menuGutterView{view: iconSlot(
		itemCfg.Icon, textIconStyle(style), itemCfg.iconWidth)}
}

// menuGutterView builds a mark or an icon and drops it from the accessibility
// tree. The width comes from MinWidth, which hideFromA11Y leaves alone.
type menuGutterView struct{ view View }

func (g *menuGutterView) Content() []View { return nil }

func (g *menuGutterView) GenerateLayout(w *Window) Layout {
	l := generateViewLayout(g.view, w)
	hideFromA11Y(&l)
	return l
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
	// The arrow is always the last direct text child here; read its shift.
	// The first one can be the icon, which centres on its own ink.
	var txt *Shape
	for _, c := range slices.Backward(l.Children) {
		if s := c.Shape; s != nil && s.shapeType == shapeText {
			txt = s
			break
		}
	}
	if txt == nil {
		OpticalCenterLabelText(ctx)
		return
	}
	before := txt.Y
	OpticalCenterLabelText(ctx)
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
		// An assistive technology's activate (a screen reader's Invoke
		// or Toggle) holds no button, so no release follows it. It runs
		// the item here.
		if len(itemCfg.Submenu) == 0 && (ctx.Event == nil || !ctx.Event.a11yPress) {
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

// menuItemStaysOpen reports whether a pick of the item leaves the menu open.
// Every place that closes a menu after a pick asks here.
func menuItemStaysOpen(item MenuItemCfg) bool {
	return item.KeepOpen || len(item.Submenu) > 0
}

// menuItemRun runs a menu item's actions and closes the menu unless
// menuItemStaysOpen. The mouse path (menuItemClick, menuItemRelease) shares it.
func menuItemRun(menuID string, menuAction func(string, EventCtx),
	itemCfg MenuItemCfg, ctx EventCtx) {
	focusBeforeAction := ctx.Window.FocusID()
	if itemCfg.Action != nil {
		itemCfg.Action(&itemCfg, EventCtx{nil, ctx.Event, ctx.Window})
	}
	if menuAction != nil {
		menuAction(itemCfg.ID, EventCtx{nil, ctx.Event, ctx.Window})
	}

	// Close the menu unless the item holds it open. Only reset focus to
	// zero if neither action callback changed it — an action that
	// restores a previous focus should win.
	// An item that holds the menu open closes it all the same when its action
	// moved the focus. Dropping the
	// selection here matters for a menubar: its AmendLayout would drop it only
	// after the submenu was built, and nothing would ask for another frame.
	moved := ctx.Window.FocusID() != focusBeforeAction
	if !menuItemStaysOpen(itemCfg) || moved {
		if !moved {
			ctx.Window.ClearFocus()
		}
		StateMap[string, string](
			ctx.Window, nsMenu, capModerate).Delete(menuID)
	}

	ctx.Consume()
}
