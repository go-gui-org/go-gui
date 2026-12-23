//go:build linux

package ibus

import (
	"strings"
	"unicode/utf8"

	"github.com/godbus/dbus/v5"
)

// fcitx has two D-Bus interfaces that Go-Gui speaks, both on the session bus.
// The portal one, org.fcitx.Fcitx.InputMethod1, is served by fcitx 5 and by a
// fcitx 4 with its fcitx-ipcportal module (#1646). The classic one,
// org.fcitx.Fcitx.InputMethod, is for a fcitx 4 without that module (#1661).
// Both are close to IBus in shape: create a context, send keys, get an answer,
// receive preedit and commit signals. This file holds every point where the
// three differ; the session, queue and writer code is shared.

const (
	nameFcitx    = "org.freedesktop.portal.Fcitx"
	pathFcitx    = "/org/freedesktop/portal/inputmethod"
	ifaceFcitx   = "org.fcitx.Fcitx.InputMethod1"
	fcitxContext = "org.fcitx.Fcitx.InputContext1"

	// The classic interface. fcitx 4 takes the bus name with the display
	// number appended, and the plain name too when no other daemon has it.
	nameFcitxClassic    = "org.fcitx.Fcitx"
	pathFcitxClassic    = "/inputmethod"
	fcitxClassicIM      = "org.fcitx.Fcitx.InputMethod"
	fcitxClassicContext = "org.fcitx.Fcitx.InputContext"

	// An input context's object path is this followed by its number.
	pathFcitxClassicContext = "/inputcontext_"

	// The key type argument of the classic ProcessKeyEvent and ForwardKey.
	fcitxPressKey   int32 = 0
	fcitxReleaseKey int32 = 1

	// fcitx capability bits. Preedit and formatted preedit: Go-Gui draws the
	// composition and highlights its clause. The candidate window stays with
	// fcitx, as with IBus.
	capFcitxPreedit          = 1 << 1
	capFcitxFormattedPreedit = 1 << 4

	// The text format flag that marks the clause being converted.
	fcitxFormatHighLight = 1 << 4

	// fcitx takes X11 keycodes. The callers pass evdev codes, as IBus wants.
	fcitxKeycodeOffset = 8
)

// protocol selects the D-Bus interface a session speaks. The zero value is
// IBus, so a session built as a literal keeps working.
type protocol uint8

const (
	protoIBus         protocol = iota
	protoFcitx                 // the portal interface, InputContext1
	protoFcitxClassic          // fcitx 4's own interface, InputContext
)

// context returns the D-Bus interface of an input context. It prefixes the
// methods the client calls and the signals it receives.
func (p protocol) context() string {
	switch p {
	case protoFcitx:
		return fcitxContext
	case protoFcitxClassic:
		return fcitxClassicContext
	}
	return ifaceContext
}

// fcitxProperty is one (ss) entry of CreateInputContext's argument.
type fcitxProperty struct{ Name, Value string }

// method returns the full D-Bus name of an input-context method. The client
// code names methods the IBus way; fcitx renames two of them.
func (p protocol) method(name string) string {
	if p != protoIBus {
		switch name {
		case "SetCursorLocation":
			name = "SetCursorRect"
		case "Destroy":
			name = "DestroyIC"
		}
	}
	return p.context() + "." + name
}

// keyArgs fills args with the ProcessKeyEvent arguments and returns how many
// it used. ms is the event time: fcitx 4 toggles on a Shift tap only when the
// press and the release are under 500 ms apart, so it must be real. Only the
// difference between two events matters, so any millisecond clock serves.
func (p protocol) keyArgs(
	args *[maxArgs]any, keyval, keycode, state uint32, release bool, ms uint32,
) int {
	args[0], args[1], args[2] = keyval, keycode, state
	if p == protoIBus {
		if release {
			args[2] = state | releaseMask
		}
		return 3
	}
	args[1] = keycode + fcitxKeycodeOffset
	args[3] = release
	if p == protoFcitxClassic {
		keyType := fcitxPressKey
		if release {
			keyType = fcitxReleaseKey
		}
		args[3] = keyType
	}
	args[4] = ms
	return 5
}

// consumedReply reads the answer to ProcessKeyEvent: a bool, or for the classic
// interface an int32 that is positive when fcitx took the key. A reply of
// another shape is an error, and reports the key as not consumed.
func (p protocol) consumedReply(call *dbus.Call) (bool, error) {
	if p == protoFcitxClassic {
		var ret int32
		err := call.Store(&ret)
		return err == nil && ret > 0, err
	}
	var consumed bool
	err := call.Store(&consumed)
	return consumed, err
}

// decodeFcitxPreedit reads the body of UpdateFormattedPreedit, (a(si), i):
// text segments with format flags, and a cursor in bytes. It returns the text,
// and a cursor and clause length in runes. As for IBus, a highlighted clause
// gives both; without one the cursor is used and the length is 0.
//
// The value comes from a process Go-Gui does not control, so every type is
// checked: a wrong shape returns false and the signal is dropped.
func decodeFcitxPreedit(body []any) (text string, cursor, selLen int32, ok bool) {
	if len(body) < 2 {
		return "", 0, 0, false
	}
	byteCursor, ok := body[1].(int32)
	if !ok {
		return "", 0, 0, false
	}

	var (
		b                strings.Builder
		runes            int
		selStart, selEnd int
	)
	add := func(seg []any) bool {
		if len(seg) < 2 {
			return false
		}
		part, isStr := seg[0].(string)
		flags, isInt := seg[1].(int32)
		if !isStr || !isInt {
			return false
		}
		n := utf8.RuneCountInString(part)
		if flags&fcitxFormatHighLight != 0 && n > 0 {
			// Only the first run of highlighted segments counts.
			switch selEnd {
			case 0:
				selStart, selEnd = runes, runes+n
			case runes:
				selEnd += n
			}
		}
		runes += n
		b.WriteString(part)
		return true
	}

	// godbus decodes a(si) to [][]any. []any of []any is accepted too.
	switch list := unwrap(body[0]).(type) {
	case [][]any:
		for _, seg := range list {
			if !add(seg) {
				return "", 0, 0, false
			}
		}
	case []any:
		for _, v := range list {
			seg, isSlice := unwrap(v).([]any)
			if !isSlice || !add(seg) {
				return "", 0, 0, false
			}
		}
	default:
		return "", 0, 0, false
	}
	text = b.String()

	if selEnd > selStart {
		//nolint:gosec // bounded by the D-Bus message size
		return text, int32(selStart), int32(selEnd - selStart), true
	}
	// Clamp, then step back to the start of the rune the cursor is in. A
	// negative cursor means fcitx shows none.
	at := min(max(int(byteCursor), 0), len(text))
	for at > 0 && at < len(text) && !utf8.RuneStart(text[at]) {
		at--
	}
	//nolint:gosec // bounded by the D-Bus message size
	return text, int32(utf8.RuneCountInString(text[:at])), 0, true
}

// decodeFcitxForwardKey reads the body of ForwardKey: keysym, state and the key
// type, which is a bool release flag on the portal interface and an int32 on
// the classic one. fcitx sends no keycode.
func decodeFcitxForwardKey(body []any) (keyval, state uint32, release, ok bool) {
	if len(body) < 3 {
		return 0, 0, false, false
	}
	var okVal, okState, okType bool
	keyval, okVal = body[0].(uint32)
	state, okState = body[1].(uint32)
	switch keyType := body[2].(type) {
	case bool:
		release, okType = keyType, true
	case int32:
		release, okType = keyType == fcitxReleaseKey, true
	}
	if !okVal || !okState || !okType {
		return 0, 0, false, false
	}
	return keyval, state, release, true
}
