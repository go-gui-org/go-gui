package gui

// OverflowItem defines an item in an overflow panel.
type OverflowItem struct {
	// View is the item in the row.
	View View
	// Action runs when the item's row in the dropdown is chosen. It is
	// not used while View is in the row: View handles its own clicks.
	Action func(*MenuItemCfg, EventCtx)
	// ID names the item's row in the dropdown. It must be unique in the
	// panel. Text is the label, and ID is the label when Text is empty.
	ID   string
	Text string
}

// OverflowPanelCfg configures an overflow panel that hides
// items that don't fit and shows them in a dropdown menu.
type OverflowPanelCfg struct {
	ID string `gui:"auto"`
	// Items are in order. When the row is too narrow, the items from the
	// end are hidden and listed in the dropdown, in the same order.
	Items []OverflowItem
	// Trigger is the content of the button that opens the dropdown.
	// Empty is a "⋮" glyph.
	Trigger []View
	// FloatZIndex orders the dropdown against other floats.
	FloatZIndex int
	// Padding insets the trigger button. Unset takes the button theme
	// padding.
	Padding Padding
	// Spacing is the gap between items. Unset is SpacingSmall.
	Spacing Spacing
	// Focusable makes the row itself focusable, with an ID. The trigger
	// button is focusable on its own.
	Focusable bool
	// FloatOffsetX and FloatOffsetY move the dropdown from its anchor.
	FloatOffsetX float32
	FloatOffsetY float32
	// FloatAnchor is the point on the row the dropdown ties to. Zero is
	// FloatBottomRight.
	FloatAnchor FloatAttach
	// FloatTieOff is the point on the dropdown that sits on FloatAnchor.
	// Zero is FloatTopRight.
	FloatTieOff FloatAttach
	// Disabled stops input on the row, its items and the trigger.
	Disabled bool
}

// OverflowPanel creates a row that hides items that don't fit
// and shows a trigger button to reveal them in a dropdown.
//
// Construction is deferred to layout-generation time via ViewFunc,
// because the panel keys its overflow count and menu-open flag on its
// own effective ID and w.EffID only knows the enclosing scope while
// generation is running. Building eagerly in the factory — which is how
// callers write it, inside a parent's Content slice — resolved the key
// against an empty scope, so under any ID-bearing ancestor the factory
// looked up "op" while layoutOverflow wrote "panel:op". The count read
// back as absent, the panel assumed every item fit, and the trigger
// click toggled a flag that never opened a menu.
//
// The factory takes only its Cfg, like every other layout container. It
// took an unused *Window before #1508.
func OverflowPanel(base OverflowPanelCfg) View {
	// No ID: take a generated leaf at generation time (#881); see
	// id_auto.go.
	if base.ID == "" {
		return ViewFunc(func(vw *Window) View {
			base.ID = vw.autoLeaf("overflowpanel")
			return OverflowPanel(base)
		})
	}
	// The overflow count and the menu-open flag are keyed by ID. An
	// ID-less panel took a generated leaf above, so two panels never
	// share a slot and overwrite each other's count every frame.
	return ViewFunc(func(w *Window) View {
		// Defaults resolve per generation, off a fresh copy, so they
		// read the theme installed for the window being generated —
		// including a theme scoped by Themed — instead of freezing the
		// theme that happened to be current when the factory ran.
		cfg := base
		applyOverflowDefaults(&cfg)

		// The overflow count and the menu-open flag are keyed by the panel's
		// effective ID — the same key layoutOverflow writes from the shape.
		id := w.EffID(cfg.ID)
		visibleCount, ok := w.overflow().Get(id)
		if !ok || visibleCount > len(cfg.Items) {
			// Absent on the first frame; stale-high if Items shrank
			// since layoutOverflow last measured this key.
			visibleCount = len(cfg.Items)
		}
		if visibleCount < 0 {
			visibleCount = 0
		}
		isOpen := StateReadOr(
			w, nsSelect, id, false)

		content := make([]View, 0, len(cfg.Items)+2)

		// Add all item views — layoutOverflow will hide those
		// that don't fit.
		for _, item := range cfg.Items {
			content = append(content, item.View)
		}

		// Trigger button (last non-float child).
		triggerContent := cfg.Trigger
		// Only the default glyph needs a name. A name on a custom
		// Trigger would hide the text that the app put there.
		var triggerA11y A11YCfg
		if len(triggerContent) == 0 {
			triggerA11y.A11YLabel = CurrentLocale().StrMoreItems
			triggerContent = []View{
				Text(TextCfg{
					Text:      "\u22EE",
					TextStyle: glyphStyle(DefaultTextStyle),
				}),
			}
		}

		content = append(content, Button(ButtonCfg{
			// Namespaced by the panel's ID: a toolbar can hold several
			// overflow panels, each with its own trigger.
			ID:       ScopeID(id, "trigger"),
			A11YCfg:  triggerA11y,
			Color:    ColorTransparent,
			Padding:  cfg.Padding,
			Disabled: cfg.Disabled,
			Content:  triggerContent,
			OnClick: func(ctx EventCtx) {
				ss := StateMap[string, bool](
					ctx.Window, nsSelect, capModerate)
				cur := StateReadOr(
					ctx.Window, nsSelect, id, false)
				ss.Set(id, !cur)
			},
		}))

		// Floating dropdown for overflow items.
		if isOpen && visibleCount < len(cfg.Items) {
			overflow := cfg.Items[visibleCount:]
			menuItems := make([]MenuItemCfg, 0, len(overflow))
			for _, oi := range overflow {
				text := oi.Text
				if text == "" {
					text = oi.ID
				}
				menuItems = append(menuItems, MenuItemCfg{
					ID:     oi.ID,
					Text:   text,
					Action: oi.Action,
				})
			}

			content = append(content, menu(w, MenubarCfg{
				ID:           ScopeID(id, "menu"),
				Items:        menuItems,
				Float:        true,
				FloatAnchor:  cfg.FloatAnchor,
				FloatTieOff:  cfg.FloatTieOff,
				FloatOffsetX: cfg.FloatOffsetX,
				FloatOffsetY: cfg.FloatOffsetY,
				FloatZIndex:  cfg.FloatZIndex,
			}))
		}

		return Row(ContainerCfg{
			ID:        cfg.ID,
			Focusable: cfg.Focusable,
			A11YRole:  AccessRoleGroup,
			Sizing:    FillFit,
			Padding:   NoPadding,
			Spacing:   cfg.Spacing,
			Overflow:  true,
			Disabled:  cfg.Disabled,
			Content:   content,
		})
	})
}

func applyOverflowDefaults(cfg *OverflowPanelCfg) {
	if !cfg.Padding.IsSet() {
		cfg.Padding = defaultButtonStyle.Padding
	}
	if cfg.FloatAnchor == 0 {
		cfg.FloatAnchor = FloatBottomRight
	}
	if cfg.FloatTieOff == 0 {
		cfg.FloatTieOff = FloatTopRight
	}
	if !cfg.Spacing.IsSet() {
		cfg.Spacing = SpacingSmall
	}
}
