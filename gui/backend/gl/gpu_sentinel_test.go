//go:build !js

package gl

import (
	"errors"
	"testing"

	"github.com/go-gui-org/go-gui/gui/backend/internal/gpuerr"
)

// gui/backend exports the sentinel on every target from the leaf package, so
// it must be the same value as this package's (#1706).
func TestGPUSentinelIsShared(t *testing.T) {
	if ErrNoGPUContext != gpuerr.ErrNoGPUContext {
		t.Fatal("gl.ErrNoGPUContext is not gpuerr.ErrNoGPUContext")
	}
	err := newGPUContextError("init", errors.New("x"))
	if !errors.Is(err, gpuerr.ErrNoGPUContext) {
		t.Fatalf("errors.Is(%v, gpuerr.ErrNoGPUContext) = false", err)
	}
}
