package gui

import (
	"fmt"
	"testing"
	"time"
)

// Tests for Select type-ahead (#1582): a printable key moves the
// highlight to the next option whose label starts with the typed text.
// The window clock is put on manual time (syncClock), so the pause that
// resets the prefix is a clock step, not a sleep.

// typeaheadCfg is the list every test uses. Index 3 is a subheading
// that starts with "C", so a "c" search that does not skip it would
// land on it.
//
//	0 Apple, 1 Banana, 2 Blueberry, 3 [Citrus], 4 Cherry, 5 Date
func typeaheadCfg() SelectCfg {
	cfg := SelectCfg{
		ID: "s",
		Options: []SelectOption{
			NewSelectOption("Apple", "apple"),
			NewSelectOption("Banana", "banana"),
			NewSelectOption("Blueberry", "blueberry"),
			NewSelectSubheading("Citrus"),
			NewSelectOption("Cherry", "cherry"),
			NewSelectOption("Date", "date"),
		},
		OnSelect: func([]string, EventCtx) {},
	}
	applySelectDefaults(&cfg)
	return cfg
}

// typeaheadOpen opens the list with the Space key, as a user would.
// The highlight starts on row 0 (nothing selected).
func typeaheadOpen(t *testing.T, cfg *SelectCfg, w *Window) {
	t.Helper()
	selectOnKeyDown(cfg, cfg.ID, ScopeID(cfg.ID, "dropdown"),
		&Event{KeyCode: KeySpace}, w)
	if !typeaheadIsOpen(cfg, w) {
		t.Fatal("Space did not open the list")
	}
}

// typeaheadType sends one character to the select and returns the
// event, so a test can check IsHandled.
func typeaheadType(cfg *SelectCfg, w *Window, ch rune) *Event {
	e := &Event{CharCode: uint32(ch)}
	selectOnChar(cfg, cfg.ID, ScopeID(cfg.ID, "dropdown"), e, w)
	return e
}

func typeaheadHL(cfg *SelectCfg, w *Window) int {
	return StateReadOr(w, nsSelectHL, cfg.ID, -1)
}

func typeaheadIsOpen(cfg *SelectCfg, w *Window) bool {
	return StateReadOr(w, nsSelect, cfg.ID, false)
}

func TestSelectTypeaheadSingleLetter(t *testing.T) {
	w := &Window{}
	syncClock(w)
	cfg := typeaheadCfg()
	typeaheadOpen(t, &cfg, w)
	e := typeaheadType(&cfg, w, 'b')
	if got := typeaheadHL(&cfg, w); got != 1 {
		t.Errorf("highlight = %d, want 1 (Banana)", got)
	}
	if !e.IsHandled {
		t.Error("a matched key in an open list was not consumed")
	}
}

func TestSelectTypeaheadIsCaseInsensitive(t *testing.T) {
	w := &Window{}
	syncClock(w)
	cfg := typeaheadCfg()
	typeaheadOpen(t, &cfg, w)
	typeaheadType(&cfg, w, 'D')
	if got := typeaheadHL(&cfg, w); got != 5 {
		t.Errorf("highlight = %d, want 5 (Date)", got)
	}
}

func TestSelectTypeaheadMultiLetterPrefix(t *testing.T) {
	w := &Window{}
	step := syncClock(w)
	cfg := typeaheadCfg()
	typeaheadOpen(t, &cfg, w)
	typeaheadType(&cfg, w, 'b')
	step(200 * time.Millisecond)
	typeaheadType(&cfg, w, 'l')
	if got := typeaheadHL(&cfg, w); got != 2 {
		t.Errorf("highlight = %d, want 2 (Blueberry)", got)
	}
}

// Extending the prefix keeps the current row when it still matches:
// "b" lands on Banana, and "ba" must stay there, not move on.
func TestSelectTypeaheadLongerPrefixKeepsMatchingRow(t *testing.T) {
	w := &Window{}
	syncClock(w)
	cfg := typeaheadCfg()
	typeaheadOpen(t, &cfg, w)
	typeaheadType(&cfg, w, 'b')
	typeaheadType(&cfg, w, 'a')
	if got := typeaheadHL(&cfg, w); got != 1 {
		t.Errorf("highlight = %d, want 1 (Banana)", got)
	}
}

// The same letter typed again moves to the next row that starts with
// it, the way native lists cycle (WAI-ARIA APG select-only combobox).
func TestSelectTypeaheadRepeatedLetterCycles(t *testing.T) {
	w := &Window{}
	syncClock(w)
	cfg := typeaheadCfg()
	typeaheadOpen(t, &cfg, w)
	typeaheadType(&cfg, w, 'b')
	typeaheadType(&cfg, w, 'b')
	if got := typeaheadHL(&cfg, w); got != 2 {
		t.Errorf("highlight = %d, want 2 (Blueberry)", got)
	}
	typeaheadType(&cfg, w, 'b')
	if got := typeaheadHL(&cfg, w); got != 1 {
		t.Errorf("highlight = %d, want 1 (wrapped to Banana)", got)
	}
}

func TestSelectTypeaheadWrapsAround(t *testing.T) {
	w := &Window{}
	syncClock(w)
	cfg := typeaheadCfg()
	typeaheadOpen(t, &cfg, w)
	StateMap[string, int](w, nsSelectHL, capModerate).Set(cfg.ID, 5)
	typeaheadType(&cfg, w, 'a')
	if got := typeaheadHL(&cfg, w); got != 0 {
		t.Errorf("highlight = %d, want 0 (wrapped to Apple)", got)
	}
}

func TestSelectTypeaheadResetsAfterPause(t *testing.T) {
	w := &Window{}
	step := syncClock(w)
	cfg := typeaheadCfg()
	typeaheadOpen(t, &cfg, w)
	typeaheadType(&cfg, w, 'b')
	// Past the pause the prefix starts over, so "d" is a new search and
	// not "bd", which matches nothing.
	step(selectTypeaheadReset + time.Millisecond)
	typeaheadType(&cfg, w, 'd')
	if got := typeaheadHL(&cfg, w); got != 5 {
		t.Errorf("highlight = %d, want 5 (Date)", got)
	}
}

// Just inside the pause the prefix still grows.
func TestSelectTypeaheadKeepsPrefixInsidePause(t *testing.T) {
	w := &Window{}
	step := syncClock(w)
	cfg := typeaheadCfg()
	typeaheadOpen(t, &cfg, w)
	typeaheadType(&cfg, w, 'b')
	step(selectTypeaheadReset - time.Millisecond)
	typeaheadType(&cfg, w, 'l')
	if got := typeaheadHL(&cfg, w); got != 2 {
		t.Errorf("highlight = %d, want 2 (Blueberry)", got)
	}
}

func TestSelectTypeaheadSkipsSubheadings(t *testing.T) {
	w := &Window{}
	syncClock(w)
	cfg := typeaheadCfg()
	typeaheadOpen(t, &cfg, w)
	typeaheadType(&cfg, w, 'c')
	if got := typeaheadHL(&cfg, w); got != 4 {
		t.Errorf("highlight = %d, want 4 (Cherry, heading skipped)", got)
	}
}

func TestSelectTypeaheadNoMatchLeavesCursor(t *testing.T) {
	w := &Window{}
	syncClock(w)
	cfg := typeaheadCfg()
	typeaheadOpen(t, &cfg, w)
	typeaheadType(&cfg, w, 'b')
	typeaheadType(&cfg, w, 'z')
	if got := typeaheadHL(&cfg, w); got != 1 {
		t.Errorf("highlight = %d, want 1 (unchanged)", got)
	}
}

// A space inside a prefix is part of the search, so "new j" finds
// "New Jersey" past "New York". A leading space is not a search.
func TestSelectTypeaheadSpaceInsidePrefix(t *testing.T) {
	w := &Window{}
	syncClock(w)
	cfg := SelectCfg{ID: "s", Items: []string{
		"Nebraska", "New York", "New Jersey",
	}}
	applySelectDefaults(&cfg)
	typeaheadOpen(t, &cfg, w)
	// The open list consumes the space (it is the list's key) but does
	// not start a search with it.
	typeaheadType(&cfg, w, ' ')
	ta := StateReadOr(w, nsSelectTypeahead, cfg.ID, selectTypeahead{})
	if ta.n != 0 {
		t.Errorf("a leading space was taken as a search: prefix %q",
			ta.buf[:ta.n])
	}
	for _, ch := range "new j" {
		typeaheadType(&cfg, w, ch)
	}
	if got := typeaheadHL(&cfg, w); got != 2 {
		t.Errorf("highlight = %d, want 2 (New Jersey)", got)
	}
}

// A closed, focused select opens on a matching key and highlights the
// match, as the WAI-ARIA select-only combobox does. It does not
// select: the value changes only on Enter or a click.
func TestSelectTypeaheadClosedOpensOnMatch(t *testing.T) {
	w := &Window{}
	syncClock(w)
	cfg := typeaheadCfg()
	selected := false
	cfg.OnSelect = func([]string, EventCtx) { selected = true }
	e := typeaheadType(&cfg, w, 'c')
	if !typeaheadIsOpen(&cfg, w) {
		t.Fatal("a matching key did not open the closed list")
	}
	if got := typeaheadHL(&cfg, w); got != 4 {
		t.Errorf("highlight = %d, want 4 (Cherry)", got)
	}
	if !e.IsHandled {
		t.Error("the key that opened the list was not consumed")
	}
	if selected {
		t.Error("type-ahead called OnSelect")
	}
}

// From a closed select the search starts after the selected option, so
// a second "b" press steps from Banana to Blueberry.
func TestSelectTypeaheadClosedStartsAfterSelected(t *testing.T) {
	w := &Window{}
	syncClock(w)
	cfg := typeaheadCfg()
	cfg.Selected = []string{"banana"}
	typeaheadType(&cfg, w, 'b')
	if got := typeaheadHL(&cfg, w); got != 2 {
		t.Errorf("highlight = %d, want 2 (Blueberry)", got)
	}
}

func TestSelectTypeaheadClosedNoMatchStaysClosed(t *testing.T) {
	w := &Window{}
	syncClock(w)
	cfg := typeaheadCfg()
	e := typeaheadType(&cfg, w, 'z')
	if typeaheadIsOpen(&cfg, w) {
		t.Error("a key with no match opened the list")
	}
	if e.IsHandled {
		t.Error("a key with no match on a closed list was consumed")
	}
}

// A shortcut chord is not typing: Cmd+B or Ctrl+B must not search.
func TestSelectTypeaheadIgnoresShortcutChords(t *testing.T) {
	for _, mod := range []Modifier{ModCtrl, ModSuper} {
		w := &Window{}
		syncClock(w)
		cfg := typeaheadCfg()
		typeaheadOpen(t, &cfg, w)
		e := &Event{CharCode: 'b', Modifiers: mod}
		selectOnChar(&cfg, cfg.ID, ScopeID(cfg.ID, "dropdown"), e, w)
		if got := typeaheadHL(&cfg, w); got != 0 {
			t.Errorf("mod %v: highlight = %d, want 0", mod, got)
		}
		if e.IsHandled {
			t.Errorf("mod %v: chord was consumed", mod)
		}
	}
}

// Two selects keep separate prefixes: typing in one does not extend the
// other's search.
func TestSelectTypeaheadPrefixIsPerSelect(t *testing.T) {
	w := &Window{}
	syncClock(w)
	a := typeaheadCfg()
	b := typeaheadCfg()
	b.ID = "t"
	typeaheadOpen(t, &a, w)
	typeaheadOpen(t, &b, w)
	typeaheadType(&a, w, 'b')
	typeaheadType(&b, w, 'd')
	if got := typeaheadHL(&b, w); got != 5 {
		t.Errorf("second select highlight = %d, want 5 (Date)", got)
	}
}

func TestSelectTypeaheadAllocsNothing(t *testing.T) {
	w := &Window{}
	step := syncClock(w)
	cfg := typeaheadCfg()
	scrollID := ScopeID(cfg.ID, "dropdown")
	e := &Event{}
	press := func(ch rune) {
		e.IsHandled = false
		e.CharCode = uint32(ch)
		selectOnChar(&cfg, cfg.ID, scrollID, e, w)
	}
	// One run covers every branch: a closed list opening on a match
	// ("b"), a longer prefix ("bl"), a multi-byte rune that misses
	// ("blé"), and the same letter again after a pause ("b", "b").
	run := func() {
		StateMap[string, bool](w, nsSelect, capModerate).Delete(cfg.ID)
		step(2 * selectTypeaheadReset)
		press('b')
		press('l')
		press('é')
		step(2 * selectTypeaheadReset)
		press('b')
		press('b')
	}
	run() // warm the state maps
	if allocs := testing.AllocsPerRun(100, run); allocs != 0 {
		t.Errorf("allocs per run = %v, want 0", allocs)
	}
}

// Case folding goes through textfold (#1542): letters outside A–Z
// match in either case, and a letter whose folded form has another byte
// length (the Kelvin sign and k) still matches.
func TestSelectTypeaheadFoldsBeyondASCII(t *testing.T) {
	tests := []struct {
		label string
		typed string
	}{
		{"Ärger", "är"},
		{"äpfel", "ÄP"},
		{"Москва", "мос"},
		{"\u212Aelvin", "ke"},
	}
	for _, tt := range tests {
		w := &Window{}
		syncClock(w)
		cfg := SelectCfg{ID: "s", Items: []string{"Zed", tt.label}}
		applySelectDefaults(&cfg)
		typeaheadOpen(t, &cfg, w)
		for _, ch := range tt.typed {
			typeaheadType(&cfg, w, ch)
		}
		if got := typeaheadHL(&cfg, w); got != 1 {
			t.Errorf("%q typed for %q: highlight = %d, want 1",
				tt.typed, tt.label, got)
		}
	}
}

// A prefix longer than the buffer keeps the runes that fit and still
// searches, so a long burst of keys does not panic or lose the match.
func TestSelectTypeaheadLongPrefixIsCapped(t *testing.T) {
	w := &Window{}
	syncClock(w)
	long := "abcdefghijklmnopqrstuvwxyzabcdefghij" // 36 bytes > 32
	cfg := SelectCfg{ID: "s", Items: []string{"Zed", long}}
	applySelectDefaults(&cfg)
	typeaheadOpen(t, &cfg, w)
	for _, ch := range long {
		typeaheadType(&cfg, w, ch)
	}
	if got := typeaheadHL(&cfg, w); got != 1 {
		t.Errorf("highlight = %d, want 1", got)
	}
	// The kept prefix is the first 32 bytes, not cleared or cut short.
	ta := StateReadOr(w, nsSelectTypeahead, cfg.ID, selectTypeahead{})
	if got := string(ta.buf[:ta.n]); got != long[:len(ta.buf)] {
		t.Errorf("stored prefix = %q, want %q", got, long[:len(ta.buf)])
	}
}

// A prefix does not outlive the list. After a miss ("z") the user
// closes the list with Escape and types "b" at once: that is a new
// search, which opens the list on Banana, not "zb", which matches
// nothing and would drop the key.
func TestSelectTypeaheadCloseResetsPrefix(t *testing.T) {
	w := &Window{}
	syncClock(w)
	cfg := typeaheadCfg()
	typeaheadOpen(t, &cfg, w)
	typeaheadType(&cfg, w, 'z')
	selectOnKeyDown(&cfg, cfg.ID, ScopeID(cfg.ID, "dropdown"),
		&Event{KeyCode: KeyEscape}, w)
	if typeaheadIsOpen(&cfg, w) {
		t.Fatal("Escape did not close the list")
	}
	typeaheadType(&cfg, w, 'b')
	if !typeaheadIsOpen(&cfg, w) {
		t.Fatal("b after Escape did not open the list")
	}
	if got := typeaheadHL(&cfg, w); got != 1 {
		t.Errorf("highlight = %d, want 1 (Banana)", got)
	}
}

// An empty list finds nothing and does not divide by zero.
func TestSelectTypeaheadFindEmptyList(t *testing.T) {
	cfg := SelectCfg{ID: "s"}
	if got := selectTypeaheadFind(&cfg, []byte("a"), 0); got != -1 {
		t.Errorf("find on empty list = %d, want -1", got)
	}
}

// Through the window: a focused, closed select gets a typed letter as a
// real EventChar (Window.TestType) and opens on the match.
func TestSelectTypeaheadThroughWindowDispatch(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	syncClock(w)
	cfg := SelectCfg{ID: "s", Placeholder: "Pick", Options: []SelectOption{
		NewSelectOption("Go", "go"),
		NewSelectOption("Rust", "rust"),
		NewSelectOption("Zig", "zig"),
	}}
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{ID: "panel", Content: []View{Select(cfg)}})
	})
	// Read the effective ID back; never spell the scope join.
	ids := w.ResolveID("s")
	if len(ids) != 1 {
		t.Fatalf("ResolveID(s) = %q, want one match", ids)
	}
	id := ids[0]
	if err := w.TestType(id, "r"); err != nil {
		t.Fatal(err)
	}
	if !StateReadOr(w, nsSelect, id, false) {
		t.Fatal("typing r on the focused, closed select did not open it")
	}
	if got := StateReadOr(w, nsSelectHL, id, -1); got != 1 {
		t.Errorf("highlight = %d, want 1 (Rust)", got)
	}
}

// Characters that are not text, and lists with nothing to search, change
// nothing and are not consumed.
func TestSelectTypeaheadIgnoresNonText(t *testing.T) {
	tests := []struct {
		name  string
		char  uint32
		empty bool
	}{
		{name: "enter", char: '\r'},
		{name: "tab", char: '\t'},
		{name: "delete", char: 0x7f},
		{name: "surrogate", char: 0xD800},
		{name: "past max rune", char: 0x110000},
		{name: "negative as rune", char: 0xFFFFFFFF},
		{name: "empty list", char: 'b', empty: true},
	}
	for _, tt := range tests {
		// Both states: on a closed list a miss is not consumed anyway,
		// so only the open list (which swallows a miss) proves a
		// non-text key never becomes a search.
		for _, open := range []bool{false, true} {
			if open && tt.empty {
				continue // an empty list cannot open
			}
			t.Run(fmt.Sprintf("%s/open=%v", tt.name, open), func(t *testing.T) {
				w := &Window{}
				syncClock(w)
				cfg := typeaheadCfg()
				if tt.empty {
					cfg.Options = nil
				}
				if open {
					typeaheadOpen(t, &cfg, w)
				}
				e := &Event{CharCode: tt.char}
				selectOnChar(&cfg, cfg.ID, ScopeID(cfg.ID, "dropdown"), e, w)
				if e.IsHandled {
					t.Error("consumed")
				}
				if typeaheadIsOpen(&cfg, w) != open {
					t.Errorf("open = %v, want %v", !open, open)
				}
				if open && typeaheadHL(&cfg, w) != 0 {
					t.Errorf("highlight = %d, want 0", typeaheadHL(&cfg, w))
				}
			})
		}
	}
}

// The OnChar closure declines a context with no event and does not
// panic: AmendLayout-style contexts carry a nil Event.
func TestSelectOnCharNilEvent(t *testing.T) {
	w := &Window{}
	cfg := typeaheadCfg()
	makeSelectOnChar(&cfg, cfg.ID, ScopeID(cfg.ID, "dropdown"))(
		EventCtx{Window: w})
	if typeaheadIsOpen(&cfg, w) {
		t.Error("a nil event opened the list")
	}
}

// An Items "---" subheading is skipped like a typed one.
func TestSelectTypeaheadSkipsItemsSubheading(t *testing.T) {
	w := &Window{}
	syncClock(w)
	cfg := SelectCfg{ID: "s", Items: []string{"Apple", "---Fruit", "Fig"}}
	applySelectDefaults(&cfg)
	typeaheadOpen(t, &cfg, w)
	typeaheadType(&cfg, w, 'f')
	if got := typeaheadHL(&cfg, w); got != 2 {
		t.Errorf("highlight = %d, want 2 (Fig, heading skipped)", got)
	}
}

// Reopening starts a new search too. Miss with "z", close with Escape,
// reopen with Space and type "b" within the second: that is "b", not
// "zb".
func TestSelectTypeaheadReopenResetsPrefix(t *testing.T) {
	w := &Window{}
	syncClock(w)
	cfg := typeaheadCfg()
	scrollID := ScopeID(cfg.ID, "dropdown")
	typeaheadOpen(t, &cfg, w)
	typeaheadType(&cfg, w, 'z')
	selectOnKeyDown(&cfg, cfg.ID, scrollID, &Event{KeyCode: KeyEscape}, w)
	typeaheadOpen(t, &cfg, w)
	typeaheadType(&cfg, w, 'b')
	if got := typeaheadHL(&cfg, w); got != 1 {
		t.Errorf("highlight = %d, want 1 (Banana)", got)
	}
}

// AltGr types letters. Windows reports it as Ctrl+Alt (winkey.ModState),
// so a Ctrl+Alt character is text, as on X11; Ctrl alone and Super stay
// shortcuts.
func TestSelectTypeaheadAcceptsAltGrLetters(t *testing.T) {
	w := &Window{}
	syncClock(w)
	cfg := SelectCfg{ID: "s", Items: []string{"Kraków", "Łódź"}}
	applySelectDefaults(&cfg)
	typeaheadOpen(t, &cfg, w)
	e := &Event{CharCode: 'ł', Modifiers: ModCtrl | ModAlt}
	selectOnChar(&cfg, cfg.ID, ScopeID(cfg.ID, "dropdown"), e, w)
	if got := typeaheadHL(&cfg, w); got != 1 {
		t.Errorf("highlight = %d, want 1 (Łódź)", got)
	}
	if !e.IsHandled {
		t.Error("an AltGr letter was not consumed")
	}
}

// Through the window: Space opens a focused, closed select, and the space
// char the backend sends after the keydown is claimed by the open list,
// so it does not reach an app handler.
func TestSelectSpaceCharAfterOpenIsConsumed(t *testing.T) {
	w := NewTestWindow(t, WindowCfg{})
	syncClock(w)
	cfg := SelectCfg{ID: "s", Placeholder: "Pick", Options: []SelectOption{
		NewSelectOption("Go", "go"),
		NewSelectOption("Rust", "rust"),
	}}
	w.TestRender(func(*Window) View {
		return Column(ContainerCfg{ID: "panel", Content: []View{Select(cfg)}})
	})
	ids := w.ResolveID("s")
	if len(ids) != 1 {
		t.Fatalf("ResolveID(s) = %q, want one match", ids)
	}
	id := ids[0]
	if err := w.TestFocus(id); err != nil {
		t.Fatal(err)
	}
	down := Event{Type: EventKeyDown, KeyCode: KeySpace}
	w.EventFn(&down)
	w.settle()
	if !StateReadOr(w, nsSelect, id, false) {
		t.Fatal("Space did not open the select")
	}
	char := Event{Type: EventChar, CharCode: charSpace}
	w.EventFn(&char)
	w.settle()
	if !char.IsHandled {
		t.Error("the space char on the open list was not consumed")
	}
}
