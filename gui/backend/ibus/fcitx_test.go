//go:build linux

package ibus

import (
	"reflect"
	"testing"

	"github.com/godbus/dbus/v5"
)

// newFcitxClient is newFakeClient for a session that speaks fcitx.
func newFcitxClient(f *fakeCtx) *Client {
	c, _ := newFakeClient(f)
	c.sess.proto = protoFcitx
	return c
}

// A press carries the X11 keycode, the release flag and the event time. The caller
// passes an evdev keycode, which is 8 less than the X11 one.
func TestFcitxPressArgs(t *testing.T) {
	f := &fakeCtx{consumed: true}
	c := newFcitxClient(f)
	defer c.Close()
	c.FocusIn()

	if !c.ProcessKey('a', 30, 1, 5000) {
		t.Error("consumed press reported unconsumed")
	}
	want := []any{uint32('a'), uint32(38), uint32(1), false,
		uint32(5000)}
	if got := f.callMethods[0]; got != fcitxContext+".ProcessKeyEvent" {
		t.Errorf("method = %q", got)
	}
	if got := f.callArgs[0]; !reflect.DeepEqual(got, want) {
		t.Errorf("args = %#v, want %#v", got, want)
	}
}

// The release is a flag of its own. The IBus release bit must not be set.
func TestFcitxReleaseArgs(t *testing.T) {
	f := &fakeCtx{}
	c := newFcitxClient(f)
	defer c.Close()
	c.FocusIn()

	c.ProcessKeyRelease('a', 30, 1, 5600)
	flushWrites(t, c)
	want := []any{uint32('a'), uint32(38), uint32(1), true,
		uint32(5600)}
	if !reflect.DeepEqual(f.lastGo, want) {
		t.Errorf("args = %#v, want %#v", f.lastGo, want)
	}
}

// fcitx makes a context current when a key arrives, which undoes FocusOut. So
// no key is sent unless a text field has focus.
func TestFcitxNoKeysWithoutFocus(t *testing.T) {
	f := &fakeCtx{consumed: true}
	c := newFcitxClient(f)
	defer c.Close()

	press := func(when string) {
		t.Helper()
		if c.ProcessKey('a', 30, 0, 0) {
			t.Errorf("%s: press reported consumed", when)
		}
		c.ProcessKeyRelease('a', 30, 0, 0)
	}
	press("before FocusIn")
	c.FocusIn()
	c.FocusOut()
	press("after FocusOut")
	flushWrites(t, c)

	if f.calls != 0 {
		t.Errorf("engine saw %d presses, want 0", f.calls)
	}
	want := []string{
		fcitxContext + ".FocusIn",
		fcitxContext + ".Reset",
		fcitxContext + ".FocusOut",
	}
	if !reflect.DeepEqual(f.sent, want) {
		t.Errorf("sent = %v, want %v", f.sent, want)
	}
}

func TestFcitxMethodNames(t *testing.T) {
	f := &fakeCtx{}
	c := newFcitxClient(f)

	c.FocusIn()
	c.SetCursorLocation(1, 2, 3, 4)
	flushWrites(t, c)
	if want := []any{int32(1), int32(2), int32(3), int32(4)}; !reflect.DeepEqual(f.lastGo, want) {
		t.Errorf("caret args = %#v, want %#v", f.lastGo, want)
	}
	c.FocusOut()
	c.Close()

	want := []string{
		fcitxContext + ".FocusIn",
		fcitxContext + ".SetCursorRect",
		fcitxContext + ".Reset",
		fcitxContext + ".FocusOut",
		fcitxContext + ".DestroyIC",
	}
	if !reflect.DeepEqual(f.sent, want) {
		t.Errorf("sent = %v, want %v", f.sent, want)
	}
}

// Capabilities are a 64-bit set: preedit and formatted preedit.
func TestFcitxCapabilities(t *testing.T) {
	f := &fakeCtx{}
	if err := sendCapabilities(f, protoFcitx); err != nil {
		t.Fatal(err)
	}
	if got := f.callMethods[0]; got != fcitxContext+".SetCapability" {
		t.Errorf("method = %q", got)
	}
	if got, want := f.callArgs[0], []any{uint64(1<<1 | 1<<4)}; !reflect.DeepEqual(got, want) {
		t.Errorf("args = %#v, want %#v", got, want)
	}
}

// segments builds the a(si) value in the shape godbus decodes it to.
func segments(parts ...any) [][]any {
	out := [][]any{}
	for i := 0; i+1 < len(parts); i += 2 {
		out = append(out, []any{parts[i], int32(parts[i+1].(int))})
	}
	return out
}

func TestDecodeFcitxPreedit(t *testing.T) {
	const under, high = 1 << 3, 1<<3 | 1<<4
	tests := []struct {
		name           string
		body           []any
		text           string
		cursor, selLen int32
		ok             bool
	}{
		// Each Chinese character is 3 bytes, so byte 6 is rune 2.
		{"byte cursor", []any{segments("中文", under), int32(6)}, "中文", 2, 0, true},
		{"highlight", []any{segments("中", under, "文字", high, "a", under), int32(0)},
			"中文字a", 1, 2, true},
		{"adjacent highlights join", []any{segments("中", high, "文", high), int32(0)},
			"中文", 0, 2, true},
		{"empty list", []any{segments(), int32(0)}, "", 0, 0, true},
		{"no cursor", []any{segments("ab", under), int32(-1)}, "ab", 0, 0, true},
		{"past the end", []any{segments("ab", under), int32(99)}, "ab", 2, 0, true},
		{"inside a rune", []any{segments("中文", under), int32(4)}, "中文", 1, 0, true},
		{"generic slice", []any{[]any{[]any{"ni", int32(under)}}, int32(2)}, "ni", 2, 0, true},
		{"short body", []any{segments("a", under)}, "", 0, 0, false},
		{"not a list", []any{"a", int32(0)}, "", 0, 0, false},
		{"bad cursor", []any{segments("a", under), uint32(0)}, "", 0, 0, false},
		{"short segment", []any{[][]any{{"a"}}, int32(0)}, "", 0, 0, false},
		{"bad text", []any{[][]any{{1, int32(0)}}, int32(0)}, "", 0, 0, false},
		{"bad flags", []any{[][]any{{"a", "b"}}, int32(0)}, "", 0, 0, false},
		{"bad segment", []any{[]any{"a"}, int32(0)}, "", 0, 0, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			text, cursor, selLen, ok := decodeFcitxPreedit(tc.body)
			if text != tc.text || cursor != tc.cursor || selLen != tc.selLen || ok != tc.ok {
				t.Errorf("got (%q, %d, %d, %v), want (%q, %d, %d, %v)",
					text, cursor, selLen, ok, tc.text, tc.cursor, tc.selLen, tc.ok)
			}
		})
	}
}

// readFcitx runs the signal reader over sigs and returns what was queued. The
// reader exits when the channel closes, so the result is complete.
func readFcitx(c *Client, s *session, sigs ...*dbus.Signal) []Event {
	s.signals = make(chan *dbus.Signal, len(sigs))
	for _, sig := range sigs {
		s.signals <- sig
	}
	close(s.signals)
	c.start(s)
	c.wg.Wait()
	return c.Drain(nil)
}

func fcitxSignal(name string, body ...any) *dbus.Signal {
	return &dbus.Signal{Name: fcitxContext + "." + name, Body: body}
}

func TestFcitxSignals(t *testing.T) {
	c := &Client{}
	got := readFcitx(c, &session{ctx: &fakeCtx{}, proto: protoFcitx},
		fcitxSignal("UpdateFormattedPreedit", segments("ni", 8), int32(2)),
		fcitxSignal("CommitString", "你"),
		fcitxSignal("CommitString", ""),
		fcitxSignal("CommitString"),
		fcitxSignal("ForwardKey", uint32('a'), uint32(4), false),
		fcitxSignal("ForwardKey", uint32('a'), uint32(4), true),
		fcitxSignal("ForwardKey", uint32('a')),
	)
	// The reader exit loses the session, which adds no clear: the commit
	// already cleared the preedit.
	want := []Event{
		{Kind: KindPreedit, Text: "ni", Cursor: 2},
		{Kind: KindPreedit},
		{Kind: KindCommit, Text: "你"},
		{Kind: KindForwardKey, Keyval: 'a', State: 4},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("events = %+v\nwant %+v", got, want)
	}
}

// A lost or abandoned session's preedit is dropped; its commit is text the
// user typed and still goes out.
func TestFcitxStalePreeditDropped(t *testing.T) {
	for _, tc := range []string{"lost", "abandoned"} {
		t.Run(tc, func(t *testing.T) {
			c := &Client{}
			s := &session{ctx: &fakeCtx{}, proto: protoFcitx}
			if tc == "lost" {
				s.lost.Store(true)
			} else {
				c.abandoned = true
			}
			got := readFcitx(c, s,
				fcitxSignal("UpdateFormattedPreedit", segments("ni", 8), int32(2)),
				fcitxSignal("CommitString", "你"),
			)
			// An abandoned but live session also clears on commit, but
			// the cache is already empty, so only the clear event shows.
			for _, e := range got {
				if e.Kind == KindPreedit && e.Text != "" {
					t.Errorf("stale preedit queued: %+v", e)
				}
			}
			if last := got[len(got)-1]; last.Kind != KindCommit || last.Text != "你" {
				t.Errorf("events = %+v, want the commit", got)
			}
		})
	}
}

// newClassicClient is newFakeClient for a session that speaks fcitx 4's classic
// interface (#1661).
func newClassicClient(f *fakeCtx) *Client {
	c, _ := newFakeClient(f)
	c.sess.proto = protoFcitxClassic
	return c
}

// The classic interface takes the key type as an int32, not a bool.
func TestFcitxClassicKeyArgs(t *testing.T) {
	f := &fakeCtx{body: []any{int32(1)}}
	c := newClassicClient(f)
	defer c.Close()
	c.FocusIn()

	if !c.ProcessKey('a', 30, 1, 5000) {
		t.Error("consumed press reported unconsumed")
	}
	want := []any{uint32('a'), uint32(38), uint32(1), int32(0), uint32(5000)}
	if got := f.callMethods[0]; got != fcitxClassicContext+".ProcessKeyEvent" {
		t.Errorf("method = %q", got)
	}
	if got := f.callArgs[0]; !reflect.DeepEqual(got, want) {
		t.Errorf("press args = %#v, want %#v", got, want)
	}

	c.ProcessKeyRelease('a', 30, 1, 5600)
	flushWrites(t, c)
	want = []any{uint32('a'), uint32(38), uint32(1), int32(1), uint32(5600)}
	if !reflect.DeepEqual(f.lastGo, want) {
		t.Errorf("release args = %#v, want %#v", f.lastGo, want)
	}
}

// The classic reply is an int32. A reply of another shape means "not consumed"
// and is no reason to back off.
func TestFcitxClassicReply(t *testing.T) {
	for _, tc := range []struct {
		name string
		body []any
		want bool
	}{
		{"passed on", []any{int32(0)}, false},
		{"consumed", []any{int32(1)}, true},
		{"malformed", []any{"yes"}, false},
		{"empty", []any{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := newClassicClient(&fakeCtx{body: tc.body})
			defer c.Close()
			c.FocusIn()
			for range failLimit + 1 {
				if got := c.ProcessKey('a', 30, 0, 0); got != tc.want {
					t.Errorf("ProcessKey = %v, want %v", got, tc.want)
				}
			}
			if c.failures != 0 || c.backingOff() {
				t.Errorf("failures = %d, backing off = %v", c.failures, c.backingOff())
			}
		})
	}
}

func TestFcitxClassicNoKeysWithoutFocus(t *testing.T) {
	f := &fakeCtx{body: []any{int32(1)}}
	c := newClassicClient(f)
	defer c.Close()

	if c.ProcessKey('a', 30, 0, 0) {
		t.Error("press reported consumed")
	}
	c.ProcessKeyRelease('a', 30, 0, 0)
	if f.calls != 0 || len(f.sent) != 0 {
		t.Errorf("engine saw %d calls, sent %v", f.calls, f.sent)
	}
}

func TestFcitxClassicMethodNames(t *testing.T) {
	f := &fakeCtx{}
	c := newClassicClient(f)

	c.FocusIn()
	c.SetCursorLocation(1, 2, 3, 4)
	c.FocusOut()
	c.Close()

	want := []string{
		fcitxClassicContext + ".FocusIn",
		fcitxClassicContext + ".SetCursorRect",
		fcitxClassicContext + ".Reset",
		fcitxClassicContext + ".FocusOut",
		fcitxClassicContext + ".DestroyIC",
	}
	if !reflect.DeepEqual(f.sent, want) {
		t.Errorf("sent = %v, want %v", f.sent, want)
	}
}

func TestFcitxClassicCapabilities(t *testing.T) {
	f := &fakeCtx{}
	if err := sendCapabilities(f, protoFcitxClassic); err != nil {
		t.Fatal(err)
	}
	if got := f.callMethods[0]; got != fcitxClassicContext+".SetCapacity" {
		t.Errorf("method = %q", got)
	}
	if got, want := f.callArgs[0], []any{uint32(1<<1 | 1<<4)}; !reflect.DeepEqual(got, want) {
		t.Errorf("args = %#v, want %#v", got, want)
	}
}

func classicSignal(name string, body ...any) *dbus.Signal {
	return &dbus.Signal{Name: fcitxClassicContext + "." + name, Body: body}
}

func TestFcitxClassicSignals(t *testing.T) {
	c := &Client{}
	got := readFcitx(c, &session{ctx: &fakeCtx{}, proto: protoFcitxClassic},
		classicSignal("UpdateFormattedPreedit", segments("ni", 8), int32(2)),
		classicSignal("CommitString", "你"),
		classicSignal("ForwardKey", uint32('a'), uint32(4), int32(0)),
		classicSignal("ForwardKey", uint32('a'), uint32(4), int32(1)),
		classicSignal("ForwardKey", uint32('a'), uint32(4), "press"),
	)
	want := []Event{
		{Kind: KindPreedit, Text: "ni", Cursor: 2},
		{Kind: KindPreedit},
		{Kind: KindCommit, Text: "你"},
		{Kind: KindForwardKey, Keyval: 'a', State: 4},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("events = %+v\nwant %+v", got, want)
	}
}

func TestFcitxClassicStalePreeditDropped(t *testing.T) {
	c := &Client{}
	s := &session{ctx: &fakeCtx{}, proto: protoFcitxClassic}
	s.lost.Store(true)
	got := readFcitx(c, s,
		classicSignal("UpdateFormattedPreedit", segments("ni", 8), int32(2)))
	if len(got) != 0 {
		t.Errorf("stale preedit queued: %+v", got)
	}
}
