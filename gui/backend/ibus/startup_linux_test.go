//go:build linux

package ibus

import (
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui/backend/internal/sessionbus/sessionbustest"
)

// New runs on the main thread before the window shows, so a bus that never
// answers must not hold it (#1664).
func TestNewSilentBusReturnsAtOnce(t *testing.T) {
	sessionbustest.Silent(t)
	t.Setenv("IBUS_ADDRESS", "")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	var c *Client
	sessionbustest.Within(t, 500*time.Millisecond, "New", func() {
		c = New("go-gui-test", nil)
	})
	sessionbustest.Within(t, 2*time.Second, "Close", c.Close)
}
