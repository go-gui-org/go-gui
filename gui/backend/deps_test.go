package backend

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui/internal/depcheck"
)

// TestBackendNoChromaDependency: an app that imports gui/backend does not link
// chroma (#1710).
func TestBackendNoChromaDependency(t *testing.T) {
	depcheck.NoChroma(t, "gui/backend")
}
