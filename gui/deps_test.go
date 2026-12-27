package gui

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui/internal/depcheck"
)

// TestNoChromaDependency: an app that imports gui does not link
// chroma (#1710).
func TestNoChromaDependency(t *testing.T) {
	depcheck.NoChroma(t, "gui")
}
