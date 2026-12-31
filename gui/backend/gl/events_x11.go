//go:build linux && !js && !android

package gl

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/randr"
	"github.com/jezek/xgb/xproto"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/ibus"
	"github.com/go-gui-org/go-gui/gui/backend/internal/x11key"
)

// emit dispatches an event, reusing a single gui.Event stored on the
// platform state to avoid a heap allocation per event. EventFn does not
// retain the pointer beyond the call.
func (b *Backend) emit(e gui.Event) {
	b.plat.evt = e
	b.plat.w.EventFn(&b.plat.evt)
}

// logicalXY converts physical pixel coordinates to logical points using
// the current DPI scale.
func (b *Backend) logicalXY(px, py int32) (float32, float32) {
	s := b.dpiScale
	if s <= 0 {
		s = 1
	}
	return float32(px) / s, float32(py) / s
}

// keysym looks up the keysym for a keycode at the given column. Columns
// come in pairs, unshifted and shifted: 0-1 for the first group, 2-3 for
// the second, then the groups' levels 3 and 4 (keys_x11.go).
//
// An empty (NoSymbol) shifted column falls back to the unshifted one,
// as the core protocol specifies: servers list arrows, Home/End and
// most other non-printing keys as "Left NoSymbol Left". Without the
// fallback Shift+Left looked up as keysym 0, and IBus swallowed that
// key whole, so Shift+Arrow never reached the widget (#948). The same
// rule makes a lone letter ("a NoSymbol") shift to its uppercase form,
// and a one-column keymap read as "K1 NoSymbol".
func (p *platformState) keysym(code xproto.Keycode, col int) uint32 {
	if p.keymap == nil {
		return 0
	}
	per := int(p.keymap.KeysymsPerKeycode)
	if per == 0 {
		return 0
	}
	base := (int(code) - int(p.minKeycode)) * per
	if base < 0 || base >= len(p.keymap.Keysyms) {
		return 0
	}
	// A column past the keymap's width is absent, i.e. NoSymbol. It must
	// not be read: base+col would land on the next keycode's entry.
	var sym uint32
	if idx := base + col; col < per && idx < len(p.keymap.Keysyms) {
		sym = uint32(p.keymap.Keysyms[idx])
	}
	// The rule is the core protocol's, so it covers its columns, a group's
	// shifted one (1, 3), and not the XKB levels after them: an empty level
	// 4 there is a key with no symbol, not one to derive.
	if i := base + col - 1; sym == 0 && (col == 1 || col == 3) && col-1 < per && i < len(p.keymap.Keysyms) {
		// Empty shifted column: derive it from the unshifted one.
		sym = shiftedKeysym(uint32(p.keymap.Keysyms[i]))
	}
	return sym
}

// shiftedKeysym returns the keysym Shift produces for a key whose only
// listed keysym is sym: the uppercase form for a letter, sym itself
// otherwise (arrows, digits, punctuation). It covers Latin-1 and
// Unicode keysyms, the ranges Xlib's XConvertCase also converts; the
// per-character results are not guaranteed to match it. The legacy non-Latin-1 ranges
// (Latin-2, Cyrillic, …) pass through unchanged — every keymap a modern
// server sends lists both cases for those explicitly.
func shiftedKeysym(sym uint32) uint32 {
	const unicodeKeysym = 0x01000000
	var r rune
	switch {
	case sym < 0x100:
		r = rune(sym)
	case sym&0xff000000 == unicodeKeysym:
		r = rune(sym & 0x00ffffff)
	default:
		return sym
	}
	u := unicode.ToUpper(r)
	if u == r {
		return sym
	}
	// A Latin-1 result keeps the legacy keysym, which equals the code
	// point; anything wider (ÿ → Ÿ, U+0178) needs the Unicode form.
	if u < 0x100 {
		return uint32(u)
	}
	// Of the Latin-1 keysyms whose capital lies outside Latin-1, only ÿ
	// is converted (to the Unicode keysym for Ÿ, the same character as
	// legacy Ydiaeresis 0x13be). µ is left alone on purpose: Unicode maps
	// the micro sign to Greek Μ, which Shift on a "µ NoSymbol" key should
	// not type. No xkeyboard-config keymap lists µ alone.
	if sym < 0x100 && r != 0xff {
		return sym
	}
	return unicodeKeysym | uint32(u)
}

// repeatPairWait is how long an empty queue waits for the press that follows a
// held release. The server writes the two together, so this covers only the
// pump goroutine being between them.
const repeatPairWait = 2 * time.Millisecond

// holdRelease removes the release half of an autorepeat on a server that
// refused detectable autorepeat. Such a server sends each repeat as a release
// and a press with one timestamp. It reports whether ev was kept back. A held
// release is dropped when ev is its repeat press, so the key stays down and the
// press counts as a repeat; any other event delivers it first.
func (b *Backend) holdRelease(ev xgb.Event) bool {
	if b.plat.holding {
		r := b.plat.heldRelease
		p, ok := ev.(xproto.KeyPressEvent)
		if ok && p.Detail == r.Detail && p.Time == r.Time {
			b.plat.holding = false
		} else {
			b.flushRelease()
		}
	}
	r, ok := ev.(xproto.KeyReleaseEvent)
	if !ok || !b.plat.repeatSendsRelease {
		return false
	}
	b.plat.holding, b.plat.heldRelease = true, r
	b.plat.releaseDeadline = time.Now().Add(repeatPairWait)
	return true
}

// flushRelease delivers a held release that no repeat press followed.
func (b *Backend) flushRelease() {
	if b.plat.holding {
		b.plat.holding = false
		b.dispatchXEvent(b.plat.heldRelease)
	}
}

// handleXEvent takes one X event from the loop.
func (b *Backend) handleXEvent(ev xgb.Event) {
	if !b.holdRelease(ev) {
		b.dispatchXEvent(ev)
	}
}

// dispatchXEvent translates an X event to a gui.Event and dispatches it.
//
//nolint:gocyclo // event dispatch switch
func (b *Backend) dispatchXEvent(ev xgb.Event) {
	w := b.plat.w
	switch e := ev.(type) {
	case xproto.KeyPressEvent:
		pk, sym := b.plat.readPress(e.Detail, e.State)
		// Detectable autorepeat (useXKBExtension) sends a held key's repeats
		// as presses with no release between them. Recorded before the input
		// method: a key it forwards back needs this.
		// The queue is read first: a forward still waiting in it belongs to an
		// earlier press, and must take that press's flag, not this one's.
		b.drainIME()
		repeat := b.plat.keysDown[e.Detail]
		b.plat.keysDown[e.Detail] = true
		b.plat.repeating[e.Detail] = repeat
		b.plat.lastPressSym, b.plat.lastPressRepeat = sym, repeat
		// A key the input method claims belongs entirely to it: while a
		// composition is live the engine owns the arrows, Return and
		// Backspace too, so neither the key event nor the character may
		// also reach the widget.
		if b.imeProcessKey(sym, e.Detail, e.State, e.Time) {
			return
		}
		b.plat.pressed[e.Detail] = pk
		mods := b.plat.modifiers(e.State)
		b.emit(gui.Event{
			Type:           gui.EventKeyDown,
			KeyCode:        pk.code,
			KeyRepeat:      repeat,
			Modifiers:      mods,
			TypedKey:       pk.typed,
			TypedModifiers: mods &^ pk.consumed,
		})
		if r := keyPressCharWide(&b.plat.compose, sym, e.State, wideKeysymToRune); r != 0 {
			b.emitChar(r, e.State)
		}

	case xproto.KeyReleaseEvent:
		pk, sym := b.plat.readPress(e.Detail, e.State)
		b.plat.keysDown[e.Detail] = false
		if rec := b.plat.pressed[e.Detail]; rec.held {
			pk = rec // the keys its press reported (#1188)
			b.plat.pressed[e.Detail] = pressedKey{}
		}
		// Releases are forwarded but never suppress the key-up: engines
		// use them for modifier-only toggles (Shift to switch kana, say)
		// and nothing else depends on the result. The keysym is read as
		// for the press so the engine sees matching press/release pairs.
		if b.plat.ime != nil {
			b.plat.ime.ProcessKeyRelease(
				sym,
				uint32(e.Detail)-x11KeycodeOffset,
				uint32(e.State),
				uint32(e.Time),
			)
		}
		mods := b.plat.modifiers(e.State)
		b.emit(gui.Event{
			Type:           gui.EventKeyUp,
			KeyCode:        pk.code,
			Modifiers:      mods,
			TypedKey:       pk.typed,
			TypedModifiers: mods &^ pk.consumed,
		})

	case xproto.ButtonPressEvent:
		switch e.Detail {
		case 4:
			b.emitScroll(0, x11ScrollLines, e.EventX, e.EventY, e.State)
		case 5:
			b.emitScroll(0, -x11ScrollLines, e.EventX, e.EventY, e.State)
		case 6:
			b.emitScroll(x11ScrollLines, 0, e.EventX, e.EventY, e.State)
		case 7:
			b.emitScroll(-x11ScrollLines, 0, e.EventX, e.EventY, e.State)
		default:
			btn := x11key.MapButton(byte(e.Detail))
			// Back, forward and other extra buttons send no release
			// (that case passes 1-3 only), so they are not presses:
			// recording one would hand button 8 to a later window drag,
			// and gui drops MouseInvalid anyway (#1098).
			if btn == gui.MouseInvalid {
				break
			}
			// Remember the press for a later StartWindowDrag /
			// StartWindowResize, which reports it to the WM.
			b.plat.pressRootX = e.RootX
			b.plat.pressRootY = e.RootY
			b.plat.pressButton = byte(e.Detail)
			b.plat.havePress = true
			x, y := b.logicalXY(int32(e.EventX), int32(e.EventY))
			b.emit(gui.Event{
				Type:        gui.EventMouseDown,
				MouseX:      x,
				MouseY:      y,
				MouseButton: btn,
				Modifiers:   b.plat.modifiers(e.State),
			})
		}

	case xproto.ButtonReleaseEvent:
		if e.Detail >= 1 && e.Detail <= 3 {
			x, y := b.logicalXY(int32(e.EventX), int32(e.EventY))
			b.emit(gui.Event{
				Type:        gui.EventMouseUp,
				MouseX:      x,
				MouseY:      y,
				MouseButton: x11key.MapButton(byte(e.Detail)),
				Modifiers:   b.plat.modifiers(e.State),
			})
		}

	case xproto.MotionNotifyEvent:
		x, y := b.logicalXY(int32(e.EventX), int32(e.EventY))
		dx, dy := b.mouseDelta(x, y)
		b.emit(gui.Event{
			Type:      gui.EventMouseMove,
			MouseX:    x,
			MouseY:    y,
			MouseDX:   dx,
			MouseDY:   dy,
			Modifiers: b.plat.modifiers(e.State),
		})

	case xproto.LeaveNotifyEvent:
		// The pointer left the window, so nothing in it may stay hovered
		// (issue #587).
		if !pointerRealExit(e.Mode, e.Detail) {
			return
		}
		b.emit(gui.Event{Type: gui.EventMouseLeave})

	case xproto.ConfigureNotifyEvent:
		// The root window's: RandR sends it for a logical monitor that was
		// set or deleted (xrandr --setmonitor), with no screen change event.
		if e.Window == b.plat.root {
			gui.DispatchScreensChanged(w)
			return
		}
		scaleChanged := b.maybeRescaleDPI()
		if !b.plat.perMonitorDPI() {
			// maybeRescaleDPI refreshes the cached root position only
			// when it tracks per-monitor DPI. Otherwise invalidate here so
			// the IME caret rect is recomputed against the new position.
			b.plat.haveLastPos = false
		}
		nw, nh := int32(e.Width), int32(e.Height)
		if !scaleChanged && nw == b.plat.physW && nh == b.plat.physH {
			// A move only: no frame follows.
			b.imeResendRect()
			return
		}
		b.plat.physW = nw
		b.plat.physH = nh
		b.resizeX11()
		lw, lh := b.logicalXY(b.physW, b.physH)
		b.emit(gui.Event{
			Type:         gui.EventResized,
			WindowWidth:  int(lw),
			WindowHeight: int(lh),
		})
		w.FrameFn()
		b.presentX11(w)

	case xproto.UnmapNotifyEvent:
		// ICCCM iconify unmaps the top-level window: stop asking for
		// animation frames until it is mapped again (issue #954). Only
		// minimize counts; VisibilityNotify is unreliable under a
		// compositing WM, which reports every window unobscured. The
		// window check guards against a child's unmap, should one ever
		// select SubstructureNotify. A window manager that keeps a
		// minimized window mapped (mutter) reports it through
		// _NET_WM_STATE instead; see syncWindowState.
		if e.Window == b.plat.window {
			b.plat.unmapped = true
			b.syncOccluded()
		}

	case xproto.MapNotifyEvent:
		// Restore. The show marks a full refresh and wakes the loop, so
		// the next FrameFn draws every animation at its current phase.
		// The first map at startup finds the window already shown and is
		// a no-op.
		if e.Window == b.plat.window {
			b.plat.unmapped = false
			b.syncOccluded()
		}

	case randr.ScreenChangeNotifyEvent:
		gui.DispatchScreensChanged(w)

	case xproto.PropertyNotifyEvent:
		b.propertyChangedX11(e)

	case xproto.ClientMessageEvent:
		if e.Format == 32 && len(e.Data.Data32) > 0 &&
			xproto.Atom(e.Data.Data32[0]) == b.plat.wmDelete {
			gui.DispatchCloseRequest(w)
		}

	case xproto.FocusInEvent:
		if focusRealChange(e.Mode, e.Detail) {
			b.a11ySetFocused(true)
			b.emit(gui.Event{Type: gui.EventFocused})
		}

	case xproto.FocusOutEvent:
		// Any FocusOut, a grab's included, can hide a release. A stale key
		// would mark its next real press as a repeat.
		b.plat.keysDown = [len(b.plat.keysDown)]bool{}
		if focusRealChange(e.Mode, e.Detail) {
			// An open dead-key / Multi_key sequence must not survive a
			// focus change; X11 cancels in-flight composition there.
			b.plat.compose.reset()
			// A key held across the change may be released unseen; its
			// press must not be reported for a later release (#1188).
			b.plat.pressed = [len(b.plat.pressed)]pressedKey{}
			b.a11ySetFocused(false)
			b.emit(gui.Event{Type: gui.EventUnfocused})
		}

	case xproto.MappingNotifyEvent:
		// Every core client gets it, unasked, when the keyboard or
		// modifier mapping changes; the keymap read at start is stale
		// (#1188). Sent only while the server has no XKB extension.
		if e.Request == xproto.MappingKeyboard || e.Request == xproto.MappingModifier {
			b.plat.reloadKeyboard(b.plat.conn)
		}

	case xkbNotifyEvent:
		// The same with XKB, which useXKBExtension turns on: a new keymap
		// (setxkbmap, the desktop's layout settings) or an edited one
		// (xmodmap).
		if e.kind == xkbNewKeyboardNotify || e.kind == xkbMapNotify {
			b.plat.reloadKeyboard(b.plat.conn)
		}

	case xproto.SelectionRequestEvent:
		b.plat.serveSelectionRequest(e)

	case xproto.SelectionClearEvent:
		// Only the selection actually taken from us is released. Clearing
		// both would make a getClipboard after losing PRIMARY go out to the
		// server for text we still own.
		if _, owns, ok := b.plat.selectionState(e.Selection); ok {
			*owns = false
		}

	case xproto.ExposeEvent:
		// GL: damage is repainted by the next frame; nothing to do. A soft
		// window (#1265) on a server without backing store would stay
		// damaged until something redraws, so it puts its last frame back.
		b.exposeX11(e.Count)
	}
}

// propertyChangedX11 handles a property change on the root window or on this
// window.
func (b *Backend) propertyChangedX11(e xproto.PropertyNotifyEvent) {
	if e.Window == b.plat.root {
		b.rootPropertyChanged(e.Atom)
	}
	if e.Window == b.plat.window && e.Atom == b.plat.stateAtoms.state {
		b.syncWindowState()
	}
}

// focusRealChange reports whether an X focus event reflects a genuine
// keyboard-focus change rather than one synthesized by a pointer grab
// (e.g. an interactive WM move/resize) or by pointer motion. Grab-induced
// focus churn must be ignored, otherwise focus-gated events such as
// EventResized are dropped while the window is being resized, leaving the
// layout stale until the next event.
func focusRealChange(mode, detail byte) bool {
	if mode == xproto.NotifyModeGrab || mode == xproto.NotifyModeUngrab {
		return false
	}
	switch detail {
	case xproto.NotifyDetailPointer,
		xproto.NotifyDetailPointerRoot,
		xproto.NotifyDetailNone:
		return false
	}
	return true
}

// x11ScrollLines is the lines-per-notch reported for core X11 wheel
// buttons 4–7. Unlike Windows (SPI_GETWHEELSCROLLLINES) and macOS
// (AppKit acceleration), core X11 button events carry no magnitude and
// the toolkit is expected to supply one — three lines is both the
// Windows default and what GTK and Qt use, so it is what gui.Event's
// line unit means here.
const x11ScrollLines float32 = 3

func (b *Backend) emitScroll(sx, sy float32, px, py int16, state uint16) {
	x, y := b.logicalXY(int32(px), int32(py))
	b.emit(gui.Event{
		Type:      gui.EventMouseScroll,
		ScrollX:   sx,
		ScrollY:   sy,
		MouseX:    x,
		MouseY:    y,
		Modifiers: b.plat.modifiers(state),
	})
}

// shortcutChord reports whether a key pressed with this X11 state mask is
// a shortcut (Ctrl+C, Super+V, ...) rather than typing. X11 resolves the
// keysym to the plain letter even with Ctrl held, unlike Win32 whose
// WM_CHAR delivers 0x03 for Ctrl+C — and Input only drops chars below 0x20,
// so the letter would be inserted after OnKeyDown already ran the shortcut
// (#896). GTK and Qt produce no text for these chords either. Ctrl+Alt
// stays text: some layouts type characters with it (AltGr emulation).
// The exemption is Ctrl's alone — no layout types with Super+Alt, so any
// Super chord is a shortcut.
func shortcutChord(state uint16) bool {
	m := x11key.MapModifiers(state)
	return m.Has(gui.ModSuper) || (m.Has(gui.ModCtrl) && !m.Has(gui.ModAlt))
}

// keyPressChar returns the rune a key press types, or 0 when it types
// nothing. Dead keys and Multi_key compose here. A shortcut chord is
// gated before the compose machine, not after: Ctrl+dead_acute must not
// leave an accent pending for the next plain key, and Ctrl+C pressed
// while an accent is pending must not use that accent up — GTK and Qt
// leave the compose state alone for shortcuts too. Split out of the
// KeyPress case so the path is testable without an X connection.
func keyPressChar(c *compose, sym uint32, state uint16) rune {
	if shortcutChord(state) {
		return 0
	}
	return c.feed(sym)
}

func (b *Backend) emitChar(r rune, state uint16) {
	if r == 0xFFFD {
		return
	}
	b.emit(gui.Event{
		Type:      gui.EventChar,
		CharCode:  uint32(r),
		IMEText:   string(r),
		Modifiers: b.plat.modifiers(state),
	})
}

// --- IME ---
//
// Input methods (IBus, fcitx) are reached over D-Bus (see
// gui/backend/ibus) rather than through XIM. plat.ime connects in the
// background (#1664) and redials when no input method is reachable yet
// (#1570). Until it has a session the calls below
// leave the keysym path above untouched.

// x11KeycodeOffset converts an X11 keycode to the evdev code that the input
// method client takes.
const x11KeycodeOffset = 8

// imeProcessKey offers a key press to the input method and reports
// whether it was consumed.
//
// The queue is drained on both sides of the call so composition results
// interleave with key events in the order the user produced them: a
// commit queued by the previous keystroke must not land after this one.
func (b *Backend) imeProcessKey(
	keyval uint32, code xproto.Keycode, state uint16, at xproto.Timestamp,
) bool {
	if b.plat.ime == nil {
		return false
	}
	b.drainIME()
	consumed := b.plat.ime.ProcessKey(
		keyval, uint32(code)-x11KeycodeOffset, uint32(state), uint32(at),
	)
	b.drainIME()
	return consumed
}

// drainIME turns queued input-method results into gui events. The queue
// is filled from a D-Bus goroutine; this must only run on the main
// thread, where EventFn is safe to call.
func (b *Backend) drainIME() {
	if b.plat.ime == nil {
		return
	}
	b.plat.imeBuf = b.plat.ime.Drain(b.plat.imeBuf[:0])
	b.plat.imeEvts = imeEvents(&b.plat, b.plat.imeBuf, b.plat.imeEvts[:0])
	for i := range b.plat.imeEvts {
		b.emit(b.plat.imeEvts[i])
	}
}

// maxIMECommitRunes bounds a commit string from the input method,
// which arrives over D-Bus with no length promised. Mirrors
// maxIMECompChars in ime_win32.go and maxIMEPreeditRunes in
// gui/ime.go; a commit is a phrase, far past any real one.
const maxIMECommitRunes = 4096

// imeSanitizeText strips decoding failures and caps the length of a
// string from the input method, returning empty when nothing usable
// remains. Both directions share it: a commit and a preedit each
// arrive over D-Bus with no length promised.
func imeSanitizeText(s string) string {
	if strings.ContainsRune(s, 0xFFFD) {
		s = strings.Map(func(r rune) rune {
			if r == 0xFFFD {
				return -1
			}
			return r
		}, s)
	}
	if s == "" {
		return ""
	}
	if utf8.RuneCountInString(s) > maxIMECommitRunes {
		i := 0
		for range maxIMECommitRunes {
			_, size := utf8.DecodeRuneInString(s[i:])
			i += size
		}
		s = s[:i]
	}
	return s
}

// imePixelMax bounds a scaled caret coordinate. The int32 inputs are
// already sanitized centrally (gui.imeCoord), but the DPI product and
// the root-origin sum can still leave int32 range, where the
// conversion is implementation-defined.
const imePixelMax = 1 << 30

// imeScaled scales a logical coordinate to root pixels, rounding to
// nearest and clamping to int32 range.
func imeScaled(v int32, s float32) int32 {
	f := float64(v) * float64(s)
	if f != f {
		return 0 // NaN scale (0*Inf): no defined int conversion
	}
	switch {
	case f > imePixelMax:
		return imePixelMax
	case f < -imePixelMax:
		return -imePixelMax
	case f >= 0:
		return int32(f + 0.5)
	default:
		return -int32(0.5 - f)
	}
}

// imeEvents converts input-method results to gui events, appending to
// dst. Kept separate from dispatch so the mapping is testable without
// an X connection or a running input method. p is the window's keymap
// for forwarded keys; nil reads them from the keysym alone.
func imeEvents(p *platformState, in []ibus.Event, dst []gui.Event) []gui.Event {
	for i := range in {
		ev := &in[i]
		switch ev.Kind {
		case ibus.KindPreedit:
			// Sanitized like a commit, but an empty preedit
			// still emits: it is how a composition ends, and
			// without the event the widget keeps stale text.
			dst = append(dst, gui.Event{
				Type:      gui.EventIMEComposition,
				IMEText:   imeSanitizeText(ev.Text),
				IMEStart:  ev.Cursor,
				IMELength: ev.SelLen,
			})

		case ibus.KindCommit:
			// Committed text is plain input: no modifiers apply, and
			// a decoding failure upstream must not reach the widget.
			// One event carries the whole string — the contract
			// Event documents and every other backend emits — so a
			// multi-rune CJK commit is one insert and one undo step.
			text := imeSanitizeText(ev.Text)
			if text == "" {
				continue
			}
			first, _ := utf8.DecodeRuneInString(text)
			dst = append(dst, gui.Event{
				Type:     gui.EventChar,
				CharCode: uint32(first),
				IMEText:  text,
			})

		case ibus.KindForwardKey:
			state := uint16(ev.State & 0xffff)
			mods := x11key.MapModifiers(state)
			if p != nil {
				mods = p.modifiers(state)
			}
			down := gui.Event{
				Type:      gui.EventKeyDown,
				KeyCode:   x11key.MapKeySym(ev.Keyval),
				Modifiers: mods,
			}
			down.TypedKey, down.TypedModifiers = down.KeyCode, mods
			// fcitx sends no keycode: the forwarded key is the last one
			// pressed if the keysym matches.
			if p != nil && ev.Keycode == 0 && ev.Keyval == p.lastPressSym {
				down.KeyRepeat = p.lastPressRepeat
			}
			// A key the keymap types as forwarded reports what the same
			// press reports without an input method; a keysym the engine
			// made up has only its own KeyCode (#1188).
			if code := ev.Keycode + x11KeycodeOffset; p != nil && ev.Keycode != 0 && code <= 0xff {
				// The engine sends no time, so the flag is the one of the
				// key's last press.
				down.KeyRepeat = p.repeating[code]
				if pk, sym := p.readPress(xproto.Keycode(code), state); sym == ev.Keyval {
					down.KeyCode, down.TypedKey, down.TypedModifiers = pk.code, pk.typed, mods&^pk.consumed
				}
			}
			dst = append(dst, down)
			// A shortcut chord is a key down only, as in keyPressChar.
			if r := wideKeysymToRune(ev.Keyval); r >= 0x20 && r != 0x7f &&
				!shortcutChord(state) {
				dst = append(dst, gui.Event{
					Type:      gui.EventChar,
					CharCode:  uint32(r),
					IMEText:   string(r),
					Modifiers: mods,
				})
			}
		}
	}
	return dst
}

// rootOrigin returns the window's origin in root coordinates, the frame
// the caret rect must be reported in. maybeRescaleDPI keeps the cached
// value fresh on every move, so this normally costs nothing.
func (b *Backend) rootOrigin() (int16, int16) {
	if !b.plat.haveLastPos {
		t, err := xproto.TranslateCoordinates(
			b.plat.conn, b.plat.window, b.plat.root, 0, 0,
		).Reply()
		if err == nil && t != nil {
			b.plat.lastRootX, b.plat.lastRootY = t.DstX, t.DstY
			b.plat.haveLastPos = true
		}
	}
	return b.plat.lastRootX, b.plat.lastRootY
}

func (n *nativePlatform) IMEStart() {
	if ww := n.b.plat.wl; ww != nil {
		ww.imeStart()
		return
	}
	if n.b.plat.ime == nil {
		return
	}
	n.b.plat.ime.FocusIn()
}

// IMEStop drops the input method's focus. No composition event is
// emitted here: the gui layer already clears its own state on a focus
// change (Window.setFocusID), and re-entering EventFn from inside an
// event handler would clobber the event being dispatched.
func (n *nativePlatform) IMEStop() {
	if ww := n.b.plat.wl; ww != nil {
		ww.imeStop()
		return
	}
	n.b.plat.imeHaveRect = false
	if n.b.plat.ime == nil {
		return
	}
	n.b.plat.ime.FocusOut()
}

// IMESetRect reports the caret rect so the candidate window can anchor
// to it. The gui layer works in logical points relative to the window;
// IBus wants physical pixels relative to the root.
func (n *nativePlatform) IMESetRect(x, y, w, h int32) {
	b := n.b
	if ww := b.plat.wl; ww != nil {
		ww.imeSetRect(x, y, w, h)
		return
	}
	if b.plat.ime == nil {
		return
	}
	s := b.dpiScale
	if !(s > 0) {
		s = 1
	}
	rx, ry := b.rootOrigin()
	rc := [4]int32{
		imeAddOrigin(imeScaled(x, s), rx),
		imeAddOrigin(imeScaled(y, s), ry),
		imeScaled(w, s),
		imeScaled(h, s),
	}
	// Kept for imeResendRect: the root origin above can change with no
	// frame to report the rect again.
	b.plat.imeLocal = [4]int32{x, y, w, h}
	// Cached like the Win32 rect: the render path re-reports every
	// frame while an input has focus, and this is a D-Bus call.
	if b.plat.imeHaveRect && b.plat.imeRect == rc {
		return
	}
	b.plat.imeRect, b.plat.imeHaveRect = rc, true
	b.plat.ime.SetCursorLocation(rc[0], rc[1], rc[2], rc[3])
}

// imeResendRect reports the last caret rect again. IBus and fcitx take root
// coordinates, so a window move makes the sent rect wrong, and an input
// method with its own preedit causes no frame that would correct it (#1679).
func (b *Backend) imeResendRect() {
	if !b.plat.imeHaveRect {
		return
	}
	r := b.plat.imeLocal
	(&nativePlatform{b: b}).IMESetRect(r[0], r[1], r[2], r[3])
}

// imeAddOrigin adds a root origin to a scaled coordinate without
// leaving int32 range.
func imeAddOrigin(v int32, origin int16) int32 {
	sum := int64(v) + int64(origin)
	switch {
	case sum > imePixelMax:
		return imePixelMax
	case sum < -imePixelMax:
		return -imePixelMax
	default:
		return int32(sum)
	}
}

// pointerRealExit reports whether a LeaveNotify took the pointer out of
// the window. A grab or ungrab crossing reports the pointer staying put
// while a grab changes hands, and an inferior crossing moves it into a
// child window of ours; neither is an exit (issue #587).
func pointerRealExit(mode, detail byte) bool {
	return mode == xproto.NotifyModeNormal && detail != xproto.NotifyDetailInferior
}
