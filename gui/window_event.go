package gui

// EventFn handles user events, dispatching to child views.
// Called by the backend event loop.
func (w *Window) EventFn(e *Event) {
	if e == nil {
		return
	}
	// Time-travel read-only scrub: while frozen, the app window
	// ignores all user input. The debug window drives restore
	// through QueueCommand, which bypasses this gate because
	// commands flush in FrameFn, not EventFn.
	if w.frozen.Load() {
		return
	}
	w.deliverEvent(e)
}

// deliverEvent is EventFn past the freeze gate. A caller that has already
// read frozen as false uses it, so that a Freeze from another goroutine after
// that read cannot drop the event.
func (w *Window) deliverEvent(e *Event) {
	e.FrameCount = w.frameCount

	if !w.eventAllowed(e) {
		return
	}
	// A button gui has no name for (back, forward) is neither a press
	// nor the release of one: as MouseInvalid it would still fire an
	// any-button OnClick, take focus, or end a left drag's lock (#1098).
	if (e.Type == EventMouseDown || e.Type == EventMouseUp) &&
		e.MouseButton == MouseInvalid {
		return
	}

	if w.inspectorKeyHook(e) {
		return
	}
	if w.inspectorResizeHook(e) {
		return
	}
	if w.clientResizeHook(e) {
		return
	}

	// Top-level layout children represent z-axis layers.
	// Dialogs are modal: route events to last child (dialog layer).
	layout := dialogRoute(w)

	switch e.Type {
	case EventChar:
		w.handleCharEvent(layout, e)
	case EventIMEComposition:
		w.handleIMECompositionEvent(layout, e)
	case EventFocused:
		w.handleFocusedEvent()
	case EventUnfocused:
		w.handleUnfocusedEvent()
	case EventKeyDown:
		w.handleKeyDownEvent(layout, e)
	case EventKeyUp:
		w.handleKeyUpEvent(layout, e)
	case EventMouseDown:
		w.handleMouseDownEvent(layout, e)
	case EventMouseMove:
		w.handleMouseMoveEvent(layout, e)
	case EventMouseUp:
		w.handleMouseUpEvent(layout, e)
	case EventMouseLeave:
		w.pointerLeftWindow()
	case EventMouseScroll:
		w.handleMouseScrollEvent(layout, e)
	case EventResized:
		w.handleResizedEvent(e)
	case EventSoftKeyboard:
		w.handleSoftKeyboardEvent(e)
	case EventFileDropped:
		w.handleFileDroppedEvent(layout, e)
	case EventTouchesBegan, EventTouchesMoved,
		EventTouchesEnded, EventTouchesCancelled:
		w.handleTouch(layout, e)
	default:
		// Unhandled event type.
	}

	if !e.IsHandled && w.OnEvent != nil {
		w.OnEvent(e, w)
	}
	w.captureSnapshot(e)
	// A visibility change asks for no frame here (issue #1170). A window
	// going out of sight draws none, and the path that shows it again
	// marks the shown refresh and wakes the loop once itself.
	if e.Type == EventVisibilityChanged {
		return
	}
	// An idle pointer move changed nothing the arranged frame encodes
	// (window_idle_move.go, #973): no rebuild, and no wake to run one.
	if w.takeIdleMove() {
		return
	}
	w.markLayoutRefresh(refreshInput)
	w.wakeMain()
}

func (w *Window) inspectorKeyHook(e *Event) bool {
	if !inspectorSupported || e.Type != EventKeyDown || e.KeyCode != KeyF12 {
		return false
	}
	inspectorToggle(w)
	e.IsHandled = true
	return true
}

func (w *Window) inspectorResizeHook(e *Event) bool {
	if !inspectorSupported || !w.inspectorEnabled ||
		e.Type != EventKeyDown ||
		e.Modifiers != ModAlt {
		return false
	}
	switch e.KeyCode {
	case KeyLeft:
		inspectorResize(inspectorResizeStep, w)
		e.IsHandled = true
		return true
	case KeyRight:
		inspectorResize(-inspectorResizeStep, w)
		e.IsHandled = true
		return true
	case KeyUp:
		inspectorToggleSide(w)
		e.IsHandled = true
		return true
	}
	return false
}

func (w *Window) handleCharEvent(layout *Layout, e *Event) {
	w.imeClear()
	charHandler(layout, e, w)
}

func (w *Window) handleIMECompositionEvent(layout *Layout, e *Event) {
	imeCompositionHandler(layout, e, w)
}

func (w *Window) handleFocusedEvent() {
	w.focused = true
	// The blink animation was retired while the window sat in the
	// background (syncBlinkCursor). Come back with the caret solid and
	// a fresh 600 ms phase rather than resuming mid-blink; the rebuild
	// EventFn queues re-registers the animation.
	resetBlinkCursorVisible(w)
}

func (w *Window) handleUnfocusedEvent() {
	w.focused = false
	w.imeClear()
	// The key up of a held Space goes to the window that now has focus,
	// so the press would never end: cancel it without a click.
	w.clearKeyPress()
	holdReleaseKey(w)
	// The release of a held pointer goes there too, and a drag would
	// keep its lock with no button held: cancel the gesture without
	// committing it, and close popups that belong to this window.
	// MouseCancel clears the press target and the held button with
	// the lock, so IsPressed cannot stick on (#691).
	w.MouseCancel()
	dismissPopups(w)
	inputDateSettleFocus(w)
	dismissFieldPopups(w)
}

func (w *Window) handleKeyDownEvent(layout *Layout, e *Event) {
	// Before dispatch, so a handler reads the state this key made.
	if keyShowsFocus(e) {
		w.viewState.pointerInput = false
	}
	// Escape cancels a held Space press or a hold-to-action fill without
	// a click, and still goes on to whatever else handles it (closing a
	// dialog, say).
	if e.KeyCode == KeyEscape {
		w.clearKeyPress()
		holdRelease(w)
	}
	// Global commands fire before focus dispatch.
	w.commandDispatch(e, true)
	if !e.IsHandled {
		keydownHandler(layout, e, w)
	}
	if !e.IsHandled && e.KeyCode == KeyEscape &&
		e.Modifiers&modKeyboard == ModNone {
		inputDateEscape(w, e)
		if !e.IsHandled {
			popoverEscape(w, e)
		}
	}
	if !e.IsHandled && e.KeyCode == KeyTab {
		// Match on the keyboard bits only, like scroll dispatch:
		// two backends OR held mouse buttons into Modifiers, and a
		// Ctrl/Alt/Super chord is the focused widget's (or the
		// OS's), not a traversal. Shift+Ctrl+Tab therefore goes
		// nowhere rather than falling through to the next stop.
		switch e.Modifiers & modKeyboard {
		case ModShift:
			if shape, ok := layout.previousFocusable(w); ok {
				w.SetFocus(shape.idKey())
			}
		case ModNone:
			if shape, ok := layout.nextFocusable(w); ok {
				w.SetFocus(shape.idKey())
			}
		}
	}
	// Non-global commands fire as fallback.
	if !e.IsHandled {
		w.commandDispatch(e, false)
	}
}

func (w *Window) handleKeyUpEvent(layout *Layout, e *Event) {
	keyupHandler(layout, e, w)
	// A Space release ends the press whether or not it clicked: the
	// widget may have turned disabled, or an OnKeyUp consumed the key.
	if e.KeyCode == KeySpace {
		w.clearKeyPress()
	}
}

func (w *Window) handleMouseDownEvent(layout *Layout, e *Event) {
	w.pressMouseButton(e.MouseButton)
	// Another button's press during a drag is held, so its release is
	// matched, but it reaches no widget and dismisses nothing (#1099).
	if w.lockDropsPress(e) {
		return
	}
	// After the drop check: a press no widget sees is no part of a run.
	w.stampClickCount(e)
	defer w.beginPressDispatch(e.MouseButton)()
	w.recordPressTarget(e)
	w.setMouseCursor(CursorArrow)
	if inspectorSupported && w.inspectorEnabled {
		panelW := inspectorPanelWidth(w)
		left := inspectorIsLeft(w)
		var inApp bool
		if left {
			inApp = e.MouseX > panelW+inspectorMargin
		} else {
			inApp = e.MouseX < float32(w.windowWidth)-panelW-inspectorMargin
		}
		if inApp {
			if picked := inspectorPickPath(&w.layout, e.MouseX, e.MouseY); picked != "" {
				inspectorSelect(picked, w)
			}
			e.IsHandled = true
		}
	}
	// Dismiss open popups on any mouse down. Cleared
	// before dispatch so handlers can re-open. Focus
	// is only cleared when a popup was actually open
	// to avoid interfering with normal focus flow. A
	// press inside the focused menu dismisses nothing.
	if !w.pressInFocusedMenu(e) && dismissPopups(w) {
		w.ClearFocus()
	}
	// Inspector-handled presses never run the walk, so dev-tool clicks
	// leave app focus alone.
	if !e.IsHandled {
		w.pressWalk(layout, e)
	}
	if !e.IsHandled {
		ss := StateMap[string, bool](w, nsSelect, capModerate)
		ss.Clear()
		cs := StateMap[string, bool](w, nsCombobox, capModerate)
		cs.Clear()
		ds := StateMap[string, bool](w, nsInputDate, capModerate)
		ds.Clear()
	}
}

// pressWalk runs the press walk, then the focus and soft-keyboard
// decisions that read what the walk did. Backend presses, touch taps
// and the drag-scroll tap replay all press through it, so all three
// follow one rule.
func (w *Window) pressWalk(layout *Layout, e *Event) {
	// A press hides the focus ring (#1720). Set before dispatch, so a
	// dialog that a click opens shows no ring either.
	w.viewState.pointerInput = true
	// Before the dialog can close: the pickers inside it close too, or they
	// would reopen with it.
	inputDatePressOutside(w, e.MouseX, e.MouseY)
	datePickerPressOutside(w, e.MouseX, e.MouseY)
	claimed := w.viewState.focusSetCount
	focusBefore := w.FocusID()
	if w.dialogPressOutside(e) {
		// The dismiss gave focus back to a field: its keyboard opens
		// only if the input method starts inside this press.
		w.syncIMEEditContextOnPress(focusBefore, e)
		return
	}
	mouseDownHandler(layout, false, e, w)
	w.blurUnclaimedPress(layout, e, claimed)
	w.syncIMEEditContextOnPress(focusBefore, e)
	w.reshowSoftKeyboardOnPress(layout, e, focusBefore)
}

// blurUnclaimedPress clears focus after a press walk that nothing
// claimed, matching native toolkits. claimed is focusSetCount taken
// before the walk. The count, not the ID, is the signal: composite
// widgets (splitter, slider) set focus from their press callbacks,
// including re-asserting the widget that already holds it, and a
// same-ID compare would blur those.
//
// Three presses keep focus:
//   - Right button, the same exclusion the focus take uses, so a
//     context-menu press keeps focus.
//   - A press that a widget consumed without taking focus: a
//     FocusDisabled button, a custom keypad key. Like a macOS button
//     that refuses first responder, it acts and leaves focus where it
//     is, so a keypad can type into the focused field (issue #770).
//   - A press inside the focused widget's own bounds. A child that
//     consumes the press (the scrollbar of a listbox or a scrollable
//     multiline input) stops the walk before the widget's own focus
//     take runs, and that press must not blur the widget it is in.
//
// A drag-to-scroll claim consumes every press inside its container,
// so the press alone cannot say what was hit. The decision waits: a
// pan blurs when it starts (dragPanOnMouseMove), and a tap decides on
// its replayed press (dragPanOnMouseUp), where the key under it is
// known.
//
// Backend presses and touch taps share it, so both follow one rule.
func (w *Window) blurUnclaimedPress(layout *Layout, e *Event, claimed uint64) {
	if e.MouseButton == MouseRight || w.viewState.focusSetCount != claimed {
		return
	}
	if w.viewState.dragPan.active || e.IsHandled {
		return
	}
	w.blurUnlessPressInFocused(layout, e)
}

// blurUnlessPressInFocused clears focus unless the press point is
// inside the focused widget's bounds.
func (w *Window) blurUnlessPressInFocused(layout *Layout, e *Event) {
	// mouseDownHandler accepts a nil tree, so this must too.
	focusID := w.FocusID()
	if focusID == "" || layout == nil {
		return
	}
	// Tested where the widget is drawn, through any view transforms.
	if ly, ok := findLayoutByFocusID(layout, focusID); ok &&
		layoutHitsWindowPoint(ly, e.MouseX, e.MouseY) {
		return
	}
	w.ClearFocus()
}

func (w *Window) handleMouseMoveEvent(layout *Layout, e *Event) {
	// Before the idle-move return: a move over nothing that reacts still
	// takes the pointer out of a latched scroll container.
	w.wheelLatchMoved(layout, e)
	if w.idleMoveAt(e.MouseX, e.MouseY, e.MouseX, e.MouseY, true) {
		w.skipIdleMove(e.MouseX, e.MouseY, true)
		return
	}
	w.setMouseCursor(CursorArrow)
	w.viewState.menuKeyNav = false
	w.viewState.mousePosX = e.MouseX
	w.viewState.mousePosY = e.MouseY
	w.viewState.mousePosKnown = true
	w.pointerAt(e.MouseX, e.MouseY)
	mouseMoveHandler(layout, e, w)
}

func (w *Window) handleMouseUpEvent(layout *Layout, e *Event) {
	w.releaseMouseButton(e.MouseButton)
	mouseUpHandler(layout, e, w)
	w.endReleaseDispatch()
}

// releasedFromPressOn reports whether the left release being
// dispatched ends a press that went down on the shape with this
// effective ID, or on one of its ID-bearing descendants.
func (w *Window) releasedFromPressOn(effectiveID string) bool {
	return targetWithin(w.viewState.releasedPressTargetID, effectiveID)
}

// pressInFocusedMenu reports whether a press lands inside the menu or
// menu bar that holds focus. Such a press does not dismiss the open
// popups: a menu item runs on the release (menuItemClick), so the menu
// must still be there for it.
func (w *Window) pressInFocusedMenu(e *Event) bool {
	focus := w.FocusID()
	if focus == "" {
		return false
	}
	ly, ok := w.layout.findByID(focus)
	if !ok || ly.Shape == nil ||
		(ly.Shape.A11YRole != AccessRoleMenu &&
			ly.Shape.A11YRole != AccessRoleMenuBar) {
		return false
	}
	// Item IDs are scoped under the menu's, and a press on a disabled
	// item, a separator or a submenu's padding resolves to the panel or
	// the item that owns it, so every press inside the menu is within
	// focus.
	return targetWithin(
		interactionTargetAt(w.layout.Children, e.MouseX, e.MouseY, w), focus)
}

func (w *Window) handleMouseScrollEvent(layout *Layout, e *Event) {
	mouseScrollHandler(layout, e, w)
}

func (w *Window) handleResizedEvent(e *Event) {
	resized := e.WindowWidth != w.windowWidth ||
		e.WindowHeight != w.windowHeight
	w.windowWidth = e.WindowWidth
	w.windowHeight = e.WindowHeight
	if resized {
		dragReorderCancelAll(w)
	}
}

func (w *Window) handleFileDroppedEvent(layout *Layout, e *Event) {
	fileDropHandler(layout, e, w)
}

// eventAllowed returns true when an unfocused window should still
// process this event (right-click, focus, scroll, touch, file drop,
// resize).
func (w *Window) eventAllowed(e *Event) bool {
	if w.focused {
		return true
	}
	// A window exit must clear hover in a background window too, or
	// it comes back to the foreground still lit.
	return e.Type == EventFocused ||
		e.Type == EventMouseLeave ||
		e.Type == EventMouseScroll ||
		e.Type == EventTouchesBegan ||
		e.Type == EventTouchesMoved ||
		e.Type == EventTouchesEnded ||
		e.Type == EventTouchesCancelled ||
		e.Type == EventFileDropped ||
		// Not input: a window resized in the background has to learn
		// its size. macOS drops key status during a fullscreen
		// transition, so that size arrives here too.
		e.Type == EventResized ||
		// The soft keyboard closes as the app loses focus; a
		// dropped report would leave a stale inset behind.
		e.Type == EventSoftKeyboard ||
		// A minimized window has lost focus before it is hidden, and
		// on web blur comes before visibilitychange (issue #1170).
		e.Type == EventVisibilityChanged ||
		// Monitors change while the user is in another app, for
		// example in the display settings (issue #1417).
		e.Type == EventScreensChanged ||
		(e.Type == EventMouseDown && e.MouseButton == MouseRight)
}

// dismissPopups clears all open popup state maps and returns
// true if any were open.
func dismissPopups(w *Window) bool {
	a := clearStateMap[string, contextMenuState](w, nsContextMenu)
	b := clearStateMap[string, rtfLinkMenuState](w, nsRtfLinkMenu)
	c := clearStateMap[string, string](w, nsMenu)
	// owner stays: the arrange pass reads it to settle focus
	// (inputMenuOverlay).
	d := w.viewState.inputMenu.open
	w.viewState.inputMenu.open = false
	return a || b || c || d
}

// dismissFieldPopups closes open select and combobox dropdowns and
// date field calendars. It stays separate from dismissPopups on
// purpose: the mouse-down path
// clears these only when nothing handled the press (so a click on
// the field itself still toggles), while window-unfocus and a modal
// dialog close them unconditionally — there is no toggle to protect.
func dismissFieldPopups(w *Window) {
	clearStateMap[string, bool](w, nsSelect)
	clearStateMap[string, bool](w, nsCombobox)
	clearStateMap[string, bool](w, nsInputDate)
}

// clearStateMap clears a state map if it exists and is non-empty.
func clearStateMap[K comparable, V any](w *Window, ns string) bool {
	sm := StateMapRead[K, V](w, ns)
	if sm == nil || sm.Len() == 0 {
		return false
	}
	sm.Clear()
	return true
}
