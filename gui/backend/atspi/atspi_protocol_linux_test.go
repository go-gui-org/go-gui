//go:build linux

package atspi

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/sessionbus/sessionbustest"
)

// These tests talk to the bridge over a private bus, as libatspi does, and
// check the D-Bus signature of every reply and signal against at-spi2-core's
// xml/ files (#1677). They do not use the bridge's own types, so that they
// hold the wire format and not the code.

const (
	wireRoot = dbus.ObjectPath("/org/a11y/atspi/accessible/root")
	wireAcc  = "org.a11y.atspi.Accessible"
)

// wireRef is (so).
type wireRef struct {
	Name string
	Path dbus.ObjectPath
}

type peer struct {
	t       *testing.T
	conn    *dbus.Conn
	app     string // the bridge's bus name
	signals chan *dbus.Signal
	// sig is the signature of the last method reply, as its header gives it.
	// A decoded struct is a []any, which would read as "av".
	sig atomic.Value
}

// connect builds a private bus with a fake accessibility launcher and
// registry, registers b on it and returns the client side.
func connect(t *testing.T, b *Bridge, nodes []gui.A11yNode, focused int) *peer {
	t.Helper()
	return connectDuring(t, b, nodes, focused, nil)
}

// connectDuring is connect with a registry that answers Embed only after
// during returns.
func connectDuring(t *testing.T, b *Bridge, nodes []gui.A11yNode, focused int,
	during func(*peer),
) *peer {
	t.Helper()
	addr := sessionbustest.Daemon(t)
	launcher := fakeBus(t, addr, busName)
	if err := launcher.ExportMethodTable(map[string]any{
		"GetAddress": func() (string, *dbus.Error) { return addr, nil },
	}, busPath, busIface); err != nil {
		t.Fatal(err)
	}
	registry := fakeBus(t, addr, registryBus)
	embed := make(chan wireRef, 1)
	release := make(chan struct{})
	answer := sync.OnceFunc(func() { close(release) })
	t.Cleanup(answer)
	if err := registry.ExportMethodTable(map[string]any{
		"Embed": func(plug wireRef) (wireRef, *dbus.Error) {
			embed <- plug
			<-release
			return wireRef{registryBus, wireRoot}, nil
		},
	}, wireRoot, socketIface); err != nil {
		t.Fatal(err)
	}

	p := &peer{t: t, signals: make(chan *dbus.Signal, 256)}
	client, err := dbus.Connect(addr, dbus.WithIncomingInterceptor(func(m *dbus.Message) {
		if m.Type != dbus.TypeMethodReply {
			return
		}
		sig, _ := m.Headers[dbus.FieldSignature].Value().(dbus.Signature)
		p.sig.Store(sig.String())
	}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	p.conn = client
	client.Signal(p.signals)

	t.Cleanup(b.Destroy)
	b.Sync(nodes, len(nodes), focused)
	b.Init(nil)
	select {
	case plug := <-embed:
		p.app = plug.Name
		if plug.Path != wireRoot {
			t.Errorf("Embed path = %s, want %s", plug.Path, wireRoot)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the bridge did not register")
	}
	if err = client.AddMatchSignal(dbus.WithMatchSender(p.app)); err != nil {
		t.Fatal(err)
	}
	if during != nil {
		during(p)
	}
	answer()
	// Published, and not only registered, so that Sync signals from here on.
	deadline := time.Now().Add(5 * time.Second)
	for {
		b.mu.Lock()
		published := b.conn != nil
		b.mu.Unlock()
		if published {
			return p
		}
		if time.Now().After(deadline) {
			t.Fatal("the bridge did not publish its connection")
		}
		time.Sleep(time.Millisecond)
	}
}

// call runs a method and checks the reply's signature.
func (p *peer) call(path dbus.ObjectPath, method, sig string, args ...any) []any {
	p.t.Helper()
	reply := p.conn.Object(p.app, path).Call(method, 0, args...)
	if reply.Err != nil {
		p.t.Fatalf("%s %s: %v", path, method, reply.Err)
	}
	if got, _ := p.sig.Load().(string); got != sig {
		p.t.Errorf("%s: signature %q, want %q", method, got, sig)
	}
	return reply.Body
}

// prop reads a property and checks its signature.
func (p *peer) prop(path dbus.ObjectPath, iface, name, sig string) any {
	p.t.Helper()
	var v dbus.Variant
	err := p.conn.Object(p.app, path).
		Call("org.freedesktop.DBus.Properties.Get", 0, iface, name).Store(&v)
	if err != nil {
		p.t.Fatalf("%s %s.%s: %v", path, iface, name, err)
	}
	if got := v.Signature().String(); got != sig {
		p.t.Errorf("%s.%s: signature %q, want %q", iface, name, got, sig)
	}
	return v.Value()
}

func (p *peer) child(path dbus.ObjectPath, i int) dbus.ObjectPath {
	p.t.Helper()
	body := p.call(path, wireAcc+".GetChildAtIndex", "(so)", int32(i))
	var ref wireRef
	if err := dbus.Store(body, &ref); err != nil {
		p.t.Fatal(err)
	}
	return ref.Path
}

func (p *peer) name(path dbus.ObjectPath) string {
	p.t.Helper()
	s, _ := p.prop(path, wireAcc, "Name", "s").(string)
	return s
}

func (p *peer) count(path dbus.ObjectPath) int {
	p.t.Helper()
	n, _ := p.prop(path, wireAcc, "ChildCount", "i").(int32)
	return int(n)
}

// form is a group with a button (named by its text), a slider and a nested
// group, then a text outside them.
func form() []gui.A11yNode {
	return []gui.A11yNode{
		{Role: gui.AccessRoleGroup, ParentIdx: -1, ChildrenStart: 1, ChildrenCount: 5},
		{Role: gui.AccessRoleButton, ParentIdx: 0, ChildrenStart: 2, ChildrenCount: 1},
		{Role: gui.AccessRoleStaticText, ParentIdx: 1, Label: "Save", ChildrenStart: 3},
		{
			Role: gui.AccessRoleSlider, ParentIdx: 0, Label: "Volume",
			ValueNum: 4, ValueMax: 10, ChildrenStart: 4, X: 1, Y: 2, W: 30, H: 4,
		},
		{Role: gui.AccessRoleGroup, ParentIdx: 0, ChildrenStart: 5, ChildrenCount: 1},
		{Role: gui.AccessRoleStaticText, ParentIdx: 4, Label: "deep", ChildrenStart: 6},
	}
}

func TestWireTree(t *testing.T) {
	p := connect(t, &Bridge{}, form(), -1)

	if n := p.count(wireRoot); n != 1 {
		t.Fatalf("root has %d children, want the frame only", n)
	}
	frame := p.child(wireRoot, 0)
	if role := p.call(frame, wireAcc+".GetRole", "u")[0]; role != uint32(23) {
		t.Errorf("frame role = %v, want 23", role)
	}
	if n := p.count(frame); n != 1 {
		t.Fatalf("frame has %d children, want 1", n)
	}
	group := p.child(frame, 0)
	// Direct children only: ChildrenCount counts all five descendants.
	if n := p.count(group); n != 3 {
		t.Fatalf("group has %d children, want 3", n)
	}
	button, slider, inner := p.child(group, 0), p.child(group, 1), p.child(group, 2)
	if got := p.name(button); got != "Save" {
		t.Errorf("button name = %q, want Save", got)
	}
	if got := p.name(slider); got != "Volume" {
		t.Errorf("slider name = %q, want Volume", got)
	}
	if got := p.name(p.child(inner, 0)); got != "deep" {
		t.Errorf("nested name = %q, want deep", got)
	}
	var parent wireRef
	if err := dbus.Store([]any{p.prop(button, wireAcc, "Parent", "(so)")}, &parent); err != nil {
		t.Fatal(err)
	}
	if parent.Path != group || parent.Name != p.app {
		t.Errorf("button parent = %v, want %s", parent, group)
	}
	if i := p.call(slider, wireAcc+".GetIndexInParent", "i")[0]; i != int32(1) {
		t.Errorf("slider index = %v, want 1", i)
	}
}

func TestWireSignatures(t *testing.T) {
	p := connect(t, &Bridge{}, form(), -1)
	frame := p.child(wireRoot, 0)
	group := p.child(frame, 0)
	button, slider := p.child(group, 0), p.child(group, 1)

	for _, path := range []dbus.ObjectPath{wireRoot, frame, button} {
		p.call(path, wireAcc+".GetChildren", "a(so)")
		p.call(path, wireAcc+".GetRole", "u")
		p.call(path, wireAcc+".GetRoleName", "s")
		p.call(path, wireAcc+".GetLocalizedRoleName", "s")
		p.call(path, wireAcc+".GetState", "au")
		p.call(path, wireAcc+".GetRelationSet", "a(ua(so))")
		p.call(path, wireAcc+".GetAttributes", "a{ss}")
		p.call(path, wireAcc+".GetApplication", "(so)")
		p.call(path, wireAcc+".GetInterfaces", "as")
		p.prop(path, wireAcc, "Description", "s")
		p.prop(path, wireAcc, "Parent", "(so)")
		p.prop(path, wireAcc, "Locale", "s")
		p.prop(path, wireAcc, "AccessibleId", "s")
		p.prop(path, wireAcc, "HelpText", "s")
	}

	const app = "org.a11y.atspi.Application"
	p.prop(wireRoot, app, "ToolkitName", "s")
	p.prop(wireRoot, app, "AtspiVersion", "s")
	p.call(wireRoot, app+".GetLocale", "s", uint32(0))
	// The registry numbers each application that registers.
	err := p.conn.Object(p.app, wireRoot).Call("org.freedesktop.DBus.Properties.Set", 0,
		app, "Id", dbus.MakeVariant(int32(7))).Err
	if err != nil {
		t.Fatalf("set Id: %v", err)
	}
	if id := p.prop(wireRoot, app, "Id", "i"); id != int32(7) {
		t.Errorf("Id = %v, want 7", id)
	}

	p.call("/org/a11y/atspi/cache", "org.a11y.atspi.Cache.GetItems",
		"a((so)(so)(so)iiassusau)")

	const comp = "org.a11y.atspi.Component"
	p.call(slider, comp+".GetExtents", "(iiii)", uint32(1))
	p.call(slider, comp+".GetPosition", "ii", uint32(1))
	p.call(slider, comp+".GetSize", "ii")
	p.call(slider, comp+".Contains", "b", int32(2), int32(3), uint32(1))
	p.call(frame, comp+".GetAccessibleAtPoint", "(so)", int32(2), int32(3), uint32(1))
	p.call(slider, comp+".GetLayer", "u")
	p.call(slider, comp+".GrabFocus", "b")

	const act = "org.a11y.atspi.Action"
	if n := p.prop(button, act, "NActions", "i"); n != int32(3) {
		t.Errorf("button NActions = %v, want 3", n)
	}
	p.call(button, act+".GetName", "s", int32(0))
	p.call(button, act+".GetLocalizedName", "s", int32(0))
	p.call(button, act+".GetDescription", "s", int32(0))
	p.call(button, act+".GetKeyBinding", "s", int32(0))
	p.call(button, act+".GetActions", "a(sss)")
	p.call(button, act+".DoAction", "b", int32(0))

	const val = "org.a11y.atspi.Value"
	if v := p.prop(slider, val, "CurrentValue", "d"); v != 4.0 {
		t.Errorf("CurrentValue = %v, want 4", v)
	}
	p.prop(slider, val, "MinimumValue", "d")
	p.prop(slider, val, "MaximumValue", "d")
	p.prop(slider, val, "MinimumIncrement", "d")

	var all map[string]dbus.Variant
	if err = p.conn.Object(p.app, button).
		Call("org.freedesktop.DBus.Properties.GetAll", 0, wireAcc).Store(&all); err != nil {
		t.Fatal(err)
	}
	if all["Name"].Value() != "Save" || all["ChildCount"].Value() != int32(1) {
		t.Errorf("GetAll = %v", all)
	}
}

// Text and images have nothing to act on, and only ranged widgets a value.
func TestWireInterfaces(t *testing.T) {
	p := connect(t, &Bridge{}, form(), -1)
	group := p.child(p.child(wireRoot, 0), 0)
	has := func(path dbus.ObjectPath, iface string) bool {
		list, _ := p.call(path, wireAcc+".GetInterfaces", "as")[0].([]string)
		return slices.Contains(list, iface)
	}
	button, slider := p.child(group, 0), p.child(group, 1)
	text := p.child(button, 0)
	if !has(button, "org.a11y.atspi.Action") || has(text, "org.a11y.atspi.Action") {
		t.Error("Action must be on the button and not on its text")
	}
	if !has(slider, "org.a11y.atspi.Value") || has(button, "org.a11y.atspi.Value") {
		t.Error("Value must be on the slider and not on the button")
	}
}

// wantSignal waits for a signal and returns its arguments, after it checks the
// signature that every AT-SPI event has.
func (p *peer) wantSignal(path dbus.ObjectPath, name string, match func([]any) bool) []any {
	p.t.Helper()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case s := <-p.signals:
			if s.Name != name || (path != "" && s.Path != path) {
				continue
			}
			if got := dbus.SignatureOf(s.Body...).String(); got != "siiva{sv}" {
				p.t.Fatalf("%s: signature %q, want siiva{sv}", name, got)
			}
			if match == nil || match(s.Body) {
				return s.Body
			}
		case <-timeout:
			p.t.Fatalf("no signal %s from %q", name, path)
			return nil
		}
	}
}

func stateIs(state string, on int32) func([]any) bool {
	return func(body []any) bool { return body[0] == state && body[1] == on }
}

const stateSignal = "org.a11y.atspi.Event.Object.StateChanged"

func TestWireFocusAndAnnouncement(t *testing.T) {
	b := &Bridge{}
	p := connect(t, b, form(), -1)
	group := p.child(p.child(wireRoot, 0), 0)
	button, slider := p.child(group, 0), p.child(group, 1)

	b.Sync(form(), 6, 1)
	p.wantSignal(button, stateSignal, stateIs("focused", 1))
	b.Sync(form(), 6, 3)
	p.wantSignal(button, stateSignal, stateIs("focused", 0))
	p.wantSignal(slider, stateSignal, stateIs("focused", 1))

	b.Announce("saved")
	body := p.wantSignal("", "org.a11y.atspi.Event.Object.Announcement", nil)
	if v, _ := body[3].(dbus.Variant); v.Value() != "saved" {
		t.Errorf("announcement = %v, want saved", v)
	}
}
