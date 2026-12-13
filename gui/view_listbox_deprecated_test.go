package gui

import (
	"reflect"
	"testing"
)

// The deprecated ListBox names must keep building the same listbox
// until they are removed (#1510). Each old name is used here, so a
// removed alias is a compile error in this file first.
func TestDeprecatedListBoxNamesBuildListbox(t *testing.T) {
	w := newTestWindow()
	oldData := []ListBoxOption{
		NewListBoxSubheading("h", "Group"),
		NewListBoxOption("a", "Alpha", "alpha"),
	}
	newData := []ListboxOption{
		NewListboxSubheading("h", "Group"),
		NewListboxOption("a", "Alpha", "alpha"),
	}
	if !reflect.DeepEqual(oldData, newData) {
		t.Fatalf("old option helpers built %+v, want %+v", oldData, newData)
	}
	oldLayout := generateViewLayout(
		ListBox(ListBoxCfg{ID: "lb", Data: oldData, Height: 100}), w)
	newLayout := generateViewLayout(
		Listbox(ListboxCfg{ID: "lb", Data: newData, Height: 100}), w)
	if oldLayout.Shape.A11YRole != newLayout.Shape.A11YRole ||
		len(oldLayout.Children) != len(newLayout.Children) {
		t.Fatalf("old names built role %d with %d children, want role %d with %d",
			oldLayout.Shape.A11YRole, len(oldLayout.Children),
			newLayout.Shape.A11YRole, len(newLayout.Children))
	}
	if DebugListBoxNoHeight != DebugListboxNoHeight {
		t.Error("DebugListBoxNoHeight must equal DebugListboxNoHeight")
	}
	if AccessRoleComboBox != AccessRoleCombobox {
		t.Error("AccessRoleComboBox must equal AccessRoleCombobox")
	}
}
