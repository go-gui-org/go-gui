package gui

import "time"

// drag_reorder.go provides shared drag-to-reorder infrastructure
// for ListBox, TabControl, and Tree widgets. One active drag at
// a time (mouse_lock exclusivity). Uses existing FLIP animation
// (AnimateLayout), floating layers, and MouseLock.
//
// # Lifecycle
//
// The drag has three phases: start, track, drop, managed through
// dragReorderState stored in a keyed state map (one per widget).
//
// ## 1. Start (dragReorderStart)
//
// Triggered from a row's OnClick handler. Captures a snapshot:
//   - Mouse position and item geometry (x, y, width, height)
//   - Parent position (for float offset math later)
//   - Source index within the sibling list
//   - Item midpoints: a single walk of the layout tree collects
//     each sibling's axis midpoint for fast binary search during
//     tracking
//   - Scroll position at start (for compensating auto-scroll drift)
//   - ID signature: FNV-1a hash of the sibling IDs, used to detect
//     if the backing list mutates mid-drag
//
// Then calls MouseLock which captures all subsequent mouse events
// until release.
//
// ## 2. Track (dragReorderOnMouseMove)
//
// Called on every mouse move while locked. Two-stage process:
//
// Threshold gate: Until the cursor moves 5px along the drag axis,
// nothing activates. This prevents accidental drags from clicks.
//
// Index calculation (dual strategy):
//  1. Midpoint binary search (preferred): Uses the precomputed
//     midpoints array. Binary search finds which gap the cursor
//     falls in. O(log n). Only used when scroll hasn't changed
//     since start (midpoints are absolute coordinates).
//  2. Uniform fallback: If midpoints are invalid (scrolled, or
//     layouts unavailable), estimates the index from
//     (cursor - list_start) / item_size, assuming uniform heights.
//
// Auto-scroll: If the cursor is within 40px of the scroll
// container's edge, scrolls proportionally (closer = faster).
// A repeating 16ms animation timer keeps scrolling even when the
// mouse is stationary.
//
// Mutation detection: Each move checks the ID signature against
// the latest idsMeta. If the backing list changed (items
// added/removed externally), the drag is cancelled.
//
// When currentIndex changes, a FLIP layout animation is triggered
// so siblings animate into their new positions.
//
// ## 3. Drop (dragReorderOnMouseUp)
//
// On mouse release:
//  1. Checks ID signature one more time; cancels if list mutated
//  2. Computes (movedID, beforeID) from source and gap indices.
//     beforeID is "" when dropping at the end.
//  3. Skips the callback if the gap is at sourceIndex or
//     sourceIndex + 1 (no-op: item didn't move)
//  4. Fires onReorder(movedID, beforeID, w) and triggers
//     a FLIP animation
//
// # Visual rendering (per frame)
//
// During Tree / ListBox / TabControl rebuild:
//   - The source item is excluded from normal content and its view
//     is captured as ghostContent
//   - A transparent gap spacer (same size as the item) is inserted
//     at currentIndex
//   - A floating ghost follows the cursor, offset from the parent
//     by the delta between current and start mouse positions.
//     It has 85% opacity and a drop shadow.
//
// # Keyboard path (dragReorderKeyboardMove)
//
// Alt+Arrow directly computes (movedID, beforeID) from the
// current focus index and fires onReorder immediately. No drag
// state, no ghost, just a FLIP animation. Moving down uses
// currentIndex + 2 as the before-target because the gap model
// counts slots between items.
//
// # Cancel
//
// Escape key sets cancelled = true, unlocks the mouse, triggers a
// rebuild (which sees cancelled and hides ghost/gap), then clears
// state.

const (
	dragReorderThreshold    = float32(5.0)
	dragReorderScrollZone   = float32(40.0)
	dragReorderScrollSpeed  = float32(4.0)
	dragReorderScrollAnimID = "gui.drag_reorder.scroll"
	dragGhostOpacity        = float32(0.85)
	dragGhostShadowBlur     = float32(8.0)
	dragGhostShadowOffY     = float32(2.0)
)

// DragReorderAxis selects the primary drag axis.
type dragReorderAxis uint8

// Axis values for DragReorderAxis.
const (
	dragReorderVertical dragReorderAxis = iota
	dragReorderHorizontal
)

// dragReorderState tracks an in-progress drag-reorder operation.
type dragReorderState struct {
	itemID        string
	itemLayoutIDs []string
	itemMids      []float32
	sourceIndex   int
	currentIndex  int
	itemCount     int
	idsLen        int
	idsHash       uint64
	midsOffset    int
	startMouseX   float32
	startMouseY   float32
	mouseX        float32
	mouseY        float32
	itemX         float32
	itemY         float32
	itemWidth     float32
	itemHeight    float32
	parentX       float32
	parentY       float32
	// parentWidth and parentRTL place the ghost. A float in an RTL
	// parent is anchored to the parent's right edge with its X offset
	// mirrored (floatPosition), so the ghost must give its offset from
	// that edge.
	parentWidth float32
	parentRTL   bool
	scrollID    string
	// mirrored is set when the items run right to left on screen (a
	// horizontal drag in an RTL row). The drag then works on -X, so
	// item order and axis order agree again and the index math stays
	// the LTR math (#1359).
	mirrored bool
	// dropCue is resolved by the widget at generation time and rides
	// the drag state: the drop fires from a MouseLock callback with a
	// nil Layout, so there is no shape left to read a cue off
	// (issue #468).
	dropCue           SoundCue
	containerStart    float32
	containerEnd      float32
	startScrollX      float32
	startScrollY      float32
	started           bool
	active            bool
	cancelled         bool
	layoutsValid      bool
	scrollTimerActive bool
}

// dragReorderIDsMeta stores a snapshot of the item IDs' length
// and hash for mutation detection.
type dragReorderIDsMeta struct {
	idsLen  int
	idsHash uint64
}

// --- state accessors ---

func dragReorderGet(w *Window, key string) dragReorderState {
	sm := StateMap[string, dragReorderState](w, nsDragReorder, capFew)
	v, ok := sm.Get(key)
	if !ok {
		return dragReorderState{}
	}
	return v
}

func dragReorderSet(w *Window, key string, state dragReorderState) {
	sm := StateMap[string, dragReorderState](w, nsDragReorder, capFew)
	sm.Set(key, state)
}

func dragReorderClear(w *Window, key string) {
	sm := StateMap[string, dragReorderState](w, nsDragReorder, capFew)
	sm.Delete(key)
}

func dragReorderIDsMetaSet(w *Window, key string, ids []string) {
	sm := StateMap[string, dragReorderIDsMeta](
		w, nsDragReorderIDsMeta, capFew)
	sm.Set(key, dragReorderIDsMeta{
		idsLen:  len(ids),
		idsHash: dragReorderIDsSignature(ids),
	})
}

func dragReorderIDsMetaGet(w *Window, key string) (dragReorderIDsMeta, bool) {
	sm := StateMapRead[string, dragReorderIDsMeta](
		w, nsDragReorderIDsMeta)
	if sm == nil {
		return dragReorderIDsMeta{}, false
	}
	return sm.Get(key)
}

func dragReorderIDsChanged(state dragReorderState, meta dragReorderIDsMeta) bool {
	return state.idsLen != meta.idsLen || state.idsHash != meta.idsHash
}

// --- lifecycle functions ---

// dragReorderStartCfg groups parameters for dragReorderStart.
type dragReorderStartCfg struct {
	OnReorder     func(string, string, EventCtx)
	Layout        *Layout
	Event         *Event
	DragKey       string
	ItemID        string
	ItemIDs       []string
	ItemLayoutIDs []string
	Index         int
	MidsOffset    int
	ScrollID      string
	Axis          dragReorderAxis
	// DropCue sounds when the drag ends on a real move. A cancel and
	// a drop that lands where the item already was stay silent: the
	// drag itself is never the cue (issue #468).
	DropCue SoundCue
}

// dragReorderStart initiates a drag-reorder from an OnClick
// handler. Captures initial mouse/item positions and locks
// the mouse.
func dragReorderStart(cfg dragReorderStartCfg, w *Window) {
	// No partial start: without a layout, a shape or an event there
	// is no geometry to seed, and locking the mouse without state
	// strands the drag. Matches the Event/Layout guard in
	// view_color_drag.
	layout := cfg.Layout
	e := cfg.Event
	if layout == nil || layout.Shape == nil || e == nil {
		return
	}
	// An assistive technology's activate is a press with no button held,
	// so no release follows it. A drag started from it would keep the
	// mouse lock until some later release. Such a press only selects; the
	// caller's click handler still runs after this returns.
	if e.a11yPress {
		return
	}
	dragKey := cfg.DragKey
	index := cfg.Index
	itemID := cfg.ItemID
	axis := cfg.Axis
	itemIDs := cfg.ItemIDs
	onReorder := cfg.OnReorder
	itemLayoutIDs := cfg.ItemLayoutIDs
	midsOffset := cfg.MidsOffset
	scrollID := cfg.ScrollID
	var parentX, parentY, parentWidth float32
	parentRTL := false
	if layout.Parent != nil && layout.Parent.Shape != nil {
		parentX = layout.Parent.Shape.X
		parentY = layout.Parent.Shape.Y
		parentWidth = layout.Parent.Shape.Width
		parentRTL = effectiveTextDir(layout.Parent.Shape) == TextDirRTL
	}

	var containerStart, containerEnd float32
	if scrollID != "" && layout.Parent != nil && layout.Parent.Shape != nil {
		switch axis {
		case dragReorderVertical:
			containerStart = layout.Parent.Shape.Y
			containerEnd = layout.Parent.Shape.Y +
				layout.Parent.Shape.Height
		case dragReorderHorizontal:
			containerStart = layout.Parent.Shape.X
			containerEnd = layout.Parent.Shape.X +
				layout.Parent.Shape.Width
		}
	}

	var startScrollX, startScrollY float32
	if scrollID != "" {
		// Default 0: unscrolled position when no offset recorded yet.
		if smx := w.scrollXRead(); smx != nil {
			startScrollX = smx.GetOr(scrollID, 0)
		}
		if smy := w.scrollYRead(); smy != nil {
			startScrollY = smy.GetOr(scrollID, 0)
		}
	}

	itemMids, midsOK := dragReorderItemMidsFromLayouts(
		axis, itemLayoutIDs, w)
	if !midsOK {
		itemMids = nil
	}
	layoutsValid := len(itemMids) > 0 &&
		len(itemMids) == len(itemLayoutIDs)

	// An RTL row places its first item at the right edge, so the
	// midpoints fall as the index rises and the binary search, which
	// needs them to rise, found no slot. Negating X puts them back in
	// rising order. itemMids is this call's own slice, so the negation
	// changes nothing the caller holds.
	mirrored := axis == dragReorderHorizontal && dragReorderRowRTL(layout)
	if mirrored {
		for i := range itemMids {
			itemMids[i] = -itemMids[i]
		}
	}

	layoutIDs := make([]string, len(itemLayoutIDs))
	copy(layoutIDs, itemLayoutIDs)

	// Copy: the lock closure below outlives this call and reads
	// itemIDs on drop, so it must not alias the caller's slice.
	ids := make([]string, len(itemIDs))
	copy(ids, itemIDs)

	state := dragReorderState{
		started:        true,
		sourceIndex:    index,
		currentIndex:   index,
		itemCount:      len(itemIDs),
		idsLen:         len(itemIDs),
		idsHash:        dragReorderIDsSignature(itemIDs),
		itemLayoutIDs:  layoutIDs,
		itemMids:       itemMids,
		startMouseX:    e.MouseX + layout.Shape.X,
		startMouseY:    e.MouseY + layout.Shape.Y,
		mouseX:         e.MouseX + layout.Shape.X,
		mouseY:         e.MouseY + layout.Shape.Y,
		itemX:          layout.Shape.X,
		itemY:          layout.Shape.Y,
		itemWidth:      layout.Shape.Width,
		itemHeight:     layout.Shape.Height,
		parentX:        parentX,
		parentY:        parentY,
		parentWidth:    parentWidth,
		parentRTL:      parentRTL,
		itemID:         itemID,
		scrollID:       scrollID,
		dropCue:        cfg.DropCue,
		containerStart: containerStart,
		containerEnd:   containerEnd,
		startScrollX:   startScrollX,
		startScrollY:   startScrollY,
		layoutsValid:   layoutsValid,
		midsOffset:     midsOffset,
		mirrored:       mirrored,
	}
	dragReorderSet(w, dragKey, state)
	w.MouseLock(dragReorderMakeLock(
		dragKey, axis, ids, onReorder))
}

// dragReorderMakeLock builds a MouseLockCfg that implements
// the full drag lifecycle.
func dragReorderMakeLock(
	dragKey string,
	axis dragReorderAxis,
	itemIDs []string,
	onReorder func(string, string, EventCtx),
) MouseLockCfg {
	return MouseLockCfg{
		MouseMove: func(ctx EventCtx) {
			if ctx.Event == nil {
				return
			}
			dragReorderOnMouseMove(
				dragKey, axis, ctx.Event.MouseX, ctx.Event.MouseY, ctx.Window)
		},
		MouseUp: func(ctx EventCtx) {
			dragReorderOnMouseUp(
				dragKey, itemIDs, onReorder, ctx.Window)
		},
		Cancel: func(w *Window) {
			// Same unwind as the escape key: hide ghost and gap,
			// leave the list order alone. OnReorder must not fire
			// for a drag the user never released.
			dragReorderCancel(dragKey, w)
		},
	}
}

// dragReorderOnMouseMove handles threshold detection and
// index tracking during a drag.
//
//nolint:gocyclo // drag state machine
func dragReorderOnMouseMove(
	dragKey string,
	axis dragReorderAxis,
	mouseX, mouseY float32,
	w *Window,
) {
	state := dragReorderGet(w, dragKey)
	if state.cancelled {
		return
	}
	if meta, ok := dragReorderIDsMetaGet(w, dragKey); ok {
		if dragReorderIDsChanged(state, meta) {
			dragReorderCancel(dragKey, w)
			return
		}
	}

	mouseChanged := mouseX != state.mouseX || mouseY != state.mouseY
	state.mouseX = mouseX
	state.mouseY = mouseY
	activated := false

	if !state.active {
		dx := mouseX - state.startMouseX
		dy := mouseY - state.startMouseY
		var dist float32
		switch axis {
		case dragReorderVertical:
			dist = f32Abs(dy)
		case dragReorderHorizontal:
			dist = f32Abs(dx)
		}
		if dist < dragReorderThreshold {
			dragReorderSet(w, dragKey, state)
			return
		}
		state.active = true
		activated = true
		w.AnimateLayout(LayoutTransitionCfg{})
	}

	// Determine drop target from cursor vs item geometry.
	var mouseMain float32
	switch axis {
	case dragReorderVertical:
		mouseMain = mouseY
	case dragReorderHorizontal:
		mouseMain = mouseX
	}
	mouseOrig := mouseMain
	scrolledSinceStart := false

	if state.scrollID != "" {
		// Read-only: the hot path must not lazily allocate the
		// scroll map on the first move of a drag that never
		// scrolls. Default 0 matches the cold path in Start.
		var scrollVal float32
		switch axis {
		case dragReorderVertical:
			if smy := w.scrollYRead(); smy != nil {
				scrollVal = smy.GetOr(state.scrollID, 0)
			}
		case dragReorderHorizontal:
			if smx := w.scrollXRead(); smx != nil {
				scrollVal = smx.GetOr(state.scrollID, 0)
			}
		}
		var startScroll float32
		switch axis {
		case dragReorderVertical:
			startScroll = state.startScrollY
		case dragReorderHorizontal:
			startScroll = state.startScrollX
		}
		scrolledSinceStart = scrollVal != startScroll
		shift := scrollVal - startScroll
		if axis == dragReorderHorizontal && dragReorderMirrorsX(state.scrollID, w) {
			shift = -shift
		}
		mouseMain -= shift
	}
	// Mirror after the scroll correction: that shift is a screen
	// distance, and the mids were mirrored from screen positions.
	if state.mirrored {
		mouseMain = -mouseMain
	}

	newIndex := -1
	if !scrolledSinceStart && state.layoutsValid {
		if idx, ok := dragReorderCalcIndexFromMids(
			mouseMain, state.itemMids); ok {
			// Clamp: the offset counts rows above the
			// viewport, so construction keeps this in range
			// — the clamp is the backstop, matching the
			// uniform fallback below.
			newIndex = max(0, min(state.itemCount,
				idx+state.midsOffset))
		}
	}

	if newIndex < 0 {
		var itemStart, itemSize float32
		switch axis {
		case dragReorderVertical:
			itemStart = state.itemY
			itemSize = state.itemHeight
		case dragReorderHorizontal:
			itemStart = state.itemX
			itemSize = state.itemWidth
			// Mirrored, the item's start edge is its right edge.
			if state.mirrored {
				itemStart = -(state.itemX + state.itemWidth)
			}
		}
		newIndex = dragReorderCalcIndex(
			mouseMain, itemStart, itemSize,
			state.sourceIndex, state.itemCount)
	}

	didScroll := dragReorderAutoScroll(
		mouseOrig, state.containerStart, state.containerEnd,
		state.scrollID, axis, w)

	if didScroll && !state.scrollTimerActive {
		state.scrollTimerActive = true
		// Self-removal is safe: Update only queues this callback
		// (animation_loop.go), so it runs on the main thread after
		// the loop dropped animMu — AnimationRemove below is a
		// plain mutex-guarded map delete either way.
		w.AnimationAdd(&Animate{
			AnimID: dragReorderScrollAnimID,
			Repeat: true,
			Delay:  16 * time.Millisecond,
			Callback: func(an *Animate, w *Window) {
				st := dragReorderGet(w, dragKey)
				if !st.active || st.cancelled {
					an.stopped = true
					return
				}
				dragReorderOnMouseMove(
					dragKey, axis, st.mouseX, st.mouseY, w)
			},
		})
	} else if !didScroll && state.scrollTimerActive {
		state.scrollTimerActive = false
		w.AnimationRemove(dragReorderScrollAnimID)
	}

	indexChanged := false
	if newIndex != state.currentIndex {
		w.AnimateLayout(LayoutTransitionCfg{})
		state.currentIndex = newIndex
		indexChanged = true
	}

	dragReorderSet(w, dragKey, state)
	// Per-move rebuild is load-bearing, not lazy: the ghost tracks
	// the cursor, so any mouse delta needs a new frame. AnimateLayout
	// above stays gated on an actual index change.
	if activated || indexChanged || didScroll ||
		(state.active && mouseChanged) {
		w.InvalidateLayout()
	}
}

// dragReorderTeardown releases the lock and the auto-scroll timer
// and clears drag state. Both MouseUp exits share it so neither
// strands a lock, a timer or a ghost. InvalidateLayout stays at the
// call sites: on the commit path it must run after onReorder.
func dragReorderTeardown(dragKey string, w *Window) {
	dragReorderClear(w, dragKey)
	w.MouseUnlock()
	w.AnimationRemove(dragReorderScrollAnimID)
}

// dragReorderOnMouseUp finalizes the drag: fires onReorder
// with (movedID, beforeID) if the gap index differs from the
// source position. beforeID is "" when dropping at the end.
func dragReorderOnMouseUp(
	dragKey string,
	itemIDs []string,
	onReorder func(string, string, EventCtx),
	w *Window,
) {
	state := dragReorderGet(w, dragKey)
	wasActive := state.active
	src := state.sourceIndex
	gap := state.currentIndex

	if meta, ok := dragReorderIDsMetaGet(w, dragKey); ok {
		if dragReorderIDsChanged(state, meta) {
			dragReorderTeardown(dragKey, w)
			w.InvalidateLayout()
			return
		}
	}
	dragReorderTeardown(dragKey, w)

	if wasActive && !state.cancelled &&
		gap != src && gap != src+1 {
		if onReorder != nil && src >= 0 && src < len(itemIDs) {
			playSoundCue(state.dropCue, w)
			movedID := itemIDs[src]
			beforeID := ""
			if gap < len(itemIDs) {
				beforeID = itemIDs[gap]
			}
			w.AnimateLayout(LayoutTransitionCfg{})
			onReorder(movedID, beforeID, EventCtx{nil, nil, w})
		}
	}
	w.InvalidateLayout()
}

// dragReorderCancel cancels an active drag without firing
// the callback. Called from escape-key handlers.
func dragReorderCancel(dragKey string, w *Window) {
	state := dragReorderGet(w, dragKey)
	if !state.active && !state.cancelled {
		dragReorderClear(w, dragKey)
		w.MouseUnlock()
		return
	}
	state.cancelled = true
	dragReorderSet(w, dragKey, state)
	w.MouseUnlock()
	w.AnimationRemove(dragReorderScrollAnimID)
	// InvalidateLayout before Clear: the rebuild sees cancelled=true,
	// hides ghost/gap, then Clear removes state for next frame.
	w.InvalidateLayout()
	dragReorderClear(w, dragKey)
}

// dragReorderCancelAll cancels every drag in progress. A window resize
// calls it: a drag records the item midpoints and the ghost anchor when
// it starts, and a resize moves the items (an RTL row sits against the
// right edge), so after it the drop slot and the ghost would no longer
// follow the pointer.
func dragReorderCancelAll(w *Window) {
	sm := StateMapRead[string, dragReorderState](w, nsDragReorder)
	if sm == nil || sm.Len() == 0 {
		return
	}
	// Keys is a copy: each cancel deletes from the map.
	for _, key := range sm.Keys() {
		dragReorderCancel(key, w)
	}
}

// --- auto-scroll ---

// dragReorderMirrorsX reports whether the X offset of the container
// scrollID names runs against the screen (scrollMirrorsX). The edge
// scroll and the pointer mapping of a drag both mirror by it (#1345).
func dragReorderMirrorsX(scrollID string, w *Window) bool {
	ly, ok := findScrollLayout(w, scrollID)
	return ok && scrollMirrorsX(ly.Shape)
}

// dragReorderScrollX scrolls a container so its content moves delta
// pixels right on screen. Without the mirrored delta a drag near the
// left edge of an RTL row scrolled toward its start, away from the
// overflow it was meant to reveal.
func dragReorderScrollX(scrollID string, delta float32, w *Window) {
	if dragReorderMirrorsX(scrollID, w) {
		delta = -delta
	}
	w.ScrollHorizontalBy(scrollID, delta)
}

// dragReorderAutoScroll checks if the cursor is near the edge
// of a scrollable container and scrolls accordingly.
func dragReorderAutoScroll(
	mouseMain, containerStart, containerEnd float32,
	scrollID string,
	axis dragReorderAxis,
	w *Window,
) bool {
	if scrollID == "" {
		return false
	}
	nearStart := mouseMain - containerStart
	nearEnd := containerEnd - mouseMain

	if nearStart < dragReorderScrollZone && nearStart >= 0 {
		ratio := 1.0 - (nearStart / dragReorderScrollZone)
		delta := dragReorderScrollSpeed * ratio
		if delta != 0 {
			switch axis {
			case dragReorderVertical:
				w.ScrollVerticalBy(scrollID, delta)
			case dragReorderHorizontal:
				dragReorderScrollX(scrollID, delta, w)
			}
			return true
		}
	} else if nearEnd < dragReorderScrollZone && nearEnd >= 0 {
		ratio := 1.0 - (nearEnd / dragReorderScrollZone)
		delta := -dragReorderScrollSpeed * ratio
		if delta != 0 {
			switch axis {
			case dragReorderVertical:
				w.ScrollVerticalBy(scrollID, delta)
			case dragReorderHorizontal:
				dragReorderScrollX(scrollID, delta, w)
			}
			return true
		}
	}
	return false
}

// --- keyboard reorder ---

// dragReorderKeyboardMove handles Alt+Arrow keyboard reorder.
// Converts gap indices to (movedID, beforeID) and calls
// onReorder directly. Returns true if the event was handled.
func dragReorderKeyboardMove(
	keyCode KeyCode,
	modifiers Modifier,
	axis dragReorderAxis,
	currentIndex int,
	itemIDs []string,
	onReorder func(string, string, EventCtx),
	dropCue SoundCue,
	w *Window,
) bool {
	itemCount := len(itemIDs)
	if onReorder == nil || itemCount <= 1 {
		return false
	}
	if !modifiers.Has(ModAlt) {
		return false
	}

	newIndex := -1
	switch axis {
	case dragReorderVertical:
		switch keyCode {
		case KeyUp:
			if currentIndex > 0 {
				newIndex = currentIndex - 1
			}
		case KeyDown:
			if currentIndex < itemCount-1 {
				newIndex = min(currentIndex+2, itemCount)
			}
		}
	case dragReorderHorizontal:
		switch keyCode {
		case KeyLeft:
			if currentIndex > 0 {
				newIndex = currentIndex - 1
			}
		case KeyRight:
			if currentIndex < itemCount-1 {
				newIndex = min(currentIndex+2, itemCount)
			}
		}
	}

	if newIndex < 0 {
		return false
	}

	movedID := itemIDs[currentIndex]
	beforeID := ""
	if newIndex < itemCount {
		beforeID = itemIDs[newIndex]
	}
	w.AnimateLayout(LayoutTransitionCfg{})
	// Alt+arrow commits a reorder without a drag; same cue, same
	// reason dispatch cannot raise it (issue #468).
	playSoundCue(dropCue, w)
	onReorder(movedID, beforeID, EventCtx{nil, nil, w})
	return true
}

// dragReorderEscape checks for escape key during an active drag
// and cancels it. Returns true if handled.
func dragReorderEscape(
	dragKey string, keyCode KeyCode, w *Window,
) bool {
	if keyCode != KeyEscape {
		return false
	}
	state := dragReorderGet(w, dragKey)
	if !state.started && !state.active {
		return false
	}
	dragReorderCancel(dragKey, w)
	return true
}

// --- ID signature ---

// dragReorderIDsSignature computes a stable FNV-1a signature
// of the item IDs to detect mid-drag list mutations.
func dragReorderIDsSignature(ids []string) uint64 {
	h := Fnv64Offset
	for _, id := range ids {
		h = Fnv64Str(h, id)
		h = Fnv64Byte(h, 0x1f)
	}
	return h
}
