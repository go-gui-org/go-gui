//go:build linux

package ibus

import (
	"context"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// Reconnect after a lost transport (#1560). The dial hook stands in for
// connect + CreateInputContext: each test hands out fake sessions and
// counts how often a redial was attempted.

// fakeDialer returns the sessions in order, one per dial; past the end
// it fails. It runs on the redial goroutine, so the count is atomic.
type fakeDialer struct {
	sessions []*session
	n        atomic.Int32
}

func (d *fakeDialer) dial() (*session, error) {
	i := int(d.n.Add(1)) - 1
	if i < len(d.sessions) && d.sessions[i] != nil {
		return d.sessions[i], nil
	}
	return nil, errNoInputMethod
}

// waitDial blocks until the redial goroutine has parked its result, so
// the next main-thread entry point is certain to see it. It returns at
// once when no redial is in flight: an earlier entry point may already
// have adopted it. The test goroutine is the client's main thread, so
// reading dialing here is safe.
func waitDial(t *testing.T, c *Client) {
	t.Helper()
	// A real dial may use a setupTimeout per step, so wait as long as the
	// client itself does.
	deadline := time.Now().Add(dialTimeout)
	for time.Now().Before(deadline) {
		if !c.dialing {
			return
		}
		c.pendMu.Lock()
		done := c.dialDone
		c.pendMu.Unlock()
		if done {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("redial never finished")
}

// loseTransport makes the client's next send fail as a closed connection
// would, and sends one so the loss is seen.
func loseTransport(t *testing.T, c *Client, f *fakeCtx) {
	t.Helper()
	// Drain first: an earlier send still with the writer would read goErr
	// concurrently with the write below.
	flushWrites(t, c)
	f.goErr = dbus.ErrClosed
	c.ProcessKeyRelease('x', 53, 0, 0)
	flushWrites(t, c)
	if !c.lost() {
		t.Fatal("ErrClosed did not mark the session lost")
	}
}

// The issue's scenario: the daemon restarts, the next FocusIn redials,
// and keys reach the new engine once it is adopted.
func TestFocusInReconnectsAfterLoss(t *testing.T) {
	old := &fakeCtx{}
	c, _ := newFakeClient(old)
	fresh := &fakeCtx{consumed: true}
	d := &fakeDialer{sessions: []*session{{ctx: fresh}}}
	c.dial = d.dial

	loseTransport(t, c, old)
	if c.ProcessKey('a', 30, 0, 0) {
		t.Error("lost client consumed a key")
	}
	c.FocusIn()
	waitDial(t, c)
	if !c.ProcessKey('a', 30, 0, 0) {
		t.Error("key did not reach the engine after the reconnect")
	}
	if fresh.calls != 1 {
		t.Errorf("new engine saw %d presses, want 1", fresh.calls)
	}
	if got := d.n.Load(); got != 1 {
		t.Errorf("dialed %d times, want 1", got)
	}
}

// Focus and the caret rect are context state the new daemon has never
// seen: adopting replays both, in that order.
func TestReconnectReplaysFocusAndCaret(t *testing.T) {
	old := &fakeCtx{}
	c, _ := newFakeClient(old)
	fresh := &fakeCtx{}
	d := &fakeDialer{sessions: []*session{{ctx: fresh}}}
	c.dial = d.dial

	c.FocusIn()
	c.SetCursorLocation(10, 20, 2, 18)
	loseTransport(t, c, old)
	c.SetCursorLocation(11, 21, 2, 18) // moved while disconnected
	c.ProcessKey('a', 30, 0, 0)        // a press redials too
	waitDial(t, c)
	c.Drain(nil) // adopts
	flushWrites(t, c)

	want := []string{ifaceContext + ".FocusIn", ifaceContext + ".SetCursorLocation"}
	if len(fresh.sent) != len(want) {
		t.Fatalf("replayed %v, want %v", fresh.sent, want)
	}
	for i := range want {
		if fresh.sent[i] != want[i] {
			t.Errorf("replay[%d] = %s, want %s", i, fresh.sent[i], want[i])
		}
	}
	if r := fresh.lastGo; len(r) != 4 || r[0] != int32(11) || r[1] != int32(21) {
		t.Errorf("replayed rect %v, want the latest (11, 21, 2, 18)", r)
	}
}

// With no field focused there is nothing to replay: the new context
// must not be told it has focus.
func TestReconnectUnfocusedReplaysNothing(t *testing.T) {
	old := &fakeCtx{}
	c, _ := newFakeClient(old)
	fresh := &fakeCtx{}
	c.dial = (&fakeDialer{sessions: []*session{{ctx: fresh}}}).dial

	c.FocusIn()
	c.SetCursorLocation(1, 2, 3, 4)
	c.FocusOut()
	loseTransport(t, c, old)
	c.ProcessKey('a', 30, 0, 0)
	waitDial(t, c)
	c.Drain(nil)
	if len(fresh.sent) != 0 {
		t.Errorf("unfocused reconnect sent %v", fresh.sent)
	}
}

// A daemon that stays down costs one dial per backoff, never one per
// focus change, and the backoff doubles up to maxBackoff.
func TestRedialIsRateLimited(t *testing.T) {
	old := &fakeCtx{}
	c, now := newFakeClient(old)
	d := &fakeDialer{} // every dial fails
	c.dial = d.dial
	loseTransport(t, c, old)

	dials := func() int32 { return d.n.Load() }
	// focus moves focus into a field and lets any redial it started
	// finish and be read back, so the dial count is settled when checked.
	// Drain is the entry point that reads the result back.
	focus := func() {
		c.FocusIn()
		waitDial(t, c)
		c.Drain(nil)
	}
	focus()
	for range 5 {
		focus() // still inside the first backoff
		c.ProcessKey('a', 30, 0, 0)
		waitDial(t, c)
		c.Drain(nil)
	}
	if dials() != 1 {
		t.Fatalf("dialed %d times inside one backoff, want 1", dials())
	}

	want := int32(1)
	for n := range 8 {
		*now = now.Add(backoffFor(n))
		focus()
		want++
		if dials() != want {
			t.Fatalf("after backoff %d: dialed %d times, want %d", n, dials(), want)
		}
		// Just short of the next backoff, no dial.
		short := backoffFor(n+1) - time.Millisecond
		*now = now.Add(short)
		focus()
		if dials() != want {
			t.Fatalf("dialed before backoff %d ended", n+1)
		}
		*now = now.Add(-short)
	}
	if backoffFor(8) != maxBackoff {
		t.Errorf("backoff not capped: %v", backoffFor(8))
	}
}

// A reconnect that a press then proves working starts the redial
// backoff over, so the next loss redials at once.
func TestReconnectResetsRedialBackoff(t *testing.T) {
	first := &fakeCtx{}
	c, _ := newFakeClient(first)
	second, third := &fakeCtx{}, &fakeCtx{consumed: true}
	d := &fakeDialer{sessions: []*session{{ctx: second}, {ctx: third}}}
	c.dial = d.dial

	loseTransport(t, c, first)
	c.FocusIn()
	waitDial(t, c)
	c.FocusIn()                 // adopts second
	c.ProcessKey('a', 30, 0, 0) // succeeds: the session works
	loseTransport(t, c, second)
	c.FocusIn() // same clock: must dial again at once
	waitDial(t, c)
	if !c.ProcessKey('a', 30, 0, 0) {
		t.Error("second reconnect did not reach the engine")
	}
}

// An old session's reader exiting after the swap must not mark the new
// session lost, nor clear a composition the new engine started.
func TestOldReaderExitDoesNotLatchNewSession(t *testing.T) {
	old := &fakeCtx{}
	c, _ := newFakeClient(old)
	c.sess.signals = make(chan *dbus.Signal, 4)
	c.start(c.sess)
	oldSess := c.sess

	fresh := &fakeCtx{}
	c.dial = (&fakeDialer{sessions: []*session{{ctx: fresh}}}).dial
	loseTransport(t, c, old)
	c.FocusIn()
	waitDial(t, c)
	c.FocusIn()
	if c.sess == oldSess {
		t.Fatal("new session not adopted")
	}
	c.setPreedit("にほん", 3, 0)
	c.Drain(nil)

	// Signals the dead engine sent before its connection closed, still
	// buffered when the swap happened: none may touch the new engine's
	// composition, but the commit is text the user typed and goes out.
	oldSess.signals <- &dbus.Signal{
		Name: ifaceContext + ".UpdatePreeditText",
		Body: []any{dbus.MakeVariant(ibusText("dead")), uint32(4), true},
	}
	oldSess.signals <- &dbus.Signal{Name: ifaceContext + ".HidePreeditText"}
	oldSess.signals <- &dbus.Signal{
		Name: ifaceContext + ".CommitText",
		Body: []any{dbus.MakeVariant(ibusText("好"))},
	}
	close(oldSess.signals) // the old connection's reader exits late
	c.wg.Wait()
	if c.lost() {
		t.Error("old reader's exit marked the new session lost")
	}
	evs := c.Drain(nil)
	if len(evs) != 1 || evs[0].Kind != KindCommit || evs[0].Text != "好" {
		t.Errorf("old reader changed the new composition or lost the commit: %+v", evs)
	}
	c.mu.Lock()
	preedit := c.preedit
	c.mu.Unlock()
	if preedit != "にほん" {
		t.Errorf("new engine's preedit = %q, want にほん", preedit)
	}
}

// The reader exiting is how a daemon crash is usually seen: it loses
// the session and clears the composition the dead engine held.
func TestReaderExitLosesSessionAndClearsPreedit(t *testing.T) {
	c, _ := newFakeClient(&fakeCtx{})
	c.sess.signals = make(chan *dbus.Signal)
	c.start(c.sess)
	c.setPreedit("nihao", 5, 0)
	c.Drain(nil)

	close(c.sess.signals)
	c.wg.Wait()
	if !c.lost() {
		t.Fatal("reader exit did not lose the session")
	}
	evs := c.Drain(nil)
	if len(evs) != 1 || evs[0].Kind != KindPreedit || evs[0].Text != "" {
		t.Errorf("dead engine's composition not cleared: %+v", evs)
	}
}

// A loss seen by a failed press clears the composition too, and a
// redial is not started from the press that saw it.
func TestPressLossClearsPreedit(t *testing.T) {
	f := &fakeCtx{errs: []error{dbus.ErrClosed}}
	c, _ := newFakeClient(f)
	d := &fakeDialer{}
	c.dial = d.dial
	c.setPreedit("nihao", 5, 0)
	c.Drain(nil)

	c.ProcessKey('a', 30, 0, 0)
	evs := c.Drain(nil)
	if len(evs) != 1 || evs[0].Text != "" {
		t.Errorf("lost composition not cleared: %+v", evs)
	}
	waitDial(t, c)
	if n := d.n.Load(); n != 0 {
		t.Errorf("the press that saw the loss dialed %d times, want 0", n)
	}
}

// Close with a redial parked must close it, and a dial that finishes
// after Close must never be adopted.
func TestCloseDiscardsPendingRedial(t *testing.T) {
	old := &fakeCtx{}
	c, _ := newFakeClient(old)
	fresh := &fakeCtx{}
	parkedSess := &session{ctx: fresh}
	c.dial = (&fakeDialer{sessions: []*session{parkedSess}}).dial
	loseTransport(t, c, old)
	c.FocusIn()
	waitDial(t, c)
	c.Close()
	if !parkedSess.closed.Load() {
		t.Error("Close dropped the parked session without closing it")
	}
	c.FocusIn()
	c.ProcessKey('a', 30, 0, 0)
	if len(fresh.sent) != 0 || fresh.calls != 0 {
		t.Errorf("closed client used the redialed session: %v", fresh.sent)
	}

	// A dial still running when Close starts.
	// The goroutine's last act on that path is closing the session it
	// built, so waiting for that flag waits for the whole handoff; a
	// version that parks the session instead never sets it and fails at
	// the deadline.
	release := make(chan struct{})
	c2, _ := newFakeClient(&fakeCtx{})
	lateSess := &session{ctx: &fakeCtx{}}
	c2.dial = func() (*session, error) {
		<-release
		return lateSess, nil
	}
	loseTransport(t, c2, c2.sess.ctx.(*fakeCtx))
	c2.FocusIn()
	c2.Close()
	close(release)
	deadline := time.Now().Add(2 * time.Second)
	for !lateSess.closed.Load() {
		if time.Now().After(deadline) {
			t.Fatal("a dial finishing after Close did not close its session")
		}
		time.Sleep(time.Millisecond)
	}
	c2.pendMu.Lock()
	parked, done := c2.pending, c2.dialDone
	c2.pendMu.Unlock()
	if parked != nil || done {
		t.Error("a dial finishing after Close was parked for adoption")
	}
}

// A client never connected through New has no dial hook and must not
// try one: a literal Client in a test would otherwise reach the
// developer's real daemon.
func TestNoDialHookNeverRedials(t *testing.T) {
	c := &Client{}
	c.FocusIn()
	c.ProcessKey('a', 30, 0, 0)
	if c.dialing {
		t.Error("a client with no dial hook started a redial")
	}
}

// A dial stuck in connect (a daemon that accepts the socket and never
// answers) must not hold off every later redial: past dialTimeout the
// next trigger abandons it and dials again, and the stuck dial's late
// session is closed, never adopted.
func TestHungDialIsAbandoned(t *testing.T) {
	old := &fakeCtx{}
	c, now := newFakeClient(old)
	release := make(chan struct{})
	stuck := &session{ctx: &fakeCtx{}}
	fresh := &fakeCtx{consumed: true}
	var n atomic.Int32
	c.dial = func() (*session, error) {
		if n.Add(1) == 1 {
			<-release // the first dial hangs until the test lets it go
			return stuck, nil
		}
		return &session{ctx: fresh}, nil
	}
	loseTransport(t, c, old)

	c.FocusIn()         // starts the dial that hangs
	for n.Load() == 0 { // the goroutine has called dial
		time.Sleep(time.Millisecond)
	}
	*now = now.Add(dialTimeout - time.Millisecond)
	c.FocusIn()
	if n.Load() != 1 {
		t.Fatalf("redialed while the first dial was inside dialTimeout: %d dials", n.Load())
	}

	*now = now.Add(time.Millisecond)
	c.FocusIn() // abandons the hung dial, starts a fresh one
	waitDial(t, c)
	if !c.ProcessKey('a', 30, 0, 0) {
		t.Fatal("key did not reach the engine after abandoning a hung dial")
	}

	close(release)
	deadline := time.Now().Add(2 * time.Second)
	for !stuck.closed.Load() {
		if time.Now().After(deadline) {
			t.Fatal("the abandoned dial's late session was not closed")
		}
		time.Sleep(time.Millisecond)
	}
	c.Drain(nil)
	if c.sess == stuck {
		t.Error("the abandoned dial's late session was adopted")
	}
}

// With the daemon still down there is no adopt to clear a composition,
// so a late update from the lost session's reader must not draw one.
func TestLostSessionReaderDrawsNothing(t *testing.T) {
	c, _ := newFakeClient(&fakeCtx{})
	c.sess.signals = make(chan *dbus.Signal, 2)
	c.start(c.sess)
	c.loseSession(c.sess)

	c.sess.signals <- &dbus.Signal{
		Name: ifaceContext + ".UpdatePreeditText",
		Body: []any{dbus.MakeVariant(ibusText("dead")), uint32(4), true},
	}
	c.sess.signals <- &dbus.Signal{Name: ifaceContext + ".ShowPreeditText"}
	close(c.sess.signals)
	c.wg.Wait()
	if evs := c.Drain(nil); len(evs) != 0 {
		t.Errorf("lost session drew a composition: %+v", evs)
	}
	c.mu.Lock()
	preedit := c.preedit
	c.mu.Unlock()
	if preedit != "" {
		t.Errorf("lost session left preedit %q", preedit)
	}
}

// startClient is newClient with the startup dial finished and adopted.
func startClient(t *testing.T, dial func() (*session, error)) *Client {
	t.Helper()
	c := newClient(nil, dial)
	waitDial(t, c)
	c.adoptPending()
	return c
}

// A permanent refusal (the portal denying a sandboxed app) ends the redials:
// each one would be refused again. Both error-reply shapes refuse alike. A
// reply saying the name has no owner yet is a daemon still starting, which
// redials.
func TestStartupRefusalStopsRedials(t *testing.T) {
	const denied = "org.freedesktop.DBus.Error.AccessDenied"
	for name, tc := range map[string]struct {
		err   error
		dials int32
	}{
		"value":          {dbus.Error{Name: denied}, 1},
		"pointer":        {&dbus.Error{Name: denied}, 1},
		"ServiceUnknown": {dbus.Error{Name: "org.freedesktop.DBus.Error.ServiceUnknown"}, 2},
	} {
		var n atomic.Int32
		c := startClient(t, func() (*session, error) {
			n.Add(1)
			return nil, tc.err
		})
		c.FocusIn()
		waitDial(t, c)
		if got := n.Load(); got != tc.dials {
			t.Errorf("%s: dialed %d times, want %d", name, got, tc.dials)
		}
		c.Close()
	}
}

// The key that follows the startup dial adopts the session, and the focus
// given while it ran reaches the new engine first.
func TestStartupDialAdoptedWithFocus(t *testing.T) {
	release := make(chan struct{})
	fresh := &fakeCtx{consumed: true}
	engine := &pressOrder{fakeCtx: fresh}
	c := newClient(nil, func() (*session, error) {
		<-release
		return &session{ctx: engine}, nil
	})
	defer c.Close()
	c.FocusIn()
	if c.ProcessKey('a', 30, 0, 0) {
		t.Fatal("key consumed while the startup dial still ran")
	}
	close(release)
	waitDial(t, c)
	if !c.ProcessKey('a', 30, 0, 0) {
		t.Fatal("key did not reach the engine after the startup dial")
	}
	// A press is a call with a reply and FocusIn is a send, so the fake
	// records them apart. The press waited for its reply, so the writer is
	// done with both lists.
	if !slices.Contains(fresh.callMethods, ifaceContext+".ProcessKeyEvent") {
		t.Fatalf("calls = %v, want the press", fresh.callMethods)
	}
	if want := []string{ifaceContext + ".FocusIn"}; !slices.Equal(engine.sentAtPress, want) {
		t.Errorf("sent before the press = %v, want %v", engine.sentAtPress, want)
	}
}

// pressOrder records what had been sent when a press arrived.
type pressOrder struct {
	*fakeCtx
	sentAtPress []string
}

func (p *pressOrder) CallWithContext(
	ctx context.Context, method string, flags dbus.Flags, args ...any,
) *dbus.Call {
	p.sentAtPress = slices.Clone(p.sent)
	return p.fakeCtx.CallWithContext(ctx, method, flags, args...)
}

// A daemon still starting at login can miss setupTimeout. That is not a
// refusal: the first FocusIn must redial (#1570).
func TestStartupSetupFailureRedials(t *testing.T) {
	fresh := &fakeCtx{consumed: true}
	var n atomic.Int32
	c := startClient(t, func() (*session, error) {
		if n.Add(1) == 1 {
			return nil, context.DeadlineExceeded // the slow first setup
		}
		return &session{ctx: fresh}, nil
	})
	if c == nil {
		t.Fatal("a setup timeout at startup returned no client")
	}
	if !c.lost() {
		t.Fatal("a client with no session is not lost")
	}
	c.FocusIn()
	waitDial(t, c)
	if !c.ProcessKey('a', 30, 0, 0) {
		t.Error("key did not reach the engine after the startup redial")
	}
}

// Startup with no input method, then one appears (#1570): the client
// from New is lost, FocusIn redials, and keys reach the new engine.
func TestStartupNoInputMethodRedials(t *testing.T) {
	fresh := &fakeCtx{consumed: true}
	var n atomic.Int32
	c := startClient(t, func() (*session, error) {
		if n.Add(1) == 1 {
			return nil, nil // nothing reachable at startup; no error reported
		}
		return &session{ctx: fresh}, nil // the IM started since
	})
	if c == nil {
		t.Fatal("no input method at startup gave no client to redial")
	}
	if !c.lost() {
		t.Fatal("a client with no session is not lost")
	}
	// FocusIn alone must start the redial: nothing has pressed a key yet.
	c.FocusIn()
	waitDial(t, c)
	if got := n.Load(); got != 2 {
		t.Fatalf("dialed %d times, want 2 (startup plus one redial)", got)
	}
	if !c.ProcessKey('a', 30, 0, 0) {
		t.Error("key did not reach the engine after the IM appeared")
	}
	if fresh.calls != 1 {
		t.Errorf("new engine saw %d presses, want 1", fresh.calls)
	}
}

// With no input method ever present, redials stay rate-limited: one
// dial per backoff, never one per focus change or key press.
func TestStartupWithoutIMStaysRateLimited(t *testing.T) {
	now := time.Now()
	d := &fakeDialer{} // every dial fails with errNoInputMethod
	c := startClient(t, d.dial)
	c.now = func() time.Time { return now }
	dials := func() int32 { return d.n.Load() }
	if got := dials(); got != 1 {
		t.Fatalf("New dialed %d times, want 1", got)
	}

	c.FocusIn()
	waitDial(t, c)
	c.Drain(nil)
	if got := dials(); got != 2 {
		t.Fatalf("dialed %d times, want 2 (startup plus one redial)", got)
	}
	// Still inside the first backoff: no further dial, and the key falls
	// through to the keysym path so plain typing keeps working.
	c.FocusIn()
	if c.ProcessKey('a', 30, 0, 0) {
		t.Error("lost startup client consumed a key")
	}
	waitDial(t, c)
	c.Drain(nil)
	if got := dials(); got != 2 {
		t.Fatalf("dialed %d times inside one backoff, want 2", got)
	}

	// Past the backoff: one more dial, then quiet again.
	now = now.Add(backoffFor(0))
	c.FocusIn()
	waitDial(t, c)
	c.Drain(nil)
	if got := dials(); got != 3 {
		t.Fatalf("dialed %d times after the backoff, want 3", got)
	}
}

// Closing a client that never connected must return promptly and stay
// safe to call twice: every machine without an input method now tears
// one down with each window (#1570).
func TestStartupClientCloseIsClean(t *testing.T) {
	c := newClient(nil, (&fakeDialer{}).dial)
	if c == nil {
		t.Fatal("no input method at startup gave no client")
	}
	c.FocusIn() // a redial may still be in flight when Close runs
	c.Close()
	c.Close()
	if c.ProcessKey('a', 30, 0, 0) {
		t.Error("closed startup client consumed a key")
	}
	if got := c.Drain(nil); len(got) != 0 {
		t.Errorf("closed startup client drained %v", got)
	}
}

// Closing must also stop future redials: with the client closed, focus
// changes and key presses start no dial.
func TestStartupClientCloseStopsRedials(t *testing.T) {
	d := &fakeDialer{} // every dial fails with errNoInputMethod
	now := time.Now()
	c := newClient(nil, d.dial)
	if c == nil {
		t.Fatal("no input method at startup gave no client")
	}
	// Settle the scheduled redial before recording the baseline: Close
	// does not join its goroutine, so an in-flight dial could otherwise
	// land after the baseline. The in-flight-close case stays covered by
	// TestStartupClientCloseIsClean.
	c.now = func() time.Time { return now }
	c.FocusIn()
	waitDial(t, c)
	c.Close()
	n := d.n.Load()
	// Past the backoff: only the closed gate stops the next redial, so a
	// dial here would mean Close did not stop it. Settle before counting:
	// a redial runs on its own goroutine.
	now = now.Add(backoffFor(0) + time.Second)
	c.FocusIn()
	c.ProcessKey('a', 30, 0, 0)
	waitDial(t, c)
	c.Drain(nil)
	if got := d.n.Load(); got != n {
		t.Errorf("closed client dialed %d more times, want none", got-n)
	}
}

// Only one abandoned dial may be outstanding: a daemon that hangs every
// dial must not pile up a goroutine and a socket per dialTimeout. Once
// the stuck dial comes back, abandoning resumes.
func TestStuckDialsAreCapped(t *testing.T) {
	old := &fakeCtx{}
	c, now := newFakeClient(old)
	releases := make([]chan struct{}, 4)
	for i := range releases {
		releases[i] = make(chan struct{})
	}
	var n atomic.Int32
	c.dial = func() (*session, error) {
		i := int(n.Add(1)) - 1
		<-releases[i]
		return nil, errNoInputMethod
	}
	loseTransport(t, c, old)
	waitStarted := func(want int32) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for n.Load() < want {
			if time.Now().After(deadline) {
				t.Fatalf("dial %d never started", want)
			}
			time.Sleep(time.Millisecond)
		}
	}

	c.FocusIn() // dial 1 hangs
	waitStarted(1)
	*now = now.Add(dialTimeout)
	c.FocusIn() // abandons dial 1, starts dial 2, which hangs too
	waitStarted(2)
	started := c.dialStarted
	*now = now.Add(dialTimeout)
	c.FocusIn() // dial 1 still stuck: dial 2 must not be abandoned
	// Main-thread state answers at once, with no wait on a goroutine: a
	// new dial would have moved dialStarted, an abandon raised stuck.
	c.pendMu.Lock()
	stuckNow := c.stuck
	c.pendMu.Unlock()
	if !c.dialStarted.Equal(started) || stuckNow != 1 || !c.dialing {
		t.Fatalf("dial 2 abandoned while dial 1 was still out: stuck=%d, restarted=%v",
			stuckNow, !c.dialStarted.Equal(started))
	}
	time.Sleep(10 * time.Millisecond)
	if got := n.Load(); got != 2 {
		t.Fatalf("%d dials started while one abandoned dial was still out, want 2", got)
	}

	close(releases[0]) // the stuck dial comes back
	deadline := time.Now().Add(2 * time.Second)
	for {
		c.pendMu.Lock()
		stuck := c.stuck
		c.pendMu.Unlock()
		if stuck == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("stuck count never dropped after the abandoned dial returned")
		}
		time.Sleep(time.Millisecond)
	}
	c.FocusIn() // dial 2 is past dialTimeout: abandon it, start dial 3
	waitStarted(3)
	for _, r := range releases[1:] {
		close(r)
	}
}

// On the session-bus path a daemon restart closes nothing: the bus
// answers for the dead context with an error reply. Those replies must
// lose the session and redial, while an ordinary refusal must not.
func TestContextGoneReplyRedials(t *testing.T) {
	for _, name := range []string{
		"org.freedesktop.DBus.Error.ServiceUnknown",
		"org.freedesktop.DBus.Error.NameHasNoOwner",
		"org.freedesktop.DBus.Error.UnknownObject",
		"org.freedesktop.DBus.Error.UnknownMethod",
	} {
		t.Run(name, func(t *testing.T) {
			old := &fakeCtx{errs: []error{dbus.Error{Name: name}}}
			c, _ := newFakeClient(old)
			fresh := &fakeCtx{consumed: true}
			d := &fakeDialer{sessions: []*session{{ctx: fresh}}}
			c.dial = d.dial

			c.ProcessKey('a', 30, 0, 0)
			if !c.lost() {
				t.Fatalf("%s did not lose the session", name)
			}
			c.FocusIn()
			waitDial(t, c)
			if !c.ProcessKey('a', 30, 0, 0) {
				t.Error("key did not reach the engine after the redial")
			}
		})
	}
	// The pointer form of the reply, as godbus's own constructors build it.
	c, _ := newFakeClient(&fakeCtx{errs: []error{
		&dbus.Error{Name: "org.freedesktop.DBus.Error.UnknownObject"},
	}})
	c.ProcessKey('a', 30, 0, 0)
	if !c.lost() {
		t.Error("*dbus.Error UnknownObject did not lose the session")
	}
	// An ordinary refusal leaves the session alone.
	c, _ = newFakeClient(&fakeCtx{errs: []error{
		dbus.Error{Name: "org.freedesktop.DBus.Error.Failed"},
	}})
	c.ProcessKey('a', 30, 0, 0)
	if c.lost() {
		t.Error("a Failed reply lost the session")
	}
}

// A daemon that answers every call with a context-gone error must not
// earn an immediate redial per key: adopting alone does not end the
// redial backoff, only a press that succeeds does.
func TestAdoptAloneKeepsRedialBackoff(t *testing.T) {
	gone := dbus.Error{Name: "org.freedesktop.DBus.Error.UnknownMethod"}
	old := &fakeCtx{}
	c, _ := newFakeClient(old)
	d := &fakeDialer{sessions: []*session{
		{ctx: &fakeCtx{always: gone}}, {ctx: &fakeCtx{always: gone}},
	}}
	c.dial = d.dial
	loseTransport(t, c, old)

	c.FocusIn()
	waitDial(t, c)
	c.ProcessKey('a', 30, 0, 0) // adopts, then the press loses it again
	if !c.lost() {
		t.Fatal("the broken session was not lost")
	}
	for range 5 {
		c.ProcessKey('a', 30, 0, 0)
		waitDial(t, c)
		c.Drain(nil)
	}
	if got := d.n.Load(); got != 1 {
		t.Errorf("dialed %d times inside one backoff, want 1", got)
	}
}

// SetCapabilities goes to a context CreateInputContext has just made, so
// no error reply to it, not even one fatal reads as context-gone, may
// fail the dial: an implementation without the method answers
// UnknownMethod, and failing on that would redial forever where the
// input method otherwise works. Only a lost transport fails it.
func TestSetupLostOnlyOnTransport(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want bool
	}{
		{nil, false},
		{context.DeadlineExceeded, false},
		{dbus.Error{Name: "org.freedesktop.DBus.Error.UnknownMethod"}, false},
		{&dbus.Error{Name: "org.freedesktop.DBus.Error.UnknownMethod"}, false},
		{dbus.Error{Name: "org.freedesktop.DBus.Error.Failed"}, false},
		{dbus.ErrClosed, true},
	} {
		if got := setupLost(tc.err); got != tc.want {
			t.Errorf("setupLost(%v) = %v, want %v", tc.err, got, tc.want)
		}
	}
}

// SetCapabilities must get its own deadline, not what is left of
// CreateInputContext's: godbus does not send a call whose context has
// expired, and IBus refuses FocusIn on a context without capFocus, so a
// session whose capabilities were never sent would never work. A slow
// reply to a call that did go out is fine.
func TestSendCapabilitiesHasOwnDeadline(t *testing.T) {
	f := &fakeCtx{always: context.DeadlineExceeded}
	err := sendCapabilities(f, protoIBus)
	if len(f.callMethods) != 1 || f.callMethods[0] != ifaceContext+".SetCapabilities" {
		t.Fatalf("sent %v, want one SetCapabilities", f.callMethods)
	}
	if f.callCtxErrs[0] != nil {
		t.Errorf("SetCapabilities sent on an expired context: %v", f.callCtxErrs[0])
	}
	if a := f.callArgs[0]; len(a) != 1 || a[0] != uint32(capPreeditText|capFocus) {
		t.Errorf("capabilities = %v, want preedit|focus", a)
	}
	if setupLost(err) {
		t.Error("a slow SetCapabilities reply failed the setup")
	}
}
