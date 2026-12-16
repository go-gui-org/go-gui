package gui

import (
	"time"

	"github.com/go-gui-org/go-glyph"
)

const (
	animIDTextDragScroll   = "text-drag-scroll"
	doubleClickThresholdMs = 400
)

// clickEpoch anchors double-click timing to the monotonic clock.
// UnixMilli wall time jumps on an NTP step and would forge or miss
// a double-click; time.Since never goes backwards.
var clickEpoch = time.Now()

// doubleClickNowMs returns milliseconds since clickEpoch on the
// window clock (clockNow): monotonic when live, the manual clock under
// TestStep (#1262), so a soak run's click timing is simulated too. Stored in LastClickTime, compared against
// doubleClickThresholdMs.
func doubleClickNowMs(w *Window) int64 {
	return int64(w.clockNow().Sub(clickEpoch) / time.Millisecond)
}

// textDragEdgeScrollFactor scales the edge-scroll step to the
// pointer's distance outside the viewport, and
// textDragScrollInterval paces the repeat while the pointer stays
// outside. Shared by the plain-text and RTF drag paths.
const (
	textDragEdgeScrollFactor = 0.3
	textDragScrollInterval   = 32 * time.Millisecond
)

// dragViewport reports the scrollable container's content band and
// the most negative scroll offset it allows: the inputs an
// edge-scrolling drag needs from its scroll parent. Shared by the
// press-time snapshot and the per-step re-resolution so both spell
// the viewport the same way.
func dragViewport(p *Layout) (vTop, vBot, maxNeg float32) {
	sp := p.Shape
	vTop = sp.Y + sp.Padding.Top
	viewH := sp.Height - sp.paddingHeight()
	vBot = vTop + viewH
	maxNeg = f32Min(0, viewH-contentHeight(p))
	return vTop, vBot, maxNeg
}

// textDragReach is a horizontal distance no laid-out line can span,
// used to push a drag hit test past one end of a line.
const textDragReach = 1e6

// textDragEdgeX widens a drag hit test that has left the text band.
// glyph.GetClosestOffset snaps an out-of-band y to the nearest line
// and then still reads the column from x, so a drag carried above a
// paragraph stops part-way along its first line. Every platform's text
// view instead selects through the beginning of that line going up,
// and through the end of it going down, which is what pushing x past
// the line's end produces. y, top and bottom are all in the glyph
// layout's own coordinates. Inside the band x is returned unchanged,
// so this only ever affects a drag that has left the text.
func textDragEdgeX(x, y, top, bottom float32) float32 {
	switch {
	case y < top:
		return -textDragReach
	case y > bottom:
		return textDragReach
	}
	return x
}

// glyphTextBand returns a laid-out text's vertical extent in its own
// coordinates. An empty layout gives an empty band at the origin;
// either edge then reads as out of band, which costs nothing because
// a layout with no lines has no offset but zero to return.
func glyphTextBand(l *glyph.Layout) (top, bottom float32) {
	if len(l.Lines) == 0 {
		return 0, 0
	}
	first := l.Lines[0].Rect
	last := l.Lines[len(l.Lines)-1].Rect
	return first.Y, last.Y + last.Height
}

// textOnClick handles click events for text selection.
// Single-click places cursor, double-click selects word,
// drag-to-select via MouseLock.
func textOnClick(ctx EventCtx) {
	shape := ctx.Layout.Shape
	if shape.TC == nil || shape.ID == "" || !shape.Focusable {
		return
	}
	// A non-left press is not a selection gesture. Right-click is
	// reserved for context menus on every platform, and RTF and markdown
	// reserve it for theirs (view_rtf_select.go, markdown_select.go); a
	// middle press on X11 pastes the primary selection. Input made the
	// same call: only the left button places the caret
	// (view_input_click.go). Without the guard a stray press collapses
	// the selection under the pointer and arms the drag below — and the
	// lock it takes then drops the next left press, so one stray press
	// corrupts the following drag too. A middle press still focuses the
	// text, as a middle press on any control focuses it (pressFocuses);
	// it selects nothing.
	if ctx.Event.MouseButton != MouseLeft {
		return
	}
	ctx.Window.SetFocus(shape.idKey())

	text := shape.TC.Text
	style := textStyleOrDefault(shape)
	gl, glOK := inputGlyphLayout(text, shape, style, ctx.Window)

	// e.MouseX/Y are already relative to shape via
	// eventRelativeTo in executeMouseCallback.
	relX := ctx.Event.MouseX
	relY := ctx.Event.MouseY

	var pos int
	if glOK {
		pos = gl.closestOffset(relX, relY)
	} else {
		// Fallback for tests (no glyph backend): a column of fixed-width
		// runes, mapped to the byte offset after that many runes.
		charWidth := style.Size * 0.6
		if charWidth <= 0 {
			charWidth = 14 * 0.6
		}
		pos = runeToByteIndex(text,
			intClamp(int(relX/charWidth), 0, utf8RuneCount(text)))
	}

	focusID := shape.idKey()
	imap := StateMap[string, inputState](
		ctx.Window, nsInput, capMany,
	)
	// Default InputState{}: zero value seeds initial selection/cursor state.
	is := imap.GetOr(focusID, inputState{})

	// Double-click detection.
	now := doubleClickNowMs(ctx.Window)
	doubleClick := is.LastClickTime > 0 &&
		now-is.LastClickTime <= doubleClickThresholdMs
	is.LastClickTime = now

	if doubleClick {
		var beg, end int
		if glOK {
			beg, end = gl.wordAt(pos)
		} else {
			beg, end = wordBoundsAt(text, pos)
		}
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
	resetBlinkCursorVisible(ctx.Window)
	ctx.Consume()

	// Drag-to-select via MouseLock.
	anchorPos := is.selectBeg
	anchorEnd := is.selectEnd
	dragGL := gl
	dragGLOK := glOK
	// The drag extends to a line's edge once it leaves the text band;
	// see textDragEdgeX. Constant for the drag, so read it once here
	// rather than on every mouse-move.
	var dragTop, dragBot float32
	if dragGLOK {
		dragTop, dragBot = dragGL.band()
	}
	dragFocusID := focusID
	dragShapeX := shape.X
	dragShapeY := shape.Y

	// Find nearest scroll ancestor.
	var lastMouseX, lastMouseY float32
	scrollID := ""
	dragScrollY0 := float32(0)
	viewTop := float32(0)
	viewBot := float32(0)
	maxScrollNeg := float32(0)
	for p := ctx.Layout.Parent; p != nil; p = p.Parent {
		if p.Shape != nil && p.Shape.Scrollable {
			scrollID = p.Shape.idKey()
			sy := ctx.Window.scrollY()
			// Default 0: unscrolled position when no offset recorded yet.
			dragScrollY0 = sy.GetOr(scrollID, 0)
			sp := p.Shape
			viewTop = sp.Y + sp.Padding.Top
			viewH := sp.Height - sp.paddingHeight()
			viewBot = viewTop + viewH
			maxScrollNeg = f32Min(0,
				viewH-contentHeight(p))
			break
		}
	}

	computePos := func(mx, my float32,
		w *Window,
	) int {
		if dragGLOK {
			scrollDelta := float32(0)
			if scrollID != "" {
				sy := w.scrollY()
				// Default 0: unscrolled position when no offset recorded yet.
				sNow := sy.GetOr(scrollID, 0)
				scrollDelta = sNow - dragScrollY0
			}
			ry := my - (dragShapeY + scrollDelta)
			return dragGL.dragOffset(mx-dragShapeX, ry, dragTop, dragBot)
		}
		cw := style.Size * 0.6
		if cw <= 0 {
			cw = 14 * 0.6
		}
		return runeToByteIndex(text,
			intClamp(int((mx-dragShapeX)/cw), 0, utf8RuneCount(text)))
	}

	updateDragSelection := func(rp int, w *Window) {
		dim := StateMap[string, inputState](
			w, nsInput, capMany,
		)
		// Default InputState{}: zero value seeds initial drag-edit state.
		dis := dim.GetOr(dragFocusID, inputState{})
		if doubleClick {
			var wb, we int
			if dragGLOK {
				wb, we = dragGL.wordAt(rp)
			} else {
				wb, we = wordBoundsAt(text, rp)
			}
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
		dim.Set(dragFocusID, dis)
		resetBlinkCursorVisible(w)
	}

	dragScrollCB := func(_ *Animate, w *Window) {
		var delta float32
		if lastMouseY < viewTop {
			delta = (viewTop - lastMouseY) * textDragEdgeScrollFactor
		} else if lastMouseY > viewBot {
			delta = -((lastMouseY - viewBot) * textDragEdgeScrollFactor)
		} else {
			w.AnimationRemove(animIDTextDragScroll)
			return
		}
		sy := w.scrollY()
		// Default 0: unscrolled position when no offset recorded yet.
		cur := sy.GetOr(scrollID, 0)
		newScroll := f32Clamp(
			cur+delta, maxScrollNeg, 0)
		if newScroll == cur {
			return
		}
		sy.Set(scrollID, newScroll)
		// A drag-select autoscroll is a direct write: it ends any
		// ease or fling, which would fight it every frame (#1110).
		scrollSmoothCancel(w, scrollID, scrollAxisY)
		rp := computePos(
			lastMouseX, lastMouseY, w)
		updateDragSelection(rp, w)
	}

	ctx.Window.MouseLock(MouseLockCfg{
		MouseMove: func(ctx EventCtx) {
			lastMouseX = ctx.Event.MouseX
			lastMouseY = ctx.Event.MouseY
			rp := computePos(
				ctx.Event.MouseX, ctx.Event.MouseY, ctx.Window)
			updateDragSelection(rp, ctx.Window)
			if scrollID != "" {
				outside := ctx.Event.MouseY < viewTop ||
					ctx.Event.MouseY > viewBot
				if outside && !ctx.Window.HasAnimation(
					animIDTextDragScroll) {
					ctx.Window.AnimationAdd(&Animate{
						AnimID:   animIDTextDragScroll,
						Delay:    textDragScrollInterval,
						Repeat:   true,
						Refresh:  AnimationRefreshLayout,
						Callback: dragScrollCB,
					})
				} else if !outside {
					ctx.Window.AnimationRemove(
						animIDTextDragScroll)
				}
			}
		},
		MouseUp: func(ctx EventCtx) {
			ctx.Window.AnimationRemove(animIDTextDragScroll)
			ctx.Window.MouseUnlock()
		},
		Cancel: func(w *Window) {
			// Stop the edge-scroll animation. Nothing else unwinds
			// it once the lock is gone, so it would keep scrolling
			// and extending the selection on its own.
			w.AnimationRemove(animIDTextDragScroll)
			// Zero the partial selection the drag was mutating
			// (nsInput keyed by the dragged text's own ID, issue
			// #281) — capture loss must not leave a stuck
			// highlight, while a normal release still commits.
			dim := StateMap[string, inputState](w, nsInput, capMany)
			dis := dim.GetOr(dragFocusID, inputState{})
			dis.selectBeg = 0
			dis.selectEnd = 0
			dim.Set(dragFocusID, dis)
		},
	})
}

// textOnHover shows the text cursor over a selectable text, the affordance
// an Input gives its field (view_input.go). It reads no pointer position
// and runs no app code, so its handler set is hoverStatic (view_text.go):
// a move that stays inside the text is an idle move and asks for no
// rebuild, and the cursor survives it because the idle path writes the
// position and nothing else (window_idle_move.go).
func textOnHover(ctx EventCtx) {
	// The hover walk already skips a disabled shape (layoutHoverDepth).
	// The ID arm matches the click and key handlers, which are no-ops on
	// an unnamed text: the I-beam must not promise what they refuse.
	if ctx.Layout.Shape.Disabled || ctx.Layout.Shape.ID == "" {
		return
	}
	ctx.Window.setMouseCursor(CursorIBeam)
}

// textOnKeyDown is a read-only key handler for text navigation
// and copy. No editing keys (paste, cut, delete).
func textOnKeyDown(ctx EventCtx) {
	shape := ctx.Layout.Shape
	if shape.TC == nil || shape.ID == "" || !shape.Focusable ||
		!ctx.Window.IsFocus(shape.idKey()) {
		return
	}
	id := shape.idKey()
	text := shape.TC.Text
	imap := StateMap[string, inputState](
		ctx.Window, nsInput, capMany,
	)
	// Default InputState{}: zero value seeds initial keyboard-nav state.
	is := imap.GetOr(id, inputState{}).in(text)
	savedOffset := is.cursorOffset
	savedTrailing := is.cursorTrailing
	is.cursorOffset = -1
	is.cursorTrailing = false
	pos := max(0, min(is.CursorPos, len(text)))
	// The key binding mode decides what the modifiers mean (#969).
	tk := resolveTextKey(ctx.Event)
	isShift, isWordMod := tk.isShift, tk.isWord
	handled := true

	gl, glOK := inputGlyphLayout(
		text, shape, textStyleOrDefault(shape), ctx.Window,
	)

	if textKeyBoundMove(imap, id, is, text, pos, tk) {
		tk.key = KeyInvalid
	}

	switch tk.key {
	case KeyInvalid:
		// Handled by textKeyBoundMove above.
	case KeyLeft:
		inputKeyLeft(imap, id, is, text, pos,
			isShift, isWordMod, gl, glOK)
	case KeyRight:
		inputKeyRight(imap, id, is, text, pos,
			isShift, isWordMod, gl, glOK)
	case KeyHome:
		inputKeyHome(imap, id, is, text, pos,
			isShift, savedTrailing, !tk.lineEdge, gl, glOK)
	case KeyEnd:
		inputKeyEnd(imap, id, is, text, pos,
			isShift, savedTrailing, !tk.lineEdge, gl, glOK)
	case KeyUp:
		handled = textKeyVertical(imap, id, is, text,
			pos, isShift, savedOffset, true,
			shape.TC.TextMode, gl, glOK)
	case KeyDown:
		handled = textKeyVertical(imap, id, is, text,
			pos, isShift, savedOffset, false,
			shape.TC.TextMode, gl, glOK)
	case KeyEscape:
		inputKeyEscape(imap, id, is)
		handled = false
	case KeyA:
		if isShortcut(ctx.Event.Modifiers) {
			inputSelectAll(text, id, ctx.Window)
		} else {
			handled = false
		}
	case KeyC:
		handled = inputKeyCopy(
			text, id, shape.TC.textIsPassword, ctx.Event, ctx.Window)
	default:
		handled = false
	}

	if handled {
		resetBlinkCursorVisible(ctx.Window)
		textScrollCursorIntoView(ctx.Layout, ctx.Window)
		ctx.Consume()
	}
}

// textKeyVertical handles KeyUp/KeyDown for text selection.
// Returns false when the key is unhandled (single-line mode).
func textKeyVertical(
	imap *BoundedMap[string, inputState], id string, is inputState,
	text string, pos int, isShift bool,
	savedOffset float32, up bool, mode TextMode,
	gl *textBlock, glOK bool,
) bool {
	if mode == TextModeSingleLine {
		return false
	}
	var newPos int
	if glOK {
		px := savedOffset
		if px < 0 {
			if cp, ok := gl.cursorPos(pos); ok {
				px = cp.X
			}
		}
		is.cursorOffset = px
		if up {
			newPos = gl.moveUp(pos, px)
		} else {
			newPos = gl.moveDown(pos, px)
		}
	} else {
		if up {
			newPos = moveCursorUp(text, pos)
		} else {
			newPos = moveCursorDown(text, pos)
		}
		// The column is counted in runes; snap the result to the
		// nearest cluster boundary so vertical motion cannot park
		// the caret inside a multi-rune grapheme (inputKeyVertical).
		newPos = nearestGraphemeBoundary(text, newPos)
	}
	updateCursorAndSelection(imap, id, is, newPos, isShift, len(text))
	return true
}

// textAmendLayout copies InputState selection to the shape's
// TextSelBeg/TextSelEnd for rendering. Unlike input's nested
// structure, text is a flat shape — no child traversal needed.
func textAmendLayout(ctx EventCtx) {
	if ctx.Layout.Shape.ID == "" || !ctx.Layout.Shape.Focusable || ctx.Layout.Shape.TC == nil {
		return
	}
	is := StateReadOr(
		ctx.Window, nsInput, ctx.Layout.Shape.idKey(), inputState{},
	)
	ctx.Layout.Shape.TC.textSelBeg = is.selectBeg
	ctx.Layout.Shape.TC.textSelEnd = is.selectEnd
}
