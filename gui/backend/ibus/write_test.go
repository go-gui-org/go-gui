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

// flushWrites waits until the writer has sent everything queued so far, so
// a test can read a responsive fake's record deterministically. It is a
// barrier behind the queued sends, not a sleep. Never use it with a
// blocking fake: the barrier only drains once the writes do.
func flushWrites(t *testing.T, c *Client) {
	t.Helper()
	if c.writeCh == nil {
		return
	}
	ack := make(chan struct{})
	select {
	case c.writeCh <- writeReq{flush: ack}:
	case <-time.After(2 * time.Second):
		t.Fatal("write queue full; the writer is stuck")
	}
	select {
	case <-ack:
	case <-time.After(2 * time.Second):
		t.Fatal("writer did not drain the queue")
	}
}

// withShortTimeout shrinks callTimeout for a test that waits out real
// timeouts, so a wedged daemon costs milliseconds, not the production
// 200 ms per press.
func withShortTimeout(t *testing.T, d time.Duration) {
	t.Helper()
	old := callTimeout
	callTimeout = d
	t.Cleanup(func() { callTimeout = old })
}

// blockingFake is a BusObject whose writes block until release is closed,
// standing in for a daemon that stopped reading its socket while the
// connection stayed open. Like a real wedged socket, a blocked write
// ignores contexts: only release (standing in for closing the
// transport, which is what unblocks a real blocked write) lets it
// return. started reports each write as it begins, so a test can wait
// until the writer is blocked inside the fake before asserting the main
// thread stays free.
type blockingFake struct {
	dbus.BusObject
	release chan struct{}
	started chan string
}

func (f *blockingFake) CallWithContext(_ context.Context, method string, _ dbus.Flags, _ ...any) *dbus.Call {
	f.started <- method
	<-f.release
	return &dbus.Call{Body: []any{true}}
}

func (f *blockingFake) GoWithContext(_ context.Context, method string, _ dbus.Flags, done chan *dbus.Call, _ ...any) *dbus.Call {
	f.started <- method
	<-f.release
	call := &dbus.Call{Done: done}
	done <- call
	return call
}

func newBlockingClient() (*Client, *blockingFake) {
	f := &blockingFake{release: make(chan struct{}), started: make(chan string, 64)}
	return &Client{sess: &session{ctx: f}}, f
}

// The issue's core: a daemon that stops reading its socket must not hold
// the main thread. Every entry point returns within callTimeout while the
// writer stays blocked in the fake.
func TestWritesNeverBlockMainThread(t *testing.T) {
	withShortTimeout(t, 30*time.Millisecond)
	c, f := newBlockingClient()
	defer c.Close()
	defer close(f.release)

	within := func(what string, want time.Duration, fn func()) {
		t.Helper()
		start := time.Now()
		fn()
		if got := time.Since(start); got >= want {
			t.Errorf("%s took %v, want under %v", what, got, want)
		}
	}

	// The first press occupies the writer; everything after it must still
	// return while the write never finishes.
	within("press", 2*time.Second, func() { c.ProcessKey('a', 30, 0, 0) })
	<-f.started // the writer is now blocked inside the press
	within("release", 2*time.Second, func() { c.ProcessKeyRelease('a', 30, 0, 0) })
	within("caret", 2*time.Second, func() { c.SetCursorLocation(1, 2, 3, 4) })
	within("focus", 2*time.Second, func() { c.FocusIn(); c.FocusOut() })

	// Three more stalled presses start the backoff (the FocusIn above
	// reset the first failure); the daemon is wedged, so the rest of the
	// suite's timing assertions do not depend on it.
	c.ProcessKey('b', 48, 0, 0)
	c.ProcessKey('c', 46, 0, 0)
	c.ProcessKey('d', 40, 0, 0)
	if c.retryAt.IsZero() {
		t.Error("wedged daemon did not start a backoff")
	}
	within("backed-off release", 2*time.Second, func() { c.ProcessKeyRelease('a', 30, 0, 0) })
	if c.ProcessKey('a', 30, 0, 0) {
		t.Error("press during backoff reported consumed")
	}
}

// Presses and fire-and-forget sends share one queue, so a release never
// overtakes its press; fcitx5's Shift-tap mode toggle depends on that
// order. The fake answers at once, so every send the test made is in its
// record after a flush.
func TestPressReleaseOrderPreserved(t *testing.T) {
	f := &fakeCtx{consumed: false}
	c, _ := newFakeClient(f)
	defer c.Close()

	c.FocusIn()
	c.ProcessKey('a', 30, 0, 0)
	c.ProcessKeyRelease('a', 30, 0, 0)
	c.SetCursorLocation(1, 2, 3, 4)
	c.FocusOut()
	flushWrites(t, c)

	want := []string{
		ifaceContext + ".FocusIn",
		ifaceContext + ".ProcessKeyEvent",
		ifaceContext + ".SetCursorLocation",
		ifaceContext + ".Reset",
		ifaceContext + ".FocusOut",
	}
	if len(f.sent) != len(want) {
		t.Fatalf("sent %v, want %v", f.sent, want)
	}
	for i := range want {
		if f.sent[i] != want[i] {
			t.Fatalf("sent %v, want %v", f.sent, want)
		}
	}
	if len(f.callMethods) != 1 || f.callMethods[0] != ifaceContext+".ProcessKeyEvent" {
		t.Errorf("presses went out as %v, want one ProcessKeyEvent", f.callMethods)
	}
}

// A full queue means the daemon is wedged, so a press that cannot be
// queued counts as a failed press at once: it must not wait out
// callTimeout for a slot that will never free.
func TestFullQueueFailsPressAtOnce(t *testing.T) {
	withShortTimeout(t, 50*time.Millisecond)
	c, f := newBlockingClient()
	defer c.Close()
	defer close(f.release)
	c.ensureWriter()

	// Wedge the writer, then fill the queue behind it. The writer takes
	// the first entry and blocks in the fake; the rest sit queued.
	c.writeCh <- writeReq{sess: c.sess, method: ifaceContext + ".ProcessKeyEvent"}
	<-f.started
	for range writeQueueLimit {
		c.writeCh <- writeReq{sess: c.sess, method: ifaceContext + ".ProcessKeyEvent"}
	}

	start := time.Now()
	if c.ProcessKey('a', 30, 0, 0) {
		t.Error("press on a full queue reported consumed")
	}
	if got := time.Since(start); got >= callTimeout {
		t.Errorf("press on a full queue took %v, want under %v", got, callTimeout)
	}
	if c.failures != 1 {
		t.Errorf("failures = %d, want 1", c.failures)
	}
	if c.call("Reset") {
		t.Error("fire-and-forget send queued on a full queue")
	}
}

// A late press result must not be read as the answer to a later press.
// The first press's reply arrives after the main thread timed it out;
// the probe after it must still report what the engine answered.
func TestLatePressResultIgnored(t *testing.T) {
	withShortTimeout(t, 50*time.Millisecond)
	f := &slowFirstFake{release: make(chan struct{})}
	c := &Client{sess: &session{ctx: f}}
	defer c.Close()

	if c.ProcessKey('a', 30, 0, 0) {
		t.Error("timed-out press reported consumed")
	}
	go func() {
		time.Sleep(20 * time.Millisecond)
		close(f.release)
	}()
	// The writer is still working through the first press and the Reset
	// after it; the reply that unblocks them also answers this one.
	if !c.ProcessKey('b', 48, 0, 0) {
		t.Error("press after the late reply did not report consumed")
	}
}

// slowFirstFake holds the first press's reply until release closes, then
// answers everything at once. Like a wedged socket, the held write
// ignores contexts: only release lets it return. The held reply declines
// the key while later presses are consumed, so a test that mistakes the
// late reply for the probe's answer reports the wrong result.
type slowFirstFake struct {
	dbus.BusObject
	n       atomic.Int32
	release chan struct{}
}

func (f *slowFirstFake) CallWithContext(_ context.Context, _ string, _ dbus.Flags, _ ...any) *dbus.Call {
	if f.n.Add(1) == 1 {
		<-f.release
		return &dbus.Call{Body: []any{false}}
	}
	return &dbus.Call{Body: []any{true}}
}

func (f *slowFirstFake) GoWithContext(_ context.Context, _ string, _ dbus.Flags, done chan *dbus.Call, _ ...any) *dbus.Call {
	call := &dbus.Call{Done: done}
	done <- call
	return call
}

// Close drops whatever is still queued: a press in flight finishes,
// one still queued fails with ErrClosed instead of reaching a dead
// connection. The release comes after Close's bounded Destroy wait, so
// the writer is still stuck when Close stops waiting on it.
func TestCloseDropsQueuedPresses(t *testing.T) {
	withShortTimeout(t, 30*time.Millisecond)
	c, f := newBlockingClient()
	p1done := make(chan pressResult, 1)
	p2done := make(chan pressResult, 1)
	c.ensureWriter()
	// P1 occupies the writer; P2 queues behind it.
	c.writeCh <- writeReq{sess: c.sess, method: ifaceContext + ".ProcessKeyEvent",
		nargs: 3, seq: 1, done: p1done}
	<-f.started
	c.writeCh <- writeReq{sess: c.sess, method: ifaceContext + ".ProcessKeyEvent",
		nargs: 3, seq: 2, done: p2done}
	go func() {
		time.Sleep(100 * time.Millisecond)
		close(f.release)
	}()
	c.Close()
	select {
	case r := <-p1done:
		if r.err != nil || !r.consumed || r.seq != 1 {
			t.Errorf("in-flight press got %+v, want consumed seq 1", r)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("in-flight press never completed")
	}
	select {
	case r := <-p2done:
		if r.err != dbus.ErrClosed || r.seq != 2 {
			t.Errorf("queued press got %+v, want ErrClosed seq 2", r)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("queued press never completed")
	}
}

// A press queued before a loss was seen fails fast on the lost flag
// instead of blocking on the dead connection: the writer never attempts
// the write. The writer is wedged on a blocker until the loss is
// recorded, so it can never dequeue the stale press first.
func TestStalePressFailsFast(t *testing.T) {
	c, f := newBlockingClient()
	defer c.Close()
	c.ensureWriter()
	// Wedge the writer; the stale press below then stays queued until
	// after the loss is recorded.
	c.writeCh <- writeReq{sess: c.sess, method: ifaceContext + ".ProcessKeyEvent"}
	<-f.started
	done := make(chan pressResult, 1)
	c.writeCh <- writeReq{sess: c.sess, method: ifaceContext + ".ProcessKeyEvent",
		nargs: 3, seq: 7, done: done}
	c.loseSession(c.sess) // the reader saw the loss after the press queued
	close(f.release)
	flushWrites(t, c)
	select {
	case r := <-done:
		if r.err != dbus.ErrClosed || r.seq != 7 {
			t.Errorf("stale press got %+v, want ErrClosed seq 7", r)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("stale press never completed")
	}
	// Only the blocker reached the engine; the stale press failed fast.
	// (The blocker's start was already consumed above.)
	if got := f.sentCount(); got != 0 {
		t.Errorf("stale press reached the engine %d times, want 0", got)
	}
}

// A caret rect that cannot be queued is held for endBackoff, like a
// backoff drop: the X11 caller sends a rect only when it changes, so a
// dropped one would never be resent.
func TestSetCursorLocationHeldWhenQueueFull(t *testing.T) {
	withShortTimeout(t, 30*time.Millisecond)
	c, f := newBlockingClient()
	defer c.Close()
	defer close(f.release)
	c.ensureWriter()
	c.writeCh <- writeReq{sess: c.sess, method: ifaceContext + ".ProcessKeyEvent"}
	<-f.started // writer wedged
	for range writeQueueLimit {
		c.writeCh <- writeReq{sess: c.sess, method: ifaceContext + ".ProcessKeyEvent"}
	}
	c.SetCursorLocation(1, 2, 3, 4)
	if !c.havePendingRect || c.pendingRect != [4]int32{1, 2, 3, 4} {
		t.Errorf("rect not held: %v %v", c.havePendingRect, c.pendingRect)
	}
	if c.lastRect != [4]int32{1, 2, 3, 4} || !c.haveLastRect {
		t.Errorf("latest rect not kept for adoption: %v %v", c.lastRect, c.haveLastRect)
	}
}

// endBackoff keeps the held rect when its send cannot be queued, as
// SetCursorLocation does.
func TestEndBackoffKeepsRectWhenQueueFull(t *testing.T) {
	withShortTimeout(t, 30*time.Millisecond)
	c, f := newBlockingClient()
	defer c.Close()
	defer close(f.release)
	now := time.Unix(1000, 0)
	c.now = func() time.Time { return now }
	// Wedge the writer and fill the queue behind it; every press then
	// fails at once until the backoff starts.
	c.ensureWriter()
	c.writeCh <- writeReq{sess: c.sess, method: ifaceContext + ".ProcessKeyEvent"}
	<-f.started
	for range writeQueueLimit {
		c.writeCh <- writeReq{sess: c.sess, method: ifaceContext + ".ProcessKeyEvent"}
	}
	for range failLimit {
		c.ProcessKey('a', 30, 0, 0)
	}
	if c.retryAt.IsZero() {
		t.Fatal("wedged daemon did not start a backoff")
	}
	c.SetCursorLocation(1, 2, 3, 4) // held, not queued
	now = now.Add(failBackoff)
	c.FocusIn() // ends the backoff; the rect send cannot be queued
	if !c.havePendingRect || c.pendingRect != [4]int32{1, 2, 3, 4} {
		t.Errorf("held rect lost: %v %v", c.havePendingRect, c.pendingRect)
	}
}

// A held caret rect goes out on the next successful press, not only at
// endBackoff: a full queue without a backoff running holds a rect no
// backoff end ever flushes.
func TestHeldRectFlushedOnSuccessfulPress(t *testing.T) {
	f := &fakeCtx{consumed: true}
	c, _ := newFakeClient(f)
	defer c.Close()
	c.ensureWriter()

	// Held as a full queue would hold it, with no backoff running.
	c.havePendingRect = true
	c.pendingRect = [4]int32{1, 2, 3, 4}
	if !c.ProcessKey('a', 30, 0, 0) {
		t.Fatal("press did not reach the engine")
	}
	flushWrites(t, c)
	if c.havePendingRect {
		t.Error("held rect not sent after a successful press")
	}
	want := ifaceContext + ".SetCursorLocation"
	if !slices.Contains(f.sent, want) {
		t.Errorf("sent %v, want a %s after the press", f.sent, want)
	}
}

// Close on a lost session still closes the transport when the writer is
// idle: the Destroy probe fails fast on the lost flag without writing,
// which proves no send is in flight.
func TestCloseOnLostSessionClosesTransport(t *testing.T) {
	f := &fakeCtx{}
	c, _ := newFakeClient(f)
	loseTransport(t, c, f)
	sess := c.sess
	c.Close()
	if !sess.closed.Load() {
		t.Error("Close left a lost session's transport open although the writer was idle")
	}
}

// Close on a wedged daemon detaches but still closes the transport once
// the stuck writer drains: closeDetached waits off the main thread.
func TestCloseDetachedClosesAfterDrain(t *testing.T) {
	c, f := newBlockingClient()
	c.ensureWriter()
	c.writeCh <- writeReq{sess: c.sess, method: ifaceContext + ".ProcessKeyEvent"}
	<-f.started // writer wedged
	close(c.writeQuit)

	done := make(chan struct{})
	go func() {
		c.closeDetached(c.sess)
		close(done)
	}()
	select {
	case <-done:
		t.Fatal("detached close returned while the writer was still stuck")
	case <-time.After(50 * time.Millisecond):
	}
	close(f.release)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("detached close never closed after the writer drained")
	}
	if !c.sess.closed.Load() {
		t.Error("detached close did not close the session after the drain")
	}
}

// Close stays safe to call twice: the second call sends nothing and the
// writer is stopped exactly once.
func TestCloseTwiceIsSafe(t *testing.T) {
	f := &fakeCtx{}
	c, _ := newFakeClient(f)
	defer c.Close()
	c.Close()
	c.Close()
	if len(f.sent) != 1 || f.sent[0] != ifaceContext+".Destroy" {
		t.Fatalf("Close sent %v, want one Destroy", f.sent)
	}
}

// Close detaches from a blocked writer instead of deadlocking on it:
// Conn.Close takes the write lock a blocked send holds, so closing the
// transport would never reach the transport. The release comes well
// after Close's bounded waits, so a prompt return proves Close did not
// join the writer; the writer drains when the release lets it. Nothing
// is sent after Close.
func TestCloseDetachesFromBlockedWriter(t *testing.T) {
	withShortTimeout(t, 30*time.Millisecond)
	c, f := newBlockingClient()
	c.ensureWriter()

	c.writeSeq++
	seq := c.writeSeq
	c.writeCh <- writeReq{
		sess: c.sess, method: ifaceContext + ".ProcessKeyEvent",
		nargs: 3, seq: seq, done: c.pressDone,
	}
	<-f.started // the writer is now blocked inside the fake

	go func() {
		time.Sleep(200 * time.Millisecond)
		close(f.release)
	}()
	start := time.Now()
	c.Close()
	if got := time.Since(start); got >= 150*time.Millisecond {
		t.Errorf("Close took %v with a blocked writer, want under 150ms", got)
	}
	// The stuck writer drains once the release lets it; wait for its
	// exit so the test leaks neither the goroutine nor the release.
	exited := make(chan struct{})
	go func() {
		c.writerWg.Wait()
		close(exited)
	}()
	select {
	case <-exited:
	case <-time.After(5 * time.Second):
		t.Fatal("blocked writer never exited after release")
	}
	// Destroy was dropped with the queue; what matters is that nothing
	// is sent after Close.
	f.sentCount()
	c.FocusIn()
	if got := f.sentCount(); got != 0 {
		t.Errorf("closed client sent %d requests", got)
	}
}

func (f *blockingFake) sentCount() int {
	n := 0
	for {
		select {
		case <-f.started:
			n++
		default:
			return n
		}
	}
}
