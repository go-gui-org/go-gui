//go:build linux && !android

package keyring

import (
	"errors"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/sessionbus/sessionbustest"
)

// A bus that never answers must not hang the caller (#1664).
func TestLoadSilentBus(t *testing.T) {
	bus := sessionbustest.Silent(t)
	var err error
	sessionbustest.Within(t, 10*time.Second, "Load", func() {
		_, err = Load("app", "key")
	})
	if !errors.Is(err, gui.ErrSecretsUnsupported) {
		t.Fatalf("Load on a silent bus: %v, want ErrSecretsUnsupported", err)
	}
	sessionbustest.ExpectClosed(t, bus.Accept(t))
}
