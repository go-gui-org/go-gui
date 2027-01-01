package gui

import (
	"math/bits"
	"slices"
)

// window_interaction_state.go — hover and press state a view reads
// while it is built (issue #587, docs/specs/build-time-interaction-state.md).
//
// Generation has no geometry for the frame it is building, so the
// answer comes from the last arranged frame: layoutArrange records the
// shape under the pointer, a left press records the shape it landed
// on, and IsHovered / IsPressed compare against those records. When the
// recorded hover target changes, the arrange pass asks for one more
// layout pass, which FrameFn runs in the same frame, so the new look is
// on screen in the frame the pointer moved.

// pointerOffWindow parks the pointer position after it leaves the
// window, far outside any shape, so the hover and mouse-leave passes
// see the exit too.
const pointerOffWindow float32 = -1 << 20

// IsHovered reports whether the pointer was over the widget with this
// effective ID, or over one of its ID-bearing descendants, in the last
// arranged frame. Read it while building a view to pick a look.
//
// effectiveID is the widget's effective ID: a leaf under an ID-bearing
// ancestor is addressed by its full path ("detail:nav"), not by the
// leaf its Cfg was written with. Inside GenerateLayout use
// w.EffID(cfg.ID); read one back with [Window.ResolveID].
//
// Only the topmost shape counts: a float, dialog or other shape drawn
// over the widget blocks it, even one with no handlers. That differs
// from OnHover, which is event dispatch and reaches the deepest
// OnHover handler under covering shapes. Disabled shapes never hover.
// While the mouse is locked (a drag), the value stays as it was.
//
// Change only what sits inside the widget's bounds (inner padding,
// colors, gradients, children). A look that moves or resizes the
// hovered shape itself can pull it out from under a still pointer,
// and the look then flips every frame.
//
// Known limits: a child with an absolute ID (one containing ":") does
// not make its parent hovered, and a window that is not focused
// receives no mouse moves, so it records no new hover.
//
// Main-thread only, like [Window.IsFocus]: no lock is taken.
// exportaudit:keep — public seam for views with their own GenerateLayout
func (w *Window) IsHovered(effectiveID string) bool {
	return targetWithin(w.viewState.hoverTargetID, effectiveID)
}

// IsPressed reports whether a left-button press (or touch) that
// started on the widget with this effective ID, or on one of its
// ID-bearing descendants, is still held. The press stays recorded
// when the pointer moves off the widget until the button is released;
// a look for "pressed and still over it" uses IsPressed(id) &&
// IsHovered(id).
//
// It is also true while a Space key down holds the widget pressed:
// ClickOnSpace presses on key down and clicks on key up, and a focus
// change, window blur or Escape cancels the press. Enter
// (ClickOnEnter) clicks on key down and leaves no press.
//
// effectiveID follows the same rules as [Window.IsHovered].
//
// Main-thread only, like [Window.IsFocus]: no lock is taken.
// exportaudit:keep — public seam for views with their own GenerateLayout
func (w *Window) IsPressed(effectiveID string) bool {
	return w.isMousePressed(effectiveID) || w.isKeyPressed(effectiveID)
}

// isMousePressed reports whether the held left button went down on the
// widget with this effective ID, or on one of its ID-bearing
// descendants. A hover pass reads this, not the held button: a press
// that began on another shape (a menu item that closed under the
// pointer, a drag from empty space) is not a press of what the pointer
// crosses now.
func (w *Window) isMousePressed(effectiveID string) bool {
	return targetWithin(w.viewState.pressTargetID, effectiveID)
}

// isKeyPressed reports whether a held Space key presses the widget with
// this effective ID, or one of its ID-bearing descendants.
func (w *Window) isKeyPressed(effectiveID string) bool {
	return targetWithin(w.viewState.keyPressTargetID, effectiveID)
}

// clearKeyPress ends a held Space press. When one was held, the layout
// is rebuilt so a pressed look goes away in the same frame. Safe under
// w.mu: InvalidateLayout only sets a flag and posts a wake.
func (w *Window) clearKeyPress() {
	if w.viewState.keyPressTargetID == "" {
		return
	}
	w.viewState.keyPressTargetID = ""
	w.InvalidateLayout()
}

// targetWithin reports whether target is id or lies under it: equal,
// or id followed by a ":" segment boundary. Compares in place, so it
// allocates nothing.
func targetWithin(target, id string) bool {
	if id == "" || len(target) < len(id) || target[:len(id)] != id {
		return false
	}
	return len(target) == len(id) || target[len(id)] == ':'
}

// recordHoverTarget stores the shape under the pointer after the
// arrange pass and asks for another layout pass when it changed, so a
// view reading IsHovered is rebuilt with the new answer. Runs under
// w.mu from layoutArrange; InvalidateLayout only sets a flag and posts
// a wake, so it is safe there.
func (w *Window) recordHoverTarget(layers []Layout) {
	if w.mouseIsLocked() {
		// Frozen, not cleared: a drag keeps the look it started with.
		return
	}
	target := ""
	if w.viewState.pointerInWindow {
		target = interactionTargetAt(layers,
			w.viewState.pointerX, w.viewState.pointerY, w)
	}
	if target == w.viewState.hoverTargetID {
		return
	}
	w.viewState.hoverTargetID = target
	w.InvalidateLayout()
}

// mouseButtonBit returns the bit btn takes in mouseButtonsHeld, or 0
// for a value with no bit (MouseInvalid), which then never reads as
// held.
func mouseButtonBit(btn MouseButton) uint16 {
	if btn >= 16 {
		return 0
	}
	return 1 << btn
}

// pressMouseButton marks btn as held. Other held buttons stay held.
func (w *Window) pressMouseButton(btn MouseButton) {
	w.viewState.mouseButtonsHeld |= mouseButtonBit(btn)
}

// beginPressDispatch marks btn's press as the one being dispatched,
// so a lock taken by it is owned by btn (#1099). The returned func
// ends the mark.
func (w *Window) beginPressDispatch(btn MouseButton) func() {
	w.viewState.pressDispatching = mouseButtonBit(btn)
	return w.endPressDispatch
}

func (w *Window) endPressDispatch() {
	w.viewState.pressDispatching = 0
}

// releaseMouseButton clears btn alone. The press target belongs to
// the left button (recordPressTarget), so only a left release ends
// it: a right click during a left drag keeps IsPressed true (#1098).
//
// The target a left release ends moves to releasedPressTargetID, where
// the release's OnMouseUp handlers read it (releasedFromPressOn). Every
// release path passes here (a backend release, a touch lift, a
// drag-scroll tap), so all of them keep it; each clears it with
// endReleaseDispatch once its handlers have run.
func (w *Window) releaseMouseButton(btn MouseButton) {
	bit := mouseButtonBit(btn)
	if w.viewState.mouseButtonsHeld&bit == 0 {
		// The same release again: dragPanOnMouseUp runs inside the
		// window's own release, which already moved the target aside.
		// Writing it again would wipe it before the tap replay's
		// release reaches the item.
		return
	}
	w.viewState.mouseButtonsHeld &^= bit
	w.viewState.releasedPressTargetID = ""
	if btn == MouseLeft {
		w.viewState.releasedPressTargetID = w.viewState.pressTargetID
		w.viewState.pressTargetID = ""
	}
}

// endReleaseDispatch drops the target releaseMouseButton kept, once the
// release's handlers have run.
func (w *Window) endReleaseDispatch() {
	w.viewState.releasedPressTargetID = ""
}

// clearHeldMouseButtons drops every held button and the press
// target, for paths where no release will arrive (capture loss).
func (w *Window) clearHeldMouseButtons() {
	w.viewState.mouseButtonsHeld = 0
	w.viewState.droppedPresses = 0
	w.viewState.pressTargetID = ""
	w.viewState.releasedPressTargetID = ""
}

// heldMouseButton is the one button EventCtx.MouseButton reports
// while buttons are down: the lowest held one, so left wins over
// right and middle. MouseInvalid when none is held.
func (w *Window) heldMouseButton() MouseButton {
	held := w.viewState.mouseButtonsHeld
	if held == 0 {
		return MouseInvalid
	}
	return MouseButton(bits.TrailingZeros16(held))
}

// recordPressTarget stores the shape a left press lands on. Called
// where pressMouseButton is called, for backend presses and touch-synthesized
// ones alike, and hit-tests the last arranged frame the event was
// aimed at. A press while the mouse is locked belongs to the drag.
func (w *Window) recordPressTarget(e *Event) {
	if e.MouseButton != MouseLeft || w.mouseIsLocked() {
		return
	}
	w.viewState.pressTargetID = interactionTargetAt(w.layout.Children,
		e.MouseX, e.MouseY, w)
}

// pointerAt records where the pointer is for the next hover record: a
// mouse move, or a touch press or drag. mousePosX/Y stays the mouse's
// own, so a touch does not change OnHover dispatch.
func (w *Window) pointerAt(x, y float32) {
	w.viewState.pointerX = x
	w.viewState.pointerY = y
	w.viewState.pointerInWindow = true
}

// pointerLifted handles the last finger lifting: nothing stays
// hovered. mousePosX/Y is left alone, so OnHover dispatch is
// unchanged; the press is cleared by the synthesized release.
func (w *Window) pointerLifted() {
	w.viewState.pointerInWindow = false
	w.viewState.hoverTargetID = ""
}

// pointerLeftWindow handles a mouse exit from the window. Nothing stays
// hovered, and the position moves off-window so OnHover stops firing
// and OnMouseLeave fires on the next arrange pass. The press, if any,
// is left to the button release, which still arrives.
func (w *Window) pointerLeftWindow() {
	w.pointerLifted()
	w.wheelLatchClear()
	w.viewState.mousePosX = pointerOffWindow
	w.viewState.mousePosY = pointerOffWindow
}

// interactionTargetAt returns the effective ID of the enabled,
// ID-bearing shape the point (x, y) is over, or "".
//
// Layers are tried topmost first, and the first layer holding any
// shape under the point decides, even when that shape carries no ID:
// what is drawn on top blocks what is below. When the path inside that
// layer holds no usable ID, a float layer's target is the nearest
// enabled ID-bearing ancestor of the tree it was lifted from, the same
// widget a click there reaches (#661). While a dialog is visible
// only the dialog layer and the layers above it (its lifted floats,
// the inspector panel) are tried, the same rule event dispatch
// applies.
func interactionTargetAt(layers []Layout, x, y float32, w *Window) string {
	layers = pointerLayers(layers, w)
	for i := range slices.Backward(layers) {
		if id, hit := interactionTargetDepth(&layers[i], x, y, 0); hit {
			if id == "" {
				id = liftedFromTarget(&layers[i])
			}
			return id
		}
	}
	return ""
}

// pointerLayers returns the layers the pointer can reach, bottom to
// top: all of them, or while a dialog is visible the dialog layer and
// the layers above it, the same rule event dispatch applies. A dialog
// that is visible but not yet a layer leaves the top layer alone.
func pointerLayers(layers []Layout, w *Window) []Layout {
	if len(layers) == 0 || !w.dialogCfg.visible {
		return layers
	}
	if d := dialogLayerIndex(layers); d >= 0 {
		return layers[d:]
	}
	return layers[len(layers)-1:]
}

// layoutAtPoint returns the deepest shape under the window point
// (x, y) in the topmost layer that holds any shape there, or nil. The
// layers are tried as interactionTargetAt tries them.
func layoutAtPoint(layers []Layout, x, y float32, w *Window) *Layout {
	layers = pointerLayers(layers, w)
	for i := range slices.Backward(layers) {
		if hit := layoutAtPointDepth(&layers[i], x, y, 0); hit != nil {
			return hit
		}
	}
	return nil
}

// layoutAtPointDepth is the walk interactionTargetDepth makes, but it
// returns the deepest shape hit rather than an ID on its path.
func layoutAtPointDepth(layout *Layout, x, y float32, depth int) *Layout {
	if overMaxDepth(depth) || layout.Shape == nil {
		return nil
	}
	shape := layout.Shape
	x, y = xfCoordsInverse(shape, x, y)
	cx, cy := x, y
	if shape.QuarterTurns > 0 {
		cx, cy = rotateCoordsInverse(shape, x, y)
	}
	for i := range slices.Backward(layout.Children) {
		if hit := layoutAtPointDepth(&layout.Children[i], cx, cy, depth+1); hit != nil {
			return hit
		}
	}
	if !shape.PointInShape(x, y) {
		return nil
	}
	return layout
}

// interactionTargetDepth finds the deepest shape under (x, y) in
// layout, children topmost first, then climbs back out of the recursion
// to the nearest enabled ID-bearing shape on that path. hit reports
// whether any shape was under the point; id is "" when the path held no
// usable ID. Climbing the recursion rather than Parent pointers keeps
// the walk inside the layer: a float's Parent still points at the tree
// it was lifted from.
func interactionTargetDepth(layout *Layout, x, y float32, depth int) (string, bool) {
	if overMaxDepth(depth) {
		return "", false
	}
	shape := layout.Shape
	if shape == nil {
		return "", false
	}
	// A transformed shape and its children are hit tested in its own
	// frame.
	x, y = xfCoordsInverse(shape, x, y)
	// Children of a rotated container are hit-tested in its unrotated
	// frame, as layoutHoverDepth does.
	cx, cy := x, y
	if shape.QuarterTurns > 0 {
		cx, cy = rotateCoordsInverse(shape, x, y)
	}
	for i := range slices.Backward(layout.Children) {
		id, hit := interactionTargetDepth(&layout.Children[i], cx, cy, depth+1)
		if !hit {
			continue
		}
		if id != "" {
			return id, true
		}
		// A shape below this one was hit but carried no usable ID:
		// this shape is the nearest candidate on the path.
		return enabledIDKey(shape), true
	}
	if !shape.PointInShape(x, y) {
		return "", false
	}
	return enabledIDKey(shape), true
}

// liftedFromTarget climbs Parent from a layer root to the nearest
// enabled ID-bearing shape. A float's Parent still points at the
// container it was lifted from; the main tree and injected overlays
// have a nil Parent, so they yield "". The climb skips a disabled
// ancestor the same way interactionTargetDepth does inside a layer.
func liftedFromTarget(layer *Layout) string {
	// The depth cap also ends the climb on a malformed Parent cycle.
	for p, depth := layer.Parent, 0; p != nil && !overMaxDepth(depth); p, depth = p.Parent, depth+1 {
		if p.Shape == nil {
			continue
		}
		if id := enabledIDKey(p.Shape); id != "" {
			return id
		}
	}
	return ""
}

// enabledIDKey returns the shape's effective ID when it can be a hover
// or press target, otherwise "".
func enabledIDKey(s *Shape) string {
	if s.Disabled {
		return ""
	}
	return s.idKey()
}

// fixupInteractionLocked repairs held pointer state against the
// composed tree, next to fixupFocusLocked. A press whose target left
// the tree or went disabled can never release cleanly: without this
// the release fires a click on whatever took its place (#691, gap
// 3). An open popup whose field is gone or disabled has nothing to
// anchor to. A modal dialog's opening ends pointer gestures and popups
// outright — the pointer still belongs to the user, but the background
// no longer answers it. Runs under w.mu once per full Update; every
// arm is guarded so a quiet frame pays one branch.
func (w *Window) fixupInteractionLocked() {
	// Only on the first frame of each dialog. Doing this on every frame
	// the dialog is up also closed a Select, Combobox or menu opened
	// inside the dialog, and cancelled every drag there (issue #810).
	// After the cut, events route only to the dialog layer, so nothing
	// new can start in the background.
	if w.dialogCfg.visible && !w.dialogCfg.interactionCut {
		w.dialogCfg.interactionCut = true
		w.viewState.pressTargetID = ""
		if w.mouseIsLocked() {
			w.MouseCancel()
		}
		dismissPopups(w)
		dismissFieldPopups(w)
		return
	}
	if id := w.viewState.pressTargetID; id != "" {
		ly, ok := w.layout.findByID(id)
		if !ok || ly.Shape.Disabled {
			w.viewState.pressTargetID = ""
		}
	}
	fixupPopupMaps(w)
}

// fixupPopupMaps closes popups whose field left the tree or went
// disabled. Whole-map clearing is wrong here: one dead field must
// not close its siblings' popups.
//
// Runs every layout frame. A Range walk finds a dead field without the
// slice Keys allocates, so a frame with a popup open allocates nothing.
// Range forbids Delete inside the walk, so each dead field is deleted
// after its own walk; dead fields are rare, and a frame without one
// walks once.
func fixupPopupMaps(w *Window) {
	for _, ns := range []string{nsSelect, nsCombobox, nsInputDate} {
		sm := StateMapRead[string, bool](w, ns)
		if sm == nil || sm.Len() == 0 {
			continue
		}
		for {
			dead := ""
			sm.Range(func(id string, _ bool) bool {
				if ly, ok := w.layout.findByID(id); !ok || ly.Shape.Disabled {
					dead = id
					return false
				}
				return true
			})
			if dead == "" {
				break
			}
			sm.Delete(dead)
		}
	}
}

// mouseLockOwnerButton is the button that owns the mouse lock, or
// MouseInvalid when the lock has no owner (#1099).
func (w *Window) mouseLockOwnerButton() MouseButton {
	owner := w.viewState.mouseLockOwner
	if owner == 0 {
		return MouseInvalid
	}
	return MouseButton(bits.TrailingZeros16(owner))
}

// lockDropsButton reports whether an event of btn belongs to no one
// while the mouse is locked: the lock has an owner, btn is another
// button, and the owner is still held. Such a press or release must
// neither end the drag nor reach the widgets under it (#1099). Once
// the owner is up the lock is stale, and any button reaches it again
// so it can still end.
func (w *Window) lockDropsButton(btn MouseButton) bool {
	owner := w.viewState.mouseLockOwner
	return owner != 0 && mouseButtonBit(btn) != owner &&
		w.viewState.mouseButtonsHeld&owner != 0 && w.mouseIsLocked()
}

// lockDropsPress reports whether a press is dropped by the lock: one
// of another button during a drag, when the lock takes no presses
// itself. A lock with a MouseDown callback asked for every press.
// It records the drop, so the release of that button is dropped too,
// even when it comes after the lock ended. A press that is not
// dropped clears the record, so a lost release cannot eat a later one.
func (w *Window) lockDropsPress(e *Event) bool {
	bit := mouseButtonBit(e.MouseButton)
	if w.viewState.mouseLock.lockedMouseDown() == nil &&
		w.lockDropsButton(e.MouseButton) {
		w.viewState.droppedPresses |= bit
		return true
	}
	w.viewState.droppedPresses &^= bit
	return false
}

// takeDroppedRelease reports whether this release belongs to a press
// the lock dropped, and clears that record. No widget saw the press,
// so no widget gets the release.
func (w *Window) takeDroppedRelease(btn MouseButton) bool {
	bit := mouseButtonBit(btn)
	if w.viewState.droppedPresses&bit == 0 {
		return false
	}
	w.viewState.droppedPresses &^= bit
	// A lock owned by this button was taken by the press itself: a handler
	// closed a modal and started a drag. The drag needs its release. A lock
	// with no MouseUp cannot take it, and it would fall through to the app.
	return !w.lockOwnedBy(bit) || w.viewState.mouseLock.MouseUp == nil
}

// lockOwnedBy reports whether the mouse is locked by a press of the button
// with bit.
func (w *Window) lockOwnedBy(bit uint16) bool {
	return w.viewState.mouseLockOwner == bit && w.mouseIsLocked()
}

// cancelMouseLock unlocks the mouse and runs the lock's Cancel hook. Unlike
// MouseCancel it keeps the held buttons: a caller whose drag never had a
// button (an assistive press) must not erase a real press elsewhere.
// No-op when the mouse is not locked.
func (w *Window) cancelMouseLock() {
	if !w.mouseIsLocked() {
		return
	}
	cancel := w.viewState.mouseLock.Cancel
	w.MouseUnlock()
	if cancel != nil {
		cancel(w)
	}
	w.InvalidateLayout()
}
