package gui

import "time"

// inputDateTextKeyDown is the date field's own key handling in its
// text field: Escape closes an open calendar, or drops a date typed
// but not committed; Down opens the calendar. Both read the live
// calendar state, not the frame's, so a second key before the next
// frame sees what the first one did.
func inputDateTextKeyDown(
	cfg *InputDateCfg, cfgID, format string,
	dateText string, openAt time.Time, ctx EventCtx,
) {
	if ctx.Event.KeyCode == KeyEscape && !cfg.ReadOnly &&
		StateReadOr(ctx.Window, nsInputDate, cfgID, false) {
		inputDateClose(cfgID, ctx.Window)
		ctx.Consume()
		return
	}
	// Typed text is committed on Enter or blur. Escape puts the
	// field's own date back first, so a blur that follows commits
	// nothing new, and a later field with this ID does not show
	// the dropped text. Not consumed: the app may act on Escape.
	if ctx.Event.KeyCode == KeyEscape &&
		ctx.Event.Modifiers&modKeyboard == ModNone {
		sm := StateMap[string, string](ctx.Window, nsInputDateText, capModerate)
		if sm.GetOr(cfgID, "") != dateText {
			sm.Set(cfgID, dateText)
			// The layout too: an Enter in the same batch of events
			// reads the text from it, before the next frame.
			inputSetTextInLayout(ctx.Layout, dateText)
			ctx.Window.InvalidateLayout()
		}
		return
	}
	// Down and Alt+Down open the calendar from the field, as
	// a combo box does (#1470). A second key before the next
	// frame does not toggle the calendar closed again. When the
	// calendar is already open with focus in the field (a mouse
	// open), Down goes to its days instead of doing nothing.
	mods := ctx.Event.Modifiers & modKeyboard
	if ctx.Event.KeyCode != KeyDown ||
		(mods != ModNone && mods != ModAlt) ||
		cfg.ReadOnly {
		return
	}
	if StateReadOr(ctx.Window, nsInputDate, cfgID, false) {
		ctx.Window.SetFocus(ScopeID(cfgID, "picker"))
		ctx.Consume()
		return
	}
	// No Disabled or FocusDisabled check: such a field takes
	// no focus, so no key reaches this handler.
	inputDateToggle(cfgID,
		inputDateOpenAt(cfgID, format, openAt, ctx.Window), ctx.Window)
	ctx.Window.SetFocus(ScopeID(cfgID, "picker"))
	ctx.Consume()
}
