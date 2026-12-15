package gui

import "strings"

// TabOverflow selects what a TabBar does when its tabs do not fit.
type TabOverflow uint8

const (
	// TabScroll is the default. The strip scrolls sideways, with no
	// scrollbar, and brings a newly selected tab into view.
	TabScroll TabOverflow = iota
	// TabMenu hides the tabs that do not fit and lists them in a menu at
	// the end of the strip. The selected tab always stays in the strip.
	// Alt+Down opens the menu from the keyboard.
	TabMenu
	// TabShrink narrows the tabs down to MinTabWidth and ends their labels
	// with an ellipsis. Tabs that still do not fit are cut off with the
	// strip.
	TabShrink
)

// defaultMinTabWidth is the TabShrink floor: room for a few letters.
const defaultMinTabWidth = 48

const (
	nsTabReveal = "gui.tabbar.reveal"
	nsTabKeep   = "gui.tabbar.keep"
	nsTabCap    = "gui.tabbar.cap"
	nsTabOrder  = "gui.tabbar.order"
)

// tabRevealKey is what a TabScroll strip last scrolled into view. A change of
// either field scrolls again; anything else leaves the user's scroll alone.
type tabRevealKey struct {
	selected string
	width    float32
}

var hiddenScrollbar = ScrollbarCfg{Overflow: ScrollbarHidden}

// revealTab returns the amend hook of a TabScroll strip. AmendLayout runs
// under the frame lock, so the scroll itself is queued.
func revealTab(stripID, tabID string) func(EventCtx) {
	return func(ctx EventCtx) {
		strip := ctx.Layout
		seen := StateMap[string, tabRevealKey](
			ctx.Window, nsTabReveal, capModerate)
		key := tabRevealKey{selected: tabID, width: strip.Shape.Width}
		if old, ok := seen.Get(stripID); ok && old == key {
			return
		}
		tab, ok := strip.FindByID(tabID)
		if !ok {
			return
		}
		seen.Set(stripID, key)
		left := strip.Shape.X + strip.Shape.Padding.Left + strip.Shape.SizeBorder
		right := left + strip.Shape.Width - strip.Shape.paddingWidth()
		var shift float32 // how far the content must move to the right
		if tab.Shape.X < left {
			shift = left - tab.Shape.X
		} else if over := tab.Shape.X + tab.Shape.Width - right; over > 0 {
			shift = -min(over, tab.Shape.X-left)
		}
		if shift == 0 {
			return
		}
		// Under RTL a positive offset moves the content left.
		if scrollMirrorsX(strip.Shape) {
			shift = -shift
		}
		// A position, not a step: a smooth scroll can move the strip
		// before the command runs.
		target := ctx.Window.scrollX().GetOr(stripID, 0) + shift
		ctx.Window.QueueCommand(func(w *Window) {
			w.ScrollHorizontalTo(stripID, target)
			w.InvalidateLayout()
		})
	}
}

// tabOverflowViews returns the TabMenu trigger and, while it is open, the
// menu of the hidden tabs. The trigger is a child of every TabMenu strip;
// layoutTabOverflow hides it when all tabs fit.
func (tv *tabBarView) tabOverflowViews(
	w *Window, strip *tabStrip, selectedIdx int,
) []View {
	id, focusID := strip.id, strip.focusID
	cfg := &tv.cfg
	// The overflow layout stores where hiding starts, as a child index.
	visible, ok := w.overflow().Get(id)
	if !ok {
		visible = len(cfg.Items)
	}
	disabled := cfg.Disabled
	trigger := ButtonCfg{
		ID:            ScopeID(id, "overflow"),
		A11YCfg:       A11YCfg{A11YLabel: CurrentLocale().StrMoreTabs},
		Color:         ColorTransparent,
		Padding:       cfg.PaddingTab,
		SizeBorder:    NoBorder,
		Disabled:      disabled,
		FocusDisabled: true,
		OnClick: func(ctx EventCtx) {
			open := StateMap[string, bool](ctx.Window, nsSelect, capModerate)
			cur := StateReadOr(ctx.Window, nsSelect, id, false)
			open.Set(id, !cur)
			ctx.Consume()
		},
	}
	label := Text(TextCfg{
		Text:      "\u22EE",
		TextStyle: glyphStyle(cfg.TextStyle),
	})
	if cfg.Variant == TabBoxed {
		trigger.Content = []View{label}
	} else {
		// The baseline runs under the trigger too.
		strip.lineTab(&trigger, label, false)
	}
	views := make([]View, 0, 2)
	views = append(views, Button(trigger))

	if !StateReadOr(w, nsSelect, id, false) || visible >= len(cfg.Items) {
		return views
	}
	onSelect := cfg.OnSelect
	items := make([]MenuItemCfg, 0, len(cfg.Items)-visible)
	for i := max(visible, 0); i < len(cfg.Items); i++ {
		// The selected tab is in the strip.
		if i == selectedIdx {
			continue
		}
		item := cfg.Items[i]
		rowID := item.ID
		// Prefixed IDs start with NUL and no other row ID does, so two tabs
		// never share a row ID.
		if !isSelectableMenuID(rowID) || strings.HasPrefix(rowID, "\x00") {
			rowID = "\x00" + rowID
		}
		items = append(items, MenuItemCfg{
			ID:       rowID,
			Text:     item.Label,
			disabled: disabled || item.Disabled,
			Action: func(_ *MenuItemCfg, ctx EventCtx) {
				StateMap[string, bool](ctx.Window, nsSelect, capModerate).
					Set(id, false)
				if onSelect != nil {
					onSelect(item.ID, ctx)
				}
				if focusID != "" {
					ctx.Window.SetFocus(focusID)
				}
				ctx.Consume()
			},
		})
	}
	mc := tv.menuSound()
	mc.ID = ScopeID(id, "menu")
	mc.Items = items
	mc.Float = true
	// Opens above a strip at the bottom of the window.
	mc.FloatAutoFlip = true
	mc.FloatAnchor = FloatBottomRight
	mc.FloatTieOff = FloatTopRight
	mc.onEscape = func(w *Window) {
		StateMap[string, bool](w, nsSelect, capModerate).Set(id, false)
		if focusID != "" {
			w.SetFocus(focusID)
		}
	}
	return append(views, menu(w, mc))
}

// menuSound gives the overflow menu the cue of a visible tab, or its silence.
func (tv *tabBarView) menuSound() MenubarCfg {
	cue := resolveSoundCue(
		guiTheme.Sounds.Selection, tv.cfg.Sound, tv.cfg.SoundDisabled)
	return MenubarCfg{Sound: cue, SoundDisabled: cue == SoundNone}
}

// openTabMenuOnKey adds Alt+Down to the strip's keys: it opens the list of
// hidden tabs and focuses it.
func openTabMenuOnKey(
	id string, count int, next func(EventCtx),
) func(EventCtx) {
	return func(ctx EventCtx) {
		e := ctx.Event
		if e.KeyCode != KeyDown || e.Modifiers != ModAlt {
			next(ctx)
			return
		}
		if visible, ok := ctx.Window.overflow().Get(id); !ok || visible >= count {
			return
		}
		StateMap[string, bool](ctx.Window, nsSelect, capModerate).Set(id, true)
		ctx.Window.SetFocus(ScopeID(id, "menu"))
		ctx.Consume()
	}
}
