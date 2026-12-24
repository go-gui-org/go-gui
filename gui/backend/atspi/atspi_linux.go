//go:build linux

// Package atspi provides AT-SPI2 accessibility bridge for Linux.
package atspi

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/sessionbus"
	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
)

const (
	busName     = "org.a11y.Bus"
	busPath     = "/org/a11y/bus"
	busIface    = "org.a11y.Bus"
	registryBus = "org.a11y.atspi.Registry"
	registryObj = "/org/a11y/atspi/accessible/root"
	socketIface = "org.a11y.atspi.Socket"

	ifaceAccessible = "org.a11y.atspi.Accessible"
	ifaceComponent  = "org.a11y.atspi.Component"
	ifaceAction     = "org.a11y.atspi.Action"
	ifaceValue      = "org.a11y.atspi.Value"

	appPath = "/org/gui/a11y/app"

	// setupTimeout bounds the whole setup. It runs off the main thread, so
	// a long limit is harmless, and it must exceed the 25 s the bus allows
	// for starting org.a11y.Bus.
	setupTimeout = 30 * time.Second
)

// Bridge manages the AT-SPI2 D-Bus connection and object tree.
type Bridge struct {
	mu      sync.Mutex // guards every field below
	busName string
	// conn is the accessibility bus. It is nil until the bridge is
	// registered, and after a failed setup or Destroy.
	conn           *dbus.Conn
	actionCallback func(action, index int)
	// cancel ends a setup that is still running.
	cancel context.CancelFunc
	// nodes is the latest snapshot. Sync keeps it while the setup runs, so
	// that a static window, which syncs once, still gets its tree.
	nodes          []gui.A11yNode
	nodeCount      int
	exported       int // node objects exported so far
	focusedIdx     int
	prevFocusedIdx int // focus last signaled
	failed         bool
	destroyed      bool
}

// nodeHandler handles D-Bus method calls for a single a11y
// node (or the app root).
type nodeHandler struct {
	bridge *Bridge
	index  int // -1 for app root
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
	b.prevFocusedIdx = -1
	b.focusedIdx = -1
	b.mu.Unlock()
	go func() {
		defer cancel()
		err := b.setup(ctx)
		if err == nil {
			return
		}
		b.mu.Lock()
		b.failed = true
		// The count goes with the slice: a handler still in flight indexes
		// nodes up to nodeCount.
		b.nodes, b.nodeCount, b.focusedIdx = nil, 0, -1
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
	b.export(conn, -1, appPath)
	b.ensureExported(conn, b.nodeCount)
	name := b.busName
	b.mu.Unlock()

	// mu is not held during the call, for the same reason.
	plug := [2]any{name, dbus.ObjectPath(appPath)}
	if err = conn.Object(registryBus, registryObj).
		CallWithContext(ctx, socketIface+".Embed", 0, plug).Err; err != nil {
		return fmt.Errorf("register: %w", err)
	}

	// Signal the focus that arrived during the setup, then publish. conn is
	// published only when nothing is left to signal, so that Sync cannot
	// send a newer focus before this goroutine sends an older one.
	for {
		b.mu.Lock()
		if b.destroyed {
			b.mu.Unlock()
			return context.Canceled
		}
		b.ensureExported(conn, b.nodeCount)
		focused := b.focusedIdx
		if focused == b.prevFocusedIdx || focused < 0 || focused >= b.nodeCount {
			b.prevFocusedIdx = focused
			b.conn = conn
			published = true
			b.mu.Unlock()
			return nil
		}
		b.prevFocusedIdx = focused
		b.mu.Unlock()
		emitFocus(conn, focused)
	}
}

func emitFocus(conn *dbus.Conn, idx int) {
	_ = conn.Emit(
		dbus.ObjectPath(fmt.Sprintf("/org/gui/a11y/%d", idx)),
		"org.a11y.atspi.Event.Object",
		"object:state-changed:focused",
		"", 1, 0, dbus.MakeVariant(""),
	)
}

// export registers D-Bus object handlers for the given node
// index (-1 = app root).
func (b *Bridge) export(conn *dbus.Conn, index int, path string) {
	h := &nodeHandler{bridge: b, index: index}
	_ = conn.Export(h, dbus.ObjectPath(path), ifaceAccessible)
	_ = conn.Export(h, dbus.ObjectPath(path), ifaceComponent)
	_ = conn.Export(h, dbus.ObjectPath(path), ifaceAction)
	_ = conn.Export(h, dbus.ObjectPath(path), ifaceValue)

	// Minimal introspection so D-Bus tools can discover
	// interfaces.
	intro := introspect.Node{
		Name: path,
		Interfaces: []introspect.Interface{
			introspect.IntrospectData,
			{Name: ifaceAccessible},
			{Name: ifaceComponent},
			{Name: ifaceAction},
			{Name: ifaceValue},
		},
	}
	_ = conn.Export(
		introspect.NewIntrospectable(&intro),
		dbus.ObjectPath(path),
		"org.freedesktop.DBus.Introspectable",
	)
}

// ensureExported exports D-Bus objects for nodes up to count.
// Called under lock.
func (b *Bridge) ensureExported(conn *dbus.Conn, count int) {
	for ; b.exported < count; b.exported++ {
		b.export(conn, b.exported, fmt.Sprintf("/org/gui/a11y/%d", b.exported))
	}
}

// Sync updates the bridge's node snapshot and emits focus
// change signals. Called every frame from the GUI thread.
func (b *Bridge) Sync(nodes []gui.A11yNode, count, focusedIdx int) {
	b.mu.Lock()
	if b.failed || b.destroyed {
		b.mu.Unlock()
		return
	}

	// Copy node data.
	if cap(b.nodes) < count {
		b.nodes = make([]gui.A11yNode, count)
	}
	b.nodes = b.nodes[:count]
	copy(b.nodes, nodes[:count])
	b.nodeCount = count
	b.focusedIdx = focusedIdx

	conn := b.conn
	if conn == nil {
		// Still connecting; setup exports and signals this snapshot.
		b.mu.Unlock()
		return
	}
	b.ensureExported(conn, count)
	prevFocused := b.prevFocusedIdx
	b.prevFocusedIdx = focusedIdx
	b.mu.Unlock()

	// Emit focus change signal.
	if focusedIdx != prevFocused && focusedIdx >= 0 && focusedIdx < count {
		emitFocus(conn, focusedIdx)
	}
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

// Announce emits an announcement signal on the app root.
func (b *Bridge) Announce(text string) {
	b.mu.Lock()
	conn := b.conn
	b.mu.Unlock()
	if conn == nil {
		return
	}
	_ = conn.Emit(
		appPath,
		"org.a11y.atspi.Event.Object",
		"object:announcement",
		text, 0, 0, dbus.MakeVariant(""),
	)
}

// --- D-Bus method handlers (nodeHandler) ---

// GetChildAtIndex returns a (busName, objectPath) reference to
// the child at the given index.
func (h *nodeHandler) GetChildAtIndex(idx int32) (string, dbus.ObjectPath, *dbus.Error) {
	h.bridge.mu.Lock()
	defer h.bridge.mu.Unlock()

	if h.index == -1 {
		// App root: children are top-level nodes (parentIdx == -1).
		count := 0
		for i := range h.bridge.nodeCount {
			if h.bridge.nodes[i].ParentIdx == -1 {
				if count == int(idx) {
					path := dbus.ObjectPath(fmt.Sprintf("/org/gui/a11y/%d", i))
					return h.bridge.busName, path, nil
				}
				count++
			}
		}
		return h.bridge.busName, "/org/gui/a11y/app", nil
	}

	if h.index < 0 || h.index >= h.bridge.nodeCount {
		return h.bridge.busName, "/org/gui/a11y/app", nil
	}
	node := &h.bridge.nodes[h.index]
	childIdx := node.ChildrenStart + int(idx)
	if int(idx) < 0 || int(idx) >= node.ChildrenCount || childIdx >= h.bridge.nodeCount {
		return h.bridge.busName, "/org/gui/a11y/app", nil
	}
	path := dbus.ObjectPath(fmt.Sprintf("/org/gui/a11y/%d", childIdx))
	return h.bridge.busName, path, nil
}

// ChildCount is a D-Bus property getter.
func (h *nodeHandler) GetChildCount() (int32, *dbus.Error) {
	h.bridge.mu.Lock()
	defer h.bridge.mu.Unlock()

	if h.index == -1 {
		count := int32(0)
		for i := range h.bridge.nodeCount {
			if h.bridge.nodes[i].ParentIdx == -1 {
				count++
			}
		}
		return count, nil
	}
	if h.index < 0 || h.index >= h.bridge.nodeCount {
		return 0, nil
	}
	return int32(h.bridge.nodes[h.index].ChildrenCount), nil
}

// GetName returns the accessible name.
func (h *nodeHandler) GetName() (string, *dbus.Error) {
	h.bridge.mu.Lock()
	defer h.bridge.mu.Unlock()

	if h.index == -1 {
		return "go-gui", nil
	}
	if h.index < 0 || h.index >= h.bridge.nodeCount {
		return "", nil
	}
	return h.bridge.nodes[h.index].Label, nil
}

// GetDescription returns the accessible description.
func (h *nodeHandler) GetDescription() (string, *dbus.Error) {
	h.bridge.mu.Lock()
	defer h.bridge.mu.Unlock()

	if h.index == -1 {
		return "", nil
	}
	if h.index < 0 || h.index >= h.bridge.nodeCount {
		return "", nil
	}
	return h.bridge.nodes[h.index].Description, nil
}

// GetRole returns the AT-SPI2 role.
func (h *nodeHandler) GetRole() (uint32, *dbus.Error) {
	h.bridge.mu.Lock()
	defer h.bridge.mu.Unlock()

	if h.index == -1 {
		return roleApplication, nil
	}
	if h.index < 0 || h.index >= h.bridge.nodeCount {
		return roleInvalid, nil
	}
	role := h.bridge.nodes[h.index].Role
	if int(role) < len(atspiRole) {
		return atspiRole[role], nil
	}
	return roleInvalid, nil
}

// GetRoleName returns the role as a string.
func (h *nodeHandler) GetRoleName() (string, *dbus.Error) {
	h.bridge.mu.Lock()
	defer h.bridge.mu.Unlock()

	if h.index == -1 {
		return "application", nil
	}
	if h.index < 0 || h.index >= h.bridge.nodeCount {
		return "unknown", nil
	}
	role := h.bridge.nodes[h.index].Role
	if int(role) < len(atspiRoleName) && atspiRoleName[role] != "" {
		return atspiRoleName[role], nil
	}
	return "unknown", nil
}

// GetState returns the AT-SPI2 state bitfield.
func (h *nodeHandler) GetState() ([2]uint32, *dbus.Error) {
	h.bridge.mu.Lock()
	defer h.bridge.mu.Unlock()

	if h.index == -1 {
		var bits [2]uint32
		setBit(&bits, stateEnabled)
		setBit(&bits, stateSensitive)
		setBit(&bits, stateVisible)
		setBit(&bits, stateShowing)
		return bits, nil
	}
	if h.index < 0 || h.index >= h.bridge.nodeCount {
		return [2]uint32{}, nil
	}
	node := &h.bridge.nodes[h.index]
	focused := h.index == h.bridge.focusedIdx
	return atspiState(node.State, focused), nil
}

// GetParent returns the parent reference.
func (h *nodeHandler) GetParent() (string, dbus.ObjectPath, *dbus.Error) {
	h.bridge.mu.Lock()
	defer h.bridge.mu.Unlock()

	if h.index == -1 {
		// App root's parent is the desktop (registry root).
		return registryBus, dbus.ObjectPath(registryObj), nil
	}
	if h.index < 0 || h.index >= h.bridge.nodeCount {
		return h.bridge.busName, appPath, nil
	}
	pIdx := h.bridge.nodes[h.index].ParentIdx
	if pIdx < 0 {
		return h.bridge.busName, appPath, nil
	}
	path := dbus.ObjectPath(fmt.Sprintf("/org/gui/a11y/%d", pIdx))
	return h.bridge.busName, path, nil
}

// --- Component interface ---

// GetExtents returns node position and size.
func (h *nodeHandler) GetExtents(_ uint32) (int32, int32, int32, int32, *dbus.Error) {
	h.bridge.mu.Lock()
	defer h.bridge.mu.Unlock()

	if h.index < 0 || h.index >= h.bridge.nodeCount {
		return 0, 0, 0, 0, nil
	}
	n := &h.bridge.nodes[h.index]
	return int32(n.X), int32(n.Y), int32(n.W), int32(n.H), nil
}

// GetPosition returns the node position.
func (h *nodeHandler) GetPosition(_ uint32) (int32, int32, *dbus.Error) {
	h.bridge.mu.Lock()
	defer h.bridge.mu.Unlock()

	if h.index < 0 || h.index >= h.bridge.nodeCount {
		return 0, 0, nil
	}
	n := &h.bridge.nodes[h.index]
	return int32(n.X), int32(n.Y), nil
}

// GetSize returns the node size.
func (h *nodeHandler) GetSize() (int32, int32, *dbus.Error) {
	h.bridge.mu.Lock()
	defer h.bridge.mu.Unlock()

	if h.index < 0 || h.index >= h.bridge.nodeCount {
		return 0, 0, nil
	}
	n := &h.bridge.nodes[h.index]
	return int32(n.W), int32(n.H), nil
}

// --- Action interface ---

// GetNActions returns the number of available actions.
func (h *nodeHandler) GetNActions() (int32, *dbus.Error) {
	h.bridge.mu.Lock()
	defer h.bridge.mu.Unlock()

	if h.index < 0 || h.index >= h.bridge.nodeCount {
		return 0, nil
	}
	role := h.bridge.nodes[h.index].Role
	if role == gui.AccessRoleSlider {
		return 5, nil // press, increment, decrement, confirm, cancel
	}
	return 3, nil // press, confirm, cancel
}

// GetActionName returns the name of the action at the given
// index.
func (h *nodeHandler) GetActionName(idx int32) (string, *dbus.Error) {
	h.bridge.mu.Lock()
	defer h.bridge.mu.Unlock()

	role := gui.AccessRoleNone
	if h.index >= 0 && h.index < h.bridge.nodeCount {
		role = h.bridge.nodes[h.index].Role
	}

	if role == gui.AccessRoleSlider {
		switch idx {
		case 0:
			return "press", nil
		case 1:
			return "increment", nil
		case 2:
			return "decrement", nil
		case 3:
			return "confirm", nil
		case 4:
			return "cancel", nil
		}
		return "", nil
	}

	switch idx {
	case 0:
		return "press", nil
	case 1:
		return "confirm", nil
	case 2:
		return "cancel", nil
	}
	return "", nil
}

// DoAction performs the action at the given index.
func (h *nodeHandler) DoAction(idx int32) (bool, *dbus.Error) {
	h.bridge.mu.Lock()
	callback := h.bridge.actionCallback
	nodeIdx := h.index
	role := gui.AccessRoleNone
	if nodeIdx >= 0 && nodeIdx < h.bridge.nodeCount {
		role = h.bridge.nodes[nodeIdx].Role
	}
	h.bridge.mu.Unlock()

	if callback == nil || nodeIdx < 0 {
		return false, nil
	}

	var action int
	if role == gui.AccessRoleSlider {
		switch idx {
		case 0:
			action = gui.A11yActionPress
		case 1:
			action = gui.A11yActionIncrement
		case 2:
			action = gui.A11yActionDecrement
		case 3:
			action = gui.A11yActionConfirm
		case 4:
			action = gui.A11yActionCancel
		default:
			return false, nil
		}
	} else {
		switch idx {
		case 0:
			action = gui.A11yActionPress
		case 1:
			action = gui.A11yActionConfirm
		case 2:
			action = gui.A11yActionCancel
		default:
			return false, nil
		}
	}

	callback(action, nodeIdx)
	return true, nil
}

// --- Value interface ---

// GetCurrentValue returns the current numeric value.
func (h *nodeHandler) GetCurrentValue() (float64, *dbus.Error) {
	h.bridge.mu.Lock()
	defer h.bridge.mu.Unlock()

	if h.index < 0 || h.index >= h.bridge.nodeCount {
		return 0, nil
	}
	return float64(h.bridge.nodes[h.index].ValueNum), nil
}

// GetMaximumValue returns the maximum numeric value.
func (h *nodeHandler) GetMaximumValue() (float64, *dbus.Error) {
	h.bridge.mu.Lock()
	defer h.bridge.mu.Unlock()

	if h.index < 0 || h.index >= h.bridge.nodeCount {
		return 0, nil
	}
	return float64(h.bridge.nodes[h.index].ValueMax), nil
}

// GetMinimumValue returns the minimum numeric value.
func (h *nodeHandler) GetMinimumValue() (float64, *dbus.Error) {
	h.bridge.mu.Lock()
	defer h.bridge.mu.Unlock()

	if h.index < 0 || h.index >= h.bridge.nodeCount {
		return 0, nil
	}
	return float64(h.bridge.nodes[h.index].ValueMin), nil
}

// GetMinimumIncrement returns the smallest meaningful value
// step. Returns 0 (unspecified).
func (h *nodeHandler) GetMinimumIncrement() (float64, *dbus.Error) {
	return 0, nil
}
