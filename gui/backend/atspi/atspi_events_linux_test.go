//go:build linux

package atspi

import (
	"testing"

	"github.com/godbus/dbus/v5"

	"github.com/go-gui-org/go-gui/gui"
)

// libatspi caches what it reads, so a change that is not signaled is never
// seen.

const (
	nameSignal = "org.a11y.atspi.Event.Object.PropertyChange"
	kidsSignal = "org.a11y.atspi.Event.Object.ChildrenChanged"
)

func TestWireChangeEvents(t *testing.T) {
	b := &Bridge{}
	p := connect(t, b, form(), -1)
	group := p.child(p.child(wireRoot, 0), 0)
	button, slider := p.child(group, 0), p.child(group, 1)

	nodes := form()
	nodes[2].Label = "Store"
	nodes[3].ValueNum = 5
	nodes[3].State = gui.AccessStateDisabled
	b.Sync(nodes, len(nodes), -1)

	body := p.wantSignal(button, nameSignal, nil)
	if v, _ := body[3].(dbus.Variant); body[0] != "accessible-name" || v.Value() != "Store" {
		t.Errorf("button change = %v", body)
	}
	body = p.wantSignal(slider, nameSignal, nil)
	if v, _ := body[3].(dbus.Variant); body[0] != "accessible-value" || v.Value() != 5.0 {
		t.Errorf("slider change = %v", body)
	}
	p.wantSignal(slider, stateSignal, stateIs("enabled", 0))

	// The last text goes: its parent loses a child.
	inner := p.child(group, 2)
	nodes = nodes[:5]
	nodes[0].ChildrenCount = 4
	nodes[4].ChildrenCount = 0
	b.Sync(nodes, len(nodes), -1)
	p.wantSignal(inner, kidsSignal, func(body []any) bool {
		return body[0] == "remove" && body[1] == int32(0)
	})

	// And comes back.
	b.Sync(form(), 6, -1)
	p.wantSignal(inner, kidsSignal, func(body []any) bool {
		return body[0] == "add" && body[1] == int32(0)
	})
}

// A widget of another role at the same index is another object, so that a
// client's cache never gives it the old one's role.
func TestRoleChangeReplacesObject(t *testing.T) {
	b := &Bridge{}
	p := connect(t, b, form(), -1)
	group := p.child(p.child(wireRoot, 0), 0)
	before := p.child(group, 0)

	nodes := form()
	nodes[1].Role = gui.AccessRoleCheckbox
	b.Sync(nodes, len(nodes), -1)

	p.wantSignal(group, kidsSignal, func(body []any) bool { return body[0] == "add" })
	after := p.child(group, 0)
	if after == before {
		t.Fatal("the check box has the button's path")
	}
	if role := p.call(after, wireAcc+".GetRole", "u")[0]; role != uint32(7) {
		t.Errorf("role = %v, want 7", role)
	}
}

// The registry can list the application before the bridge reads its answer, so
// a change in that time can follow a read.
func TestChangeDuringRegistrationIsSignaled(t *testing.T) {
	b := &Bridge{}
	var button dbus.ObjectPath
	p := connectDuring(t, b, form(), -1, func(p *peer) {
		button = p.child(p.child(p.child(wireRoot, 0), 0), 0)
		if got := p.name(button); got != "Save" {
			t.Errorf("name = %q, want Save", got)
		}
		nodes := form()
		nodes[2].Label = "Store"
		b.Sync(nodes, len(nodes), -1)
	})
	body := p.wantSignal(button, nameSignal, nil)
	if v, _ := body[3].(dbus.Variant); v.Value() != "Store" {
		t.Errorf("change = %v, want Store", body)
	}
}

// A node that appears while the registry has not answered is referenced by the
// signals that setup sends later, so it must be readable at once.
func TestNodeAddedDuringRegistrationIsExported(t *testing.T) {
	b := &Bridge{}
	connectDuring(t, b, form(), -1, func(p *peer) {
		nodes := append(form(), gui.A11yNode{
			Role: gui.AccessRoleButton, ParentIdx: -1, Label: "new",
		})
		b.Sync(nodes, len(nodes), -1)
		frame := p.child(wireRoot, 0)
		if got := p.name(p.child(frame, 1)); got != "new" {
			t.Errorf("name = %q, want new", got)
		}
	})
}

// The screen reader is told the focus again when the window is activated, also
// when the activation arrives before the registry has answered.
func TestActivationDuringRegistrationSignalsFocus(t *testing.T) {
	b := &Bridge{}
	p := connectDuring(t, b, form(), 1, func(*peer) { b.SetActive(true) })
	p.wantSignal("", "org.a11y.atspi.Event.Window.Activate", nil)
	p.wantSignal("", stateSignal, stateIs("focused", 1))
}

// An activation must not lose the object that was last said to have the focus:
// it still has to be told that it does not.
func TestActivationClearsOldFocus(t *testing.T) {
	b := &Bridge{}
	b.signaledFocus = idNone
	b.Sync(form(), len(form()), 1)
	b.appendFocus(nil) // as setup does before it releases mu
	old := b.signaledFocus
	b.Sync(nil, 0, -1)
	b.active = true
	cleared := false
	for _, e := range b.appendWindowState(nil) {
		cleared = cleared || e.id == old && e.detail == "focused" && e.d1 == 0
	}
	if !cleared {
		t.Error("the removed object was not told that it lost the focus")
	}
	if hasBit(b.objs[old].state, stateFocused) {
		t.Error("the removed object's record is still focused")
	}
}

func TestWireWindow(t *testing.T) {
	b := &Bridge{}
	b.SetTitle("Notes")
	p := connect(t, b, form(), 1)
	frame := p.child(wireRoot, 0)
	button := p.child(p.child(frame, 0), 0)
	if got := p.name(frame); got != "Notes" {
		t.Errorf("frame name = %q, want Notes", got)
	}

	b.SetActive(true)
	p.wantSignal(frame, "org.a11y.atspi.Event.Window.Activate", nil)
	p.wantSignal(frame, stateSignal, stateIs("active", 1))
	// The screen reader is told again where the focus is.
	p.wantSignal(button, stateSignal, stateIs("focused", 1))
	states, _ := p.call(frame, wireAcc+".GetState", "au")[0].([]uint32)
	if len(states) != 2 || states[0]&(1<<1) == 0 {
		t.Errorf("frame states = %v, want ACTIVE", states)
	}

	b.SetActive(false)
	p.wantSignal(frame, "org.a11y.atspi.Event.Window.Deactivate", nil)
	b.SetTitle("Drafts")
	p.wantSignal(frame, nameSignal, nil)
	if got := p.name(frame); got != "Drafts" {
		t.Errorf("frame name = %q, want Drafts", got)
	}
}

func TestSyncUnchangedDoesNotAllocate(t *testing.T) {
	b := &Bridge{}
	nodes := form()
	b.Sync(nodes, len(nodes), 1)
	if n := testing.AllocsPerRun(100, func() { b.Sync(nodes, len(nodes), 1) }); n != 0 {
		t.Errorf("unchanged Sync allocates %v times", n)
	}
}
