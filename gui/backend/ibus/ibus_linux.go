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
type Client struct {
	conn *dbus.Conn
	ctx  dbus.BusObject
	wake func()

	signals chan *dbus.Signal
	wg      sync.WaitGroup // readSignals, joined by Close

	mu    sync.Mutex
	queue []Event
	// last preedit, replayed by ShowPreeditText
	preedit       string
	preeditCursor int32
	preeditSelLen int32

	// disabled latches when the transport is lost: the connection was
	// closed or broke, which no retry can mend. A slow or refused call is
	// not a lost transport and never latches (#1556): latching on a
	// timeout killed the input method for the window's life while the
	// engine still held a live composition. Dropping back to the raw
	// keysym path keeps plain typing working, which is the behaviour that
	// must never regress.
	disabled atomic.Bool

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
	// still go through. Read by readSignals, hence atomic.
	abandoned atomic.Bool

	// now replaces time.Now when set, so tests can step past the
	// backoff. Nil in production; read it through clock.
	now func() time.Time
}

// New connects to an input method and creates an input context for it.
// It returns nil when no input method is reachable, which is the normal
// case on a system without one; the caller then keeps decoding keysyms
// directly.
//
// wake is called from a D-Bus goroutine whenever events are queued. It
// must be safe off the main thread and should make the event loop come
// round to Drain.
func New(clientName string, wake func()) *Client {
	conn, dest := connect()
	if conn == nil {
		return nil
	}

	var ctxPath dbus.ObjectPath
	err := conn.Object(dest, pathBus).
		Call(ifaceBus+".CreateInputContext", 0, clientName).
		Store(&ctxPath)
	if err != nil {
		_ = conn.Close()
		return nil
	}

	c := &Client{
		conn:    conn,
		ctx:     conn.Object(dest, ctxPath),
		wake:    wake,
		signals: make(chan *dbus.Signal, 32),
	}

	// A failed match rule is not fatal on a direct peer connection,
	// where signals arrive regardless.
	_ = conn.AddMatchSignal(
		dbus.WithMatchObjectPath(ctxPath),
		dbus.WithMatchInterface(ifaceContext),
	)
	conn.Signal(c.signals)
	c.wg.Add(1)
	go c.readSignals()

	c.call("SetCapabilities", uint32(capPreeditText|capFocus))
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
	if c == nil || c.disabled.Load() || c.ctx == nil {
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
	call := c.ctx.CallWithContext(ctx, method, 0, keyval, keycode, state)
	if call.Err != nil {
		return c.pressFailed(method, start, call.Err)
	}
	// The call went through, so the transport and the engine are both
	// alive whatever the reply's shape: a malformed one is treated as
	// "not consumed" but is no reason to back off.
	c.failures, c.backoffs = 0, 0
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
		c.disabled.Store(true)
		debugCallFailure(method, elapsed, err, "transport lost; disabled")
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
	c.abandoned.Store(true)
	debugCallFailure(method, elapsed, err, "backing off")
	// Reset in every case: with no preedit, the caller types this key
	// and a late composition from it would repeat the letter (as for the
	// failures above); with one, keys bypass the engine during the
	// backoff and would land in it. Reset is best effort, since the
	// engine may be what is stuck.
	c.call("Reset")
	if composing {
		// The empty preedit tells the caller to stop drawing the
		// abandoned composition. The key that started the backoff then
		// falls through to the caller like every key after it.
		c.setPreedit("", 0, 0)
	}
	return false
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
	c.call("ProcessKeyEvent", keyval, keycode, state|releaseMask)
}

// FocusIn tells the input method this context is now active. It also
// ends any backoff: focusing a text field is the user asking for the
// input method, so the next press tries it again at once.
func (c *Client) FocusIn() {
	if c == nil {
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
	c.abandoned.Store(false)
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
	c.call("Reset")
	c.call("FocusOut")
}

// SetCursorLocation reports the caret rect in root window pixels so the
// candidate window can anchor to it.
func (c *Client) SetCursorLocation(x, y, w, h int32) {
	if c == nil {
		return
	}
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
// It waits for the signal goroutine to exit before returning: wake is
// called from that goroutine, and the caller tears down the resources
// it touches (the X wake connection) right after this returns, so no
// wake may be in flight.
func (c *Client) Close() {
	if c == nil {
		return
	}
	// Destroy goes out before the latch: call is a no-op on a latched
	// client, so the old order never sent it. It asks for no reply, so
	// Close does not wait on the engine either.
	c.call("Destroy")
	c.disabled.Store(true)
	// A Client built as a literal (tests) has no connection.
	if c.conn != nil {
		_ = c.conn.Close()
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
// backing off only Reset and Destroy go out; they are rare (focus
// changes, close) and needed to abandon a composition. Everything else
// is dropped: the engine is not being offered keys, so releases mean
// nothing to it, and SetCursorLocation keeps its rect for later.
//
// A send that fails does so before Go returns, so its error is already
// in done: a closed connection or a broken socket latches here. Reading
// it from the channel, not from the returned Call, is what makes it safe
// against the reader goroutine finishing the call at the same time.
func (c *Client) call(method string, args ...any) {
	if c == nil || c.disabled.Load() || c.ctx == nil {
		return
	}
	if c.backingOff() && method != "Reset" && method != "Destroy" {
		return
	}
	done := make(chan *dbus.Call, 1)
	ctx, cancel := context.WithCancel(context.Background())
	c.ctx.GoWithContext(ctx, ifaceContext+"."+method, 0, done, args...)
	var err error
	select {
	case finished := <-done:
		err = finished.Err
	default: // sent; the reply, if any, lands in done and is dropped
	}
	cancel()
	if err != nil && fatal(err) {
		c.disabled.Store(true)
		debugCallFailure(method, 0, err, "transport lost; disabled")
	}
}

// backingOff reports whether presses are currently skipping the engine.
func (c *Client) backingOff() bool {
	return !c.retryAt.IsZero() && c.clock().Before(c.retryAt)
}

// fatal reports whether err means the transport is gone. A timeout or
// cancellation is a slow engine and an error reply is a refused call;
// both leave the connection usable. Anything else (ErrClosed, a broken
// socket) means no later call can succeed.
func fatal(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return false
	}
	// godbus delivers an error reply as a dbus.Error value; the pointer
	// form is what its own constructors return, so accept both.
	var errVal dbus.Error
	var errPtr *dbus.Error
	return !errors.As(err, &errVal) && !errors.As(err, &errPtr)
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

// readSignals translates input-method signals into queued events. It
// exits when the connection closes, which godbus signals by closing the
// channel; that also latches the client off.
func (c *Client) readSignals() {
	defer c.wg.Done()
	for sig := range c.signals {
		switch sig.Name {
		case ifaceContext + ".UpdatePreeditText",
			ifaceContext + ".UpdatePreeditTextWithMode":
			debugDumpPreedit(sig.Body)
			if c.abandoned.Load() {
				continue // a late update for the dropped composition
			}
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
			c.setPreedit(text, int32(cursor), int32(selLen))

		case ifaceContext + ".ShowPreeditText":
			if c.abandoned.Load() {
				continue
			}
			c.mu.Lock()
			text, cursor, selLen := c.preedit, c.preeditCursor, c.preeditSelLen
			c.mu.Unlock()
			c.push(Event{
				Kind: KindPreedit, Text: text,
				Cursor: cursor, SelLen: selLen,
			})

		case ifaceContext + ".HidePreeditText":
			c.setPreedit("", 0, 0)

		case ifaceContext + ".CommitText":
			if len(sig.Body) == 0 {
				continue
			}
			text, ok := decodeText(sig.Body[0])
			if !ok || text == "" {
				continue
			}
			// The preedit is consumed by the commit; clear it first so
			// the caller never renders both.
			c.setPreedit("", 0, 0)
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
	c.disabled.Store(true)
}

// setPreedit caches the preedit for ShowPreeditText to replay and queues
// it for the caller. The clause range is cached with the text: replaying
// without it would drop the clause highlight on every show.
func (c *Client) setPreedit(text string, cursor, selLen int32) {
	c.mu.Lock()
	c.preedit = text
	c.preeditCursor = cursor
	c.preeditSelLen = selLen
	c.mu.Unlock()
	c.push(Event{
		Kind: KindPreedit, Text: text,
		Cursor: cursor, SelLen: selLen,
	})
}

// push queues an event and wakes the event loop. A latched-off client
// stops queueing, and a stalled loop must not grow the queue without
// bound, so both are defended here rather than at the call sites.
func (c *Client) push(e Event) {
	c.mu.Lock()
	if c.disabled.Load() {
		c.mu.Unlock()
		return
	}
	if len(c.queue) >= queueLimit {
		// Full. Preedit is transient state, so an incoming preedit is
		// dropped outright and a commit evicts the oldest preedit
		// instead of being lost. If nothing is evictable the new event
		// is dropped too: the queue must never grow past the bound.
		if e.Kind == KindPreedit {
			c.mu.Unlock()
			return
		}
		for i := range c.queue {
			if c.queue[i].Kind == KindPreedit {
				copy(c.queue[i:], c.queue[i+1:])
				c.queue = c.queue[:len(c.queue)-1]
				break
			}
		}
		if len(c.queue) >= queueLimit {
			c.mu.Unlock()
			return
		}
	}
	c.queue = append(c.queue, e)
	c.mu.Unlock()
	if c.wake != nil {
		c.wake()
	}
}

// Drain appends the queued events to dst and returns it. The queue's
// backing array is reused, so callers should pass a scratch slice back
// each time to keep this allocation-free. Main thread only.
func (c *Client) Drain(dst []Event) []Event {
	if c == nil {
		return dst
	}
	c.mu.Lock()
	dst = append(dst, c.queue...)
	c.queue = c.queue[:0]
	c.mu.Unlock()
	return dst
}
