//go:build linux

package atspi

import (
	"log"
	"slices"
	"strings"

	"github.com/godbus/dbus/v5"

	"github.com/go-gui-org/go-gui/gui"
)

// event is one AT-SPI signal that is still to be sent.
type event struct {
	id     int    // source object
	iface  string // empty is Event.Object
	member string
	detail string
	d1     int32
	value  any // nil, string, float64, objRef or int32
}

// noProperties is the empty a{sv} that ends every event signal.
var noProperties = map[string]dbus.Variant{}

// stateEvents names the states whose changes are signaled, as libatspi spells
// them. FOCUSED is not here: appendFocus signals it.
var stateEvents = [...]struct {
	bit  int
	name string
}{
	{stateBusy, "busy"}, {stateChecked, "checked"}, {stateEnabled, "enabled"},
	{stateExpanded, "expanded"}, {stateFocusable, "focusable"},
	{stateModal, "modal"}, {stateSelected, "selected"},
	{stateSensitive, "sensitive"}, {stateShowing, "showing"},
	{stateVisible, "visible"}, {stateRequired, "required"},
	{stateInvalidEntry, "invalid-entry"}, {stateReadOnly, "read-only"},
}

func hasBit(bits [2]uint32, bit int) bool { return bits[bit/32]&(1<<(bit%32)) != 0 }

// update rebuilds the tree and the object records from b.nodes and appends the
// signals for what differs. Called under mu.
func (b *Bridge) update(evs []event) []event {
	if b.objs == nil {
		b.objs = map[int]object{}
	}
	old := b.tree
	b.spare.build(b.nodes)
	b.tree, b.spare = b.spare, old

	// Removals first, then changes, then additions: an object that moves must
	// leave its old parent before it joins the new one.
	evs = b.appendChildren(evs, &old, &b.tree, "remove")

	for i, id := range b.tree.ids {
		o := b.newObject(i)
		prev, known := b.objs[id]
		b.objs[id] = o
		if !known {
			continue // No client can hold a value of a new object.
		}
		if o.parent != prev.parent {
			evs = append(evs, event{
				id: id, member: "PropertyChange", detail: "accessible-parent",
				value: b.ref(o.parent),
			})
		}
		if o.name != prev.name {
			evs = append(evs, event{
				id: id, member: "PropertyChange", detail: "accessible-name", value: o.name,
			})
		}
		if o.desc != prev.desc {
			evs = append(evs, event{
				id: id, member: "PropertyChange", detail: "accessible-description",
				value: o.desc,
			})
		}
		if o.value != prev.value {
			evs = append(evs, event{
				id: id, member: "PropertyChange", detail: "accessible-value", value: o.value,
			})
		}
		if o.state == prev.state {
			continue
		}
		for _, s := range stateEvents {
			if on := hasBit(o.state, s.bit); on != hasBit(prev.state, s.bit) {
				evs = append(evs, stateEvent(id, s.name, on))
			}
		}
	}

	return b.appendChildren(evs, &b.tree, &old, "add")
}

// appendChildren signals the children that from holds and to does not, or
// that are in another place there. "remove" reads the old tree as from, "add"
// the new one.
func (b *Bridge) appendChildren(evs []event, from, to *tree, op string) []event {
	// The frame is the slot after the last node, so it is matched apart from
	// the node slots, whose counts differ between the two trees.
	evs = b.appendSlot(evs, idFrame, from.children(len(from.ids)),
		to.children(len(to.ids)), op)
	for i, id := range from.ids {
		var other []int
		if i < len(to.ids) && to.ids[i] == id {
			other = to.children(i)
		} else if _, known := b.objs[id]; !known {
			continue // No client can hold the children of a new object.
		}
		evs = b.appendSlot(evs, id, from.children(i), other, op)
	}
	return evs
}

// appendSlot signals the children of one parent that lie after the part that
// both lists share. Removals run from the end, so that each index stays valid.
func (b *Bridge) appendSlot(evs []event, parent int, from, to []int, op string) []event {
	if slices.Equal(from, to) {
		return evs
	}
	same := 0
	for same < len(from) && same < len(to) && from[same] == to[same] {
		same++
	}
	for k := range len(from) - same {
		at := same + k
		if op == "remove" {
			at = len(from) - 1 - k
		}
		evs = append(evs, event{
			id: parent, member: "ChildrenChanged", detail: op, d1: int32(at),
			value: b.ref(from[at]),
		})
	}
	return evs
}

// newObject makes the record of node i. Called under mu.
func (b *Bridge) newObject(i int) object {
	n := &b.nodes[i]
	parent := idFrame
	if s := slot(b.nodes, i); s < len(b.nodes) {
		parent = b.tree.ids[s]
	}
	return object{
		name:   clean(nodeName(b.nodes, i)),
		desc:   clean(n.Description),
		value:  float64(n.ValueNum),
		min:    float64(n.ValueMin),
		max:    float64(n.ValueMax),
		x:      int32(n.X),
		y:      int32(n.Y),
		w:      int32(n.W),
		h:      int32(n.H),
		parent: parent,
		state:  atspiState(n.State, i == b.focusedIdx),
		role:   n.Role,
	}
}

// clean makes s a legal D-Bus string: valid UTF-8 with no NUL. The bus drops a
// connection that sends another. A clean string is returned with no
// allocation.
func clean(s string) string {
	return strings.ReplaceAll(strings.ToValidUTF8(s, "\uFFFD"), "\x00", "")
}

func stateEvent(id int, name string, on bool) event {
	e := event{id: id, member: "StateChanged", detail: name}
	if on {
		e.d1 = 1
	}
	return e
}

// appendFocus signals that the focus moved since the last signal. Called under
// mu.
func (b *Bridge) appendFocus(evs []event) []event {
	focus := idNone
	if b.focusedIdx >= 0 && b.focusedIdx < len(b.tree.ids) {
		focus = b.tree.ids[b.focusedIdx]
	}
	old := b.signaledFocus
	if focus == old {
		return evs
	}
	b.signaledFocus = focus
	if old != idNone {
		// An object that left the tree keeps its record; clear FOCUSED in it.
		if o, ok := b.objs[old]; ok && !b.live(old) {
			o.state[stateFocused/32] &^= 1 << (stateFocused % 32)
			b.objs[old] = o
		}
		evs = append(evs, stateEvent(old, "focused", false))
	}
	if focus != idNone {
		evs = append(evs, stateEvent(focus, "focused", true))
	}
	return evs
}

// appendActive signals that the window was activated or deactivated since the
// last signal. Called under mu.
func (b *Bridge) appendActive(evs []event) []event {
	if b.active == b.signaledActive {
		return evs
	}
	b.signaledActive = b.active
	member := "Deactivate"
	if b.active {
		member = "Activate"
	}
	return append(evs,
		event{id: idFrame, iface: ifaceEventWindow, member: member, value: b.frameName()},
		stateEvent(idFrame, "active", b.active))
}

// appendWindowState signals an activation and a focus change. A screen reader
// takes the focus from the window that it activates, so after an activation the
// focus is said even when it did not move. Called under mu.
func (b *Bridge) appendWindowState(evs []event) []event {
	n := len(evs)
	evs = b.appendActive(evs)
	activated := b.active && len(evs) > n
	n = len(evs)
	evs = b.appendFocus(evs)
	if activated && len(evs) == n && b.signaledFocus != idNone {
		evs = append(evs, stateEvent(b.signaledFocus, "focused", true))
	}
	return evs
}

// emit sends the signals. Called without mu.
func (b *Bridge) emit(conn *dbus.Conn, evs []event) {
	for i := range evs {
		e := &evs[i]
		iface := e.iface
		if iface == "" {
			iface = ifaceEventObject
		}
		value := e.value
		if value == nil {
			value = int32(0)
		}
		err := conn.Emit(objectPath(e.id), iface+"."+e.member,
			e.detail, e.d1, int32(0), dbus.MakeVariant(value), noProperties)
		if err != nil && gui.DebugEnabled() {
			log.Printf("gui: accessibility signal %s: %v", e.member, err)
		}
	}
}
