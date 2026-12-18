package gui

import "testing"

// popoverTestCfg builds a Popover whose trigger exposes the toggle
// handler through *toggle, so a test can click it without a layout.
func popoverTestCfg(id string, toggle *func(EventCtx)) PopoverCfg {
	return PopoverCfg{
		ID: id,
		Trigger: func(t func(EventCtx)) View {
			*toggle = t
			return Text(TextCfg{Text: "open"})
		},
		Content: []View{Text(TextCfg{Text: "body"})},
	}
}

// floatChild returns the first floating child of layout, or nil.
func floatChild(layout Layout) *Layout {
	for i := range layout.Children {
		if s := layout.Children[i].Shape; s != nil && s.Float {
			return &layout.Children[i]
		}
	}
	return nil
}

func TestPopoverClosedBuildsNoPanel(t *testing.T) {
	w := newTestWindow()
	var toggle func(EventCtx)
	layout := Popover(w, popoverTestCfg("p1", &toggle)).GenerateLayout(w)
	if floatChild(layout) != nil {
		t.Fatal("closed popover must build no floating panel")
	}
	if toggle == nil {
		t.Fatal("Trigger was not called with a toggle")
	}
}

func TestPopoverToggleOpensAndCloses(t *testing.T) {
	w := newTestWindow()
	var toggle func(EventCtx)
	cfg := popoverTestCfg("p2", &toggle)
	Popover(w, cfg).GenerateLayout(w)

	toggle(EventCtx{nil, &Event{}, w})
	if !PopoverIsOpen("p2", w) {
		t.Fatal("toggle should open")
	}
	if !w.IsFocus(ScopeID("p2", "popup")) {
		t.Fatal("opening should focus the panel")
	}
	layout := Popover(w, cfg).GenerateLayout(w)
	panel := floatChild(layout)
	if panel == nil {
		t.Fatal("open popover must build a floating panel")
	}
	if !panel.Shape.Focusable {
		t.Fatal("panel must be focusable")
	}

	toggle(EventCtx{nil, &Event{}, w})
	if PopoverIsOpen("p2", w) {
		t.Fatal("second toggle should close")
	}
}

func TestPopoverFocusLossClosesAndCallsOnDismiss(t *testing.T) {
	w := newTestWindow()
	var toggle func(EventCtx)
	var reason DismissReason
	calls := 0
	cfg := popoverTestCfg("p3", &toggle)
	cfg.OnDismiss = func(r DismissReason, _ *Window) { reason = r; calls++ }
	w.SetFocus("trigger")
	PopoverShow("p3", w)
	layout := Popover(w, cfg).GenerateLayout(w)

	// Focus moves to a widget outside the panel.
	w.SetFocus("other")
	layout.Shape.events.AmendLayout(EventCtx{nil, nil, w})
	if PopoverIsOpen("p3", w) {
		t.Fatal("focus loss should close")
	}
	if w.FocusID() != "other" {
		t.Fatalf("focus was pulled back to %q", w.FocusID())
	}
	if calls != 0 {
		t.Fatal("OnDismiss must be deferred out of the frame pass")
	}
	w.flushDeferredCallbacks()
	if calls != 1 || reason != DismissOutside {
		t.Fatalf("calls=%d reason=%v, want 1 DismissOutside", calls, reason)
	}
}

func TestPopoverFocusInsideContentKeepsOpen(t *testing.T) {
	w := newTestWindow()
	var toggle func(EventCtx)
	cfg := popoverTestCfg("p4", &toggle)
	PopoverShow("p4", w)
	layout := Popover(w, cfg).GenerateLayout(w)

	// An Input inside the panel has an ID under the panel's.
	w.SetFocus(ScopeID("p4", "popup", "field"))
	layout.Shape.events.AmendLayout(EventCtx{nil, nil, w})
	if !PopoverIsOpen("p4", w) {
		t.Fatal("focus on a descendant must keep the popover open")
	}
}

func TestPopoverOutsideDisabledStaysOpen(t *testing.T) {
	w := newTestWindow()
	var toggle func(EventCtx)
	cfg := popoverTestCfg("p5", &toggle)
	cfg.OutsideDisabled = true
	PopoverShow("p5", w)
	Popover(w, cfg).GenerateLayout(w)
	layout := Popover(w, cfg).GenerateLayout(w)
	w.SetFocus("other")
	layout.Shape.events.AmendLayout(EventCtx{nil, nil, w})
	if !PopoverIsOpen("p5", w) {
		t.Fatal("OutsideDisabled must keep the popover open")
	}
}

func TestPopoverEscapeClosesAndRestoresFocus(t *testing.T) {
	w := newTestWindow()
	var toggle func(EventCtx)
	var reason DismissReason
	cfg := popoverTestCfg("p6", &toggle)
	cfg.OnDismiss = func(r DismissReason, _ *Window) { reason = r }
	w.SetFocus("trigger")
	PopoverShow("p6", w)
	Popover(w, cfg).GenerateLayout(w) // copies the callback into state

	// Focus sits on a field inside the panel; the key reached nobody.
	w.SetFocus(ScopeID("p6", "popup", "field"))
	e := &Event{KeyCode: KeyEscape}
	popoverEscape(w, e)
	if !e.IsHandled {
		t.Fatal("Escape should be handled")
	}
	if PopoverIsOpen("p6", w) {
		t.Fatal("Escape should close")
	}
	if w.FocusID() != "trigger" {
		t.Fatalf("focus = %q, want the trigger", w.FocusID())
	}
	if reason != DismissEscape {
		t.Fatalf("reason = %v, want DismissEscape", reason)
	}
}

func TestPopoverEscapeDisabledLeavesKey(t *testing.T) {
	w := newTestWindow()
	var toggle func(EventCtx)
	cfg := popoverTestCfg("p7", &toggle)
	cfg.EscapeDisabled = true
	PopoverShow("p7", w)
	Popover(w, cfg).GenerateLayout(w)
	e := &Event{KeyCode: KeyEscape}
	popoverEscape(w, e)
	if e.IsHandled || !PopoverIsOpen("p7", w) {
		t.Fatal("EscapeDisabled must leave the key and the popover alone")
	}
}

func TestPopoverEscapeIgnoresOtherFocus(t *testing.T) {
	w := newTestWindow()
	PopoverShow("p8", w)
	w.SetFocus("elsewhere")
	e := &Event{KeyCode: KeyEscape}
	popoverEscape(w, e)
	if e.IsHandled || !PopoverIsOpen("p8", w) {
		t.Fatal("Escape with focus outside the panel must not close it")
	}
}

func TestPopoverDismissKeepsFocusMovedElsewhere(t *testing.T) {
	w := newTestWindow()
	w.SetFocus("trigger")
	PopoverShow("p9", w)
	w.SetFocus("other")
	PopoverDismiss("p9", w)
	if w.FocusID() != "other" {
		t.Fatalf("focus = %q, want other", w.FocusID())
	}
}

func TestPlacementFloatPair(t *testing.T) {
	tests := []struct {
		p           Placement
		anchor, tie FloatAttach
	}{
		{PlacementBottomStart, FloatBottomLeft, FloatTopLeft},
		{PlacementBottomCenter, FloatBottomCenter, FloatTopCenter},
		{PlacementBottomEnd, FloatBottomRight, FloatTopRight},
		{PlacementTopStart, FloatTopLeft, FloatBottomLeft},
		{PlacementTopCenter, FloatTopCenter, FloatBottomCenter},
		{PlacementTopEnd, FloatTopRight, FloatBottomRight},
		{PlacementRightStart, FloatTopRight, FloatTopLeft},
		{PlacementRightCenter, FloatMiddleRight, FloatMiddleLeft},
		{PlacementRightEnd, FloatBottomRight, FloatBottomLeft},
		{PlacementLeftStart, FloatTopLeft, FloatTopRight},
		{PlacementLeftCenter, FloatMiddleLeft, FloatMiddleRight},
		{PlacementLeftEnd, FloatBottomLeft, FloatBottomRight},
		{Placement(200), FloatBottomLeft, FloatTopLeft},
	}
	for _, tc := range tests {
		a, o := tc.p.floatPair()
		if a != tc.anchor || o != tc.tie {
			t.Errorf("placement %d = (%v,%v), want (%v,%v)",
				tc.p, a, o, tc.anchor, tc.tie)
		}
	}
}

func TestPopoverPanelUsesPlacementAndOffset(t *testing.T) {
	w := newTestWindow()
	var toggle func(EventCtx)
	cfg := popoverTestCfg("p10", &toggle)
	cfg.Placement = PlacementRightCenter
	cfg.OffsetX, cfg.OffsetY = 4, -2
	PopoverShow("p10", w)
	panel := floatChild(Popover(w, cfg).GenerateLayout(w))
	if panel == nil {
		t.Fatal("no panel")
	}
	s := panel.Shape
	if s.FloatAnchor != FloatMiddleRight || s.FloatTieOff != FloatMiddleLeft ||
		s.FloatOffsetX != 4 || s.FloatOffsetY != -2 || !s.floatAutoFlip {
		t.Fatalf("panel float = %v/%v off %v,%v flip %v",
			s.FloatAnchor, s.FloatTieOff, s.FloatOffsetX, s.FloatOffsetY,
			s.floatAutoFlip)
	}
}

// The key path reaches popoverEscape when no widget handled Escape.
func TestPopoverEscapeWiredIntoKeyDown(t *testing.T) {
	w := newTestWindow()
	PopoverShow("p11", w)
	e := &Event{KeyCode: KeyEscape}
	w.handleKeyDownEvent(&Layout{Shape: &Shape{}}, e)
	if PopoverIsOpen("p11", w) {
		t.Fatal("Escape through handleKeyDownEvent should close")
	}
}

// Focus in an inner panel is also inside the outer one. Escape closes
// the inner popover only and returns focus to the outer panel.
func TestPopoverEscapeClosesInnermostFirst(t *testing.T) {
	w := newTestWindow()
	outer := "o"
	inner := ScopeID(outer, "popup", "in")
	PopoverShow(outer, w)
	w.SetFocus(ScopeID(outer, "popup", "btn"))
	PopoverShow(inner, w)

	e := &Event{KeyCode: KeyEscape}
	popoverEscape(w, e)
	if PopoverIsOpen(inner, w) || !PopoverIsOpen(outer, w) {
		t.Fatalf("inner open=%v outer open=%v, want false/true",
			PopoverIsOpen(inner, w), PopoverIsOpen(outer, w))
	}
	if w.FocusID() != ScopeID(outer, "popup", "btn") {
		t.Fatalf("focus = %q, want the outer panel button", w.FocusID())
	}
}

// An open popover that was not built for several passes is dropped, so
// it does not return open with no focus.
func TestPopoverStaleOpenStateDropped(t *testing.T) {
	w := newTestWindow()
	var toggle func(EventCtx)
	cfg := popoverTestCfg("p12", &toggle)
	w.viewPass = 1 // a real window starts counting before any build
	w.SetFocus("trigger")
	PopoverShow("p12", w)
	Popover(w, cfg).GenerateLayout(w) // stamps seen
	w.viewPass += 5                   // the widget was off screen
	layout := Popover(w, cfg).GenerateLayout(w)
	if PopoverIsOpen("p12", w) || floatChild(layout) != nil {
		t.Fatal("stale open state should be dropped")
	}
	// Focus was still in the dead panel: it goes back to the trigger.
	if w.FocusID() != "trigger" {
		t.Fatalf("focus = %q, want trigger", w.FocusID())
	}
}

// Inside an ID-bearing parent the effective ID is the parent's joined to
// the leaf. State, panel ID and focus must all use it.
func TestPopoverInScopeUsesEffectiveID(t *testing.T) {
	w := newTestWindow()
	var toggle func(EventCtx)
	build := func() Layout {
		return generateViewLayout(Column(ContainerCfg{
			ID: "parent",
			Content: []View{
				Popover(w, popoverTestCfg("sp", &toggle)),
			},
		}), w)
	}
	build()
	eff := ScopeID("parent", "sp")

	PopoverShow(eff, w)
	if !w.IsFocus(ScopeID(eff, "popup")) {
		t.Fatalf("focus = %q, want the scoped panel", w.FocusID())
	}
	root := build()
	var found bool
	var walk func(l *Layout)
	walk = func(l *Layout) {
		if l.Shape != nil && l.Shape.Float && l.Shape.idKey() == ScopeID(eff, "popup") {
			found = true
		}
		for i := range l.Children {
			walk(&l.Children[i])
		}
	}
	walk(&root)
	if !found {
		t.Fatal("open popover must build its panel under the scoped ID")
	}

	PopoverDismiss(eff, w)
	if PopoverIsOpen(eff, w) {
		t.Fatal("PopoverDismiss with the effective ID should close")
	}
}

// Opened with nothing focused, Escape must not leave focus on the
// panel ID of a panel that is gone.
func TestPopoverEscapeWithNoPriorFocusClearsFocus(t *testing.T) {
	w := newTestWindow()
	PopoverShow("p13", w)
	e := &Event{KeyCode: KeyEscape}
	popoverEscape(w, e)
	if PopoverIsOpen("p13", w) {
		t.Fatal("Escape should close")
	}
	if w.FocusID() != "" {
		t.Fatalf("focus = %q, want none", w.FocusID())
	}
}

// PopoverShow on an open popover whose widget left the tree must not be
// undone as stale by the next build.
func TestPopoverShowRestartsStaleCheck(t *testing.T) {
	w := newTestWindow()
	var toggle func(EventCtx)
	cfg := popoverTestCfg("p14", &toggle)
	w.viewPass = 1
	PopoverShow("p14", w)
	Popover(w, cfg).GenerateLayout(w) // stamps seen
	w.viewPass += 5                   // off screen for a while
	PopoverShow("p14", w)
	layout := Popover(w, cfg).GenerateLayout(w)
	if !PopoverIsOpen("p14", w) || floatChild(layout) == nil {
		t.Fatal("a show after the widget returned must stay open")
	}
}

// Closing on focus loss asks for another layout pass, so the panel is
// gone from the next frame even when no OnDismiss runs.
func TestPopoverFocusLossInvalidatesLayout(t *testing.T) {
	w := newTestWindow()
	var toggle func(EventCtx)
	PopoverShow("p15", w)
	layout := Popover(w, popoverTestCfg("p15", &toggle)).GenerateLayout(w)
	w.SetFocus("other")
	w.refresh.Store(0) // forget the refresh the focus change asked for
	layout.Shape.events.AmendLayout(EventCtx{nil, nil, w})
	if w.refresh.Load() == 0 {
		t.Fatal("focus-loss close must request a layout pass")
	}
}

// A right press in a field inside the panel opens the input edit menu
// and moves focus to it. The popover must stay open for that menu, and
// close for a menu that belongs to a field outside the panel.
func TestPopoverStaysOpenForOwnInputMenu(t *testing.T) {
	w := newTestWindow()
	var toggle func(EventCtx)
	cfg := popoverTestCfg("p16", &toggle)
	PopoverShow("p16", w)
	layout := Popover(w, cfg).GenerateLayout(w)
	popup := ScopeID("p16", "popup")

	im := &w.viewState.inputMenu
	im.open, im.owner = true, ScopeID(popup, "field")
	w.SetFocus(inputMenuFocusID)
	layout.Shape.events.AmendLayout(EventCtx{nil, nil, w})
	if !PopoverIsOpen("p16", w) {
		t.Fatal("a menu owned by a field in the panel must keep it open")
	}

	im.owner = "elsewhere"
	layout.Shape.events.AmendLayout(EventCtx{nil, nil, w})
	if PopoverIsOpen("p16", w) {
		t.Fatal("a menu owned by a field outside the panel must close it")
	}
}

// A popover that left the tree and is shown again saves the focus of
// the new show, not the one saved by the stale open.
func TestPopoverShowAfterAbsenceSavesCurrentFocus(t *testing.T) {
	w := newTestWindow()
	var toggle func(EventCtx)
	cfg := popoverTestCfg("p17", &toggle)
	w.viewPass = 1
	w.SetFocus("A")
	PopoverShow("p17", w)
	Popover(w, cfg).GenerateLayout(w) // stamps seen
	w.viewPass += 5                   // the popover left the tree
	w.SetFocus("B")
	PopoverShow("p17", w) // before the popover returns
	e := &Event{KeyCode: KeyEscape}
	popoverEscape(w, e)
	if w.FocusID() != "B" {
		t.Fatalf("focus = %q, want B", w.FocusID())
	}
}

// One pass without the popover, then a show between passes: the show
// starts afresh, saves the current focus and survives the next build.
func TestPopoverShowAfterOnePassAbsence(t *testing.T) {
	w := newTestWindow()
	var toggle func(EventCtx)
	cfg := popoverTestCfg("p18", &toggle)
	w.viewPass = 1
	w.SetFocus("A")
	PopoverShow("p18", w)
	Popover(w, cfg).GenerateLayout(w) // pass 1 builds it: seen = 1
	w.viewPass = 2                    // pass 2 ran without it
	w.SetFocus("B")
	PopoverShow("p18", w)
	w.viewPass = 3
	layout := Popover(w, cfg).GenerateLayout(w)
	if !PopoverIsOpen("p18", w) || floatChild(layout) == nil {
		t.Fatal("a show after a one-pass absence must stay open")
	}
	e := &Event{KeyCode: KeyEscape}
	popoverEscape(w, e)
	if w.FocusID() != "B" {
		t.Fatalf("focus = %q, want B", w.FocusID())
	}
}

// A popover that left the tree long ago does not read as open, so code
// that asks first and shows only when closed still shows it.
func TestPopoverIsOpenFalseForAbsentWidget(t *testing.T) {
	w := newTestWindow()
	var toggle func(EventCtx)
	w.viewPass = 1
	PopoverShow("p19", w)
	Popover(w, popoverTestCfg("p19", &toggle)).GenerateLayout(w)
	if !PopoverIsOpen("p19", w) {
		t.Fatal("a built popover is open")
	}
	w.viewPass = 6
	if PopoverIsOpen("p19", w) {
		t.Fatal("a popover absent for several passes must read closed")
	}
}

// Show and Dismiss called from a command on an idle window ask for a
// rebuild, so the panel appears or goes without another event.
func TestPopoverShowAndDismissRequestLayout(t *testing.T) {
	w := newTestWindow()
	PopoverShow("p20", w)
	if w.refresh.Load() == 0 {
		t.Fatal("PopoverShow must request a layout pass")
	}
	w.refresh.Store(0)
	PopoverDismiss("p20", w)
	if w.refresh.Load() == 0 {
		t.Fatal("PopoverDismiss must request a layout pass")
	}
}
