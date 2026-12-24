//go:build linux

package atspi

import (
	"slices"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// Two bridges must route actions to their own window's callback: a
// shared bridge would deliver window 1's VoiceOver press to window 2.
func TestBridgesRouteActionsToOwningWindow(t *testing.T) {
	var got1, got2 [][2]int
	b1 := &Bridge{}
	b2 := &Bridge{}
	t.Cleanup(b1.Destroy)
	t.Cleanup(b2.Destroy)
	// No bus answers, so set what Init would and leave the setup out.
	b1.actionCallback = func(action, index int) {
		got1 = append(got1, [2]int{action, index})
	}
	b2.actionCallback = func(action, index int) {
		got2 = append(got2, [2]int{action, index})
	}
	nodes := []gui.A11yNode{
		{Role: gui.AccessRoleButton, ParentIdx: -1},
		{Role: gui.AccessRoleSlider, ParentIdx: -1},
	}
	b1.Sync(nodes, len(nodes), -1)
	b2.Sync(nodes, len(nodes), -1)
	button := int(gui.AccessRoleButton)
	slider := roleSlots + int(gui.AccessRoleSlider)

	if ok, _ := (action{obj{b1, button}}).DoAction(0); !ok {
		t.Fatal("DoAction on bridge 1 failed")
	}
	if want := [][2]int{{gui.A11yActionPress, 0}}; !slices.Equal(got1, want) {
		t.Errorf("bridge 1 actions: got %v, want %v", got1, want)
	}
	if len(got2) != 0 {
		t.Errorf("bridge 2 heard window 1's action: %v", got2)
	}

	if ok, _ := (action{obj{b2, slider}}).DoAction(2); !ok {
		t.Fatal("DoAction on bridge 2 failed")
	}
	if want := [][2]int{{gui.A11yActionDecrement, 1}}; !slices.Equal(got2, want) {
		t.Errorf("bridge 2 actions: got %v, want %v", got2, want)
	}
	// An object that left the tree takes no action.
	b1.Sync(nil, 0, -1)
	if ok, _ := (action{obj{b1, button}}).DoAction(0); ok || len(got1) != 1 {
		t.Errorf("a removed button was pressed: %v", got1)
	}
}
