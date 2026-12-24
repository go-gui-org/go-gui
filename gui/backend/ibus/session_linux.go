//go:build linux

package ibus

import (
	"context"
	"errors"
	"os"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/godbus/dbus/v5"
)

// A session is one connection to the input method. This file holds how a
// session is built, and how a lost one is replaced in the background so a
// daemon restart does not leave the window typing raw keysyms (#1560).
// ibus_linux.go holds discovery and the input-context calls.

// errNoInputMethod is what a dial reports when discovery found nothing.
var errNoInputMethod = errors.New("ibus: no input method reachable")

// errDialTimeout is what an abandoned dial is logged as.
var errDialTimeout = errors.New("ibus: redial took longer than dialTimeout; abandoned")

// dialTimeout is how long a dial may run before the main thread gives up on
// it and may start another (see abandonDial). Every step of a dial has a
// deadline of setupTimeout (three connect candidates, the name lookups,
// CreateInputContext, the match rule, SetCapabilities), and their sum stays
// under this, so it is a backstop only.
const dialTimeout = 10 * time.Second

// session is one connection to the input method and the input context
// created on it. A daemon restart kills the session, never the Client:
// the Client dials a new session and swaps it in (#1560).
type session struct {
	proto   protocol   // zero is IBus
	conn    *dbus.Conn // nil for a fake session in tests
	ctx     dbus.BusObject
	signals chan *dbus.Signal // nil: no reader is started (tests)

	// lost latches when this session's transport is gone: the connection
	// was closed or broke, which no retry on it can mend. A slow or
	// refused call is not a lost transport and never latches (#1556):
	// latching on a timeout killed the input method while the engine
	// still held a live composition. It is per session so that the old
	// session's reader, exiting after a swap, cannot latch the new one.
	lost atomic.Bool

	// closed records that close ran, so a test can tell a session that
	// was closed from one that was only dropped.
	closed atomic.Bool
}

// close drops the session's connection, which also ends its reader.
func (s *session) close() {
	s.closed.Store(true)
	if s.conn != nil {
		_ = s.conn.Close()
	}
}

// dialSession connects to an input method and creates an input context
// on it. It starts no goroutine and never calls wake, so a dial that
// is abandoned (Close ran meanwhile) needs only its connection closed.
//
// It always runs on its own goroutine (see startDial), so a dead socket
// path or a silent session bus never stalls the window or a frame (#1664).
func dialSession(clientName string) (*session, error) {
	conn, dest, proto := connect()
	if conn == nil {
		return nil, errNoInputMethod
	}
	cctx, cancel := context.WithTimeout(context.Background(), setupTimeout)
	defer cancel()

	ctxPath, err := createContext(cctx, conn, dest, proto, clientName)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	s := &session{
		proto:   proto,
		conn:    conn,
		ctx:     conn.Object(dest, ctxPath),
		signals: make(chan *dbus.Signal, 32),
	}
	match := []dbus.MatchOption{
		dbus.WithMatchObjectPath(ctxPath),
		dbus.WithMatchInterface(proto.context()),
	}
	if proto != protoIBus {
		match = append(match, dbus.WithMatchSender(dest))
	}
	// A failed match rule is not fatal on a direct IBus peer connection,
	// where signals arrive regardless. fcitx is always on the bus, where no
	// rule means no signals: keys would be consumed and no text come back.
	// It takes a deadline of its own, as sendCapabilities does: a slow create
	// must not leave the rule unsent.
	mctx, mcancel := context.WithTimeout(context.Background(), setupTimeout)
	defer mcancel()
	if err = conn.AddMatchSignalContext(mctx, match...); err != nil && proto != protoIBus {
		_ = conn.Close()
		return nil, err
	}
	conn.Signal(s.signals)

	if err = sendCapabilities(s.ctx, proto); setupLost(err) {
		_ = conn.Close()
		return nil, err
	}
	return s, nil
}

// createContext asks the input method for a new input context.
func createContext(
	ctx context.Context, conn *dbus.Conn, dest string, proto protocol, clientName string,
) (dbus.ObjectPath, error) {
	var path dbus.ObjectPath
	if proto == protoFcitxClassic {
		// The reply also says whether the input method is on, and gives its
		// two toggle keys. None of it is needed: fcitx handles its own keys.
		// fcitx chooses the initial state of a new context (off by default,
		// but its settings can change that), and the user's key toggles it.
		// ActivateIM would override that choice.
		var (
			id      int32
			enabled bool
			k1, s1  uint32
			k2, s2  uint32
			pid     = int32(os.Getpid()) //nolint:gosec // Linux pids fit
		)
		err := conn.Object(dest, pathFcitxClassic).
			CallWithContext(ctx, fcitxClassicIM+".CreateICv3", 0, clientName, pid).
			Store(&id, &enabled, &k1, &s1, &k2, &s2)
		path = dbus.ObjectPath(pathFcitxClassicContext + strconv.Itoa(int(id)))
		return path, err
	}
	if proto == protoFcitx {
		var uuid []byte // returned by fcitx, not needed
		err := conn.Object(dest, pathFcitx).
			CallWithContext(ctx, ifaceFcitx+".CreateInputContext", 0,
				[]fcitxProperty{{Name: "program", Value: clientName}}).
			Store(&path, &uuid)
		return path, err
	}
	err := conn.Object(dest, pathBus).
		CallWithContext(ctx, ifaceBus+".CreateInputContext", 0, clientName).
		Store(&path)
	return path, err
}

// sendCapabilities tells a new input context what the client renders,
// and waits for the reply; fine here, off the frame.
//
// It takes a deadline of its own rather than what CreateInputContext left
// of a shared one: godbus does not send a call whose context has already
// expired, and IBus initialises a context's capabilities to zero and
// refuses FocusIn without capFocus. Since nothing resends them, a session
// set up without them would never take focus. With a fresh deadline the
// call always goes out, so a timeout only means a slow reply.
func sendCapabilities(ctx dbus.BusObject, proto protocol) error {
	cctx, cancel := context.WithTimeout(context.Background(), setupTimeout)
	defer cancel()
	switch proto {
	case protoFcitx:
		return ctx.CallWithContext(cctx, proto.method("SetCapability"), 0,
			uint64(capFcitxPreedit|capFcitxFormattedPreedit)).Err
	case protoFcitxClassic:
		// Both bits in one call: without them fcitx sends no preedit, and
		// without the formatted one it sends another signal.
		return ctx.CallWithContext(cctx, proto.method("SetCapacity"), 0,
			uint32(capFcitxPreedit|capFcitxFormattedPreedit)).Err
	}
	return ctx.CallWithContext(cctx, proto.method("SetCapabilities"), 0,
		uint32(capPreeditText|capFocus)).Err
}

// start makes s the live session and starts its signal reader. Main
// thread only.
func (c *Client) start(s *session) {
	c.sess = s
	if s.signals != nil {
		c.wg.Add(1)
		go c.readSignals(s)
	}
}

// lost reports whether there is no usable session: none was ever set up
// (a literal Client), or its transport is gone. Main thread only.
func (c *Client) lost() bool {
	s := c.sess
	return s == nil || s.ctx == nil || s.lost.Load()
}

// loseSession latches s lost and, the first time, clears the composition
// its engine held: that engine is gone and will never commit or clear
// it. Called on the main thread when a call fails and from s's reader
// when the connection closes.
//
// Only the first call acts. A session is always lost before a newer one
// replaces it (a redial starts only from a lost session, and adopt marks
// the old one lost too), so an old reader exiting after the swap returns
// here at once and never touches the new engine's preedit.
func (c *Client) loseSession(s *session) {
	if s == nil {
		return
	}
	// lost is set under mu, in the same critical section as the clear:
	// a reader's preedit write (sessionPreedit) checks lost under mu, so
	// it lands either before this clear or not at all. lost stays atomic
	// for the lock-free reads (lost(), the reader's fast path).
	c.mu.Lock()
	queued := false
	if !s.lost.Swap(true) {
		queued = c.dropPreeditLocked()
	}
	c.mu.Unlock()
	if queued {
		c.wakeLoop()
	}
}

// maybeRedial starts a background dial for a lost session unless one is
// running, the client is closed or the redial backoff has not run out.
// Main thread only. The backoff is set when the dial starts, not when it
// fails, so a daemon that stays down costs one dial per 1s, 2s, 4s ...
// 30s however often focus moves.
//
// Redialing is lazy, from FocusIn and presses, rather than the moment the
// loss is seen: a restarting daemon has usually not published its new
// address yet, and an eager dial would only spend the first backoff.
func (c *Client) maybeRedial() {
	if c.dial == nil || c.closed.Load() {
		return
	}
	now := c.clock()
	if c.dialing {
		if now.Sub(c.dialStarted) < dialTimeout || !c.abandonDial() {
			return
		}
	}
	if now.Before(c.redialAt) {
		return
	}
	c.redialAt = now.Add(backoffFor(c.redials))
	c.redials++
	c.startDial(now)
}

// startDial runs one dial on a goroutine of its own and parks the result
// for adoptPending. It spends no backoff: maybeRedial does that, and the
// startup dial must not delay the first redial (#1570). Main thread only,
// with no dial in flight.
func (c *Client) startDial(now time.Time) {
	c.dialing = true
	c.dialStarted = now
	dial := c.dial
	c.pendMu.Lock()
	gen := c.dialGen
	c.pendMu.Unlock()
	go func() {
		s, err := dial()
		if err != nil {
			s = nil
		}
		// Close sets closed and abandonDial bumps dialGen, both under
		// pendMu: either they see this session parked and close it, or
		// this sees them and does.
		c.pendMu.Lock()
		if c.closed.Load() || gen != c.dialGen {
			if gen != c.dialGen {
				c.stuck-- // an abandoned dial has come back
			}
			c.pendMu.Unlock()
			if s != nil {
				s.close()
			}
			return
		}
		c.pending, c.pendingErr, c.dialDone = s, err, true
		c.pendMu.Unlock()
		debugReconnect(err)
	}()
}

// abandonDial gives up on a dial that has run past dialTimeout. Each step
// of a dial has a deadline, so this is a backstop: a dial that did stick
// would block every later redial, and the client would stay on raw keysyms
// for good, the bug #1560 fixes.
// The stuck goroutine cannot be stopped; bumping dialGen makes it close
// whatever it gets instead of parking it.
//
// Each stuck dial holds a goroutine and a half-open socket until the
// daemon answers or drops it, so only one may be abandoned at a time:
// while one is still out, this refuses (returns false) and the current
// dial keeps its slot. A daemon that hangs every dial therefore costs at
// most two goroutines and two sockets, not one per dialTimeout. When the
// daemon is finally restarted or killed, the stuck socket closes, the
// goroutine returns and redials resume. Main thread only.
func (c *Client) abandonDial() bool {
	c.pendMu.Lock()
	// A dial that finished just now is not stuck: its result is parked
	// and the next adoptPending takes it. Abandoning it would count a
	// goroutine that never comes back as stuck, and block every later
	// abandon.
	if c.stuck > 0 || c.dialDone {
		c.pendMu.Unlock()
		return false
	}
	c.stuck++
	c.dialGen++
	parked := c.pending
	c.pending, c.dialDone = nil, false
	c.pendMu.Unlock()
	if parked != nil {
		parked.close()
	}
	c.dialing = false
	debugReconnect(errDialTimeout)
	return true
}

// adoptPending swaps in a session the redial goroutine has finished, if
// any. Every main-thread entry point calls it first, so the new session
// is in place before anything is sent. A refusal from an input method that
// never gave a session ends the redials. The goroutine does not wake the
// loop: the next key, focus change or drain is soon enough, and adopting
// right before a key means that key reaches the new engine. Main thread
// only.
func (c *Client) adoptPending() {
	if !c.dialing {
		return // the common case: no lock taken per key
	}
	c.pendMu.Lock()
	done, s, err := c.dialDone, c.pending, c.pendingErr
	c.dialDone, c.pending, c.pendingErr = false, nil, nil
	c.pendMu.Unlock()
	if !done {
		return
	}
	c.dialing = false
	if s != nil {
		c.adopt(s)
		return
	}
	// The input method refused the context outright with an error reply
	// (such as the portal's AccessDenied in a sandbox), so a redial would
	// only be refused again. Anything else (no input method yet, a
	// timeout, a lost transport, or a reply saying the context's owner is
	// gone) is a daemon not ready yet, which a redial can fix (#1570). A
	// client that once had a session keeps redialing.
	if c.sess == nil && isErrorReply(err) && !fatal(err) {
		c.dial = nil
	}
}

// adopt replaces the session with s and brings the new daemon up to
// date: a restarted daemon has never seen this context's focus or caret.
// Main thread only.
func (c *Client) adopt(s *session) {
	old := c.sess
	c.mu.Lock()
	// A composition the old engine held cannot be continued by the new
	// one. loseSession cleared it when the loss was seen, but a reader
	// still draining a half-broken socket may have queued another since.
	queued := c.dropPreeditLocked()
	c.abandoned = false
	c.mu.Unlock()
	if queued {
		c.wakeLoop()
	}
	if old != nil {
		old.lost.Store(true)
		old.close() // ends its reader; Close's wg.Wait still joins it
	}
	c.start(s)

	// A fresh engine: no press backoff. The redial backoff is kept until
	// a press succeeds on it (ProcessKey): a session that is adopted and
	// lost again at once (a daemon that answers every call with a
	// contextGone error) must not earn an immediate redial each time.
	c.failures, c.backoffs, c.retryAt = 0, 0, time.Time{}
	c.havePendingRect = false

	if c.focused {
		c.call("FocusIn")
		if c.haveLastRect {
			r := c.lastRect
			c.call("SetCursorLocation", r[0], r[1], r[2], r[3])
		}
	}
}

// Error replies that mean the input context no longer exists. On the
// session-bus path (fcitx5, the portal, IBus found by NameHasOwner) the
// connection is the bus itself, which outlives a daemon restart: it never
// closes, so the only sign of the restart is the bus or the new daemon
// answering for the old context path. No owner for the name gives
// ServiceUnknown or NameHasNoOwner; a new owner that never created the
// path gives UnknownObject, or UnknownMethod from GDBus, which reports an
// unregistered path as an unknown interface.
var contextGone = map[string]bool{
	"org.freedesktop.DBus.Error.ServiceUnknown": true,
	"org.freedesktop.DBus.Error.NameHasNoOwner": true,
	"org.freedesktop.DBus.Error.UnknownObject":  true,
	"org.freedesktop.DBus.Error.UnknownMethod":  true,
}

// setupLost reports whether SetCapabilities, sent while a session is
// being built, failed in a way that fails the dial. CreateInputContext
// has just succeeded, so the context exists: any error reply, even one
// fatal would read as context-gone (an implementation without
// SetCapabilities may answer UnknownMethod), is a refusal, and the engine
// falls back to its defaults. A timeout is a slow engine. Only a lost
// transport fails the dial.
func setupLost(err error) bool {
	if err == nil || errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, context.Canceled) {
		return false
	}
	return !isErrorReply(err)
}

// isErrorReply reports whether err is an error reply from the peer.
// godbus delivers one as a dbus.Error value; the pointer form is what its
// own constructors return, so both are accepted.
func isErrorReply(err error) bool {
	if _, ok := errors.AsType[dbus.Error](err); ok {
		return true
	}
	_, ok := errors.AsType[*dbus.Error](err)
	return ok
}

// fatal reports whether err means the session is gone. A timeout or
// cancellation is a slow engine and most error replies are a refused
// call; both leave the context usable. An error reply saying the context
// or its owner no longer exists (contextGone) is fatal, and so is
// anything that is not a reply at all (ErrClosed, a broken socket): no
// later call on this session can succeed.
//
// Every method the client calls is core InputContext API, so a live
// daemon has no reason to answer UnknownMethod. If one did, the client
// would redial on each key; the redial backoff, which only a press that
// succeeds resets, keeps that to one dial per backoff.
func fatal(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return false
	}
	// godbus delivers an error reply as a dbus.Error value; the pointer
	// form is what its own constructors return, so accept both.
	if errVal, ok := errors.AsType[dbus.Error](err); ok {
		return contextGone[errVal.Name]
	}
	if errPtr, ok := errors.AsType[*dbus.Error](err); ok {
		return contextGone[errPtr.Name]
	}
	return true
}
