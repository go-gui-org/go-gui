package gui

import (
	"github.com/go-gui-org/go-glyph"

	"github.com/go-gui-org/go-gui/gui/markdown"
)

// --- RTF standalone text selection ---

// rtfSelectAmendLayout copies InputState selection into the shape's
// TextSelBeg/TextSelEnd for rendering and calls rtfAmendTooltip.
func rtfSelectAmendLayout(ctx EventCtx) {
	rtfAmendTooltip(ctx)
	if ctx.Layout.Shape.ID == "" || !ctx.Layout.Shape.Focusable || ctx.Layout.Shape.TC == nil {
		return
	}
	is := StateReadOr(ctx.Window, nsInput, ctx.Layout.Shape.idKey(), inputState{})
	ctx.Layout.Shape.TC.textSelBeg = is.selectBeg
	ctx.Layout.Shape.TC.textSelEnd = is.selectEnd
}

// rtfMarkdownAmendLayout calls rtfAmendTooltip and the markdown block
// selection handler. The markdown block handler is defined in markdown_select.go.
func rtfMarkdownAmendLayout(ctx EventCtx) {
	rtfAmendTooltip(ctx)
	markdownBlockAmendSel(ctx.Layout, ctx.Window)
}

// attachRtfSelOnHover wires the I-beam hover hook onto a selectable
// block's event set. The hook claims the arrange-time hover walk for the
// block, the rule Text's hook follows (#1581), so an ancestor's own hover
// cursor — a drag-to-scroll container's grab hand — cannot paint over
// the rich-text affordance. The id arm mirrors the click handlers': a
// block whose selection key is empty (an unnamed focusable RTF, a
// focusable document with no ID) attaches no hook, so the walk falls
// through to the ancestor and its hover cursor keeps applying over the
// block's area (issue #1588).
func attachRtfSelOnHover(events *eventHandlers, selID string) {
	if selID != "" {
		events.OnHover = rtfSelOnHover
	}
}

// rtfSelOnHover is the arrange-time hover hook of a selectable
// rich-text block: a standalone RTF (Focusable) or a block of a focusable
// Markdown document (issue #1588). It runs from layoutHoverDepth, which
// has already claimed the pointer for the block — the claim is the point:
// the walk stops at this shape, so an ancestor hook (wrapDragScrollHover's
// grab hand, a panel's HoverStyle cursor) never fires over selectable
// rich text, and the affordance survives the scrollable nesting the
// drag-select machinery supports.
//
// The link hand and the tooltip's plain arrow match what rtfMouseMove
// sets at event time, and the hook sets them again from the current
// runs: a rebuild can put a link or a tooltip under a pointer that
// never moved, and with no move the event-time pass never ran, so a
// decline would leave the previous frame's cursor on screen.
// TestRtfSelectHoverLinkKeepsPointingHand pins the agreement.
func rtfSelOnHover(ctx EventCtx) {
	// layoutHoverDepth always passes the scratch hover event. The guard
	// keeps a direct call honest, the way the Disabled arm below does.
	e := ctx.Event
	if e == nil {
		return
	}
	s := ctx.Layout.Shape
	// The hover walk already skips a disabled shape (layoutHoverDepth);
	// the arm keeps a direct call honest. hasRtfLayout proves TC and
	// TC.rtf, so the markdownID read below is nil-safe.
	if s.Disabled || !s.hasRtfLayout() {
		return
	}
	// The ID arm mirrors the click handlers, which are no-ops on a block
	// whose selection key is empty: the I-beam must not promise what they
	// refuse (textOnHover states the rule for Text). A standalone RTF
	// selects through its own shape, so it needs the name
	// rtfSelectOnClick requires. A Markdown block carries no Focusable
	// and may carry no ID of its own: selection runs through the
	// document, so the key is the markdownID markdownBlockOnClick
	// refuses when empty.
	if s.Focusable {
		if s.ID == "" {
			return
		}
	} else if s.TC.rtf.markdownID == "" {
		return
	}
	// The scratch event carries window coordinates; the run rects are
	// shape-local. The shift is the one dispatch applies (callRelative),
	// with the scroll offset already baked into the arranged X/Y a child
	// of a scroll container carries.
	mx := e.MouseX - s.X
	my := e.MouseY - s.Y
	layout := s.TC.rtf.rTFLayout
	cache := ctx.Window.viewState.diagramCache
	for _, run := range layout.Items {
		if run.IsObject {
			continue
		}
		if !rtfHitTest(run, mx, my) {
			continue
		}
		// A run with a tooltip, or a link the platform would open,
		// owns the pointer — the same arms rtfMouseMove consumes on.
		// Set the cursor those arms set, rather than declining: a
		// rebuild can put such a run under a pointer that never
		// moved, and with no move there is no event-time decision
		// to preserve, so a decline would leave the previous frame's
		// cursor on screen.
		// TestRtfSelectHoverTooltipUnderParkedPointer pins the case.
		found := rtfFindRunAtIndex(ctx.Layout, run.StartIndex, cache)
		if found.Tooltip != "" {
			ctx.Window.setMouseCursor(CursorArrow)
			return
		}
		if found.Link != "" && markdown.IsSafeURL(found.Link) {
			ctx.Window.setMouseCursor(CursorPointingHand)
			return
		}
	}
	ctx.Window.setMouseCursor(CursorIBeam)
}

// rtfSelectOnClick handles clicks for an RTF widget with selection enabled.
// Link navigation (rtfOnClick) runs first; selection state is always updated.
// rtfDragFrame is the layout input for one step of an RTF selection
// drag: where the block sits, what it shaped to, and the scroll
// viewport around it. A drag holds one press-time frame as its
// fallback and resolves a fresh one per step.
//
// scrollAnchor is the scroll offset shY is already expressed in, and
// it travels with shY rather than being fixed at the press. A child
// of a scroll container has the offset baked into Shape.Y by arrange
// (layoutChildStartPos, gui/layout_position.go), so a re-read shY
// already carries every scroll up to the last arrange; measuring it
// against the press-time offset as well would count the scroll since
// the press twice and drag the selection away by that distance.
type rtfDragFrame struct {
	gl           *glyph.Layout
	flat         string
	shX          float32
	shY          float32
	top          float32
	bot          float32
	vTop         float32
	vBot         float32
	maxNeg       float32
	scrollAnchor float32
}

// resolve returns the frame for the tree as it stands: the live shape
// when it is still there, else the receiver — the press-time frame.
// Geometry that moves under the drag (shape position, viewport, text
// band) is re-read whenever the shape resolves, and otherwise keeps
// its press-time value; a zero viewport would read as "pointer
// outside" for every Y and drive the edge-scroll to clamp the
// container back to the top.
func (snap rtfDragFrame) resolve(
	w *Window, root *Layout, focusID, scrollID string,
) rtfDragFrame {
	f := snap
	node := root
	// findByID, not FindByID: a miss here is legitimate (the shape is
	// briefly out of the tree mid-drag), and the public form would
	// report it as a misspelling through the DebugUnknownLookup gate.
	if found, ok := root.findByID(focusID); ok &&
		found.Shape != nil && found.Shape.hasRtfLayout() {
		node = found
		f.gl = found.Shape.TC.rtf.rTFLayout
		f.flat = found.Shape.TC.rtf.rTFFlatText
		f.shX, f.shY = found.Shape.X, found.Shape.Y
		f.top, f.bot = glyphTextBand(f.gl)
		if scrollID != "" {
			// The tree this shY came from was arranged at the offset
			// standing now. A caller that then moves the scroll
			// before mapping a pointer — dragScrollCB — resolves the
			// frame first, so the difference it introduces is exactly
			// what computePos corrects for.
			// Default 0: unscrolled before any scroll event.
			f.scrollAnchor = w.scrollY().GetOr(scrollID, 0)
		}
	}
	for p := node.Parent; p != nil; p = p.Parent {
		if p.Shape != nil && p.Shape.Scrollable {
			f.vTop, f.vBot, f.maxNeg = dragViewport(p)
			break
		}
	}
	return f
}

func rtfSelectOnClick(ctx EventCtx) {
	// A link click still collapses the selection under the pointer, the
	// way a browser drops the old highlight — but it must not arm the
	// drag below. See the linkHit guard before MouseLock.
	linkHit := rtfClickLink(ctx)
	// A non-left press never selects. Right is reserved for the link
	// menu above; middle is no platform's selection gesture, the same
	// rule as textOnClick and inputOnClick (issue #1581).
	if ctx.Event.MouseButton != MouseLeft {
		return
	}
	shape := ctx.Layout.Shape
	if shape.TC == nil || !shape.hasRtfLayout() || shape.ID == "" || !shape.Focusable {
		return
	}
	ctx.Window.SetFocus(shape.idKey())

	gl := shape.TC.rtf.rTFLayout
	flatText := shape.TC.rtf.rTFFlatText

	// The glyph layout's char rects are in the same space as the click
	// coordinates: OnClick arrives through callRelative, which already
	// translated the event to shape-local coordinates (scroll offsets
	// included — the shape's post-scroll position is subtracted). The
	// drag path below handles its own translation because MouseLock
	// callbacks receive window coordinates.
	pos := gl.GetClosestOffset(ctx.Event.MouseX, ctx.Event.MouseY)

	focusID := shape.idKey()
	imap := StateMap[string, inputState](ctx.Window, nsInput, capMany)
	// Default InputState{}: zero value seeds initial selection/cursor state.
	is := imap.GetOr(focusID, inputState{})

	now := doubleClickNowMs(ctx.Window)
	doubleClick := is.LastClickTime > 0 &&
		now-is.LastClickTime <= doubleClickThresholdMs
	is.LastClickTime = now

	if doubleClick {
		beg, end := gl.GetWordAtIndex(pos)
		is.CursorPos = end
		is.selectBeg = uint32(beg)
		is.selectEnd = uint32(end)
	} else {
		is.CursorPos = pos
		is.selectBeg = uint32(pos)
		is.selectEnd = uint32(pos)
	}
	is.cursorOffset = -1
	imap.Set(focusID, is)
	ctx.Consume()

	// The click activated a link, so it is spent: navigation owns it.
	// Arming the drag here would lock the mouse for a release that
	// never reaches this widget — the link opened a browser, scrolled
	// the view away, or raised a context menu over the pointer — and
	// the pointer would then keep extending the selection with no
	// button held.
	if linkHit {
		return
	}

	anchorPos := is.selectBeg
	anchorEnd := is.selectEnd

	// Press-time drag frame. The MouseLock callbacks below run on
	// later frames, when the shape tree may have been rebuilt around
	// them (a resize re-wraps, a math fetch flips Loading→Ready and
	// with it the flat text). Each callback re-resolves the shape by
	// effective ID first and falls back to this copy only when the
	// shape is briefly gone. The glyph value copy is safe across
	// frames: shaped layouts are never mutated once stored (see
	// rtfLayoutEntry).
	snapGL := *gl
	snap := rtfDragFrame{
		gl: &snapGL, flat: flatText,
		shX: shape.X, shY: shape.Y,
	}
	snap.top, snap.bot = glyphTextBand(gl)

	var lastMouseX, lastMouseY float32
	scrollID := ""
	for p := ctx.Layout.Parent; p != nil; p = p.Parent {
		if p.Shape != nil && p.Shape.Scrollable {
			scrollID = p.Shape.idKey()
			// Default 0: unscrolled container before first scroll event.
			snap.scrollAnchor = ctx.Window.scrollY().GetOr(scrollID, 0)
			snap.vTop, snap.vBot, snap.maxNeg = dragViewport(p)
			break
		}
	}

	computePos := func(
		mx, my float32, w *Window, f rtfDragFrame,
	) int {
		scrollDelta := float32(0)
		if scrollID != "" {
			sy := w.scrollY()
			// Default 0: unscrolled position when no offset recorded yet.
			sNow := sy.GetOr(scrollID, 0)
			scrollDelta = sNow - f.scrollAnchor
		}
		ry := my - (f.shY + scrollDelta)
		rx := textDragEdgeX(mx-f.shX, ry, f.top, f.bot)
		return f.gl.GetClosestOffset(rx, ry)
	}

	updateDrag := func(rp int, w *Window, f rtfDragFrame) {
		dim := StateMap[string, inputState](w, nsInput, capMany)
		// Default InputState{}: zero value seeds initial drag-edit state.
		dis := dim.GetOr(focusID, inputState{})
		if doubleClick {
			wb, we := f.gl.GetWordAtIndex(rp)
			if rp < int(anchorPos) {
				dis.selectBeg = anchorEnd
				dis.selectEnd = uint32(wb)
				dis.CursorPos = wb
			} else {
				dis.selectBeg = anchorPos
				dis.selectEnd = uint32(we)
				dis.CursorPos = we
			}
		} else {
			dis.CursorPos = rp
			dis.selectBeg = anchorPos
			dis.selectEnd = uint32(rp)
		}
		dis.cursorOffset = -1
		dim.Set(focusID, dis)
	}

	dragScrollCB := func(_ *Animate, w *Window) {
		f := snap.resolve(w, &w.layout, focusID, scrollID)
		var delta float32
		if lastMouseY < f.vTop {
			delta = (f.vTop - lastMouseY) * textDragEdgeScrollFactor
		} else if lastMouseY > f.vBot {
			delta = -((lastMouseY - f.vBot) * textDragEdgeScrollFactor)
		} else {
			w.AnimationRemove(animIDTextDragScroll)
			return
		}
		sy := w.scrollY()
		// Default 0: unscrolled position when no offset recorded yet.
		cur := sy.GetOr(scrollID, 0)
		newScroll := f32Clamp(cur+delta, f.maxNeg, 0)
		if newScroll == cur {
			return
		}
		sy.Set(scrollID, newScroll)
		// A drag-select autoscroll is a direct write: it ends any
		// ease or fling, which would fight it every frame (#1110).
		scrollSmoothCancel(w, scrollID, scrollAxisY)
		rp := computePos(lastMouseX, lastMouseY, w, f)
		updateDrag(rp, w, f)
	}

	ctx.Window.MouseLock(MouseLockCfg{
		MouseMove: func(ctx EventCtx) {
			lastMouseX = ctx.Event.MouseX
			lastMouseY = ctx.Event.MouseY
			f := snap.resolve(
				ctx.Window, ctx.Layout, focusID, scrollID)
			rp := computePos(
				ctx.Event.MouseX, ctx.Event.MouseY, ctx.Window, f)
			updateDrag(rp, ctx.Window, f)
			if scrollID != "" {
				outside := ctx.Event.MouseY < f.vTop ||
					ctx.Event.MouseY > f.vBot
				if outside && !ctx.Window.HasAnimation(animIDTextDragScroll) {
					ctx.Window.AnimationAdd(&Animate{
						AnimID:   animIDTextDragScroll,
						Delay:    textDragScrollInterval,
						Repeat:   true,
						Refresh:  AnimationRefreshLayout,
						Callback: dragScrollCB,
					})
				} else if !outside {
					ctx.Window.AnimationRemove(animIDTextDragScroll)
				}
			}
		},
		MouseUp: func(ctx EventCtx) {
			ctx.Window.AnimationRemove(animIDTextDragScroll)
			ctx.Window.MouseUnlock()
		},
		Cancel: func(w *Window) {
			w.AnimationRemove(animIDTextDragScroll)
			// Zero the partial selection the drag was mutating
			// (nsInput keyed by this RTF's own ID, issue #281) —
			// capture loss must not leave a stuck highlight, while
			// a normal release still commits.
			dim := StateMap[string, inputState](w, nsInput, capMany)
			dis := dim.GetOr(focusID, inputState{})
			dis.selectBeg = 0
			dis.selectEnd = 0
			dim.Set(focusID, dis)
		},
	})
}

// rtfSelectOnKeyDown handles keyboard navigation and copy for selectable RTF.
func rtfSelectOnKeyDown(ctx EventCtx) {
	shape := ctx.Layout.Shape
	if !shape.hasRtfLayout() || shape.ID == "" || !shape.Focusable ||
		!ctx.Window.IsFocus(shape.idKey()) {
		return
	}
	id := shape.idKey()
	flatText := shape.TC.rtf.rTFFlatText
	// The shared key paths query a block; this one wraps the shaped
	// rich-text layout and is never asked to shape.
	gl := newTextBlockFromLayout(flatText, shape.TC.rtf.rTFLayout, 0,
		textStyleOrDefault(shape), shape.TC.TextMode, ctx.Window)

	imap := StateMap[string, inputState](ctx.Window, nsInput, capMany)
	// Default InputState{}: zero value seeds initial keyboard-nav state.
	is := imap.GetOr(id, inputState{}).in(flatText)
	savedOffset := is.cursorOffset
	savedTrailing := is.cursorTrailing
	is.cursorOffset = -1
	is.cursorTrailing = false
	pos := max(0, min(is.CursorPos, len(flatText)))
	// The key binding mode decides what the modifiers mean (#969).
	tk := resolveTextKey(ctx.Event)
	isShift, isWordMod := tk.isShift, tk.isWord
	handled := true

	if textKeyBoundMove(imap, id, is, flatText, pos, tk) {
		tk.key = KeyInvalid
	}

	switch tk.key {
	case KeyInvalid:
		// Handled by textKeyBoundMove above.
	case KeyLeft:
		inputKeyLeft(imap, id, is, flatText, pos,
			isShift, isWordMod, gl, true)
	case KeyRight:
		inputKeyRight(imap, id, is, flatText, pos,
			isShift, isWordMod, gl, true)
	case KeyHome:
		inputKeyHome(imap, id, is, flatText, pos,
			isShift, savedTrailing, !tk.lineEdge, gl, true)
	case KeyEnd:
		inputKeyEnd(imap, id, is, flatText, pos,
			isShift, savedTrailing, !tk.lineEdge, gl, true)
	case KeyUp:
		handled = textKeyVertical(imap, id, is, flatText,
			pos, isShift, savedOffset, true,
			shape.TC.TextMode, gl, true)
	case KeyDown:
		handled = textKeyVertical(imap, id, is, flatText,
			pos, isShift, savedOffset, false,
			shape.TC.TextMode, gl, true)
	case KeyEscape:
		inputKeyEscape(imap, id, is)
		handled = false
	case KeyA:
		if isShortcut(ctx.Event.Modifiers) {
			inputSelectAll(flatText, id, ctx.Window)
		} else {
			handled = false
		}
	case KeyC:
		handled = inputKeyCopy(flatText, id, false, ctx.Event, ctx.Window)
	default:
		handled = false
	}

	if handled {
		ctx.Consume()
	}
}
