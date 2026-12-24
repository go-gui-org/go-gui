//go:build linux

package atspi

import (
	"strings"

	"github.com/go-gui-org/go-gui/gui"
)

// maxNameBytes stops the join of a long run of text into one name.
const maxNameBytes = 4096

// tree holds the links of one snapshot. A11yNode.ChildrenStart and
// ChildrenCount span all descendants, not direct children, so the direct
// children are rebuilt from ParentIdx.
type tree struct {
	ids   []int // object number of each node
	kids  []int // object numbers of all children, grouped by parent
	start []int // children of slot s are kids[start[s]:start[s+1]]
	pos   []int // position of each node among its siblings
}

// slot returns the slot of node i's parent. Slot len(nodes) is the frame. A
// ParentIdx that does not name an earlier node (the walk is pre-order, so a
// parent always precedes its children) hangs the node off the frame.
func slot(nodes []gui.A11yNode, i int) int {
	if p := nodes[i].ParentIdx; p >= 0 && p < i {
		return p
	}
	return len(nodes)
}

// children returns the object numbers of the children in slot s.
func (t *tree) children(s int) []int {
	if s < 0 || s+1 >= len(t.start) {
		return nil
	}
	return t.kids[t.start[s]:t.start[s+1]]
}

// build fills the tree for nodes, reusing the slices' capacity.
func (t *tree) build(nodes []gui.A11yNode) {
	n := len(nodes)
	t.ids = resize(t.ids, n)
	t.kids = resize(t.kids, n)
	t.pos = resize(t.pos, n)
	// One slot per node, one for the frame, and the closing offset.
	t.start = resize(t.start, n+2)
	clear(t.start)
	for i := range nodes {
		t.ids[i] = i*roleSlots + int(nodes[i].Role)%roleSlots
		s := slot(nodes, i)
		t.pos[i] = t.start[s+1]
		t.start[s+1]++
	}
	for s := 1; s < len(t.start); s++ {
		t.start[s] += t.start[s-1]
	}
	for i := range nodes {
		t.kids[t.start[slot(nodes, i)]+t.pos[i]] = t.ids[i]
	}
}

func resize(s []int, n int) []int {
	if cap(s) < n {
		return make([]int, n)
	}
	return s[:n]
}

// namedByContent reports whether a role with no label takes its name from the
// text inside it, as a button whose label is a child text node does.
func namedByContent(r gui.AccessRole) bool {
	switch r {
	case gui.AccessRoleButton, gui.AccessRoleCheckbox,
		gui.AccessRoleDisclosure, gui.AccessRoleGridCell,
		gui.AccessRoleHeading, gui.AccessRoleLink,
		gui.AccessRoleListItem, gui.AccessRoleMenuItem,
		gui.AccessRoleRadioButton, gui.AccessRoleSwitchToggle,
		gui.AccessRoleTabItem, gui.AccessRoleTreeItem,
		gui.AccessRoleToggleButton:
		return true
	}
	return false
}

// nodeName is the label of node i, or for a role that namedByContent admits,
// the labels of the static text under it. A single text is returned as it is,
// with no allocation.
func nodeName(nodes []gui.A11yNode, i int) string {
	n := &nodes[i]
	if n.Label != "" || !namedByContent(n.Role) {
		return n.Label
	}
	start := max(n.ChildrenStart, i+1)
	end := min(start+max(n.ChildrenCount, 0), len(nodes))
	first := ""
	var b strings.Builder
	for j := start; j < end && b.Len() < maxNameBytes; j++ {
		d := &nodes[j]
		if d.Role != gui.AccessRoleStaticText || d.Label == "" {
			continue
		}
		if first == "" {
			first = d.Label
			continue
		}
		if b.Len() == 0 {
			b.WriteString(first)
		}
		b.WriteByte(' ')
		b.WriteString(d.Label)
	}
	if b.Len() > 0 {
		return b.String()
	}
	return first
}
