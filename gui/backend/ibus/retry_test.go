//go:build linux

package ibus

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// fakeCtx stands in for the input-context object. It embeds the
// interface so only the two methods the client calls need bodies; any
// other method would panic on the nil embed, which flags a new call the
// tests do not model.
type fakeCtx struct {
	dbus.BusObject

	// errs is consumed one per CallWithContext; past its end calls
	// succeed with body when set, else with consumed.
	errs     []error
	always   error // returned once errs is used up; nil means succeed
	consumed bool
	body     []any // optional Body override for successful calls
	calls    int   // CallWithContext count

	// What each CallWithContext received: the method, its args, and its
	// context's Err at call time (nil while the deadline is live).
	callMethods []string
	callArgs    [][]any
	callCtxErrs []error

	sent   []string // Go method names, in order
	flags  []dbus.Flags
	goErr  error // returned on every send
	ctxs   []context.Context
	lastGo []any // args of the last Go call
}

func (f *fakeCtx) CallWithContext(ctx context.Context, method string, _ dbus.Flags, args ...any) *dbus.Call {
	f.calls++
	f.callMethods = append(f.callMethods, method)
	f.callArgs = append(f.callArgs, args)
	f.callCtxErrs = append(f.callCtxErrs, ctx.Err())
	if len(f.errs) > 0 {
		err := f.errs[0]
		f.errs = f.errs[1:]
		if err != nil {
			return &dbus.Call{Err: err}
		}
	}
	if f.body != nil {
		return &dbus.Call{Body: f.body}
	}
	if f.always != nil {
		return &dbus.Call{Err: f.always}
	}
	return &dbus.Call{Body: []any{f.consumed}}
}

// GoWithContext models godbus's send: a send error finishes the call
// before it returns, so it is already in done; a successful send
// finishes later (never, here). The context must be cancelled by the
// caller once it stops caring, which is recorded.
func (f *fakeCtx) GoWithContext(ctx context.Context, method string, flags dbus.Flags, done chan *dbus.Call, args ...any) *dbus.Call {
	f.sent = append(f.sent, method)
	f.flags = append(f.flags, flags)
	f.lastGo = args
	f.ctxs = append(f.ctxs, ctx)
	call := &dbus.Call{Err: f.goErr, Done: done}
	if f.goErr != nil {
		done <- call
	}
	return call
}

// newFakeClient builds a client on a fake context with a clock the test
// steps by hand.
func newFakeClient(f *fakeCtx) (*Client, *time.Time) {
	now := time.Unix(1000, 0)
	return &Client{sess: &session{ctx: f}, now: func() time.Time { return now }}, &now
}

// The #1556 regression: one slow ProcessKeyEvent latched the client off
// for the window's life. A timeout must leave it live, the next press
// must reach the engine, and a commit the engine sends late must still
// be queued.
func TestTimeoutDoesNotLatch(t *testing.T) {
	f := &fakeCtx{errs: []error{context.DeadlineExceeded}, consumed: true}
	c, _ := newFakeClient(f)

	if c.ProcessKey('a', 30, 0, 0) {
		t.Error("timed-out press with no preedit reported consumed")
	}
	if c.lost() {
		t.Fatal("a timeout latched the client off")
	}
	if !c.ProcessKey('b', 48, 0, 0) {
		t.Error("press after a timeout did not reach the engine")
	}
	if f.calls != 2 {
		t.Errorf("engine saw %d presses, want 2", f.calls)
	}

	c.push(Event{Kind: KindCommit, Text: "你好"})
	if evs := c.Drain(nil); len(evs) != 1 || evs[0].Text != "你好" {
		t.Errorf("late commit after a timeout was dropped: %+v", evs)
	}
}

// A press that timed out with no composition is typed by the caller, so
// the engine is reset after it: a composition the late press would start
// must not repeat the letter. With a composition live the engine keeps
// the key and is not reset.
func TestTimeoutWithoutPreeditResetsEngine(t *testing.T) {
	d := context.DeadlineExceeded
	f := &fakeCtx{errs: []error{d, d}}
	c, _ := newFakeClient(f)

	c.ProcessKey('n', 49, 0, 0)
	flushWrites(t, c)
	if len(f.sent) != 1 || f.sent[0] != ifaceContext+".Reset" {
		t.Fatalf("no Reset after a timed-out raw key: %v", f.sent)
	}

	c.setPreedit("n", 1, 0)
	c.Drain(nil)
	c.ProcessKey('i', 23, 0, 0)
	if len(f.sent) != 1 {
		t.Errorf("engine reset mid-composition: %v", f.sent)
	}
}

// An error reply is a refused call, not a lost transport.
func TestErrorReplyDoesNotLatch(t *testing.T) {
	f := &fakeCtx{errs: []error{dbus.Error{Name: "org.freedesktop.DBus.Error.Failed"}}}
	c, _ := newFakeClient(f)
	c.ProcessKey('a', 30, 0, 0)
	if c.lost() {
		t.Fatal("an error reply latched the client off")
	}
}

// A closed connection cannot recover, so it loses the session. With no
// dial hook (a literal Client) nothing redials; reconnect_test.go covers
// the redial.
func TestClosedTransportLatches(t *testing.T) {
	f := &fakeCtx{errs: []error{dbus.ErrClosed}}
	c, _ := newFakeClient(f)
	c.ProcessKey('a', 30, 0, 0)
	if !c.lost() {
		t.Fatal("ErrClosed did not latch the client off")
	}
	if c.ProcessKey('a', 30, 0, 0) || f.calls != 1 {
		t.Errorf("latched client still called the engine: %d calls", f.calls)
	}
}

// While a composition is live the engine owns the keys: a timed-out
// press must not also be typed as a raw letter into the preedit.
func TestTimeoutWhileComposingReportsConsumed(t *testing.T) {
	f := &fakeCtx{errs: []error{context.DeadlineExceeded}}
	c, _ := newFakeClient(f)
	c.setPreedit("ni", 2, 0)
	c.Drain(nil)

	if !c.ProcessKey('h', 35, 0, 0) {
		t.Error("timed-out press during a composition was handed back to the caller")
	}
}

// A daemon that keeps timing out costs at most failLimit stalled keys,
// then presses skip it until the backoff passes.
func TestRepeatedTimeoutsBackOffThenRetry(t *testing.T) {
	errs := make([]error, failLimit)
	for i := range errs {
		errs[i] = context.DeadlineExceeded
	}
	f := &fakeCtx{errs: errs, consumed: true}
	c, now := newFakeClient(f)

	for range failLimit {
		c.ProcessKey('a', 30, 0, 0)
	}
	if c.ProcessKey('a', 30, 0, 0) {
		t.Error("press during backoff reported consumed")
	}
	if f.calls != failLimit {
		t.Fatalf("engine called %d times, want %d (backoff skipped)", f.calls, failLimit)
	}

	*now = now.Add(failBackoff)
	if !c.ProcessKey('a', 30, 0, 0) {
		t.Error("press after the backoff did not reach the engine")
	}
	if c.lost() {
		t.Error("backoff latched the client off")
	}
	if c.failures != 0 || c.backoffs != 0 {
		t.Errorf("success left failures=%d backoffs=%d, want 0", c.failures, c.backoffs)
	}
}

// The press that starts a backoff is typed by the caller like the
// failures before it, so it resets the engine too: a late composition
// from it would repeat the letter.
func TestBackoffResetsWithoutPreedit(t *testing.T) {
	f := &fakeCtx{always: context.DeadlineExceeded}
	c, _ := newFakeClient(f)
	for range failLimit {
		c.ProcessKey('a', 30, 0, 0)
	}
	flushWrites(t, c)
	if c.retryAt.IsZero() || len(f.sent) != failLimit {
		t.Fatalf("sent %v, want a backoff and one Reset per failed press", f.sent)
	}
	for i, m := range f.sent {
		if m != ifaceContext+".Reset" {
			t.Errorf("sent[%d] = %s, want Reset", i, m)
		}
	}
	if evs := c.Drain(nil); len(evs) != 0 {
		t.Errorf("no composition, yet events were queued: %+v", evs)
	}
}

// A daemon that stays hung costs failLimit stalls, then one probe per
// backoff, and the backoff doubles: it never stalls every key again.
func TestHungDaemonBackoffGrows(t *testing.T) {
	f := &fakeCtx{always: context.DeadlineExceeded}
	c, now := newFakeClient(f)
	for range failLimit {
		c.ProcessKey('a', 30, 0, 0)
	}
	if f.calls != failLimit {
		t.Fatalf("engine called %d times before the first backoff, want %d", f.calls, failLimit)
	}

	wait := failBackoff
	for cycle := range 4 {
		before := f.calls
		// Just short of the backoff: the press must not reach the engine.
		*now = now.Add(wait - time.Millisecond)
		c.ProcessKey('a', 30, 0, 0)
		if f.calls != before {
			t.Fatalf("cycle %d: press inside the %v backoff reached the engine", cycle, wait)
		}
		// At the end of it: one probe, which fails and backs off again.
		*now = now.Add(time.Millisecond)
		c.ProcessKey('a', 30, 0, 0)
		c.ProcessKey('a', 30, 0, 0)
		if f.calls != before+1 {
			t.Fatalf("cycle %d: %d calls after the backoff, want 1 probe", cycle, f.calls-before)
		}
		wait *= 2
	}
	if c.lost() {
		t.Error("a hung daemon latched the client off")
	}
}

func TestBackoffForDoublesToCap(t *testing.T) {
	for _, tc := range []struct {
		n    int
		want time.Duration
	}{
		{0, time.Second},
		{1, 2 * time.Second},
		{4, 16 * time.Second},
		{5, maxBackoff},
		{100, maxBackoff},
	} {
		if got := backoffFor(tc.n); got != tc.want {
			t.Errorf("backoffFor(%d) = %v, want %v", tc.n, got, tc.want)
		}
	}
}

// Starting a backoff with a composition live abandons it: keys bypass
// the engine during the backoff, so the preedit must be cleared and the
// engine reset rather than left on screen for raw letters to land in.
func TestBackoffDropsLiveComposition(t *testing.T) {
	errs := make([]error, failLimit)
	for i := range errs {
		errs[i] = context.DeadlineExceeded
	}
	f := &fakeCtx{errs: errs}
	c, _ := newFakeClient(f)
	c.setPreedit("nihao", 5, 0)
	c.Drain(nil)

	for i := range failLimit - 1 {
		if !c.ProcessKey('a', 30, 0, 0) {
			t.Fatalf("press %d before the backoff not kept by the composition", i)
		}
	}
	if c.ProcessKey('a', 30, 0, 0) {
		t.Error("press that started the backoff reported consumed")
	}
	evs := c.Drain(nil)
	if len(evs) != 1 || evs[0].Kind != KindPreedit || evs[0].Text != "" {
		t.Errorf("no preedit clear queued: %+v", evs)
	}
	flushWrites(t, c)
	if len(f.sent) != 1 || f.sent[0] != ifaceContext+".Reset" {
		t.Errorf("engine not reset: %v", f.sent)
	}
	if c.ProcessKey('a', 30, 0, 0) {
		t.Error("press during the backoff reported consumed")
	}
}

// A success between failures resets the count: only consecutive
// failures back off.
func TestSuccessResetsFailureCount(t *testing.T) {
	d := context.DeadlineExceeded
	f := &fakeCtx{errs: []error{d, d, nil, d, d}}
	c, _ := newFakeClient(f)
	for range 6 {
		c.ProcessKey('a', 30, 0, 0)
	}
	if f.calls != 6 {
		t.Errorf("engine called %d times, want 6 (no backoff)", f.calls)
	}
}

// FocusIn is the user asking for the input method, so it ends a backoff.
func TestFocusInEndsBackoff(t *testing.T) {
	errs := make([]error, failLimit)
	for i := range errs {
		errs[i] = context.DeadlineExceeded
	}
	f := &fakeCtx{errs: errs, consumed: true}
	c, _ := newFakeClient(f)
	for range failLimit {
		c.ProcessKey('a', 30, 0, 0)
	}
	c.FocusIn()
	if !c.ProcessKey('a', 30, 0, 0) {
		t.Error("press after FocusIn did not reach the engine")
	}
}

// Releases, caret moves and focus changes never wait for a reply, and a
// failed send that is not a lost transport does not latch.
//
// Each still asks for a reply: godbus frees a call's serial only when its
// reply arrives, so a FlagNoReplyExpected send would leak one entry in the
// connection's serial table per key release for the connection's life.
func TestFireAndForgetCalls(t *testing.T) {
	f := &fakeCtx{goErr: context.DeadlineExceeded}
	c, _ := newFakeClient(f)

	c.ProcessKeyRelease('a', 30, 0, 0)
	c.SetCursorLocation(1, 2, 3, 4)
	c.FocusIn()
	c.FocusOut()
	flushWrites(t, c)

	want := []string{
		ifaceContext + ".ProcessKeyEvent",
		ifaceContext + ".SetCursorLocation",
		ifaceContext + ".FocusIn",
		ifaceContext + ".Reset",
		ifaceContext + ".FocusOut",
	}
	if len(f.sent) != len(want) {
		t.Fatalf("sent %v, want %v", f.sent, want)
	}
	for i := range want {
		if f.sent[i] != want[i] {
			t.Errorf("sent[%d] = %s, want %s", i, f.sent[i], want[i])
		}
		if f.flags[i]&dbus.FlagNoReplyExpected != 0 {
			t.Errorf("%s sent with no reply expected; its serial would leak", f.sent[i])
		}
		if f.ctxs[i].Err() == nil {
			t.Errorf("%s: context left live; godbus keeps watching the call", f.sent[i])
		}
	}
	if f.calls != 0 {
		t.Errorf("a fire-and-forget call blocked on a reply (%d calls)", f.calls)
	}
	if c.lost() {
		t.Error("a non-fatal send error latched the client off")
	}

	f.goErr = dbus.ErrClosed
	c.SetCursorLocation(1, 2, 3, 4)
	flushWrites(t, c)
	if !c.lost() {
		t.Error("ErrClosed on a send did not latch the client off")
	}
}

// The release mask must survive the switch to a reply-less send.
func TestReleaseCarriesReleaseMask(t *testing.T) {
	f := &fakeCtx{}
	c, _ := newFakeClient(f)
	c.ProcessKeyRelease('a', 30, 4, 0)
	flushWrites(t, c)
	if len(f.lastGo) != 3 || f.lastGo[2] != uint32(4|releaseMask) {
		t.Errorf("release args = %v, want state with releaseMask", f.lastGo)
	}
}

// Close must send Destroy: the latch used to come first and turned it
// into a no-op. Nothing may be sent after the latch.
func TestCloseSendsDestroy(t *testing.T) {
	f := &fakeCtx{}
	c, _ := newFakeClient(f)
	c.Close()
	if len(f.sent) != 1 || f.sent[0] != ifaceContext+".Destroy" {
		t.Fatalf("Close sent %v, want only Destroy", f.sent)
	}
	c.FocusIn()
	if len(f.sent) != 1 {
		t.Errorf("closed client still sent %v", f.sent[1:])
	}
}

// For the race detector: a timed-out press reads the preedit on the main
// thread while the signal goroutine writes it.
func TestTimeoutPreeditReadRace(t *testing.T) {
	errs := make([]error, 200)
	for i := range errs {
		errs[i] = context.DeadlineExceeded
	}
	f := &fakeCtx{errs: errs}
	c, now := newFakeClient(f)

	var wg sync.WaitGroup
	wg.Go(func() {
		for range 200 {
			c.setPreedit("x", 1, 0)
			c.setPreedit("", 0, 0)
		}
	})
	for range 200 {
		*now = now.Add(failBackoff) // keep every press past any backoff
		c.ProcessKey('a', 30, 0, 0)
	}
	wg.Wait()
	c.Drain(nil)
}

// A zero-value client with no context must stay inert, never panic:
// hardening for call sites that build a Client as a literal.
func TestZeroValueClientIsInert(t *testing.T) {
	c := &Client{}
	if c.ProcessKey('a', 30, 0, 0) {
		t.Error("zero-value client consumed a key")
	}
	c.ProcessKeyRelease('a', 30, 0, 0)
	c.FocusIn()
	c.FocusOut()
	c.SetCursorLocation(1, 2, 3, 4)
	c.Close() // must not panic with no connection
	if c.ProcessKey('a', 30, 0, 0) {
		t.Error("closed zero-value client consumed a key")
	}
	if got := c.Drain(nil); len(got) != 0 {
		t.Errorf("zero-value client drained %v", got)
	}
}

// Both error-reply shapes and cancellation are refused calls, not a
// lost transport.
func TestErrorReplyPointerAndCanceledDoNotLatch(t *testing.T) {
	errs := []error{
		&dbus.Error{Name: "org.freedesktop.DBus.Error.Failed"},
		context.Canceled,
	}
	f := &fakeCtx{errs: errs, consumed: true}
	c, _ := newFakeClient(f)
	for i := range 2 {
		c.ProcessKey('a', 30, 0, 0)
		if c.lost() {
			t.Fatalf("press %d latched the client off", i)
		}
	}
	if f.calls != 2 {
		t.Errorf("engine saw %d presses, want 2", f.calls)
	}
}

// A malformed reply went through, so it resets the failure count like a
// success: two timeouts, one malformed reply, then two more timeouts
// must all reach the engine with no backoff.
func TestMalformedReplyResetsFailureCount(t *testing.T) {
	d := context.DeadlineExceeded
	f := &fakeCtx{errs: []error{d, d}, consumed: true}
	c, _ := newFakeClient(f)
	for range 2 {
		c.ProcessKey('a', 30, 0, 0)
	}
	f.body = []any{"not-a-bool"}
	if c.ProcessKey('a', 30, 0, 0) {
		t.Error("malformed reply reported consumed")
	}
	if c.lost() {
		t.Fatal("a malformed reply latched the client off")
	}
	f.body = nil
	f.errs = []error{d, d}
	for range 2 {
		c.ProcessKey('a', 30, 0, 0)
	}
	if f.calls != 5 {
		t.Errorf("engine saw %d presses, want 5 (no backoff)", f.calls)
	}
	if !c.retryAt.IsZero() {
		t.Error("malformed reply left a backoff pending")
	}
}

// While backing off, the daemon may have stopped reading its socket, and
// godbus writes synchronously: every send would fill the buffer until one
// blocks the main thread. Only Reset, FocusOut and Destroy may go out.
func TestBackoffSendsOnlyRareStateCalls(t *testing.T) {
	f := &fakeCtx{always: context.DeadlineExceeded}
	c, now := newFakeClient(f)
	for range failLimit {
		c.ProcessKey('a', 30, 0, 0)
	}
	flushWrites(t, c)
	f.sent = nil

	c.ProcessKeyRelease('a', 30, 0, 0)
	c.SetCursorLocation(1, 2, 3, 4)
	c.FocusOut()
	flushWrites(t, c)
	// FocusOut passes: the X11 backend offers every key to the engine and
	// relies on its focus state, so a lost FocusOut would let the engine
	// consume keys meant for a non-text widget after the backoff.
	want := []string{ifaceContext + ".Reset", ifaceContext + ".FocusOut"}
	if len(f.sent) != len(want) || f.sent[0] != want[0] || f.sent[1] != want[1] {
		t.Fatalf("sent %v during backoff, want %v", f.sent, want)
	}

	// Once the backoff has passed, sends flow again.
	*now = now.Add(failBackoff)
	f.sent = nil
	c.SetCursorLocation(1, 2, 3, 4)
	flushWrites(t, c)
	if len(f.sent) != 1 {
		t.Errorf("caret move after the backoff not sent: %v", f.sent)
	}
}

// A late preedit update for the composition a backoff dropped must not
// redraw it. Updates flow again once the engine is offered a key.
func TestAbandonedCompositionIgnoresLateUpdates(t *testing.T) {
	f := &fakeCtx{always: context.DeadlineExceeded}
	c, now := newFakeClient(f)
	c.sess.signals = make(chan *dbus.Signal, 8)
	c.start(c.sess)

	c.setPreedit("nihao", 5, 0)
	for range failLimit {
		c.ProcessKey('a', 30, 0, 0)
	}
	c.Drain(nil)

	late := func() {
		c.sess.signals <- &dbus.Signal{
			Name: ifaceContext + ".UpdatePreeditText",
			Body: []any{dbus.MakeVariant(ibusText("nihao")), uint32(5), true},
		}
		c.sess.signals <- &dbus.Signal{Name: ifaceContext + ".ShowPreeditText"}
		c.sess.signals <- &dbus.Signal{
			Name: ifaceContext + ".CommitText",
			Body: []any{dbus.MakeVariant(ibusText("好"))},
		}
	}
	late()
	evs := waitEvents(t, c, 2) // the commit, and the clear it carries
	time.Sleep(20 * time.Millisecond)
	evs = c.Drain(evs) // anything the gate let through
	for _, e := range evs {
		if e.Kind == KindPreedit && e.Text != "" {
			t.Fatalf("abandoned composition redrawn: %+v", evs)
		}
	}
	if evs[len(evs)-1].Kind != KindCommit {
		t.Errorf("commit during the backoff dropped: %+v", evs)
	}

	// The probe press after the backoff accepts updates again.
	f.always = nil
	*now = now.Add(failBackoff)
	c.ProcessKey('a', 30, 0, 0)
	c.mu.Lock()
	stillAbandoned := c.abandoned
	c.mu.Unlock()
	if stillAbandoned {
		t.Error("probe press left preedit updates ignored")
	}
	close(c.sess.signals)
	c.wg.Wait()
}

// The X11 caller sends a caret rect only when it changes, so one dropped
// during a backoff must go out when the backoff ends.
func TestCaretRectHeldThroughBackoff(t *testing.T) {
	f := &fakeCtx{always: context.DeadlineExceeded}
	c, now := newFakeClient(f)
	for range failLimit {
		c.ProcessKey('a', 30, 0, 0)
	}
	flushWrites(t, c)
	f.sent = nil
	c.SetCursorLocation(1, 2, 3, 4)
	c.SetCursorLocation(5, 6, 7, 8)
	if len(f.sent) != 0 {
		t.Fatalf("caret rect sent during the backoff: %v", f.sent)
	}

	f.always = nil
	*now = now.Add(failBackoff)
	c.ProcessKey('a', 30, 0, 0)
	flushWrites(t, c)
	if len(f.sent) != 1 || f.sent[0] != ifaceContext+".SetCursorLocation" {
		t.Fatalf("held rect not sent when the backoff ended: %v", f.sent)
	}
	if got := f.lastGo; len(got) != 4 || got[0] != int32(5) || got[3] != int32(8) {
		t.Errorf("sent rect %v, want the latest (5 6 7 8)", got)
	}
	c.ProcessKey('a', 30, 0, 0)
	if len(f.sent) != 1 {
		t.Errorf("held rect sent twice: %v", f.sent)
	}
}

// A rect sent after the backoff expired, but before the probe press,
// supersedes the held one: the probe must not send the older rect after it.
func TestCaretRectAfterExpiryBeatsHeldRect(t *testing.T) {
	f := &fakeCtx{always: context.DeadlineExceeded}
	c, now := newFakeClient(f)
	for range failLimit {
		c.ProcessKey('a', 30, 0, 0)
	}
	c.SetCursorLocation(1, 2, 3, 4) // held
	f.always = nil
	*now = now.Add(failBackoff) // expired; retryAt still set until a press
	flushWrites(t, c)
	f.sent, f.lastGo = nil, nil
	c.SetCursorLocation(5, 6, 7, 8)
	c.ProcessKey('a', 30, 0, 0)
	flushWrites(t, c)

	if len(f.sent) != 1 || f.sent[0] != ifaceContext+".SetCursorLocation" {
		t.Fatalf("sent %v, want the new rect once", f.sent)
	}
	if got := f.lastGo; len(got) != 4 || got[0] != int32(5) {
		t.Errorf("last rect sent %v, want (5 6 7 8)", got)
	}
}

// waitEvents drains until n events have arrived from readSignals.
func waitEvents(t *testing.T, c *Client, n int) []Event {
	t.Helper()
	var evs []Event
	deadline := time.Now().Add(2 * time.Second)
	for len(evs) < n {
		if time.Now().After(deadline) {
			t.Fatalf("got %d events, want %d: %+v", len(evs), n, evs)
		}
		evs = c.Drain(evs)
		time.Sleep(time.Millisecond)
	}
	return evs
}

// An engine preedit update already past the abandoned check when a
// backoff starts must not land after the backoff's clear: the check, the
// write and the queueing are one step under mu, so abandon waits for the
// update to finish and its clear comes last.
func TestAbandonWaitsForInFlightPreedit(t *testing.T) {
	c := &Client{}
	c.setPreedit("ni", 2, 0)

	checked := make(chan struct{})
	abandoned := make(chan struct{})
	c.afterPreeditCheck = func() {
		close(checked)
		// Give a concurrent abandon every chance to run inside the window;
		// with the shared lock it cannot, and waits instead.
		select {
		case <-abandoned:
		case <-time.After(50 * time.Millisecond):
		}
	}
	go func() {
		<-checked
		c.abandon()
		close(abandoned)
	}()
	c.enginePreedit("nihao", 5, 0)
	<-abandoned

	var last *Event
	evs := c.Drain(nil)
	for j := range evs {
		if evs[j].Kind == KindPreedit {
			last = &evs[j]
		}
	}
	if last == nil || last.Text != "" {
		t.Fatalf("composition redrawn after the backoff cleared it: %+v", evs)
	}
}

// A backoff's preedit clear must reach the caller even when a stalled
// loop has filled the queue: pushLocked drops an incoming preedit at the
// limit, so abandon drops the queued preedits the clear supersedes first.
// Commits survive.
func TestAbandonClearSurvivesFullQueue(t *testing.T) {
	c := &Client{}
	c.setPreedit("ni", 2, 0)
	c.Drain(nil)
	for i := range queueLimit {
		if i%2 == 0 {
			c.push(Event{Kind: KindCommit, Text: "c"})
		} else {
			c.push(Event{Kind: KindPreedit, Text: "nihao"})
		}
	}

	c.abandon()

	evs := c.Drain(nil)
	commits := 0
	for _, e := range evs {
		if e.Kind == KindCommit {
			commits++
		}
	}
	if commits != queueLimit/2 {
		t.Errorf("abandon lost commits: %d kept, want %d", commits, queueLimit/2)
	}
	last := evs[len(evs)-1]
	if last.Kind != KindPreedit || last.Text != "" {
		t.Fatalf("clear not delivered at the end of a full queue; last = %+v", last)
	}
	for _, e := range evs[:len(evs)-1] {
		if e.Kind == KindPreedit {
			t.Errorf("superseded preedit %q left queued before the clear", e.Text)
			break
		}
	}
}
