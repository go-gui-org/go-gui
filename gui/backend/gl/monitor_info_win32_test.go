//go:build windows

package gl

import (
	"testing"
	"unsafe"
)

// The sizes are those of the Windows SDK structs: a wrong one makes the call
// fail, or write past the struct.
func TestDisplayConfigStructSizes(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name      string
		got, want uintptr
	}{
		{"DISPLAYCONFIG_PATH_INFO", unsafe.Sizeof(displayPathInfo{}), 72},
		{"DISPLAYCONFIG_MODE_INFO", unsafe.Sizeof(displayModeInfo{}), 64},
		{"DISPLAYCONFIG_SOURCE_DEVICE_NAME",
			unsafe.Sizeof(displaySourceName{}), 84},
		{"DISPLAYCONFIG_TARGET_DEVICE_NAME",
			unsafe.Sizeof(displayTargetName{}), 420},
	} {
		if c.got != c.want {
			t.Errorf("%s: size %d, want %d", c.name, c.got, c.want)
		}
	}
}

func TestConnectorText(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		technology, instance uint32
		want                 string
	}{
		{5, 0, "HDMI"},
		{10, 2, "DP-2"},
		{0x80000000, 0, "Internal"},
		{0xFFFFFFFF, 1, ""}, // other
		{17, 0, ""},         // indirect virtual
	} {
		if got := connectorText(c.technology, c.instance); got != c.want {
			t.Errorf("connectorText(%#x, %d) = %q, want %q",
				c.technology, c.instance, got, c.want)
		}
	}
}
