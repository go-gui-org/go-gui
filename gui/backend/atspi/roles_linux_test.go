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
