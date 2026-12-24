//go:build linux

// Package atspi provides AT-SPI2 accessibility bridge for Linux.
package atspi

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/sessionbus"
	"github.com/godbus/dbus/v5"
)

const (
	busName     = "org.a11y.Bus"
	busPath     = "/org/a11y/bus"
	busIface    = "org.a11y.Bus"
	registryBus = "org.a11y.atspi.Registry"
	socketIface = "org.a11y.atspi.Socket"

	ifaceAccessible  = "org.a11y.atspi.Accessible"
	ifaceComponent   = "org.a11y.atspi.Component"
	ifaceAction      = "org.a11y.atspi.Action"
	ifaceValue       = "org.a11y.atspi.Value"
	ifaceApplication = "org.a11y.atspi.Application"
	ifaceEventObject = "org.a11y.atspi.Event.Object"
	ifaceEventWindow = "org.a11y.atspi.Event.Window"

	// rootPath is the standard path of an application's root object. libatspi
	// treats it specially, so it must not differ. The registry's desktop object
	// has the same path on its own bus name.
	rootPath  = "/org/a11y/atspi/accessible/root"
	framePath = "/org/gui/a11y/frame"
	nullPath  = "/org/a11y/atspi/null"

	// setupTimeout bounds the whole setup. It runs off the main thread, so
	// a long limit is harmless, and it must exceed the 25 s the bus allows
	// for starting org.a11y.Bus.
	setupTimeout = 30 * time.Second
)

// Object numbers. A node object is numbered index*roleSlots+role: an index
// that a widget of another role takes over is a new object with a new path, so
// that a client's cache never gives it the old role or interfaces.
const (
	idNone    = -1
	idRoot    = -2
	idFrame   = -3
	roleSlots = 64
)

// objRef is an AT-SPI object reference, D-Bus type (so).
type objRef struct {
	Name string
	Path dbus.ObjectPath
}

// object is what one node object answers with. The record of an object that is
// no longer in the tree stays, so that a client that still holds it reads the
// values it has cached, and a later change is signaled against them.
type object struct {
	name, desc      string
	value, min, max float64
	x, y, w, h      int32
	parent          int // object number, or idFrame
	state           [2]uint32
	role            gui.AccessRole
}

// Bridge manages the AT-SPI2 D-Bus connection and object tree.
type Bridge struct {
	mu      sync.Mutex // guards every field below
	busName string
	appName string
	title   string
	// desktop is the registry object the application is embedded in.
	desktop objRef
	appID   int32
	// conn is the accessibility bus. It is nil until the bridge is
	// registered, and after a failed setup or Destroy.
	conn           *dbus.Conn
	actionCallback func(action, index int)
	// cancel ends a setup that is still running.
	cancel context.CancelFunc

	// nodes is the latest snapshot. Sync keeps it while the setup runs, so
	// that a static window, which syncs once, still gets its tree.
	nodes      []gui.A11yNode
	focusedIdx int
	tree       tree
	spare      tree // the buffers of the previous tree, for reuse
	objs       map[int]object
	exported   map[int]bool

	// What clients have been told about focus and activation.
	signaledFocus  int // object number, or idNone
	signaledActive bool
	active         bool

	events []event // reused; only the GUI thread's Sync appends to it
	// pending holds the changes made while the registry has not answered. The
	// objects are exported by then, so a client can have read the old values.
	pending []event
	// setupConn is the connection while setup still runs, for Sync to export
	// the objects that pending refers to.
	setupConn *dbus.Conn
	failed    bool
	destroyed bool
}

// Init starts to register the application on the AT-SPI2 accessibility bus
// and returns at once. It runs on the main thread before the first frame is
// shown, so it must not wait for D-Bus (#1664). If any step of the setup
// fails, the bridge stays a no-op.
func (b *Bridge) Init(cb func(action, index int)) {
	ctx, cancel := context.WithTimeout(context.Background(), setupTimeout)
	b.mu.Lock()
	b.actionCallback = cb
	b.cancel = cancel
	b.appName = clean(filepath.Base(os.Args[0]))
	b.desktop = objRef{registryBus, rootPath}
	if b.nodes == nil {
		b.focusedIdx = -1
	}
	b.appID = -1
	b.signaledFocus = idNone
	b.mu.Unlock()
	go func() {
		defer cancel()
		err := b.setup(ctx)
		if err == nil {
			return
		}
		b.mu.Lock()
		b.failed = true
		// The tree goes with the nodes: a handler still in flight indexes
		// one by the other.
		b.nodes, b.focusedIdx = nil, -1
		b.tree, b.spare, b.objs, b.pending = tree{}, tree{}, nil, nil
		destroyed := b.destroyed
		b.mu.Unlock()
		if !destroyed && gui.DebugEnabled() {
			log.Printf("gui: accessibility is off: %v", err)
		}
	}()
}

// dialA11yBus asks the session bus for the address of the accessibility bus
// and connects to it.
func dialA11yBus(ctx context.Context) (*dbus.Conn, error) {
	// A private connection: the shared dbus.SessionBus holds a package lock
	// for as long as a hung bus keeps it connecting.
	session, err := sessionbus.Open(ctx, setupTimeout)
	if err != nil {
		return nil, fmt.Errorf("session bus: %w", err)
	}
	defer func() { _ = session.Close() }()
	var addr string
	if err = session.Object(busName, busPath).
		CallWithContext(ctx, busIface+".GetAddress", 0).Store(&addr); err != nil {
		return nil, fmt.Errorf("%s.GetAddress: %w", busIface, err)
	}
	if addr == "" {
		return nil, errors.New("the accessibility bus has no address")
	}
	conn, err := sessionbus.Dial(ctx, addr, setupTimeout)
	if err != nil {
		return nil, fmt.Errorf("accessibility bus: %w", err)
	}
	return conn, nil
}

// setup connects, registers and publishes the connection. It runs on its own
// goroutine.
func (b *Bridge) setup(ctx context.Context) (err error) {
	conn, err := dialA11yBus(ctx)
	if err != nil {
		return err
	}
	published := false
	defer func() {
		if !published {
			_ = conn.Close()
		}
	}()

	// Export before registering: the registry may call back at once.
	b.mu.Lock()
	b.busName = conn.Names()[0]
	b.setupConn = conn
	b.exported = map[int]bool{}
	b.export(conn, idRoot)
	b.export(conn, idFrame)
	exportCache(conn)
	b.exportNew(conn)
	name := b.busName
	b.mu.Unlock()

	// mu is not held during the call, for the same reason.
	var desktop objRef
	if err = conn.Object(registryBus, rootPath).CallWithContext(ctx,
		socketIface+".Embed", 0, objRef{name, rootPath}).Store(&desktop); err != nil {
		return fmt.Errorf("register: %w", err)
	}

	// Signal the focus and activation that arrived during the setup, then
	// publish. conn is published only when nothing is left to signal, so that
	// Sync cannot send a newer focus before this goroutine sends an older one.
	var evs []event
	for {
		b.mu.Lock()
		if b.destroyed {
			b.mu.Unlock()
			return context.Canceled
		}
		b.desktop = desktop
		b.exportNew(conn)
		evs = append(evs[:0], b.pending...)
		b.pending = nil
		n := len(evs)
		evs = b.appendActive(evs)
		// An activation that arrives after the focus was sent: say the focus
		// again, as SetActive does once connected.
		if b.active && len(evs) > n {
			b.signaledFocus = idNone
		}
		evs = b.appendFocus(evs)
		if len(evs) == 0 {
			b.conn = conn
			published = true
			b.mu.Unlock()
			return nil
		}
		b.mu.Unlock()
		b.emit(conn, evs)
	}
}

// Sync updates the bridge's node snapshot and signals what changed. Called
// from the GUI thread. A call with an unchanged snapshot does not allocate.
func (b *Bridge) Sync(nodes []gui.A11yNode, count, focusedIdx int) {
	nodes = nodes[:max(0, min(count, len(nodes)))]
	b.mu.Lock()
	if b.failed || b.destroyed {
		b.mu.Unlock()
		return
	}
	if b.objs != nil && focusedIdx == b.focusedIdx && slices.Equal(nodes, b.nodes) {
		b.mu.Unlock()
		return
	}
	b.nodes = append(b.nodes[:0], nodes...)
	b.focusedIdx = focusedIdx
	conn := b.conn
	if conn == nil {
		// Still connecting; setup exports and signals this snapshot. Before
		// the objects are exported no client has read the earlier one, so its
		// changes are not news.
		if b.exported == nil {
			b.events = b.update(b.events[:0])
		} else {
			b.pending = b.update(b.pending)
			// A client can follow a reference in these changes before they
			// are sent, and one of them can name a node that is gone by then.
			b.exportNew(b.setupConn)
		}
		b.mu.Unlock()
		return
	}
	b.events = b.update(b.events[:0])
	b.exportNew(conn)
	b.events = b.appendFocus(b.events)
	evs := b.events
	b.mu.Unlock()
	b.emit(conn, evs)
}

// SetTitle sets the name of the window's frame object.
func (b *Bridge) SetTitle(title string) {
	title = clean(title)
	b.mu.Lock()
	if title == b.title {
		b.mu.Unlock()
		return
	}
	b.title = title
	conn := b.conn
	change := event{
		id: idFrame, member: "PropertyChange", detail: "accessible-name",
		value: b.frameName(),
	}
	// After a failed setup or Destroy nothing would send it.
	if conn == nil && b.exported != nil && !b.failed && !b.destroyed {
		b.pending = append(b.pending, change) // setup sends it
	}
	b.mu.Unlock()
	if conn != nil {
		b.emit(conn, []event{change})
	}
}

// SetActive records whether the window has the keyboard focus. A screen reader
// reads only the window that it was told is active.
func (b *Bridge) SetActive(active bool) {
	b.mu.Lock()
	b.active = active
	conn := b.conn
	if conn == nil {
		b.mu.Unlock()
		return
	}
	evs := b.appendActive(nil)
	// A screen reader takes the focus from the window that it activates, so
	// say again where the focus is.
	if active && len(evs) > 0 {
		b.signaledFocus = idNone
		evs = b.appendFocus(evs)
	}
	b.mu.Unlock()
	b.emit(conn, evs)
}

// Destroy ends a running setup and closes the accessibility bus connection.
func (b *Bridge) Destroy() {
	b.mu.Lock()
	b.destroyed = true
	conn, cancel := b.conn, b.cancel
	b.conn = nil
	b.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if conn != nil {
		_ = conn.Close()
	}
}

// Announce asks the screen reader to speak text.
func (b *Bridge) Announce(text string) {
	b.mu.Lock()
	conn := b.conn
	b.mu.Unlock()
	if conn == nil {
		return
	}
	// detail1 is the politeness: 1 is polite, which does not cut off speech.
	b.emit(conn, []event{{id: idRoot, member: "Announcement", d1: 1, value: clean(text)}})
}
