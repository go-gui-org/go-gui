package gui

// attachButton hangs a Button's per-frame state and its package-level
// handlers on the button's shape. Theme reads happen here, at
// generation, so a surrounding Themed scope applies.
func (cv *containerView) attachButton(w *Window, shape *Shape) {
	ring := guiTheme.focusRing
	outline := buttonFocusOutline(cv.labelColor)
	if cv.noFocusRing {
		ring = nil
		outline = focusOutline{}
	}
	bc := shapeButtonColors{
		colors:        cv.colors,
		OnHover:       cv.userOnHover,
		OnAmend:       cv.userAmendLayout,
		opticalDigits: cv.opticalDigits,
		selected:      cv.selected,
		focusRing:     ring,
		outline:       outline,
		labelColor:    cv.labelColor,
		loading:       cv.loading,
		holdDuration:  cv.holdDuration,
		holdAction:    cv.holdAction,
		holdSound:     cv.holdSound,
	}
	if w != nil {
		shape.bc = w.scratch.buttonColors.alloc(bc)
	} else {
		// A separate copy for the nil-window (test) path. Taking
		// &bc itself moved bc to the heap on every call, so the
		// pooled path above paid one allocation per button per
		// frame as well.
		heapBC := bc
		shape.bc = &heapBC
	}
	shape.events.AmendLayout = buttonAmendLayout
	shape.events.OnHover = buttonOnHover
	// buttonOnHover reads no pointer position. An app OnHover may,
	// so only a button without one skips moves inside it (#973).
	shape.events.hoverStatic = cv.userOnHover == nil
}
