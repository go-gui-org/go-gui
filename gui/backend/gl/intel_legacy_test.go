//go:build !js

package gl

import "testing"

// TestOldIntelGLDriver: only Intel's 9.x and 10.x Windows driver lines match.
func TestOldIntelGLDriver(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		renderer, version string
		want              bool
	}{
		// The affected machine.
		{"Intel(R) HD Graphics 4000", "3.3.0 - Build 10.18.10.4252", true},
		{"Intel(R) HD Graphics", "3.1.0 - Build 9.17.10.4459", true},
		// Newer Intel driver lines.
		{"Intel(R) HD Graphics 4600", "4.3.0 - Build 20.19.15.4531", false},
		{"Intel(R) UHD Graphics 620", "4.6.0 - Build 27.20.100.9466", false},
		{"Intel(R) Iris(R) Xe Graphics", "4.6.0 - Build 31.0.101.5186", false},
		// Not Intel's Windows driver.
		{"Mesa Intel(R) HD Graphics 4000", "4.2 (Core Profile) Mesa 23.0", false},
		{"GeForce GT 640", "3.3.0 - Build 10.18.10.4252", false},
		{"", "", false},
	} {
		if got := oldIntelGLDriver(c.renderer, c.version); got != c.want {
			t.Errorf("oldIntelGLDriver(%q, %q) = %v, want %v",
				c.renderer, c.version, got, c.want)
		}
	}
}
