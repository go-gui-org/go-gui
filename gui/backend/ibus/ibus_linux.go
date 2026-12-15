//go:build linux

package ibus

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	ifaceBus     = "org.freedesktop.IBus"
	ifaceContext = "org.freedesktop.IBus.InputContext"

	nameDirect = "org.freedesktop.IBus"
	namePortal = "org.freedesktop.portal.IBus"
	pathBus    = "/org/freedesktop/IBus"

	// IBus capability bits. Only preedit and focus are claimed: go-gui
	// renders the preedit itself but has no candidate-list UI, so the
	// lookup-table, auxiliary-text and property bits are deliberately
	// left unset and the IME panel keeps drawing its own candidate
	// window. Surrounding text is not implemented either.
	capPreeditText = 1 << 0
	capFocus       = 1 << 3

	// IBusModifierType release bit, set on the state word so the engine
	// can tell key release from key press.
	releaseMask = 1 << 30

	// A key press must not stall the frame, but an engine is allowed to
	// be slow now and then: rime routinely answers in 10-70ms and spikes
	// past that while it loads a dictionary or writes user data (#1556).
	// A timeout is therefore transient, not fatal; failLimit and
	// failBackoff bound what a daemon that stays slow can cost.
	callTimeout = 200 * time.Millisecond

	// After failLimit consecutive key presses fail without the transport
	// being lost, presses skip the input method for failBackoff. The
	// first press after the backoff is a single probe: if it fails too,
	// the backoff starts again at once and doubles, up to maxBackoff. A
	// daemon that stays hung therefore costs failLimit stalled keys, then
	// one per backoff (1s, 2s, 4s ... 30s), never a stall on every key. A
	// press that succeeds, or a FocusIn, starts the count over.
	failLimit   = 3
	failBackoff = time.Second
	maxBackoff  = 30 * time.Second

	// queueLimit bounds the queue when the event loop stalls. Preedit
	// updates are transient state the engine resends on the next key,
	// so they are the first thing dropped; a commit is never discarded
	// while an old preedit can be evicted instead.
	queueLimit = 256

	// setupTimeout bounds CreateInputContext and SetCapabilities while a
	// session is being built. Both run off the main thread on a redial,
	// so this only caps how long a half-alive daemon can hold the redial
	// goroutine (and, at startup, New).
	setupTimeout = time.Second
)

// Kind classifies an event produced by the input method.
type Kind int

const (
	// KindPreedit carries an updated (possibly empty) preedit string.
	KindPreedit Kind = iota
	// KindCommit carries text the input method has committed.
	KindCommit
	// KindForwardKey carries a key the engine declined after all.
	KindForwardKey
)

// Event is one input-method result, queued for the main thread.
type Event struct {
	Text                   string
	Cursor, SelLen         int32
	Keyval, Keycode, State uint32
	Kind                   Kind
}

// Client is an IBus input context. A nil *Client is inert: every method
// is safe to call on it, so callers need only the one nil check that
// distinguishes "no input method on this system" from "have one".
//
// While its session is lost the client drops back to the raw keysym path,
// which keeps plain typing working: the behaviour that must never
// regress. FocusIn and key presses then redial in the background and the
// next main-thread call adopts the new session (#1560).
type Client struct {
	// sess is the live session; main thread only. nil on a client built
	// as a literal, which is then inert.
	sess *session
	wake func()

	wg sync.WaitGroup // every readSignals ever started; joined by Close

	mu    sync.Mutex
	queue []Event
	// last preedit, replayed by ShowPreeditText
	preedit       string
	preeditCursor int32
	preeditSelLen int32

	// closed is set when Close starts. Nothing is queued after it, so no
	// wake can be in flight once Close returns.
	closed atomic.Bool

	// dial builds a new session; nil means the client never redials (a
	// literal Client in tests must not reach the developer's daemon). New
	// sets it to dialSession. It runs on the redial goroutine.
	dial func() (*session, error)

	// Redial state, main thread only. A daemon that stays down costs one
	// off-thread dial per backoffFor(redials), never one per focus change.
	dialing     bool      // a redial goroutine is running or its result unread
	dialStarted time.Time // when it started; see abandonDial
	redials     int       // consecutive failed redials; sizes the next wait
	redialAt    time.Time // no redial starts before this

	// The redial goroutine's handoff, guarded by pendMu. dialDone says it
	// has finished; pending is its session, nil when the dial failed.
	// dialGen counts abandoned dials: a goroutine whose generation is
	// stale closes its session instead of parking it.
	pendMu   sync.Mutex
	dialDone bool
	pending  *session
	dialGen  uint64
	stuck    int // abandoned dials still running; see abandonDial

	// What a new session is told on adoption, since a restarted daemon has
	// never seen this context: whether a text field has focus and the last
	// caret rect reported while it had. Main thread only.
	focused      bool
	lastRect     [4]int32
	haveLastRect bool

	// Backoff state for a daemon that keeps failing presses; see
	// failLimit. ProcessKey and FocusIn both run on the main thread, so
	// these need no lock.
	failures int       // consecutive failed presses
	backoffs int       // consecutive backoffs; sizes the next one
	retryAt  time.Time // presses skip the engine until then

	// A caret rect dropped during a backoff. The X11 caller sends a rect
	// only when it changes, so a dropped one would never be resent; it
	// goes out when the backoff ends instead. Main thread only.
	pendingRect     [4]int32
	havePendingRect bool

	// abandoned is set when a backoff drops the composition, and cleared
	// when the engine is offered a key again (the probe press, FocusIn).
	// While set, preedit updates from the engine are ignored: a late one
	// would otherwise redraw the composition the backoff dropped. Commits
	// still go through. Guarded by mu, together with the preedit and the
	// queue: the check, the preedit write and the queueing are one step,
	// so an update that readSignals is already handling when a backoff
	// starts either lands before the backoff's clear or not at all.
	abandoned bool

	// afterPreeditCheck, when set, runs in enginePreedit between the
	// abandoned check and the write, so a test can start a backoff in
	// exactly that window. Nil in production.
	afterPreeditCheck func()

	// now replaces time.Now when set, so tests can step past the
	// backoff. Nil in production; read it through clock.
	now func() time.Time
}

// New connects to an input method and creates an input context for it.
// It returns nil when no input method is reachable, which is the normal
// case on a system without one; the caller then keeps decoding keysyms
// directly.
//
// An input method that was found but did not finish setting up (a
// daemon still starting at login can miss setupTimeout) is not "none":
// New then returns a client whose session is lost, so the first FocusIn
// or key redials it in the background like any lost session. One that
// refused the input context with an error reply returns nil.
//
// wake is called from a D-Bus goroutine whenever events are queued. It
// must be safe off the main thread and should make the event loop come
// round to Drain.
func New(clientName string, wake func()) *Client {
	// A redial runs discovery again from scratch: a restarted daemon may
	// publish a new socket address, or another IM framework may now own
	// the bus name.
	return newClient(wake, func() (*session, error) { return dialSession(clientName) })
}

// newClient is New with the dial injected, so tests can drive startup.
func newClient(wake func(), dial func() (*session, error)) *Client {
	s, err := dial()
	// No input method, or one that refused the context outright (an error
	// reply such as the portal's AccessDenied in a sandbox): no client,
	// as before #1560; a redial would only be refused again. A timeout or
	// a lost transport, or a reply saying the context's owner is gone, is
	// a daemon not ready yet, which a redial can fix.
	if errors.Is(err, errNoInputMethod) || (isErrorReply(err) && !fatal(err)) {
		return nil
	}
	c := &Client{wake: wake, dial: dial}
	if err != nil {
		debugReconnect(err)
		return c // no session: lost() until a redial succeeds
	}
	c.start(s)
	return c
}

// connect finds an input method and returns a private connection to it
// along with the bus name to address. The connection is always private
// so Close cannot disturb the shared session bus used by atspi and sni.
func connect() (*dbus.Conn, string) {
	if addr := os.Getenv("IBUS_ADDRESS"); addr != "" {
		if conn := dialPrivate(addr); conn != nil {
			return conn, nameDirect
		}
	}
	if addr := socketAddress(); addr != "" {
		if conn := dialPrivate(addr); conn != nil {
			return conn, nameDirect
		}
	}
	// fcitx5 owns org.freedesktop.IBus on the session bus; the portal
	// name is what a sandboxed session sees.
	conn, err := dbus.SessionBusPrivate()
	if err != nil {
		return nil, ""
	}
	if err = conn.Auth(nil); err != nil {
		_ = conn.Close()
		return nil, ""
	}
	if err = conn.Hello(); err != nil {
		_ = conn.Close()
		return nil, ""
	}
	for _, name := range []string{nameDirect, namePortal} {
		var has bool
		if e := conn.BusObject().Call(
			"org.freedesktop.DBus.NameHasOwner", 0, name,
		).Store(&has); e == nil && has {
			return conn, name
		}
	}
	_ = conn.Close()
	return nil, ""
}

func dialPrivate(addr string) *dbus.Conn {
	conn, err := dbus.Dial(addr)
	if err != nil {
		return nil
	}
	if err = conn.Auth(nil); err != nil {
		_ = conn.Close()
		return nil
	}
	if err = conn.Hello(); err != nil {
		_ = conn.Close()
		return nil
	}
	return conn
}

// socketAddress reads the address ibus-daemon publishes under the user
// config directory. The file outlives the daemon, so the recorded pid
// is checked before its address is trusted.
func socketAddress() string {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(home, ".config")
	}
	dir = filepath.Join(dir, "ibus", "bus")

	id := machineID()
	if id == "" {
		return ""
	}
	// The exact name encodes the display, which is reconstructed the
	// same way ibus does it. Globbing covers the cases where that
	// reconstruction disagrees (a renamed host, IBUS_DISPLAY set for
	// the daemon but not for us).
	// These are ibus socket filenames, not widget IDs.
	names := []string{id + "-" + displaySuffix()} // ergonomics-audit:not-an-id
	pattern := id + "-*"                          // ergonomics-audit:not-an-id
	if matches, err := filepath.Glob(filepath.Join(dir, pattern)); err == nil {
		for _, m := range matches {
			names = append(names, filepath.Base(m))
		}
	}
	for _, name := range names {
		if addr := readSocketFile(filepath.Join(dir, name)); addr != "" {
			return addr
		}
	}
	return ""
}

func readSocketFile(path string) string {
	// #nosec G304 — path is the caller's own ibus config dir joined with
	// a name that came from globbing that same dir; no external input.
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var addr string
	alive := false
	for line := range strings.SplitSeq(string(data), "\n") {
		switch key, val, _ := strings.Cut(strings.TrimSpace(line), "="); key {
		case "IBUS_ADDRESS":
			addr = val
		case "IBUS_DAEMON_PID":
			pid, err2 := strconv.Atoi(val)
			alive = err2 == nil && pid > 0 && syscall.Kill(pid, 0) == nil
		}
	}
	if !alive {
		return ""
	}
	return addr
}

func machineID() string {
	for _, p := range []string{"/etc/machine-id", "/var/lib/dbus/machine-id"} {
		// #nosec G304 — p iterates two compile-time constants.
		if data, err := os.ReadFile(p); err == nil {
			if id := strings.TrimSpace(string(data)); id != "" {
				return id
			}
		}
	}
	return ""
}

// displaySuffix rebuilds the "<host>-<number>" part of the socket file
// name from DISPLAY, matching ibus_get_socket_path.
func displaySuffix() string {
	disp := os.Getenv("IBUS_DISPLAY")
	if disp == "" {
		disp = os.Getenv("DISPLAY")
	}
	host, rest, found := strings.Cut(disp, ":")
	if !found {
		return "unix-0"
	}
	if host == "" {
		host = "unix"
	}
	num, _, _ := strings.Cut(rest, ".")
	if num == "" {
		num = "0"
	}
	return host + "-" + num
}

// --- input context ---

// ProcessKey offers a key to the input method and reports whether it was
// consumed. A consumed key must not also be handled by the caller: the
// engine owns navigation and editing keys while a composition is live.
//
// A press is the one call that waits for its reply, because the answer
// decides whether the caller types the key itself. When that reply does
// not come in time the engine may still act on the key: its commit and
// preedit arrive later as signals, which keep being queued. What the
// caller does meanwhile follows the composition state:
//
//   - a live preedit means the engine owns the keys, so the press is
//     reported consumed rather than typed as a stray Latin letter into
//     the middle of a composition;
//   - with no preedit the press is reported unconsumed, so plain typing
//     keeps working however the input method behaves.
func (c *Client) ProcessKey(keyval, keycode, state uint32) bool {
	if c == nil {
		return false
	}
	c.adoptPending()
	if c.lost() {
		// Typing in a field that kept focus across a daemon restart must
		// recover too, not only a refocus; maybeRedial rate-limits it.
		c.maybeRedial()
		return false
	}
	if !c.retryAt.IsZero() {
		if c.clock().Before(c.retryAt) {
			// Backing off a daemon that keeps failing; see failLimit.
			return false
		}
		c.endBackoff()
	}
	start := c.clock()
	ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
	defer cancel()

	method := ifaceContext + ".ProcessKeyEvent"
	call := c.sess.ctx.CallWithContext(ctx, method, 0, keyval, keycode, state)
	if call.Err != nil {
		return c.pressFailed(method, start, call.Err)
	}
	// The call went through, so the transport and the engine are both
	// alive whatever the reply's shape: a malformed one is treated as
	// "not consumed" but is no reason to back off. It also proves the
	// session works, which is what ends the redial backoff (see adopt).
	c.failures, c.backoffs = 0, 0
	c.redials, c.redialAt = 0, time.Time{}
	var consumed bool
	if err := call.Store(&consumed); err != nil {
		debugCallFailure(method, c.clock().Sub(start), err, "reply ignored")
		return false
	}
	return consumed
}

// pressFailed handles a ProcessKeyEvent that got no usable reply and
// returns what ProcessKey reports to its caller.
func (c *Client) pressFailed(method string, start time.Time, err error) bool {
	elapsed := c.clock().Sub(start)
	if fatal(err) {
		c.loseSession(c.sess)
		debugCallFailure(method, elapsed, err, "transport lost; redial on next focus or key")
		return false
	}
	c.mu.Lock()
	composing := c.preedit != ""
	c.mu.Unlock()

	c.failures++
	if c.failures < failLimit {
		debugCallFailure(method, elapsed, err, "retrying on next key")
		if !composing {
			// The caller types this key itself, but the engine still has
			// the press and may act on it late: a composition it starts
			// would repeat the letter already typed. Reset goes out on the
			// same connection after the press, so the engine drops that
			// composition and the raw letter is the only copy. A key the
			// engine commits outright (CJK punctuation) cannot be taken
			// back this way; that rarer double is accepted over losing
			// the key.
			c.call("Reset")
		}
		return composing
	}
	// Keep failures at the limit rather than clearing it: the probe press
	// after this backoff then backs off again on its own if it fails,
	// instead of granting a hung daemon failLimit fresh stalls.
	c.failures = failLimit - 1
	c.retryAt = c.clock().Add(backoffFor(c.backoffs))
	c.backoffs++
	debugCallFailure(method, elapsed, err, "backing off")
	// Reset in every case: with no preedit, the caller types this key
	// and a late composition from it would repeat the letter (as for the
	// failures above); with one, keys bypass the engine during the
	// backoff and would land in it. Reset is best effort, since the
	// engine may be what is stuck.
	c.call("Reset")
	c.abandon()
	return false
}

// abandon starts ignoring the engine's preedit updates and clears a live
// composition, in one step under mu (see abandoned). The empty preedit
// tells the caller to stop drawing it; the key that started the backoff
// then falls through to the caller like every key after it.
func (c *Client) abandon() {
	c.mu.Lock()
	c.abandoned = true
	queued := c.dropPreeditLocked()
	c.mu.Unlock()
	if queued {
		c.wakeLoop()
	}
}

// backoffFor returns the length of backoff number n (from 0):
// failBackoff doubled n times, capped at maxBackoff.
func backoffFor(n int) time.Duration {
	d := failBackoff
	for range n {
		if d >= maxBackoff/2 {
			return maxBackoff
		}
		d *= 2
	}
	return d
}

// ProcessKeyRelease offers a key release to the input method. Releases
// never suppress the caller's own handling, so nothing waits for the
// engine's answer: the release is sent without asking for a reply and
// the frame never stalls on it.
func (c *Client) ProcessKeyRelease(keyval, keycode, state uint32) {
	if c == nil {
		return
	}
	c.adoptPending()
	c.call("ProcessKeyEvent", keyval, keycode, state|releaseMask)
}

// FocusIn tells the input method this context is now active. It also
// ends any backoff: focusing a text field is the user asking for the
// input method, so the next press tries it again at once. On a lost
// session it starts a redial instead (#1560); the focus is replayed to
// the new daemon when it is adopted.
func (c *Client) FocusIn() {
	if c == nil {
		return
	}
	// Adopt before recording the focus: adopt replays the focus state the
	// old daemon had, and this call then sends the new one.
	c.adoptPending()
	c.focused = true
	if c.lost() {
		c.maybeRedial()
		return
	}
	c.failures, c.backoffs = 0, 0
	c.endBackoff()
	c.call("FocusIn")
}

// endBackoff offers the engine keys again: it accepts the engine's
// preedit updates once more and sends the caret rect the backoff held
// back, so the candidate window anchors right for the next key.
func (c *Client) endBackoff() {
	c.retryAt = time.Time{}
	c.mu.Lock()
	c.abandoned = false
	c.mu.Unlock()
	if c.havePendingRect {
		c.havePendingRect = false
		r := c.pendingRect
		c.call("SetCursorLocation", r[0], r[1], r[2], r[3])
	}
}

// FocusOut abandons any live composition and tells the input method
// this context is no longer active. The reset comes first so a
// half-composed string cannot survive the focus change.
func (c *Client) FocusOut() {
	if c == nil {
		return
	}
	c.adoptPending()
	// Nothing to replay after this: the next field reports its own rect.
	c.focused, c.haveLastRect = false, false
	c.call("Reset")
	c.call("FocusOut")
}

// SetCursorLocation reports the caret rect in root window pixels so the
// candidate window can anchor to it.
func (c *Client) SetCursorLocation(x, y, w, h int32) {
	if c == nil {
		return
	}
	c.adoptPending()
	// Kept whatever happens to the send below: the X11 caller sends a rect
	// only when it changes, so a new daemon gets it from here on adoption.
	c.lastRect, c.haveLastRect = [4]int32{x, y, w, h}, true
	if c.backingOff() {
		// call would drop it; keep the latest for endBackoff.
		c.pendingRect = [4]int32{x, y, w, h}
		c.havePendingRect = true
		return
	}
	// This rect supersedes any held one. Without this, a rect sent after
	// the backoff expired but before the probe press would be followed by
	// the older held rect when endBackoff runs, and the X11 caller does not
	// resend an unchanged rect to correct it.
	c.havePendingRect = false
	c.call("SetCursorLocation", x, y, w, h)
}

// Close destroys the input context and drops the connection.
//
// It waits for every signal goroutine to exit before returning: wake is
// called from them, and the caller tears down the resources it touches
// (the X wake connection) right after this returns, so no wake may be in
// flight. A redial goroutine never calls wake, so Close does not wait for
// one that is still dialing: it closes its own session when it sees
// closed.
func (c *Client) Close() {
	if c == nil {
		return
	}
	c.pendMu.Lock()
	c.closed.Store(true) // stops queueing, wakes and further redials
	parked := c.pending
	c.pending = nil
	c.pendMu.Unlock()
	if parked != nil {
		parked.close()
	}
	// Destroy goes out before the latch: call is a no-op on a lost
	// session, so the opposite order never sent it. It asks for no reply,
	// so Close does not wait on the engine either.
	c.call("Destroy")
	if s := c.sess; s != nil {
		s.lost.Store(true)
		s.close() // a session built as a literal (tests) has no connection
	}
	c.wg.Wait()
}

// call sends a fire-and-forget input-context method: the frame never
// waits on the engine's answer. Messages share one connection and go out
// in order, so a release or caret move still reaches the engine after
// the press that preceded it.
//
// A reply is still asked for, and dropped. godbus frees a method call's
// serial only when its reply (or error) arrives; a call sent with
// FlagNoReplyExpected never gets one, so each would leave an entry in
// the connection's serial table for the connection's life. Cancelling
// the context right after the send stops godbus tracking the call (its
// watcher goroutine exits) while the serial is still freed when the
// reply comes.
//
// The write itself is synchronous: godbus writes to the socket on the
// caller's goroutine with no timeout. During a backoff the daemon may
// have stopped reading, and every release would then fill the socket
// buffer until a later write blocks the main thread for good. So while
// backing off only Reset, FocusOut and Destroy go out. They are rare
// (focus changes, close), and each carries state the engine must not
// miss: Reset abandons a composition, and FocusOut is how the engine
// learns no text field has focus. The X11 backend offers every key press
// to the engine and relies on that focus state, so a FocusOut lost here
// would let the engine consume keys meant for a list or a shortcut once
// the backoff ends. Everything else is dropped: the engine is not being
// offered keys, so releases mean nothing to it, and SetCursorLocation
// keeps its rect for later. (FocusIn ends the backoff before it sends.)
//
// A send that fails does so before Go returns, so its error is already
// in done: a closed connection or a broken socket latches here. Reading
// it from the channel, not from the returned Call, is what makes it safe
// against the reader goroutine finishing the call at the same time.
func (c *Client) call(method string, args ...any) {
	if c == nil || c.lost() {
		return
	}
	if c.backingOff() && method != "Reset" && method != "FocusOut" && method != "Destroy" {
		return
	}
	done := make(chan *dbus.Call, 1)
	ctx, cancel := context.WithCancel(context.Background())
	c.sess.ctx.GoWithContext(ctx, ifaceContext+"."+method, 0, done, args...)
	var err error
	select {
	case finished := <-done:
		err = finished.Err
	default: // sent; the reply, if any, lands in done and is dropped
	}
	cancel()
	if err != nil && fatal(err) {
		c.loseSession(c.sess)
		debugCallFailure(method, 0, err, "transport lost; redial on next focus or key")
	}
}

// backingOff reports whether presses are currently skipping the engine.
func (c *Client) backingOff() bool {
	return !c.retryAt.IsZero() && c.clock().Before(c.retryAt)
}

// clock returns the current time: the injected clock when set, else
// time.Now.
func (c *Client) clock() time.Time {
	if c.now == nil {
		return time.Now()
	}
	return c.now()
}

// --- signals ---

// readSignals translates s's input-method signals into queued events. It
// exits when the connection closes, which godbus signals by closing the
// channel; that loses the session, and the next FocusIn or press redials.
func (c *Client) readSignals(s *session) {
	defer c.wg.Done()
	for sig := range s.signals {
		// A lost session's engine is gone, and the preedit may already
		// belong to a newer session's engine. Signals still buffered from
		// the old connection must not redraw the dead composition (loss
		// and adopt both cleared it) or wipe the new one, so its preedit
		// state is dropped. Its commits and forwarded keys still go out:
		// they are text and keys the user typed. A session is always lost
		// before a newer one replaces it, so this covers the swap too.
		//
		// The check here is only a fast path. The one that counts is made
		// under mu with each write (sessionPreedit), since lost can be set
		// between this load and the write.
		if s.lost.Load() && preeditSignal(sig.Name) {
			continue
		}
		switch sig.Name {
		case ifaceContext + ".UpdatePreeditText",
			ifaceContext + ".UpdatePreeditTextWithMode":
			debugDumpPreedit(sig.Body)
			p, ok := decodePreedit(sig.Body)
			if !ok {
				continue
			}
			text := p.text
			if !p.visible {
				text = ""
			}
			// The clause is read from the attributes rather than
			// cursorPos: the cursor gives at best the clause start and
			// never its length, and the range is what IBus actually
			// specifies. Fall back to the cursor when no clause is
			// marked, which is what plain unconverted typing sends.
			cursor, selLen := p.cursor, uint32(0)
			if p.selEnd > p.selStart {
				cursor, selLen = p.selStart, p.selEnd-p.selStart
			}
			//nolint:gosec // clamped in gui.imeUpdate
			c.sessionEnginePreedit(s, text, int32(cursor), int32(selLen))

		case ifaceContext + ".ShowPreeditText":
			c.mu.Lock()
			queued := false
			if !c.abandoned && !s.lost.Load() {
				queued = c.pushLocked(Event{
					Kind: KindPreedit, Text: c.preedit,
					Cursor: c.preeditCursor, SelLen: c.preeditSelLen,
				})
			}
			c.mu.Unlock()
			if queued {
				c.wakeLoop()
			}

		case ifaceContext + ".HidePreeditText":
			c.sessionPreedit(s, "", 0, 0)

		case ifaceContext + ".CommitText":
			if len(sig.Body) == 0 {
				continue
			}
			text, ok := decodeText(sig.Body[0])
			if !ok || text == "" {
				continue
			}
			// The preedit is consumed by the commit; clear it first so
			// the caller never renders both. Not for a lost session: the
			// preedit then belongs to no engine of this commit (see
			// above), which sessionPreedit checks under mu.
			c.sessionPreedit(s, "", 0, 0)
			c.push(Event{Kind: KindCommit, Text: text})

		case ifaceContext + ".ForwardKeyEvent":
			keyval, keycode, state, ok := decodeForwardKey(sig.Body)
			if !ok || state&releaseMask != 0 {
				continue
			}
			c.push(Event{
				Kind:   KindForwardKey,
				Keyval: keyval, Keycode: keycode, State: state,
			})
		}
	}
	c.loseSession(s)
}

// preeditSignal reports whether name is a signal that only changes the
// preedit state, which a lost session's reader drops.
func preeditSignal(name string) bool {
	switch name {
	case ifaceContext + ".UpdatePreeditText",
		ifaceContext + ".UpdatePreeditTextWithMode",
		ifaceContext + ".ShowPreeditText",
		ifaceContext + ".HidePreeditText":
		return true
	}
	return false
}
