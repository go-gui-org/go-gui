package gui

import (
	"time"
	"unicode/utf8"

	"github.com/go-gui-org/go-gui/gui/internal/textfold"
)

func makeSelectOnKeyDown(
	cfg *SelectCfg, id, scrollID string,
) func(EventCtx) {
	return func(ctx EventCtx) {
		selectOnKeyDown(cfg, id, scrollID, ctx.Event, ctx.Window)
		if cfg.OnKeyDown != nil && !ctx.Event.IsHandled {
			cfg.OnKeyDown(ctx)
		}
	}
}

func selectOnKeyDown(
	cfg *SelectCfg, id, scrollID string, e *Event, w *Window,
) {
	ss := StateMap[string, bool](w, nsSelect, capModerate)
	// Default false: absent entry means dropdown not open.
	isOpen := ss.GetOr(id, false)

	// Close on escape or tab. First, so that a list with no items,
	// which a click can still open, closes before Escape goes on to
	// cfg.OnKeyDown.
	if (e.KeyCode == KeyEscape || e.KeyCode == KeyTab) && isOpen {
		ss.Clear()
		e.IsHandled = true
		return
	}

	n := cfg.optionCount()
	if n == 0 {
		return
	}
	sh := StateMap[string, int](w, nsSelectHL, capModerate)

	// Open on space/enter.
	if (e.KeyCode == KeySpace || e.KeyCode == KeyEnter) && !isOpen {
		ss.Set(id, true)
		sh.Set(id, selectInitialHighlight(cfg))
		selectTypeaheadClear(id, w)
		e.IsHandled = true
		return
	}

	if !isOpen {
		return
	}

	// Default 0: first item highlighted; bounds-checked before use.
	currentIdx := sh.GetOr(id, 0)
	action := listCoreNavigate(e.KeyCode, n)

	if action == listCoreSelectItem {
		if currentIdx >= 0 && currentIdx < n {
			option := cfg.optionAt(currentIdx)
			if !option.isSubheading {
				var s []string
				if cfg.SelectMultiple {
					s = listboxNextSelectedIDs(
						cfg.Selected, option.Value, true)
				} else {
					ss.Clear()
					s = []string{option.Value}
				}
				if cfg.OnSelect != nil {
					cfg.OnSelect(s, EventCtx{nil, e, w})
				}
			}
		}
		e.IsHandled = true
		return
	}

	if action == listCoreFirst || action == listCoreLast {
		var nextIdx int
		if action == listCoreFirst {
			nextIdx = selectNextSelectable(cfg, 0, 1)
		} else {
			nextIdx = selectNextSelectable(cfg, n-1, -1)
		}
		if nextIdx >= 0 {
			sh.Set(id, nextIdx)
			selectScrollTo(cfg, scrollID, nextIdx, w)
			e.IsHandled = true
		}
		return
	}

	if action == listCoreMoveUp || action == listCoreMoveDown {
		dir := 1
		if action == listCoreMoveUp {
			dir = -1
		}
		nextIdx := selectNextSelectable(cfg, currentIdx+dir, dir)
		if nextIdx >= 0 {
			sh.Set(id, nextIdx)
			selectScrollTo(cfg, scrollID, nextIdx, w)
			e.IsHandled = true
		}
	}
}

// selectNextSelectable finds the next non-subheader option starting
// at start, stepping by dir (+1 or -1). Returns -1 if none found.
func selectNextSelectable(cfg *SelectCfg, start, dir int) int {
	for i := start; i >= 0 && i < cfg.optionCount(); i += dir {
		if !cfg.optionAt(i).isSubheading {
			return i
		}
	}
	return -1
}

// selectTypeaheadReset is the pause that ends a type-ahead search. A key
// typed sooner than this after the last one extends the prefix ("b",
// "l" finds "Blueberry"); a key typed later starts a new search. One
// second is long enough for a slow typist to spell a few letters, and
// short enough that a user who stops to look for another option is not
// caught by the old prefix when typing again.
const selectTypeaheadReset = time.Second

// selectTypeahead is one select's type-ahead search: the prefix typed so
// far, folded (textfold.Rune) as each key arrives, and when its last key
// came. The prefix lives in a fixed array, not
// a string, so a key press allocates nothing (a string would grow on the
// heap with every key). Labels long enough to need a longer prefix are
// rare; keys past the end are dropped and the search keeps the prefix it
// has.
type selectTypeahead struct {
	at  time.Time
	buf [32]byte
	n   uint8
}

func makeSelectOnChar(
	cfg *SelectCfg, id, scrollID string,
) func(EventCtx) {
	return func(ctx EventCtx) {
		// No originating event: no character to search for.
		if ctx.Event == nil {
			return
		}
		selectOnChar(cfg, id, scrollID, ctx.Event, ctx.Window)
	}
}

// typedChar returns the character an EventChar types, and false when
// the event is not typing. Select type-ahead and the Combobox filter
// share it, so both treat the same keys as text (#1584).
func typedChar(e *Event) (rune, bool) {
	// A shortcut chord (Cmd+B, Ctrl+B) is not typing. Alt and AltGr
	// stay allowed: on many layouts they type letters. Ctrl with Alt is
	// AltGr too: Windows reports AltGr as Ctrl+Alt (winkey.ModState),
	// and X11 types text with it. A control character from such a chord
	// is still dropped by the printable check below.
	if e.Modifiers&ModSuper != 0 ||
		(e.Modifiers&ModCtrl != 0 && e.Modifiers&ModAlt == 0) {
		return 0, false
	}
	ch := rune(e.CharCode)
	// Control characters (Enter, Tab, Backspace, Delete) belong to
	// OnKeyDown.
	if ch < charSpace || ch == 0x7f || !utf8.ValidRune(ch) {
		return 0, false
	}
	return ch, true
}

// selectOnChar is Select's type-ahead (#1582). A printable character
// moves the highlight to the next option whose Label starts with the
// characters typed so far, compared without case. Subheadings are never
// a match, and the search wraps from the last row to the first. A key
// with no match leaves the highlight where it is.
//
// Which row the search starts at:
//
//   - The first key of a search, or the same letter typed again ("b",
//     "bb"), starts on the row after the highlight. Pressing "b" again
//     so steps through the options that start with "b", the way native
//     lists cycle.
//   - A longer prefix ("bl") starts on the highlighted row itself, so
//     the row a shorter prefix found stays put while it still matches.
//
// A closed select that has focus searches too, from the selected
// option. A match opens the list with the match highlighted; it does
// not select it. This is the WAI-ARIA select-only combobox pattern, and
// it keeps the value from changing under a user who typed while the
// list was out of sight. Enter or a click still makes the choice. A key
// with no match leaves a closed select closed and the key unconsumed,
// so it can still reach an app handler.
//
// Type-ahead never adds a text field: filtering the list by what is
// typed is Combobox's job.
func selectOnChar(
	cfg *SelectCfg, id, scrollID string, e *Event, w *Window,
) {
	ch, ok := typedChar(e)
	if !ok {
		return
	}
	n := cfg.optionCount()
	if n == 0 {
		return
	}

	ss := StateMap[string, bool](w, nsSelect, capModerate)
	// Default false: absent entry means the dropdown is not open.
	isOpen := ss.GetOr(id, false)

	st := StateMap[string, selectTypeahead](w, nsSelectTypeahead, capModerate)
	// Default zero: no search in progress.
	ta := st.GetOr(id, selectTypeahead{})
	now := w.clockNow()
	// A search lasts for one opening of the list. A pause ends it, and so
	// does a close: a prefix seen while closed is left from a list that
	// has closed since (Escape, Enter, a click, focus loss), and the
	// open paths delete it (selectTypeaheadClear), so a reopened list
	// starts fresh too. Kept, a miss typed before the close ("z") would
	// spoil the first key after it ("zb").
	if ta.n > 0 && (!isOpen || now.Sub(ta.at) > selectTypeaheadReset) {
		ta.n = 0
	}
	// A leading space is not a search: no label is looked up by it,
	// and Space has its own job (it opens a closed list). Inside a
	// prefix it is part of the label ("New York"). The Space keydown
	// opens a closed list, and the backend then sends the space char to
	// the now-open list: that char is the list's, so it is consumed and
	// does not reach an app handler (as charHandler claims a
	// click-on-Space char, #658). On a closed list it travels on.
	if ch == charSpace && ta.n == 0 {
		if isOpen {
			e.IsHandled = true
		}
		return
	}
	// Folded here, once per key, so the search compares each label as
	// it is, with no copy (#1542, gui/internal/textfold).
	ch = textfold.Rune(ch)
	// size > 0 also rules out RuneLen's -1 for an invalid rune, which
	// would pass the length check and then overrun buf in EncodeRune.
	if size := utf8.RuneLen(ch); size > 0 && int(ta.n)+size <= len(ta.buf) {
		ta.n += uint8(utf8.EncodeRune(ta.buf[ta.n:], ch))
	}
	ta.at = now
	prefix := ta.buf[:ta.n]

	sh := StateMap[string, int](w, nsSelectHL, capModerate)
	// cur is the row the search moves away from: the highlight of an
	// open list, the selected option of a closed one. -1 (closed,
	// nothing selected) makes the search start at row 0.
	var cur int
	if isOpen {
		// Default 0: the first row is highlighted on open.
		cur = sh.GetOr(id, 0)
	} else {
		cur = selectSelectedIndex(cfg)
	}

	var idx int
	if first, size := utf8.DecodeRune(prefix); selectTypeaheadRepeats(prefix, first) {
		idx = selectTypeaheadFind(cfg, prefix[:size], cur+1)
	} else {
		idx = selectTypeaheadFind(cfg, prefix, cur)
	}

	if idx < 0 && !isOpen {
		// Not consumed, so not ours: forget the key, or it would spoil
		// the next search.
		st.Delete(id)
		return
	}
	// An open list keeps the prefix and swallows the key even on a miss,
	// as a native list does: the typing was meant for it.
	st.Set(id, ta)
	e.IsHandled = true
	if idx < 0 {
		return
	}
	sh.Set(id, idx)
	if !isOpen {
		ss.Set(id, true)
	}
	selectScrollTo(cfg, scrollID, idx, w)
	w.InvalidateLayout()
}

// selectTypeaheadClear ends any type-ahead search of the select keyed by
// id. The Space/Enter and click paths that open the list call it, so a
// prefix typed before a close does not carry into the next opening.
func selectTypeaheadClear(id string, w *Window) {
	StateMap[string, selectTypeahead](w, nsSelectTypeahead, capModerate).Delete(id)
}

// selectTypeaheadRepeats reports whether prefix is one rune, or the same
// rune typed more than once ("bbb"). Such a search steps to the next row
// that starts with that rune.
func selectTypeaheadRepeats(prefix []byte, first rune) bool {
	for _, r := range string(prefix) {
		if r != first {
			return false
		}
	}
	return true
}

// selectTypeaheadFind returns the first selectable row at or after start
// whose label starts with the folded prefix, ignoring case, wrapping past
// the last row to the first. It returns -1 when no row matches. start may
// be -1 or n; the modulo brings it into range.
func selectTypeaheadFind(cfg *SelectCfg, prefix []byte, start int) int {
	// The string does not escape and fits the compiler's 32-byte stack
	// buffer (selectTypeahead.buf is that size), so this converts
	// without a heap allocation; TestSelectTypeaheadAllocsNothing holds
	// it to that.
	q := string(prefix)
	n := cfg.optionCount()
	if n == 0 {
		// No rows: nothing to find, and the modulo below would divide
		// by zero.
		return -1
	}
	start = ((start % n) + n) % n
	for k := range n {
		i := (start + k) % n
		opt := cfg.optionAt(i)
		if !opt.isSubheading && textfold.HasPrefix(opt.Label, q) {
			return i
		}
	}
	return -1
}
