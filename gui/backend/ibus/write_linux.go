//go:build linux

package ibus

import (
	"context"
	"time"

	"github.com/godbus/dbus/v5"
)

// The write path between the main thread and the input method. Split out
// of ibus_linux.go, which holds the input-context calls.
//
// godbus writes each message to the socket synchronously on the caller's
// goroutine, with no deadline: a context or FlagNoReplyExpected only bounds
// the wait for the reply (#1561). Every input-context call used to run on
// the main thread, so a daemon that stopped reading its socket while the
// connection stayed open filled the kernel send buffer until the next
// write blocked the main thread indefinitely, freezing the UI.
//
// One writer goroutine now owns the connection's writes, fed by a bounded
// queue. The main thread never writes: it enqueues a press and waits on
// the result with callTimeout, and enqueues fire-and-forget sends without
// waiting. A full queue means the daemon is wedged, so a press that cannot
// be queued counts as a failed press and feeds the existing backoff, and a
// fire-and-forget send is dropped (a caret rect is held for endBackoff
// rather than lost; see SetCursorLocation).
//
// Presses go through the same queue rather than around it, so a release
// never overtakes its press: fcitx5's Shift-tap mode toggle depends on
// press/release order. The stale-session check happens at dequeue time,
// not enqueue: a request queued before a loss was seen fails fast on the
// lost flag instead of blocking on a dead connection.
//
// Closing the transport unblocks a blocked write (godbus documents that
// any blocked operation returns with an error once the connection
// closes), but Conn.Close takes the write lock a blocked send holds, so
// calling it while the writer may be in SendMessage deadlocks instead of
// interrupting it. Close therefore closes the transport only when the
// Destroy send proved the writer idle (or no writer ever started), and
// otherwise detaches with a bounded join: it never hangs, and
// closeDetached closes the detached transport once the stuck writer
// drains.

// writeQueueLimit bounds the writer's queue. Steady state holds at most
// one or two entries: the main thread blocks on each press, and releases
// and caret moves are paced by it. A burst before a backoff starts is a
// few presses with their releases and caret moves. A full queue therefore
// means the daemon is wedged, and dropping there is the backoff policy,
// not lost work.
const writeQueueLimit = 32

// maxArgs is the most arguments an input-context call takes: an fcitx
// ProcessKeyEvent has five.
const maxArgs = 5

// writeReq is one D-Bus write for the writer goroutine. The main thread
// fills it and enqueues it; the writer sends it on req.sess's connection.
// Values travel by channel, so the handoff needs no lock: everything the
// writer reads was written before the send.
//
// args carries the call's arguments without allocating: a fixed array of
// maxArgs covers every input-context call.
type writeReq struct {
	sess   *session
	method string // full "iface.Method", so the writer needs no prefix table
	nargs  int
	args   [maxArgs]any

	// Presses wait for their result; fire-and-forget sends do not. done
	// is the client's shared result channel (see pressDone): seq tells
	// the waiter whether the result is its own, so a late result for an
	// older press is never read as the answer to a newer one.
	seq  uint64
	done chan pressResult

	// sent, when non-nil, reports the send once its write has finished
	// (not the reply, which is still dropped). Only Close uses it, to
	// give Destroy a bounded chance before closing the connection.
	sent chan error

	// flush, when non-nil, is a barrier with no D-Bus write: the writer
	// closes it once every request queued before it has been sent. Only
	// tests use it, to make fire-and-forget sends deterministic.
	flush chan struct{}
}

// pressResult is the writer's answer to one press.
type pressResult struct {
	seq      uint64
	consumed bool
	err      error
}

// ensureWriter starts the writer goroutine once. Main thread only, like
// every other writer of client state; a literal Client never starts one.
func (c *Client) ensureWriter() {
	if c.writeCh != nil {
		return
	}
	c.writeCh = make(chan writeReq, writeQueueLimit)
	c.writeQuit = make(chan struct{})
	c.pressDone = make(chan pressResult, 1)
	c.writerWg.Add(1)
	go c.writeLoop()
}

// writeLoop sends every queued request on its session's connection. It
// exits when Close closes writeQuit, after dropping whatever is still
// queued. Close joins it with a bounded wait and detaches on a wedged
// daemon rather than hanging.
func (c *Client) writeLoop() {
	defer c.writerWg.Done()
	for {
		// Quit takes priority: after a blocked send returns, both
		// writeQuit and the next queued request are ready, and taking
		// the request would send on a closed client.
		select {
		case <-c.writeQuit:
			c.dropQueuedWrites()
			return
		default:
		}
		select {
		case <-c.writeQuit:
			c.dropQueuedWrites()
			return
		case req := <-c.writeCh:
			c.doWrite(req)
		}
	}
}

// closeDetached finishes a Close that detached with a stuck writer. It
// runs off the main thread, so Close's bounded wait stands. Once the
// blocked send returns, the writer sees writeQuit and exits; the
// transport then closes, which ends the readers too. If the daemon never
// recovers, this goroutine and the connection leak instead of the frame
// hanging: the shutdown-time tradeoff a wedged daemon forces.
func (c *Client) closeDetached(s *session) {
	c.writerWg.Wait()
	s.close()
	c.wg.Wait()
	debugCloseDetached("detached session drained and closed")
}

// joinWaits waits up to d for the signal readers and the writer to exit
// and reports whether they did. On a wedged daemon the transport was
// left open (see Close), so the readers and the writer stay blocked and
// the wait times out: Close then detaches, and they drain when the
// daemon recovers.
func (c *Client) joinWaits(d time.Duration) bool {
	done := make(chan struct{})
	go func() {
		c.wg.Wait()
		c.writerWg.Wait()
		close(done)
	}()
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-done:
		return true
	case <-timer.C:
		return false
	}
}

// doWrite sends one request. It runs on the writer goroutine and is the
// only code that touches a session's BusObject.
func (c *Client) doWrite(req writeReq) {
	if req.flush != nil {
		close(req.flush)
		return
	}
	s := req.sess
	// A request queued before a loss was seen fails fast here instead of
	// blocking on a dead connection: the session is latched before it is
	// replaced, and godbus fails writes on a closed connection at once.
	if s == nil || s.ctx == nil || s.lost.Load() {
		c.completePress(req, dbus.ErrClosed, false)
		if req.sent != nil {
			req.sent <- dbus.ErrClosed
		}
		return
	}
	if req.done != nil {
		c.writePress(req)
		return
	}
	done := make(chan *dbus.Call, 1)
	ctx, cancel := context.WithCancel(context.Background())
	s.ctx.GoWithContext(ctx, req.method, 0, done, req.args[:req.nargs]...)
	var err error
	select {
	case finished := <-done:
		err = finished.Err
	default: // sent; the reply, if any, lands in done and is dropped
	}
	cancel()
	if err != nil && fatal(err) {
		c.loseSession(s)
		debugCallFailure(req.method, 0, err, "transport lost; redial on next focus or key")
	}
	if req.sent != nil {
		req.sent <- err
	}
}

// writePress sends a press and reports its reply. The context bounds the
// wait for the reply, not the write: a wedged socket still blocks here
// until the daemon reads or the connection closes, which is why this
// runs off the main thread.
func (c *Client) writePress(req writeReq) {
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
	defer cancel()
	call := req.sess.ctx.CallWithContext(ctx, req.method, 0, req.args[:req.nargs]...)
	var consumed bool
	err := call.Err
	if err == nil {
		// The call went through, so a malformed reply is "not consumed"
		// but no reason to back off; the main thread resets its counts
		// on any nil err, as ProcessKey did before the writer.
		var storeErr error
		consumed, storeErr = req.sess.proto.consumedReply(call)
		if storeErr != nil {
			debugCallFailure(req.method, time.Since(start), storeErr, "reply ignored")
		}
	}
	c.completePress(req, err, consumed)
}

// completePress delivers a press result. The channel is shared by every
// press, so a result nobody waits for anymore must neither block the
// writer nor evict a result the waiter has not read yet. Draining first
// is safe because the main thread only ever waits for the newest
// sequence: anything already buffered belongs to a press it timed out on.
// The send itself then never blocks.
func (c *Client) completePress(req writeReq, err error, consumed bool) {
	if req.done == nil {
		return
	}
	select {
	case <-req.done:
	default:
	}
	req.done <- pressResult{seq: req.seq, consumed: consumed, err: err}
}

// dropQueuedWrites fails everything still queued with ErrClosed. The
// writer calls it once, when Close stops it; every waiter is gone or has
// stopped waiting, so these completions only unblock the race detector's
// accounting, never a real waiter.
func (c *Client) dropQueuedWrites() {
	for {
		select {
		case req := <-c.writeCh:
			c.completePress(req, dbus.ErrClosed, false)
			if req.sent != nil {
				req.sent <- dbus.ErrClosed
			}
			if req.flush != nil {
				close(req.flush)
			}
		default:
			return
		}
	}
}
