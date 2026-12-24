//go:build linux

package atspi

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// A toggle button is AT-SPI's toggle button, not a push button, so Orca
// reads its CHECKED state as "pressed" (#1483).
func TestAtspiToggleButtonRole(t *testing.T) {
	if got := atspiRole[gui.AccessRoleToggleButton]; got != roleSwitchTgl {
		t.Errorf("role = %d, want ROLE_TOGGLE_BUTTON (%d)", got, roleSwitchTgl)
	}
	if got := atspiRoleName[gui.AccessRoleToggleButton]; got != "toggle button" {
		t.Errorf("role name = %q, want \"toggle button\"", got)
	}
}

// Every role has a name: a role added to gui without a row here would
// read as an empty string.
func TestAtspiEveryRoleNamed(t *testing.T) {
	for r := range atspiRoleName {
		if atspiRoleName[r] == "" {
			t.Errorf("role %d has no AT-SPI name", r)
		}
	}
}

// The numbers of AtspiRole in at-spi2-core's atspi-constants.h, as literals: a
// client reads the role by number (#1677).
func TestAtspiRoleNumbers(t *testing.T) {
	want := map[gui.AccessRole]uint32{
		gui.AccessRoleButton: 43, gui.AccessRoleCheckbox: 7,
		gui.AccessRoleColorWell: 9, gui.AccessRoleCombobox: 11,
		gui.AccessRoleDateField: 12, gui.AccessRoleDialog: 16,
		gui.AccessRoleDisclosure: 62, gui.AccessRoleGrid: 39,
		gui.AccessRoleGridCell: 39, gui.AccessRoleGroup: 39,
		gui.AccessRoleHeading: 83, gui.AccessRoleImage: 27,
		gui.AccessRoleLink: 88, gui.AccessRoleList: 31,
		gui.AccessRoleListItem: 32, gui.AccessRoleMenu: 33,
		gui.AccessRoleMenuBar: 34, gui.AccessRoleMenuItem: 35,
		gui.AccessRoleProgressBar: 42, gui.AccessRoleRadioButton: 44,
		gui.AccessRoleRadioGroup: 39, gui.AccessRoleScrollArea: 49,
		gui.AccessRoleScrollBar: 48, gui.AccessRoleSlider: 51,
		gui.AccessRoleSplitter: 50, gui.AccessRoleStaticText: 29,
		gui.AccessRoleSwitchToggle: 62, gui.AccessRoleTab: 38,
		gui.AccessRoleTabItem: 37, gui.AccessRoleTextField: 79,
		gui.AccessRoleTextArea: 79, gui.AccessRoleToolbar: 63,
		gui.AccessRoleTree: 65, gui.AccessRoleTreeItem: 91,
		gui.AccessRoleToggleButton: 62,
	}
	for r := range atspiRole {
		if got := atspiRole[r]; got != want[gui.AccessRole(r)] {
			t.Errorf("role %d = %d, want %d", r, got, want[gui.AccessRole(r)])
		}
	}
	if roleFrame != 23 || roleApplication != 75 {
		t.Errorf("frame %d, application %d, want 23 and 75", roleFrame, roleApplication)
	}
}
